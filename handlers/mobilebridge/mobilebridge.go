// Package mobilebridge serves the handlers of the web app to the iOS app as JSON, so both show the same numbers and
// apply the same rules.
package mobilebridge

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/mobileauth"
	"app/handlers/vaultunlocks"
	"app/models"
)

type page struct {
	Component     string                     `json:"component"`
	Props         map[string]json.RawMessage `json:"props"`
	DeferredProps map[string][]string        `json:"deferredProps"`
	ScrollProps   map[string]struct {
		PageName string `json:"pageName"`
		NextPage any    `json:"nextPage"`
	} `json:"scrollProps"`
}

// Options adjust how one handler is served.
type Options struct {
	// Skip names deferred props that aren't loaded.
	Skip []string
	// Shape changes the props before they leave.
	Shape func(r *web.Request, props map[string]any) (any, error)
	// Secret is the flash key of a key that's shown once.
	Secret string
}

var pages = inertia.Middleware{Version: func(*web.Request) string { return "mobile" }}

// Page serves a handler of the web app.
func Page(handler web.Handler) web.Handler { return With(handler, Options{}) }

func With(handler web.Handler, options Options) web.Handler {
	return func(r *web.Request) *web.Response {
		for name := range r.Header {
			if strings.HasPrefix(http.CanonicalHeaderKey(name), "X-Inertia") {
				delete(r.Header, name)
			}
		}
		r.Header.Del("Referer")
		r.Header.Set("Accept", "application/json")
		r.Header.Set("X-Inertia", "true")
		r.Header.Set("X-Inertia-Version", "mobile")

		// The session lives for this request only and is never stored.
		r.SetSession(session.New("", nil))
		device := mobileauth.Device(r)
		if actions.IsMobileElevated(r, device) {
			vaultunlocks.Unlock(r)
		}
		defer r.SetSession(nil)

		run := handler.Through(pages)
		res := run.Respond(r)
		if res.Status >= 400 {
			return res
		}

		if res.Header.Get("X-Inertia") != "" {
			return render(r, run, res, options)
		}
		if res.Status >= 300 {
			return done(r, res, options)
		}
		if strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") && r.Method != http.MethodGet {
			return web.JSON(map[string]any{"ok": true, "data": json.RawMessage(res.Body)}).WithStatus(res.Status)
		}

		return res
	}
}

func render(r *web.Request, run web.Handler, res *web.Response, options Options) *web.Response {
	var first page
	if err := json.Unmarshal(res.Body, &first); err != nil {
		return web.Fail(err)
	}
	if first.Component == "vault/Locked" {
		return web.JSON(map[string]string{
			"message": "Confirm your password to continue.", "code": "elevation_required",
		}).WithStatus(http.StatusLocked)
	}

	var later []string
	for _, names := range first.DeferredProps {
		for _, name := range names {
			if !contains(options.Skip, name) {
				later = append(later, name)
			}
		}
	}
	if len(later) > 0 {
		r.Header.Set("X-Inertia-Partial-Component", first.Component)
		r.Header.Set("X-Inertia-Partial-Data", strings.Join(later, ","))
		more := run.Respond(r)
		if more.Status >= 400 {
			return more
		}
		var second page
		if err := json.Unmarshal(more.Body, &second); err != nil {
			return web.Fail(err)
		}
		for _, name := range later {
			if value, ok := second.Props[name]; ok {
				first.Props[name] = value
			}
		}
	}
	delete(first.Props, "errors")
	delete(first.Props, "head")

	out := map[string]any{"page": first.Component, "data": first.Props}
	if options.Shape != nil {
		props := map[string]any{}
		for name, raw := range first.Props {
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.UseNumber()
			var value any
			if err := decoder.Decode(&value); err != nil {
				return web.Fail(err)
			}
			props[name] = value
		}
		shaped, err := options.Shape(r, props)
		if err != nil {
			return web.Fail(err)
		}
		out["data"] = shaped
	}
	for _, scroll := range first.ScrollProps {
		if scroll.NextPage != nil {
			out["next"] = map[string]any{"param": scroll.PageName, "value": scroll.NextPage}
		}
	}

	return web.JSON(out)
}

