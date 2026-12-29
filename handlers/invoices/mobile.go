package invoices

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type mobileLine struct {
	models.InvoiceLine
	Amount int64 `json:"amount"`
}

type mobileInvoice struct {
	ID       int64           `json:"id"`
	Number   string          `json:"number"`
	ClientID *int64          `json:"client_id"`
	Customer models.Customer `json:"customer"`
	IssuedOn date.Date       `json:"issued_on"`
	Currency string          `json:"currency"`
	Total    int64           `json:"total"`
	Status   string          `json:"status"`
	Summary  string          `json:"summary"`
	Locked   bool            `json:"locked"`
	Lines    []mobileLine    `json:"lines"`
}

func mobileOf(i models.Invoice) mobileInvoice {
	status := "paid"
	if i.IsProforma() {
		status = "proforma"
	} else if i.Income != nil && i.Income.IsPending() {
		status = "pending"
	}
	lines := []mobileLine{}
	for _, line := range i.Lines.V {
		lines = append(lines, mobileLine{line, line.Amount()})
	}

	return mobileInvoice{
		ID: i.ID, Number: i.Number, ClientID: i.ClientID, Customer: i.Customer(), IssuedOn: i.IssuedOn,
		Currency: i.CurrencyCode(), Total: i.Total(), Status: status, Summary: i.Summary(), Lines: lines,
	}
}

func MobileIndex(r *web.Request) *web.Response {
	found, err := model.Related[models.Invoice](models.CurrentUser(r), "invoices").
		With("client", "income").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	list := []mobileInvoice{}
	for _, i := range found {
		list = append(list, mobileOf(i))
	}

	return web.JSON(map[string]any{"invoices": list})
}

func MobileShow(r *web.Request) *web.Response {
	invoice, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	shown := mobileOf(invoice)
	if invoice.Income != nil && !invoice.Income.IsPending() {
		if shown.Locked, err = actions.IsDeclaredQuarter(r, invoice.OrganizationID, invoice.Income.ReceivedOn); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(shown)
}
