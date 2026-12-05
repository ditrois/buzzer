package actions

import (
	"app/models"
	"context"
	"database/sql"
	"fmt"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Invalid string

func (e Invalid) Error() string { return string(e) }

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return Invalid("Permintaan sudah diproses, saldo tidak cukup, atau status telah berubah.")
	}
	return nil
}
func entry(ctx context.Context, userID, amount int64, reference, description string) error {
	return model.Create(ctx, &models.LedgerEntry{UserID: userID, Amount: amount, Reference: reference, Description: description})
}
func Audit(ctx context.Context, actorID int64, action, details string) error {
	return model.Create(ctx, &models.AuditLog{ActorID: actorID, Action: action, Details: details})
}

func PublishCampaign(ctx context.Context, actor *models.User, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		c, err := model.Query[models.Campaign]().WhereEq("brand_id", actor.ID).Find(ctx, id)
		if err != nil {
			return err
		}
		if actor.Role != "brand" || c.Status != "draft" || c.EndDate < Today(ctx) {
			return Invalid("Hanya draft kampanye milik brand yang dapat diajukan.")
		}
		if err := changed(db.Exec(ctx, "update campaigns set status = 'review' where id = ? and status = 'draft'", id)); err != nil {
			return err
		}
		if err := changed(db.Exec(ctx, "update users set balance = balance - ? where id = ? and balance >= ?", c.Budget, actor.ID, c.Budget)); err != nil {
			return err
		}
		if err := entry(ctx, actor.ID, -c.Budget, fmt.Sprintf("campaign:%d:reserve", id), "Anggaran kampanye: "+c.Title); err != nil {
			return err
		}
		return Audit(ctx, actor.ID, "campaign.submitted", fmt.Sprint(id))
	})
}

func CampaignStatus(ctx context.Context, actor *models.User, id int64, next, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		c, err := model.Find[models.Campaign](ctx, id)
		if err != nil {
			return err
		}
		admin := actor.Role == "admin"
		if next == "active" && c.EndDate < Today(ctx) {
			return Invalid("Tanggal akhir kampanye sudah lewat.")
		}
		if !admin && (actor.Role != "brand" || c.BrandID != actor.ID) {
			return Invalid("Kampanye bukan milik Anda.")
		}
		allowed := (admin && c.Status == "review" && (next == "active" || next == "rejected")) || (!admin && c.Status == "active" && next == "paused") || (!admin && c.Status == "paused" && next == "active") || ((c.Status == "active" || c.Status == "paused" || c.Status == "review") && next == "closed")
		if !allowed {
			return Invalid("Perubahan status kampanye tidak tersedia.")
		}
		if next == "closed" {
			pending, err := model.Query[models.Claim]().WhereEq("campaign_id", id).WhereEq("status", "pending").Limit(1).Get(ctx)
			if err != nil {
				return err
			}
			if len(pending) > 0 {
				return Invalid("Jeda kampanye dan tunggu admin menyelesaikan klaim pending sebelum menutup dan mengembalikan sisa anggaran.")
			}
		}
		if (next == "rejected") && note == "" {
			return Invalid("Tulis alasan penolakan.")
		}
		if err := changed(db.Exec(ctx, "update campaigns set status = ?, review_note = ? where id = ? and status = ?", next, note, id, c.Status)); err != nil {
			return err
		}
		if next == "closed" || next == "rejected" {
			refund := c.Budget - c.Spent
			if _, err := db.Exec(ctx, "update users set balance = balance + ? where id = ?", refund, c.BrandID); err != nil {
				return err
			}
			if err := entry(ctx, c.BrandID, refund, fmt.Sprintf("campaign:%d:refund", id), "Pengembalian sisa anggaran: "+c.Title); err != nil {
				return err
			}

		}
		return Audit(ctx, actor.ID, "campaign."+next, fmt.Sprint(id))
	})
}

