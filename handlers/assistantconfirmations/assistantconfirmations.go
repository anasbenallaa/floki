package assistantconfirmations

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/assistant"
)

// Store saves what the user confirmed.
func Store(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("proposal"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	found, ok, err := assistant.Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	proposal, err := assistant.Confirm(r, found)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(proposal)
}
