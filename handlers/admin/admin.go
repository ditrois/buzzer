package admin

import (
	"app/actions"
	"app/handlers/respond"
	"app/models"
	"context"
	"fmt"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Payout struct {
	Withdrawal  models.Withdrawal   `json:"withdrawal"`
	Destination actions.Destination `json:"destination"`
}

func Index(r *web.Request) *web.Response {
	campaigns, err := model.Query[models.Campaign]().WhereEq("status", "review").OrderBy("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	claims, err := model.Query[models.Claim]().WhereEq("status", "pending").With("submission", "campaign").OrderBy("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	accounts, err := model.Query[models.SocialAccount]().WhereEq("status", "pending").OrderBy("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	deposits, err := model.Query[models.Deposit]().WhereEq("status", "pending").OrderBy("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	withdrawals, err := model.Query[models.Withdrawal]().WhereEq("status", "pending").OrderBy("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	payouts := []Payout{}
	for _, w := range withdrawals {
		destination, err := crypt.Decrypt[actions.Destination](r, w.Destination)
		if err != nil {
			return web.Fail(err)
		}
		payouts = append(payouts, Payout{Withdrawal: w, Destination: destination})
	}
	logs, err := model.Query[models.AuditLog]().OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	users, err := model.Query[models.User]().OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	banks, err := model.Query[models.BankSetting]().WhereEq("key", "bank").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var bank *models.BankSetting
	if len(banks) > 0 {
		bank = &banks[0]
	}
	if campaigns == nil {
		campaigns = []models.Campaign{}
	}
	if claims == nil {
		claims = []models.Claim{}
	}
	if accounts == nil {
		accounts = []models.SocialAccount{}
	}
	if deposits == nil {
		deposits = []models.Deposit{}
	}
	if logs == nil {
		logs = []models.AuditLog{}
	}
	return inertia.Render("Admin/Index", inertia.Props{"campaigns": campaigns, "claims": claims, "accounts": accounts, "deposits": deposits, "payouts": payouts, "logs": logs, "users": users, "bank": bank})
}

type Review struct {
	Confirmed bool   `json:"confirmed"`
	Kind      string `json:"kind"`
	ID        int64  `json:"id"`
	Decision  string `json:"decision"`
	Views     int64  `json:"views"`
	Reference string `json:"reference"`
	Note      string `json:"note"`
}

func (f *Review) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Kind, rule.Required, rule.In("campaign", "claim", "account", "deposit", "withdrawal")), rule.Field(&f.ID, rule.Required, rule.Min(1)), rule.Field(&f.Decision, rule.Required, rule.In("approve", "reject")), rule.Field(&f.Views, rule.Min(0), rule.Max(1000000000)), rule.Field(&f.Reference, rule.Max(150)), rule.Field(&f.Note, rule.Max(2000)))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Review]()
	if err != nil {
		return web.Fail(err)
	}
	u := models.CurrentUser(r)
	approve := f.Decision == "approve"
	if approve && (f.Kind == "deposit" || f.Kind == "withdrawal") && !f.Confirmed {
		return web.Invalid("confirmed", "Konfirmasi bahwa mutasi bank sudah diverifikasi.")
	}
	switch f.Kind {
	case "campaign":
		next := "rejected"
		if approve {
			next = "active"
		}
		err = actions.CampaignStatus(r, u, f.ID, next, f.Note)
	case "claim":
		err = actions.ReviewClaim(r, u, f.ID, f.Views, approve, f.Note)
	case "deposit":
		err = actions.ReviewDeposit(r, u, f.ID, approve, f.Reference, f.Note)
	case "withdrawal":
		err = actions.ReviewWithdrawal(r, u, f.ID, approve, f.Reference, f.Note)
	case "account":
		if !approve && f.Note == "" {
			return web.Invalid("note", "Tuliskan alasan penolakan.")
		}
		status := "rejected"
		if approve {
			status = "verified"
		}
		err = db.Transaction(r, func(ctx context.Context) error {
			result, err := db.Exec(ctx, "update social_accounts set status = ?, note = ? where id = ? and status = 'pending'", status, f.Note, f.ID)
			if err != nil {
				return err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if n != 1 {
				return actions.Invalid("Akun sudah diproses.")
			}
			return actions.Audit(ctx, u.ID, "account."+status, fmt.Sprint(f.ID))
		})
	}
	if err != nil {
		return respond.Fail(err)
	}
	return respond.Done(r, "/admin", "Review disimpan dan perubahan saldo dicatat bila berlaku.")
}
