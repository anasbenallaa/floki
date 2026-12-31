package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	// InvoiceExportInterval is how often the queue of invoice exports is checked.
	InvoiceExportInterval = 5 * time.Second
	// invoiceExportTimeout is how long the browser gets to draw one PDF.
	invoiceExportTimeout = 5 * time.Minute
	// invoiceExportAttempts is how many times an export is tried before it fails.
	invoiceExportAttempts = 2
)

// InvoiceExportPath is where the PDF of a fingerprint is kept.
func InvoiceExportPath(organizationID int64, fingerprint string) string {
	return fmt.Sprintf("invoice-exports/%d/%s.pdf", organizationID, fingerprint)
}

// HashExportToken hashes the token that lets the headless browser open the print page.
func HashExportToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func newExportToken() string {
	return rand.Text() + rand.Text()
}

// ProcessInvoiceExports makes the PDFs of the invoice exports that wait in the queue, one at a time.
func ProcessInvoiceExports(ctx context.Context) error {
	// An export that was being made when the app stopped is tried again.
	stale := time.Now().Add(-invoiceExportTimeout - time.Minute)
	if _, err := model.Query[models.InvoiceExport]().
		WhereEq("status", models.InvoiceExportProcessing).
		WhereLt("started_at", stale).
		Update(ctx, db.Values{"status": models.InvoiceExportPending, "token_hash": nil}); err != nil {
		return err
	}

	for {
		waiting, err := model.Query[models.InvoiceExport]().
			WhereEq("status", models.InvoiceExportPending).
			OrderBy("id").
			Limit(1).
			Get(ctx)
		if err != nil || len(waiting) == 0 {
			return err
		}

		export := waiting[0]
		claimed, err := model.Query[models.InvoiceExport]().
			WhereEq("id", export.ID).
			WhereEq("status", models.InvoiceExportPending).
			Update(ctx, db.Values{
				"status":     models.InvoiceExportProcessing,
				"started_at": time.Now(),
				"attempts":   export.Attempts + 1,
			})
		if err != nil {
			return err
		}
		if claimed == 0 {
			continue
		}
		export.Attempts++

		if err := processInvoiceExport(ctx, &export); err != nil {
			slog.WarnContext(ctx, "An invoice export failed.", "export", export.ID, "error", err)
			if err := failInvoiceExport(ctx, &export); err != nil {
				return err
			}
		}
	}
}

func processInvoiceExport(ctx context.Context, export *models.InvoiceExport) error {
	organization, err := model.Query[models.Organization]().WhereEq("id", export.OrganizationID).First(ctx)
	if err != nil {
		return err
	}

	invoices, err := FindExportInvoices(ctx, &organization, int(export.Year), int(export.Quarter))
	if err != nil {
		return err
	}
	if len(invoices) == 0 {
		return failInvoiceExportFinally(ctx, export, "There are no invoices in "+InvoiceExportLabel(export.Year, export.Quarter)+".")
	}

	fingerprint, err := InvoiceExportFingerprint(ctx, &organization, invoices)
	if err != nil {
		return err
	}
	path := InvoiceExportPath(organization.ID, fingerprint)

	exists, err := InvoiceExportStorage(ctx).Exists(ctx, path)
	if err != nil {
		return err
	}
	if exists {
		return finishInvoiceExport(ctx, export, fingerprint, path)
	}

	token := newExportToken()
	if _, err := model.Query[models.InvoiceExport]().WhereEq("id", export.ID).
		Update(ctx, db.Values{"token_hash": HashExportToken(token), "fingerprint": fingerprint}); err != nil {
		return err
	}

	port := config.From(ctx).Server.Port
	url := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) +
		fmt.Sprintf("/internal/invoice-exports/%d?token=%s", export.ID, token)

	browse, cancel := context.WithTimeout(ctx, invoiceExportTimeout)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- OpenInBrowser(browse, url) }()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			if err == nil {
				err = errors.New("the browser closed before the PDF was made")
			}
			return err
		case <-browse.Done():
			// The page may have stored the PDF just before the browser was stopped.
			if ready, err := invoiceExportReady(ctx, export.ID); err == nil && ready {
				return nil
			}
			return errors.New("the PDF wasn't made in time")
		case <-ticker.C:
			ready, err := invoiceExportReady(ctx, export.ID)
			if err != nil {
				return err
			}
			if ready {
				return nil
			}
			current, err := model.Query[models.InvoiceExport]().WhereEq("id", export.ID).First(ctx)
			if err != nil {
				return err
			}
			if current.Status == models.InvoiceExportFailed {
				return nil
			}
		}
	}
}

func invoiceExportReady(ctx context.Context, id int64) (bool, error) {
	export, err := model.Query[models.InvoiceExport]().WhereEq("id", id).First(ctx)
	if err != nil {
		return false, err
	}

	return export.Status == models.InvoiceExportReady, nil
}

// finishInvoiceExport marks an export ready and tells the user, with a link to download it.
func finishInvoiceExport(ctx context.Context, export *models.InvoiceExport, fingerprint, path string) error {
	_, err := model.Query[models.InvoiceExport]().WhereEq("id", export.ID).Update(ctx, db.Values{
		"status":      models.InvoiceExportReady,
		"fingerprint": fingerprint,
		"path":        path,
		"token_hash":  nil,
	})
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.Alert{
		UserID:      export.UserID,
		Category:    "Invoices",
		Title:       "Invoices PDF ready — " + InvoiceExportLabel(export.Year, export.Quarter),
		Description: "Click to download " + export.Filename + ".",
		URL:         fmt.Sprintf("/income/invoice-exports/%d", export.ID),
	})
}

// CompleteInvoiceExport stores the PDF that the headless browser drew, and tells the user.
func CompleteInvoiceExport(ctx context.Context, export *models.InvoiceExport, pdf []byte) error {
	if export.Fingerprint == nil {
		return errors.New("the export has no fingerprint")
	}
	path := InvoiceExportPath(export.OrganizationID, *export.Fingerprint)
	if err := InvoiceExportStorage(ctx).Put(ctx, path, pdf); err != nil {
		return err
	}

	return finishInvoiceExport(ctx, export, *export.Fingerprint, path)
}

// FailInvoiceExport records that the browser couldn't draw the PDF.
func FailInvoiceExport(ctx context.Context, export *models.InvoiceExport, reason string) error {
	slog.WarnContext(ctx, "An invoice export failed in the browser.", "export", export.ID, "reason", reason)

	return failInvoiceExport(ctx, export)
}

func failInvoiceExport(ctx context.Context, export *models.InvoiceExport) error {
	if export.Attempts < invoiceExportAttempts {
		_, err := model.Query[models.InvoiceExport]().WhereEq("id", export.ID).
			Update(ctx, db.Values{"status": models.InvoiceExportPending, "token_hash": nil})

		return err
	}

	return failInvoiceExportFinally(ctx, export, "Try again in a moment.")
}

func failInvoiceExportFinally(ctx context.Context, export *models.InvoiceExport, description string) error {
	_, err := model.Query[models.InvoiceExport]().WhereEq("id", export.ID).
		Update(ctx, db.Values{"status": models.InvoiceExportFailed, "token_hash": nil})
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.Alert{
		UserID:      export.UserID,
		Category:    "Invoices",
		Title:       "Invoices PDF failed — " + InvoiceExportLabel(export.Year, export.Quarter),
		Description: description,
		URL:         fmt.Sprintf("/income/self-employed/%d", export.Year),
	})
}
