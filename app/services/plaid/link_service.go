package plaid

import (
	"context"
	"fmt"

	plaidapi "github.com/plaid/plaid-go/v40/plaid"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/facades"
	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/models"
)

type LinkService struct{}

func NewLinkService() *LinkService {
	return &LinkService{}
}

func (s *LinkService) CreateLinkToken(ctx context.Context) (string, error) {
	client, err := NewAPIClient()
	if err != nil {
		return "", err
	}

	userID := facades.Config().GetString("plaid.link_user_id", "pfip-default-user")
	user := plaidapi.LinkTokenCreateRequestUser{ClientUserId: userID}
	request := plaidapi.NewLinkTokenCreateRequest(
		"Personal Finance Intelligence",
		"en",
		[]plaidapi.CountryCode{plaidapi.COUNTRYCODE_US},
	)
	request.SetUser(user)
	request.SetProducts([]plaidapi.Products{plaidapi.PRODUCTS_TRANSACTIONS})

	resp, _, err := client.PlaidApi.LinkTokenCreate(ctx).LinkTokenCreateRequest(*request).Execute()
	if err != nil {
		return "", fmt.Errorf("link token create: %w", err)
	}
	return resp.GetLinkToken(), nil
}

// ExchangePublicToken stores a linked Item, Institution, supported Accounts, and an empty sync cursor.
func (s *LinkService) ExchangePublicToken(ctx context.Context, publicToken string) (*models.Item, error) {
	client, err := NewAPIClient()
	if err != nil {
		return nil, err
	}

	exchangeReq := plaidapi.NewItemPublicTokenExchangeRequest(publicToken)
	exchangeResp, _, err := client.PlaidApi.ItemPublicTokenExchange(ctx).ItemPublicTokenExchangeRequest(*exchangeReq).Execute()
	if err != nil {
		return nil, fmt.Errorf("public token exchange: %w", err)
	}

	accessToken := exchangeResp.GetAccessToken()
	plaidItemID := exchangeResp.GetItemId()

	encrypted, err := EncryptAccessToken(accessToken)
	if err != nil {
		return nil, err
	}

	itemReq := plaidapi.NewItemGetRequest(accessToken)
	itemResp, _, err := client.PlaidApi.ItemGet(ctx).ItemGetRequest(*itemReq).Execute()
	if err != nil {
		return nil, fmt.Errorf("item get: %w", err)
	}

	plaidItem := itemResp.GetItem()
	plaidInstitutionID := ""
	if plaidItem.InstitutionId.IsSet() {
		plaidInstitutionID = plaidItem.GetInstitutionId()
	}
	institutionID, err := s.upsertInstitution(ctx, client, plaidInstitutionID)
	if err != nil {
		return nil, err
	}

	var item models.Item
	if err := facades.Orm().Query().UpdateOrCreate(&item, models.Item{PlaidItemID: plaidItemID}, models.Item{
		PlaidItemID:          plaidItemID,
		InstitutionID:        institutionID,
		AccessTokenEncrypted: encrypted,
	}); err != nil {
		return nil, fmt.Errorf("store item: %w", err)
	}

	if err := s.syncAccounts(ctx, client, accessToken, item.ID); err != nil {
		return nil, err
	}

	var cursor models.SyncCursor
	if err := facades.Orm().Query().UpdateOrCreate(&cursor, models.SyncCursor{ItemID: item.ID}, models.SyncCursor{
		ItemID: item.ID,
		Cursor: "",
	}); err != nil {
		return nil, fmt.Errorf("init sync cursor: %w", err)
	}

	return &item, nil
}

func (s *LinkService) upsertInstitution(ctx context.Context, client *plaidapi.APIClient, plaidInstitutionID string) (*uint, error) {
	if plaidInstitutionID == "" {
		return nil, nil
	}

	instReq := plaidapi.NewInstitutionsGetByIdRequest(plaidInstitutionID, []plaidapi.CountryCode{plaidapi.COUNTRYCODE_US})
	instResp, _, err := client.PlaidApi.InstitutionsGetById(ctx).InstitutionsGetByIdRequest(*instReq).Execute()
	if err != nil {
		return nil, fmt.Errorf("institutions get by id: %w", err)
	}

	inst := instResp.GetInstitution()
	var institution models.Institution
	if err := facades.Orm().Query().UpdateOrCreate(&institution, models.Institution{PlaidInstitutionID: inst.GetInstitutionId()}, models.Institution{
		PlaidInstitutionID: inst.GetInstitutionId(),
		Name:               inst.GetName(),
	}); err != nil {
		return nil, fmt.Errorf("store institution: %w", err)
	}

	id := institution.ID
	return &id, nil
}

func (s *LinkService) syncAccounts(ctx context.Context, client *plaidapi.APIClient, accessToken string, itemID uint) error {
	acctReq := plaidapi.NewAccountsGetRequest(accessToken)
	acctResp, _, err := client.PlaidApi.AccountsGet(ctx).AccountsGetRequest(*acctReq).Execute()
	if err != nil {
		return fmt.Errorf("accounts get: %w", err)
	}

	for _, acct := range acctResp.GetAccounts() {
		subtype := ""
		if acct.Subtype.IsSet() {
			subtype = string(acct.GetSubtype())
		}
		if !SupportedCanonicalSubtype(string(acct.GetType()), subtype) {
			continue
		}

		var subtypePtr *string
		if subtype != "" {
			subtypePtr = &subtype
		}
		var officialPtr *string
		if acct.OfficialName.IsSet() {
			v := acct.GetOfficialName()
			officialPtr = &v
		}
		var maskPtr *string
		if acct.Mask.IsSet() {
			v := acct.GetMask()
			maskPtr = &v
		}
		var currencyPtr *string
		if acct.Balances.IsoCurrencyCode.IsSet() {
			v := acct.Balances.GetIsoCurrencyCode()
			currencyPtr = &v
		}

		var account models.Account
		if err := facades.Orm().Query().UpdateOrCreate(&account, models.Account{PlaidAccountID: acct.GetAccountId()}, models.Account{
			ItemID:          itemID,
			PlaidAccountID:  acct.GetAccountId(),
			Name:            acct.GetName(),
			OfficialName:    officialPtr,
			Type:            string(acct.GetType()),
			Subtype:         subtypePtr,
			Mask:            maskPtr,
			IsoCurrencyCode: currencyPtr,
		}); err != nil {
			return fmt.Errorf("store account %s: %w", acct.GetAccountId(), err)
		}
	}

	return nil
}