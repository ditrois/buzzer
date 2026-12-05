package models

import "time"

type Campaign struct {
	ID          int64     `json:"id"`
	BrandID     int64     `json:"brand_id"`
	Title       string    `json:"title"`
	BrandName   string    `json:"brand_name"`
	Category    string    `json:"category"`
	Platform    string    `json:"platform"`
	Brief       string    `json:"brief"`
	AssetURL    string    `json:"asset_url"`
	Hashtags    string    `json:"hashtags"`
	CPM         int64     `json:"cpm"`
	Budget      int64     `json:"budget"`
	Spent       int64     `json:"spent"`
	MinViews    int64     `json:"min_views"`
	MaxPerVideo int64     `json:"max_per_video"`
	Status      string    `json:"status"`
	EndDate     string    `json:"end_date"`
	ReviewNote  string    `json:"review_note"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type Membership struct {
	ID         int64     `json:"id"`
	CampaignID int64     `json:"campaign_id"`
	UserID     int64     `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}
