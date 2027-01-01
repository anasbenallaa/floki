package searchresults

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/models"
	"app/search"
	"app/services"
	"app/uptimekuma"
)

// sources are in the order of their groups. Whatever has a SearchEntries method can be added.
var sources = []search.Source{
	search.In(models.SelfEmployed.Label(), organizations(models.SelfEmployed)),
	search.In(models.LLC.Label(), organizations(models.LLC)),
	search.In("Documents", documents),
	search.In("Banks and payment processors", accounts),
	search.In("Invoice designs", invoiceDesigns),
	search.In("Clients", clients),
	search.In("Income", incomes),
	search.In("LLC transactions", transactions),
	search.In("Invoices", invoices),
	search.In("Expenses", expenseSheets),
	search.In("Loans", loans),
	search.In("Electricity", electricityStatements),
	search.In("Vault", vault),
	search.In("Uptime", monitors),
}

func organizations(kind models.OrganizationType) func(context.Context) ([]models.Organization, error) {
	return func(ctx context.Context) ([]models.Organization, error) {
		return model.Related[models.Organization](models.CurrentUser(ctx), "organizations").
			WhereEq("type", kind).
			Get(ctx)
	}
}

func documents(ctx context.Context) ([]models.Document, error) {
	return model.Related[models.Document](models.CurrentUser(ctx), "documents").
		With("organization").
		Latest("id").
		Get(ctx)
}

func accounts(ctx context.Context) ([]models.Account, error) {
	return model.Related[models.Account](models.CurrentUser(ctx), "accounts").
		OrderByRaw("lower(accounts.name)").
		OrderBy("id").
		Get(ctx)
}

func invoiceDesigns(ctx context.Context) ([]models.InvoiceDesign, error) {
	return model.Related[models.InvoiceDesign](models.CurrentUser(ctx), "invoice_designs").
		With("organization").
		OrderBy("id").
		Get(ctx)
}

func clients(ctx context.Context) ([]models.Client, error) {
	return model.Related[models.Client](models.CurrentUser(ctx), "clients").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(ctx)
}

func incomes(ctx context.Context) ([]models.Income, error) {
	return model.Related[models.Income](models.CurrentUser(ctx), "incomes").
		With("client").
		OrderByDesc("received_on").OrderByDesc("id").
		Get(ctx)
}

func transactions(ctx context.Context) ([]models.Transaction, error) {
	return model.Related[models.Transaction](models.CurrentUser(ctx), "transactions").
		With("client").
		OrderByDesc("date").OrderByDesc("id").
		Get(ctx)
}

func invoices(ctx context.Context) ([]models.Invoice, error) {
	return model.Related[models.Invoice](models.CurrentUser(ctx), "invoices").
		With("client").
		OrderByDesc("id").
		Get(ctx)
}

func expenseSheets(ctx context.Context) ([]models.ExpenseSheet, error) {
	return model.Related[models.ExpenseSheet](models.CurrentUser(ctx), "expense_sheets").
		With("organization").
		OrderByDesc("year").OrderBy("organization_id").
		Get(ctx)
}

func loans(ctx context.Context) ([]models.Loan, error) {
	return model.Related[models.Loan](models.CurrentUser(ctx), "loans").
		OrderByDesc("date").OrderByDesc("id").
		Get(ctx)
}

func electricityStatements(ctx context.Context) ([]models.ElectricityStatement, error) {
	return model.Related[models.ElectricityStatement](models.CurrentUser(ctx), "electricity_statements").
		Select("id", "year", "month", "reference", "account_name").
		OrderByDesc("year").OrderByDesc("month").
		Get[models.ElectricityStatement](ctx)
}

// vault leaves out the passwords, secrets and notes, which only the unlocked vault may read.
func vault(ctx context.Context) ([]search.Searchable, error) {
	logins, err := model.Related[models.Login](models.CurrentUser(ctx), "logins").
		OrderByRaw("websites->>0").OrderBy("id").
		Select("id", "websites", "username").
		Get[models.Login](ctx)
	if err != nil {
		return nil, err
	}

	keys, err := model.Related[models.StorageKey](models.CurrentUser(ctx), "storage_keys").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "endpoint", "bucket").
		Get[models.StorageKey](ctx)
	if err != nil {
		return nil, err
	}

	accounts, err := model.Related[models.EmailAccount](models.CurrentUser(ctx), "email_accounts").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "provider", "host", "domain").
		Get[models.EmailAccount](ctx)
	if err != nil {
		return nil, err
	}

	tokens, err := model.Related[models.CloudflareToken](models.CurrentUser(ctx), "cloudflare_tokens").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "tag").
		Get[models.CloudflareToken](ctx)
	if err != nil {
		return nil, err
	}

	servers, err := model.Related[models.Server](models.CurrentUser(ctx), "servers").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "tag", "host", "username").
		Get[models.Server](ctx)
	if err != nil {
		return nil, err
	}

	records := make([]search.Searchable, 0, len(logins)+len(keys)+len(accounts)+len(tokens)+len(servers))
	for _, login := range logins {
		records = append(records, login)
	}
	for _, key := range keys {
		records = append(records, key)
	}
	for _, account := range accounts {
		records = append(records, account)
	}
	for _, token := range tokens {
		records = append(records, token)
	}
	for _, server := range servers {
		records = append(records, server)
	}

	return records, nil
}

// monitors remembers them for a while, as the search asks again with almost every letter.
func monitors(ctx context.Context) ([]uptimekuma.Monitor, error) {
	kuma := services.From(ctx).UptimeKuma
	if !kuma.IsConnected() {
		return nil, nil
	}

	return cache.Flexible(ctx, "search:monitors", time.Minute, 24*time.Hour,
		func(ctx context.Context) ([]uptimekuma.Monitor, error) {
			monitors, err := kuma.Monitors(ctx)
			if err != nil {
				// Everything else can still be found...
				slog.WarnContext(ctx, "The monitors couldn't be read from Uptime Kuma.", "error", err)
			}

			return monitors, nil
		})
}
