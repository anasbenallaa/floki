package wasla

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// Up asks Wasla's health route, which needs no signature: it tells that something answers at WASLA_URL, how long it
// took, and what time Wasla's server says it is.
func (c *Client) Up(ctx context.Context) (status int, latency time.Duration, serverTime time.Time, err error) {
	if c == nil || c.url == "" {
		return 0, 0, time.Time{}, ErrNotConfigured
	}

	started := time.Now()
	res, err := httpclient.UserAgent("Floki/1").Timeout(10*time.Second).Get(ctx, c.url+"/up")
	latency = time.Since(started)
	if err != nil {
		return 0, latency, time.Time{}, &Unreachable{URL: c.url, Err: err}
	}
	if stamp, err := http.ParseTime(res.Header.Get("Date")); err == nil {
		serverTime = stamp
	}

	return res.Status, latency, serverTime, nil
}

// URL is where Floki looks for Wasla.
func (c *Client) URL() string {
	if c == nil {
		return ""
	}

	return c.url
}

// Host is the host of WASLA_URL, to tell which machine Floki calls.
func (c *Client) Host() string {
	if c == nil {
		return ""
	}
	parsed, err := url.Parse(c.url)
	if err != nil {
		return ""
	}

	return parsed.Host
}

// Fingerprint is the first characters of the SHA-256 of the secret: enough to see that Floki and Wasla hold the same
// one (`printf %s "$WASLA_SECRET" | sha256sum | cut -c1-8` in each container), without showing the secret.
func (c *Client) Fingerprint() string {
	if c == nil || c.secret == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(c.secret))

	return hex.EncodeToString(sum[:])[:8]
}

// SecretLength is how many characters the secret has.
func (c *Client) SecretLength() int {
	if c == nil {
		return 0
	}

	return len(c.secret)
}

// SecretProblems lists what looks wrong with a secret by itself: the mistakes that make the two sides differ without
// anyone seeing it.
func (c *Client) SecretProblems() []string {
	if c == nil || c.secret == "" {
		return nil
	}

	var problems []string
	if strings.TrimSpace(c.secret) != c.secret {
		problems = append(problems, "WASLA_SECRET starts or ends with a space or a line break.")
	}
	if strings.HasPrefix(c.secret, `"`) || strings.HasPrefix(c.secret, "'") {
		problems = append(problems, "WASLA_SECRET starts with a quote: the quotes are part of the secret in a Docker or Coolify variable.")
	}
	if len(c.secret) < 32 {
		problems = append(problems, "WASLA_SECRET is shorter than 32 characters, which Wasla refuses to start with.")
	}

	return problems
}

// Rejection is a webhook that Floki refused, kept to show on the diagnostics page.
type Rejection struct {
	At     time.Time
	Reason string
	Host   string
	Remote string
	// Skew is how far the timestamp of the webhook is from Floki's clock, when it had one.
	Skew time.Duration
}

var (
	rejectionMu   sync.Mutex
	lastRejection *Rejection
	rejectionRuns int
)

// RecordRejection keeps the latest refused webhook.
func RecordRejection(ctx context.Context, header http.Header, host, remote string, err error) Rejection {
	rejected := Rejection{At: date.Now(ctx), Reason: err.Error(), Host: host, Remote: remote}
	if errors.Is(err, ErrExpired) || errors.Is(err, ErrInvalid) {
		if unix, parseErr := parseUnix(header.Get(TimestampHeader)); parseErr == nil {
			rejected.Skew = time.Unix(unix, 0).Sub(rejected.At)
		}
	}

	rejectionMu.Lock()
	defer rejectionMu.Unlock()
	lastRejection = &rejected
	rejectionRuns++

	return rejected
}

// LastRejection is the latest webhook that Floki refused since it started, and how many it refused.
func LastRejection() (*Rejection, int) {
	rejectionMu.Lock()
	defer rejectionMu.Unlock()
	if lastRejection == nil {
		return nil, rejectionRuns
	}
	copied := *lastRejection

	return &copied, rejectionRuns
}
