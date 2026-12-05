package actions

import (
	"app/models"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
	"net/url"
	"regexp"
	"strings"
)

func Evidence(ctx context.Context, userID int64, file *web.Upload) (models.Evidence, error) {
	path, err := file.Store(ctx, storage.Use("local"), "evidence")
	if err != nil {
		return models.Evidence{}, err
	}
	e := models.Evidence{UserID: userID, Path: path, Name: file.Name}
	err = model.Create(ctx, &e)
	return e, err
}
func Profile(platform, handle string) (string, error) {
	if !regexp.MustCompile(`^[a-zA-Z0-9_.]{2,32}$`).MatchString(handle) {
		return "", Invalid("Username hanya boleh berisi 2–32 huruf, angka, titik, atau garis bawah.")
	}
	switch platform {
	case "tiktok":
		return "https://www.tiktok.com/@" + handle, nil
	case "instagram":
		return "https://www.instagram.com/" + handle + "/", nil
	case "threads":
		return "https://www.threads.com/@" + handle, nil
	}
	return "", Invalid("Platform tidak didukung.")
}
func CanonicalPost(platform, handle, raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return "", Invalid("Gunakan tautan HTTPS langsung ke postingan.")
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	path := strings.TrimRight(u.Path, "/")
	valid := false
	switch platform {
	case "tiktok":
		valid = host == "tiktok.com" && regexp.MustCompile(`^/@`+regexp.QuoteMeta(handle)+`/video/[0-9]+$`).MatchString(path)
	case "instagram":
		valid = host == "instagram.com" && regexp.MustCompile(`^/(reel|p)/[A-Za-z0-9_-]+$`).MatchString(path)
	case "threads":
		valid = (host == "threads.com" || host == "threads.net") && regexp.MustCompile(`^/@`+regexp.QuoteMeta(handle)+`/post/[A-Za-z0-9_-]+$`).MatchString(path)
		host = "threads.com"
	}
	if !valid {
		return "", Invalid("Tautan tidak sesuai platform/akun terverifikasi. Gunakan URL postingan asli, bukan short link.")
	}
	return "https://www." + host + path, nil
}
func NewSubmission(ctx context.Context, user *models.User, campaignID, accountID, views int64, rawURL string, proof *web.Upload) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		c, err := model.Find[models.Campaign](ctx, campaignID)
		if err != nil {
			return err
		}
		if c.Status != "active" || c.EndDate < Today(ctx) || c.Spent >= c.Budget {
			return Invalid("Kampanye sudah berakhir atau anggaran habis.")
		}
		memberships, err := model.Query[models.Membership]().WhereEq("campaign_id", c.ID).WhereEq("user_id", user.ID).Get(ctx)
		if err != nil {
			return err
		}
		if len(memberships) == 0 {
			return Invalid("Bergabung ke kampanye terlebih dahulu.")
		}
		account, err := model.Query[models.SocialAccount]().WhereEq("user_id", user.ID).WhereEq("status", "verified").Find(ctx, accountID)
		if err != nil {
			return err
		}
		if account.Platform != c.Platform {
			return Invalid("Platform akun harus sama dengan kampanye.")
		}
		canonical, err := CanonicalPost(c.Platform, account.Handle, rawURL)
		if err != nil {
			return err
		}
		sub := models.Submission{CampaignID: c.ID, UserID: user.ID, SocialAccountID: account.ID, PostURL: canonical}
		if err := model.Create(ctx, &sub); err != nil {
			return err
		}
		return NewClaim(ctx, user, sub.ID, views, proof)
	})
}
func NewClaim(ctx context.Context, user *models.User, submissionID, views int64, proof *web.Upload) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		sub, err := model.Query[models.Submission]().WhereEq("user_id", user.ID).Find(ctx, submissionID)
		if err != nil {
			return err
		}
		c, err := model.Find[models.Campaign](ctx, sub.CampaignID)
		if err != nil {
			return err
		}
		if c.Status != "active" || c.EndDate < Today(ctx) || views <= sub.ApprovedViews || views < c.MinViews || views > 1000000000 {
			return Invalid("Kampanye tidak aktif atau total views belum memenuhi syarat klaim baru.")
		}
		if sub.PaidAmount >= c.MaxPerVideo {
			return Invalid("Pendapatan video sudah mencapai batas kampanye.")
		}
		existing, err := model.Query[models.Claim]().WhereEq("submission_id", sub.ID).WhereEq("status", "pending").Get(ctx)
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			return Invalid("Klaim sebelumnya masih menunggu review.")
		}
		evidence, err := Evidence(ctx, user.ID, proof)
		if err != nil {
			return err
		}
		return model.Create(ctx, &models.Claim{SubmissionID: sub.ID, CampaignID: c.ID, UserID: user.ID, TotalViews: views, EvidenceID: evidence.ID, Status: "pending"})
	})
}
