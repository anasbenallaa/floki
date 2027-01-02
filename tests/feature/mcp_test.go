package feature_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/ai"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

const mcpToken = "test-token-that-is-long-enough-0123456789"

func mcpApp(t *testing.T, env ...string) *laraveltest.Client {
	values := map[string]string{"MCP_TOKEN": mcpToken}
	for i := 0; i+1 < len(env); i += 2 {
		values[env[i]] = env[i+1]
	}

	return tests.New(t, laraveltest.Env(values))
}

type mcpAnswer struct {
	Result struct {
		Tools []struct {
			Name        string         `json:"name"`
			Annotations map[string]any `json:"annotations"`
		} `json:"tools"`
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Structured map[string]any `json:"structuredContent"`
		IsError    bool           `json:"isError"`
	} `json:"result"`
}

func mcpSend(t *testing.T, client *laraveltest.Client, method string, params map[string]any) mcpAnswer {
	t.Helper()

	res := client.WithToken(mcpToken).PostJSON("/mcp",
		map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})

	var answer mcpAnswer
	if err := json.Unmarshal([]byte(res.Body), &answer); err != nil || res.Status != 200 {
		t.Fatalf("%s answered %d: %s", method, res.Status, res.Body)
	}

	return answer
}

func callTool(t *testing.T, client *laraveltest.Client, name string, arguments map[string]any) mcpAnswer {
	t.Helper()

	return mcpSend(t, client, "tools/call", map[string]any{"name": name, "arguments": arguments})
}

// llcOwner has an LLC with a USD account and one payment of $1,200.
func llcOwner(client *laraveltest.Client) (models.User, models.Organization, models.Account) {
	user := client.Create(factories.User)
	llc := client.Create(factories.Organization.For(&user, "user"))
	account := createAccount(client, &llc, "Wise USD", "USD")
	createTransaction(client, &account, "2026-03-10", func(t *models.Transaction) { t.Amount = 120000 })

	return user, llc, account
}

func countTransactions(t *testing.T, client *laraveltest.Client) int {
	t.Helper()

	count, err := model.Query[models.Transaction]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func TestTheMCPServerNeedsItsToken(t *testing.T) {
	client := mcpApp(t)
	user, _, _ := llcOwner(client)
	list := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}

	client.PostJSON("/mcp", list).AssertUnauthorized()
	client.WithToken("wrong-token-that-is-long-enough-012345678").PostJSON("/mcp", list).AssertUnauthorized()
	client.WithHeader("Authorization", mcpToken).PostJSON("/mcp", list).AssertUnauthorized()
	// A session in the browser doesn't open it either.
	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/dashboard")
	browser.PostJSON("/mcp", list).AssertUnauthorized()

	if res := client.WithToken(mcpToken).Get("/mcp"); res.Status == 200 {
		t.Errorf("GET answered %d: %s", res.Status, res.Body)
	}
}

func TestTheMCPServerIsClosedWithoutALongToken(t *testing.T) {
	for _, token := range []string{"", "short"} {
		client := mcpApp(t, "MCP_TOKEN", token)
		client.Create(factories.User)

		client.WithToken(token).PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}).
			AssertUnauthorized()
	}
}

func TestTheMCPTokenNeedsAUserToStandFor(t *testing.T) {
	client := mcpApp(t)
	list := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}

	client.Create(factories.User)
	client.Create(factories.User)
	client.WithToken(mcpToken).PostJSON("/mcp", list).AssertUnauthorized()

	client = mcpApp(t, "MCP_USER_EMAIL", "Owner@example.com")
	client.Create(factories.User)
	client.Create(factories.User, func(u *models.User) { u.Email = "owner@example.com" })
	client.WithToken(mcpToken).PostJSON("/mcp", list).AssertOK()
}

