package feature_test

import (
	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"
	"net/url"
	"sync"
	"testing"
)

func role(role string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, u *models.User) { u.Role = role }
}

func TestManualCampaignLifecycle(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	brand := client.Create(factories.User.State(role("brand")))
	creator := client.Create(factories.User.State(role("creator")))
	admin := client.Create(factories.User.State(role("admin")))
	client.ActingAs(&admin).PostJSON("/admin/settings", map[string]any{"bank_name": "Bank Demo", "account_number": "0000000000", "account_holder": "Demo"}).AssertRedirect("/admin")
	client.ActingAs(&brand).Upload("/deposits", url.Values{"amount": {"1000000"}}, webtest.FakeImage("proof", "transfer.png", 20, 20)).AssertRedirect("/wallet")
	deposit, err := model.Query[models.Deposit]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).PostJSON("/admin/reviews", map[string]any{"kind": "deposit", "id": deposit.ID, "decision": "approve", "reference": "DEPOSIT-001", "confirmed": true}).AssertRedirect("/admin")
	client.AssertDatabaseHas("users", db.Values{"id": brand.ID, "balance": 1000000})
	created := client.ActingAs(&brand).PostJSON("/campaigns", map[string]any{"title": "Lagu baru studio", "brand_name": "Studio Demo", "category": "Musik", "platform": "tiktok", "brief": "Buat klip orisinal dengan materi resmi dan tandai sebagai konten berbayar.", "cpm": 5000, "budget": 500000, "min_views": 1000, "max_per_video": 250000, "end_date": "2027-12-31"})
	campaign, err := model.Query[models.Campaign]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	created.AssertRedirect(fmt.Sprintf("/campaigns/%d/edit", campaign.ID))
	client.ActingAs(&brand).PostJSON(fmt.Sprintf("/campaigns/%d/status", campaign.ID), map[string]string{"status": "review"}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("users", db.Values{"id": brand.ID, "balance": 500000})
	client.ActingAs(&admin).PostJSON("/admin/reviews", map[string]any{"kind": "campaign", "id": campaign.ID, "decision": "approve"}).AssertRedirect("/admin")
	client.ActingAs(&creator).Upload("/accounts", url.Values{"platform": {"tiktok"}, "handle": {"kreator"}}, webtest.FakeImage("proof", "profile.png", 20, 20)).AssertRedirect("/accounts")
	account, err := model.Query[models.SocialAccount]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).PostJSON("/admin/reviews", map[string]any{"kind": "account", "id": account.ID, "decision": "approve"}).AssertRedirect("/admin")
	client.ActingAs(&creator).PostJSON(fmt.Sprintf("/campaigns/%d/join", campaign.ID), map[string]any{}).AssertRedirect(fmt.Sprintf("/campaigns/%d", campaign.ID))
	client.ActingAs(&creator).Upload("/submissions", url.Values{"campaign_id": {fmt.Sprint(campaign.ID)}, "account_id": {fmt.Sprint(account.ID)}, "post_url": {"https://www.tiktok.com/@kreator/video/1234567890?tracking=1"}, "views": {"20000"}}, webtest.FakeImage("proof", "analytics.png", 20, 20)).AssertRedirect("/submissions")
	claim, err := model.Query[models.Claim]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).PostJSON("/admin/reviews", map[string]any{"kind": "claim", "id": claim.ID, "decision": "approve", "views": 20000}).AssertRedirect("/admin")
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 100000})
	client.AssertDatabaseHas("campaigns", db.Values{"id": campaign.ID, "spent": 100000})
	client.ActingAs(&creator).PostJSON("/withdrawals", map[string]any{"amount": 100000, "bank": "Bank Demo", "number": "1234567890", "holder": "Kreator"}).AssertRedirect("/wallet")
	withdrawal, err := model.Query[models.Withdrawal]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 0})
	client.ActingAs(&admin).PostJSON("/admin/reviews", map[string]any{"kind": "withdrawal", "id": withdrawal.ID, "decision": "approve", "reference": "PAYOUT-001", "confirmed": true}).AssertRedirect("/admin")
	client.ActingAs(&brand).PostJSON(fmt.Sprintf("/campaigns/%d/status", campaign.ID), map[string]string{"status": "closed"}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("users", db.Values{"id": brand.ID, "balance": 900000})
	client.AssertDatabaseHas("withdrawals", db.Values{"id": withdrawal.ID, "status": "paid"})
	client.ActingAs(&brand).Get(fmt.Sprintf("/campaigns/%d/report", campaign.ID)).AssertOK().AssertSee("20000").AssertSee("100000")
	for _, payload := range []map[string]any{
		{"kind": "deposit", "id": deposit.ID, "decision": "approve", "reference": "DEPOSIT-001", "confirmed": true},
		{"kind": "claim", "id": claim.ID, "decision": "approve", "views": 20000},
		{"kind": "withdrawal", "id": withdrawal.ID, "decision": "approve", "reference": "PAYOUT-001", "confirmed": true},
	} {
		client.ActingAs(&admin).PostJSON("/admin/reviews", payload).AssertStatus(422)
	}
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 0})
	client.AssertDatabaseHas("users", db.Values{"id": brand.ID, "balance": 900000})
	client.AssertDatabaseCount("ledger_entries", 5)
}

