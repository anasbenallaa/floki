package seeders

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// personalData is in a file that git ignores, as everyone can read the repository. Its amounts are in cents.
type personalData struct {
	Expenses struct {
		Year  int                  `json:"year"`
		Lines []models.ExpenseLine `json:"lines"`
	} `json:"expenses"`
	Loans    []models.Loan   `json:"loans"`
	Clients  []models.Client `json:"clients"`
	Invoices []struct {
		Number string `json:"number"`
		// Client is the name of a saved client, or of someone who isn't one.
		Client   string               `json:"client"`
		IssuedOn date.Date            `json:"issued_on"`
		Lines    []models.InvoiceLine `json:"lines"`
	} `json:"invoices"`
}

// readData returns no data if there's no file, so the other seeders still run.
func readData(ctx context.Context) (data personalData, err error) {
	path := filepath.Join(config.From(ctx).App.BasePath, services.From(ctx).SeedFile)

	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		slog.WarnContext(ctx, "There's no data to seed. Write it like in data.example.json.", "file", path)

		return data, nil
	}
	if err != nil {
		return data, err
	}

	if err := json.Unmarshal(content, &data); err != nil {
		return data, fmt.Errorf("read %s: %w", path, err)
	}

	return data, nil
}

func seededUser(ctx context.Context) (user models.User, err error) {
	if err := laravel.CallSeeder(ctx, "users"); err != nil {
		return user, err
	}

	return model.Query[models.User]().
		WhereEq("email", strings.ToLower(services.From(ctx).SeedUser.Email)).
		Sole(ctx)
}

// selfEmployed returns the organization of the seeded user that has their personal data.
func selfEmployed(ctx context.Context) (organization models.Organization, err error) {
	user, err := seededUser(ctx)
	if err != nil {
		return organization, err
	}

	organization, _, err = model.FirstOrCreate[models.Organization](ctx,
		db.Values{"user_id": user.ID, "type": models.SelfEmployed}, nil)

	return organization, err
}
