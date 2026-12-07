package cloudflaretokenconnections

import (
	"cmp"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cloudflare"
	"app/handlers/buckets"
)

// TestConnection is a Cloudflare token as it's written, saved or not.
type TestConnection struct {
	Token     string  `json:"token"`
	AccountID *string `json:"account_id"`
}

func (f *TestConnection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required, rule.Max(1000)).Label("API token"),
		rule.Field(&f.AccountID, cloudflare.AccountIDRule),
	)
}

type result struct {
	IsConnected bool   `json:"connected"`
	Message     string `json:"message"`
}

// Store tries the token: what accounts it opens, whether it lists their buckets, and whether it reads their metrics.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TestConnection]()
	if err != nil {
		return web.Fail(err)
	}

	message, err := connect(r, cloudflare.New(form.Token, cloudflare.AccountID(form.AccountID)))
	if problem, isProblem := buckets.Problem(err); isProblem {
		return web.JSON(result{Message: problem})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result{IsConnected: true, Message: message})
}

func connect(r *web.Request, api *cloudflare.Client) (string, error) {
	if _, err := api.TokenID(r); err != nil {
		if declined, isDeclined := errors.AsType[*cloudflare.Error](err); isDeclined {
			return "", &cloudflare.Error{Status: declined.Status, Message: "Cloudflare refused the token: " + declined.Message}
		}

		return "", err
	}

	accounts, err := api.Accounts(r)
	if err != nil {
		return "", err
	}
	if len(accounts) == 0 {
		return "Connected, but the token opens no accounts.", nil
	}

	names := make([]string, len(accounts))
	count := 0
	for i, account := range accounts {
		names[i] = cmp.Or(account.Name, "the account "+account.ID)
		found, err := api.Buckets(r, account.ID, "")
		if problem, isProblem := buckets.Problem(err); isProblem {
			return "", &cloudflare.Error{Message: fmt.Sprintf(
				"The token opens %s, but can't list its buckets: %s It needs Workers R2 Storage Read or Write.",
				names[i], problem,
			)}
		}
		if err != nil {
			return "", err
		}
		count += len(found)
	}

	message := fmt.Sprintf("Connected. The token opens %s, with %s.", strings.Join(names, ", "), plural(count, "bucket"))
	if len(accounts) > 1 {
		message = fmt.Sprintf("Connected. The token opens %d accounts (%s), with %s.",
			len(accounts), strings.Join(names, ", "), plural(count, "bucket"))
	}

	if err := api.CanReadMetrics(r, accounts[0].ID); err != nil {
		if _, isProblem := buckets.Problem(err); !isProblem {
			return "", err
		}

		message += " It can't read metrics: add Account Analytics Read to it."
	}

	return message, nil
}

func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}

	return fmt.Sprintf("%d %ss", count, noun)
}
