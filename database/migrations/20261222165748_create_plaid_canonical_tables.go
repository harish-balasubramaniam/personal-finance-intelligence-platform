package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/facades"
)

type M20261222165748CreatePlaidCanonicalTables struct{}

func (r *M20261222165748CreatePlaidCanonicalTables) Signature() string {
	return "20261222165748_create_plaid_canonical_tables"
}

func (r *M20261222165748CreatePlaidCanonicalTables) Up() error {
	if !facades.Schema().HasTable("institutions") {
		if err := facades.Schema().Create("institutions", func(table schema.Blueprint) {
			table.ID()
			table.String("plaid_institution_id")
			table.String("name")
			table.TimestampsTz()
			table.Unique("plaid_institution_id")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("items") {
		if err := facades.Schema().Create("items", func(table schema.Blueprint) {
			table.ID()
			table.String("plaid_item_id")
			table.UnsignedBigInteger("institution_id").Nullable()
			table.Text("access_token_encrypted")
			table.TimestampsTz()
			table.Foreign("institution_id").References("id").On("institutions").NullOnDelete()
			table.Unique("plaid_item_id")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("accounts") {
		if err := facades.Schema().Create("accounts", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("item_id")
			table.String("plaid_account_id")
			table.String("name")
			table.String("official_name").Nullable()
			table.String("type")
			table.String("subtype").Nullable()
			table.String("mask").Nullable()
			table.String("iso_currency_code", 8).Nullable()
			table.TimestampsTz()
			table.Foreign("item_id").References("id").On("items").CascadeOnDelete()
			table.Index("item_id")
			table.Unique("plaid_account_id")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("transactions") {
		if err := facades.Schema().Create("transactions", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("account_id")
			table.String("plaid_transaction_id")
			table.Decimal("amount")
			table.String("iso_currency_code", 8).Nullable()
			table.Date("date")
			table.DateTimeTz("datetime", 3).Nullable()
			table.String("name")
			table.String("merchant_name").Nullable()
			table.Boolean("pending").Default(false)
			table.String("payment_channel").Nullable()
			table.Jsonb("category").Nullable()
			table.TimestampsTz()
			table.Foreign("account_id").References("id").On("accounts").CascadeOnDelete()
			table.Index("account_id")
			table.Index("date")
			table.Unique("plaid_transaction_id")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("sync_cursors") {
		if err := facades.Schema().Create("sync_cursors", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("item_id")
			table.Text("cursor")
			table.TimestampsTz()
			table.Foreign("item_id").References("id").On("items").CascadeOnDelete()
			table.Unique("item_id")
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *M20261222165748CreatePlaidCanonicalTables) Down() error {
	for _, name := range []string{"sync_cursors", "transactions", "accounts", "items", "institutions"} {
		if err := facades.Schema().DropIfExists(name); err != nil {
			return err
		}
	}
	return nil
}