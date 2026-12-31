package feature_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestInvoiceExportUsesTheExistingS3Disk(t *testing.T) {
	t.Setenv("CHROME_PATH", "/nonexistent/chrome")

	var mu sync.Mutex
	objects := map[string][]byte{}
	puts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if auth := r.Header.Get("Authorization"); !strings.Contains(auth, "Credential=existing-key/") || !strings.Contains(auth, "/auto/s3/") {
			http.Error(w, "unexpected signature", http.StatusForbidden)
			return
		}
		switch r.Method {
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			objects[r.URL.Path] = body
			puts++
		case http.MethodGet, http.MethodHead:
			body, ok := objects[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/pdf")
			http.ServeContent(w, r, "invoices.pdf", time.Unix(0, 0), bytes.NewReader(body))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(server.Close)

	// The default disk stays local: the exports still go to s3 when its bucket and credentials are set.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"FILESYSTEM_DISK":             "local",
		"AWS_ACCESS_KEY_ID":           "existing-key",
		"AWS_SECRET_ACCESS_KEY":       "existing-secret",
		"AWS_DEFAULT_REGION":          "auto",
		"AWS_BUCKET":                  "existing-bucket",
		"AWS_ENDPOINT":                server.URL,
		"AWS_USE_PATH_STYLE_ENDPOINT": "true",
	}), laraveltest.FakeDisk("local"))
	ctx := client.Context()
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	datedInvoice(client, &organization, "2026-1", "2026-11-02")
	browser := client.ActingAs(&user)

	fingerprint := fingerprintOf(t, client, &organization, 4)
	path := actions.InvoiceExportPath(organization.ID, fingerprint)
	local := storage.From(ctx).Disk("local")

	// A PDF that only exists locally isn't reused when s3 is configured.
	if err := local.Put(ctx, path, []byte("%PDF-1.7 local")); err != nil {
		t.Fatal(err)
	}
	browser.WithoutRedirects().Post("/income/self-employed/2026/invoice-export?quarter=4", nil).AssertFound()
	exports := exportsOf(t, client)
	if len(exports) != 1 || exports[0].Status != models.InvoiceExportPending {
		t.Fatalf("exports = %+v", exports)
	}

	export := exports[0]
	export.Fingerprint = &fingerprint
	if err := actions.CompleteInvoiceExport(ctx, &export, []byte("%PDF-1.7 s3")); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	stored := string(objects["/existing-bucket/"+path])
	mu.Unlock()
	if stored != "%PDF-1.7 s3" {
		t.Errorf("s3 object = %q", stored)
	}
	if body, err := local.Get(ctx, path); err != nil || string(body) != "%PDF-1.7 local" {
		t.Errorf("local object = %q, %v", body, err)
	}

	browser.WithoutRedirects().Post("/income/self-employed/2026/invoice-export?quarter=4", nil).AssertFound()

	queued := models.InvoiceExport{
		OrganizationID: organization.ID,
		UserID:         user.ID,
		Year:           2026,
		Quarter:        4,
		Status:         models.InvoiceExportPending,
		Filename:       "invoices-2026-Q4.pdf",
	}
	if err := model.Create(ctx, &queued); err != nil {
		t.Fatal(err)
	}
	if err := actions.ProcessInvoiceExports(ctx); err != nil {
		t.Fatal(err)
	}

	exports = exportsOf(t, client)
	if len(exports) != 3 {
		t.Fatalf("exports = %+v", exports)
	}
	for _, e := range exports {
		if e.Status != models.InvoiceExportReady {
			t.Errorf("export = %+v, want ready", e)
		}
		response := browser.Get("/income/invoice-exports/" + itoa(e.ID)).AssertOK()
		if response.Body != "%PDF-1.7 s3" {
			t.Errorf("download = %q", response.Body)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if puts != 1 {
		t.Errorf("uploads to s3 = %d, want 1", puts)
	}
}

func TestInvoiceExportFallsBackToLocalStorageWithoutS3(t *testing.T) {
	for _, missing := range []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_BUCKET"} {
		t.Run(missing, func(t *testing.T) {
			env := map[string]string{
				"FILESYSTEM_DISK":             "local",
				"AWS_ACCESS_KEY_ID":           "existing-key",
				"AWS_SECRET_ACCESS_KEY":       "existing-secret",
				"AWS_BUCKET":                  "existing-bucket",
				"AWS_ENDPOINT":                "http://127.0.0.1:1",
				"AWS_USE_PATH_STYLE_ENDPOINT": "true",
			}
			env[missing] = ""
			client := tests.New(t, laraveltest.Env(env), laraveltest.FakeDisk("local"))
			ctx := client.Context()
			user := client.Create(factories.User)
			organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
			datedInvoice(client, &organization, "2026-1", "2026-11-02")

			fingerprint := fingerprintOf(t, client, &organization, 4)
			export := models.InvoiceExport{
				OrganizationID: organization.ID,
				UserID:         user.ID,
				Year:           2026,
				Quarter:        4,
				Status:         models.InvoiceExportProcessing,
				Fingerprint:    &fingerprint,
				Filename:       "invoices-2026-Q4.pdf",
			}
			if err := model.Create(ctx, &export); err != nil {
				t.Fatal(err)
			}
			if err := actions.CompleteInvoiceExport(ctx, &export, []byte("%PDF-1.7 local")); err != nil {
				t.Fatal(err)
			}

			path := actions.InvoiceExportPath(organization.ID, fingerprint)
			if body, err := storage.From(ctx).Disk("local").Get(ctx, path); err != nil || string(body) != "%PDF-1.7 local" {
				t.Errorf("local object = %q, %v", body, err)
			}
			response := client.ActingAs(&user).Get("/income/invoice-exports/" + itoa(export.ID)).AssertOK()
			if response.Body != "%PDF-1.7 local" {
				t.Errorf("download = %q", response.Body)
			}
		})
	}
}
