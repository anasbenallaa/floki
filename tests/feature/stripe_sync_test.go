package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	stripeWebhookPath   = "/webhooks/stripe"
	stripeWebhookSecret = "whsec_test_stripe_secret"
)

func withStripe() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"STRIPE_API_KEY":        "rk_test_readonly",
		"STRIPE_WEBHOOK_SECRET": stripeWebhookSecret,
	})
}

func stripeSign(payload []byte, secret string, ts time.Time) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.", ts.Unix())))
	mac.Write(payload)
	return fmt.Sprintf("t=%d,v1=%s", ts.Unix(), hex.EncodeToString(mac.Sum(nil)))
}

func stripeBooks(client *laraveltest.Client) (models.User, models.Organization, models.Account, models.Account) {
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For(&user, "user"), func(o *models.Organization) {
		o.Type = models.LLC
		o.OwnerName = new("Jane Owner")
	})
	stripeAcc := createAccount(client, &organization, "Stripe", "USD")
	stripeAcc.Type = models.PaymentProcessor
	stripeAcc.Provider = new(models.Stripe)
	if err := model.Save(client.Context(), &stripeAcc); err != nil {
		panic(err)
	}
	wiseAcc := createAccount(client, &organization, "Wise USD", "USD")
	wiseAcc.Type = models.BankAccount
	wiseAcc.Provider = new(models.Wise)
	if err := model.Save(client.Context(), &wiseAcc); err != nil {
		panic(err)
	}

	return user, organization, stripeAcc, wiseAcc
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestStripeWebhookRejectsInvalidSignatures(t *testing.T) {
	payload := mustJSON(t, map[string]any{
		"id":      "evt_unhandled",
		"type":    "payment_intent.created",
		"created": time.Now().UTC().Unix(),
		"data":    map[string]any{"object": map[string]any{}},
	})

	t.Run("disabled when secret is unset", func(t *testing.T) {
		client := tests.New(t)
		client.PostBody(stripeWebhookPath, "application/json", payload).
			AssertStatus(http.StatusServiceUnavailable)
	})

	client := tests.New(t, withStripe())

	t.Run("missing signature header", func(t *testing.T) {
		client.PostBody(stripeWebhookPath, "application/json", payload).
			AssertStatus(http.StatusBadRequest)
	})

	t.Run("bad signature", func(t *testing.T) {
		badSig := stripeSign(payload, "whsec_wrong", time.Now())
		client.WithHeader("Stripe-Signature", badSig).
			PostBody(stripeWebhookPath, "application/json", payload).
			AssertStatus(http.StatusBadRequest)
	})

	t.Run("expired timestamp", func(t *testing.T) {
		oldSig := stripeSign(payload, stripeWebhookSecret, time.Now().Add(-10*time.Minute))
		client.WithHeader("Stripe-Signature", oldSig).
			PostBody(stripeWebhookPath, "application/json", payload).
			AssertStatus(http.StatusBadRequest)
	})

	t.Run("valid signature", func(t *testing.T) {
		goodSig := stripeSign(payload, stripeWebhookSecret, time.Now())
		client.WithHeader("Stripe-Signature", goodSig).
			PostBody(stripeWebhookPath, "application/json", payload).
			AssertOK()
	})
}

