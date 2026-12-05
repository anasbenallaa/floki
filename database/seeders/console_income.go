package seeders

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// consoleIncome is the export with the clients and the self-employed income. Its entries are the money that came in,
// matched to the invoices they were for.
type consoleIncome struct {
	Clients []struct {
		ID            int64  `json:"id"`
		Type          string `json:"type"`
		Country       string `json:"country"`
		Name          string `json:"name"`
		Email         *string
		Address       *string
		CNIE          *string `json:"cnie"`
		ICE           *string `json:"ice"`
		CNSS          *string `json:"cnss"`
		FiscalID      *string `json:"fiscal_id"`
		TradeRegister *string `json:"trade_register"`
		EIN           *string `json:"ein"`
		VATNumber     *string `json:"vat_number"`
		BankAccount   *string `json:"bank_account"`
	} `json:"clients"`
	Entries   []consoleIncomeEntry `json:"self_employed_income"`
	Unmatched []consoleInvoice     `json:"unmatched_invoices"`
}

type consoleIncomeEntry struct {
	ID        int64           `json:"id"`
	EntryDate date.Date       `json:"entry_date"`
	Name      string          `json:"client_name"`
	Amount    Cents           `json:"amount"`
	Invoice   *consoleInvoice `json:"invoice"`
}

type consoleInvoice struct {
	Number   string    `json:"number"`
	Status   string    `json:"status"`
	ClientID *int64    `json:"client_id"`
	Name     string    `json:"client_name"`
	IssuedOn date.Date `json:"issued_on"`
	Currency string    `json:"currency"`
	Total    Cents     `json:"total"`
	Items    []struct {
		Title    string  `json:"title"`
		Note     *string `json:"note"`
		Quantity float64 `json:"quantity"`
		Rate     Cents   `json:"rate"`
		Amount   Cents   `json:"amount"`
	} `json:"items"`
}

// identifiers has the keys of Client.Identifiers, by the field of the export that they come from.
func (c consoleIncome) identifiers(i int) map[string]string {
	source := c.Clients[i]
	fields := []struct {
		key   string
		value *string
	}{
		{"cin", source.CNIE}, {"ice", source.ICE}, {"cnss", source.CNSS}, {"fiscal_id", source.FiscalID},
		{"trade_register", source.TradeRegister}, {"ein", source.EIN}, {"vat_number", source.VATNumber},
		{"rib", source.BankAccount},
	}

	identifiers := map[string]string{}
	for _, field := range fields {
		number := blank(field.value)
		if number == nil {
			continue
		}

		identifiers[field.key] = *number

		for _, identifier := range models.ClientIdentifiers(models.ClientType(source.Type), source.Country) {
			if parsed, ok := identifier.Parse(*number); ok && identifier.Key == field.key {
				identifiers[field.key] = parsed
			}
		}
	}

	return identifiers
}

// consoleClients adds the clients that the user doesn't have yet, by their name, and leaves the others alone.
func consoleClients(ctx context.Context) error {
	if _, err := seededUser(ctx); err != nil {
		return err
	}

	var data consoleIncome
	if found, err := readConsole(ctx, consoleIncomeFile, &data); err != nil || !found {
		return err
	}

	_, err := saveConsoleClients(ctx, data)

	return err
}

// saveConsoleClients returns the clients of the user by the ID that they have in the export.
func saveConsoleClients(ctx context.Context, data consoleIncome) (map[int64]int64, error) {
	user, err := seededUser(ctx)
	if err != nil {
		return nil, err
	}

	saved, err := model.Related[models.Client](&user, "clients").Get(ctx)
	if err != nil {
		return nil, err
	}

	byName := map[string]int64{}
	for _, client := range saved {
		byName[clientKey(client.Name)] = client.ID
	}

	ids := map[int64]int64{}
	for i, source := range data.Clients {
		if id, ok := byName[clientKey(source.Name)]; ok {
			ids[source.ID] = id

			continue
		}

		client := models.Client{
			Type:        models.ClientType(source.Type),
			Status:      models.ActiveClient,
			Name:        strings.TrimSpace(source.Name),
			Country:     source.Country,
			Identifiers: db.NewJSON(data.identifiers(i)),
			Email:       blank(source.Email),
			Address:     blank(source.Address),
		}
		if !slices.Contains(models.ClientTypes, client.Type) {
			return nil, fmt.Errorf("client %q has the type %q", source.Name, source.Type)
		}

		if err := model.CreateRelated(ctx, &user, "clients", &client); err != nil {
			return nil, err
		}

		byName[clientKey(client.Name)] = client.ID
		ids[source.ID] = client.ID
	}

	return ids, nil
}

func clientKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

// consoleIncomes adds the self-employed income with its invoices, each for its client. An invoice with a number that's
// there already is left alone, with its income.
//
// The income keeps the amount that was in the books, which differs by some cents from its invoice in a few cases, as
// the amount was rounded. An entry without an invoice is added as income alone, so that its number isn't made up.
func consoleIncomes(ctx context.Context) error {
	if _, err := seededUser(ctx); err != nil {
		return err
	}

	var data consoleIncome
	if found, err := readConsole(ctx, consoleIncomeFile, &data); err != nil || !found {
		return err
	}

	organization, err := selfEmployed(ctx)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		clients, err := saveConsoleClients(ctx, data)
		if err != nil {
			return err
		}

		for _, entry := range data.Entries {
			if err := saveConsoleEntry(ctx, &organization, clients, data, entry); err != nil {
				return err
			}
		}

		for _, invoice := range data.Unmatched {
			if err := saveConsoleInvoice(ctx, &organization, clients, data, invoice, nil); err != nil {
				return err
			}
		}

		return nil
	})
}

