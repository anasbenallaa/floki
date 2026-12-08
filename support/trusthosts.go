package support

import (
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// TrustHostsExceptWebhooks is TrustHosts, except for the routes that other services of the server call by their
// container name. Wasla posts to http://<floki-container>:8000/webhooks/wasla, and that Host is never APP_URL's, so
// the default TrustHosts answered it with a 400 and Floki never took an event. A webhook has no use for the Host
// (Floki builds no URL from it) and proves who it is with its signature.
type TrustHostsExceptWebhooks struct {
	middleware.TrustHosts
	// Paths are the request paths that skip the host check.
	Paths []string
}

func (m TrustHostsExceptWebhooks) Handle(r *web.Request, next web.Next) *web.Response {
	for _, path := range m.Paths {
		if r.URL.Path == path {
			return next(r)
		}
	}

	return m.TrustHosts.Handle(r, next)
}
