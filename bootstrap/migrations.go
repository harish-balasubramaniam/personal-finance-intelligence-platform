package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/database/migrations"
)

func Migrations() []schema.Migration {
	return []schema.Migration{
		&migrations.M20210101000001CreateJobsTable{},
		&migrations.M20261222165748CreatePlaidCanonicalTables{},
	}
}
