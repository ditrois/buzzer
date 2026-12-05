package passwords

import (
	"app/handlers/respond"
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Forgot struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Forgot) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type Reset struct {
	Email    string `json:"email" transform:"lowercase"`
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (f *Reset) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email), rule.Field(&f.Token, rule.Required), rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password, rule.Confirmed))
}
func Create(r *web.Request) *web.Response { return inertia.Render("Auth/Forgot", nil) }
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Forgot]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.SendResetLink[models.User](r, f.Email); err != nil {
		return web.Fail(err)
	}
	return respond.Done(r, "/forgot-password", "Jika email terdaftar, tautan reset akan dikirim.")
}
func Edit(r *web.Request) *web.Response {
	return inertia.Render("Auth/Reset", inertia.Props{"token": r.PathValue("token"), "email": r.URL.Query().Get("email")})
}
func Update(r *web.Request) *web.Response {
	f, err := r.Validate[Reset]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := auth.ResetPassword[models.User](r, f.Email, f.Token, f.Password); err != nil {
		return web.Fail(err)
	}
	return respond.Done(r, "/login", "Kata sandi diperbarui. Silakan masuk kembali.")
}
