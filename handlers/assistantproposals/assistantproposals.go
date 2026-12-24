package assistantproposals

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/assistant"
)

// Destroy cancels a proposal, which adds nothing.
func Destroy(r *web.Request) *web.Response {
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

	proposal, err := assistant.Cancel(r, found)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(proposal)
}
