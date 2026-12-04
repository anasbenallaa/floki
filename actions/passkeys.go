package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const passkeyChallengeKey = "passkey_challenge"

var (
	errPasskeyRejected = errors.New("the passkey was rejected")
	errPasskeyCloned   = errors.New("its use counter went backwards, so it may have been copied")
)

// AskForPasskey returns the options that the browser needs to ask for a passkey, which VerifyPasskey then checks.
func AskForPasskey(r *web.Request) (protocol.PublicKeyCredentialRequestOptions, error) {
	relyingParty, err := services.From(r).WebAuthn()
	if err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}

	options, challenge, err := relyingParty.BeginDiscoverableLogin()
	if err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}

	r.Session().Put(passkeyChallengeKey, *challenge)

	return options.Response, nil
}

// VerifyPasskey returns the user that the passkey belongs to, or an error for the form's passkey field.
func VerifyPasskey(r *web.Request, passkey string) (*models.User, error) {
	challenge, ok := r.Session().Pull[webauthn.SessionData](passkeyChallengeKey)
	if !ok {
		return nil, InvalidPasskey("That took too long. Please try again.")
	}

	response, err := protocol.ParseCredentialRequestResponseBytes([]byte(passkey))
	if err != nil {
		return nil, rejectPasskey(r, err)
	}

	user, err := db.TransactionValue(r, func(ctx context.Context) (*models.User, error) {
		return findPasskeyUser(ctx, challenge, response)
	})
	if db.IsNotFound(err) {
		return nil, InvalidPasskey("That passkey isn't linked to an account. It may have been removed.")
	}
	if errors.Is(err, errPasskeyRejected) {
		return nil, rejectPasskey(r, err)
	}

	return user, err
}

func InvalidPasskey(message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: "passkey", Messages: []string{message}}}}
}

// findPasskeyUser locks the passkey, so that two requests can't use the same counter.
func findPasskeyUser(
	ctx context.Context, challenge webauthn.SessionData, response *protocol.ParsedCredentialAssertionData,
) (*models.User, error) {
	relyingParty, err := services.From(ctx).WebAuthn()
	if err != nil {
		return nil, err
	}

	passkey, err := model.Query[models.Passkey]().
		With("user").
		WhereEq("credential_id", []byte(response.RawID)).
		LockForUpdate().
		First(ctx)
	if err != nil {
		return nil, err
	}

	user := passkey.User
	user.Passkeys = []models.Passkey{passkey}

	credential, err := relyingParty.ValidateDiscoverableLogin(func(_, _ []byte) (webauthn.User, error) {
		return user, nil
	}, challenge, response)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errPasskeyRejected, err)
	}
	if credential.Authenticator.CloneWarning {
		return nil, fmt.Errorf("%w: %w", errPasskeyRejected, errPasskeyCloned)
	}

	err = model.Update(ctx, &passkey, db.Values{"credential": *credential, "last_used_at": date.Now(ctx)})

	return user, err
}

func rejectPasskey(ctx context.Context, err error) error {
	details := ""
	if rejected, ok := errors.AsType[*protocol.Error](err); ok {
		details = rejected.DevInfo
	}

	slog.WarnContext(ctx, "A passkey was rejected.", "error", err, "details", details)

	return InvalidPasskey("We couldn't verify that passkey. Please try again.")
}
