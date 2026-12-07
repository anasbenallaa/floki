package feature_test

import (
	"encoding/base64"
	"fmt"
	"net"
	"net/textproto"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/database/factories"
	"app/tests"
)

func TestTestingAResendAccountChecksItsDomain(t *testing.T) {
	client := tests.New(t)
	resend := httpclienttest.New(client).
		Respond("https://api.resend.com/domains", httpclienttest.JSON(map[string]any{
			"object": "list",
			"data": []map[string]any{
				{"name": "acme.test", "status": "verified"},
				{"name": "news.acme.test", "status": "not_started"},
			},
		})).
		PreventStrayRequests()
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	account := func(domain string) map[string]any {
		return map[string]any{"provider": "resend", "api_key": "re_secret", "domain": domain}
	}

	browser.PostJSON("/vault/email-accounts/connection", account("Acme.test")).
		AssertOK().
		AssertJSONPath("connected", true).
		AssertJSONPath("message", "Connected. Acme.test is verified with Resend.")
	resend.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Authorization", "Bearer re_secret")
	})

	browser.PostJSON("/vault/email-accounts/connection", account("news.acme.test")).
		AssertJSONPath("connected", false).
		AssertJSONPath("message", "The key works, but news.acme.test isn't verified yet (not started). Finish its DNS records in Resend.")

	browser.PostJSON("/vault/email-accounts/connection", account("other.test")).
		AssertJSONPath("connected", false).
		AssertJSONPath("message", "The key works, but other.test isn't a domain of its Resend account.")

	client.AssertDatabaseCount("email_accounts", 0)
}

func TestTestingAResendAccountSaysWhatResendThinksOfTheKey(t *testing.T) {
	for name, test := range map[string]struct {
		answer    httpclienttest.Response
		connected bool
		message   string
	}{
		"sending only": {
			httpclienttest.JSON(map[string]any{
				"statusCode": 401, "name": "restricted_api_key", "message": "This API key is restricted to only send emails",
			}).WithStatus(401),
			true,
			"Connected. The key may only send email, so the domain wasn't checked.",
		},
		"invalid": {
			httpclienttest.JSON(map[string]any{
				"statusCode": 400, "name": "validation_error", "message": "API key is invalid",
			}).WithStatus(400),
			false,
			"Resend refused the API key: API key is invalid.",
		},
		"failing": {httpclienttest.Status(500), false, "Resend answered with an error (500). Try again in a moment."},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond("*", test.answer)
			user := client.Create(factories.User)

			client.ActingAs(&user).
				PostJSON("/vault/email-accounts/connection", map[string]any{
					"provider": "resend", "api_key": "re_secret", "domain": "acme.test",
				}).
				AssertJSONPath("connected", test.connected).
				AssertJSONPath("message", test.message)
		})
	}
}

func TestTestingABrevoAccountReadsItsAccount(t *testing.T) {
	client := tests.New(t)
	brevo := httpclienttest.New(client).
		Respond("https://api.brevo.com/v3/account", httpclienttest.JSON(map[string]any{
			"email": "owner@acme.test", "companyName": "Acme",
		})).
		PreventStrayRequests()
	user := client.Create(factories.User)

	client.ActingAs(&user).
		PostJSON("/vault/email-accounts/connection", map[string]any{"provider": "brevo", "api_key": "xkeysib-secret"}).
		AssertOK().
		AssertJSONPath("connected", true).
		AssertJSONPath("message", "Connected to the Brevo account of Acme.")
	brevo.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("api-key", "xkeysib-secret")
	})
}

func TestTestingABrevoAccountSaysWhyTheKeyDoesntWork(t *testing.T) {
	client := tests.New(t)
	brevo := httpclienttest.New(client).
		Respond("*", httpclienttest.JSON(map[string]any{"message": "Key not found", "code": "unauthorized"}).WithStatus(401))
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/vault/email-accounts/connection", map[string]any{"provider": "brevo", "api_key": "xkeysib-old"}).
		AssertJSONPath("connected", false).
		AssertJSONPath("message", "Brevo refused the API key: Key not found.")

	browser.PostJSON("/vault/email-accounts/connection", map[string]any{"provider": "brevo", "api_key": "xsmtpsib-secret"}).
		AssertJSONPath("connected", false).
		AssertJSONPath("message", "This is an SMTP key of Brevo. Use an API key, which starts with xkeysib-, or choose SMTP with smtp-relay.brevo.com.")
	brevo.AssertSentCount(1)
}