func ReviewClaim(ctx context.Context, actor *models.User, id, views int64, approve bool, note string) error {
	if actor.Role != "admin" {
		return Invalid("Hanya admin dapat memverifikasi klaim.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		claim, err := model.Find[models.Claim](ctx, id)
		if err != nil {
			return err
		}
		status := "rejected"
		if approve {
			status = "approved"
		}
		if !approve && note == "" {
			return Invalid("Alasan penolakan wajib diisi.")
		}
		if err := changed(db.Exec(ctx, "update claims set status = ?, note = ? where id = ? and status = 'pending'", status, note, id)); err != nil {
			return err
		}
		if !approve {
			return Audit(ctx, actor.ID, "claim.rejected", fmt.Sprint(id))
		}
		sub, err := model.Find[models.Submission](ctx, claim.SubmissionID)
		if err != nil {
			return err
		}
		c, err := model.Find[models.Campaign](ctx, claim.CampaignID)
		if err != nil {
			return err
		}
		if (c.Status != "active" && c.Status != "paused") || views > claim.TotalViews || views <= sub.ApprovedViews || views < c.MinViews || views > 1000000000 {
			return Invalid("Views terverifikasi tidak sesuai atau kampanye sudah ditutup.")
		}
		total := min(views*c.CPM/1000, c.MaxPerVideo)
		amount := total - sub.PaidAmount
		if amount <= 0 {
			return Invalid("Tidak ada pendapatan baru setelah batas per video diterapkan.")
		}
		if err := changed(db.Exec(ctx, "update campaigns set spent = spent + ? where id = ? and spent + ? <= budget and status in ('active', 'paused')", amount, c.ID, amount)); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update submissions set approved_views = ?, paid_amount = paid_amount + ? where id = ?", views, amount, sub.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update claims set verified_views = ?, paid_amount = ? where id = ?", views, amount, id); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update users set balance = balance + ? where id = ?", amount, sub.UserID); err != nil {
			return err
		}
		if err := entry(ctx, sub.UserID, amount, fmt.Sprintf("claim:%d", id), "Pendapatan konten: "+c.Title); err != nil {
			return err
		}
		return Audit(ctx, actor.ID, "claim.approved", fmt.Sprintf("claim=%d views=%d amount=%d", id, views, amount))
	})
}

func ReviewDeposit(ctx context.Context, actor *models.User, id int64, approve bool, reference, note string) error {
	if actor.Role != "admin" {
		return Invalid("Hanya admin dapat mengonfirmasi transfer.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		d, err := model.Find[models.Deposit](ctx, id)
		if err != nil {
			return err
		}
		status := "rejected"
		if approve {
			status = "approved"
			if reference == "" {
				return Invalid("Referensi mutasi bank wajib diisi setelah uang benar-benar diterima.")
			}
		} else if note == "" {
			return Invalid("Alasan penolakan wajib diisi.")
		}
		var ref *string
		if approve {
			ref = &reference
		}
		if err := changed(db.Exec(ctx, "update deposits set status = ?, reference = ?, note = ? where id = ? and status = 'pending'", status, ref, note, id)); err != nil {
			return err
		}
		if approve {
			if _, err := db.Exec(ctx, "update users set balance = balance + ? where id = ?", d.Amount, d.UserID); err != nil {
				return err
			}
			if err := entry(ctx, d.UserID, d.Amount, fmt.Sprintf("deposit:%d", id), "Top up transfer manual"); err != nil {
				return err
			}
		}
		return Audit(ctx, actor.ID, "deposit."+status, fmt.Sprint(id))
	})
}

type Destination struct {
	Bank   string `json:"bank"`
	Number string `json:"number"`
	Holder string `json:"holder"`
}

func RequestWithdrawal(ctx context.Context, actor *models.User, amount int64, destination Destination) error {
	if actor.Role != "creator" || amount < 50000 || amount > 1000000000 {
		return Invalid("Minimum penarikan kreator Rp50.000.")
	}
	encrypted, err := crypt.Encrypt(ctx, destination)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := changed(db.Exec(ctx, "update users set balance = balance - ? where id = ? and balance >= ?", amount, actor.ID, amount)); err != nil {
			return err
		}
		w := models.Withdrawal{UserID: actor.ID, Amount: amount, Destination: encrypted, Preview: destination.Bank + " ••••" + destination.Number[max(0, len(destination.Number)-4):], Status: "pending"}
		if err := model.Create(ctx, &w); err != nil {
			return err
		}
		if err := entry(ctx, actor.ID, -amount, fmt.Sprintf("withdrawal:%d:reserve", w.ID), "Dana ditahan untuk penarikan"); err != nil {
			return err
		}
		return Audit(ctx, actor.ID, "withdrawal.requested", fmt.Sprint(w.ID))
	})
}
func ReviewWithdrawal(ctx context.Context, actor *models.User, id int64, paid bool, reference, note string) error {
	if actor.Role != "admin" {
		return Invalid("Hanya admin dapat mengonfirmasi penarikan.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		w, err := model.Find[models.Withdrawal](ctx, id)
		if err != nil {
			return err
		}
		status := "rejected"
		if paid {
			status = "paid"
			if reference == "" {
				return Invalid("Isi referensi bank hanya setelah transfer berhasil.")
			}
		} else if note == "" {
			return Invalid("Alasan penolakan wajib diisi.")
		}
		var ref *string
		if paid {
			ref = &reference
		}
		if err := changed(db.Exec(ctx, "update withdrawals set status = ?, reference = ?, note = ? where id = ? and status = 'pending'", status, ref, note, id)); err != nil {
			return err
		}
		if !paid {
			if _, err := db.Exec(ctx, "update users set balance = balance + ? where id = ?", w.Amount, w.UserID); err != nil {
				return err
			}
			if err := entry(ctx, w.UserID, w.Amount, fmt.Sprintf("withdrawal:%d:refund", id), "Pengembalian penarikan ditolak"); err != nil {
				return err
			}
		}
		return Audit(ctx, actor.ID, "withdrawal."+status, fmt.Sprint(id))
	})
}
