// Package apiwhatsappmessagemedia gives the systems of a client the file of a message that came into one of its numbers,
// which Floki doesn't keep: it streams from Wasla, which fetches it from WhatsApp as it goes.
package apiwhatsappmessagemedia

import (
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiwhatsappmessages"
	"app/models"
	"app/services"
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
		return refuse(http.StatusNotFound, "message_not_found", "This API key's client has no such message.")
	case err != nil:
		return web.Fail(err)
	}
	if !message.IsDownloadable() {
		return refuse(http.StatusNotFound, "media_not_found", unavailable(message))
	}

	file, err := services.From(r).Wasla.DownloadMedia(r, number.SessionID, *message.MessageID)
	switch {
	case actions.IsWaslaError(err):
		status, code, text := actions.Classify(err)

		return refuse(status, code, text)
	case err != nil:
		return web.Fail(err)
	}

	name := file.FileName
	if name == "" && message.Media != nil {
		name = message.Media.V.FileName
	}
	if name == "" {
		name = *message.MessageID
	}

	response := web.StreamDownload(name, func(w io.Writer) error {
		defer file.Close()
		_, err := io.Copy(w, file.Body)

		return err
	}).WithHeader("X-Content-Type-Options", "nosniff")
	if file.ContentType != "" {
		response = response.WithHeader("Content-Type", file.ContentType)
	}
	if file.ContentLength >= 0 {
		response = response.WithHeader("Content-Length", strconv.FormatInt(file.ContentLength, 10))
	}

	return response
}

func unavailable(message models.WhatsappMessage) string {
	switch {
	case message.Media == nil:
		return "This message has no file."
	case message.Direction == models.MessageOut:
		return "Floki sent this file to Wasla and doesn't keep it, and Wasla only keeps what a number receives."
	}

	return "Wasla didn't keep what it needs to download this file: it came before Wasla could, or Wasla is a version without media."
}

var errAmbiguous = errors.New("the message is in more than one number")

// find finds a message of the numbers of the key's client, by its WhatsApp ID, or else by Floki's own ID.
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
