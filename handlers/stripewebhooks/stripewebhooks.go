package stripewebhooks

import (
	"errors"
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/stripe"
)

// maxWebhookBody caps a Stripe webhook payload at 1 MB.
const maxWebhookBody = 1 << 20

// Store verifies a Stripe webhook request and records any payment, payout, or refund in the LLC ledger.
func Store(r *web.Request) *web.Response {
	if !services.From(r).Stripe.IsConnected() {
		return web.JSON(map[string]string{"error": "Stripe webhook is not configured."}).WithStatus(http.StatusServiceUnavailable)
	}

	payload, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody+1))
	if err != nil {
		return web.JSON(map[string]string{"error": "Could not read request body."}).WithStatus(http.StatusBadRequest)
	}
	if len(payload) > maxWebhookBody {
		return web.JSON(map[string]string{"error": "Payload too large."}).WithStatus(http.StatusRequestEntityTooLarge)
	}

	_, err = actions.HandleStripeWebhook(r, payload, r.Header.Get("Stripe-Signature"))
	if err != nil {
		switch {
		case errors.Is(err, stripe.ErrWebhookNotConfigured):
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusServiceUnavailable)
		case errors.Is(err, stripe.ErrSignatureMissing),
			errors.Is(err, stripe.ErrSignatureInvalid),
			errors.Is(err, stripe.ErrSignatureExpired):
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusBadRequest)
		default:
			return web.JSON(map[string]string{"error": "Webhook processing failed."}).WithStatus(http.StatusInternalServerError)
		}
	}

	return web.JSON(map[string]bool{"ok": true})
}