func contains(list []string, name string) bool {
	for _, item := range list {
		if item == name {
			return true
		}
	}

	return false
}

func done(r *web.Request, res *web.Response, options Options) *web.Response {
	flashed, _ := r.Session().Value[map[string]string]("inertia.flash_data")
	read := func(key string) string {
		var value string
		_ = json.Unmarshal([]byte(flashed[key]), &value)

		return value
	}

	out := map[string]any{"ok": true, "message": read("toast")}
	if location, err := url.Parse(res.Header.Get("Location")); err == nil && location.Path != "" && location.Path != "/" {
		out["location"] = location.RequestURI()
	}
	if options.Secret != "" {
		if secret := read(options.Secret); secret != "" {
			if err := actions.AuditMobileDevice(r, mobileauth.Device(r), actions.MobileKeyCreated, options.Secret, r.IP()); err != nil {
				return web.Fail(err)
			}
			out["secret"] = secret
		}
	}

	return web.JSON(out)
}

// Profile adds the user, whom the web app gets from its shared props.
func Profile(r *web.Request, props map[string]any) (any, error) {
	props["user"] = models.CurrentUser(r)

	return props, nil
}

// Vault describes the secrets of one kind of vault entry.
type Vault struct {
	Prop    string
	Secrets []string
	What    string
}

func (v Vault) entry(props map[string]any) map[string]any {
	entry, _ := props[v.Prop].(map[string]any)

	return entry
}

// Metadata leaves out every secret and only says which ones are set.
func (v Vault) Metadata(handler web.Handler) web.Handler {
	return With(handler, Options{Shape: func(_ *web.Request, props map[string]any) (any, error) {
		entry := v.entry(props)
		stored := []string{}
		for _, name := range v.Secrets {
			if value, _ := entry[name].(string); value != "" {
				stored = append(stored, name)
			}
			delete(entry, name)
		}
		if entry != nil {
			entry["secrets"] = stored
		}

		return props, nil
	}})
}

// Reveal returns one secret, or all of them, and records that it did.
func (v Vault) Reveal(handler web.Handler) web.Handler {
	return With(handler, Options{Shape: func(r *web.Request, props map[string]any) (any, error) {
		body, _ := r.JSON[map[string]any]()
		field, _ := body["field"].(string)
		if field != "" && !contains(v.Secrets, field) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "There's no such secret.")
		}
		entry := v.entry(props)
		id, _ := entry["id"].(json.Number)
		if err := actions.AuditMobileDevice(r, mobileauth.Device(r), actions.MobileSecretRevealed, v.What+" #"+id.String(), r.IP()); err != nil {
			return nil, err
		}

		secrets := map[string]any{}
		for _, name := range v.Secrets {
			if field == "" || field == name {
				secrets[name] = entry[name]
			}
		}

		return map[string]any{"secrets": secrets, "hide_after": 30}, nil
	}})
}

// Keep lets an edit leave a secret as null to keep the stored one, so the app needn't fetch it first.
func (v Vault) Keep(show, update web.Handler) web.Handler {
	return func(r *web.Request) *web.Response {
		if !r.IsJSON() {
			return web.Abort(http.StatusUnsupportedMediaType)
		}
		var stored map[string]any
		res := With(show, Options{Shape: func(_ *web.Request, props map[string]any) (any, error) {
			stored = v.entry(props)

			return nil, nil
		}}).Respond(r)
		if res.Status >= 400 {
			return res
		}
		r.Transform(func(key string, value any) any {
			if value == nil && contains(v.Secrets, key) {
				return stored[key]
			}

			return value
		})

		return Page(update)(r)
	}
}
