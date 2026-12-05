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

	"app/database/data"
	"app/models"
	"app/services"
)

// The console seeders import the exports of the old Console app. The files live
// in database/data and are also in the application, so seeding works in
// production without a volume. CONSOLE_SEED_DIR, when it is set and the
// directory is there, is used instead, and each seeder reads one of the files:
//
//	income.json    the clients and the self-employed income with its invoices
//	expenses.json  the monthly grid of the self-employed expenses
//	llc.json       the accounts and the transactions of the LLC
//	loans.json     the credits that were lent and the debts that were borrowed
//
// To import them for the user of SEED_USER_EMAIL, run `go run . db:seed console` (or `db:seed console-income`,
// `console-expenses`, `console-llc` or `console-loans` for one of them). Seeding again adds nothing: clients, accounts,
// expense lines and invoices are found by their names and numbers, loans by their type, name, date and amount, and
// transactions by the rows that they came from, in seed_records.
//
// Money in them is in decimal major units, and is read as text, so that it becomes exact cents.
const (
	consoleIncomeFile   = "income.json"
	consoleExpensesFile = "expenses.json"
	consoleLLCFile      = "llc.json"
)

// readConsole reads one of the files. It reads from CONSOLE_SEED_DIR when that
// directory is there, and otherwise from the files in the application.
func readConsole(ctx context.Context, name string, into any) (found bool, err error) {
	content, source, err := consoleContent(ctx, name)
	if err != nil {
		return false, err
	}

	if err := json.Unmarshal(content, into); err != nil {
		return false, fmt.Errorf("read %s: %w", source, err)
	}

	return true, nil
}

// consoleContent returns the bytes of one of the console files, and a name for
// errors. A directory without the file is a mistake, and is not replaced by
// the file in the application.
func consoleContent(ctx context.Context, name string) (content []byte, source string, err error) {
	if dir := services.From(ctx).ConsoleSeedDir; dir != "" {
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(config.From(ctx).App.BasePath, dir)
		}

		info, err := os.Stat(dir)
		if err == nil && info.IsDir() {
			path := filepath.Join(dir, name)
			content, err := os.ReadFile(path)

			return content, path, err
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, dir, err
		}
		if err == nil {
			return nil, dir, fmt.Errorf("%s is not a directory", dir)
		}

		slog.InfoContext(ctx, "CONSOLE_SEED_DIR isn't there, so the console seeders will use the files in the application.", "dir", dir)
	}

	content, err = data.Files.ReadFile(name)
	if err != nil {
		return nil, "embedded " + name, err
	}

	return content, "embedded " + name, nil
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

// console seeds the user first, then runs the console seeders in order, which is how to import everything that the export has.
func console(ctx context.Context) error {
	if _, err := seededUser(ctx); err != nil {
		return err
	}

	for _, name := range []string{"console-income", "console-expenses", "console-llc", "console-loans"} {
		if err := laravel.CallSeeder(ctx, name); err != nil {
			return err
		}
	}

	return nil
}
