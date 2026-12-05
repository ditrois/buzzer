package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createProvidersTable(ctx context.Context) error {
	return schema.Create(ctx, "providers", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.BigInteger("price")
		table.Integer("posts")
		table.Text("description")
		table.String("source_url")
		table.String("checked_on")
	})
}
