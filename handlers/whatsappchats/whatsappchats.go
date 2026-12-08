// Package whatsappchats shows the chats of a number like WhatsApp Web does, one number at a time.
package whatsappchats

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/whatsappnumbers"
	"app/models"
)

// PageSize is how many messages a chat shows at first, and loads each time it's scrolled to the top.
const PageSize = 40

type listedNumber struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Phone       *string `json:"phone"`
	DisplayName *string `json:"display_name"`
	Status      string  `json:"status"`
	Unread      int     `json:"unread"`
}

// Redirect opens the chats of the first number.
func Redirect(r *web.Request) *web.Response {
	number, err := model.Related[models.WhatsappNumber](models.CurrentUser(r), "whatsapp_numbers").OrderBy("id").First(r)
	if db.IsNotFound(err) {
		head.Merge(r, head.Head{Title: "Chats"})

		return inertia.Render("whatsapp/Chats", inertia.Props{
			"numbers": []listedNumber{}, "number": nil, "chats": []models.WhatsappChat{}, "chat": nil, "messages": nil,
		})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("whatsapp-chats.index", "number", number.ID)
}

func Index(r *web.Request) *web.Response {
	number, err := whatsappnumbers.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	return render(r, number, nil)
}

// Show opens a chat, which reads it.
func Show(r *web.Request) *web.Response {
	number, err := whatsappnumbers.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	chat, err := Find(r, &number)
	if err != nil {
		return web.Fail(err)
	}

	if chat.UnreadCount > 0 {
		if err := model.Update(r, &chat, db.Values{"unread_count": 0}); err != nil {
			return web.Fail(err)
		}
	}

	return render(r, number, &chat)
}

func render(r *web.Request, number models.WhatsappNumber, chat *models.WhatsappChat) *web.Response {
	title := number.Name
	if chat != nil {
		title = ChatName(*chat)
	}
	head.Merge(r, head.Head{Title: title})

	props := inertia.Props{
		"numbers": func(ctx context.Context) ([]listedNumber, error) { return numbers(ctx) },
		"number":  number,
		"chats": func(ctx context.Context) ([]models.WhatsappChat, error) {
			return model.Related[models.WhatsappChat](&number, "chats").
				OrderByRaw("last_message_at desc nulls last").OrderByDesc("id").
				Limit(300).
				Get(ctx)
		},
		"chat":     chat,
		"messages": nil,
	}
	if chat != nil {
		// Polling asks for the latest page again, and the page keeps the older ones that it loaded...
		props["messages"] = func(ctx context.Context) (any, error) {
			return Messages(ctx, number, *chat).CursorPaginate(ctx, r.Page(PageSize))
		}
	}

	return inertia.Render("whatsapp/Chats", props)
}

func numbers(ctx context.Context) ([]listedNumber, error) {
	unread := db.Table("whatsapp_chats").
		SelectRaw("coalesce(sum(unread_count), 0)").
		WhereColumn("whatsapp_chats.whatsapp_number_id", "=", "whatsapp_numbers.id")

	return model.Related[models.WhatsappNumber](models.CurrentUser(ctx), "whatsapp_numbers").
		OrderBy("id").
		Select("id", "name", "phone", "display_name", "status").
		SelectSub(unread, "unread").
		Get[listedNumber](ctx)
}

// Messages are the messages of a chat of a number, the latest first. They're found by both, so that a chat can never
// show the messages of another number.
func Messages(ctx context.Context, number models.WhatsappNumber, chat models.WhatsappChat) *model.Builder[models.WhatsappMessage] {
	return model.Query[models.WhatsappMessage]().
		WhereEq("whatsapp_number_id", number.ID).
		WhereEq("whatsapp_chat_id", chat.ID).
		Latest("sent_at").
		Latest("id")
}

type NewChat struct {
	To   string `json:"to"`
	Text string `json:"text"`
}

func (f *NewChat) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.To, rule.Required, rule.Max(64)).Label("phone number"),
		rule.Field(&f.Text, rule.Required, rule.Max(4096)).Label("message"),
	)
}

// Store starts a chat with a phone number, with a first message.
func Store(r *web.Request) *web.Response {
	number, err := whatsappnumbers.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewChat]()
	if err != nil {
		return web.Fail(err)
	}

	jid, ok := actions.ChatJID(form.To)
	if !ok {
		var invalid validation.Errors
		invalid.Add("to", "Write the number in international form, like +212 600 000000.")

		return web.InvalidErrors(invalid)
	}

	message, err := actions.SendMessage(r, &number, actions.Outgoing{ChatJID: jid, Text: form.Text})
	if err != nil && message.ID == 0 {
		return web.Fail(err)
	}
	if err != nil {
		inertia.Flash(r, "toast", "The message couldn't be sent: "+*message.Error)
	}

	return web.RedirectRoute("whatsapp-chats.show", "number", number.ID, "chat", message.WhatsappChatID)
}

// Find returns a chat of a number from the route.
func Find(r *web.Request, number *models.WhatsappNumber) (models.WhatsappChat, error) {
	return model.Related[models.WhatsappChat](number, "chats").FromRoute(r, "chat")
}

// ChatName is what a chat is called: its name, or its phone number.
func ChatName(chat models.WhatsappChat) string {
	if chat.Name != nil && *chat.Name != "" {
		return *chat.Name
	}

	return "+" + phone(chat.ChatJID)
}

func phone(jid string) string {
	for i, r := range jid {
		if r == '@' || r == ':' {
			return jid[:i]
		}
	}

	return jid
}
