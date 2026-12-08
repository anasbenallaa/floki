// Package apiwhatsappmessages lets the other systems of the user send WhatsApp messages through Floki, each with the
// API key of a client, from the numbers of that client only.
package apiwhatsappmessages

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SendMessage struct {
	// Number is the session ID or the phone of one of the client's numbers, which a client with one number may leave out.
	Number  string `json:"number"`
	To      string `json:"to"`
	Text    string `json:"text"`
	ReplyTo string `json:"reply_to"`
}

func (f *SendMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number, rule.Max(64)),
		rule.Field(&f.To, rule.Required, rule.Max(64)),
		rule.Field(&f.Text, rule.Required, rule.Max(4096)),
		rule.Field(&f.ReplyTo, rule.Max(128)),
	)
}

func Store(r *web.Request) *web.Response {
	key, err := authenticate(r)
	if err != nil {
		return refuse(http.StatusUnauthorized, "Send a valid API key as Authorization: Bearer flk_…")
	}

	form, err := r.Validate[SendMessage]()
	if err != nil {
		return web.Fail(err)
	}

	chat, isPhone := actions.ChatJID(form.To)
	if !isPhone {
		var invalid validation.Errors
		invalid.Add("to", "The to field must be an international phone number.")

		return web.InvalidErrors(invalid)
	}

	number, err := findNumber(r, key, form.Number)
	if db.IsNotFound(err) {
		return refuse(http.StatusNotFound, "This API key's client has no such number.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if number.Status != models.NumberConnected && number.Status != models.NumberConnecting && number.Status != models.NumberDisconnected {
		return refuse(http.StatusConflict, "The number isn't linked to WhatsApp. Scan its QR code in Floki first.")
	}

	message, err := actions.SendMessage(r, &number, actions.Outgoing{
		ChatJID: chat, Text: form.Text, ReplyTo: form.ReplyTo, ClientID: &key.WhatsappClientID,
	})
	if errors.Is(err, actions.ErrUnknownReply) {
		var invalid validation.Errors
		invalid.Add("reply_to", "The message to reply to isn't in this chat.")

		return web.InvalidErrors(invalid)
	}
	if err != nil && message.ID == 0 {
		return web.Fail(err)
	}
	if err != nil {
		return web.JSON(map[string]any{"data": resource(number, chat, message)}).WithStatus(http.StatusBadGateway)
	}

	return web.JSON(map[string]any{"data": resource(number, chat, message)}).WithStatus(http.StatusAccepted)
}

func authenticate(r *web.Request) (models.WhatsappAPIKey, error) {
	token := r.BearerToken()
	if token == "" {
		token = r.Header.Get("X-Api-Key")
	}
	if !strings.HasPrefix(token, "flk_") {
		return models.WhatsappAPIKey{}, sql.ErrNoRows
	}

	key, err := model.Query[models.WhatsappAPIKey]().WhereEq("hash", actions.HashAPIKey(token)).First(r)
	if err != nil {
		return key, err
	}

	_ = model.Update(r, &key, db.Values{"last_used_at": date.Now(r)})

	return key, nil
}

// findNumber finds a number among the ones of the key's client, and only there.
func findNumber(r *web.Request, key models.WhatsappAPIKey, number string) (models.WhatsappNumber, error) {
	client, err := model.Find[models.WhatsappClient](r, key.WhatsappClientID)
	if err != nil {
		return models.WhatsappNumber{}, err
	}

	numbers := model.Related[models.WhatsappNumber](&client, "numbers").WhereEq("user_id", client.UserID)
	if number == "" {
		found, err := numbers.Limit(2).Get(r)
		if err != nil {
			return models.WhatsappNumber{}, err
		}
		if len(found) != 1 {
			return models.WhatsappNumber{}, sql.ErrNoRows
		}

		return found[0], nil
	}

	phone := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}

		return -1
	}, number)

	return numbers.WhereGroup(func(q *model.Builder[models.WhatsappNumber]) *model.Builder[models.WhatsappNumber] {
		q = q.WhereEq("session_id", number)
		if phone != "" {
			q = q.OrWhereEq("phone", phone)
		}

		return q
	}).First(r)
}

func resource(number models.WhatsappNumber, chat string, message models.WhatsappMessage) map[string]any {
	return map[string]any{
		"id":         message.ID,
		"number":     number.SessionID,
		"to":         chat,
		"text":       message.Body,
		"status":     message.Status,
		"error":      message.Error,
		"message_id": message.MessageID,
		"reply_to":   message.QuotedMessageID,
		"created_at": message.SentAt,
	}
}

func refuse(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}
