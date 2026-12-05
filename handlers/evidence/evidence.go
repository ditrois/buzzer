package evidence

import (
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	e, err := model.FromRoute[models.Evidence](r, "evidence")
	if err != nil {
		return web.Fail(err)
	}
	u := models.CurrentUser(r)
	if u.Role != "admin" && u.ID != e.UserID {
		return web.Abort(404)
	}
	return web.DiskDownload(storage.Use("local"), e.Path, e.Name)
}
