// Package wasla is everything Floki knows about Wasla, the internal WhatsApp connector: how requests between the two
// are signed, what Floki asks of it, and the events it posts back. It follows Wasla's docs/API.md (see docs/wasla.md),
// and when Wasla changes it, this package is the only place that should need to follow.
package wasla

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	TimestampHeader = "X-Wasla-Timestamp"
	NonceHeader     = "X-Wasla-Nonce"
	SignatureHeader = "X-Wasla-Signature"

	// Tolerance is how far a request's timestamp may be from the receiver's clock.
	Tolerance = 5 * time.Minute

	// NonceLifetime is how long a receiver remembers a nonce: longer than a timestamp stays fresh either way.
	NonceLifetime = 11 * time.Minute
)

var (
	ErrUnsigned = errors.New("wasla: missing timestamp, nonce or signature")
	ErrExpired  = errors.New("wasla: timestamp outside the tolerance")
	ErrInvalid  = errors.New("wasla: signature does not match")
	ErrNoSecret = errors.New("wasla: WASLA_SECRET is not set")
)

var noncePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{16,128}$`)

// Sign returns the signature of a request: "sha256=" and the hex HMAC-SHA256 of
// "<unix timestamp>\n<nonce>\n<METHOD>\n<path with query>\n<raw body>".
func Sign(secret string, at time.Time, nonce, method, target string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strings.Join([]string{
		strconv.FormatInt(at.Unix(), 10), nonce, strings.ToUpper(method), target, "",
	}, "\n")))
	mac.Write(body)

	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// NewNonce returns 32 random hex characters, for one request only.
func NewNonce() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

// Headers returns the headers that sign a request, with a nonce of its own.
func Headers(secret string, at time.Time, method, target string, body []byte) map[string]string {
	nonce := NewNonce()

	return map[string]string{
		TimestampHeader: strconv.FormatInt(at.Unix(), 10),
		NonceHeader:     nonce,
		SignatureHeader: Sign(secret, at, nonce, method, target, body),
	}
}

// Verify checks the signature of a request against its method, path with query, and raw body. It doesn't catch a
// replay, which the receiver does by taking each nonce only once (for NonceLifetime).
func Verify(secret string, header http.Header, method, target string, body []byte, now time.Time) error {
	if secret == "" {
		return ErrNoSecret
	}

	stamp, nonce := header.Get(TimestampHeader), header.Get(NonceHeader)
	signature := strings.TrimSpace(header.Get(SignatureHeader))
	if stamp == "" || signature == "" || !noncePattern.MatchString(nonce) {
		return ErrUnsigned
	}

	unix, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return ErrUnsigned
	}

	at := time.Unix(unix, 0)
	if now.Sub(at).Abs() > Tolerance {
		return ErrExpired
	}

	if !hmac.Equal([]byte(Sign(secret, at, nonce, method, target, body)), []byte(signature)) {
		return ErrInvalid
	}

	return nil
}

func parseUnix(stamp string) (int64, error) {
	return strconv.ParseInt(stamp, 10, 64)
}
