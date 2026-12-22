# personal-finance-intelligence-platform

Pass 1: Goravel (PostgreSQL) backend with Plaid Sandbox **Link**, secure access-token storage, and **transactions/sync** ingestion into canonical finance models.

Module: `github.com/harish-balasubramaniam/personal-finance-intelligence-platform`

## Requirements

- Go 1.26+
- PostgreSQL 16+
- Plaid Sandbox credentials: `PLAID_CLIENT_ID`, `PLAID_SECRET` (Cloud Agent environment secrets or `.env`)

## Setup

```bash
cp .env.example .env
./artisan key:generate   # required for encrypting Plaid access tokens

# Postgres (local defaults match the Cloud Agent environment start script)
# DB_HOST=127.0.0.1 DB_PORT=5432 DB_DATABASE=goravel DB_USERNAME=goravel DB_PASSWORD=goravel

go mod download
go run . artisan migrate
go run .
```

## Plaid Link (Sandbox)

1. Open `http://localhost:3000/plaid/link`
2. Complete Plaid Link with a sandbox institution.
3. Supported account types are persisted: **checking**, **savings**, and **credit card** (other subtypes are ignored).

Access tokens are encrypted at rest with `APP_KEY` via Goravel's `Crypt` facade (`items.access_token_encrypted`).

### API

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/plaid/link/token` | Create a Link token |
| `POST` | `/api/plaid/link/exchange` | Body: `{"public_token":"..."}` — exchange and store Item, Institution, Accounts, SyncCursor |

## Sync transactions

Uses Plaid [`/transactions/sync`](https://plaid.com/docs/api/products/transactions/#transactionssync) with per-item cursors in `sync_cursors`. Upserts are idempotent on `transactions.plaid_transaction_id`.

Pass 1 example window (UTC):

```bash
go run . artisan plaid:sync --from=2026-11-01 --to=2026-11-30
```

Only transactions whose **date** falls in the inclusive UTC range are written. Cursors still advance for the full Plaid pagination stream.

## Data model

| Table | Purpose |
|-------|---------|
| `institutions` | Plaid institution metadata |
| `items` | Linked Item + encrypted access token |
| `accounts` | Checking / savings / credit card accounts for an Item |
| `transactions` | Canonical transactions |
| `sync_cursors` | Latest `/transactions/sync` cursor per Item |

## Tests

```bash
go test ./...
```

Sandbox integration (skipped without Plaid env):

```bash
PLAID_CLIENT_ID=... PLAID_SECRET=... go test ./tests/feature -run PlaidSandbox
```

## Framework

Built on [Goravel](https://www.goravel.dev). See `README_zh.md` for upstream scaffold notes.

## Out of scope (Pass 1)

Net worth, insights, and analytics are not implemented yet.