package whatsappapikeys

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SaveAPIKey struct {
	ClientID int64  `json:"client_id"`
	Name     string `json:"name"`
}

func (f *SaveAPIKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClientID, rule.Required).Label("client"),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

type listedKey struct {
	ID         int64      `json:"id"`
	ClientID   int64      `json:"client_id"`
	ClientName string     `json:"client_name"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type listedClient struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	keys, err := db.Table("whatsapp_api_keys").
		Join("whatsapp_clients", "whatsapp_clients.id", "=", "whatsapp_api_keys.whatsapp_client_id").
		WhereEq("whatsapp_clients.user_id", user.ID).
		OrderByRaw("lower(whatsapp_clients.name)").OrderByDesc("whatsapp_api_keys.id").
		Select("whatsapp_api_keys.id", "whatsapp_api_keys.whatsapp_client_id as client_id", "whatsapp_clients.name as client_name",
			"whatsapp_api_keys.name", "whatsapp_api_keys.prefix", "whatsapp_api_keys.last_used_at", "whatsapp_api_keys.created_at").
		Get[listedKey](r)
	if err != nil {
		return web.Fail(err)
	}
	if keys == nil {
		keys = []listedKey{}
	}

	clients, err := model.Related[models.WhatsappClient](user, "whatsapp_clients").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name").
		Get[listedClient](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "WhatsApp API keys"})

	return inertia.Render("whatsapp/ApiKeys", inertia.Props{"apiKeys": keys, "clients": clients})
}

// Store makes a key for a client, which is shown once, as only its hash is kept.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveAPIKey]()
	if err != nil {
		return web.Fail(err)
	}

	client, err := model.Related[models.WhatsappClient](models.CurrentUser(r), "whatsapp_clients").Find(r, form.ClientID)
	if err != nil {
		var invalid validation.Errors
		invalid.Add("client_id", "Choose one of your clients.")

		return web.InvalidErrors(invalid)
	}

	plain, prefix, hash := actions.NewAPIKey()
	key := models.WhatsappAPIKey{Name: form.Name, Prefix: prefix, Hash: hash}
	if err := model.CreateRelated(r, &client, "api_keys", &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "apiKey", plain)

	return web.RedirectRoute("whatsapp-api-keys.index")
}

func Destroy(r *web.Request) *web.Response {
	key, err := model.Query[models.WhatsappAPIKey]().
		WhereIn("whatsapp_client_id", model.Related[models.WhatsappClient](models.CurrentUser(r), "whatsapp_clients").Select("id")).
		FromRoute(r, "key")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "API key revoked")

	return web.RedirectRoute("whatsapp-api-keys.index")
}
