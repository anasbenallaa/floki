package mcpservers

import (
	"fmt"
	"maps"
	"regexp"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type GetLLC struct{ readOnly }

func (GetLLC) Description() string {
	return "Gets the LLC: its company details, its accounts with their balances, the filings and their next due dates, " +
		"including the Wyoming annual report, and the locked months of a year."
}

func (GetLLC) Schema() mcp.Schema {
	return object(map[string]any{"year": property("integer", "For the locked months. This year by default.")})
}

func (GetLLC) Handle(r *mcp.Request) (*mcp.Response, error) {
	year, _ := r.Arguments()["year"].(float64)
	if year == 0 {
		year = float64(date.Today(r).Year)
	}

	found, ok, err := organization(r, models.LLC)
	if err != nil {
		return nil, err
	}
	if !ok {
		return mcp.Structured(map[string]any{"company": nil, "note": "The LLC isn't set up yet."}), nil
	}

	accounts, err := actions.FindAccounts(r, &found)
	if err != nil {
		return nil, err
	}
	listed := []map[string]any{}
	for _, a := range accounts {
		listed = append(listed, map[string]any{"id": a.ID, "name": a.Name, "type": a.Type, "currency": a.Currency,
			"balance": money(a.Balance), "active": a.IsActive})
	}

	filings, err := model.Related[models.Filing](&found, "filings").OrderByDesc("year").Get(r)
	if err != nil {
		return nil, err
	}
	filed := []map[string]any{}
	for _, f := range filings {
		filed = append(filed, map[string]any{"filing": f.Deadline.Label(), "year": f.Year, "filed_on": f.FiledOn})
	}
	next := []map[string]any{}
	var annual any
	for _, n := range models.NextFilings(found, filings) {
		item := map[string]any{"filing": n.Label, "year": n.Year, "due_on": n.DueOn, "extended_to": n.ExtendedTo}
		next = append(next, item)
		if n.Deadline == models.AnnualReportDeadline {
			annual = item
		}
	}

	locked := []string{}
	months, err := model.Related[models.LockedMonth](&found, "locked_months").WhereEq("year", int(year)).OrderBy("month").Get(r)
	if err != nil {
		return nil, err
	}
	for _, m := range months {
		locked = append(locked, fmt.Sprintf("%d-%02d", m.Year, m.Month))
	}

	return mcp.Structured(map[string]any{
		"company": map[string]any{
			"name": found.Name, "address": found.Address, "city": found.City, "zip_code": found.ZipCode,
			"state": found.State, "ein": found.EIN, "formed_on": found.FormedOn, "wyoming_filing_id": found.WyomingFilingID,
			"fiscal_year_end": found.FiscalYearEnd, "registered_agent": found.AgentName,
			"agent_renews_on": found.AgentRenewsOn, "owner": found.OwnerName, "owner_country": found.OwnerCountry,
		},
		"accounts": listed, "filings": filed, "next_filings": next, "annual_report": annual,
		"year": int(year), "locked_months": locked,
	}), nil
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

var designColors = []string{"color", "accent", "background", "headerBackground", "footerBackground"}

var designFonts = []string{"inter", "bricolage", "helvetica", "georgia", "times", "mono"}

func findDesigns(r *mcp.Request) ([]models.InvoiceDesign, error) {
	orgs, err := model.Query[models.Organization]().WhereEq("user_id", models.CurrentUser(r).ID).Get(r)
	if err != nil {
		return nil, err
	}
	ids := []int64{}
	for _, o := range orgs {
		ids = append(ids, o.ID)
	}
	if len(ids) == 0 {
		return nil, nil
	}

	return model.Query[models.InvoiceDesign]().WhereIn("organization_id", ids).With("organization").OrderBy("id").Get(r)
}

func describeDesign(d models.InvoiceDesign) map[string]any {
	settings := map[string]any{}
	for key, value := range d.Layout.V.Settings {
		settings[key] = value
	}
	logos := []any{}
	for _, part := range [][]models.InvoiceBlock{d.Layout.V.Header, d.Layout.V.Body, d.Layout.V.Footer} {
		for _, block := range part {
			if block.Type == "logo" {
				logos = append(logos, block.Settings["image"])
			}
		}
	}
	described := map[string]any{"id": d.ID, "name": d.Name, "default": d.IsDefault, "settings": settings, "logos": logos}
	if d.Organization != nil {
		described["organization"] = d.Organization.Type
	}

	return described
}

type ListInvoiceDesigns struct{ readOnly }

func (ListInvoiceDesigns) Description() string {
	return "Lists the invoice designs, with their colors, font, background and logo choices."
}

func (ListInvoiceDesigns) Schema() mcp.Schema { return object(map[string]any{}) }

func (ListInvoiceDesigns) Handle(r *mcp.Request) (*mcp.Response, error) {
	found, err := findDesigns(r)
	if err != nil {
		return nil, err
	}
	list := []map[string]any{}
	for _, d := range found {
		list = append(list, describeDesign(d))
	}

	return mcp.Structured(map[string]any{"designs": list}), nil
}

type designChange struct {
	design      models.InvoiceDesign
	name        string
	settings    map[string]any
	logo        string
	makeDefault bool
}

func readDesignChange(r *mcp.Request) (designChange, string, error) {
	var change designChange
	found, err := findDesigns(r)
	if err != nil {
		return change, "", err
	}
	id, hasID := r.Arguments()["id"].(float64)
	for _, d := range found {
		if (hasID && d.ID == int64(id)) || (!hasID && d.IsDefault) {
			change.design = d
		}
	}
	if change.design.ID == 0 && !hasID && len(found) > 0 {
		change.design = found[0]
	}
	if change.design.ID == 0 {
		return change, "There's no invoice design to change. Nothing was saved.", nil
	}

	arguments := r.Arguments()
	change.name = strings.TrimSpace(r.String("name"))
	if change.name != "" && len(change.name) > 100 {
		return change, "name can have up to 100 characters. Nothing was saved.", nil
	}
	change.settings = map[string]any{}
	for _, key := range designColors {
		if value, ok := arguments[key].(string); ok {
			if value != "" && !hexColor.MatchString(value) {
				return change, key + " must be a color like #1a2b3c. Nothing was saved.", nil
			}
			change.settings[key] = value
		}
	}
	if font, ok := arguments["font"].(string); ok {
		known := false
		for _, f := range designFonts {
			known = known || f == font
		}
		if !known {
			return change, "font must be one of inter, bricolage, helvetica, georgia, times, mono. Nothing was saved.", nil
		}
		change.settings["font"] = font
	}
	if pattern, ok := arguments["background_pattern"].(string); ok {
		if pattern != "" && pattern != "shapes" && pattern != "image" {
			return change, "background_pattern must be empty, shapes or image. Nothing was saved.", nil
		}
		change.settings["pattern"] = pattern
	}
	if logo, ok := arguments["logo"].(string); ok {
		if logo != "organization" && logo != "auto-entrepreneur" {
			return change, "logo must be organization or auto-entrepreneur. Nothing was saved.", nil
		}
		change.logo = logo
	}
	change.makeDefault, _ = arguments["make_default"].(bool)
	if change.name == "" && len(change.settings) == 0 && change.logo == "" && !change.makeDefault {
		return change, "Give at least one thing to change. Nothing was saved.", nil
	}

	return change, "", nil
}

type UpdateInvoiceDesign struct{}

func (UpdateInvoiceDesign) Description() string {
	return "Changes the style of an invoice design: its colors (text, accent, paper, header and footer backgrounds), " +
		"its font, its background pattern, the logo it shows, its name, or makes it the default. Without an id, it " +
		"changes the default design." + confirmHelp
}

func (UpdateInvoiceDesign) Schema() mcp.Schema {
	color := func(what string) map[string]any { return text(what + " A color like #1a2b3c, or empty for none.") }
	return confirming(object(map[string]any{
		"id":                 property("integer", "The design, from list-invoice-designs. The default design without it."),
		"name":               text("A new name."),
		"color":              color("The text color."),
		"accent":             color("The accent color."),
		"background":         color("The paper color."),
		"headerBackground":   color("The header background."),
		"footerBackground":   color("The footer background."),
		"font":               text("The font.", designFonts...),
		"background_pattern": text("The background: empty for only the color, shapes, or image.", "", "shapes", "image"),
		"logo":               text("The logo image: organization (your logo) or auto-entrepreneur.", "organization", "auto-entrepreneur"),
		"make_default":       property("boolean", "Make this design the default."),
	}))
}

func (UpdateInvoiceDesign) Handle(r *mcp.Request) (*mcp.Response, error) {
	return gate(r, UpdateInvoiceDesign{})
}

func (UpdateInvoiceDesign) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	change, problem, err := readDesignChange(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}

	lines := []Line{line("Action", "Change the invoice design"), line("Design", change.design.Name)}
	if change.name != "" {
		lines = append(lines, line("New name", change.name))
	}
	for _, key := range append(append([]string{}, designColors...), "font", "pattern") {
		if value, ok := change.settings[key]; ok {
			before := change.design.Layout.V.Settings[key]
			lines = append(lines, line(key, fmt.Sprintf("%v → %v", orNone(before), orNone(value))))
		}
	}
	if change.logo != "" {
		lines = append(lines, line("Logo", change.logo))
	}
	if change.makeDefault {
		lines = append(lines, line("Default", "yes"))
	}

	return lines, maps.Clone(r.Arguments()), "", nil
}

func orNone(value any) any {
	if value == nil || value == "" {
		return "none"
	}

	return value
}

func (UpdateInvoiceDesign) Apply(r *mcp.Request) (map[string]any, string, error) {
	change, problem, err := readDesignChange(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}

	design := change.design
	layout := design.Layout.V
	settings := models.InvoiceSettings{}
	maps.Copy(settings, layout.Settings)
	maps.Copy(settings, change.settings)
	layout.Settings = settings
	if change.logo != "" {
		for _, part := range []*[]models.InvoiceBlock{&layout.Header, &layout.Body, &layout.Footer} {
			for i := range *part {
				if (*part)[i].Type == "logo" {
					blockSettings := map[string]any{}
					maps.Copy(blockSettings, (*part)[i].Settings)
					blockSettings["image"] = change.logo
					(*part)[i].Settings = blockSettings
				}
			}
		}
	}
	if change.name != "" {
		design.Name = change.name
	}
	design.Layout = db.NewJSON(layout)
	if err := model.Save(r, &design); err != nil {
		return nil, "", err
	}
	if change.makeDefault {
		if err := actions.MakeInvoiceDesignDefault(r, &design); err != nil {
			return nil, "", err
		}
	}

	saved, err := model.Query[models.InvoiceDesign]().WhereEq("id", design.ID).With("organization").Limit(1).Get(r)
	if err != nil || len(saved) == 0 {
		return nil, "", err
	}

	return map[string]any{"saved": describeDesign(saved[0])}, "", nil
}
