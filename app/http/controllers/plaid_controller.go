package controllers

import (
	"github.com/goravel/framework/contracts/http"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/services/plaid"
)

type PlaidController struct {
	link *plaid.LinkService
}

func NewPlaidController() *PlaidController {
	return &PlaidController{link: plaid.NewLinkService()}
}

func (r *PlaidController) LinkPage(ctx http.Context) http.Response {
	return ctx.Response().View().Make("plaid_link.tmpl", map[string]any{})
}

func (r *PlaidController) CreateLinkToken(ctx http.Context) http.Response {
	token, err := r.link.CreateLinkToken(ctx.Context())
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{
			"error": err.Error(),
		})
	}
	return ctx.Response().Json(http.StatusOK, map[string]any{
		"link_token": token,
	})
}

func (r *PlaidController) ExchangePublicToken(ctx http.Context) http.Response {
	var body struct {
		PublicToken string `json:"public_token"`
	}
	if err := ctx.Request().Bind(&body); err != nil || body.PublicToken == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error": "public_token is required",
		})
	}

	item, err := r.link.ExchangePublicToken(ctx.Context(), body.PublicToken)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{
			"error": err.Error(),
		})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"item_id":       item.ID,
		"plaid_item_id": item.PlaidItemID,
	})
}