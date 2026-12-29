package clients

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// The mobile API reads and saves clients with the same rules as the pages.

func MobileIndex(r *web.Request) *web.Response {
	clients, err := model.Related[models.Client](models.CurrentUser(r), "clients").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range clients {
		withIdentifiers(&clients[i])
	}

	return web.JSON(map[string]any{"clients": append([]models.Client{}, clients...), "regions": models.ClientRegions})
}

func MobileShow(r *web.Request) *web.Response {
	client, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(withIdentifiers(&client))
}

func MobileStore(r *web.Request) *web.Response {
	var client models.Client
	if err := fillFrom(r, &client); err != nil {
		return web.Fail(err)
	}
	if err := model.CreateRelated(r, models.CurrentUser(r), &client, "clients"); err != nil {
		return web.Fail(err)
	}

	return web.Created(client)
}

func MobileUpdate(r *web.Request) *web.Response {
	client, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := fillFrom(r, &client); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &client); err != nil {
		return web.Fail(err)
	}

	return web.JSON(client)
}

func fillFrom(r *web.Request, client *models.Client) error {
	form, err := r.Validate[SaveClient]()
	if err == nil {
		err = form.missingIdentifier()
	}
	if err != nil {
		return err
	}
	form.fill(client)

	return nil
}

func withIdentifiers(client *models.Client) *models.Client {
	if client.Identifiers.V == nil {
		client.Identifiers.V = map[string]string{}
	}

	return client
}
