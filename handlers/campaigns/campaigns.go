package campaigns

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Filters struct {
	Q        string `json:"q"`
	Platform string `json:"platform"`
	Category string `json:"category"`
}

func Index(r *web.Request) *web.Response {
	f := Filters{}
	if err := r.QueryInto(&f); err != nil {
		return web.Fail(err)
	}
	if len(f.Q) > 100 {
		return web.Abort(400)
	}
	query := model.Query[models.Campaign]().WhereEq("status", "active").WhereGe("end_date", actions.Today(r))
	if f.Q != "" {
		query = query.WhereLike("title", "%"+f.Q+"%", false)
	}
	if f.Platform != "" {
		query = query.WhereEq("platform", f.Platform)
	}
	if f.Category != "" {
		query = query.WhereEq("category", f.Category)
	}
	campaigns, err := query.OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if campaigns == nil {
		campaigns = []models.Campaign{}
	}
	head.Merge(r, head.Head{Title: "Jelajahi kampanye", Description: "Temukan kampanye konten, baca brief, dan dapatkan pendapatan dari views terverifikasi."})
	return inertia.Render("Campaigns/Index", inertia.Props{"campaigns": campaigns, "filters": f})
}
func Show(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	u := models.CurrentUser(r)
	if c.Status != "active" && (u == nil || (u.ID != c.BrandID && u.Role != "admin")) {
		return web.Abort(404)
	}
	var joined bool
	accounts := []models.SocialAccount{}
	if u != nil {
		memberships, err := model.Query[models.Membership]().WhereEq("campaign_id", c.ID).WhereEq("user_id", u.ID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		joined = len(memberships) > 0
		accounts, err = model.Query[models.SocialAccount]().WhereEq("user_id", u.ID).WhereEq("platform", c.Platform).WhereEq("status", "verified").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if accounts == nil {
			accounts = []models.SocialAccount{}
		}
	}
	submissions := []models.Submission{}
	if u != nil && (u.ID == c.BrandID || u.Role == "admin") {
		submissions, err = model.Query[models.Submission]().WhereEq("campaign_id", c.ID).OrderByDesc("id").Limit(200).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if submissions == nil {
			submissions = []models.Submission{}
		}
	}
	return inertia.Render("Campaigns/Show", inertia.Props{"campaign": c, "joined": joined, "accounts": accounts, "submissions": submissions})
}

type Input struct {
	Title       string `json:"title"`
	BrandName   string `json:"brand_name"`
	Category    string `json:"category"`
	Platform    string `json:"platform"`
	Brief       string `json:"brief"`
	AssetURL    string `json:"asset_url"`
	Hashtags    string `json:"hashtags"`
	CPM         int64  `json:"cpm"`
	Budget      int64  `json:"budget"`
	MinViews    int64  `json:"min_views"`
	MaxPerVideo int64  `json:"max_per_video"`
	EndDate     string `json:"end_date"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(120)), rule.Field(&f.BrandName, rule.Required, rule.Max(100)), rule.Field(&f.Category, rule.Required, rule.In("Brand", "Musik", "Properti", "Film", "Lifestyle", "Event")), rule.Field(&f.Platform, rule.Required, rule.In("tiktok", "instagram", "threads")), rule.Field(&f.Brief, rule.Required, rule.Min(30), rule.Max(15000)), rule.Field(&f.AssetURL, rule.Max(1000)), rule.Field(&f.Hashtags, rule.Max(500)), rule.Field(&f.CPM, rule.Required, rule.Min(100), rule.Max(1000000)), rule.Field(&f.Budget, rule.Required, rule.Min(50000), rule.Max(1000000000)), rule.Field(&f.MinViews, rule.Required, rule.Min(100), rule.Max(1000000)), rule.Field(&f.MaxPerVideo, rule.Required, rule.Min(1000), rule.Max(1000000000)), rule.Field(&f.EndDate, rule.Required))
}
func (f Input) Campaign(brandID int64) models.Campaign {
	return models.Campaign{BrandID: brandID, Title: f.Title, BrandName: f.BrandName, Category: f.Category, Platform: f.Platform, Brief: f.Brief, AssetURL: f.AssetURL, Hashtags: f.Hashtags, CPM: f.CPM, Budget: f.Budget, MinViews: f.MinViews, MaxPerVideo: f.MaxPerVideo, EndDate: f.EndDate, Status: "draft"}
}
func Create(r *web.Request) *web.Response {
	return inertia.Render("Campaigns/Edit", inertia.Props{"campaign": nil})
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if message := valid(r, f); message != "" {
		return web.Invalid("request", message)
	}
	c := f.Campaign(models.CurrentUser(r).ID)
	if err := model.Create(r, &c); err != nil {
		return web.Fail(err)
	}
	return respond.Done(r, fmt.Sprintf("/campaigns/%d/edit", c.ID), "Draft tersimpan. Ajukan setelah saldo brand mencukupi.")
}
func Edit(r *web.Request) *web.Response {
	c, err := model.Query[models.Campaign]().WhereEq("brand_id", models.CurrentUser(r).ID).Find(r, r.PathValue("campaign"))
	if err != nil {
		return web.Fail(err)
	}
	if c.Status != "draft" {
		return web.Abort(http.StatusConflict)
	}
	return inertia.Render("Campaigns/Edit", inertia.Props{"campaign": c})
}
func Update(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if message := valid(r, f); message != "" {
		return web.Invalid("request", message)
	}
	c, err := model.Query[models.Campaign]().WhereEq("brand_id", models.CurrentUser(r).ID).Find(r, r.PathValue("campaign"))
	if err != nil {
		return web.Fail(err)
	}
	if c.Status != "draft" {
		return web.Abort(409)
	}
	result, err := db.Exec(r, "update campaigns set title=?, brand_name=?, category=?, platform=?, brief=?, asset_url=?, hashtags=?, cpm=?, budget=?, min_views=?, max_per_video=?, end_date=? where id=? and brand_id=? and status='draft'", f.Title, f.BrandName, f.Category, f.Platform, f.Brief, f.AssetURL, f.Hashtags, f.CPM, f.Budget, f.MinViews, f.MaxPerVideo, f.EndDate, c.ID, c.BrandID)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return web.Fail(err)
	}
	if rows != 1 {
		return web.Abort(409)
	}

	return respond.Done(r, "/dashboard", "Kampanye diperbarui.")
}
func valid(r *web.Request, f Input) string {
	end, err := time.Parse("2006-01-02", f.EndDate)
	if err != nil || end.Format("2006-01-02") < actions.Today(r) {
		return "Pilih tanggal akhir hari ini atau setelahnya."
	}
	if f.MaxPerVideo > f.Budget {
		return "Batas pendapatan per video tidak boleh melebihi anggaran."
	}
	if f.AssetURL != "" {
		u, err := url.Parse(f.AssetURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return "Tautan materi harus berupa HTTPS yang valid."
		}
	}
	if strings.TrimSpace(f.Title) == "" {
		return "Judul wajib diisi."
	}
	return ""
}
