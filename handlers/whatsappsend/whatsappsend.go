// Package whatsappsend is the Send message page of WhatsApp: a composer that sends a text, an image or a document such
// as an invoice from one of the user's numbers, and the log of the messages sent from them.
package whatsappsend

import (
	"cmp"
	"io"
	"mime"
	"path/filepath"
	"strconv"
	"strings"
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
	"app/services"
)

const perPage = 25

// Send is what the composer posts, as multipart when there's a file.
type Send struct {
	NumberID int64  `json:"number_id"`
	To       string `json:"to"`
	// Kind is the template: text, image or document (an invoice).
	Kind string      `json:"kind"`
	Text string      `json:"text"`
	File *web.Upload `json:"file"`
}

func (f *Send) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NumberID, rule.Required).Label("number"),
		rule.Field(&f.To, rule.Required, rule.Max(64)).Label("recipient"),
		rule.Field(&f.Kind, rule.In("text", "image", "document")),
		rule.Field(&f.Text, rule.Max(4096)),
	)
}

type listedNumber struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Phone      *string `json:"phone"`
	Status     string  `json:"status"`
	ClientName string  `json:"client_name"`
}

type party struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Phone *string `json:"phone"`
}

type logEntry struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
	Kind   string `json:"kind"`
	Body   string `json:"body"`

	Sender    *party `json:"sender"`
	Recipient string `json:"recipient"`
	ChatJID   string `json:"chat_jid"`
	ClientID  *int64 `json:"client_id"`

	Media *models.MessageMedia `json:"media"`

	Error         *string `json:"error"`
	FailureReason *string `json:"failure_reason"`

	MessageID *string `json:"message_id"`
	Ref       *string `json:"ref"`
	Attempts  *int    `json:"attempts"`

	CreatedAt   time.Time  `json:"created_at"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	SentAt      time.Time  `json:"sent_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type logPage struct {
	Data        []logEntry `json:"data"`
	CurrentPage int        `json:"current_page"`
	LastPage    int        `json:"last_page"`
	Total       int        `json:"total"`
}

func ownedNumbers(r *web.Request) ([]models.WhatsappNumber, error) {
	return model.Related[models.WhatsappNumber](models.CurrentUser(r), "whatsapp_numbers").
		OrderBy("id").
		Get(r)
}

func Index(r *web.Request) *web.Response {
	numbers, err := ownedNumbers(r)
	if err != nil {
		return web.Fail(err)
	}

	clients, err := model.Related[models.WhatsappClient](models.CurrentUser(r), "whatsapp_clients").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	clientNames := map[int64]string{}
	for _, client := range clients {
		clientNames[client.ID] = client.Name
	}

	listed := make([]listedNumber, 0, len(numbers))
	var defaultID *int64
	for _, number := range numbers {
		listed = append(listed, listedNumber{
			ID: number.ID, Name: number.Name, Phone: number.Phone, Status: number.Status,
			ClientName: clientNames[number.WhatsappClientID],
		})
		if defaultID == nil && number.Status == models.NumberConnected {
			defaultID = new(number.ID)
		}
	}

	log, err := sentLog(r, numbers)
	if err != nil {
		return web.Fail(err)
	}

	query := r.Request.URL.Query()
	head.Merge(r, head.Head{Title: "Send a WhatsApp message"})

	return inertia.Render("whatsapp/Send", inertia.Props{
		"numbers":         listed,
		"defaultNumberId": defaultID,
		"log":             log,
		"filters": map[string]string{
			"status": query.Get("status"),
			"number": query.Get("number"),
		},
	})
}