func TestRolesAndPrivateEvidence(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	creator := client.Create(factories.User.State(role("creator")))
	brand := client.Create(factories.User.State(role("brand")))
	admin := client.Create(factories.User.State(role("admin")))
	client.Get("/dashboard").AssertRedirect("/login")
	client.ActingAs(&creator).Get("/admin").AssertStatus(403)
	client.ActingAs(&creator).PostJSON("/campaigns", map[string]any{}).AssertStatus(403)
	client.ActingAs(&brand).PostJSON("/withdrawals", map[string]any{}).AssertStatus(403)
	client.ActingAs(&brand).PostJSON("/admin/reviews", map[string]any{}).AssertStatus(403)
	evidence := client.Create(factories.Evidence.State(func(_ *factory.Faker, e *models.Evidence) { e.UserID = creator.ID }))
	client.ActingAs(&brand).Get(fmt.Sprintf("/evidence/%d", evidence.ID)).AssertStatus(404)
	campaign := client.Create(factories.Campaign.State(func(_ *factory.Faker, c *models.Campaign) { c.BrandID = brand.ID }))
	client.ActingAs(&creator).Get(fmt.Sprintf("/campaigns/%d", campaign.ID)).AssertStatus(404)
	client.ActingAs(&creator).Get(fmt.Sprintf("/campaigns/%d/edit", campaign.ID)).AssertStatus(403)
	client.ActingAs(&creator).Get(fmt.Sprintf("/campaigns/%d/report", campaign.ID)).AssertStatus(404)
	client.ActingAs(&admin).Get("/admin").AssertOK().AssertInertia("Admin/Index").AssertPropMissing("users.0.password").AssertPropMissing("users.0.remember_token")
}

func TestWithdrawalReservationRefundAndLimits(t *testing.T) {
	client := tests.New(t)
	creator := client.Create(factories.User.State(role("creator"), func(_ *factory.Faker, u *models.User) { u.Balance = 100000 }))
	admin := client.Create(factories.User.State(role("admin")))
	payload := map[string]any{"amount": 60000, "bank": "Bank Demo", "number": "1234567890", "holder": "Creator"}
	client.ActingAs(&creator).PostJSON("/withdrawals", payload).AssertRedirect("/wallet")
	client.ActingAs(&creator).PostJSON("/withdrawals", payload).AssertStatus(422)
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 40000})
	w, err := model.Query[models.Withdrawal]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&creator).Get("/wallet").AssertOK().AssertInertia("Wallet/Index").AssertPropMissing("withdrawals.0.destination")
	reject := map[string]any{"kind": "withdrawal", "id": w.ID, "decision": "reject", "note": "Nomor rekening tidak sesuai"}
	client.ActingAs(&admin).PostJSON("/admin/reviews", reject).AssertRedirect("/admin")
	client.ActingAs(&admin).PostJSON("/admin/reviews", reject).AssertStatus(422)
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 100000})
}

