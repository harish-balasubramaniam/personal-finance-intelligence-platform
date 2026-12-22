package feature

import (
	"context"
	"os"
	"testing"

	plaidapi "github.com/plaid/plaid-go/v40/plaid"
	"github.com/stretchr/testify/suite"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/services/plaid"
	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/tests"
)

type PlaidSandboxSyncTestSuite struct {
	suite.Suite
	tests.TestCase
}

func TestPlaidSandboxSyncTestSuite(t *testing.T) {
	if os.Getenv("PLAID_CLIENT_ID") == "" || os.Getenv("PLAID_SECRET") == "" {
		t.Skip("PLAID_CLIENT_ID and PLAID_SECRET required for sandbox integration test")
	}
	suite.Run(t, new(PlaidSandboxSyncTestSuite))
}

func (s *PlaidSandboxSyncTestSuite) SetupTest() {
	s.RefreshDatabase()
}

func (s *PlaidSandboxSyncTestSuite) TestSandboxLinkSyncNovember2026() {
	ctx := context.Background()
	link := plaid.NewLinkService()

	client, err := plaid.NewAPIClient()
	s.Require().NoError(err)

	// First Platypus institution is a common sandbox Transactions fixture.
	sandboxReq := plaidapi.NewSandboxPublicTokenCreateRequest(
		"ins_109508",
		[]plaidapi.Products{plaidapi.PRODUCTS_TRANSACTIONS},
	)
	sandboxResp, _, err := client.PlaidApi.SandboxPublicTokenCreate(ctx).
		SandboxPublicTokenCreateRequest(*sandboxReq).Execute()
	s.Require().NoError(err)

	item, err := link.ExchangePublicToken(ctx, sandboxResp.GetPublicToken())
	s.Require().NoError(err)
	s.NotZero(item.ID)

	from, err := plaid.ParseUTCDate("2026-11-01")
	s.Require().NoError(err)
	to, err := plaid.ParseUTCDate("2026-11-30")
	s.Require().NoError(err)

	sync := plaid.NewSyncService()
	summary, err := sync.SyncAllItems(ctx, from, to)
	s.Require().NoError(err)
	s.Equal(1, summary.ItemsProcessed)
	s.GreaterOrEqual(summary.PagesFetched, 1)
}