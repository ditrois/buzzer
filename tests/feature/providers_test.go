package feature_test

import (
	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/factory"
	"net/url"
	"strings"
	"testing"
)

func TestCatalogOrdersByPackagePrice(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Provider.State(func(_ *factory.Faker, p *models.Provider) {
		p.Name = "Larger package"
		p.Price = 1000000
		p.Posts = 500
	}))
	affordable := client.Create(factories.Provider.State(func(_ *factory.Faker, p *models.Provider) { p.Name = "Starter"; p.Price = 500000; p.Posts = 100 }))
	client.Get("/").AssertOK().AssertInertia("Providers/Index").AssertProp("providers.0.id", affordable.ID).AssertProp("providers.0.price", 500000).AssertProp("providers.1.price", 1000000)
}

func TestCatalogSearchAndBudgetWorkTogether(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Provider.State(func(_ *factory.Faker, p *models.Provider) { p.Name = "Alpha"; p.Price = 250000 }))
	client.Create(factories.Provider.State(func(_ *factory.Faker, p *models.Provider) { p.Name = "Beta"; p.Price = 250000 }))
	client.Create(factories.Provider.State(func(_ *factory.Faker, p *models.Provider) { p.Name = "Alpha Premium"; p.Price = 750000 }))
	client.Get("/?q=alpha&budget=500000").AssertOK().AssertInertia("Providers/Index").AssertProp("providers.0.name", "Alpha").AssertPropMissing("providers.1").AssertProp("filters.q", "alpha")
}

func TestCatalogEmptyResultsAndAlphabeticOrder(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Provider.State(func(_ *factory.Faker, p *models.Provider) { p.Name = "Zeta" }))
	client.Create(factories.Provider.State(func(_ *factory.Faker, p *models.Provider) { p.Name = "Alpha" }))
	client.Get("/?sort=name").AssertOK().AssertInertia("Providers/Index").AssertProp("providers.0.name", "Alpha").AssertProp("providers.1.name", "Zeta")
	client.Get("/?budget=1").AssertOK().AssertInertia("Providers/Index").AssertProp("providers", []models.Provider{})
	client.Get("/?q=unmatched").AssertOK().AssertInertia("Providers/Index").AssertProp("providers", []models.Provider{})
}

func TestCatalogRejectsUnsupportedFilters(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{"/?sort=" + url.QueryEscape("price;DROP TABLE providers"), "/?budget=-1", "/?budget=1000000001", "/?q=" + strings.Repeat("x", 101)} {
		client.Get(path).AssertStatus(400)
	}
	client.Get("/?q="+url.QueryEscape("' OR 1=1 --")).AssertOK().AssertInertia("Providers/Index").AssertProp("providers", []models.Provider{})
}

func TestProviderSeederCanRunTwiceWithoutDuplicates(t *testing.T) {
	client := tests.New(t)
	client.Seed("providers")
	client.Seed("providers")
	client.AssertDatabaseCount("providers", 5)
	client.Get("/").AssertOK().AssertInertia("Providers/Index").AssertProp("providers.0.name", "IndoBuzzer.net").AssertProp("providers.4.name", "BuzzerBaik")
}
