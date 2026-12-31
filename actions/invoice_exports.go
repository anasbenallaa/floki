package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// ExportInvoice is an invoice as the invoices page sends it, so the browser draws it the same way.
type ExportInvoice struct {
	models.Invoice
	Customer models.Customer `json:"customer"`
	Proforma bool            `json:"proforma"`
	Total    int64           `json:"total"`
}

// InvoiceExportPeriod is the first and last day of a year, or of one quarter of it. Quarter 0 is the whole year.
func InvoiceExportPeriod(year int, quarter int) (date.Date, date.Date) {
	if quarter == 0 {
		return date.Date{Year: year, Month: time.January, Day: 1}, date.Date{Year: year, Month: time.December, Day: 31}
	}

	from := date.Date{Year: year, Month: time.Month((quarter-1)*3 + 1), Day: 1}

	return from, from.AddMonths(3).AddDays(-1)
}

// InvoiceExportFilename names the PDF of a year or quarter.
func InvoiceExportFilename(year int64, quarter int64) string {
	if quarter == 0 {
		return fmt.Sprintf("invoices-%d.pdf", year)
	}

	return fmt.Sprintf("invoices-%d-Q%d.pdf", year, quarter)
}

// InvoiceExportLabel names the period, like "2026" or "2026 (Q4)".
func InvoiceExportLabel(year int64, quarter int64) string {
	if quarter == 0 {
		return fmt.Sprintf("%d", year)
	}

	return fmt.Sprintf("%d (Q%d)", year, quarter)
}

// FindExportInvoices gets the real invoices of a self-employed organization in a year or quarter, by date and then
// number. Proformas are left out.
func FindExportInvoices(ctx context.Context, organization *models.Organization, year int, quarter int) ([]models.Invoice, error) {
	from, to := InvoiceExportPeriod(year, quarter)
	found, err := model.Related[models.Invoice](organization, "invoices").
		With("client").
		WhereNotNull("income_id").
		Where("issued_on", ">=", from).
		Where("issued_on", "<=", to).
		OrderBy("issued_on").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	slices.SortStableFunc(found, func(a, b models.Invoice) int {
		if c := strings.Compare(a.IssuedOn.String(), b.IssuedOn.String()); c != 0 {
			return c
		}
		if c := compareInvoiceNumbers(a.Number, b.Number); c != 0 {
			return c
		}
		return int(a.ID - b.ID)
	})

	return found, nil
}

// DescribeExportInvoices adds who each invoice is for.
func DescribeExportInvoices(found []models.Invoice) []ExportInvoice {
	invoices := make([]ExportInvoice, len(found))
	for i, invoice := range found {
		invoices[i] = ExportInvoice{Invoice: invoice, Customer: invoice.Customer(), Proforma: invoice.IsProforma(), Total: invoice.Total()}
	}

	return invoices
}

// InvoiceExportFingerprint changes whenever an invoice of the export, its client, or the way invoices look changes,
// so a PDF that was made before is only reused while it still looks the same.
func InvoiceExportFingerprint(ctx context.Context, organization *models.Organization, invoices []models.Invoice) (string, error) {
	hash := sha256.New()
	fmt.Fprintf(hash, "org:%d:%s:%s:%s:%s\n",
		organization.ID,
		organization.UpdatedAt.UTC().Format(time.RFC3339Nano),
		pathOrEmpty(organization.LogoPath),
		pathOrEmpty(organization.SignaturePath),
		pathOrEmpty(organization.StampPath),
	)

	designs, err := model.Related[models.InvoiceDesign](organization, "invoice_designs").OrderBy("id").Get(ctx)
	if err != nil {
		return "", err
	}
	for _, design := range designs {
		fmt.Fprintf(hash, "design:%d:%t:%s\n", design.ID, design.IsDefault, design.UpdatedAt.UTC().Format(time.RFC3339Nano))
	}

	for _, invoice := range invoices {
		fmt.Fprintf(hash, "invoice:%d:%s:%s\n", invoice.ID, invoice.UpdatedAt.UTC().Format(time.RFC3339Nano), invoice.IssuedOn.String())
		if invoice.Client != nil {
			fmt.Fprintf(hash, "client:%d:%s\n", invoice.Client.ID, invoice.Client.UpdatedAt.UTC().Format(time.RFC3339Nano))
		}
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func pathOrEmpty(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// compareInvoiceNumbers orders invoice numbers the way people read them, so 2026-9 comes before 2026-10.
func compareInvoiceNumbers(a, b string) int {
	for a != "" && b != "" {
		if isDigit(a[0]) && isDigit(b[0]) {
			x, y := digits(a), digits(b)
			nx, ny := strings.TrimLeft(x, "0"), strings.TrimLeft(y, "0")
			if len(nx) != len(ny) {
				return len(nx) - len(ny)
			}
			if c := strings.Compare(nx, ny); c != 0 {
				return c
			}
			a, b = a[len(x):], b[len(y):]
			continue
		}

		if c := strings.Compare(strings.ToUpper(a[:1]), strings.ToUpper(b[:1])); c != 0 {
			return c
		}
		a, b = a[1:], b[1:]
	}

	return len(a) - len(b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func digits(s string) string {
	n := 0
	for n < len(s) && isDigit(s[n]) {
		n++
	}

	return s[:n]
}
