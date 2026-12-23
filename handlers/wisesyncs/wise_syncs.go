// Package wisesyncs reads the statements of Wise when the user asks for it.
package wisesyncs

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	organization, err := actions.FindOrganization(r, models.LLC)
	if err != nil {
		return web.Fail(err)
	}

	report, err := actions.SyncWise(r, organization)
	switch {
	case err != nil:
		// The card of the ledger says what went wrong.
		inertia.Flash(r, "toast", "Wise sync failed")
	case report.Added == 0:
		inertia.Flash(r, "toast", "Wise has nothing new")
	default:
		inertia.Flash(r, "toast", fmt.Sprintf("%d %s added from Wise", report.Added, str.Plural("transaction", report.Added)))
	}

	return web.Back()
}
