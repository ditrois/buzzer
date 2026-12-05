package models

import "time"

type Deposit struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	Amount     int64     `json:"amount"`
	EvidenceID int64     `json:"evidence_id"`
	Status     string    `json:"status"`
	Reference  *string   `json:"reference"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
}
type Withdrawal struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Amount      int64     `json:"amount"`
	Destination string    `json:"-"`
	Preview     string    `json:"preview"`
	Status      string    `json:"status"`
	Reference   *string   `json:"reference"`
	Note        string    `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
}
type LedgerEntry struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Amount      int64     `json:"amount"`
	Description string    `json:"description"`
	Reference   string    `json:"reference"`
	CreatedAt   time.Time `json:"created_at"`
}
type Evidence struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Path      string    `json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
type AuditLog struct {
	ID        int64     `json:"id"`
	ActorID   int64     `json:"actor_id"`
	Action    string    `json:"action"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}
type BankSetting struct {
	ID            int64  `json:"id"`
	Key           string `json:"key"`
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

func (Evidence) TableName() string { return "evidence" }
