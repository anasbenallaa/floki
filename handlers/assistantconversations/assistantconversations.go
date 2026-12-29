// Package assistantconversations changes or removes a past chat with the assistant.
package assistantconversations

import (
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/assistant"
)

type RenameConversation struct {
	Title string `json:"title"`
}

func (f *RenameConversation) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(80))), nil
}

// Update renames a conversation of the user.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[RenameConversation]()
	if err != nil {
		return web.Fail(err)
	}
	if err := assistant.Rename(r, r.PathValue("conversation"), form.Title); err != nil {
		return failed(err)
	}

	list, err := assistant.Conversations(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"conversations": list})
}

// Destroy deletes a conversation of the user.
func Destroy(r *web.Request) *web.Response {
	if err := assistant.Delete(r, r.PathValue("conversation")); err != nil {
		return failed(err)
	}

	list, err := assistant.Conversations(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"conversations": list})
}

func failed(err error) *web.Response {
	if errors.Is(err, assistant.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}
