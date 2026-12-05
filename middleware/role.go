package middleware

import (
	"app/models"
	"go.laravel.com/web"
	"net/http"
)

type Role string

func (role Role) Handle(r *web.Request, next web.Next) *web.Response {
	u := models.CurrentUser(r)
	if u == nil || u.Role != string(role) {
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}
