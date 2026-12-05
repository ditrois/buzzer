package withdrawals

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"regexp"
)

type Input struct {
	Amount int64  `json:"amount"`
	Bank   string `json:"bank"`
	Number string `json:"number"`
	Holder string `json:"holder"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required, rule.Min(50000), rule.Max(1000000000)), rule.Field(&f.Bank, rule.Required, rule.Max(50)), rule.Field(&f.Number, rule.Required, rule.Max(30)), rule.Field(&f.Holder, rule.Required, rule.Max(100)))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if !regexp.MustCompile(`^[0-9]{6,30}$`).MatchString(f.Number) {
		return web.Invalid("number", "Nomor rekening/e-wallet harus 6–30 digit.")
	}
	if err := actions.RequestWithdrawal(r, models.CurrentUser(r), f.Amount, actions.Destination{Bank: f.Bank, Number: f.Number, Holder: f.Holder}); err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, "/wallet", "Permintaan penarikan diterima. Dana ditahan sampai ditransfer atau dikembalikan jika ditolak.")
}