func TestFinancialApprovalsRequireBankConfirmationAndUniqueReference(t *testing.T) {
	client := tests.New(t)
	brand := client.Create(factories.User.State(role("brand")))
	admin := client.Create(factories.User.State(role("admin")))
	e := client.Create(factories.Evidence.State(func(_ *factory.Faker, e *models.Evidence) { e.UserID = brand.ID }))
	a := client.Create(factories.Deposit.State(func(_ *factory.Faker, d *models.Deposit) { d.UserID = brand.ID; d.EvidenceID = e.ID }))
	b := client.Create(factories.Deposit.State(func(_ *factory.Faker, d *models.Deposit) { d.UserID = brand.ID; d.EvidenceID = e.ID }))
	client.ActingAs(&admin).PostJSON("/admin/reviews", map[string]any{"kind": "deposit", "id": a.ID, "decision": "approve", "reference": "BANK-SAME"}).AssertStatus(422)
	client.ActingAs(&admin).PostJSON("/admin/reviews", map[string]any{"kind": "deposit", "id": a.ID, "decision": "approve", "reference": "BANK-SAME", "confirmed": true}).AssertRedirect("/admin")
	client.ActingAs(&admin).PostJSON("/admin/reviews", map[string]any{"kind": "deposit", "id": b.ID, "decision": "approve", "reference": "BANK-SAME", "confirmed": true}).AssertStatus(422)
	client.AssertDatabaseHas("users", db.Values{"id": brand.ID, "balance": 1000000})
	client.AssertDatabaseHas("deposits", db.Values{"id": b.ID, "status": "pending"})
}

func TestIncrementalViewsAndBudgetExhaustionRollBack(t *testing.T) {
	client := tests.New(t)
	brand := client.Create(factories.User.State(role("brand")))
	creator := client.Create(factories.User.State(role("creator")))
	admin := client.Create(factories.User.State(role("admin")))
	c := client.Create(factories.Campaign.State(func(_ *factory.Faker, c *models.Campaign) {
		c.BrandID = brand.ID
		c.Status = "active"
		c.Spent = 100000
	}))
	e := client.Create(factories.Evidence.State(func(_ *factory.Faker, e *models.Evidence) { e.UserID = creator.ID }))
	a := client.Create(factories.Account.State(func(_ *factory.Faker, a *models.SocialAccount) { a.UserID = creator.ID; a.EvidenceID = e.ID }))
	s := client.Create(factories.Submission.State(func(_ *factory.Faker, s *models.Submission) {
		s.UserID = creator.ID
		s.CampaignID = c.ID
		s.SocialAccountID = a.ID
		s.ApprovedViews = 20000
		s.PaidAmount = 100000
	}))
	claim := client.Create(factories.Claim.State(func(_ *factory.Faker, cl *models.Claim) {
		cl.UserID = creator.ID
		cl.CampaignID = c.ID
		cl.SubmissionID = s.ID
		cl.EvidenceID = e.ID
		cl.TotalViews = 30000
	}))
	if err := actions.ReviewClaim(client.Context(), &admin, claim.ID, 30000, true, ""); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 50000})
	client.AssertDatabaseHas("submissions", db.Values{"id": s.ID, "paid_amount": 150000, "approved_views": 30000})
	client.AssertDatabaseHas("campaigns", db.Values{"id": c.ID, "spent": 150000})
	if _, err := db.Exec(client.Context(), "update campaigns set spent=499999 where id=?", c.ID); err != nil {
		t.Fatal(err)
	}
	next := client.Create(factories.Claim.State(func(_ *factory.Faker, cl *models.Claim) {
		cl.UserID = creator.ID
		cl.CampaignID = c.ID
		cl.SubmissionID = s.ID
		cl.EvidenceID = e.ID
		cl.TotalViews = 40000
	}))
	if err := actions.ReviewClaim(client.Context(), &admin, next.ID, 40000, true, ""); err == nil {
		t.Fatal("expected insufficient campaign budget")
	}
	client.AssertDatabaseHas("claims", db.Values{"id": next.ID, "status": "pending"})
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 50000})
	client.AssertDatabaseHas("submissions", db.Values{"id": s.ID, "approved_views": 30000})
}

func TestRegistrationCannotCreateAdminAndPasswordsStayPrivate(t *testing.T) {
	client := tests.New(t)
	payload := map[string]any{"name": "New Creator", "email": "new@example.com", "password": "CorrectHorse123!", "password_confirmation": "CorrectHorse123!", "role": "admin", "balance": 9000000}
	client.PostJSON("/register", payload).AssertStatus(422)
	payload["role"] = "creator"
	client.PostJSON("/register", payload).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("users", db.Values{"email": "new@example.com", "role": "creator", "balance": 0})
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertPropMissing("auth.password")
	client.Post("/logout", nil).AssertRedirect("/")
	client.PostJSON("/login", map[string]any{"email": "new@example.com", "password": "wrong"}).AssertStatus(422)
	client.PostJSON("/login", map[string]any{"email": "new@example.com", "password": "CorrectHorse123!"}).AssertRedirect("/dashboard")
}

