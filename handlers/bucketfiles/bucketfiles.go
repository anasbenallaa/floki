package bucketfiles

import (
	"fmt"
	"net/http"
	"path"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/buckets"
	"app/handlers/vaultunlocks"
	"app/models"
)

type UploadFiles struct {
	Folder string        `json:"folder"`
	Files  []*web.Upload `json:"files"`
}

func (f *UploadFiles) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Files, rule.Required, rule.Max(20)),
	)
}

type FindFile struct {
	Path string `json:"path"`
}

// Show opens a file straight from the storage, with a link that only works for a while.
func Show(r *web.Request) *web.Response {
	key, bucket, file, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return web.Redirect(buckets.URL(key.ID, bucket, buckets.Parent(file)))
	}

	client, err := key.Client()
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(client.FileURL(r, bucket, file, 5*time.Minute))
}

func Store(r *web.Request) *web.Response {
	key, bucket, err := buckets.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UploadFiles]()
	if err != nil {
		return web.Fail(err)
	}

	folder := buckets.Clean(form.Folder)
	if !vaultunlocks.IsUnlocked(r) {
		return buckets.StayLocked(r, key, bucket, folder)
	}

	// A name like .. would leave the folder, or even name the bucket itself...
	var invalid validation.Errors
	for i, file := range form.Files {
		if path.Base(path.Join("folder", file.Name)) != file.Name {
			invalid.Add(fmt.Sprintf("files.%d", i), "Rename "+file.Name+" to upload it.")
		}
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	client, err := key.Client()
	if err != nil {
		return web.Fail(err)
	}

	for _, file := range form.Files {
		err := client.Upload(r, bucket, path.Join(folder, file.Name), file.Path(), file.ContentType())
		if problem, isProblem := buckets.Problem(err); isProblem {
			inertia.Flash(r, "toast", fmt.Sprintf("%s wasn't uploaded: %s", file.Name, problem))

			return web.Back()
		}
		if err != nil {
			return web.Fail(err)
		}
	}

	if len(form.Files) == 1 {
		inertia.Flash(r, "toast", "File uploaded")
	} else {
		inertia.Flash(r, "toast", fmt.Sprintf("%d files uploaded", len(form.Files)))
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	key, bucket, file, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	folder := buckets.Parent(file)
	if !vaultunlocks.IsUnlocked(r) {
		return buckets.StayLocked(r, key, bucket, folder)
	}

	client, err := key.Client()
	if err != nil {
		return web.Fail(err)
	}

	err = client.Delete(r, bucket, file)
	if problem, isProblem := buckets.Problem(err); isProblem {
		inertia.Flash(r, "toast", "The file wasn't deleted: "+problem)
	} else if err != nil {
		return web.Fail(err)
	} else {
		inertia.Flash(r, "toast", "File deleted")
	}

	return web.Redirect(buckets.URL(key.ID, bucket, folder))
}

func find(r *web.Request) (models.StorageKey, string, string, error) {
	key, bucket, err := buckets.Find(r)
	if err != nil {
		return key, "", "", err
	}

	query, err := r.Query[FindFile]()
	if err != nil {
		return key, "", "", err
	}
	if query.Path == "" {
		return key, "", "", web.Errorf(http.StatusNotFound, "no file was asked for in the bucket %q", bucket)
	}

	return key, bucket, query.Path, nil
}
