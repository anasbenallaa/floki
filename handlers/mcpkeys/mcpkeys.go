// Package mcpkeys has the settings page that connects AI tools to the MCP server.
package mcpkeys

import (
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/mcpservers"
	"app/models"
)

type SaveMCPKey struct {
	Name string `json:"name"`
}

func (f *SaveMCPKey) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

type listedKey struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Prefix   string  `json:"prefix"`
	Added    string  `json:"added"`
	LastUsed *string `json:"last_used"`
}

func Index(r *web.Request) *web.Response {
	keys, err := model.Query[models.MCPKey]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	listed := make([]listedKey, len(keys))
	for i, key := range keys {
		listed[i] = listedKey{ID: key.ID, Name: key.Name, Prefix: key.Prefix, Added: date.ForHumans(r, key.CreatedAt)}
		if key.LastUsedAt != nil {
			listed[i].LastUsed = new(date.ForHumans(r, *key.LastUsedAt))
		}
	}

	head.Merge(r, head.Head{Title: "MCP keys"})

	return inertia.Render("settings/McpKeys", inertia.Props{"mcpKeys": listed, "link": urls.To(r, mcpservers.Path)})
}

// Store makes a key for the signed-in user, which is shown once, as only its hash is kept.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveMCPKey]()
	if err != nil {
		return web.Fail(err)
	}

	plain, prefix, hash := actions.NewMCPKey()
	key := models.MCPKey{UserID: models.CurrentUser(r).ID, Name: form.Name, Prefix: prefix, Hash: hash}
	if err := model.Create(r, &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "mcpKey", plain)

	return web.RedirectRoute("mcp-keys.index")
}

// Destroy revokes a key, which stops opening the server right away.
func Destroy(r *web.Request) *web.Response {
	key, err := model.Query[models.MCPKey]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		FromRoute(r, "key")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "MCP key revoked")

	return web.RedirectRoute("mcp-keys.index")
}
