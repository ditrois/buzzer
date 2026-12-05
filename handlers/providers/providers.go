package providers

import (
	"app/models"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"net/http"
	"strings"
	"unicode/utf8"
)

type Filters struct {
	Q      string `json:"q"`
	Budget int64  `json:"budget"`
	Sort   string `json:"sort"`
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Sort: "price"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	filters.Q = strings.TrimSpace(filters.Q)
	if utf8.RuneCountInString(filters.Q) > 100 || filters.Budget < 0 || filters.Budget > 1000000000 {
		return web.Abort(http.StatusBadRequest)
	}
	query := model.Query[models.Provider]()
	if filters.Q != "" {
		query = query.WhereLike("name", "%"+strings.NewReplacer("%", "", "_", "").Replace(filters.Q)+"%", false)
	}
	if filters.Budget > 0 {
		query = query.WhereLe("price", filters.Budget)
	}
	switch filters.Sort {
	case "name":
		query = query.OrderBy("name")
	case "price":
		query = query.OrderBy("price")
	default:
		return web.Abort(http.StatusBadRequest)
	}
	providers, err := query.OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if providers == nil {
		providers = []models.Provider{}
	}
	head.Merge(r, head.Head{Title: "Jasa posting TikTok", Description: "Bandingkan paket posting TikTok, harga, dan sumber penawarannya."})
	return inertia.Render("Providers/Index", inertia.Props{"providers": providers, "filters": filters})
}
