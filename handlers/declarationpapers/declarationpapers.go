package declarationpapers

import (
	"fmt"
	"mime"
	"net/http"
	"path"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show opens the declaration that was filed for a quarter, or the notice that it was paid.
func Show(r *web.Request) *web.Response {
	year, err := r.PathInt("year")
	if err != nil {
		return web.Fail(err)
	}

	quarter, err := r.PathInt("quarter")
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	declaration, err := model.Related[models.Declaration](&organization, "declarations").
		WhereEq("year", year).
		WhereEq("quarter", quarter).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	var stored *string
	var paper string

	switch r.PathValue("paper") {
	case "proof":
		stored, paper = declaration.ProofPath, "declaration"
	case "payment-notice":
		stored, paper = declaration.PaymentNoticePath, "payment notice"
	}

	if stored == nil {
		return web.Abort(http.StatusNotFound)
	}

	// The stored name is random, and browsers save and title the file with this one...
	name := fmt.Sprintf("Q%d %d %s%s", quarter, year, paper, path.Ext(*stored))
	response := web.DiskFile(storage.From(r), *stored)
	response.Header.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": name}))

	return response
}
