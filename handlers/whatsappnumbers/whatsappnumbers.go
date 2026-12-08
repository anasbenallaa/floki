package whatsappnumbers

import (
	"context"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/whatsappclients"
	"app/models"
	"app/services"
	"app/wasla"
)

type SaveNumber struct {
	Name string `json:"name"`
}

func (f *SaveNumber) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

// Linking is a number with what its page needs to link it: the QR code to scan.
type Linking struct {
	models.WhatsappNumber

	ClientName  string     `json:"client_name"`
	QR          *string    `json:"qr"`
	QRImage     *string    `json:"qr_image"`
	QRExpiresAt *time.Time `json:"qr_expires_at"`
	// PairCode is the code to type on the phone, when the number is linked with its phone number instead.
	PairCode *string `json:"pair_code"`
	// Problem is why Wasla couldn't be asked about the number just now.
	Problem *string `json:"problem"`
	// LastEventAt is when Wasla last posted anything about the number to Floki (a webhook), and null if it never has.
	LastEventAt *time.Time `json:"last_event_at"`
}

func Store(r *web.Request) *web.Response {
	client, err := whatsappclients.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveNumber]()
	if err != nil {
		return web.Fail(err)
	}

	number := models.WhatsappNumber{
		UserID:    client.UserID,
		Name:      form.Name,
		SessionID: actions.NewSessionID(),
		Status:    models.NumberPending,
	}
	if err := model.CreateRelated(r, &client, "numbers", &number); err != nil {
		return web.Fail(err)
	}

	if err := actions.PairNumber(r, &number, ""); err != nil {
		inertia.Flash(r, "toast", Problem(err))
	}

	return web.RedirectRoute("whatsapp-numbers.show", "number", number.ID)
}

func Show(r *web.Request) *web.Response {
	number, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: number.Name})

	return inertia.Render("whatsapp/Number", inertia.Props{
		// The page asks for the number again every few seconds while it waits to be scanned...
		"number": func(ctx context.Context) (Linking, error) {
			return linking(ctx, number)
		},
	})
}

func linking(ctx context.Context, number models.WhatsappNumber) (Linking, error) {
	var problem *string
	if number.Status != models.NumberConnected {
		if err := actions.RefreshNumber(ctx, &number); err != nil {
			problem = new(Problem(err))
		}
	}

	client, err := model.Find[models.WhatsappClient](ctx, number.WhatsappClientID)
	if err != nil {
		return Linking{}, err
	}

	lastEvent, err := db.Table("wasla_webhook_events").WhereEq("session", number.SessionID).Max[*time.Time](ctx, "received_at")
	if err != nil {
		return Linking{}, err
	}

	return Linking{
		LastEventAt:    lastEvent,
		WhatsappNumber: number,
		ClientName:     client.Name,
		QR:             number.QR,
		QRImage:        number.QRImage,
		QRExpiresAt:    number.QRExpiresAt,
		PairCode:       number.PairCode,
		Problem:        problem,
	}, nil
}

func Update(r *web.Request) *web.Response {
	number, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveNumber]()
	if err != nil {
		return web.Fail(err)
	}

	number.Name = form.Name
	if err := model.Save(r, &number); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Number saved")

	return web.RedirectRoute("whatsapp-numbers.show", "number", number.ID)
}

// Destroy unlinks the number from WhatsApp and deletes its session in Wasla, then deletes it with its chats.
func Destroy(r *web.Request) *web.Response {
	number, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Wasla.DeleteSession(r, number.SessionID); err != nil && !errors.Is(err, wasla.ErrNotConfigured) {
		inertia.Flash(r, "toast", "Wasla couldn't unlink the number: "+Problem(err))

		return web.RedirectRoute("whatsapp-numbers.show", "number", number.ID)
	}

	if err := model.Delete(r, &number); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Number deleted")

	return web.RedirectRoute("whatsapp-clients.index")
}

// Find returns a number of the user from the route.
func Find(r *web.Request) (models.WhatsappNumber, error) {
	return model.Related[models.WhatsappNumber](models.CurrentUser(r), "whatsapp_numbers").FromRoute(r, "number")
}

// Problem says why Wasla couldn't do what it was asked, for the user.
func Problem(err error) string {
	if errors.Is(err, wasla.ErrNotConfigured) {
		return "Floki isn't connected to Wasla yet: set WASLA_SECRET (and WASLA_URL if Wasla isn't at http://wasla:8000)."
	}
	if declined, ok := errors.AsType[*wasla.Error](err); ok {
		problem := "Wasla answered " + strconv.Itoa(declined.Status) + ": " + declined.Error() + "."
		if hint := declined.Hint(); hint != "" {
			problem += " Most likely " + hint + "."
		}

		return problem + " Details: /whatsapp/diagnostics."
	}
	if unreachable, ok := errors.AsType[*wasla.Unreachable](err); ok {
		return unreachable.Error() + ". Check that Wasla runs and shares a Docker network with Floki, and that WASLA_URL is its address there. Details: /whatsapp/diagnostics."
	}

	return "Wasla isn't answering: " + err.Error() + ". Details: /whatsapp/diagnostics."
}
