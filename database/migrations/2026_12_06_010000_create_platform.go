package migrations

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createPlatform(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(t *schema.Blueprint) { t.String("role").Default("creator"); t.BigInteger("balance").Default(0) }); err != nil {
		return err
	}
	tables := []struct {
		name   string
		define func(*schema.Blueprint)
	}{
		{"campaigns", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("brand_id").References("users")
			t.String("title")
			t.String("brand_name")
			t.String("category")
			t.String("platform")
			t.Text("brief")
			t.String("asset_url")
			t.String("hashtags")
			t.BigInteger("cpm")
			t.BigInteger("budget")
			t.BigInteger("spent").Default(0)
			t.BigInteger("min_views")
			t.BigInteger("max_per_video")
			t.String("status")
			t.String("end_date")
			t.Text("review_note")
			t.Timestamps()
			t.Index("status", "end_date")
		}},
		{"memberships", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("campaign_id").Constrained()
			t.ForeignID("user_id").Constrained()
			t.Timestamp("created_at")
			t.Unique("campaign_id", "user_id")
		}},
		{"evidence", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("user_id").Constrained()
			t.String("path")
			t.String("name")
			t.Timestamp("created_at")
		}},
		{"social_accounts", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("user_id").Constrained()
			t.String("platform")
			t.String("handle")
			t.String("profile_url").Unique()
			t.ForeignID("evidence_id").References("evidence")
			t.String("status")
			t.Text("note")
			t.Timestamp("created_at")
		}},
		{"submissions", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("campaign_id").Constrained()
			t.ForeignID("user_id").Constrained()
			t.ForeignID("social_account_id").Constrained()
			t.String("post_url").Unique()
			t.BigInteger("approved_views").Default(0)
			t.BigInteger("paid_amount").Default(0)
			t.Timestamp("created_at")
		}},
		{"claims", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("submission_id").Constrained()
			t.ForeignID("campaign_id").Constrained()
			t.ForeignID("user_id").Constrained()
			t.BigInteger("total_views")
			t.BigInteger("verified_views").Default(0)
			t.BigInteger("paid_amount").Default(0)
			t.ForeignID("evidence_id").References("evidence")
			t.String("status")
			t.Text("note")
			t.Timestamp("created_at")
			t.Index("status", "user_id")
		}},
		{"deposits", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("user_id").Constrained()
			t.BigInteger("amount")
			t.ForeignID("evidence_id").References("evidence")
			t.String("status")
			t.String("reference").Nullable().Unique()
			t.Text("note")
			t.Timestamp("created_at")
		}},
		{"withdrawals", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("user_id").Constrained()
			t.BigInteger("amount")
			t.Text("destination")
			t.String("preview")
			t.String("status")
			t.String("reference").Nullable().Unique()
			t.Text("note")
			t.Timestamp("created_at")
		}},
		{"ledger_entries", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("user_id").Constrained()
			t.BigInteger("amount")
			t.String("description")
			t.String("reference").Unique()
			t.Timestamp("created_at")
		}},
		{"audit_logs", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("actor_id").References("users")
			t.String("action")
			t.Text("details")
			t.Timestamp("created_at")
		}},
		{"bank_settings", func(t *schema.Blueprint) {
			t.ID()
			t.String("key").Unique()
			t.String("bank_name")
			t.String("account_number")
			t.String("account_holder")
		}},
	}
	for _, table := range tables {
		if err := schema.Create(ctx, table.name, table.define); err != nil {
			return err
		}
	}
	_, err := db.Exec(ctx, "create unique index claims_one_pending on claims(submission_id) where status = 'pending'")
	return err
}
