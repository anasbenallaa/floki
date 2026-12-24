package llc

import (
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateLLC struct {
	actions.OrganizationImages

	Name            string     `json:"name"`
	EIN             *string    `json:"ein"`
	FormedOn        *date.Date `json:"formed_on"`
	WyomingFilingID *string    `json:"wyoming_filing_id"`
	State           *string    `json:"state"`
	FiscalYearEnd   *string    `json:"fiscal_year_end"`
	Address         *string    `json:"address"`
	City            *string    `json:"city"`
	ZipCode         *string    `json:"zip_code"`
	AgentName       *string    `json:"agent_name"`
	AgentRenewsOn   *date.Date `json:"agent_renews_on"`
	AgentAddress    *string    `json:"agent_address"`
	OwnerName       *string    `json:"owner_name"`
	OwnerCountry    *string    `json:"owner_country"`
	OwnerTaxID      *string    `json:"owner_tax_id"`
	OwnerTIN        *string    `json:"owner_tin"`
	OwnerAddress    *string    `json:"owner_address"`
}

func (f *UpdateLLC) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)).Label("legal name"),
		rule.Field(&f.EIN, rule.Message(rule.Regex(`^\d{2}-\d{7}$`), "Write the EIN like 12-3456789.")),
		rule.Field(&f.WyomingFilingID, rule.Max(50)).Label("Wyoming filing ID"),
		rule.Field(&f.State, rule.Message(rule.Regex(`^[A-Z]{2}$`), "Use the state's two letters, like WY.")),
		rule.Field(&f.FiscalYearEnd, rule.Message(rule.DateFormat("01-02"), "Write the month and day, like 12-31.")),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.ZipCode, rule.Message(rule.Regex(`^\d{5}(-\d{4})?$`), "Write the ZIP code like 82801.")),
		rule.Field(&f.AgentName, rule.Max(255)).Label("name"),
		rule.Field(&f.AgentAddress, rule.Max(500)).Label("address"),
		rule.Field(&f.OwnerName, rule.Max(255)).Label("name"),
		rule.Field(&f.OwnerCountry, rule.Regex(`^[A-Z]{2}$`)).Label("country"),
		rule.Field(&f.OwnerTaxID, rule.Max(50)).Label("foreign tax ID"),
		rule.Field(&f.OwnerTIN, rule.Max(50)).Label("US TIN"),
		rule.Field(&f.OwnerAddress, rule.Max(500)).Label("address"),
	)
}

type documentType struct {
	Value models.DocumentType `json:"value"`
	Label string              `json:"label"`
}

func Edit(r *web.Request) *web.Response {
	organization, err := actions.FindOrganization(r, models.LLC)
	if err != nil {
		return web.Fail(err)
	}

	documents, err := model.Related[models.Document](&organization, "documents").Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	accounts, err := actions.FindAccounts(r, &organization)
	if err != nil {
		return web.Fail(err)
	}

	filings, err := model.Related[models.Filing](&organization, "filings").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	types := make([]documentType, len(models.DocumentTypes))
	for i, value := range models.DocumentTypes {
		types[i] = documentType{Value: value, Label: value.Label()}
	}

	head.Merge(r, head.Head{Title: "LLC settings"})

	props := inertia.Props{
		"organization":  organization,
		"filings":       models.NextFilings(organization, filings),
		"accounts":      accounts,
		"documents":     documents,
		"documentTypes": types,
	}

	// The report is due every year, once the previous one is filed...
	if report, ok := models.FindNextFiling(models.NextFilings(organization, filings), models.AnnualReportDeadline); ok {
		props["annualReport"] = report
	}

	if slices.ContainsFunc(accounts, func(a actions.AccountBalance) bool { return a.Currency != "USD" }) {
		props["rates"] = inertia.Defer(actions.ExchangeRates)
	}

	return inertia.Render("settings/LLC", props)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateLLC]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.LLC)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateOrganization(r, &organization, form.OrganizationImages, db.Values{
		"name":              form.Name,
		"ein":               form.EIN,
		"formed_on":         form.FormedOn,
		"wyoming_filing_id": form.WyomingFilingID,
		"state":             form.State,
		"fiscal_year_end":   form.FiscalYearEnd,
		"address":           form.Address,
		"city":              form.City,
		"zip_code":          form.ZipCode,
		"agent_name":        form.AgentName,
		"agent_renews_on":   form.AgentRenewsOn,
		"agent_address":     form.AgentAddress,
		"owner_name":        form.OwnerName,
		"owner_country":     form.OwnerCountry,
		"owner_tax_id":      form.OwnerTaxID,
		"owner_tin":         form.OwnerTIN,
		"owner_address":     form.OwnerAddress,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Organization updated")

	return web.RedirectRoute("llc.edit")
}
