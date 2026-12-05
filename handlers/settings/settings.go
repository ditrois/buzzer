package settings

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"regexp"
)

type Input struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BankName, rule.Required, rule.Max(50)), rule.Field(&f.AccountNumber, rule.Required, rule.Max(30)), rule.Field(&f.AccountHolder, rule.Required, rule.Max(100)))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if !regexp.MustCompile(`^[0-9]{6,30}$`).MatchString(f.AccountNumber) {
		return web.Invalid("account_number", "Nomor rekening harus 6–30 digit.")
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		_, err := model.Upsert(ctx, []models.BankSetting{{Key: "bank", BankName: f.BankName, AccountNumber: f.AccountNumber, AccountHolder: f.AccountHolder}}, []string{"key"}, "bank_name", "account_number", "account_holder")
		if err != nil {
			return err
		}
		return actions.Audit(ctx, models.CurrentUser(r).ID, "bank.updated", "Rekening penerima diperbarui")
	})
	if err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, "/admin", "Rekening penerima transfer manual diperbarui.")
}
