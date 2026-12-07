package mailcheck

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"app/models"
)

type Server struct {
	Host       string
	Port       int
	Encryption models.SMTPEncryption
	Username   string
	Password   string
}

func (s Server) address() string {
	return net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
}

// SMTP connects to the server the way that it's set up, and signs in when there's a username.
func SMTP(ctx context.Context, server Server) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, err := dial(ctx, server)
	if err != nil {
		return "", server.unreachable(err)
	}
	defer conn.Close()

	// net/smtp takes no context, and a server may never answer...
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)

	client, err := smtp.NewClient(conn, server.Host)
	if err != nil {
		return "", server.misunderstood(err)
	}
	defer client.Close()

	if server.Encryption == models.StartTLS {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return "", Problem(fmt.Sprintf("%s doesn't offer STARTTLS. Try SSL/TLS, or no encryption.", server.address()))
		}
		if err := client.StartTLS(&tls.Config{ServerName: server.Host}); err != nil {
			return "", server.misunderstood(err)
		}
	}

	if server.Username == "" {
		_ = client.Quit()

		return fmt.Sprintf("Connected to %s. Without a username, Floki didn't sign in.", server.address()), nil
	}

	if err := server.signIn(client); err != nil {
		return "", err
	}
	_ = client.Quit()

	return fmt.Sprintf("Connected to %s and signed in as %s.", server.address(), server.Username), nil
}

func dial(ctx context.Context, server Server) (net.Conn, error) {
	if server.Encryption == models.TLS {
		dialer := &tls.Dialer{Config: &tls.Config{ServerName: server.Host}}

		return dialer.DialContext(ctx, "tcp", server.address())
	}

	return (&net.Dialer{}).DialContext(ctx, "tcp", server.address())
}

func (s Server) signIn(client *smtp.Client) error {
	// The password would cross the network as it's written...
	if s.Encryption == models.NoEncryption && !isLocal(s.Host) {
		return Problem("Floki doesn't send a password without encryption. Choose STARTTLS or SSL/TLS.")
	}

	ok, offered := client.Extension("AUTH")
	if !ok {
		return Problem(fmt.Sprintf("%s doesn't offer to sign in. Leave the username empty, or check the encryption.", s.address()))
	}

	mechanisms := strings.Fields(strings.ToUpper(offered))
	var auth smtp.Auth
	switch {
	case slices.Contains(mechanisms, "PLAIN"):
		auth = smtp.PlainAuth("", s.Username, s.Password, s.Host)
	case slices.Contains(mechanisms, "LOGIN"):
		auth = loginAuth{username: s.Username, password: s.Password}
	default:
		return Problem(fmt.Sprintf("%s only offers to sign in with %s, which Floki can't use.", s.address(), offered))
	}

	if err := client.Auth(auth); err != nil {
		var refused *textproto.Error
		if errors.As(err, &refused) {
			return Problem("The server refused the username or password: " + said(refused))
		}

		return s.misunderstood(err)
	}

	return nil
}

// enhancedCode is the code that most servers put before each line of an answer, like 5.7.8.
var enhancedCode = regexp.MustCompile(`^\d\.\d{1,3}\.\d{1,3}\s+`)

// said is what the server answered, on one line, without its codes.
func said(answer *textproto.Error) string {
	lines := strings.Split(answer.Msg, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(enhancedCode.ReplaceAllString(line, ""))
	}

	return sentence(strings.Join(lines, " "))
}

func isTimeout(err error) bool {
	var failed net.Error

	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &failed) && failed.Timeout()
}

func isLocal(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

// unreachable tells why the connection couldn't be made.
func (s Server) unreachable(err error) error {
	var notFound *net.DNSError
	switch {
	case errors.As(err, &notFound) && notFound.IsNotFound:
		return Problem(fmt.Sprintf("%s couldn't be found. Check the host.", s.Host))
	case errors.Is(err, syscall.ECONNREFUSED):
		return Problem(fmt.Sprintf("%s refused the connection. Check the port.", s.address()))
	case isTimeout(err):
		return Problem(fmt.Sprintf("%s didn't answer within %d seconds. Check the host and port, or a firewall may block it.", s.address(), int(timeout.Seconds())))
	}

	return s.misunderstood(err)
}

// misunderstood tells what went wrong once the server was reached.
func (s Server) misunderstood(err error) error {
	var notTLS tls.RecordHeaderError
	var untrusted *tls.CertificateVerificationError
	var wrongHost x509.HostnameError
	var answer *textproto.Error
	switch {
	case errors.As(err, &notTLS):
		return Problem(fmt.Sprintf("%s doesn't use SSL/TLS from the start. Try STARTTLS.", s.address()))
	case errors.As(err, &wrongHost):
		return Problem(fmt.Sprintf("The certificate of the server isn't for %s.", s.Host))
	case errors.As(err, &untrusted):
		return Problem("The certificate of the server isn't trusted: " + sentence(untrusted.Err.Error()))
	case isTimeout(err):
		// A server that waits for TLS doesn't greet a connection without it...
		hint := "It may expect SSL/TLS from the start, often on port 465."
		if s.Encryption == models.TLS {
			hint = "Check the port."
		}

		return Problem(fmt.Sprintf("%s didn't answer like a mail server. %s", s.address(), hint))
	case errors.As(err, &answer):
		return Problem("The server answered with an error: " + said(answer))
	}

	return Problem(fmt.Sprintf("The connection to %s failed: %s", s.address(), sentence(err.Error())))
}

// loginAuth is for servers that only offer LOGIN, like Office 365.
type loginAuth struct {
	username, password string
}

func (a loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS && !isLocal(server.Name) {
		return "", nil, errors.New("unencrypted connection")
	}

	return "LOGIN", nil, nil
}

func (a loginAuth) Next(challenge []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}

	switch strings.ToLower(strings.TrimSpace(string(challenge))) {
	case "username:":
		return []byte(a.username), nil
	case "password:":
		return []byte(a.password), nil
	}

	return nil, fmt.Errorf("unexpected challenge %q", challenge)
}
