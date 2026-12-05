package reports

import (
	"app/models"
	"bytes"
	"encoding/csv"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	u := models.CurrentUser(r)
	if u.Role != "admin" && c.BrandID != u.ID {
		return web.Abort(404)
	}
	type Row struct {
		PostURL       string `json:"post_url"`
		ApprovedViews int64  `json:"approved_views"`
		PaidAmount    int64  `json:"paid_amount"`
		Creator       string `json:"creator"`
	}
	rows, err := db.Select[Row](r, "select s.post_url, s.approved_views, s.paid_amount, u.name as creator from submissions s join users u on u.id=s.user_id where s.campaign_id=? order by s.id", c.ID)
	if err != nil {
		return web.Fail(err)
	}
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	_ = writer.Write([]string{"Creator", "URL", "Verified views", "Paid IDR"})
	for _, row := range rows {
		_ = writer.Write([]string{safe(row.Creator), safe(row.PostURL), fmt.Sprint(row.ApprovedViews), fmt.Sprint(row.PaidAmount)})
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return web.Fail(err)
	}
	return web.Text(buffer.String()).WithHeader("Content-Type", "text/csv; charset=utf-8").WithHeader("Content-Disposition", fmt.Sprintf("attachment; filename=campaign-%d.csv", c.ID))
}
func safe(s string) string {
	if len(s) > 0 && (s[0] == '=' || s[0] == '+' || s[0] == '-' || s[0] == '@' || s[0] == '\t' || s[0] == '\r') {
		return "'" + s
	}
	return s
}
