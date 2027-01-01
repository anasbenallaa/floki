package feature_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestVaultServersRequireVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/vault/servers").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/vault/servers").AssertRedirect("/email/verify")
}

func TestVaultServerSecretsAreEncryptedAndWriteOnly(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	secretPassword := "super-secret-ssh-pass-98765"
	secretKey := "-----BEGIN OPENSSH PRIVATE KEY-----\nFAKEKEYBODY\n-----END OPENSSH PRIVATE KEY-----"
	secretPassphrase := "my-key-passphrase-4321"

	// Create password-authenticated server.
	browser.
		Post("/vault/servers", url.Values{
			"name":      {"Prod VPS"},
			"tag":       {"hetzner"},
			"host":      {"203.0.113.10"},
			"port":      {"2222"},
			"username":  {"deploy"},
			"auth_type": {"password"},
			"password":  {secretPassword},
			"notes":     {"Primary Coolify host"},
		}).
		AssertRedirect("/vault/servers").
		AssertFlash("toast", "Server saved")

	server, err := model.Query[models.Server]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if server.UserID != user.ID || server.Password == nil || server.Password.Value != secretPassword {
		t.Fatalf("password did not round-trip through encryption: %+v", server)
	}
	// Plaintext password & notes must NEVER be stored unencrypted in DB.
	client.AssertDatabaseMissing("servers", db.Values{"password": secretPassword})
	client.AssertDatabaseMissing("servers", db.Values{"notes": "Primary Coolify host"})

	// Index page must NEVER leak secret.
	browser.Get("/vault/servers").
		AssertOK().
		AssertInertia("vault/Servers").
		AssertDontSee(secretPassword)

	// Show page is locked before unlock.
	serverPath := "/vault/servers/" + strconv.FormatInt(server.ID, 10)
	browser.Get(serverPath).
		AssertOK().
		AssertInertia("vault/Locked").
		AssertDontSee(secretPassword)

	// Unlock the vault with account password.
	browser.From(serverPath).Post("/vault/unlock", url.Values{"password": {"password"}}).
		AssertRedirectBackWithoutErrors()

	// Even when unlocked, Show page MUST NOT return the saved password.
	browser.Get(serverPath).
		AssertOK().
		AssertInertia("vault/Server").
		AssertProp("server.has_password", true).
		AssertHeaderContains("Cache-Control", "no-store").
		AssertDontSee(secretPassword)

	// Updating with blank password keeps existing saved password.
	browser.
		Patch(serverPath, url.Values{
			"name":      {"Prod VPS Renamed"},
			"host":      {"203.0.113.10"},
			"port":      {"2222"},
			"username":  {"deploy"},
			"auth_type": {"password"},
			"password":  {""},
		}).
		AssertRedirect(serverPath)

	reloaded, err := model.Find[models.Server](client.Context(), server.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Name != "Prod VPS Renamed" || reloaded.Password == nil || reloaded.Password.Value != secretPassword {
		t.Fatalf("blank password on update did not keep existing secret")
	}

	// Switching to private key + passphrase encrypts both and never exposes them.
	browser.
		Patch(serverPath, url.Values{
			"name":        {"Prod VPS Renamed"},
			"host":        {"203.0.113.10"},
			"port":        {"2222"},
			"username":    {"deploy"},
			"auth_type":   {"private_key"},
			"private_key": {secretKey},
			"passphrase":  {secretPassphrase},
		}).
		AssertRedirect(serverPath)

	client.AssertDatabaseMissing("servers", db.Values{"private_key": secretKey})
	client.AssertDatabaseMissing("servers", db.Values{"passphrase": secretPassphrase})

	browser.Get(serverPath).
		AssertOK().
		AssertInertia("vault/Server").
		AssertProp("server.has_private_key", true).
		AssertProp("server.has_passphrase", true).
		AssertDontSee(secretKey).
		AssertDontSee(secretPassphrase).
		AssertDontSee(secretPassword)
}

func TestVaultServerOwnershipIsolation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).
		Post("/vault/servers", url.Values{
			"name":      {"Owner Server"},
			"host":      {"10.0.0.5"},
			"port":      {"22"},
			"username":  {"root"},
			"auth_type": {"password"},
			"password":  {"owner-secret"},
		}).
		AssertRedirect("/vault/servers")

	server, err := model.Query[models.Server]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(server.ID, 10)

	// Other user unlocks their own vault, still cannot touch owner's server.
	otherBrowser := client.ActingAs(&other)
	otherBrowser.From("/vault/servers").Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()

	otherBrowser.Get("/vault/servers/" + id).AssertNotFound()
	otherBrowser.Patch("/vault/servers/"+id, url.Values{"name": {"Hacked"}}).AssertNotFound()
	otherBrowser.Delete("/vault/servers/" + id).AssertNotFound()
	otherBrowser.Delete("/vault/servers/" + id + "/host-key").AssertNotFound()
	otherBrowser.Get("/vault/servers/" + id + "/terminal").AssertNotFound()
	otherBrowser.PostJSON("/vault/servers/"+id+"/terminal/ticket", nil).AssertNotFound()
}

