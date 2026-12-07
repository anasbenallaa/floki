package bucketfolders

import (
	"net/http"
	"path"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/buckets"
	"app/handlers/vaultunlocks"
)

type NewFolder struct {
	// Folder is where the new folder goes.
	Folder string `json:"folder"`
	Name   string `json:"name"`
}

func (f *NewFolder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required,
			rule.Max(255),
			rule.Message(rule.NotRegex("/"), "A folder's name can't have a slash."),
			rule.Message(rule.NotIn(".", ".."), "Choose another name."),
		),
	)
}

type FindFolder struct {
	Path string `json:"path"`
}

func Store(r *web.Request) *web.Response {
	key, bucket, err := buckets.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewFolder]()
	if err != nil {
		return web.Fail(err)
	}

	parent := buckets.Clean(form.Folder)
	if !vaultunlocks.IsUnlocked(r) {
		return buckets.StayLocked(r, key, bucket, parent)
	}

	client, err := key.Client()
	if err != nil {
		return web.Fail(err)
	}

	folder := path.Join(parent, form.Name)
	err = client.MakeFolder(r, bucket, folder)
	if problem, isProblem := buckets.Problem(err); isProblem {
		inertia.Flash(r, "toast", "The folder wasn't made: "+problem)

		return web.Redirect(buckets.URL(key.ID, bucket, parent))
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Folder made")

	return web.Redirect(buckets.URL(key.ID, bucket, folder))
}

func Destroy(r *web.Request) *web.Response {
	key, bucket, err := buckets.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[FindFolder]()
	if err != nil {
		return web.Fail(err)
	}
	folder := buckets.Clean(query.Path)
	if folder == "" {
		return web.Fail(web.Errorf(http.StatusNotFound, "no folder was asked for in the bucket %q", bucket))
	}

	parent := buckets.Parent(folder)
	if !vaultunlocks.IsUnlocked(r) {
		return buckets.StayLocked(r, key, bucket, folder)
	}

	client, err := key.Client()
	if err != nil {
		return web.Fail(err)
	}

	err = client.DeleteFolder(r, bucket, folder)
	if problem, isProblem := buckets.Problem(err); isProblem {
		inertia.Flash(r, "toast", "The folder wasn't deleted: "+problem)

		return web.Redirect(buckets.URL(key.ID, bucket, folder))
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Folder deleted")

	return web.Redirect(buckets.URL(key.ID, bucket, parent))
}
