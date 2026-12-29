package mobileauth

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Login struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Max(1024)),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(60)),
	)
}

type Verify struct {
	Challenge string `json:"challenge"`
}

func (f *Verify) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Challenge, rule.Required, rule.Max(128)))
}

type account struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func accountOf(user *models.User) account {
	return account{ID: user.ID, Name: user.Name, Email: user.Email}
}

func refuse(message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusUnauthorized)
}

// Store checks the password and starts a login that waits for approval on the web. A password alone never gets a
// token.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	// Attempts count before the password is checked, so many at once can't get past the limits. Each longer window
	// locks out for longer.
	byEmail := "mobile-login:" + actions.HashAPIKey(form.Email)
	emailLock, ipLock := lockout{byEmail, 5}, lockout{"mobile-login-ip:" + r.IPNetwork(), 10}
	for _, lock := range []lockout{ipLock, emailLock} {
		if err := lock.check(r); err != nil {
			return web.Fail(err)
		}
	}
	if _, err := rate.Attempt(r, "mobile-login-ip:"+r.IPNetwork(),
		rate.Per(15, 15*time.Minute), rate.PerHour(30), rate.PerDay(60)); err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, byEmail, rate.Per(8, 15*time.Minute), rate.PerHour(15), rate.PerDay(30)); err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil || !user.HasVerifiedEmail() {
		known, err := model.Query[models.User]().WhereEq("email", form.Email).Limit(1).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		var id *int64
		if len(known) > 0 {
			id = &known[0].ID
		}
		if err := actions.AuditMobile(r, id, actions.MobileLoginFailed, form.DeviceName, r.IP()); err != nil {
			return web.Fail(err)
		}

		for _, lock := range []lockout{ipLock, emailLock} {
			if err := lock.fail(r); err != nil {
				return web.Fail(err)
			}
		}

		return refuse("These credentials do not match our records.")
	}

	if err := rate.Clear(r, byEmail); err != nil {
		return web.Fail(err)
	}
	if err := emailLock.clear(r); err != nil {
		return web.Fail(err)
	}

	challenge, code, login, err := actions.StartMobileLogin(r, user, form.DeviceName, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"status": "approval_required", "challenge": challenge, "code": code, "expires_at": login.ExpiresAt,
	}).WithStatus(http.StatusAccepted)
}

// Confirm gives the token once the login was approved on the web.
func Confirm(r *web.Request) *web.Response {
	if _, err := rate.Attempt(r, "mobile-verify-ip:"+r.IPNetwork(), rate.PerMinute(30), rate.PerHour(300)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Verify]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, "mobile-verify:"+actions.HashAPIKey(form.Challenge), rate.PerMinute(20)); err != nil {
		return web.Fail(err)
	}

	token, device, user, err := actions.FinishMobileLogin(r, form.Challenge, r.IP())
	if err != nil {
		return web.Fail(err)
	}
	if token == "" {
		return web.JSON(map[string]string{"status": "pending"}).WithStatus(http.StatusAccepted)
	}

	return web.Created(map[string]any{"token": token, "expires_at": device.ExpiresAt, "user": accountOf(&user)})
}

func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"user": accountOf(models.CurrentUser(r)), "device": currentDevice(r)})
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.RemoveMobileDevice(r, currentDevice(r), actions.MobileLoggedOut, r.IP()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