func TestTerminalRequiresRecentReauthAndValidOriginAndTicket(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.
		Post("/vault/servers", url.Values{
			"name":      {"App Box"},
			"host":      {"192.0.2.50"},
			"port":      {"22"},
			"username":  {"root"},
			"auth_type": {"password"},
			"password":  {"box-pass"},
		}).
		AssertRedirect("/vault/servers")

	server, err := model.Query[models.Server]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(server.ID, 10)

	// Before unlock: terminal page is locked, ticket returns 423 Locked.
	browser.Get("/vault/servers/" + id + "/terminal").
		AssertOK().
		AssertInertia("vault/Locked")
	browser.PostJSON("/vault/servers/"+id+"/terminal/ticket", nil).
		AssertStatus(http.StatusLocked)

	// Unlock vault.
	browser.From("/vault/servers/"+id+"/terminal").Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()

	// Terminal page opens now, without leaking secret.
	browser.Get("/vault/servers/"+id+"/terminal").
		AssertOK().
		AssertInertia("vault/ServerTerminal").
		AssertHeaderContains("Cache-Control", "no-store").
		AssertDontSee("box-pass")

	// Ticket succeeds and sets Cache-Control: no-store.
	ticketRes := browser.PostJSON("/vault/servers/"+id+"/terminal/ticket", nil).
		AssertOK().
		AssertHeaderContains("Cache-Control", "no-store")
	var payload struct {
		Ticket string `json:"ticket"`
	}
	if err := json.Unmarshal([]byte(ticketRes.Body), &payload); err != nil {
		t.Fatalf("unmarshal ticket: %v", err)
	}
	if payload.Ticket == "" {
		t.Fatal("expected non-empty ticket")
	}

	// WS endpoint rejects missing Origin.
	browser.
		Get("/vault/servers/" + id + "/terminal/ws?ticket=" + url.QueryEscape(payload.Ticket)).
		AssertStatus(http.StatusForbidden)

	// WS endpoint rejects cross-origin Origin.
	browser.
		WithHeader("Origin", "https://evil.example.com").
		Get("/vault/servers/" + id + "/terminal/ws?ticket=" + url.QueryEscape(payload.Ticket)).
		AssertStatus(http.StatusForbidden)

	// WS endpoint rejects invalid ticket even with valid Origin.
	browser.
		WithHeader("Origin", "http://localhost").
		Get("/vault/servers/" + id + "/terminal/ws?ticket=bogus-ticket").
		AssertStatus(http.StatusForbidden)

	// After 11 minutes: general vault (15 min) is still unlocked, but terminal (10 min) requires re-auth!
	client.Travel(11 * time.Minute)
	browser.Get("/vault/servers/" + id).AssertOK().AssertInertia("vault/Server")
	browser.Get("/vault/servers/" + id + "/terminal").AssertOK().AssertInertia("vault/Locked")
	browser.PostJSON("/vault/servers/"+id+"/terminal/ticket", nil).AssertStatus(http.StatusLocked)
}

func TestVaultServerHostKeyReset(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.
		Post("/vault/servers", url.Values{
			"name":      {"Pinned Box"},
			"host":      {"198.51.100.7"},
			"port":      {"22"},
			"username":  {"root"},
			"auth_type": {"password"},
			"password":  {"pass"},
		}).
		AssertRedirect("/vault/servers")

	server, err := model.Query[models.Server]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	fp := "SHA256:testfingerprint123"
	algo := "ssh-ed25519"
	now := time.Now().UTC()
	server.HostKeyFingerprint = &fp
	server.HostKeyAlgorithm = &algo
	server.HostKeyPinnedAt = &now
	if err := model.Save(client.Context(), &server); err != nil {
		t.Fatal(err)
	}

	id := strconv.FormatInt(server.ID, 10)

	// Locked vault refuses reset.
	browser.Delete("/vault/servers/" + id + "/host-key").AssertRedirect("/vault/servers/" + id)
	reloaded, _ := model.Find[models.Server](client.Context(), server.ID)
	if reloaded.HostKeyFingerprint == nil {
		t.Fatal("host key should not be reset while vault is locked")
	}

	// Unlock vault and reset host key.
	browser.From("/vault/servers/"+id).Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()
	browser.From("/vault/servers/" + id).Delete("/vault/servers/" + id + "/host-key").AssertRedirectBackWithoutErrors()

	reloaded, _ = model.Find[models.Server](client.Context(), server.ID)
	if reloaded.HostKeyFingerprint != nil || reloaded.HostKeyAlgorithm != nil || reloaded.HostKeyPinnedAt != nil {
		t.Fatalf("expected host key fields to be cleared, got: %+v", reloaded)
	}
}