const consoleIncomeKind = "console.self_employed_income"

// saveConsoleEntry adds the income of an entry, with its invoice when it has one.
func saveConsoleEntry(ctx context.Context, organization *models.Organization, clients map[int64]int64, data consoleIncome, entry consoleIncomeEntry) error {
	if entry.Invoice != nil {
		return saveConsoleInvoice(ctx, organization, clients, data, *entry.Invoice, &consoleEntry{
			ReceivedOn: entry.EntryDate, Amount: int64(entry.Amount),
		})
	}

	return saveConsoleBareIncome(ctx, organization, clients, data, entry)
}

// saveConsoleBareIncome adds income that has no invoice. One that was added before is left alone, and made again if it
// was deleted.
func saveConsoleBareIncome(ctx context.Context, organization *models.Organization, clients map[int64]int64, data consoleIncome, entry consoleIncomeEntry) error {
	id, found, err := recorded(ctx, organization, consoleIncomeKind, entry.ID)
	if err != nil {
		return err
	}

	if found {
		exists, err := model.Related[models.Income](organization, "incomes").WhereEq("id", id).Exists(ctx)
		if err != nil || exists {
			return err
		}
	}

	income := models.Income{
		OrganizationID: organization.ID,
		ClientID:       consoleClientID(clients, data, nil, entry.Name),
		Amount:         int64(entry.Amount),
		ReceivedOn:     entry.EntryDate,
	}
	if income.ClientID == nil {
		if name := strings.TrimSpace(entry.Name); name != "" {
			income.ClientName = &name
		}
	}

	if err := model.Create(ctx, &income); err != nil {
		return err
	}

	return record(ctx, organization, consoleIncomeKind, entry.ID, income.ID)
}

// consoleClientID is the saved client of a row, by the ID or the name that it has in the export.
func consoleClientID(clients map[int64]int64, data consoleIncome, sourceID *int64, name string) *int64 {
	if sourceID != nil {
		if id, ok := clients[*sourceID]; ok {
			return &id
		}
	}

	for _, client := range data.Clients {
		if clientKey(client.Name) == clientKey(name) {
			if id, ok := clients[client.ID]; ok {
				return &id
			}
		}
	}

	return nil
}

// consoleEntry is the money that an invoice was paid with.
type consoleEntry struct {
	ReceivedOn date.Date
	Amount     int64
}

// saveConsoleInvoice adds the invoice with the income of its entry. Without an entry, an invoice that was paid gets
// income of its total on its day, and one that wasn't stays a proforma.
func saveConsoleInvoice(ctx context.Context, organization *models.Organization, clients map[int64]int64, data consoleIncome, source consoleInvoice, entry *consoleEntry) error {
	exists, err := model.Related[models.Invoice](organization, "invoices").WhereEq("number", source.Number).Exists(ctx)
	if err != nil || exists {
		return err
	}

	if source.Currency != "MAD" {
		return fmt.Errorf("invoice %s is in %s, but self-employed invoices are in MAD", source.Number, source.Currency)
	}

	invoice := models.Invoice{OrganizationID: organization.ID, Number: source.Number, IssuedOn: source.IssuedOn}
	invoice.ClientID = consoleClientID(clients, data, source.ClientID, source.Name)
	if invoice.ClientID == nil {
		invoice.ClientName = &source.Name
	}

	lines := make([]models.InvoiceLine, len(source.Items))
	for i, item := range source.Items {
		description := strings.TrimSpace(item.Title)
		if note := blank(item.Note); note != nil {
			description += "\n" + *note
		}

		lines[i] = models.InvoiceLine{Description: description, Quantity: item.Quantity, Price: int64(item.Rate)}
		if lines[i].Amount() != int64(item.Amount) {
			return fmt.Errorf("invoice %s: line %d comes to %d cents, not %d", source.Number, i+1, lines[i].Amount(), item.Amount)
		}
	}

	invoice.Lines = db.NewJSON(lines)
	if invoice.Total() != int64(source.Total) {
		return fmt.Errorf("invoice %s comes to %d cents, not %d", source.Number, invoice.Total(), source.Total)
	}

	if entry == nil && source.Status != "paid" {
		return model.Create(ctx, &invoice)
	}

	income := models.Income{
		OrganizationID: organization.ID,
		ClientID:       invoice.ClientID,
		ClientName:     invoice.ClientName,
		Amount:         invoice.Total(),
		ReceivedOn:     invoice.IssuedOn,
	}
	if entry != nil {
		income.Amount, income.ReceivedOn = entry.Amount, entry.ReceivedOn
	}

	summary := invoice.Summary()
	income.Note = &summary

	if err := model.Create(ctx, &income); err != nil {
		return err
	}

	invoice.IncomeID = &income.ID

	return model.Create(ctx, &invoice)
}
