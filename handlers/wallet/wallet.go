package wallet

import (
	"app/models"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	u := models.CurrentUser(r)
	ledger, err := model.Query[models.LedgerEntry]().WhereEq("user_id", u.ID).OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	deposits, err := model.Query[models.Deposit]().WhereEq("user_id", u.ID).OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	withdrawals, err := model.Query[models.Withdrawal]().WhereEq("user_id", u.ID).OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	banks, err := model.Query[models.BankSetting]().WhereEq("key", "bank").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var bank *models.BankSetting
	if len(banks) > 0 {
		bank = &banks[0]
	}
	if ledger == nil {
		ledger = []models.LedgerEntry{}
	}
	if deposits == nil {
		deposits = []models.Deposit{}
	}
	if withdrawals == nil {
		withdrawals = []models.Withdrawal{}
	}
	return inertia.Render("Wallet/Index", inertia.Props{"ledger": ledger, "deposits": deposits, "withdrawals": withdrawals, "bank": bank})
}
