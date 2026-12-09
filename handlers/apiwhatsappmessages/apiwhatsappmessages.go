// Package apiwhatsappmessages lets the other systems of the user send WhatsApp messages through Floki, each with the
// API key of a client, from the numbers of that client only.
package apiwhatsappmessages

import (
	"cmp"
	"database/sql"
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/wasla"
)

// SendMessage is a text, or a file with an optional caption. A file comes as the multipart field file, or as base64
// data or a URL in media (JSON); the multipart fields that describe it are type, mimetype, file_name, caption, ptt and
// sha256, which media carries itself.
type SendMessage struct {
	// Number is the session ID or the phone of one of the client's numbers, which a client with one number may leave out.
	Number  string `json:"number"`
	To      string `json:"to"`
	Text    string `json:"text"`
	ReplyTo string `json:"reply_to"`

	File     *web.Upload `json:"file"`
	Media    *Media      `json:"media"`
	Type     string      `json:"type"`
	Mimetype string      `json:"mimetype"`
	FileName string      `json:"file_name"`
	Caption  string      `json:"caption"`
	PTT      bool        `json:"ptt"`
	SHA256   string      `json:"sha256"`
}

// Media is the file of a JSON request. Its type, when it's left out, is the one that its mimetype belongs to.
type Media struct {
	Type     string `json:"type"`
	Data     string `json:"data"`
	URL      string `json:"url"`
	Mimetype string `json:"mimetype"`
	FileName string `json:"file_name"`
	Caption  string `json:"caption"`
	PTT      bool   `json:"ptt"`
	SHA256   string `json:"sha256"`
}

func (f *SendMessage) hasFile() bool {
	return f.File != nil || f.Media != nil
}

func (f *SendMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number, rule.Max(64)),
		rule.Field(&f.To, rule.Required, rule.Max(64)),
		rule.Field(&f.Text, rule.Max(4096)),
		rule.Field(&f.ReplyTo, rule.Max(128)),
	)
}

func Store(r *web.Request) *web.Response {
	key, err := Authenticate(r)
	if err != nil {
		return Refuse(http.StatusUnauthorized, "Send a valid API key as Authorization: Bearer flk_…")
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
	switch {
	case form.hasFile() && form.Text != "":
		return problem(&actions.MediaProblem{
			Status: http.StatusUnprocessableEntity, Code: wasla.CodeInvalidMedia, Field: "text",
			Message: "Send text or a file, not both: the text of a file is its caption.",
		})
	case form.File != nil && form.Media != nil:
		return problem(&actions.MediaProblem{
			Status: http.StatusUnprocessableEntity, Code: wasla.CodeInvalidMedia, Field: "media",
			Message: "Send the file as the multipart field file or as media, not both.",
		})
	case !form.hasFile() && form.Text == "":
		var invalid validation.Errors
		invalid.Add("text", "The text field is required, unless you send a file.")

		return web.InvalidErrors(invalid)
	}

	number, err := FindNumber(r, key, form.Number)
	if db.IsNotFound(err) {
		return Refuse(http.StatusNotFound, "This API key's client has no such number.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if !number.IsLinked() {
		return Refuse(http.StatusConflict, "The number isn't linked to WhatsApp. Scan its QR code in Floki first.")
	}

	outgoing := actions.Outgoing{ChatJID: chat, Text: form.Text, ReplyTo: form.ReplyTo, ClientID: &key.WhatsappClientID}
	if form.hasFile() {
		input, err := form.attachment()
		if err != nil {
			return web.Fail(err)
		}
		attachment, bad := actions.NewAttachment(services.From(r).Wasla.Limits, input)
		if bad != nil {
			return problem(bad)
		}
		outgoing.Media, outgoing.Text = attachment, input.Caption
	}

	message, err := actions.SendMessage(r, &number, outgoing)
	if errors.Is(err, actions.ErrUnknownReply) {
		var invalid validation.Errors
		invalid.Add("reply_to", "The message to reply to isn't in this chat.")

		return web.InvalidErrors(invalid)
	}
	if err != nil && message.ID == 0 {
		return web.Fail(err)
	}
	if err != nil && outgoing.Media != nil {
		status, code, text := actions.Classify(err)

		return web.JSON(map[string]any{"message": text, "error": code, "data": resource(number, chat, message)}).WithStatus(status)
	}
	if err != nil {
		return web.JSON(map[string]any{"data": resource(number, chat, message)}).WithStatus(http.StatusBadGateway)
	}

	return web.JSON(map[string]any{"data": resource(number, chat, message)}).WithStatus(http.StatusAccepted)
}

// attachment is what the request says about its file, with the file itself when it was uploaded.
func (f *SendMessage) attachment() (actions.AttachmentInput, error) {
	if f.Media != nil {
		m := f.Media
		return actions.AttachmentInput{
			Type: m.Type, Mimetype: m.Mimetype, FileName: m.FileName, Caption: m.Caption, PTT: m.PTT, SHA256: m.SHA256,
			Base64: m.Data, URL: m.URL,
		}, nil
	}

	file, err := f.File.Open()
	if err != nil {
		return actions.AttachmentInput{}, err
	}
	defer file.Close()

	contents, err := io.ReadAll(file)
	if err != nil {
		return actions.AttachmentInput{}, err
	}

	return actions.AttachmentInput{
		Type:     f.Type,
		Mimetype: cmp.Or(f.Mimetype, uploadedMimetype(f.File)),
		FileName: cmp.Or(f.FileName, f.File.Name),
		Caption:  f.Caption, PTT: f.PTT, SHA256: f.SHA256,
		Bytes: contents,
	}, nil
}

// uploadedMimetype is the content type of an uploaded file by its bytes, or by its name when the bytes only say that
// it's text, an archive or unknown, as a spreadsheet or a Word file are.
func uploadedMimetype(file *web.Upload) string {
	detected := file.ContentType()
	switch detected {
	case "application/octet-stream", "text/plain", "application/zip":
		if byName := mime.TypeByExtension(filepath.Ext(file.Name)); byName != "" {
			return byName
		}
	}

	return detected
}

// problem answers an attachment that Floki refuses, like Wasla answers it.
func problem(bad *actions.MediaProblem) *web.Response {
	body := map[string]any{"message": bad.Message, "error": bad.Code}
	if bad.Field != "" {
		body["errors"] = map[string][]string{bad.Field: {bad.Message}}
	}

	return web.JSON(body).WithStatus(bad.Status)
}

// Authenticate finds the API key of a request, sent as a Bearer token or as X-Api-Key.
func Authenticate(r *web.Request) (models.WhatsappAPIKey, error) {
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

// FindNumber finds a number among the ones of the key's client, and only there.
func FindNumber(r *web.Request, key models.WhatsappAPIKey, number string) (models.WhatsappNumber, error) {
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
	resource := map[string]any{
		"id":         message.ID,
		"number":     number.SessionID,
		"to":         chat,
		"type":       message.Kind,
		"text":       message.Body,
		"media":      nil,
		"status":     message.Status,
		"error":      message.Error,
		"reason":     message.FailureReason,
		"message_id": message.MessageID,
		"reply_to":   message.QuotedMessageID,
		"created_at": message.SentAt,
	}
	if message.Media != nil {
		resource["media"] = message.Media.V
		resource["text"], resource["caption"] = nil, message.Body
	}

	return resource
}

// Refuse answers with a message and no more.
func Refuse(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}
