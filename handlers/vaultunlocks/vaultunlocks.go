package vaultunlocks

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const (
	sessionKey = "vault_unlocked_at"
	duration   = 15 * time.Minute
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
	unlockedAt, ok := r.Session().Value[time.Time](sessionKey)

	return ok && date.Now(r).Sub(unlockedAt) < duration
}
