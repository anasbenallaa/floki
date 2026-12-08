// Package apiwhatsappchatreads lets the systems of a client tell WhatsApp that its number read a chat.
package apiwhatsappchatreads

import (
	"errors"
	"net/http"
	"net/url"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiwhatsappmessages"
)

type MarkRead struct {
	// Number is the session ID or the phone of one of the client's numbers, which a client with one number may leave out.
	Number string `json:"number"`
	// MessageIDs are the WhatsApp IDs of the messages to mark; without them, every message of the chat that wasn't marked.
	MessageIDs []string `json:"message_ids"`
}

func (f *MarkRead) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number, rule.Max(64)),
		rule.Field(&f.MessageIDs, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	key, err := apiwhatsappmessages.Authenticate(r)
	if err != nil {
		return apiwhatsappmessages.Refuse(http.StatusUnauthorized, "Send a valid API key as Authorization: Bearer flk_…")
	}

	form, err := r.Validate[MarkRead]()
	if err != nil {
		return web.Fail(err)
	}

	jid, _ := url.PathUnescape(r.PathValue("jid"))
	chat, isChat := actions.ChatJID(jid)
	if !isChat {
		var invalid validation.Errors
		invalid.Add("jid", "The chat must be a chat JID or an international phone number.")

		return web.InvalidErrors(invalid)
	}

	number, err := apiwhatsappmessages.FindNumber(r, key, form.Number)
	if db.IsNotFound(err) {
		return apiwhatsappmessages.Refuse(http.StatusNotFound, "This API key's client has no such number.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if !number.IsLinked() {
		return apiwhatsappmessages.Refuse(http.StatusConflict, "The number isn't linked to WhatsApp. Scan its QR code in Floki first.")
	}

	marked, err := actions.MarkRead(r, &number, chat, form.MessageIDs)
	switch {
	case errors.Is(err, actions.ErrUnknownChat):
		return apiwhatsappmessages.Refuse(http.StatusNotFound, "The number has no chat with "+chat+".")
	case errors.Is(err, actions.ErrUnknownMessages):
		var invalid validation.Errors
		invalid.Add("message_ids", "Some of the messages aren't messages of this chat that came in.")

		return web.InvalidErrors(invalid)
	case actions.IsWaslaError(err):
		return waslaFailed(err, marked)
	case err != nil:
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]any{"number": number.SessionID, "chat": chat, "marked": len(marked), "message_ids": marked}})
}

// waslaFailed answers a refusal of Wasla, with the messages that it marked before it.
func waslaFailed(err error, marked []string) *web.Response {
	status, code, message := actions.Classify(err)
	if marked == nil {
		marked = []string{}
	}

	return web.JSON(map[string]any{"message": message, "error": code, "data": map[string]any{"marked": len(marked), "message_ids": marked}}).
		WithStatus(status)
}
