package dashboard

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Dashboard"})

	return inertia.Render("Dashboard")
}
