package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addDemoFlag(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(t *schema.Blueprint) { t.Boolean("is_demo").Default(false) })
}
