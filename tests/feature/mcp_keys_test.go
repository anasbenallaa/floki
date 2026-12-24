package feature_test

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var listTools = map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}

// makeMCPKey signs the user in, makes a key on the settings page, and returns the key that the page shows once.
func makeMCPKey(t *testing.T, client *laraveltest.Client, user *models.User, name string) (*laraveltest.Client, string) {
	t.Helper()

	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/dashboard")
	// The browser follows the redirect to the page, which has the key that was flashed.
	page := browser.Post("/settings/mcp", url.Values{"name": {name}}).AssertRedirect("/settings/mcp")
	// The list only has the start of a key, so this finds the whole one that the page shows once.
	key := regexp.MustCompile(`flm_[0-9a-f]{48}`).FindString(page.Body)
	if key == "" {
		t.Fatalf("the page doesn't show the new key: %s", page.Body)
	}

	return browser, key
}

func TestMCPKeysOpenTheServerUntilTheyAreRevoked(t *testing.T) {
	// No MCP_TOKEN, so only a key of the app opens the server.
	client := mcpApp(t, "MCP_TOKEN", "")
	user, _, _ := llcOwner(client)
	other := client.Create(factories.User)

	browser, key := makeMCPKey(t, client, &user, "Claude")

	stored, err := model.Query[models.MCPKey]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.UserID != user.ID || stored.Hash == key || strings.Contains(stored.Hash, key) || stored.Prefix != key[:12] {
		t.Errorf("stored %+v", stored)
	}
	if stored.LastUsedAt != nil {
		t.Error("a new key is used already")
	}

	// The key is shown once, and the link is the app's.
	page := browser.Get("/settings/mcp").AssertOK()
	if strings.Contains(page.Body, key) {
		t.Error("the page shows the key again")
	}
	if !strings.Contains(strings.ReplaceAll(page.Body, `\/`, "/"), "/mcp") {
		t.Errorf("the page has no MCP link: %s", page.Body)
	}

	client.WithToken(key).PostJSON("/mcp", listTools).AssertOK()
	answer := client.WithToken(key).PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "list-accounts", "arguments": map[string]any{}}}).AssertOK()
	if !strings.Contains(answer.Body, "Wise USD") {
		t.Errorf("the key doesn't open its user's books: %s", answer.Body)
	}

	stored, err = model.Query[models.MCPKey]().First(client.Context())
	if err != nil || stored.LastUsedAt == nil {
		t.Errorf("the key's use isn't recorded: %v %+v", err, stored)
	}

	path := fmt.Sprintf("/settings/mcp/%d", stored.ID)
	client.ActingAs(&other).Delete(path).AssertNotFound()
	client.WithToken(key).PostJSON("/mcp", listTools).AssertOK()

	browser.Delete(path).AssertRedirect("/settings/mcp")
	client.WithToken(key).PostJSON("/mcp", listTools).AssertUnauthorized()
}

func TestMCPKeysStandForTheirOwnUser(t *testing.T) {
	client := mcpApp(t, "MCP_TOKEN", "")
	llcOwner(client)
	other := client.Create(factories.User)

	// MCP_USER_EMAIL is only for MCP_TOKEN, so a second user's key opens the second user's books.
	_, key := makeMCPKey(t, client, &other, "Grok")

	answer := client.WithToken(key).PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "list-accounts", "arguments": map[string]any{}}}).AssertOK()
	if strings.Contains(answer.Body, "Wise USD") {
		t.Errorf("the key opens another user's books: %s", answer.Body)
	}
}

func TestTheMCPTokenStillWorksNextToKeys(t *testing.T) {
	client := mcpApp(t)
	user := client.Create(factories.User)
	_, key := makeMCPKey(t, client, &user, "Cursor")

	client.WithToken(mcpToken).PostJSON("/mcp", listTools).AssertOK()
	client.WithToken(key).PostJSON("/mcp", listTools).AssertOK()
	client.PostJSON("/mcp", listTools).AssertUnauthorized()
	client.WithToken("flm_"+strings.Repeat("0", 48)).PostJSON("/mcp", listTools).AssertUnauthorized()
	client.WithHeader("Authorization", key).PostJSON("/mcp", listTools).AssertUnauthorized()
}

func TestMCPKeysNeedASignedInUserAndAName(t *testing.T) {
	client := mcpApp(t)
	user := client.Create(factories.User)

	client.Get("/settings/mcp").AssertRedirect("/login")
	client.Post("/settings/mcp", url.Values{"name": {"Claude"}}).AssertRedirect("/login")
	client.ActingAs(&user).Post("/settings/mcp", url.Values{"name": {""}}).AssertInvalid("name")

	if count, err := model.Query[models.MCPKey]().Count(client.Context()); err != nil || count != 0 {
		t.Errorf("made %d keys: %v", count, err)
	}
}
