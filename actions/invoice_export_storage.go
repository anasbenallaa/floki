package actions

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/storage"
)

// InvoiceExportStorage returns where the PDFs of invoice exports are kept: the app's existing s3 disk (Cloudflare R2 or
// another S3-compatible service) when its bucket and credentials are set, whatever FILESYSTEM_DISK is, otherwise the
// local disk.
func InvoiceExportStorage(ctx context.Context) *storage.Disk {
	if disk, ok := config.From(ctx).Filesystems.Disks["s3"].(config.S3Disk); ok &&
		disk.Bucket != "" && disk.Credentials.AccessKeyID != "" && disk.Credentials.SecretAccessKey != "" {
		return storage.From(ctx).Disk("s3")
	}

	return storage.From(ctx).Disk("local")
}
