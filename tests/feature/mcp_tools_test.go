package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func text(answer mcpAnswer) string {
	if len(answer.Result.Content) == 0 {
		return ""
	}

	return answer.Result.Content[0].Text
}

func TestMCPToolsForSelfEmployedIncome(t *testing.T) {
	client := mcpApp(t)
	user := client.Create(factories.User)
	self := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	buyer := client.Create(factories.Client.For(&user, "user"))

	income := map[string]any{"client_id": buyer.ID, "date": "2026-03-10",
		"lines": []any{map[string]any{"description": "Website", "price": 1500}}}
	preview := callTool(t, client, "add-self-employed-income", income)
	if preview.Result.IsError || !strings.Contains(text(preview), "waiting for confirmation") {
		t.Fatalf("the preview answered %s", text(preview))
	}
	if n, _ := model.Query[models.Income]().Count(client.Context()); n != 0 {
		t.Fatalf("the preview saved %d incomes", n)
	}

	income["confirm"] = true
	if added := callTool(t, client, "add-self-employed-income", income); added.Result.IsError {
		t.Fatalf("income was refused: %s", text(added))
	}
	if n, _ := model.Query[models.Income]().Count(client.Context()); n != 1 {
		t.Fatalf("there are %d incomes", n)
	}

	listed := callTool(t, client, "list-income", map[string]any{"year": 2026})
	if listed.Result.IsError || !strings.Contains(text(listed), buyer.Name) {
		t.Errorf("list-income answered %s", text(listed))
	}
	saved, _ := model.Query[models.Income]().Sole(client.Context())
	if got := callTool(t, client, "get-income", map[string]any{"id": saved.ID}); got.Result.IsError {
		t.Errorf("get-income answered %s", text(got))
	}
	if profile := callTool(t, client, "get-self-employed", map[string]any{}); profile.Result.IsError {
		t.Errorf("get-self-employed answered %s", text(profile))
	}

	// A declared quarter refuses new income, as the page does.
	declaration := models.Declaration{OrganizationID: self.ID, Year: 2026, Quarter: 2, DeclaredOn: date.Date{Year: 2026, Month: 7, Day: 1}}
	if err := model.Create(client.Context(), &declaration); err != nil {
		t.Fatal(err)
	}
	refused := callTool(t, client, "add-self-employed-income", map[string]any{"client_id": buyer.ID, "date": "2026-04-10",
		"lines": []any{map[string]any{"description": "Website", "price": 100}}, "confirm": true})
	if !refused.Result.IsError || !strings.Contains(text(refused), "declared") {
		t.Errorf("a declared quarter answered %s", text(refused))
	}
	if n, _ := model.Query[models.Income]().Count(client.Context()); n != 1 {
		t.Errorf("a declared quarter got %d incomes", n)
	}
}

func TestMCPToolsForExpenses(t *testing.T) {
	client := mcpApp(t)
	client.Create(factories.User)

	expense := map[string]any{"name": "Internet", "amount": 300, "month": 3, "year": 2026, "type": "fixed"}
	if preview := callTool(t, client, "add-expense", expense); !strings.Contains(text(preview), "waiting for confirmation") {
		t.Fatalf("the preview answered %s", text(preview))
	}
	if n, _ := model.Query[models.ExpenseSheet]().Count(client.Context()); n != 0 {
		t.Fatalf("the preview saved a sheet")
	}
	expense["confirm"] = true
	if added := callTool(t, client, "add-expense", expense); added.Result.IsError {
		t.Fatalf("the expense was refused: %s", text(added))
	}

	got := callTool(t, client, "get-expense", map[string]any{"name": "internet", "year": 2026})
	if got.Result.IsError || !strings.Contains(text(got), "Internet") || !strings.Contains(text(got), "300") {
		t.Errorf("get-expense answered %s", text(got))
	}
	breakdown := callTool(t, client, "expense-breakdown", map[string]any{"month": 3, "year": 2026})
	if breakdown.Result.IsError || !strings.Contains(text(breakdown), "300") {
		t.Errorf("expense-breakdown answered %s", text(breakdown))
	}
}

func TestMCPToolsForClients(t *testing.T) {
	client := mcpApp(t)
	client.Create(factories.User)

	french := map[string]any{"type": "company", "name": "Paris SARL", "country": "FR"}
	if refused := callTool(t, client, "create-client", french); !refused.Result.IsError {
		t.Errorf("a French company without a SIREN was accepted: %s", text(refused))
	}
	french["identifiers"] = map[string]any{"registration_number": "947790051"}
	if preview := callTool(t, client, "create-client", french); !strings.Contains(text(preview), "waiting for confirmation") {
		t.Fatalf("the preview answered %s", text(preview))
	}
	french["confirm"] = true
	if added := callTool(t, client, "create-client", french); added.Result.IsError {
		t.Fatalf("the client was refused: %s", text(added))
	}
	saved, err := model.Query[models.Client]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	changed := callTool(t, client, "update-client", map[string]any{"id": saved.ID, "city": "Paris", "confirm": true})
	if changed.Result.IsError {
		t.Fatalf("the change was refused: %s", text(changed))
	}
	saved, _ = model.Query[models.Client]().Sole(client.Context())
	if saved.City == nil || *saved.City != "Paris" || saved.Name != "Paris SARL" {
		t.Errorf("the client is %+v", saved)
	}
	if got := callTool(t, client, "get-client", map[string]any{"name": "paris"}); !strings.Contains(text(got), "Paris SARL") {
		t.Errorf("get-client answered %s", text(got))
	}
}

