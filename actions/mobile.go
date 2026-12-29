package actions

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	MobileTokenPrefix = "fla_"
	// MobileIdle is how long a device stays signed in without being used.
	MobileIdle = 30 * 24 * time.Hour
	// MobileLifetime is when a device has to sign in again however much it was used.
	MobileLifetime = 90 * 24 * time.Hour
	// MobileApproval is how long a login waits to be approved.
	MobileApproval     = 10 * time.Minute
	mobileCodeAttempts = 5
)

const (
	MobileLoginFailed    = "login_failed"
	MobileLoginRequested = "login_requested"
	MobileLoginApproved  = "login_approved"
	MobileLoginDenied    = "login_denied"
	MobileCodeFailed     = "code_failed"
	MobileDeviceAdded    = "device_added"
	MobileDeviceRevoked  = "device_revoked"
	MobileLoggedOut      = "logged_out"
)

var errMobileLoginGone = web.Errorf(http.StatusUnauthorized, "This sign-in expired or was denied. Sign in again.")

func AuditMobile(ctx context.Context, userID *int64, event, device, ip string) error {
	audit := models.MobileAudit{UserID: userID, Event: event, IP: ip}
	if device != "" {
		audit.Device = &device
	}

	return model.Create(ctx, &audit)
}

func passwordFingerprint(user *models.User) string {
	return HashAPIKey("mobile-password:" + user.Password)
}

func mobileCodeHash(challengeHash, code string) string {
	return HashAPIKey(challengeHash + ":" + code)
}

// StartMobileLogin keeps a login waiting for approval. The challenge stays secret on the device, and the code is
// what the device shows for its user to type on the web.
func StartMobileLogin(ctx context.Context, user *models.User, name, ip string) (challenge, code string, login models.MobileLogin, err error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", "", login, err
	}
	challenge, code = randomHex(32), fmt.Sprintf("%06d", n.Int64())
	hash := HashAPIKey(challenge)
	login = models.MobileLogin{
		UserID: user.ID, Name: name, Hash: hash, CodeHash: mobileCodeHash(hash, code),
		PasswordFingerprint: passwordFingerprint(user), IP: ip, ExpiresAt: date.Now(ctx).Add(MobileApproval),
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		// One login waits at a time, so nobody can pile up requests...
		if _, err := model.Query[models.MobileLogin]().WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}
		if err := model.Create(ctx, &login); err != nil {
			return err
		}
		if err := AuditMobile(ctx, &user.ID, MobileLoginRequested, name, ip); err != nil {
			return err
		}

		return model.Create(ctx, &models.Alert{
			UserID: user.ID, Category: "Security", Title: "A phone wants to sign in",
			Description: fmt.Sprintf("%q (%s) used your password. Approve it only if it's you.", name, ip),
			URL:         "/settings/devices",
		})
	})

	return challenge, code, login, err
}

// ApproveMobileLogin checks the code that the device shows. Too many wrong codes end the login.
func ApproveMobileLogin(ctx context.Context, login *models.MobileLogin, code, ip string) (bool, error) {
	if !date.Now(ctx).Before(login.ExpiresAt) || login.ApprovedAt != nil {
		return false, nil
	}

	if subtle.ConstantTimeCompare([]byte(mobileCodeHash(login.Hash, code)), []byte(login.CodeHash)) != 1 {
		if err := AuditMobile(ctx, &login.UserID, MobileCodeFailed, login.Name, ip); err != nil {
			return false, err
		}
		if login.Attempts+1 >= mobileCodeAttempts {
			return false, model.Delete(ctx, login)
		}

		return false, model.Increment(ctx, login, "attempts", 1)
	}

	if err := model.Update(ctx, login, db.Values{"approved_at": date.Now(ctx)}); err != nil {
		return false, err
	}

	return true, AuditMobile(ctx, &login.UserID, MobileLoginApproved, login.Name, ip)
}

// FinishMobileLogin trades an approved login for a token, once. The token is empty while the login still waits.
func FinishMobileLogin(ctx context.Context, challenge, ip string) (token string, device models.MobileDevice, user models.User, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		logins, err := model.Query[models.MobileLogin]().WhereEq("hash", HashAPIKey(challenge)).
			WhereGt("expires_at", date.Now(ctx)).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(logins) == 0 {
			return errMobileLoginGone
		}
		login := logins[0]
		if login.ApprovedAt == nil {
			return nil
		}

		if user, err = model.Find[models.User](ctx, login.UserID); err != nil {
			return err
		}
		if !user.HasVerifiedEmail() || login.PasswordFingerprint != passwordFingerprint(&user) {
			return errMobileLoginGone
		}
		if err := model.Delete(ctx, &login); err != nil {
			return err
		}

		now := date.Now(ctx)
		token = MobileTokenPrefix + randomHex(32)
		device = models.MobileDevice{
			UserID: user.ID, Name: login.Name, Hash: HashAPIKey(token), PasswordFingerprint: login.PasswordFingerprint,
			IP: ip, LastUsedAt: now, ExpiresAt: now.Add(MobileIdle),
		}
		if err := model.Create(ctx, &device); err != nil {
			return err
		}
		if err := AuditMobile(ctx, &user.ID, MobileDeviceAdded, device.Name, ip); err != nil {
			return err
		}

		return model.Create(ctx, &models.Alert{
			UserID: user.ID, Category: "Security", Title: "New phone signed in",
			Description: fmt.Sprintf("%q (%s) can now open your books. If this wasn't you, revoke it.", device.Name, ip),
			URL:         "/settings/devices",
		})
	})
	if err != nil {
		return "", models.MobileDevice{}, models.User{}, err
	}

	return token, device, user, nil
}

// FindMobileDevice returns the device and user of a valid token, or nil, and keeps the device signed in.
func FindMobileDevice(ctx context.Context, token, ip string) (*models.MobileDevice, *models.User, error) {
	if !strings.HasPrefix(token, MobileTokenPrefix) || len(token) != len(MobileTokenPrefix)+64 {
		return nil, nil, nil
	}

	now := date.Now(ctx)
	devices, err := model.Query[models.MobileDevice]().WhereEq("hash", HashAPIKey(token)).
		WhereGt("expires_at", now).Limit(1).Get(ctx)
	if err != nil || len(devices) == 0 {
		return nil, nil, err
	}
	device := devices[0]

	user, err := model.Find[models.User](ctx, device.UserID)
	if err != nil {
		return nil, nil, err
	}
	if device.PasswordFingerprint != passwordFingerprint(&user) {
		return nil, nil, model.Delete(ctx, &device)
	}
	if !user.HasVerifiedEmail() {
		return nil, nil, nil
	}

	if now.Sub(device.LastUsedAt) >= time.Minute || device.IP != ip {
		expires := now.Add(MobileIdle)
		if last := device.CreatedAt.Add(MobileLifetime); expires.After(last) {
			expires = last
		}
		if err := model.Update(ctx, &device, db.Values{"last_used_at": now, "expires_at": expires, "ip": ip}); err != nil {
			return nil, nil, err
		}
	}

	return &device, &user, nil
}

func RemoveMobileDevice(ctx context.Context, device *models.MobileDevice, event, ip string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, device); err != nil {
			return err
		}

		return AuditMobile(ctx, &device.UserID, event, device.Name, ip)
	})
}
