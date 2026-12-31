package invoiceexports

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// invoice is an invoice as the invoices page sends it, so the browser draws it the same way.
type invoice struct {
	models.Invoice
	Customer models.Customer `json:"customer"`
	Proforma bool            `json:"proforma"`
	Total    int64           `json:"total"`
}

type export struct {
	Invoices     []invoice                    `json:"invoices"`
	Organization *actions.InvoiceOrganization `json:"organization"`
	Filename     string                       `json:"filename"`
}

// Show sends the self-employed invoices of a year, or of one quarter of it, with what the browser needs to draw
// each one as its own PDF. Proformas are left out.
func Show(r *web.Request) *web.Response {
	lastYear := actions.LatestDay(r).Year

	year, err := r.PathInt("year")
	if err != nil {
		return web.Fail(err)
	}
	if year < models.FirstYear || year > int64(lastYear) {
		return web.Abort(http.StatusNotFound)
	}

	quarter, ok := quarterOf(r.URL.Query().Get("quarter"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	result := export{Invoices: []invoice{}, Filename: filename(year, quarter)}

	organizations, err := model.Related[models.Organization](models.CurrentUser(r), "organizations").
		WhereEq("type", models.SelfEmployed).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(organizations) == 0 {
		return web.JSON(result)
	}
	organization := organizations[0]

	from, to := period(int(year), quarter)
	found, err := model.Related[models.Invoice](&organization, "invoices").
		With("client").
		WhereNotNull("income_id").
		Where("issued_on", ">=", from).
		Where("issued_on", "<=", to).
		OrderBy("issued_on").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	slices.SortStableFunc(found, func(a, b models.Invoice) int {
		if c := strings.Compare(a.IssuedOn.String(), b.IssuedOn.String()); c != 0 {
			return c
		}
		if c := compareNumbers(a.Number, b.Number); c != 0 {
			return c
		}
		return int(a.ID - b.ID)
	})

	for _, i := range found {
		result.Invoices = append(result.Invoices, invoice{Invoice: i, Customer: i.Customer(), Proforma: i.IsProforma(), Total: i.Total()})
	}

	described, err := actions.DescribeForInvoices(r, &organization)
	if err != nil {
		return web.Fail(err)
	}
	result.Organization = &described

	return web.JSON(result).WithHeader("Cache-Control", "no-store")
}

// quarterOf reads the quarter of the query, which is 1 to 4, or 0 for the whole year when it's missing.
func quarterOf(value string) (int, bool) {
	if value == "" {
		return 0, true
	}

	quarter, err := strconv.Atoi(strings.TrimPrefix(strings.ToUpper(value), "Q"))
	if err != nil || quarter < 1 || quarter > 4 {
		return 0, false
	}

	return quarter, true
}

func period(year, quarter int) (date.Date, date.Date) {
	if quarter == 0 {
		return date.Date{Year: year, Month: time.January, Day: 1}, date.Date{Year: year, Month: time.December, Day: 31}
	}

	from := date.Date{Year: year, Month: time.Month((quarter-1)*3 + 1), Day: 1}

	return from, from.AddMonths(3).AddDays(-1)
}

func filename(year int64, quarter int) string {
	if quarter == 0 {
		return fmt.Sprintf("invoices-%d.pdf", year)
	}

	return fmt.Sprintf("invoices-%d-Q%d.pdf", year, quarter)
}

// compareNumbers orders invoice numbers the way people read them, so 2026-9 comes before 2026-10.
func compareNumbers(a, b string) int {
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