func TestPostURLCanonicalizationRejectsOtherAccountsAndPlatforms(t *testing.T) {
	for _, raw := range []string{"http://www.tiktok.com/@me/video/123", "https://tiktok.com.evil.test/@me/video/123", "https://www.tiktok.com/@other/video/123", "https://user:pass@tiktok.com/@me/video/123", "https://127.0.0.1/@me/video/123", "https://www.tiktok.com:443/@me/video/123"} {
		if _, err := actions.CanonicalPost("tiktok", "me", raw); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	got, err := actions.CanonicalPost("tiktok", "me", "https://tiktok.com/@me/video/123?utm_source=x#foo")
	if err != nil || got != "https://www.tiktok.com/@me/video/123" {
		t.Fatalf("got %s %v", got, err)
	}
}

func TestConcurrentWithdrawalsCannotOverdraw(t *testing.T) {
	client := tests.New(t)
	creator := client.Create(factories.User.State(role("creator"), func(_ *factory.Faker, u *models.User) { u.Balance = 100000 }))
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range 2 {
		wg.Go(func() {
			errs[i] = actions.RequestWithdrawal(db.Concurrent(client.Context()), &creator, 60000, actions.Destination{Bank: "Demo", Number: "1234567890", Holder: "Demo"})
		})
	}
	wg.Wait()
	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected one successful reservation, got %d: %v", successes, errs)
	}
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 40000})
	client.AssertDatabaseCount("withdrawals", 1)
	client.AssertDatabaseCount("ledger_entries", 1)
}

func TestOtherBrandsCannotReadDraftsEditOrRefundThem(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User.State(role("brand")))
	other := client.Create(factories.User.State(role("brand")))
	c := client.Create(factories.Campaign.State(func(_ *factory.Faker, c *models.Campaign) { c.BrandID = owner.ID }))
	client.ActingAs(&other).Get(fmt.Sprintf("/campaigns/%d", c.ID)).AssertStatus(404)
	client.ActingAs(&other).Get(fmt.Sprintf("/campaigns/%d/edit", c.ID)).AssertStatus(404)
	client.ActingAs(&other).Get(fmt.Sprintf("/campaigns/%d/report", c.ID)).AssertStatus(404)
	client.ActingAs(&other).PostJSON(fmt.Sprintf("/campaigns/%d/status", c.ID), map[string]string{"status": "closed"}).AssertStatus(404)
	client.AssertDatabaseHas("campaigns", db.Values{"id": c.ID, "status": "draft"})
}

func TestDemoUsersAreBlockedOutsideLocalAndDefaultSeedingIsEmpty(t *testing.T) {
	client := tests.New(t)
	demo := client.Create(factories.User.State(role("admin"), func(_ *factory.Faker, u *models.User) { u.IsDemo = true }))
	users := models.Users{}
	found, err := users.FindForLogin(client.Context(), demo.Email)
	if err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Fatal("demo login must be blocked outside local")
	}
	found, err = users.Find(client.Context(), fmt.Sprint(demo.ID))
	if err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Fatal("demo sessions must be blocked outside local")
	}
	client.Seed("demo")
	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("campaigns", 0)
}

func TestViewsStatisticsDoNotCountIncrementalClaimsTwice(t *testing.T) {
	client := tests.New(t)
	brand := client.Create(factories.User.State(role("brand")))
	creator := client.Create(factories.User.State(role("creator")))
	c := client.Create(factories.Campaign.State(func(_ *factory.Faker, c *models.Campaign) { c.BrandID = brand.ID; c.Status = "active" }))
	e := client.Create(factories.Evidence.State(func(_ *factory.Faker, e *models.Evidence) { e.UserID = creator.ID }))
	a := client.Create(factories.Account.State(func(_ *factory.Faker, a *models.SocialAccount) { a.UserID = creator.ID; a.EvidenceID = e.ID }))
	s := client.Create(factories.Submission.State(func(_ *factory.Faker, s *models.Submission) {
		s.CampaignID = c.ID
		s.UserID = creator.ID
		s.SocialAccountID = a.ID
		s.ApprovedViews = 30000
		s.PaidAmount = 150000
	}))
	for _, views := range []int64{20000, 30000} {
		client.Create(factories.Claim.State(func(_ *factory.Faker, cl *models.Claim) {
			cl.UserID = creator.ID
			cl.CampaignID = c.ID
			cl.SubmissionID = s.ID
			cl.EvidenceID = e.ID
			cl.Status = "approved"
			cl.TotalViews = views
			cl.VerifiedViews = views
		}))
	}
	client.ActingAs(&creator).Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("stats.approved_views", 30000).AssertProp("stats.earned", 150000)
}

