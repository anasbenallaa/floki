// Package mailcheck tries the credentials of an email account, without sending any email.
package mailcheck

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

// Problem is why the account can't be used, written for whoever set it up.
type Problem string

func (p Problem) Error() string {
	return string(p)
}

const timeout = 10 * time.Second

// sentence ends a message that a provider wrote with a period, whether it had one or not.
func sentence(message string) string {
	return strings.TrimSuffix(strings.TrimSpace(message), ".") + "."
}

type resendError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

type resendDomains struct {
	Data []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"data"`
}

// Resend checks the key, and that the domain is verified when the key may read it.
func Resend(ctx context.Context, key, domain string) (string, error) {
	res, err := httpclient.BaseURL("https://api.resend.com").Token(key).AcceptJSON().Timeout(timeout).
		Get(ctx, "/domains")
	if err != nil {
		return "", Problem("Resend isn't answering. Try again in a moment.")
	}

	if res.Status >= 400 {
		answer, _ := res.JSON[resendError]()
		switch {
		// A key that may only send is still a key that works...
		case answer.Name == "restricted_api_key" && res.Status == 401:
			return "Connected. The key may only send email, so the domain wasn't checked.", nil
		case res.Status == 400 || res.Status == 401 || res.Status == 403:
			return "", Problem("Resend refused the API key: " + sentence(cmp.Or(answer.Message, "it isn't valid")))
		default:
			return "", Problem(fmt.Sprintf("Resend answered with an error (%d). Try again in a moment.", res.Status))
		}
	}

	domains, err := res.JSON[resendDomains]()
	if err != nil {
		return "", Problem("Resend answered in a way that Floki doesn't understand.")
	}
	for _, found := range domains.Data {
		if !strings.EqualFold(found.Name, domain) {
			continue
		}
		if found.Status != "verified" {
			status := strings.ReplaceAll(found.Status, "_", " ")

			return "", Problem(fmt.Sprintf("The key works, but %s isn't verified yet (%s). Finish its DNS records in Resend.", domain, status))
		}

		return fmt.Sprintf("Connected. %s is verified with Resend.", domain), nil
	}

	return "", Problem(fmt.Sprintf("The key works, but %s isn't a domain of its Resend account.", domain))
}

type brevoAccount struct {
	Email       string `json:"email"`
	CompanyName string `json:"companyName"`
}

type brevoError struct {
	Message string `json:"message"`
}

// Brevo checks the key by reading the account that it belongs to.
func Brevo(ctx context.Context, key string) (string, error) {
	// Brevo gives SMTP keys too, which its API doesn't take...
	if strings.HasPrefix(key, "xsmtpsib-") {
		return "", Problem("This is an SMTP key of Brevo. Use an API key, which starts with xkeysib-, or choose SMTP with smtp-relay.brevo.com.")
	}

	res, err := httpclient.BaseURL("https://api.brevo.com/v3").Header("api-key", key).AcceptJSON().Timeout(timeout).
		Get(ctx, "/account")
	if err != nil {
		return "", Problem("Brevo isn't answering. Try again in a moment.")
	}

	if res.Status == 401 || res.Status == 403 {
		answer, _ := res.JSON[brevoError]()

		return "", Problem("Brevo refused the API key: " + sentence(cmp.Or(answer.Message, "it isn't valid")))
	}
	if res.Status >= 400 {
		return "", Problem(fmt.Sprintf("Brevo answered with an error (%d). Try again in a moment.", res.Status))
	}

	account, err := res.JSON[brevoAccount]()
	if err != nil {
		return "", Problem("Brevo answered in a way that Floki doesn't understand.")
	}

	return fmt.Sprintf("Connected to the Brevo account of %s.", cmp.Or(account.CompanyName, account.Email)), nil
}
