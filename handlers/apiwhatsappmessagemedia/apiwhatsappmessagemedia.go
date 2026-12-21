// Package apiwhatsappmessagemedia downloads and streams the decrypted file of a received WhatsApp message on demand.
package apiwhatsappmessagemedia

import (
	"database/sql"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiwhatsappmessages"
	"app/models"
	"app/whatsapp"
)

func Show(r *web.Request) *web.Response {
	key, err := apiwhatsappmessages.Authenticate(r)
	if err != nil {
		return apiwhatsappmessages.Refuse(http.StatusUnauthorized, "Send a valid API key as Authorization: Bearer flk_…")
	}

	message, number, err := find(r, key, r.PathValue("message"), r.Request.URL.Query().Get("number"))
	switch {
	case errors.Is(err, errAmbiguous):
		return refuse(http.StatusConflict, "ambiguous_message", "This message ID is in more than one of the client's numbers: add ?number=<session ID or phone>.")
	case db.IsNotFound(err):
		return refuse(http.StatusNotFound, "message_not_found", "This client has no such message.")
	case err != nil:
		return web.Fail(err)
	case !message.IsDownloadable():
		return refuse(http.StatusNotFound, whatsapp.CodeMediaNotFound, unavailable(message))
	case !number.IsLinked():
		return refuse(http.StatusConflict, whatsapp.CodeNotLinked, "This number isn't linked to WhatsApp. Scan its QR code again.")
	}

	data, contentType, fileName, err := actions.DownloadInboundMedia(r, &number, message)
	switch {
	case actions.IsWhatsAppError(err):
		status, code, text := actions.Classify(err)
		return refuse(status, code, text)
	case err != nil:
		return web.Fail(err)
	}

	response := web.Stream(func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}).
		WithHeader("Content-Type", contentType).
		WithHeader("Content-Length", strconv.Itoa(len(data))).
		WithHeader("X-Content-Type-Options", "nosniff")
	if fileName != "" {
		response = response.WithHeader("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fileName}))
	}

	return response
}

func unavailable(message models.WhatsappMessage) string {
	switch {
	case message.Media == nil:
		return "This message has no file."
	case message.Direction == models.MessageOut:
		return "Floki only keeps download keys for files that a number receives."
	}

	return "Floki has no download keys for this file (it may be older than 90 days or received before media keys were stored)."
}

var errAmbiguous = errors.New("the message is in more than one number")

func find(r *web.Request, key models.WhatsappAPIKey, id, numberName string) (models.WhatsappMessage, models.WhatsappNumber, error) {
	numbers, err := clientNumbers(r, key, numberName)
	if err != nil {
		return models.WhatsappMessage{}, models.WhatsappNumber{}, err
	}

	ids := make([]int64, len(numbers))
	byID := map[int64]models.WhatsappNumber{}
	for i, number := range numbers {
		ids[i], byID[number.ID] = number.ID, number
	}

	query := func() *model.Builder[models.WhatsappMessage] {
		return model.Query[models.WhatsappMessage]().WhereIn("whatsapp_number_id", ids)
	}
	found, err := query().WhereEq("message_id", id).Limit(2).Get(r)
	if err != nil {
		return models.WhatsappMessage{}, models.WhatsappNumber{}, err
	}
	if len(found) == 0 {
		own, parseErr := strconv.ParseInt(id, 10, 64)
		if parseErr != nil {
			return models.WhatsappMessage{}, models.WhatsappNumber{}, sql.ErrNoRows
		}
		found, err = query().WhereEq("id", own).Limit(1).Get(r)
		if err != nil {
			return models.WhatsappMessage{}, models.WhatsappNumber{}, err
		}
	}
	switch len(found) {
	case 0:
		return models.WhatsappMessage{}, models.WhatsappNumber{}, sql.ErrNoRows
	case 1:
		return found[0], byID[found[0].WhatsappNumberID], nil
	}

	return models.WhatsappMessage{}, models.WhatsappNumber{}, errAmbiguous
}

func clientNumbers(r *web.Request, key models.WhatsappAPIKey, numberName string) ([]models.WhatsappNumber, error) {
	if numberName != "" {
		number, err := apiwhatsappmessages.FindNumber(r, key, numberName)

		return []models.WhatsappNumber{number}, err
	}

	client, err := model.Find[models.WhatsappClient](r, key.WhatsappClientID)
	if err != nil {
		return nil, err
	}

	return model.Related[models.WhatsappNumber](&client, "numbers").WhereEq("user_id", client.UserID).Get(r)
}

func refuse(status int, code, message string) *web.Response {
	return web.JSON(map[string]string{"message": message, "error": code}).WithStatus(status)
}
