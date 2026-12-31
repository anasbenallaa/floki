package actions

import (
	"context"
	"log/slog"
	"os"
	"sync"

	"go.laravel.com/config"
	"go.laravel.com/storage"
)

// InvoiceExportDiskName is the disk that keeps the PDFs of invoice exports when Cloudflare R2 is configured.
const InvoiceExportDiskName = "invoice-exports"

var (
	exportDiskOnce sync.Once
	exportDisk     *storage.Disk
	exportDiskErr  error
)

// InvoiceExportR2Disk returns the R2 disk for invoice exports when R2_BUCKET, R2_ACCESS_KEY_ID and
// R2_SECRET_ACCESS_KEY are set, together with R2_ACCOUNT_ID or R2_ENDPOINT. Otherwise it returns nil.
func InvoiceExportR2Disk() config.Disk {
	bucket := os.Getenv("R2_BUCKET")
	key := os.Getenv("R2_ACCESS_KEY_ID")
	secret := os.Getenv("R2_SECRET_ACCESS_KEY")
	endpoint := os.Getenv("R2_ENDPOINT")
	if endpoint == "" {
		if account := os.Getenv("R2_ACCOUNT_ID"); account != "" {
			endpoint = "https://" + account + ".r2.cloudflarestorage.com"
		}
	}
	if bucket == "" || key == "" || secret == "" || endpoint == "" {
		return nil
	}

	return config.S3Disk{
		Bucket:   bucket,
		Region:   "auto",
		Endpoint: endpoint,
		Credentials: config.AWSCredentials{
			AccessKeyID:     key,
			SecretAccessKey: secret,
		},
	}
}

// InvoiceExportStorage returns where the PDFs of invoice exports are kept: the R2 bucket when it's configured,
// otherwise the default disk of the app (which is R2 or S3 too when FILESYSTEM_DISK=s3).
func InvoiceExportStorage(ctx context.Context) *storage.Disk {
	disk := InvoiceExportR2Disk()
	if disk == nil {
		return storage.From(ctx)
	}

	exportDiskOnce.Do(func() {
		exportDisk, exportDiskErr = storage.From(ctx).Build(disk)
	})
	if exportDiskErr != nil {
		slog.ErrorContext(ctx, "The R2 disk of invoice exports couldn't be opened; using the default disk.", "error", exportDiskErr)
		return storage.From(ctx)
	}

	return exportDisk
}
