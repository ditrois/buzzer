package dashboard

import (
	"app/actions"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	u := models.CurrentUser(r)
	if u.Role == "admin" {
		return web.Redirect("/admin")
	}
	query := model.Query[models.Campaign]()
	if u.Role == "brand" {
		query = query.WhereEq("brand_id", u.ID)
	} else {
		query = query.WhereEq("status", "active").WhereGe("end_date", actions.Today(r))
	}
	campaigns, err := query.OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	claims, err := model.Query[models.Claim]().WhereEq("user_id", u.ID).With("campaign").OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	memberships, err := model.Query[models.Membership]().WhereEq("user_id", u.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := model.Query[models.LedgerEntry]().WhereEq("user_id", u.ID).OrderByDesc("id").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if campaigns == nil {
		campaigns = []models.Campaign{}
	}
	if claims == nil {
		claims = []models.Claim{}
	}
	if memberships == nil {
		memberships = []models.Membership{}
	}
	if ledger == nil {
		ledger = []models.LedgerEntry{}
	}
	type Stats struct {
		ActiveCampaigns int64 `json:"active_campaigns"`
		JoinedCampaigns int64 `json:"joined_campaigns"`
		Spent           int64 `json:"spent"`
		ApprovedViews   int64 `json:"approved_views"`
		Earned          int64 `json:"earned"`
	}
	stats, err := db.Select[Stats](r, `select
 (select count(*) from campaigns where brand_id=? and status='active') as active_campaigns,
 (select count(*) from memberships where user_id=?) as joined_campaigns,
 (select coalesce(sum(spent),0) from campaigns where brand_id=?) as spent,
 (select coalesce(sum(approved_views),0) from submissions where user_id=?) as approved_views,
 (select coalesce(sum(paid_amount),0) from submissions where user_id=?) as earned`, u.ID, u.ID, u.ID, u.ID, u.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Dashboard", inertia.Props{"stats": stats[0], "campaigns": campaigns, "claims": claims, "memberships": memberships, "ledger": ledger})
}
