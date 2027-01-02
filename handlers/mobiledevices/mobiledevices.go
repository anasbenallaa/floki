// Package mobiledevices has the settings page where phones are approved and revoked.
package mobiledevices

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Approve struct {
	Code string `json:"code"`
}

func (f *Approve) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Regex(`^[0-9]{6}$`)))
}

type listed struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	IP       string `json:"ip"`
	Added    string `json:"added"`
	LastUsed string `json:"last_used"`
}

type activity struct {
	ID        int64     `json:"id"`
	Event     string    `json:"event"`
	Device    *string   `json:"device"`
	IP        string    `json:"ip"`
	When      string    `json:"when"`
	CreatedAt time.Time `json:"created_at"`
}

var events = map[string]string{
	actions.MobileLoginFailed:     "Failed sign-in",
	actions.MobileLoginRequested:  "Sign-in requested",
	actions.MobileLoginApproved:   "Sign-in approved",
	actions.MobileLoginDenied:     "Sign-in denied",
	actions.MobileCodeFailed:      "Wrong approval code",
	actions.MobileDeviceAdded:     "Device added",
	actions.MobileDeviceRevoked:   "Device revoked",
	actions.MobileLoggedOut:       "Signed out",
	actions.MobileElevated:        "Vault unlocked",
	actions.MobileElevationFailed: "Wrong password to unlock",
	actions.MobileElevationEnded:  "Vault locked",
	actions.MobileSecretRevealed:  "Secret revealed",
	actions.MobileKeyCreated:      "API key created",
	actions.MobilePasswordChanged: "Password changed",
}

func Index(r *web.Request) *web.Response {
	id, now := models.CurrentUser(r).ID, date.Now(r)

	devices, err := model.Query[models.MobileDevice]().WhereEq("user_id", id).WhereGt("expires_at", now).
		OrderByDesc("last_used_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	logins, err := model.Query[models.MobileLogin]().WhereEq("user_id", id).WhereGt("expires_at", now).
		WhereNull("approved_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	audits, err := model.Query[models.MobileAudit]().WhereEq("user_id", id).OrderByDesc("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	shown, waiting, history := []listed{}, []listed{}, []activity{}
	for _, d := range devices {
		shown = append(shown, listed{d.ID, d.Name, d.IP, date.ForHumans(r, d.CreatedAt), date.ForHumans(r, d.LastUsedAt)})
	}
	for _, l := range logins {
		waiting = append(waiting, listed{ID: l.ID, Name: l.Name, IP: l.IP, Added: date.ForHumans(r, l.CreatedAt)})
	}
	for _, a := range audits {
		history = append(history, activity{ID: a.ID, Event: events[a.Event], Device: a.Device, IP: a.IP, When: date.ForHumans(r, a.CreatedAt), CreatedAt: a.CreatedAt})
	}

	head.Merge(r, head.Head{Title: "Mobile devices"})

	return inertia.Render("settings/MobileDevices", inertia.Props{"devices": shown, "waiting": waiting, "history": history})
}

func Update(r *web.Request) *web.Response {
	login, err := findLogin(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Approve]()
	if err != nil {
		return web.Fail(err)
	}

	approved, err := actions.ApproveMobileLogin(r, &login, form.Code, r.IP())
	if err != nil {
		return web.Fail(err)
	}
	if !approved {
		return web.Invalid("code", "This code doesn't match, or the request expired.")
	}

	inertia.Flash(r, "toast", "Device approved")

	return web.RedirectRoute("mobile-devices.index")
}

func Deny(r *web.Request) *web.Response {
	login, err := findLogin(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &login); err != nil {
		return web.Fail(err)
	}
	if err := actions.AuditMobile(r, &login.UserID, actions.MobileLoginDenied, login.Name, r.IP()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sign-in denied")

	return web.RedirectRoute("mobile-devices.index")
}

func Destroy(r *web.Request) *web.Response {
	device, err := model.Query[models.MobileDevice]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "device")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RemoveMobileDevice(r, &device, actions.MobileDeviceRevoked, r.IP()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Device revoked")

	return web.RedirectRoute("mobile-devices.index")
}

func findLogin(r *web.Request) (models.MobileLogin, error) {
	return model.Query[models.MobileLogin]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "login")
}
