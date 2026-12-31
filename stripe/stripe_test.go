package stripe

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"
)

func signHeader(payload []byte, secret string, ts time.Time) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.", ts.Unix())))
	mac.Write(payload)
	return fmt.Sprintf("t=%d,v1=%s", ts.Unix(), hex.EncodeToString(mac.Sum(nil)))
}

func TestVerifySignature(t *testing.T) {
	now := time.Unix(1767180000, 0)
	payload := []byte(`{"id":"evt_1","type":"charge.succeeded"}`)
	secret := "whsec_test_secret"

	t.Run("valid signature", func(t *testing.T) {
		header := signHeader(payload, secret, now.Add(-30*time.Second))
		if err := VerifySignature(payload, header, secret, now, DefaultTolerance); err != nil {
			t.Fatalf("expected valid signature, got %v", err)
		}
	})

	t.Run("valid signature among rotated v1 signatures", func(t *testing.T) {
		valid := signHeader(payload, secret, now)
		header := valid + ",v1=deadbeef"
		if err := VerifySignature(payload, header, secret, now, DefaultTolerance); err != nil {
			t.Fatalf("expected rotated signature to pass, got %v", err)
		}
	})

	t.Run("bad signature", func(t *testing.T) {
		header := signHeader(payload, "whsec_wrong", now)
		if err := VerifySignature(payload, header, secret, now, DefaultTolerance); !errors.Is(err, ErrSignatureInvalid) {
			t.Fatalf("expected ErrSignatureInvalid, got %v", err)
		}
	})

	t.Run("tampered payload", func(t *testing.T) {
		header := signHeader(payload, secret, now)
		if err := VerifySignature([]byte(`{"id":"evt_2"}`), header, secret, now, DefaultTolerance); !errors.Is(err, ErrSignatureInvalid) {
			t.Fatalf("expected ErrSignatureInvalid, got %v", err)
		}
	})

	t.Run("expired timestamp", func(t *testing.T) {
		header := signHeader(payload, secret, now.Add(-10*time.Minute))
		if err := VerifySignature(payload, header, secret, now, DefaultTolerance); !errors.Is(err, ErrSignatureExpired) {
			t.Fatalf("expected ErrSignatureExpired, got %v", err)
		}
	})

	t.Run("future timestamp outside tolerance", func(t *testing.T) {
		header := signHeader(payload, secret, now.Add(10*time.Minute))
		if err := VerifySignature(payload, header, secret, now, DefaultTolerance); !errors.Is(err, ErrSignatureExpired) {
			t.Fatalf("expected ErrSignatureExpired, got %v", err)
		}
	})

	t.Run("missing header", func(t *testing.T) {
		if err := VerifySignature(payload, "", secret, now, DefaultTolerance); !errors.Is(err, ErrSignatureMissing) {
			t.Fatalf("expected ErrSignatureMissing, got %v", err)
		}
	})

	t.Run("unset secret", func(t *testing.T) {
		header := signHeader(payload, secret, now)
		if err := VerifySignature(payload, header, "", now, DefaultTolerance); !errors.Is(err, ErrWebhookNotConfigured) {
			t.Fatalf("expected ErrWebhookNotConfigured, got %v", err)
		}
	})
}

func TestBalanceTransactionRefUnmarshal(t *testing.T) {
	var asID BalanceTransactionRef
	if err := json.Unmarshal([]byte(`"txn_123"`), &asID); err != nil {
		t.Fatal(err)
	}
	if asID.ID != "txn_123" || asID.Object != nil {
		t.Fatalf("unexpected ref: %+v", asID)
	}

	var asObj BalanceTransactionRef
	if err := json.Unmarshal([]byte(`{"id":"txn_456","amount":10000,"fee":320,"net":9680,"currency":"usd"}`), &asObj); err != nil {
		t.Fatal(err)
	}
	if asObj.ID != "txn_456" || asObj.Object == nil || asObj.Object.Fee != 320 {
		t.Fatalf("unexpected ref: %+v", asObj)
	}
}
