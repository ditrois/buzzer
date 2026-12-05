package deposits

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Amount int64       `json:"amount"`
	Proof  *web.Upload `json:"proof"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required, rule.Min(50000), rule.Max(1000000000)), rule.Field(&f.Proof, rule.Required, rule.Mimes("png", "jpg", "jpeg", "webp", "pdf"), rule.Max(10240)))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	banks, err := model.Query[models.BankSetting]().WhereEq("key", "bank").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(banks) == 0 {
		return web.Invalid("request", "Rekening penerima belum diatur admin. Jangan transfer terlebih dahulu.")
	}
	u := models.CurrentUser(r)
	evidence, err := actions.Evidence(r, u.ID, f.Proof)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &models.Deposit{UserID: u.ID, Amount: f.Amount, EvidenceID: evidence.ID, Status: "pending"}); err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, "/wallet", "Bukti transfer diterima. Saldo bertambah setelah mutasi bank dikonfirmasi admin.")
}
