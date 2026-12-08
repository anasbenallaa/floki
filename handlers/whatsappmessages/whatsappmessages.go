package whatsappmessages

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/whatsappchats"
	"app/handlers/whatsappnumbers"
	"app/models"
)

// Index returns the older messages of a chat, for a page scrolled to the top of the ones that it has.
func Index(r *web.Request) *web.Response {
	number, chat, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	messages, err := whatsappchats.Messages(r, number, chat).CursorPaginate(r, r.Page(whatsappchats.PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(messages)
}

type SendMessage struct {
	Text    string `json:"text"`
	ReplyTo string `json:"reply_to"`
}

func (f *SendMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Text, rule.Required, rule.Max(4096)).Label("message"),
		rule.Field(&f.ReplyTo, rule.Max(128)),
	)
}

func Store(r *web.Request) *web.Response {
	number, chat, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SendMessage]()
	if err != nil {
		return web.Fail(err)
	}

	message, err := actions.SendMessage(r, &number, actions.Outgoing{ChatJID: chat.ChatJID, Text: form.Text, ReplyTo: form.ReplyTo})
	if errors.Is(err, actions.ErrUnknownReply) {
		var invalid validation.Errors
		invalid.Add("reply_to", "The message to reply to isn't in this chat anymore.")

		return web.InvalidErrors(invalid)
	}
	if err != nil && message.ID == 0 {
		return web.Fail(err)
	}
	if err != nil {
		inertia.Flash(r, "toast", "The message couldn't be sent: "+*message.Error)
	}

	return web.RedirectRoute("whatsapp-chats.show", "number", number.ID, "chat", chat.ID)
}

func find(r *web.Request) (models.WhatsappNumber, models.WhatsappChat, error) {
	number, err := whatsappnumbers.Find(r)
	if err != nil {
		return number, models.WhatsappChat{}, err
	}

	chat, err := whatsappchats.Find(r, &number)

	return number, chat, err
}
