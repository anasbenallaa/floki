// Package mobileauth lets phones into the API with a token of their own.
package mobileauth

import (
	"context"
	"net/http"
	"path"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func isMobile(r *web.Request) bool {
	clean := path.Clean("/" + r.URL.Path)

	return clean == "/api/v1" || strings.HasPrefix(clean, "/api/v1/")
}

// Transport guards every request under /api/v1, even those without a route: HTTPS only outside development, no
// cookies in or out, and nothing kept in a cache.
type Transport struct {
	RequireHTTPS bool
}

func (m Transport) Handle(r *web.Request, next web.Next) *web.Response {
	if !isMobile(r) {
		return next(r)
	}

	r.Header.Del("Cookie")

	var res *web.Response
	if m.RequireHTTPS && !r.IsSecure() {
		res = web.JSON(map[string]string{"message": "HTTPS is required."}).WithStatus(http.StatusForbidden)
	} else {
		res = next(r)
	}

	res.Header.Del("Set-Cookie")
	for name := range res.Header {
		if strings.HasPrefix(http.CanonicalHeaderKey(name), "Access-Control-") {
			delete(res.Header, name)
		}
	}
	res.Header.Set("Cache-Control", "no-store")
	res.Header.Set("X-Content-Type-Options", "nosniff")
	res.Header.Set("X-Frame-Options", "DENY")
	res.Header.Set("Referrer-Policy", "no-referrer")
	res.Header.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	if m.RequireHTTPS {
		res.Header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	return res
}

// CORS leaves the other API routes as they were. Browsers get no access to the mobile API.
type CORS struct{}

func (CORS) Handle(r *web.Request, next web.Next) *web.Response {
	if isMobile(r) {
		return next(r)
	}

	return middleware.HandleCORS{}.Handle(r, next)
}

type deviceKey struct{}

// Authenticate lets in only the holder of a valid token, and limits how often each token is used.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	guesses, limit := "mobile-guess:"+r.IPNetwork(), rate.Per(30, 10*time.Minute)
	if _, err := rate.Check(r, guesses, limit); err != nil {
		return web.Fail(err)
	}

	device, user, err := actions.FindMobileDevice(r, r.BearerToken(), r.IP())
	if err != nil {
		return web.Fail(err)
	}
	if device == nil {
		if err := rate.Hit(r, guesses, limit); err != nil {
			return web.Fail(err)
		}

		return web.JSON(map[string]string{"message": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)
	}

	if _, err := rate.Attempt(r, "mobile-token:"+device.Hash, rate.PerMinute(120), rate.PerHour(3000)); err != nil {
		return web.Fail(err)
	}

	r = r.WithContext(context.WithValue(r.Context(), deviceKey{}, device))

	return auth.Via(func(*web.Request) (*models.User, error) { return user, nil }).Handle(r, next)
}

func currentDevice(r *web.Request) *models.MobileDevice {
	device, _ := r.Value(deviceKey{}).(*models.MobileDevice)

	return device
}