func TestTestingAnSMTPAccountSignsIn(t *testing.T) {
	for _, mechanism := range []string{"PLAIN", "LOGIN"} {
		t.Run(mechanism, func(t *testing.T) {
			client := tests.New(t)
			port := fakeMailServer(t, mechanism, "me@acme.test", "right")
			user := client.Create(factories.User)
			browser := client.ActingAs(&user)
			account := func(username, password string) map[string]any {
				return map[string]any{
					"provider": "smtp", "host": "localhost", "port": port, "encryption": "none",
					"username": username, "password": password,
				}
			}

			browser.PostJSON("/vault/email-accounts/connection", account("me@acme.test", "right")).
				AssertOK().
				AssertJSONPath("connected", true).
				AssertJSONPath("message", fmt.Sprintf("Connected to localhost:%d and signed in as me@acme.test.", port))

			browser.PostJSON("/vault/email-accounts/connection", account("me@acme.test", "wrong")).
				AssertJSONPath("connected", false).
				AssertJSONPath("message", "The server refused the username or password: Authentication credentials invalid.")

			browser.PostJSON("/vault/email-accounts/connection", account("", "")).
				AssertJSONPath("connected", true).
				AssertJSONPath("message", fmt.Sprintf("Connected to localhost:%d. Without a username, Floki didn't sign in.", port))
		})
	}
}

func TestTestingAnSMTPAccountSaysWhyItCantConnect(t *testing.T) {
	client := tests.New(t)
	port := fakeMailServer(t, "PLAIN", "me@acme.test", "right")
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedPort := closed.Addr().(*net.TCPAddr).Port
	closed.Close()
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/vault/email-accounts/connection", map[string]any{
		"provider": "smtp", "host": "127.0.0.1", "port": port, "encryption": "starttls",
	}).
		AssertJSONPath("connected", false).
		AssertJSONPath("message", fmt.Sprintf("127.0.0.1:%d doesn't offer STARTTLS. Try SSL/TLS, or no encryption.", port))

	browser.PostJSON("/vault/email-accounts/connection", map[string]any{
		"provider": "smtp", "host": "127.0.0.1", "port": closedPort, "encryption": "none",
	}).
		AssertJSONPath("connected", false).
		AssertJSONPath("message", fmt.Sprintf("127.0.0.1:%d refused the connection. Check the port.", closedPort))
}

func TestTestingAnEmailAccountNeedsWhatItsProviderUses(t *testing.T) {
	client := tests.New(t)
	providers := httpclienttest.New(client).PreventStrayRequests()
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	client.PostJSON("/vault/email-accounts/connection", map[string]any{"provider": "brevo", "api_key": "xkeysib-secret"}).
		AssertUnauthorized()

	browser.PostJSON("/vault/email-accounts/connection", map[string]any{"provider": "smtp", "host": "smtp acme", "port": 0}).
		AssertInvalid("host", "port", "encryption")
	browser.PostJSON("/vault/email-accounts/connection", map[string]any{"provider": "resend"}).
		AssertInvalid("api_key", "domain")
	browser.PostJSON("/vault/email-accounts/connection", map[string]any{"provider": "postmark"}).
		AssertInvalid("provider")
	providers.AssertNothingSent()
}

// fakeMailServer answers like a mail server that offers to sign in with the mechanism, and accepts one password.
func fakeMailServer(t *testing.T, mechanism, username, password string) int {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go talkLikeAMailServer(textproto.NewConn(conn), mechanism, username, password)
		}
	}()

	return listener.Addr().(*net.TCPAddr).Port
}

func talkLikeAMailServer(text *textproto.Conn, mechanism, username, password string) {
	defer text.Close()

	decode := func(encoded string) string {
		decoded, _ := base64.StdEncoding.DecodeString(encoded)

		return string(decoded)
	}
	ask := func(prompt string) string {
		_ = text.PrintfLine("334 %s", base64.StdEncoding.EncodeToString([]byte(prompt)))
		line, _ := text.ReadLine()

		return decode(line)
	}

	_ = text.PrintfLine("220 mail.acme.test ready")
	for {
		line, err := text.ReadLine()
		if err != nil {
			return
		}

		command, argument, _ := strings.Cut(line, " ")
		switch strings.ToUpper(command) {
		case "EHLO":
			_ = text.PrintfLine("250-mail.acme.test")
			_ = text.PrintfLine("250 AUTH %s", mechanism)
		case "AUTH":
			var given string
			if _, initial, ok := strings.Cut(argument, " "); ok {
				given = decode(initial)
			} else {
				given = "\x00" + ask("Username:") + "\x00" + ask("Password:")
			}

			if given == "\x00"+username+"\x00"+password {
				_ = text.PrintfLine("235 2.7.0 Authentication successful")
			} else {
				_ = text.PrintfLine("535-5.7.8 Authentication credentials")
				_ = text.PrintfLine("535 5.7.8 invalid")
			}
		case "QUIT":
			_ = text.PrintfLine("221 2.0.0 Bye")

			return
		default:
			_ = text.PrintfLine("502 5.5.2 Command not recognized")
		}
	}
}
