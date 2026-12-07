package emailaccountconnections

import (
	"context"
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/emailaccounts"
	"app/mailcheck"
	"app/models"
)

// TestConnection is an email account as it's written, saved or not.
type TestConnection struct {
	Provider   models.EmailProvider  `json:"provider"`
	Host       string                `json:"host"`
	Port       int                   `json:"port"`
	Encryption models.SMTPEncryption `json:"encryption"`
	Username   string                `json:"username"`
	Password   string                `json:"password"`
	APIKey     string                `json:"api_key"`
	Domain     string                `json:"domain"`
}

func (f *TestConnection) Rules() validation.Rules {
	isSMTP := f.Provider == models.SMTP

	return validation.For(f,
		rule.Field(&f.Provider, rule.Required, rule.In(models.EmailProviders...)),
		rule.Field(&f.Host, rule.When(isSMTP, rule.Required, rule.Max(255),
			rule.Regex(emailaccounts.Hostname).Message("Enter a host like smtp.example.com."))),
		rule.Field(&f.Port, rule.When(isSMTP, rule.Required, rule.Between(1, 65535))),
		rule.Field(&f.Encryption, rule.When(isSMTP, rule.Required, rule.In(models.SMTPEncryptions...))),
		rule.Field(&f.Username, rule.When(isSMTP, rule.Max(255))),
		rule.Field(&f.Password, rule.When(isSMTP, rule.Max(1000))),
		rule.Field(&f.APIKey, rule.When(!isSMTP, rule.Required, rule.Max(1000))).Label("API key"),
		rule.Field(&f.Domain, rule.When(f.Provider == models.Resend, rule.Required, rule.Max(255),
			rule.Regex(emailaccounts.Hostname).Message("Enter a domain like example.com."))),
	)
}

type result struct {
	IsConnected bool   `json:"connected"`
	Message     string `json:"message"`
}

// Store tries the account with its provider, without sending any email.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TestConnection]()
	if err != nil {
		return web.Fail(err)
	}

	message, err := form.connect(r)
	if problem, isProblem := errors.AsType[mailcheck.Problem](err); isProblem {
		return web.JSON(result{Message: problem.Error()})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result{IsConnected: true, Message: message})
}

func (f *TestConnection) connect(ctx context.Context) (string, error) {
	switch f.Provider {
	case models.SMTP:
		return mailcheck.SMTP(ctx, mailcheck.Server{
			Host: f.Host, Port: f.Port, Encryption: f.Encryption, Username: f.Username, Password: f.Password,
		})
	case models.Resend:
		return mailcheck.Resend(ctx, f.APIKey, f.Domain)
	default:
		return mailcheck.Brevo(ctx, f.APIKey)
	}
}
