package models

import (
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/model"
)

type Users struct{ auth.ModelUsers[User] }

func (Users) Find(ctx context.Context, id string) (*User, error) {
	u, err := model.Find[User](ctx, id)
	if err == nil && u.IsDemo && config.From(ctx).App.Env != config.Local {
		return nil, nil
	}
	return auth.Found(&u, err)
}
func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	u, err := model.Query[User]().WhereEq("email", email).First(ctx)
	if err == nil && u.IsDemo && config.From(ctx).App.Env != config.Local {
		return nil, nil
	}
	return auth.Found(&u, err)
}
