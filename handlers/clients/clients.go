package clients

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SaveClient struct {
	Type        models.ClientType   `json:"type"`
	Status      models.ClientStatus `json:"status"`
	Name        string              `json:"name"`
	Country     string              `json:"country"`
	Identifiers map[string]*string  `json:"identifiers"`
	Email       *string             `json:"email"`
	Phone       *string             `json:"phone"`
	Address     *string             `json:"address"`
	City        *string             `json:"city"`
	State       *string             `json:"state"`
	ZipCode     *string             `json:"zip_code"`
}

func (f *SaveClient) Rules() validation.Rules {
	isAmerican := f.Country == "US"

	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.ClientTypes...)),
		rule.Field(&f.Status, rule.Required, rule.In(models.ClientStatuses...)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Country, rule.Required, rule.Regex(`^[A-Z]{2}$`)),
		rule.Field(&f.Identifiers, rule.Each(rule.Func(f.validateIdentifier))),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.State, rule.When(isAmerican,
			rule.Message(rule.Regex(`^[A-Z]{2}$`), "Use the state's two letters, like NY."))),
		rule.Field(&f.ZipCode, rule.Max(20), rule.When(isAmerican,
			rule.Message(rule.Regex(`^\d{5}(-\d{4})?$`), "Write the ZIP code like 10001."))).Label("postal code"),
	)
}

// missingIdentifier asks for the number that every client of the country and type has, like the SIREN or SIRET of a
// company in France. It fails the field of the number, so the form shows it there.
// MissingIdentifier is missingIdentifier, for callers outside the pages, like the MCP server.
func (f *SaveClient) MissingIdentifier() error {
	return f.missingIdentifier()
}

func (f *SaveClient) missingIdentifier() error {
	for _, identifier := range models.ClientIdentifiers(f.Type, f.Country) {
		if !identifier.Required {
			continue
		}

		if text := f.Identifiers[identifier.Key]; text == nil || strings.TrimSpace(*text) == "" {
			message := "The " + identifier.Label + " is needed for a client like this."

			return &web.InputError{Fields: validation.Errors{{Field: "identifiers." + identifier.Key, Messages: []string{message}}}}
		}
	}

	return nil
}

func (f *SaveClient) validateIdentifier(_ context.Context, field validation.Field) error {
	identifiers := models.ClientIdentifiers(f.Type, f.Country)
	i := slices.IndexFunc(identifiers, func(identifier models.ClientIdentifier) bool {
		return strings.HasSuffix(field.Path, "."+identifier.Key)
	})

	// The form may still have numbers of the type or country that was chosen before, which aren't saved...
	if i < 0 {
		return nil
	}

	if _, ok := identifiers[i].Parse(field.String()); ok {
		return nil
	}

	if identifiers[i].Example == "" {
		return field.Fail("This number is too long.")
	}

	return field.Fail(fmt.Sprintf("Write it like %s.", identifiers[i].Example))
}

// Fill is fill, for callers outside the pages, like the MCP server.
func (f *SaveClient) Fill(client *models.Client) {
	f.fill(client)
}

func (f *SaveClient) fill(client *models.Client) {
	client.Type = f.Type
	client.Status = f.Status
	client.Name = f.Name
	client.Country = f.Country
	client.Email = f.Email
	client.Phone = f.Phone
	client.Address = f.Address
	client.City = f.City
	client.State = nil
	client.ZipCode = f.ZipCode
	client.Identifiers.V = map[string]string{}

	if f.Country == "US" {
		client.State = f.State
	}

	for _, identifier := range models.ClientIdentifiers(f.Type, f.Country) {
		if text := f.Identifiers[identifier.Key]; text != nil {
			client.Identifiers.V[identifier.Key], _ = identifier.Parse(*text)
		}
	}
}

func Index(r *web.Request) *web.Response {
	clients, err := model.Related[models.Client](models.CurrentUser(r), "clients").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Clients"})

	return inertia.Render("clients/Index", inertia.Props{"clients": clients})
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "New client"})

	return inertia.Render("clients/Create", inertia.Props{"regions": models.ClientRegions})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveClient]()
	if err == nil {
		err = form.missingIdentifier()
	}
	if err != nil {
		return web.Fail(err)
	}

	var client models.Client
	form.fill(&client)

	if err := model.CreateRelated(r, models.CurrentUser(r), &client, "clients"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Client saved")

	return web.RedirectRoute("clients.index")
}

func Edit(r *web.Request) *web.Response {
	client, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: client.Name})

	return inertia.Render("clients/Edit", inertia.Props{"client": client, "regions": models.ClientRegions})
}

func Update(r *web.Request) *web.Response {
	client, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveClient]()
	if err == nil {
		err = form.missingIdentifier()
	}
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&client)

	if err := model.Save(r, &client); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Client saved")

	return web.RedirectRoute("clients.edit", "client", client.ID)
}

func Destroy(r *web.Request) *web.Response {
	client, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		// What they paid stays, with their name, and so do their details on the invoices...
		_, err := model.Query[models.Invoice]().
			WhereEq("client_id", client.ID).
			Update(ctx, db.Values{
				"client_id":      nil,
				"client_name":    client.Name,
				"saved_customer": db.NewJSON(client.Customer()),
			})
		if err != nil {
			return err
		}

		_, err = model.Related[models.Income](&client, "incomes").
			Update(ctx, db.Values{"client_id": nil, "client_name": client.Name})
		if err != nil {
			return err
		}

		return model.Delete(ctx, &client)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Client deleted")

	return web.RedirectRoute("clients.index")
}

func find(r *web.Request) (models.Client, error) {
	return model.Related[models.Client](models.CurrentUser(r), "clients").FromRoute(r, "client")
}