func sentLog(r *web.Request, numbers []models.WhatsappNumber) (logPage, error) {
	byID := map[int64]models.WhatsappNumber{}
	ids := make([]int64, 0, len(numbers))
	for _, number := range numbers {
		byID[number.ID] = number
		ids = append(ids, number.ID)
	}
	empty := logPage{Data: []logEntry{}, CurrentPage: 1, LastPage: 1}
	if len(ids) == 0 {
		return empty, nil
	}

	query := model.Query[models.WhatsappMessage]().
		WhereIn("whatsapp_number_id", ids).
		WhereEq("direction", models.MessageOut)

	filters := r.Request.URL.Query()
	if status := filters.Get("status"); isStatus(status) {
		query = query.WhereEq("status", status)
	}
	if id, err := strconv.ParseInt(filters.Get("number"), 10, 64); err == nil {
		if _, owned := byID[id]; owned {
			query = query.WhereEq("whatsapp_number_id", id)
		}
	}

	page, err := query.OrderByDesc("id").With("whatsapp_chat").Paginate(r, r.Page(perPage))
	if err != nil {
		return empty, err
	}

	entries := make([]logEntry, 0, len(page.Items()))
	for _, message := range page.Items() {
		entry := logEntry{
			ID: message.ID, Status: message.Status, Kind: message.Kind, Body: message.Body,
			ClientID: message.WhatsappClientID,
			Error:    message.Error, FailureReason: message.FailureReason,
			MessageID: message.MessageID, Ref: message.Ref, Attempts: message.Attempts,
			CreatedAt: message.CreatedAt, ScheduledAt: message.ScheduledAt, SentAt: message.SentAt,
			UpdatedAt: message.UpdatedAt,
		}
		if message.Media != nil {
			media := message.Media.V
			entry.Media = &media
		}
		if message.WhatsappChat != nil {
			entry.ChatJID = message.WhatsappChat.ChatJID
			entry.Recipient = recipient(message.WhatsappChat.ChatJID)
		}
		if number, ok := byID[message.WhatsappNumberID]; ok {
			entry.Sender = &party{ID: number.ID, Name: number.Name, Phone: number.Phone}
		}
		entries = append(entries, entry)
	}

	return logPage{
		Data: entries, CurrentPage: page.CurrentPage(), LastPage: page.LastPage(), Total: page.Total(),
	}, nil
}

func isStatus(status string) bool {
	switch status {
	case models.MessagePending, models.MessageQueued, models.MessageSent, models.MessageDelivered,
		models.MessageRead, models.MessageFailed:
		return true
	}

	return false
}

// recipient shows the phone number of a chat, or the JID itself for a group or another kind of chat.
func recipient(jid string) string {
	user, server, _ := strings.Cut(jid, "@")
	user, _, _ = strings.Cut(user, ":")
	if server == "s.whatsapp.net" && user != "" {
		return "+" + user
	}

	return jid
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Send]()
	if err != nil {
		return web.Fail(err)
	}

	chat, isPhone := actions.ChatJID(form.To)
	if !isPhone || strings.Contains(chat, "@") && !strings.HasSuffix(chat, "@s.whatsapp.net") {
		return web.Invalid("to", "Write the recipient as an international phone number, like +212 600 000000.")
	}

	number, err := model.Related[models.WhatsappNumber](models.CurrentUser(r), "whatsapp_numbers").
		WhereEq("id", form.NumberID).
		First(r)
	if db.IsNotFound(err) {
		return web.Invalid("number_id", "Choose one of your WhatsApp numbers.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if number.Status != models.NumberConnected {
		return web.Invalid("number_id", number.Name+" isn't connected to WhatsApp. Open Numbers and link it again first.")
	}

	kind := cmp.Or(form.Kind, "text")
	text := strings.TrimSpace(form.Text)
	switch {
	case kind == "text" && form.File != nil:
		return web.Invalid("file", "A normal message has no file. Choose the Image or Invoice template to attach one.")
	case kind == "text" && text == "":
		return web.Invalid("text", "Write the message.")
	case kind != "text" && form.File == nil:
		if kind == "image" {
			return web.Invalid("file", "Choose the image to send.")
		}
		return web.Invalid("file", "Choose the invoice file to send.")
	}

	outgoing := actions.Outgoing{ChatJID: chat, Text: text}
	if form.File != nil {
		file, err := form.File.Open()
		if err != nil {
			return web.Fail(err)
		}
		contents, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			return web.Fail(err)
		}

		attachment, bad := actions.NewAttachment(services.From(r).WhatsApp.Limits, actions.AttachmentInput{
			Type:     kind,
			Mimetype: uploadedMimetype(form.File),
			FileName: form.File.Name,
			Caption:  text,
			Bytes:    contents,
		})
		if bad != nil {
			field := "file"
			if bad.Field == "caption" {
				field = "text"
			}
			return web.Invalid(field, bad.Message)
		}
		outgoing.Media = attachment
	}

	message, err := actions.SendMessage(r, &number, outgoing)
	if err != nil && message.ID == 0 {
		return web.Fail(err)
	}
	if err != nil {
		_, _, problem := actions.Classify(err)
		inertia.Flash(r, "toast", "The message couldn't be sent: "+problem)

		return web.RedirectRoute("whatsapp-send.index")
	}

	inertia.Flash(r, "toast", "Message queued to "+recipient(chat)+". It goes out from "+number.Name+" in its turn.")

	return web.RedirectRoute("whatsapp-send.index")
}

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
