package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/alerts"
	"app/handlers/clients"
	"app/handlers/dashboard"
	"app/handlers/expenses"
	"app/handlers/incomes"
	"app/handlers/invoices"
	"app/handlers/mobileauth"
	"app/handlers/mobiledevices"
	"app/handlers/personalexpenses"
	"app/handlers/searchresults"
)

// mobile is the API of the iOS app.
func mobile(route *routing.Router) {
	route.Prefix("/v1").Limits(web.Limits{Body: 64 << 10}).Group(func(route *routing.Router) {
		route.Post("/login", mobileauth.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("mobile-login"))
		route.Post("/login/verify", mobileauth.Confirm)

		route.Middleware(mobileauth.Authenticate{}).Group(func(route *routing.Router) {
			route.Post("/logout", mobileauth.Destroy)
			route.Get("/me", mobileauth.Show)
			route.Get("/home", dashboard.MobileShow)
			route.Get("/income/{organization}/{year}", incomes.MobileShow)
			route.Get("/invoices", invoices.MobileIndex)
			route.Get("/invoices/{invoice}", invoices.MobileShow)
			route.Get("/expenses/personal", personalexpenses.MobileIndex)
			route.Post("/expenses/personal", personalexpenses.MobileStore)
			route.Put("/expenses/personal/{expense}", personalexpenses.MobileUpdate)
			route.Patch("/expenses/personal/{expense}", personalexpenses.MobileUpdate)
			route.Delete("/expenses/personal/{expense}", personalexpenses.MobileDestroy)
			route.Get("/expenses/{organization}/{year}", expenses.MobileShow)
			route.Post("/expenses/{organization}/{year}", expenses.MobileStore)
			route.Get("/clients", clients.MobileIndex)
			route.Post("/clients", clients.MobileStore)
			route.Get("/clients/{client}", clients.MobileShow)
			route.Put("/clients/{client}", clients.MobileUpdate)
			route.Get("/alerts", alerts.MobileIndex)
			route.Post("/alerts/read", alerts.MobileReadAll)
			route.Patch("/alerts/{alert}", alerts.MobileUpdate)
			route.Get("/search", searchresults.MobileIndex)
			mobilePages(route)
		})
	})
}

func mobileSettings(route *routing.Router) {
	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}, middleware.CacheHeaders{NoStore: true}).
		Group(func(route *routing.Router) {
			route.Get("/settings/devices", mobiledevices.Index).Name("mobile-devices.index")
			route.Delete("/settings/devices/{device}", mobiledevices.Destroy)
			route.Put("/settings/devices/requests/{login}", mobiledevices.Update).
				Middleware(middleware.ThrottlePerMinute(6).WithBucket("mobile-approval"))
			route.Delete("/settings/devices/requests/{login}", mobiledevices.Deny)
		})
}
