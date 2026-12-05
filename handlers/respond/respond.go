package respond

import (
	"app/actions"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Fail(err error) *web.Response {
	var invalid actions.Invalid
	if errors.As(err, &invalid) {
		return web.Invalid("request", invalid.Error())
	}
	if db.IsUniqueViolation(err) {
		return web.Invalid("request", "Data atau referensi ini sudah digunakan. Periksa kembali sebelum mengirim ulang.")
	}
	return web.Fail(err)
}
func Done(r *web.Request, path, message string) *web.Response {
	inertia.Flash(r, "success", message)
	return web.Redirect(path)
}
