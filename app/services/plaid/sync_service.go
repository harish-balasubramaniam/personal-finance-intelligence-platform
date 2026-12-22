package plaid

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	plaidapi "github.com/plaid/plaid-go/v40/plaid"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/facades"
	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/models"
)

type SyncSummary struct {
	ItemsProcessed      int
	PagesFetched        int
	AddedUpserted       int
	ModifiedUpserted    int
	RemovedDeleted      int
	SkippedOutOfRange   int
	SkippedUnknownAcct  int
}

type SyncService struct{}

func NewSyncService() *SyncService {
	return &SyncService{}
}

// SyncAllItems runs transactions/sync for every stored Item between from and to (UTC dates, inclusive).
func (s *SyncService) SyncAllItems(ctx context.Context, from, to time.Time) (*SyncSummary, error) {
	var items []models.Item
	if err := facades.Orm().Query().Get(&items); err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}

	summary := &SyncSummary{}
	for _, item := range items {
		itemSummary, err := s.SyncItem(ctx, item.ID, from, to)
		if err != nil {
			return summary, fmt.Errorf("sync item %d (plaid %s): %w", item.ID, item.PlaidItemID, err)
		}
		summary.ItemsProcessed++
		summary.PagesFetched += itemSummary.PagesFetched
		summary.AddedUpserted += itemSummary.AddedUpserted
		summary.ModifiedUpserted += itemSummary.ModifiedUpserted
		summary.RemovedDeleted += itemSummary.RemovedDeleted
		summary.SkippedOutOfRange += itemSummary.SkippedOutOfRange
		summary.SkippedUnknownAcct += itemSummary.SkippedUnknownAcct
	}

	return summary, nil
}

func (s *SyncService) SyncItem(ctx context.Context, itemID uint, from, to time.Time) (*SyncSummary, error) {
	summary := &SyncSummary{ItemsProcessed: 1}

	var item models.Item
	if err := facades.Orm().Query().Where("id", itemID).First(&item); err != nil {
		return summary, fmt.Errorf("load item: %w", err)
	}

	accessToken, err := DecryptAccessToken(item.AccessTokenEncrypted)
	if err != nil {
		return summary, err
	}

	accountIndex, err := s.accountIDByPlaidID(itemID)
	if err != nil {
		return summary, err
	}
	if len(accountIndex) == 0 {
		return summary, fmt.Errorf("no supported accounts found for item %d", itemID)
	}

	client, err := NewAPIClient()
	if err != nil {
		return summary, err
	}

	var syncCursor models.SyncCursor
	if err := facades.Orm().Query().Where("item_id", itemID).First(&syncCursor); err != nil {
		return summary, fmt.Errorf("load sync cursor: %w", err)
	}

	cursor := syncCursor.Cursor
	for {
		req := plaidapi.NewTransactionsSyncRequest(accessToken)
		if cursor != "" {
			req.SetCursor(cursor)
		}

		resp, _, err := client.PlaidApi.TransactionsSync(ctx).TransactionsSyncRequest(*req).Execute()
		if err != nil {
			return summary, fmt.Errorf("transactions sync: %w", err)
		}
		summary.PagesFetched++

		for _, tx := range resp.GetAdded() {
			if n, err := s.upsertPlaidTransaction(tx, accountIndex, from, to); err != nil {
				return summary, err
			} else {
				switch n {
				case upsertSkippedRange:
					summary.SkippedOutOfRange++
				case upsertSkippedAccount:
					summary.SkippedUnknownAcct++
				case upsertInserted:
					summary.AddedUpserted++
				}
			}
		}
		for _, tx := range resp.GetModified() {
			if n, err := s.upsertPlaidTransaction(tx, accountIndex, from, to); err != nil {
				return summary, err
			} else {
				switch n {
				case upsertSkippedRange:
					summary.SkippedOutOfRange++
				case upsertSkippedAccount:
					summary.SkippedUnknownAcct++
				case upsertInserted:
					summary.ModifiedUpserted++
				}
			}
		}
		for _, removed := range resp.GetRemoved() {
			result, err := facades.Orm().Query().Where("plaid_transaction_id", removed.GetTransactionId()).Delete(&models.Transaction{})
			if err != nil {
				return summary, fmt.Errorf("delete removed transaction: %w", err)
			}
			if result != nil && result.RowsAffected > 0 {
				summary.RemovedDeleted++
			}
		}

		cursor = resp.GetNextCursor()
		syncCursor.Cursor = cursor
		if err := facades.Orm().Query().Save(&syncCursor); err != nil {
			return summary, fmt.Errorf("persist cursor: %w", err)
		}

		if !resp.GetHasMore() {
			break
		}
	}

	return summary, nil
}

type upsertResult int

const (
	upsertSkippedRange upsertResult = iota
	upsertSkippedAccount
	upsertInserted
)

func (s *SyncService) accountIDByPlaidID(itemID uint) (map[string]uint, error) {
	var accounts []models.Account
	if err := facades.Orm().Query().Where("item_id", itemID).Get(&accounts); err != nil {
		return nil, err
	}
	out := make(map[string]uint, len(accounts))
	for _, acct := range accounts {
		out[acct.PlaidAccountID] = acct.ID
	}
	return out, nil
}

func (s *SyncService) upsertPlaidTransaction(tx plaidapi.Transaction, accountIndex map[string]uint, from, to time.Time) (upsertResult, error) {
	accountID, ok := accountIndex[tx.GetAccountId()]
	if !ok {
		return upsertSkippedAccount, nil
	}

	txDate, err := ParseUTCDate(tx.GetDate())
	if err != nil {
		return upsertSkippedRange, fmt.Errorf("transaction %s date: %w", tx.GetTransactionId(), err)
	}
	if !InclusiveDateRange(txDate, from, to) {
		return upsertSkippedRange, nil
	}

	var categoryJSON *string
	if cats := tx.GetCategory(); len(cats) > 0 {
		raw, err := json.Marshal(cats)
		if err != nil {
			return upsertSkippedRange, err
		}
		str := string(raw)
		categoryJSON = &str
	}

	var datetime *time.Time
	if t, ok := tx.GetDatetimeOk(); ok {
		datetime = t
	}

	merchant := tx.GetMerchantName()
	var merchantPtr *string
	if merchant != "" {
		merchantPtr = &merchant
	}

	currency := tx.GetIsoCurrencyCode()
	var currencyPtr *string
	if currency != "" {
		currencyPtr = &currency
	}

	paymentChannel := string(tx.GetPaymentChannel())
	var paymentPtr *string
	if paymentChannel != "" {
		paymentPtr = &paymentChannel
	}

	var model models.Transaction
	if err := facades.Orm().Query().UpdateOrCreate(&model, models.Transaction{PlaidTransactionID: tx.GetTransactionId()}, models.Transaction{
		AccountID:          accountID,
		PlaidTransactionID: tx.GetTransactionId(),
		Amount:             tx.GetAmount(),
		IsoCurrencyCode:    currencyPtr,
		Date:               txDate,
		Datetime:           datetime,
		Name:               tx.GetName(),
		MerchantName:       merchantPtr,
		Pending:            tx.GetPending(),
		PaymentChannel:     paymentPtr,
		Category:           categoryJSON,
	}); err != nil {
		return upsertSkippedRange, fmt.Errorf("upsert transaction %s: %w", tx.GetTransactionId(), err)
	}

	return upsertInserted, nil
}