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
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// The console seeders import the exports of the old Console app, which are in files that git ignores, as everyone can
// read the repository. CONSOLE_SEED_DIR says where they are, and each seeder reads one of them:
//
//	income.json    the clients and the self-employed income with its invoices
//	expenses.json  the monthly grid of the self-employed expenses
//	llc.json       the accounts and the transactions of the LLC
//
// To import them for the user of SEED_USER_EMAIL, run `go run . db:seed console` (or `db:seed console-income`,
// `console-expenses` or `console-llc` for one of them). Seeding again adds nothing: clients, accounts, expense lines and
// invoices are found by their names and numbers, and transactions by the rows that they came from, in seed_records.
//
// Money in them is in decimal major units, and is read as text, so that it becomes exact cents.
const (
	consoleIncomeFile   = "income.json"
	consoleExpensesFile = "expenses.json"
	consoleLLCFile      = "llc.json"
)

// readConsole reads one of the files. It returns false when there's no directory at all, so that seeding everything
// still works without one. A directory without the file is a mistake though.
func readConsole(ctx context.Context, name string, into any) (found bool, err error) {
	dir := services.From(ctx).ConsoleSeedDir
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(config.From(ctx).App.BasePath, dir)
	}

	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		slog.WarnContext(ctx, "There's no console data to seed. Set CONSOLE_SEED_DIR.", "dir", dir)

		return false, nil
	}

	path := filepath.Join(dir, name)

	content, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	if err := json.Unmarshal(content, into); err != nil {
		return false, fmt.Errorf("read %s: %w", path, err)
	}

	return true, nil
}

// llc returns the LLC of the seeded user.
func llc(ctx context.Context) (organization models.Organization, err error) {
	user, err := seededUser(ctx)
	if err != nil {
		return organization, err
	}

	organization, _, err = model.FirstOrCreate[models.Organization](ctx,
		db.Values{"user_id": user.ID, "type": models.LLC}, nil)

	return organization, err
}

// recorded returns the record that a row of the source became before, if it's still there.
func recorded(ctx context.Context, organization *models.Organization, kind string, sourceID int64) (id int64, found bool, err error) {
	record, err := model.Query[models.SeedRecord]().
		WhereEq("organization_id", organization.ID).WhereEq("kind", kind).WhereEq("source_id", sourceID).
		First(ctx)
	if db.IsNotFound(err) {
		return 0, false, nil
	}

	return record.RecordID, err == nil, err
}

func record(ctx context.Context, organization *models.Organization, kind string, sourceID, recordID int64) error {
	_, _, err := model.UpdateOrCreate[models.SeedRecord](ctx,
		db.Values{"organization_id": organization.ID, "kind": kind, "source_id": sourceID},
		db.Values{"record_id": recordID})

	return err
}

func blank(text *string) *string {
	if text == nil || strings.TrimSpace(*text) == "" {
		return nil
	}

	trimmed := strings.TrimSpace(*text)

	return &trimmed
}

// console runs the console seeders in order, which is how to import everything that the export has.
func console(ctx context.Context) error {
	for _, name := range []string{"console-income", "console-expenses", "console-llc"} {
		if err := laravel.CallSeeder(ctx, name); err != nil {
			return err
		}
	}

	return nil
}