func TestUnverifiedSocialAccountsAndInvalidUploadsCannotCreateContent(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	brand := client.Create(factories.User.State(role("brand")))
	creator := client.Create(factories.User.State(role("creator")))
	c := client.Create(factories.Campaign.State(func(_ *factory.Faker, c *models.Campaign) { c.BrandID = brand.ID; c.Status = "active" }))
	e := client.Create(factories.Evidence.State(func(_ *factory.Faker, e *models.Evidence) { e.UserID = creator.ID }))
	a := client.Create(factories.Account.State(func(_ *factory.Faker, a *models.SocialAccount) {
		a.UserID = creator.ID
		a.EvidenceID = e.ID
		a.Status = "pending"
	}))
	client.Create(factories.Membership.State(func(_ *factory.Faker, m *models.Membership) { m.CampaignID = c.ID; m.UserID = creator.ID }))
	fields := url.Values{"campaign_id": {fmt.Sprint(c.ID)}, "account_id": {fmt.Sprint(a.ID)}, "post_url": {"https://www.tiktok.com/@kreator/video/1234567890"}, "views": {"20000"}}
	client.ActingAs(&creator).Upload("/submissions", fields, webtest.FakeImage("proof", "analytics.png", 20, 20)).AssertStatus(404)
	client.ActingAs(&creator).Upload("/accounts", url.Values{"platform": {"tiktok"}, "handle": {"test"}}, webtest.FakeFile("proof", "malware.html", 1)).AssertInvalid("proof")
	client.AssertDatabaseCount("submissions", 0)
	client.AssertDatabaseCount("claims", 0)
}

func TestPendingClaimsProtectCampaignFundsUntilReviewed(t *testing.T) {
	client := tests.New(t)
	brand := client.Create(factories.User.State(role("brand")))
	creator := client.Create(factories.User.State(role("creator")))
	admin := client.Create(factories.User.State(role("admin")))
	c := client.Create(factories.Campaign.State(func(_ *factory.Faker, c *models.Campaign) { c.BrandID = brand.ID; c.Status = "paused" }))
	e := client.Create(factories.Evidence.State(func(_ *factory.Faker, e *models.Evidence) { e.UserID = creator.ID }))
	a := client.Create(factories.Account.State(func(_ *factory.Faker, a *models.SocialAccount) { a.UserID = creator.ID; a.EvidenceID = e.ID }))
	s := client.Create(factories.Submission.State(func(_ *factory.Faker, s *models.Submission) {
		s.UserID = creator.ID
		s.CampaignID = c.ID
		s.SocialAccountID = a.ID
	}))
	claim := client.Create(factories.Claim.State(func(_ *factory.Faker, cl *models.Claim) {
		cl.UserID = creator.ID
		cl.CampaignID = c.ID
		cl.SubmissionID = s.ID
		cl.EvidenceID = e.ID
	}))
	if err := actions.CampaignStatus(client.Context(), &brand, c.ID, "closed", ""); err == nil {
		t.Fatal("pending claims must prevent refunds")
	}
	client.AssertDatabaseHas("campaigns", db.Values{"id": c.ID, "status": "paused"})
	client.AssertDatabaseHas("users", db.Values{"id": brand.ID, "balance": 0})
	if err := actions.ReviewClaim(client.Context(), &admin, claim.ID, 20000, true, ""); err != nil {
		t.Fatal(err)
	}
	if err := actions.CampaignStatus(client.Context(), &brand, c.ID, "closed", ""); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": creator.ID, "balance": 100000})
	client.AssertDatabaseHas("users", db.Values{"id": brand.ID, "balance": 400000})
	if err := actions.CampaignStatus(client.Context(), &brand, c.ID, "closed", ""); err == nil {
		t.Fatal("campaign cannot refund twice")
	}
	client.AssertDatabaseHas("users", db.Values{"id": brand.ID, "balance": 400000})
}
