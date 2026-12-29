package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func init() {
	All = append(All, db.Migration{Name: "2026_12_29_180000_add_elevated_until_to_mobile_devices_table", Run: addElevatedUntilToMobileDevicesTable})
}

func addElevatedUntilToMobileDevicesTable(ctx context.Context) error {
	return schema.Alter(ctx, "mobile_devices", func(table *schema.Blueprint) {
		// Until when this one device may open the vault and the buckets, after its user gave the password again.
		table.Timestamp("elevated_until").Nullable()
	})
}
