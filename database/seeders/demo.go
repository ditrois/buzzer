package seeders

import (
	"app/actions"
	"app/models"
	"app/services"
	"context"
	"fmt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
)

func demo(ctx context.Context) error {
	if !services.From(ctx).Demo {
		return nil
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		users := map[string]models.User{}
		for _, role := range []string{"admin", "brand", "creator"} {
			email := role + "@buzzer.test"
			existing, err := model.Query[models.User]().WhereEq("email", email).Get(ctx)
			if err != nil {
				return err
			}
			if len(existing) > 0 {
				if !existing[0].IsDemo {
					return fmt.Errorf("refusing to replace an existing non-demo account")
				}
				users[role] = existing[0]
				continue
			}
			password, err := hash.Make(ctx, "DemoBuzzer12345!")
			if err != nil {
				return err
			}
			u := models.User{Name: "Demo " + role, Email: email, Password: password, Role: role, IsDemo: true}
			if err := model.Create(ctx, &u); err != nil {
				return err
			}
			users[role] = u
		}
		brand := users["brand"]
		admin := users["admin"]
		ledger, err := model.Query[models.LedgerEntry]().WhereEq("reference", "demo:opening").Get(ctx)
		if err != nil {
			return err
		}
		if len(ledger) == 0 {
			if _, err := db.Exec(ctx, "update users set balance=balance+5000000 where id=?", brand.ID); err != nil {
				return err
			}
			if err := model.Create(ctx, &models.LedgerEntry{UserID: brand.ID, Amount: 5000000, Description: "SALDO SIMULASI DEMO — bukan uang nyata", Reference: "demo:opening"}); err != nil {
				return err
			}
		}
		samples := []struct {
			title, brand, category, platform string
			cpm                              int64
		}{{"Demo — Satu lagu, banyak cerita", "Studio Langit", "Musik", "tiktok", 5000}, {"Demo — Cerita di balik secangkir kopi", "Ruang Kopi", "Brand", "instagram", 7000}, {"Demo — Ekspresikan gayamu", "Sore Studio", "Lifestyle", "tiktok", 4000}, {"Demo — Ruang kreatif akhir pekan", "Ruang Bersama", "Event", "threads", 6000}}
		for _, s := range samples {
			existing, err := model.Query[models.Campaign]().WhereEq("brand_id", brand.ID).WhereEq("title", s.title).Get(ctx)
			if err != nil {
				return err
			}
			if len(existing) > 0 {
				continue
			}
			c := models.Campaign{BrandID: brand.ID, Title: s.title, BrandName: s.brand, Category: s.category, Platform: s.platform, Brief: "KAMPANYE SIMULASI LOKAL — bukan penawaran komersial.\n\nBuat cerita orisinal dengan pembuka yang menarik. Gunakan materi yang hak penggunaannya Anda miliki. Tampilkan disclosure bahwa konten ini berbayar.\n\nTidak diperbolehkan: pembelian views, bot, penggunaan ulang konten orang lain, atau klaim yang tidak sesuai bukti analitik.\n\nKirim tautan postingan dan rekaman analitik milik akun Anda. Admin memeriksa views sebelum menyetujui pendapatan.", Hashtags: "#BuzzerDemo #KontenBerbayar", CPM: s.cpm, Budget: 500000, MinViews: 1000, MaxPerVideo: 200000, Status: "draft", EndDate: date.Now(ctx).AddDate(0, 1, 0).Format("2006-01-02")}
			if err := model.Create(ctx, &c); err != nil {
				return err
			}
			if err := actions.PublishCampaign(ctx, &brand, c.ID); err != nil {
				return err
			}
			if err := actions.CampaignStatus(ctx, &admin, c.ID, "active", ""); err != nil {
				return err
			}
		}
		return nil
	})
}
