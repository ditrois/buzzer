package accounts

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"strings"
)

type Input struct {
	Platform string      `json:"platform"`
	Handle   string      `json:"handle"`
	Proof    *web.Upload `json:"proof"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Platform, rule.Required, rule.In("tiktok", "instagram", "threads")), rule.Field(&f.Handle, rule.Required, rule.Max(32)), rule.Field(&f.Proof, rule.Required, rule.Mimes("png", "jpg", "jpeg", "webp", "mp4", "webm"), rule.Max(51200)))
}
func Index(r *web.Request) *web.Response {
	accounts, err := model.Query[models.SocialAccount]().WhereEq("user_id", models.CurrentUser(r).ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if accounts == nil {
		accounts = []models.SocialAccount{}
	}
	return inertia.Render("Accounts/Index", inertia.Props{"accounts": accounts})
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	handle := strings.ToLower(strings.TrimPrefix(f.Handle, "@"))
	profile, err := actions.Profile(f.Platform, handle)
	if err != nil {
		return respond.Fail(err)
	}
	u := models.CurrentUser(r)
	evidence, err := actions.Evidence(r, u.ID, f.Proof)
	if err != nil {
		return web.Fail(err)
	}
	account := models.SocialAccount{UserID: u.ID, Platform: f.Platform, Handle: handle, ProfileURL: profile, EvidenceID: evidence.ID, Status: "pending"}
	if err := model.Create(r, &account); err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, "/accounts", "Akun diajukan untuk pemeriksaan kepemilikan oleh admin.")
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	account, err := model.Query[models.SocialAccount]().WhereEq("user_id", models.CurrentUser(r).ID).Find(r, r.PathValue("account"))
	if err != nil {
		return web.Fail(err)
	}
	if account.Status != "rejected" {
		return web.Invalid("request", "Akun ini tidak memerlukan pengajuan ulang.")
	}
	evidence, err := actions.Evidence(r, account.UserID, f.Proof)
	if err != nil {
		return web.Fail(err)
	}
	result, err := db.Exec(r, "update social_accounts set evidence_id=?, status='pending', note='' where id=? and status='rejected'", evidence.ID, account.ID)
	if err != nil {
		return web.Fail(err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return web.Fail(err)
	}
	if n != 1 {
		return web.Invalid("request", "Status akun sudah berubah.")
	}
	return respond.Done(r, "/accounts", "Bukti baru diajukan untuk review ulang.")
}
