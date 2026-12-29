package buckets

import (
	"context"

	"go.laravel.com/web"

	"app/models"
)

func MobileIndex(r *web.Request) *web.Response {
	listed, err := listBuckets(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"page": "buckets/Index", "data": map[string]any{"buckets": listed}})
}

func MobileMetrics(r *web.Request) *web.Response {
	storage, bucket, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	name := r.URL.Query().Get("period")
	shown, ok := periods[name]
	if !ok {
		name, shown = defaultPeriod, periods[defaultPeriod]
	}

	var metrics any
	if storage.Metrics != nil {
		var ctx context.Context = r
		if metrics, err = readMetrics(ctx, storage.Metrics, bucket, shown); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{"page": "buckets/Metrics", "data": map[string]any{
		"storage": storage, "bucket": bucket, "period": name, "metrics": metrics,
	}})
}
