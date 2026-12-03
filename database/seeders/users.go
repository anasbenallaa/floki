package seeders

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// users creates the account from the environment, and leaves one that already exists alone.
func users(ctx context.Context) error {
	account := services.From(ctx).SeedUser
	if account.Email == "" || account.Password == "" {
		return errors.New("set SEED_USER_EMAIL and SEED_USER_PASSWORD to seed a user")
	}

	password, err := hash.Make(ctx, account.Password)
	if err != nil {
		return err
	}

	_, _, err = model.FirstOrCreate[models.User](ctx,
		db.Values{"email": strings.ToLower(account.Email)},
		db.Values{"name": account.Name, "password": password, "email_verified_at": time.Now()},
	)

	return err
}
