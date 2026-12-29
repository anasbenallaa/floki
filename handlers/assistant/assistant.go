// Package assistant shows the chat with the assistant.
package assistant

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	chats "app/assistant"
	"app/models"
)

type reply struct {
	Configured bool `json:"configured"`
	chats.Chat
}

func configured(r *web.Request) bool { return chats.Provider(r) != nil }

// Show is the last conversation, and whether the assistant has a key to answer with. With ?new=1 it is an empty
// conversation, and with ?conversation= it is that conversation of the user.
func Show(r *web.Request) *web.Response {
	var chat chats.Chat
	var err error
	switch id := r.URL.Query().Get("conversation"); {
	case r.URL.Query().Get("new") == "1":
		chat, err = chats.Blank(r)
	case id != "":
		chat, err = chats.Open(r, id)
	default:
		chat, err = chats.Latest(r)
	}
	if errors.Is(err, chats.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(reply{configured(r), chat})
}

// Page is the assistant as a full page.
func Page(r *web.Request) *web.Response {
	return inertia.Render("assistant/Index", inertia.Props{
		"conversation": r.URL.Query().Get("conversation"),
		"fresh":        r.URL.Query().Get("new") == "1",
	})
}

// Activity is what the assistant is doing while it answers.
func Activity(r *web.Request) *web.Response {
	return web.JSON(chats.CurrentActivity(r, models.CurrentUser(r).ID))
}

// Pairing is the status of one of the user's WhatsApp numbers, with its QR code while it waits to be scanned, for
// the chat to refresh until it is connected.
func Pairing(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("number"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	pairing, err := chats.PairingOf(r, id)
	if errors.Is(err, chats.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(pairing)
}
