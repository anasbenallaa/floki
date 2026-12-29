package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func init() {
	All = append(All, db.Migration{Name: "2026_12_29_170000_create_mobile_devices_tables", Run: createMobileDevicesTables})
}

func createMobileDevicesTables(ctx context.Context) error {
	err := schema.Create(ctx, "mobile_devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		// Only a SHA-256 hash of the token is kept...
		table.String("hash").Unique()
		// A hash of the password's hash, so changing the password signs every device out.
		table.String("password_fingerprint")
		table.String("ip")
		table.Timestamp("last_used_at")
		table.Timestamp("expires_at")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "mobile_logins", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.String("hash").Unique()
		table.String("code_hash")
		table.String("password_fingerprint")
		table.String("ip")
		table.Integer("attempts").Default(0)
		table.Timestamp("approved_at").Nullable()
		table.Timestamp("expires_at")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "mobile_audits", func(table *schema.Blueprint) {
		table.ID()
		// Missing for a failed login with an email that nobody has.
		table.ForeignID("user_id").Nullable().Index().Constrained().CascadeOnDelete()
		table.String("event")
		table.String("device").Nullable()
		table.String("ip")
		table.Timestamps()
	})
}