func TestMCPToolsForTheLLC(t *testing.T) {
	client := mcpApp(t)
	_, _, account := llcOwner(client)

	info := callTool(t, client, "get-llc", map[string]any{"year": 2026})
	if info.Result.IsError || !strings.Contains(text(info), "Wise USD") || !strings.Contains(text(info), "annual_report") {
		t.Errorf("get-llc answered %s", text(info))
	}

	income := callTool(t, client, "create-transaction", map[string]any{"type": "in", "date": "2026-03-13",
		"account_id": account.ID, "amount": 500, "category": "client_revenue", "confirm": true})
	if income.Result.IsError {
		t.Errorf("LLC income was refused: %s", text(income))
	}
}

func TestMCPToolsForLoansAndElectricity(t *testing.T) {
	client := mcpApp(t)
	client.Create(factories.User)

	loan := map[string]any{"type": "lent", "name": "Karim", "amount": 2000, "date": "2026-03-01"}
	if preview := callTool(t, client, "add-loan", loan); !strings.Contains(text(preview), "waiting for confirmation") {
		t.Fatalf("the preview answered %s", text(preview))
	}
	loan["confirm"] = true
	if added := callTool(t, client, "add-loan", loan); added.Result.IsError {
		t.Fatalf("the loan was refused: %s", text(added))
	}
	if listed := callTool(t, client, "list-loans", map[string]any{}); !strings.Contains(text(listed), "Karim") {
		t.Errorf("list-loans answered %s", text(listed))
	}

	record := map[string]any{"year": 2026, "month": 1, "index": 1500, "household": 2000, "read_on": "2026-01-31",
		"previous_read_on": "2026-01-01"}
	if preview := callTool(t, client, "add-electricity-record", record); preview.Result.IsError ||
		!strings.Contains(text(preview), "waiting for confirmation") {
		t.Fatalf("the preview answered %s", text(preview))
	}
	record["confirm"] = true
	if added := callTool(t, client, "add-electricity-record", record); added.Result.IsError {
		t.Fatalf("the record was refused: %s", text(added))
	}
	if listed := callTool(t, client, "list-electricity-records", map[string]any{}); !strings.Contains(text(listed), "\"month\": 1") {
		t.Errorf("list-electricity-records answered %s", text(listed))
	}
	if got := callTool(t, client, "get-electricity-record", map[string]any{"year": 2026, "month": 1}); got.Result.IsError {
		t.Errorf("get-electricity-record answered %s", text(got))
	}
}

func TestMCPToolsForWhatsApp(t *testing.T) {
	client := mcpApp(t)
	user := client.Create(factories.User)
	wa := client.Create(factories.WhatsappClient.For(&user, "user"))
	client.Create(factories.WhatsappNumber.For(&user, "user").For(&wa, "whatsapp_client"))

	listed := callTool(t, client, "list-whatsapp-numbers", map[string]any{})
	if listed.Result.IsError || !strings.Contains(text(listed), wa.Name) {
		t.Errorf("list-whatsapp-numbers answered %s", text(listed))
	}

	number := map[string]any{"name": "Shop", "client_id": wa.ID}
	if preview := callTool(t, client, "add-whatsapp-number", number); !strings.Contains(text(preview), "waiting for confirmation") {
		t.Fatalf("the preview answered %s", text(preview))
	}
	if n, _ := model.Query[models.WhatsappNumber]().Count(client.Context()); n != 1 {
		t.Fatalf("the preview added a number")
	}
	number["confirm"] = true
	callTool(t, client, "add-whatsapp-number", number)
	if n, _ := model.Query[models.WhatsappNumber]().Count(client.Context()); n != 2 {
		t.Errorf("there are %d numbers", n)
	}
}

func TestBucketsAndTheVaultStayLockedOverMCP(t *testing.T) {
	client := mcpApp(t)
	client.Create(factories.User)

	for _, name := range []string{"list-buckets", "list-vault-entries"} {
		answer := callTool(t, client, name, map[string]any{})
		if !strings.Contains(text(answer), "locked") {
			t.Errorf("%s answered %s", name, text(answer))
		}
	}
	for _, name := range []string{"list-bucket-files", "get-bucket-metrics"} {
		answer := callTool(t, client, name, map[string]any{"storage": "1", "bucket": "files"})
		if !strings.Contains(text(answer), "locked") {
			t.Errorf("%s answered %s", name, text(answer))
		}
	}
}

func TestMCPToolsForInvoiceDesigns(t *testing.T) {
	client := mcpApp(t)
	user := client.Create(factories.User)
	self := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	design := client.Create(factories.InvoiceDesign.For(&self, "organization"), func(d *models.InvoiceDesign) { d.IsDefault = true })

	if listed := callTool(t, client, "list-invoice-designs", map[string]any{}); listed.Result.IsError ||
		!strings.Contains(text(listed), design.Name) {
		t.Errorf("list-invoice-designs answered %s", text(listed))
	}
	change := map[string]any{"accent": "#c8a24a", "font": "georgia"}
	if preview := callTool(t, client, "update-invoice-design", change); !strings.Contains(text(preview), "waiting for confirmation") {
		t.Fatalf("the preview answered %s", text(preview))
	}
	change["confirm"] = true
	if saved := callTool(t, client, "update-invoice-design", change); saved.Result.IsError {
		t.Fatalf("the change was refused: %s", text(saved))
	}
	listed := callTool(t, client, "list-invoice-designs", map[string]any{})
	if !strings.Contains(text(listed), "#c8a24a") || !strings.Contains(text(listed), "georgia") {
		t.Errorf("the design wasn't changed: %s", text(listed))
	}
	if bad := callTool(t, client, "update-invoice-design", map[string]any{"accent": "gold", "confirm": true}); !bad.Result.IsError {
		t.Errorf("a bad color was accepted")
	}
}
