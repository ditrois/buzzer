package campaignstatus

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In("review", "active", "paused", "closed", "rejected")), rule.Field(&f.Note, rule.Max(2000)))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r)
	if actor.Role != "admin" && (actor.Role != "brand" || c.BrandID != actor.ID) {
		return web.Abort(404)
	}
	if f.Status == "review" {
		err = actions.PublishCampaign(r, actor, c.ID)
	} else {
		err = actions.CampaignStatus(r, actor, c.ID, f.Status, f.Note)
	}
	if err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, "/dashboard", "Status kampanye diperbarui.")
}
