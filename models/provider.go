package models

type Provider struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Price       int64  `json:"price"`
	Posts       int64  `json:"posts"`
	Description string `json:"description"`
	SourceURL   string `json:"source_url"`
	CheckedOn   string `json:"checked_on"`
}
