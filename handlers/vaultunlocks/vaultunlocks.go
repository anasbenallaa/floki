package vaultunlocks

import (
	"maps"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const (
	sessionKey             = "vault_unlocked_at"
	duration               = 15 * time.Minute
	TerminalUnlockDuration = 10 * time.Minute
)

type UnlockVault struct {
	Password string `json:"password"`
}

func (f *UnlockVault) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[UnlockVault](); err != nil {
		return web.Fail(err)
	}

	Unlock(r)

	return web.Back()
}

func Unlock(r *web.Request) {
	r.Session().Put(sessionKey, date.Now(r))
}

// IsUnlocked reports whether the user confirmed who they are recently enough to see what's in the vault.
func IsUnlocked(r *web.Request) bool {
	return IsUnlockedWithin(r, duration)
}

// IsUnlockedWithin reports whether the user confirmed who they are within the given window.
func IsUnlockedWithin(r *web.Request, window time.Duration) bool {
	unlockedAt, ok := r.Session().Value[time.Time](sessionKey)

	return ok && date.Now(r).Sub(unlockedAt) < window
}

// Locked asks to unlock the vault before it shows what's in it, with the props that the page's sidebar needs.
func Locked(r *web.Request, heading string, sidebar ...inertia.Props) *web.Response {
	hasPasskey, err := model.Related[models.Passkey](models.CurrentUser(r), "passkeys").Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"heading": heading, "hasPasskey": hasPasskey}
	for _, more := range sidebar {
		maps.Copy(props, more)
	}

	return inertia.Render("vault/Locked", props)
}
