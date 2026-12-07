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
	// Download saves the file, where the browser would show it otherwise.
	Download bool `json:"download"`
}

// Show opens a file straight from the storage, with a link that only works for a while.
func Show(r *web.Request) *web.Response {
	storage, bucket, query, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return web.Redirect(buckets.URL(storage.Ref, bucket, buckets.Parent(query.Path)))
	}

	client := storage.Client

	return web.Redirect(client.FileURL(r, bucket, query.Path, time.Hour, query.Download))
}

func Store(r *web.Request) *web.Response {
	storage, bucket, err := buckets.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UploadFiles]()
	if err != nil {
		return web.Fail(err)
	}

	folder := buckets.Clean(form.Folder)
	if !vaultunlocks.IsUnlocked(r) {
		return buckets.StayLocked(r, storage, bucket, folder)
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

	client := storage.Client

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
	storage, bucket, query, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	file := query.Path
	folder := buckets.Parent(file)
	if !vaultunlocks.IsUnlocked(r) {
		return buckets.StayLocked(r, storage, bucket, folder)
	}

	client := storage.Client

	err = client.Delete(r, bucket, file)
	if problem, isProblem := buckets.Problem(err); isProblem {
		inertia.Flash(r, "toast", "The file wasn't deleted: "+problem)
	} else if err != nil {
		return web.Fail(err)
	} else {
		inertia.Flash(r, "toast", "File deleted")
	}

	return web.Redirect(buckets.URL(storage.Ref, bucket, folder))
}

// Find returns the storage and the bucket in the route, and the file that the query asks for in the bucket.
func Find(r *web.Request) (buckets.Storage, string, FindFile, error) {
	storage, bucket, err := buckets.Find(r)
	if err != nil {
		return storage, "", FindFile{}, err
	}

	query, err := r.Query[FindFile]()
	if err != nil {
		return storage, "", query, err
	}
	if query.Path == "" {
		return storage, "", query, web.Errorf(http.StatusNotFound, "no file was asked for in the bucket %q", bucket)
	}

	return storage, bucket, query, nil
}
