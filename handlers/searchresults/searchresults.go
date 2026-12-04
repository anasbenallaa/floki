package searchresults

import (
	"go.laravel.com/web"

	"app/search"
)

type Search struct {
	Q string `json:"q"`
}

// Index returns every group, so the search can also offer the ones without results as a filter.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}

	groups := make([]search.Group, len(sources))
	for i, find := range sources {
		if groups[i], err = find(r, params.Q); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(groups)
}
