package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Demo          bool
	AdminEmail    string
	AdminPassword string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Demo: env.Bool("BUZZER_DEMO", false) && env.String("APP_ENV", "production") == "local" && env.String("SERVER_HOST", "127.0.0.1") == "127.0.0.1", AdminEmail: env.String("BUZZER_ADMIN_EMAIL", ""), AdminPassword: env.String("BUZZER_ADMIN_PASSWORD", "")}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
