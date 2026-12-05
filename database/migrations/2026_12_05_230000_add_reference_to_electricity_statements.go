package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/models"
)

// addReferenceToElectricityStatements gives the receipts from before their time of creation as a reference, which
// is then theirs for good, in the time zone of the owner. Two that were made in the same second get the second after.
func addReferenceToElectricityStatements(ctx context.Context) error {
	err := schema.Alter(ctx, "electricity_statements", func(table *schema.Blueprint) {
		table.String("reference").Nullable()
	})
	if err != nil {
		return err
	}

	type statement struct {
		ID        int64
		UserID    int64
		CreatedAt time.Time
	}

	statements, err := db.Select[statement](ctx, `
		select id, user_id, created_at from electricity_statements order by created_at, id`)
	if err != nil {
		return err
	}

	zone, err := models.ElectricityLocation()
	if err != nil {
		return err
	}

	taken := map[[2]any]bool{}
	for _, statement := range statements {
		at := statement.CreatedAt.In(zone)
		reference := models.ElectricityReference(at)
		for taken[[2]any{statement.UserID, reference}] {
			at = at.Add(time.Second)
			reference = models.ElectricityReference(at)
		}
		taken[[2]any{statement.UserID, reference}] = true

		_, err := db.Exec(ctx, `update electricity_statements set reference = $1 where id = $2`, reference, statement.ID)
		if err != nil {
			return err
		}
	}

	err = schema.Alter(ctx, "electricity_statements", func(table *schema.Blueprint) {
		table.String("reference").Change()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "electricity_statements", func(table *schema.Blueprint) {
		table.Unique("user_id", "reference")
	})
}
