package commands

import (
	"fmt"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/services/plaid"
)

type PlaidSyncCommand struct {
	sync *plaid.SyncService
}

func NewPlaidSyncCommand() *PlaidSyncCommand {
	return &PlaidSyncCommand{sync: plaid.NewSyncService()}
}

func (r *PlaidSyncCommand) Signature() string {
	return "plaid:sync"
}

func (r *PlaidSyncCommand) Description() string {
	return "Sync Plaid transactions via /transactions/sync for supported accounts in a UTC date range"
}

func (r *PlaidSyncCommand) Extend() command.Extend {
	return command.Extend{
		Category: "plaid",
		Flags: []command.Flag{
			&command.StringFlag{
				Name:  "from",
				Usage: "Inclusive start date (UTC), format YYYY-MM-DD",
			},
			&command.StringFlag{
				Name:  "to",
				Usage: "Inclusive end date (UTC), format YYYY-MM-DD",
			},
		},
	}
}

func (r *PlaidSyncCommand) Handle(ctx console.Context) error {
	fromRaw := ctx.Option("from")
	toRaw := ctx.Option("to")
	if fromRaw == "" || toRaw == "" {
		return fmt.Errorf("--from and --to are required (YYYY-MM-DD, UTC)")
	}

	from, err := plaid.ParseUTCDate(fromRaw)
	if err != nil {
		return err
	}
	to, err := plaid.ParseUTCDate(toRaw)
	if err != nil {
		return err
	}
	if to.Before(from) {
		return fmt.Errorf("--to must be on or after --from")
	}

	summary, err := r.sync.SyncAllItems(ctx, from, to)
	if err != nil {
		return err
	}

	ctx.Info(fmt.Sprintf(
		"Plaid sync complete: items=%d pages=%d added=%d modified=%d removed=%d skipped_range=%d skipped_account=%d",
		summary.ItemsProcessed,
		summary.PagesFetched,
		summary.AddedUpserted,
		summary.ModifiedUpserted,
		summary.RemovedDeleted,
		summary.SkippedOutOfRange,
		summary.SkippedUnknownAcct,
	))
	return nil
}