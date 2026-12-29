package mobileauth

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Elevate struct {
	Password string `json:"password"`
}

func (f *Elevate) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, rule.Max(1024)))
}

func Device(r *web.Request) *models.MobileDevice { return currentDevice(r) }

func elevationLock(r *web.Request) lockout {
	// Per user, so that another device of the same account doesn't buy more guesses.
	return lockout{fmt.Sprintf("mobile-elevation:%d", currentDevice(r).UserID), 5}
}

func elevationOf(r *web.Request) map[string]any {
	device := currentDevice(r)
	if !actions.IsMobileElevated(r, device) {
		return map[string]any{"elevated": false, "expires_at": nil, "methods": []string{"password"}}
	}

	return map[string]any{"elevated": true, "expires_at": device.ElevatedUntil, "methods": []string{"password"}}
}

func ElevationStatus(r *web.Request) *web.Response { return web.JSON(elevationOf(r)) }

func elevationFailed(r *web.Request) error {
	if err := actions.AuditMobileDevice(r, currentDevice(r), actions.MobileElevationFailed, "", r.IP()); err != nil {
		return err
	}

	return elevationLock(r).fail(r)
}

func checkElevationLimits(r *web.Request) error {
	lock := elevationLock(r)
	if err := lock.check(r); err != nil {
		return err
	}
	_, err := rate.Attempt(r, lock.key, rate.Per(10, 15*time.Minute), rate.PerDay(40))

	return err
}

// ElevateDevice confirms the account password again and opens the vault and the buckets to this device only.
func ElevateDevice(r *web.Request) *web.Response {
	if err := checkElevationLimits(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Elevate]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if !hash.Check(form.Password, user.AuthPassword()) {
		if err := elevationFailed(r); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("password", "The password is incorrect.")
	}
	if err := elevationLock(r).clear(r); err != nil {
		return web.Fail(err)
	}
	if err := actions.ElevateMobileDevice(r, currentDevice(r), r.IP()); err != nil {
		return web.Fail(err)
	}

	return web.JSON(elevationOf(r))
}

func EndElevation(r *web.Request) *web.Response {
	if err := actions.EndMobileElevation(r, currentDevice(r), r.IP()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Elevated refuses requests of a device whose user didn't confirm the password lately.
type Elevated struct{}

func (Elevated) Handle(r *web.Request, next web.Next) *web.Response {
	if !actions.IsMobileElevated(r, currentDevice(r)) {
		return web.JSON(map[string]string{
			"message": "Confirm your password to continue.", "code": "elevation_required",
		}).WithStatus(http.StatusLocked)
	}

	return next(r)
}

// PasswordCheck puts other forms that ask for the account password under the same lockout as elevation.
type PasswordCheck struct{ Field string }

func (m PasswordCheck) Handle(r *web.Request, next web.Next) *web.Response {
	if err := elevationLock(r).check(r); err != nil {
		return web.Fail(err)
	}
	if !r.IsJSON() {
		return web.Abort(http.StatusUnsupportedMediaType)
	}
	body, err := r.JSON[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	given, _ := body[m.Field].(string)
	if given == "" {
		return next(r)
	}
	if err := checkElevationLimits(r); err != nil {
		return web.Fail(err)
	}
	if !hash.Check(given, models.CurrentUser(r).AuthPassword()) {
		if err := elevationFailed(r); err != nil {
			return web.Fail(err)
		}
	}

	return next(r)
}

// WithSessionGuard runs a handler that needs the session guard, like changing the password, inside the throwaway
// session of this request. Changing the password ends every token, this one too.
func WithSessionGuard(handler web.Handler) web.Handler {
	return func(r *web.Request) *web.Response {
		user, device := models.CurrentUser(r), currentDevice(r)
		inner := web.Handler(func(r *web.Request) *web.Response {
			if err := auth.Login(r, user, false); err != nil {
				return web.Fail(err)
			}

			return handler(r)
		}).Through(auth.Session[models.User]{})

		res := inner.Respond(r)
		if res.Status < 400 {
			if err := actions.AuditMobileDevice(r, device, actions.MobilePasswordChanged, "", r.IP()); err != nil {
				r.Report(err)
			}
			if _, err := model.Query[models.MobileDevice]().WhereEq("user_id", device.UserID).Delete(r); err != nil {
				r.Report(err)
			}
		}

		return res
	}
}
