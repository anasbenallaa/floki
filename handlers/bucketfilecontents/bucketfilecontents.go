package bucketfilecontents

import (
	"errors"
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/handlers/bucketfiles"
	"app/handlers/buckets"
	"app/handlers/vaultunlocks"
	"app/s3"
)

// Show sends what a file holds through the app, for previews that read it in the page, as the storage's own links
// can't be read from another site.
func Show(r *web.Request) *web.Response {
	key, bucket, query, err := bucketfiles.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return web.Abortf(http.StatusLocked, "Unlock the vault to preview this file.")
	}

	client, err := key.Client()
	if err != nil {
		return web.Fail(err)
	}

	res, err := client.Open(r, bucket, query.Path)
	if refused := (*s3.Error)(nil); errors.As(err, &refused) && refused.Status == http.StatusNotFound {
		return web.Abortf(http.StatusNotFound, "The file isn't in the bucket anymore.")
	} else if problem, isProblem := buckets.Problem(err); isProblem {
		return web.Abortf(http.StatusBadGateway, "%s", problem)
	} else if err != nil {
		return web.Fail(err)
	}

	// Whatever is in a bucket is only ever bytes here, never a page that runs on this site...
	contents := web.Stream(func(w io.Writer) error {
		defer res.Body.Close()
		_, err := io.Copy(w, res.Body)

		return err
	}).
		WithHeader("Content-Type", "application/octet-stream").
		WithHeader("Content-Disposition", "attachment").
		WithHeader("X-Content-Type-Options", "nosniff")
	// The preview shows how much of a large file has come...
	if size := res.Header.Get("Content-Length"); size != "" {
		contents.WithHeader("Content-Length", size)
	}

	return contents
}
