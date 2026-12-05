package commands

import (
	"app/models"
	"app/services"
	"context"
	"fmt"
	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"strings"
)

type CreateAdmin struct{}

func (*CreateAdmin) Name() string { return "app:admin" }
func (*CreateAdmin) Description() string {
	return "Create an initial administrator using BUZZER_ADMIN_EMAIL and BUZZER_ADMIN_PASSWORD"
}
func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	s := services.From(ctx)
	email := strings.ToLower(strings.TrimSpace(s.AdminEmail))
	if !strings.Contains(email, "@") || len(s.AdminPassword) < 16 {
		return fmt.Errorf("set BUZZER_ADMIN_EMAIL and a BUZZER_ADMIN_PASSWORD of at least 16 characters for this command")
	}
	existing, err := model.Query[models.User]().WhereEq("email", email).Get(ctx)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return fmt.Errorf("account exists; no role or password changed")
	}
	password, err := hash.Make(ctx, s.AdminPassword)
	if err != nil {
		return err
	}
	if err := model.Create(ctx, &models.User{Name: "Administrator", Email: email, Password: password, Role: "admin"}); err != nil {
		return err
	}
	c.Line("Administrator created. Remove the bootstrap credentials from the environment.")
	return nil
}