func TestTheMCPServerListsItsTools(t *testing.T) {
	client := mcpApp(t)
	client.Create(factories.User)

	mcpSend(t, client, "initialize", map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "test", "version": "1"},
	})

	var names []string
	writes := map[string]bool{"create-transaction": true, "add-self-employed-income": true, "add-expense": true,
		"create-client": true, "update-client": true, "update-invoice-design": true, "add-electricity-record": true,
		"add-loan": true, "add-personal-expense": true, "add-whatsapp-number": true, "start-whatsapp-pairing": true}
	for _, tool := range mcpSend(t, client, "tools/list", nil).Result.Tools {
		names = append(names, tool.Name)
		if readOnly := tool.Annotations["readOnlyHint"] == true; readOnly == writes[tool.Name] {
			t.Errorf("%s has the wrong annotations: %v", tool.Name, tool.Annotations)
		}
	}
	slices.Sort(names)

	want := "add-electricity-record,add-expense,add-loan,add-personal-expense,add-self-employed-income,add-whatsapp-number,create-client," +
		"create-transaction,expense-breakdown,get-bucket-metrics,get-client,get-electricity-record,get-expense,get-income," +
		"get-invoice,get-llc,get-self-employed,get-transaction,get-uptime,get-whatsapp-number,list-accounts," +
		"list-bucket-files,list-buckets,list-clients,list-electricity-records,list-expenses,list-income," +
		"list-invoice-designs,list-invoices,list-loans,list-options,list-personal-expenses,list-transactions,list-vault-entries," +
		"list-whatsapp-numbers,revenue-summary,start-whatsapp-pairing,update-client,update-invoice-design"
	if got := strings.Join(names, ","); got != want {
		t.Errorf("the tools are %s", got)
	}
}

func TestMCPReadToolsAnswerForTheirUserOnly(t *testing.T) {
	client := mcpApp(t, "MCP_USER_EMAIL", "owner@example.com")
	user, _, account := llcOwner(client)
	user.Email = "owner@example.com"
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	other := client.Create(factories.User)
	theirs := client.Create(factories.Organization.For(&other, "user"))
	theirAccount := createAccount(client, &theirs, "Theirs", "USD")
	hidden := createTransaction(client, &theirAccount, "2026-03-11")

	self := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	invoice := client.Create(factories.Invoice.For(&self, "organization"))
	client.Create(factories.Client.For(&user, "user"), func(c *models.Client) { c.Name = "Sara" })
	client.Create(factories.Income.For(&self, "organization"), func(i *models.Income) { i.Amount = 500000 })

	listed := callTool(t, client, "list-transactions", map[string]any{})
	if listed.Result.Structured["total"] != 1.0 || !strings.Contains(listed.Result.Content[0].Text, `"amount": 1200`) {
		t.Errorf("list-transactions answered %s", listed.Result.Content[0].Text)
	}
	if answer := callTool(t, client, "get-transaction", map[string]any{"id": hidden.ID}); !answer.Result.IsError {
		t.Error("another user's transaction was read")
	}

	summary := callTool(t, client, "revenue-summary", map[string]any{"organization": "llc", "year": 2026})
	if totals := summary.Result.Structured["totals"].(map[string]any); totals["revenue"] != 1200.0 || totals["profit"] != 1200.0 {
		t.Errorf("the LLC's totals are %v", totals)
	}
	summary = callTool(t, client, "revenue-summary", map[string]any{"organization": "self-employed", "year": 2026})
	if summary.Result.Structured["revenue"] != 5000.0 {
		t.Errorf("the self-employed summary is %v", summary.Result.Structured)
	}

	accounts := callTool(t, client, "list-accounts", map[string]any{})
	if text := accounts.Result.Content[0].Text; !strings.Contains(text, account.Name) || strings.Contains(text, "Theirs") {
		t.Errorf("list-accounts answered %s", text)
	}

	for name, arguments := range map[string]map[string]any{
		"list-options":  {},
		"list-clients":  {"search": "sar"},
		"list-expenses": {"year": 2026},
		"list-invoices": {},
		"get-invoice":   {"id": invoice.ID},
	} {
		answer := callTool(t, client, name, arguments)
		if answer.Result.IsError || answer.Result.Structured == nil {
			t.Errorf("%s answered %+v", name, answer.Result)
		}
		if name == "get-invoice" && !strings.Contains(answer.Result.Content[0].Text, "/invoices/") {
			t.Errorf("the invoice has no link: %s", answer.Result.Content[0].Text)
		}
	}
}

