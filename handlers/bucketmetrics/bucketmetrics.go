package bucketmetrics

import (
	"net/url"

	"go.laravel.com/web"

	"app/handlers/buckets"
)

type ShowMetrics struct {
	Period string `json:"period"`
}

// Show sends the address that the metrics of a bucket had to the bucket, which shows them above its files.
func Show(r *web.Request) *web.Response {
	storage, bucket, err := buckets.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[ShowMetrics]()
	if err != nil {
		return web.Fail(err)
	}

	link := buckets.URL(storage.Ref, bucket, "")
	if query.Period != "" {
		link += "?" + url.Values{"period": {query.Period}}.Encode()
	}

	return web.Redirect(link)
}
