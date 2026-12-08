package wasla_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"app/wasla"
)

// The test vector of Wasla's docs/API.md, which Wasla's support/signature checks too.
func TestSignaturesMatchWaslasTestVector(t *testing.T) {
	got := wasla.Sign("test-secret", time.Unix(1800000000, 0), "0123456789abcdef0123456789abcdef", "POST",
		"/api/v1/sessions/shop_1/messages", []byte(`{"to":"212600000000","text":"Salam"}`))

	if want := "sha256=aeca10b043655173671014e78f22c92c7f6dcff47d0fac6b3d4ca79ddf7766d4"; got != want {
		t.Fatalf("want %s, got %s", want, got)
	}
}

func signed(secret string, at time.Time, method, target string, body []byte) http.Header {
	header := http.Header{}
	for name, value := range wasla.Headers(secret, at, method, target, body) {
		header.Set(name, value)
	}

	return header
}

func TestSignaturesVerifyOnlyForTheSameRequest(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	body := []byte(`{"type":"message"}`)
	header := signed("secret", now, "POST", "/webhooks/wasla", body)
	badNonce := header.Clone()
	badNonce.Set(wasla.NonceHeader, "short")
	otherNonce := header.Clone()
	otherNonce.Set(wasla.NonceHeader, wasla.NewNonce())

	cases := map[string]struct {
		secret, method, target string
		body                   []byte
		now                    time.Time
		header                 http.Header
		want                   error
	}{
		"valid":           {"secret", "POST", "/webhooks/wasla", body, now.Add(time.Minute), header, nil},
		"tampered body":   {"secret", "POST", "/webhooks/wasla", []byte(`{"type":"receipt"}`), now, header, wasla.ErrInvalid},
		"other path":      {"secret", "POST", "/webhooks/wasla?x=1", body, now, header, wasla.ErrInvalid},
		"other method":    {"secret", "PUT", "/webhooks/wasla", body, now, header, wasla.ErrInvalid},
		"other nonce":     {"secret", "POST", "/webhooks/wasla", body, now, otherNonce, wasla.ErrInvalid},
		"wrong secret":    {"other", "POST", "/webhooks/wasla", body, now, header, wasla.ErrInvalid},
		"stale":           {"secret", "POST", "/webhooks/wasla", body, now.Add(6 * time.Minute), header, wasla.ErrExpired},
		"from the future": {"secret", "POST", "/webhooks/wasla", body, now.Add(-6 * time.Minute), header, wasla.ErrExpired},
		"malformed nonce": {"secret", "POST", "/webhooks/wasla", body, now, badNonce, wasla.ErrUnsigned},
		"unsigned":        {"secret", "POST", "/webhooks/wasla", body, now, http.Header{}, wasla.ErrUnsigned},
		"no secret":       {"", "POST", "/webhooks/wasla", body, now, header, wasla.ErrNoSecret},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if err := wasla.Verify(c.secret, c.header, c.method, c.target, c.body, c.now); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}

func TestEveryRequestHasANonceOfItsOwn(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	first := signed("secret", now, "GET", "/api/v1/sessions", nil)
	second := signed("secret", now, "GET", "/api/v1/sessions", nil)

	if first.Get(wasla.NonceHeader) == second.Get(wasla.NonceHeader) {
		t.Error("two requests share a nonce")
	}
	if len(first.Get(wasla.NonceHeader)) != 32 {
		t.Errorf("want a nonce of 32 characters, got %q", first.Get(wasla.NonceHeader))
	}
}

func TestQRCodesAreDrawnAsPNGs(t *testing.T) {
	if image := wasla.QRImage("2@abc,def"); !strings.HasPrefix(image, "data:image/png;base64,") {
		t.Fatalf("want a PNG data URL, got %q", image)
	}
}