func TestMCPReadToolsStartNoOrganization(t *testing.T) {
	client := mcpApp(t)
	client.Create(factories.User)

	for _, name := range []string{"list-options", "list-accounts", "list-transactions", "list-expenses"} {
		if answer := callTool(t, client, name, map[string]any{}); answer.Result.IsError {
			t.Errorf("%s answered %+v", name, answer.Result)
		}
	}
	for _, organization := range []string{"llc", "self-employed"} {
		callTool(t, client, "revenue-summary", map[string]any{"organization": organization})
	}

	if count, err := model.Query[models.Organization]().Count(client.Context()); err != nil || count != 0 {
		t.Errorf("reading started %d organizations: %v", count, err)
	}
}

func TestMCPAddsTransactions(t *testing.T) {
	client := mcpApp(t)
	_, llc, account := llcOwner(client)
	savings := createAccount(client, &llc, "Payoneer EUR", "EUR")

	// The rate of the dirham comes from the latest transaction, as in the form.
	// Without confirm, the call only says what it would add.
	preview := callTool(t, client, "create-transaction", map[string]any{
		"type": "out", "date": "2026-03-12", "account_id": account.ID, "amount": 25.5, "category": "software",
	})
	if preview.Result.IsError || !strings.Contains(preview.Result.Content[0].Text, "waiting for confirmation") {
		t.Errorf("a call without confirm answered %+v", preview.Result)
	}
	if count := countTransactions(t, client); count != 1 {
		t.Errorf("a call without confirm added something: %d transactions", count)
	}

	answer := callTool(t, client, "create-transaction", map[string]any{
		"type": "out", "date": "2026-03-12", "account_id": account.ID, "amount": 25.5, "fee": 0.34,
		"category": "software", "counterparty": "  OpenAI ", "description": "", "confirm": true,
	})
	if answer.Result.IsError {
		t.Fatalf("money out was refused: %s", answer.Result.Content[0].Text)
	}

	added, err := model.Query[models.Transaction]().WhereEq("type", "out").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if added.Amount != 2550 || added.Fee != 34 || added.Currency != "USD" || added.MADRate != 10 || added.USDRate != 1 ||
		added.OrganizationID != llc.ID || *added.Counterparty != "OpenAI" || added.Description != nil {
		t.Errorf("the transaction is %+v", added)
	}

	for _, arguments := range []map[string]any{
		{"type": "in", "date": "2026-03-13", "account_id": account.ID, "amount": 10, "category": "client_revenue"},
		{"type": "transfer", "date": "2026-03-13", "account_id": account.ID, "to_account_id": savings.ID,
			"amount": 100, "to_amount": 92.1},
		{"type": "out", "date": "2026-03-13", "currency": "MAD", "amount": 99, "category": "software"},
		{"type": "out", "date": "2026-03-13", "account_id": account.ID, "amount": 5, "is_draft": true},
	} {
		arguments["confirm"] = true
		if answer := callTool(t, client, "create-transaction", arguments); answer.Result.IsError {
			t.Errorf("%v was refused: %s", arguments, answer.Result.Content[0].Text)
		}
	}

	if count := countTransactions(t, client); count != 6 {
		t.Errorf("there are %d transactions", count)
	}
}

