package mcpservers

import (
	"slices"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
)

type invoice struct {
	ID       int64     `json:"id"`
	Number   string    `json:"number"`
	Proforma bool      `json:"proforma"`
	IssuedOn date.Date `json:"issued_on"`
	Client   string    `json:"client"`
	Total    float64   `json:"total"`
	Currency string    `json:"currency"`
	// URL is the invoice's page in Floki, which has the button that downloads its PDF.
	URL string `json:"url"`
}

type invoiceLine struct {
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount"`
}

// describeInvoice needs the client to be loaded.
func describeInvoice(r *mcp.Request, i models.Invoice) (invoice, error) {
	url, err := urls.Route(r, "invoices.edit", "invoice", i.ID)

	return invoice{
		ID: i.ID, Number: i.Number, Proforma: i.IsProforma(), IssuedOn: i.IssuedOn, Client: i.Name(),
		Total: money(i.Total()), Currency: i.CurrencyCode(), URL: url,
	}, err
}

type ListInvoices struct{ readOnly }

func (ListInvoices) Description() string {
	return "Lists the invoices and proformas, the latest first. A proforma becomes an invoice once it's paid."
}

func (ListInvoices) Schema() mcp.Schema {
	return object(map[string]any{
		"year":   property("integer", "The year that they were issued."),
		"status": text("proforma isn't paid yet, invoice is.", "proforma", "invoice"),
		"search": text("Words in the number or the client's name."),
	})
}

func (ListInvoices) Handle(r *mcp.Request) (*mcp.Response, error) {
	filter, err := r.Bind[struct {
		Year   int    `json:"year"`
		Status string `json:"status"`
		Search string `json:"search"`
	}]()
	if err != nil {
		return nil, err
	}

	found, err := model.Related[models.Invoice](models.CurrentUser(r), "invoices").
		With("client").
		OrderByDesc("issued_on").OrderByDesc("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	search := strings.ToLower(strings.TrimSpace(filter.Search))
	found = slices.DeleteFunc(found, func(i models.Invoice) bool {
		return filter.Year != 0 && i.IssuedOn.Year != filter.Year ||
			filter.Status != "" && i.IsProforma() != (filter.Status == "proforma") ||
			!strings.Contains(strings.ToLower(i.Number+" "+i.Name()), search)
	})

	invoices := make([]invoice, len(found))
	for i := range found {
		if invoices[i], err = describeInvoice(r, found[i]); err != nil {
			return nil, err
		}
	}

	return mcp.Structured(map[string]any{"invoices": invoices}), nil
}

type GetInvoice struct{ readOnly }

func (GetInvoice) Description() string {
	return "Gets one invoice with its lines and customer, by its ID or number. Floki makes the PDF in the browser, " +
		"so give the user the url to download it."
}

func (GetInvoice) Schema() mcp.Schema {
	return object(map[string]any{
		"id":     property("integer", "The invoice's ID."),
		"number": text("Or its number."),
	})
}

func (GetInvoice) Handle(r *mcp.Request) (*mcp.Response, error) {
	input, err := r.Bind[struct {
		ID     int64  `json:"id"`
		Number string `json:"number"`
	}]()
	if err != nil {
		return nil, err
	}
	if input.ID == 0 && input.Number == "" {
		return mcp.Error("Give the id or the number of the invoice."), nil
	}

	found, err := model.Related[models.Invoice](models.CurrentUser(r), "invoices").With("client").Get(r)
	if err != nil {
		return nil, err
	}

	found = slices.DeleteFunc(found, func(i models.Invoice) bool {
		return input.ID != 0 && i.ID != input.ID || input.Number != "" && !strings.EqualFold(i.Number, input.Number)
	})
	if len(found) == 0 {
		return mcp.Error("There's no such invoice."), nil
	}
	if len(found) > 1 {
		return mcp.Error("More than one invoice has this number. Ask for it by id, from list-invoices."), nil
	}

	described, err := describeInvoice(r, found[0])
	if err != nil {
		return nil, err
	}

	lines := []invoiceLine{}
	for _, line := range found[0].Lines.V {
		lines = append(lines, invoiceLine{line.Description, line.Quantity, money(line.Price), money(line.Amount())})
	}

	return mcp.Structured(map[string]any{"invoice": described, "lines": lines, "customer": found[0].Customer()}), nil
}
