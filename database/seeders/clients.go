package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// clients adds the ones that the user doesn't have yet, by their name.
func clients(ctx context.Context) error {
	data, err := readData(ctx)
	if err != nil || len(data.Clients) == 0 {
		return err
	}

	user, err := seededUser(ctx)
	if err != nil {
		return err
	}

	for _, client := range data.Clients {
		exists, err := model.Related[models.Client](&user, "clients").WhereEq("name", client.Name).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		if err := model.CreateRelated(ctx, &user, "clients", &client); err != nil {
			return err
		}
	}

	return nil
}
