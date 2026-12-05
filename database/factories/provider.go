package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var Provider = factory.New(func(fake *factory.Faker) models.Provider {
	return models.Provider{Slug: fake.Unique().Email(), Name: fake.Name(), Price: 500000, Posts: 100, Description: "Paket posting TikTok", SourceURL: "https://example.com/", CheckedOn: "2026-12-06"}
})