func TestStripeWebhookRecordsChargeAndFeeAndIsIdempotent(t *testing.T) {
	client := tests.New(t, withStripe())
	user, organization, stripeAcc, _ := stripeBooks(client)

	// Saved client matched by email.
	savedClient := client.Create(factories.Client.For(&user, "user"), func(c *models.Client) {
		c.Name = "Acme Corp"
		c.Email = new("billing@acme.test")
	})

	fake := httpclienttest.New(client).
		Respond("https://api.stripe.com/v1/balance_transactions/txn_matched", httpclienttest.JSON(map[string]any{
			"id":       "txn_matched",
			"amount":   10000,
			"fee":      320,
			"net":      9680,
			"currency": "usd",
		})).
		Respond("https://api.stripe.com/v1/balance_transactions/txn_unknown", httpclienttest.JSON(map[string]any{
			"id":       "txn_unknown",
			"amount":   5000,
			"fee":      175,
			"net":      4825,
			"currency": "usd",
		})).
		PreventStrayRequests()

	now := time.Now().UTC()
	chargeMatched := mustJSON(t, map[string]any{
		"id":      "evt_ch_1",
		"type":    "charge.succeeded",
		"created": now.Unix(),
		"data": map[string]any{
			"object": map[string]any{
				"id":                  "ch_matched",
				"amount":              10000,
				"currency":            "usd",
				"created":             now.Unix(),
				"description":         "Monthly retainer",
				"balance_transaction": "txn_matched",
				"billing_details": map[string]any{
					"name":  "Acme Billing",
					"email": "billing@acme.test",
				},
			},
		},
	})

	// Deliver twice to verify idempotency.
	sig1 := stripeSign(chargeMatched, stripeWebhookSecret, now)
	client.WithHeader("Stripe-Signature", sig1).PostBody(stripeWebhookPath, "application/json", chargeMatched).AssertOK()
	client.WithHeader("Stripe-Signature", sig1).PostBody(stripeWebhookPath, "application/json", chargeMatched).AssertOK()

	// Deliver an unmatched customer payment -> draft + fee.
	chargeUnknown := mustJSON(t, map[string]any{
		"id":      "evt_ch_2",
		"type":    "charge.succeeded",
		"created": now.Unix(),
		"data": map[string]any{
			"object": map[string]any{
				"id":                  "ch_unknown",
				"amount":              5000,
				"currency":            "usd",
				"created":             now.Unix(),
				"balance_transaction": "txn_unknown",
				"billing_details": map[string]any{
					"name": "New Stranger",
				},
			},
		},
	})
	sig2 := stripeSign(chargeUnknown, stripeWebhookSecret, now)
	client.WithHeader("Stripe-Signature", sig2).PostBody(stripeWebhookPath, "application/json", chargeUnknown).AssertOK()

	txs, err := model.Related[models.Transaction](&organization, "transactions").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(txs) != 4 {
		t.Fatalf("expected 4 transactions (2 charges + 2 fees), got %d", len(txs))
	}

	// First charge matched savedClient -> ClientRevenue, not draft.
	if txs[0].Type != models.MoneyIn || txs[0].Amount != 10000 || txs[0].IsDraft {
		t.Fatalf("unexpected matched charge row: %+v", txs[0])
	}
	if txs[0].ClientID == nil || *txs[0].ClientID != savedClient.ID {
		t.Fatalf("expected ClientID %d, got %v", savedClient.ID, txs[0].ClientID)
	}
	if txs[0].Category == nil || *txs[0].Category != models.ClientRevenue {
		t.Fatalf("expected ClientRevenue, got %v", txs[0].Category)
	}
	// First fee row.
	if txs[1].Type != models.MoneyOut || txs[1].Amount != 320 || txs[1].Category == nil || *txs[1].Category != models.BankFees {
		t.Fatalf("unexpected first fee row: %+v", txs[1])
	}
	// Second charge unmatched -> draft.
	if txs[2].Type != models.MoneyIn || txs[2].Amount != 5000 || !txs[2].IsDraft {
		t.Fatalf("expected unmatched charge to be draft, got %+v", txs[2])
	}
	// Second fee row.
	if txs[3].Type != models.MoneyOut || txs[3].Amount != 175 || txs[3].Category == nil || *txs[3].Category != models.BankFees {
		t.Fatalf("unexpected second fee row: %+v", txs[3])
	}

	// Net balance on Stripe account must match exact net (9680 + 4825 = 14505).
	if got := stripeAcc.BalanceOn(txs, nil); got != 14505 {
		t.Fatalf("expected Stripe balance 14505, got %d", got)
	}
	_ = fake
}

