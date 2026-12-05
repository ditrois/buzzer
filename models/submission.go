package models

import "time"

type SocialAccount struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	Platform   string    `json:"platform"`
	Handle     string    `json:"handle"`
	ProfileURL string    `json:"profile_url"`
	EvidenceID int64     `json:"evidence_id"`
	Status     string    `json:"status"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
}
type Submission struct {
	ID              int64     `json:"id"`
	CampaignID      int64     `json:"campaign_id"`
	UserID          int64     `json:"user_id"`
	SocialAccountID int64     `json:"social_account_id"`
	PostURL         string    `json:"post_url"`
	ApprovedViews   int64     `json:"approved_views"`
	PaidAmount      int64     `json:"paid_amount"`
	CreatedAt       time.Time `json:"created_at"`
	Campaign        *Campaign `json:"campaign,omitzero" model:"belongs_to"`
}
type Claim struct {
	ID            int64       `json:"id"`
	SubmissionID  int64       `json:"submission_id"`
	CampaignID    int64       `json:"campaign_id"`
	UserID        int64       `json:"user_id"`
	TotalViews    int64       `json:"total_views"`
	VerifiedViews int64       `json:"verified_views"`
	PaidAmount    int64       `json:"paid_amount"`
	EvidenceID    int64       `json:"evidence_id"`
	Status        string      `json:"status"`
	Note          string      `json:"note"`
	CreatedAt     time.Time   `json:"created_at"`
	Submission    *Submission `json:"submission,omitzero" model:"belongs_to"`
	Campaign      *Campaign   `json:"campaign,omitzero" model:"belongs_to"`
}
