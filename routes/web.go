package routes

import (
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/support"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/http/controllers"
	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/facades"
)

func Web() {
	facades.Route().Get("/", func(ctx http.Context) http.Response {
		return ctx.Response().View().Make("welcome.tmpl", map[string]any{
			"version": support.Version,
		})
	})

	facades.Route().Static("public", "./public")

	userController := controllers.NewUserController()
	facades.Route().Get("/users", userController.Index)

	plaidController := controllers.NewPlaidController()
	facades.Route().Get("/plaid/link", plaidController.LinkPage)
	facades.Route().Post("/api/plaid/link/token", plaidController.CreateLinkToken)
	facades.Route().Post("/api/plaid/link/exchange", plaidController.ExchangePublicToken)
}
