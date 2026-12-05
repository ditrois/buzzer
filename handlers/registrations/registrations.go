package registrations

import (
	"app/handlers/respond"
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Register struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)), rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254), model.Unique[models.User]()), rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password, rule.Confirmed), rule.Field(&f.Role, rule.Required, rule.In("creator", "brand")))
}
func Create(r *web.Request) *web.Response { return inertia.Render("Auth/Register", nil) }
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}
	password, err := hash.Make(r, f.Password)
	if err != nil {
		return web.Fail(err)
	}
	u := models.User{Name: f.Name, Email: f.Email, Password: password, Role: f.Role}
	if err := model.Create(r, &u); err != nil {
		return respond.Fail(err)
	}
	if err := auth.Login(r, &u, false); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/dashboard")
}
