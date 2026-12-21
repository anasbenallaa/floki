// Package whatsapppairings links a number to WhatsApp again, with a new QR code or a code to type on the phone, or
// unlinks it while keeping its chats.
package whatsapppairings

import (
	"strings"
	"unicode"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/whatsappnumbers"
)

// Pairing asks for a QR code, or for a code to type on the phone when a phone number is given.
type Pairing struct {
	Phone string `json:"phone"`
}

func (f *Pairing) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, rule.Max(32), rule.Regex(`^[+0-9 ()-.]*$`)))
}

func Store(r *web.Request) *web.Response {
	number, err := whatsappnumbers.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Pairing]()
	if err != nil {
		return web.Fail(err)
	}
	phone := strings.TrimPrefix(strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}

		return -1
	}, form.Phone), "00")

	if err := actions.PairNumber(r, &number, phone); err != nil {
		inertia.Flash(r, "toast", whatsappnumbers.Problem(err))
	}

	return web.RedirectRoute("whatsapp-numbers.show", "number", number.ID)
}

func Destroy(r *web.Request) *web.Response {
	number, err := whatsappnumbers.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.LogoutNumber(r, &number); err != nil {
		inertia.Flash(r, "toast", whatsappnumbers.Problem(err))

		return web.RedirectRoute("whatsapp-numbers.show", "number", number.ID)
	}

	inertia.Flash(r, "toast", "Number unlinked")

	return web.RedirectRoute("whatsapp-numbers.show", "number", number.ID)
}
