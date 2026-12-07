package storagekeyconnections

import (
	"fmt"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/buckets"
	"app/s3"
)

// TestConnection is a storage key as it's written, saved or not.
type TestConnection struct {
	Endpoint        *string `json:"endpoint"`
	Bucket          *string `json:"bucket"`
	AccessKeyID     string  `json:"access_key_id"`
	SecretAccessKey string  `json:"secret_access_key"`
}

func (f *TestConnection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Max(255), rule.URLSchemes("https", "http")),
		rule.Field(&f.Bucket, rule.Max(255), rule.Message(rule.NotRegex("/"), "A bucket's name can't have a slash.")),
		rule.Field(&f.AccessKeyID, rule.Required, rule.Max(255)).Label("access key ID"),
		rule.Field(&f.SecretAccessKey, rule.Required, rule.Max(1000)),
	)
}

type result struct {
	IsConnected bool   `json:"connected"`
	Message     string `json:"message"`
}

// Store asks the storage to list the bucket, or the buckets of the account without one, with the keys.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TestConnection]()
	if err != nil {
		return web.Fail(err)
	}

	endpoint := ""
	if form.Endpoint != nil {
		endpoint = *form.Endpoint
	}
	client, err := s3.New(endpoint, form.AccessKeyID, form.SecretAccessKey)
	if err != nil {
		return web.Fail(err)
	}

	message, err := connect(r, client, form.Bucket)
	if problem, isProblem := buckets.Problem(err); isProblem {
		return web.JSON(result{Message: problem})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result{IsConnected: true, Message: message})
}

func connect(r *web.Request, client *s3.Client, bucket *string) (string, error) {
	if bucket != nil {
		if _, err := client.List(r, *bucket, "", "", 1); err != nil {
			return "", err
		}

		return fmt.Sprintf("Connected. The key opens %s.", *bucket), nil
	}

	names, err := client.Buckets(r)
	switch {
	case err != nil:
		return "", err
	case len(names) == 0:
		return "Connected, but the key opens no buckets yet.", nil
	case len(names) == 1:
		return fmt.Sprintf("Connected. The key opens %s.", names[0]), nil
	default:
		return fmt.Sprintf("Connected. The key opens %d buckets.", len(names)), nil
	}
}
