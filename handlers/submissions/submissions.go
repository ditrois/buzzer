package submissions

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	CampaignID int64       `json:"campaign_id"`
	AccountID  int64       `json:"account_id"`
	PostURL    string      `json:"post_url"`
	Views      int64       `json:"views"`
	Proof      *web.Upload `json:"proof"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CampaignID, rule.Required, rule.Min(1)), rule.Field(&f.AccountID, rule.Required, rule.Min(1)), rule.Field(&f.PostURL, rule.Required, rule.Max(1000)), rule.Field(&f.Views, rule.Required, rule.Min(1), rule.Max(1000000000)), rule.Field(&f.Proof, rule.Required, rule.Mimes("png", "jpg", "jpeg", "webp", "mp4", "webm"), rule.Max(51200)))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.NewSubmission(r, models.CurrentUser(r), f.CampaignID, f.AccountID, f.Views, f.PostURL, f.Proof); err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, "/submissions", "Konten dan klaim views dikirim untuk review.")
}
func Index(r *web.Request) *web.Response {
	u := models.CurrentUser(r)
	submissions, err := model.Query[models.Submission]().WhereEq("user_id", u.ID).With("campaign").OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	claims, err := model.Query[models.Claim]().WhereEq("user_id", u.ID).OrderByDesc("id").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if submissions == nil {
		submissions = []models.Submission{}
	}
	if claims == nil {
		claims = []models.Claim{}
	}
	return inertia.Render("Submissions/Index", inertia.Props{"submissions": submissions, "claims": claims})
}
