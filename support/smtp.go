package support

import (
	"context"
	"net/smtp"
	"slices"

	"go.laravel.com/mail"
)

// SMTP delivers mail to an SMTP server that needs no login, such as Mailpit.
type SMTP struct {
	Address string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	var recipients []string
	for _, address := range slices.Concat(email.To, email.CC, email.BCC) {
		recipients = append(recipients, address.Email)
	}

	return smtp.SendMail(s.Address, nil, email.From.Email, recipients, message)
}
