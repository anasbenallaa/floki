package whatsappclients

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type SaveClient struct {
	Name string `json:"name"`
}

func (f *SaveClient) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

func Index(r *web.Request) *web.Response {
	clients, err := model.Related[models.WhatsappClient](models.CurrentUser(r), "whatsapp_clients").
		With("numbers").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "WhatsApp numbers"})

	return inertia.Render("whatsapp/Clients", inertia.Props{
		"clients":     clients,
		"isConnected": services.From(r).Wasla.IsConfigured(),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveClient]()
	if err != nil {
		return web.Fail(err)
	}

	client := models.WhatsappClient{Name: form.Name}
	if err := model.CreateRelated(r, models.CurrentUser(r), "whatsapp_clients", &client); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Client added")

	return web.RedirectRoute("whatsapp-clients.index")
}

func Update(r *web.Request) *web.Response {
	client, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveClient]()
	if err != nil {
		return web.Fail(err)
	}

	client.Name = form.Name
	if err := model.Save(r, &client); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Client saved")

	return web.RedirectRoute("whatsapp-clients.index")
}

// Destroy deletes a client once it has no numbers left, so that no number stays linked in Wasla without a page.
func Destroy(r *web.Request) *web.Response {
	client, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	numbers, err := model.Related[models.WhatsappNumber](&client, "numbers").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if numbers > 0 {
		inertia.Flash(r, "toast", "Delete the client's numbers first.")

		return web.RedirectRoute("whatsapp-clients.index")
	}

	if err := model.Delete(r, &client); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Client deleted")

	return web.RedirectRoute("whatsapp-clients.index")
}

// Find returns a client of the user from the route.
func Find(r *web.Request) (models.WhatsappClient, error) {
	return model.Related[models.WhatsappClient](models.CurrentUser(r), "whatsapp_clients").FromRoute(r, "client")
}
