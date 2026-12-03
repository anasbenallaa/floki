package services

import (
	"fmt"
	"net/url"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/config"
)

func newWebAuthn(app config.App) (*webauthn.WebAuthn, error) {
	appURL, err := url.Parse(app.URL)
	if err != nil {
		return nil, fmt.Errorf("passkeys need a valid APP_URL: %w", err)
	}

	relyingParty, err := webauthn.New(&webauthn.Config{
		RPID:          appURL.Hostname(),
		RPDisplayName: app.Name,
		RPOrigins:     []string{appURL.Scheme + "://" + appURL.Host},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			RequireResidentKey: protocol.ResidentKeyRequired(),
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			UserVerification:   protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{
			Registration: webauthn.TimeoutConfig{Enforce: true, Timeout: 5 * time.Minute},
		},
		// Nothing reads extension results, and some password managers send ones we didn't ask for.
		ExtensionsUnsolicitedOutputPolicy: protocol.UnsolicitedOutputPolicyIgnore,
	})
	if err != nil {
		return nil, fmt.Errorf("passkeys can't use APP_URL %q: %w", app.URL, err)
	}

	return relyingParty, nil
}
