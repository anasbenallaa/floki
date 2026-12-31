package invoiceexports

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store puts the PDF of the self-employed invoices of a year, or of one quarter, in the queue. When a PDF of the same
// invoices was made before, it tells the user right away that it's ready.
func Store(r *web.Request) *web.Response {
	year, quarter, ok := periodOf(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	organization, err := selfEmployedOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if organization == nil {
		return back(r, "There are no invoices in "+actions.InvoiceExportLabel(year, quarter)+". Proformas aren't exported.")
	}

	invoices, err := actions.FindExportInvoices(r, organization, int(year), int(quarter))
	if err != nil {
		return web.Fail(err)
	}
	if len(invoices) == 0 {
		return back(r, "There are no invoices in "+actions.InvoiceExportLabel(year, quarter)+". Proformas aren't exported.")
	}

	user := models.CurrentUser(r)

	// One export per organization and period at a time.
	busy, err := model.Query[models.InvoiceExport]().
		WhereEq("organization_id", organization.ID).
		WhereEq("year", year).
		WhereEq("quarter", quarter).
		WhereIn("status", []string{models.InvoiceExportPending, models.InvoiceExportProcessing}).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if busy {
		return back(r, "This PDF is already being made. We'll notify you when it's ready.")
	}

	fingerprint, err := actions.InvoiceExportFingerprint(r, organization, invoices)
	if err != nil {
		return web.Fail(err)
	}

	filename := actions.InvoiceExportFilename(year, quarter)
	export := models.InvoiceExport{
		OrganizationID: organization.ID,
		UserID:         user.ID,
		Year:           year,
		Quarter:        quarter,
		Status:         models.InvoiceExportPending,
		Filename:       filename,
	}

	path := actions.InvoiceExportPath(organization.ID, fingerprint)
	exists, err := actions.InvoiceExportStorage(r).Exists(r, path)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		export.Status = models.InvoiceExportReady
		export.Fingerprint = &fingerprint
		export.Path = &path
		if err := model.Create(r, &export); err != nil {
			return web.Fail(err)
		}
		if err := model.Create(r, &models.Alert{
			UserID:      user.ID,
			Category:    "Invoices",
			Title:       "Invoices PDF ready — " + actions.InvoiceExportLabel(year, quarter),
			Description: "Click to download " + filename + ".",
			URL:         "/income/invoice-exports/" + strconv.FormatInt(export.ID, 10),
		}); err != nil {
			return web.Fail(err)
		}

		return back(r, "Your PDF is ready. You'll find it in the notifications.")
	}

	if err := model.Create(r, &export); err != nil {
		return web.Fail(err)
	}

	return back(r, "We'll notify you when your PDF is ready.")
}

// Download sends the PDF of an export to the user of its organization.
func Download(r *web.Request) *web.Response {
	organizations, err := model.Related[models.Organization](models.CurrentUser(r), "organizations").WhereEq("type", models.SelfEmployed).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, len(organizations))
	for i, organization := range organizations {
		ids[i] = organization.ID
	}

	export, err := model.Query[models.InvoiceExport]().WhereIn("organization_id", ids).FromRoute(r, "export")
	if err != nil {
		return web.Fail(err)
	}
	if export.Status != models.InvoiceExportReady || export.Path == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskDownload(actions.InvoiceExportStorage(r), *export.Path, export.Filename).WithHeader("Cache-Control", "no-store")
}

func back(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "toast", message)

	return web.Back()
}

func periodOf(r *web.Request) (int64, int64, bool) {
	lastYear := actions.LatestDay(r).Year

	year, err := r.PathInt("year")
	if err != nil || year < models.FirstYear || year > int64(lastYear) {
		return 0, 0, false
	}

	value := r.URL.Query().Get("quarter")
	if value == "" {
		return year, 0, true
	}

	quarter, err := strconv.Atoi(strings.TrimPrefix(strings.ToUpper(value), "Q"))
	if err != nil || quarter < 1 || quarter > 4 {
		return 0, 0, false
	}

	return year, int64(quarter), true
}

func selfEmployedOrganization(r *web.Request) (*models.Organization, error) {
	organizations, err := model.Related[models.Organization](models.CurrentUser(r), "organizations").
		WhereEq("type", models.SelfEmployed).
		Get(r)
	if err != nil || len(organizations) == 0 {
		return nil, err
	}

	return &organizations[0], nil
}
