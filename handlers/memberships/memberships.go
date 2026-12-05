package memberships

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"fmt"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if c.Status != "active" || c.EndDate < actions.Today(r) || c.Spent >= c.Budget {
		return web.Invalid("request", "Kampanye sudah berakhir atau tidak menerima peserta.")
	}
	member := models.Membership{CampaignID: c.ID, UserID: models.CurrentUser(r).ID}
	if err := model.Create(r, &member); err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, fmt.Sprintf("/campaigns/%d", c.ID), "Anda bergabung. Baca brief dan kirim konten yang sesuai.")
}
