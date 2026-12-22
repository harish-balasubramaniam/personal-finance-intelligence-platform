package config

import (
	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/facades"
)

func init() {
	config := facades.Config()
	config.Add("plaid", map[string]any{
		"client_id":   config.Env("PLAID_CLIENT_ID", ""),
		"secret":      config.Env("PLAID_SECRET", ""),
		"environment": config.Env("PLAID_ENV", "sandbox"),
		// Default end-user id for Link tokens in sandbox / single-tenant pass 1.
		"link_user_id": config.Env("PLAID_LINK_USER_ID", "pfip-default-user"),
	})
}