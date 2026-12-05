package claims

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Views int64       `json:"views"`
	Proof *web.Upload `json:"proof"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Views, rule.Required, rule.Min(1), rule.Max(1000000000)), rule.Field(&f.Proof, rule.Required, rule.Mimes("png", "jpg", "jpeg", "webp", "mp4", "webm"), rule.Max(51200)))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	var id int64
	id, err = r.PathInt("submission")
	if err != nil {
		return web.Abort(404)
	}
	if err := actions.NewClaim(r, models.CurrentUser(r), id, f.Views, f.Proof); err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, "/submissions", "Klaim pertambahan views dikirim. Views yang sudah dibayar tidak akan dibayar ulang.")
}