func TestMCPRefusesALockedMonth(t *testing.T) {
	client := mcpApp(t)
	_, llc, account := llcOwner(client)
	lock := models.LockedMonth{OrganizationID: llc.ID, Year: 2026, Month: 2}
	if err := model.Create(client.Context(), &lock); err != nil {
		t.Fatal(err)
	}

	answer := callTool(t, client, "create-transaction", map[string]any{
		"type": "out", "date": "2026-02-28", "account_id": account.ID, "amount": 25, "category": "software",
	})
	if !answer.Result.IsError || !strings.Contains(answer.Result.Content[0].Text, "This month is locked.") {
		t.Errorf("the locked month answered %+v", answer.Result)
	}

	if count := countTransactions(t, client); count != 1 {
		t.Errorf("there are %d transactions", count)
	}
	if locked, err := model.Query[models.LockedMonth]().Count(client.Context()); err != nil || locked != 1 {
		t.Errorf("there are %d locked months: %v", locked, err)
	}

	options := callTool(t, client, "list-options", map[string]any{})
	if !strings.Contains(options.Result.Content[0].Text, "2026-02") {
		t.Errorf("list-options doesn't say what's locked: %s", options.Result.Content[0].Text)
	}
}

func TestMCPRefusesWhatTheFormRefuses(t *testing.T) {
	client := mcpApp(t, "MCP_USER_EMAIL", "owner@example.com")
	owner := client.Create(factories.User, func(u *models.User) { u.Email = "owner@example.com" })
	llc := client.Create(factories.Organization.For(&owner, "user"))
	account := createAccount(client, &llc, "Wise USD", "USD")
	createTransaction(client, &account, "2026-03-10")
	other := client.Create(factories.User)
	theirs := client.Create(factories.Organization.For(&other, "user"))
	theirAccount := createAccount(client, &theirs, "Theirs", "USD")

	valid := map[string]any{
		"type": "out", "date": "2026-03-12", "account_id": account.ID, "amount": 25, "category": "software",
	}

	for says, change := range map[string]map[string]any{
		"category":                        {"category": nil},
		"This category is for money":      {"category": "client_revenue"},
		"Choose one of the company's":     {"account_id": theirAccount.ID},
		"amount":                          {"amount": -5},
		"more than two decimals":          {"amount": 1.005},
		"This day hasn't come yet.":       {"date": "2099-01-01"},
		"date must be a day":              {"date": "12/03/2026"},
		"The account is in USD, not EUR.": {"currency": "EUR"},
		"doesn't go with this type":       {"to_account_id": account.ID},
		"client_id":                       {"client_id": 999999},
		"organization_id":                 {"organization_id": theirs.ID},
	} {
		arguments := map[string]any{}
		for _, from := range []map[string]any{valid, change} {
			for name, value := range from {
				if value == nil {
					delete(arguments, name)
				} else {
					arguments[name] = value
				}
			}
		}

		answer := callTool(t, client, "create-transaction", arguments)
		if !answer.Result.IsError || !strings.Contains(answer.Result.Content[0].Text, says) {
			t.Errorf("%v answered %+v, not %q", change, answer.Result, says)
		}
	}

	if count := countTransactions(t, client); count != 1 {
		t.Errorf("there are %d transactions", count)
	}
}

func TestTheAssistantIsDeepSeekWhenItHasAKey(t *testing.T) {
	without := tests.New(t)
	if services.From(without.Context()).Assistant != nil {
		t.Error("there's an assistant without a key")
	}

	// The provider has its own HTTP client, so a local server stands in for DeepSeek.
	var path, authorization, body string
	deepSeek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent, _ := io.ReadAll(r.Body)
		path, authorization, body = r.URL.Path, r.Header.Get("Authorization"), string(sent)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"Salam"},"finish_reason":"stop"}]}`)
	}))
	defer deepSeek.Close()

	client := tests.New(t, laraveltest.Env(map[string]string{
		"DEEPSEEK_API_KEY": "test-key", "DEEPSEEK_BASE_URL": deepSeek.URL,
	}))

	response, err := ai.Prompt("Hello").Provider(*services.From(client.Context()).Assistant).Run(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if response.Text != "Salam" || path != "/chat/completions" || authorization != "Bearer test-key" ||
		!strings.Contains(body, "deepseek-flash") {
		t.Errorf("the assistant said %q to %s with %s", response.Text, path, body)
	}
}
