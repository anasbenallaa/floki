package invoiceexports

import (
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// maxPDF caps the PDF that the headless browser sends back.
const maxPDF = 200 << 20

// Print shows the invoices of an export to the headless browser, which draws them the way the invoice pages do.
func Print(r *web.Request) *web.Response {
	export, ok := exportForToken(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	organization, err := model.Query[models.Organization]().WhereEq("id", export.OrganizationID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	invoices, err := actions.FindExportInvoices(r, &organization, int(export.Year), int(export.Quarter))
	if err != nil {
		return web.Fail(err)
	}
	described, err := actions.DescribeForInvoices(r, &organization)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("invoices/ExportPrint", inertia.Props{
		"invoices":     actions.DescribeExportInvoices(invoices),
		"organization": described,
		"filename":     export.Filename,
		"upload":       fmt.Sprintf("/internal/invoice-exports/%d/file?token=%s", export.ID, url.QueryEscape(r.URL.Query().Get("token"))),
	}).WithHeader("Cache-Control", "no-store")
}

// StoreFile receives the PDF that the headless browser drew.
func StoreFile(r *web.Request) *web.Response {
	export, ok := exportForToken(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	if r.URL.Query().Get("failed") != "" {
		if err := actions.FailInvoiceExport(r, &export, "the browser couldn't draw the PDF"); err != nil {
			return web.Fail(err)
		}

		return web.NoContent()
	}

	pdf, err := io.ReadAll(io.LimitReader(r.Body, maxPDF+1))
	if err != nil {
		return web.Fail(err)
	}
	if len(pdf) > maxPDF || len(pdf) < 5 || string(pdf[:5]) != "%PDF-" {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	if err := actions.CompleteInvoiceExport(r, &export, pdf); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// exportForToken finds the export that is being drawn, if the token of the request is the one it was given.
func exportForToken(r *web.Request) (models.InvoiceExport, bool) {
	id, err := r.PathInt("export")
	token := r.URL.Query().Get("token")
	if err != nil || token == "" {
		return models.InvoiceExport{}, false
	}

	export, err := model.Query[models.InvoiceExport]().WhereEq("id", id).First(r)
	if err != nil || export.Status != models.InvoiceExportProcessing || export.TokenHash == nil {
		return models.InvoiceExport{}, false
	}

	if subtle.ConstantTimeCompare([]byte(*export.TokenHash), []byte(actions.HashExportToken(token))) != 1 {
		return models.InvoiceExport{}, false
	}

	return export, true
}
