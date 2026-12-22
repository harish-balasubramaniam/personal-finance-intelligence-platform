package plaid

import (
	"fmt"

	plaidapi "github.com/plaid/plaid-go/v40/plaid"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/facades"
)

func NewAPIClient() (*plaidapi.APIClient, error) {
	clientID := facades.Config().GetString("plaid.client_id")
	secret := facades.Config().GetString("plaid.secret")
	if clientID == "" || secret == "" {
		return nil, fmt.Errorf("PLAID_CLIENT_ID and PLAID_SECRET must be set")
	}

	envName := facades.Config().GetString("plaid.environment", "sandbox")
	var host plaidapi.Environment
	switch envName {
	case "production":
		host = plaidapi.Production
	default:
		host = plaidapi.Sandbox
	}

	cfg := plaidapi.NewConfiguration()
	cfg.AddDefaultHeader("PLAID-CLIENT-ID", clientID)
	cfg.AddDefaultHeader("PLAID-SECRET", secret)
	cfg.UseEnvironment(host)

	return plaidapi.NewAPIClient(cfg), nil
}