func TestStripeWebhookPayoutAndWiseDeduplication(t *testing.T) {
	client := tests.New(t, withStripe(), withWise())
	user, organization, stripeAcc, wiseAcc := stripeBooks(client)

	// Payout arrived 5 days ago; Wise statement credits it 2 days ago (3 days apart > wiseMatchDays=2).
	payoutTime := time.Now().UTC().AddDate(0, 0, -5)
	wiseDay := time.Now().UTC().AddDate(0, 0, -2).Format("2006-01-02")

	payoutPayload := mustJSON(t, map[string]any{
		"id":      "evt_po_1",
		"type":    "payout.paid",
		"created": payoutTime.Unix(),
		"data": map[string]any{
			"object": map[string]any{
				"id":           "po_test_123",
				"amount":       6138,
				"currency":     "usd",
				"created":      payoutTime.Unix(),
				"arrival_date": payoutTime.Unix(),
				"status":       "paid",
			},
		},
	})

	sig := stripeSign(payoutPayload, stripeWebhookSecret, time.Now())
	client.WithHeader("Stripe-Signature", sig).PostBody(stripeWebhookPath, "application/json", payoutPayload).AssertOK()
	// Redeliver to confirm idempotency.
	client.WithHeader("Stripe-Signature", sig).PostBody(stripeWebhookPath, "application/json", payoutPayload).AssertOK()

	// Now run Wise sync with the matching incoming STRIPE credit 3 days later.
	fakeWise(client, 61.38,
		wiseLine("CREDIT", "TRANSFER-999", wiseDay, 61.38, 0, map[string]any{
			"type":       "DEPOSIT",
			"senderName": "STRIPE",
		}),
	)

	browser := client.ActingAs(&user)
	browser.Post(wiseSyncPath, nil).AssertOK()

	txs, err := model.Related[models.Transaction](&organization, "transactions").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(txs) != 1 {
		t.Fatalf("expected exactly 1 transfer (no Wise duplicate), got %d: %+v", len(txs), txs)
	}
	if txs[0].Type != models.Transfer || *txs[0].AccountID != stripeAcc.ID || *txs[0].ToAccountID != wiseAcc.ID || txs[0].Amount != 6138 {
		t.Fatalf("unexpected transfer row: %+v", txs[0])
	}
	if got := wiseAcc.BalanceOn(txs, nil); got != 6138 {
		t.Fatalf("expected Wise balance 6138, got %d", got)
	}
	if got := stripeAcc.BalanceOn(txs, nil); got != -6138 {
		t.Fatalf("expected Stripe balance -6138, got %d", got)
	}
}

func TestStripeWebhookRefundAndLockedMonth(t *testing.T) {
	client := tests.New(t, withStripe())
	_, organization, stripeAcc, _ := stripeBooks(client)
	httpclienttest.New(client).PreventStrayRequests()

	now := time.Now().UTC()

	// Refund in open month -> MoneyOut draft.
	refundPayload := mustJSON(t, map[string]any{
		"id":      "evt_re_1",
		"type":    "refund.created",
		"created": now.Unix(),
		"data": map[string]any{
			"object": map[string]any{
				"id":       "re_test_1",
				"amount":   2500,
				"currency": "usd",
				"charge":   "ch_orig_1",
				"reason":   "requested_by_customer",
				"status":   "succeeded",
				"created":  now.Unix(),
			},
		},
	})
	sig := stripeSign(refundPayload, stripeWebhookSecret, now)
	client.WithHeader("Stripe-Signature", sig).PostBody(stripeWebhookPath, "application/json", refundPayload).AssertOK()

	// Lock the month, then send a charge in that locked month -> skipped, not added.
	if err := model.Create(client.Context(), &models.LockedMonth{
		OrganizationID: organization.ID,
		Year:           now.Year(),
		Month:          int(now.Month()),
	}); err != nil {
		t.Fatal(err)
	}

	lockedCharge := mustJSON(t, map[string]any{
		"id":      "evt_ch_locked",
		"type":    "charge.succeeded",
		"created": now.Unix(),
		"data": map[string]any{
			"object": map[string]any{
				"id":       "ch_locked",
				"amount":   1000,
				"currency": "usd",
				"created":  now.Unix(),
			},
		},
	})
	sigLocked := stripeSign(lockedCharge, stripeWebhookSecret, now)
	client.WithHeader("Stripe-Signature", sigLocked).PostBody(stripeWebhookPath, "application/json", lockedCharge).AssertOK()

	txs, err := model.Related[models.Transaction](&organization, "transactions").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(txs) != 1 {
		t.Fatalf("expected only the 1 refund transaction (locked charge skipped), got %d", len(txs))
	}
	if txs[0].Type != models.MoneyOut || txs[0].Amount != 2500 || !txs[0].IsDraft || *txs[0].AccountID != stripeAcc.ID {
		t.Fatalf("unexpected refund row: %+v", txs[0])
	}
}
