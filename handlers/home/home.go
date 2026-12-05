package home

import (
	"app/actions"
	"app/models"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	campaigns, err := model.Query[models.Campaign]().WhereEq("status", "active").WhereGe("end_date", actions.Today(r)).OrderByDesc("id").Limit(6).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if campaigns == nil {
		campaigns = []models.Campaign{}
	}
	head.Merge(r, head.Head{Title: "Kontenmu punya nilai", Description: "Platform kampanye konten untuk brand dan kreator Indonesia. Buat konten, ajukan views, dapatkan pendapatan terverifikasi."})
	return inertia.Render("Home", inertia.Props{"campaigns": campaigns})
}
