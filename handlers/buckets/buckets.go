package buckets

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/httpclient"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/handlers/vaultunlocks"
	"app/models"
	"app/s3"
)

// pageSize is how many folders and files a folder shows at first, and how many more each time the user scrolls to the end.
const pageSize = 50

type ListFolder struct {
	Folder string `json:"folder"`
	// After is where the last page of a long folder ended.
	After string `json:"after"`
}

// folderPage is a page of a folder for the page's infinite scroll, which asks for the next one with after.
type folderPage struct {
	Entries     []s3.Entry `json:"data"`
	after, next string
}

func (p folderPage) ScrollMetadata() pagination.ScrollMetadata {
	page := pagination.ScrollMetadata{PageName: "after"}
	if p.after != "" {
		page.CurrentPage = p.after
	}
	if p.next != "" {
		page.NextPage = p.next
	}

	return page
}

// keyBuckets are the buckets that a storage key opens.
type keyBuckets struct {
	Key     int64    `json:"key"`
	Name    string   `json:"name"`
	Tag     *string  `json:"tag"`
	Buckets []string `json:"buckets"`
	// Problem is why the buckets of a key for a whole account couldn't be listed.
	Problem string `json:"problem"`
}

type openedKey struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Index opens the first bucket, and says why when there's none to open.
func Index(r *web.Request) *web.Response {
	listed, err := listBuckets(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	for _, group := range listed {
		if len(group.Buckets) > 0 {
			return web.Redirect(URL(group.Key, group.Buckets[0], ""))
		}
	}

	head.Merge(r, head.Head{Title: "Buckets"})

	return inertia.Render("buckets/Index", inertia.Props{"buckets": listed})
}

func Show(r *web.Request) *web.Response {
	key, bucket, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: bucket})

	if !vaultunlocks.IsUnlocked(r) {
		return vaultunlocks.Locked(r, bucket, inertia.Props{"buckets": Sidebar(r)})
	}

	query, err := r.Query[ListFolder]()
	if err != nil {
		return web.Fail(err)
	}

	client, err := key.Client()
	if err != nil {
		return web.Fail(err)
	}

	folder := Clean(query.Folder)
	listing, err := client.List(r, bucket, folder, query.After, pageSize)
	problem, isProblem := Problem(err)
	if err != nil && !isProblem {
		return web.Fail(err)
	}

	return inertia.Render("buckets/Show", inertia.Props{
		"storageKey": openedKey{ID: key.ID, Name: key.Name},
		"bucket":     bucket,
		"folder":     folder,
		"listing":    inertia.Scroll(folderPage{Entries: listing.Entries, after: query.After, next: listing.Next}),
		// A page that fails while the user scrolls says why too.
		"problem": inertia.Always(problem),
		"buckets": Sidebar(r),
	})
}

// Sidebar lists the buckets of every storage key once the page is shown, as keys for a whole account ask their storage.
func Sidebar(r *web.Request) *inertia.Prop {
	return inertia.Defer(func(ctx context.Context) ([]keyBuckets, error) {
		return listBuckets(ctx, models.CurrentUser(r))
	})
}

func listBuckets(ctx context.Context, user *models.User) ([]keyBuckets, error) {
	keys, err := model.Related[models.StorageKey](user, "storage_keys").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	listed := make([]keyBuckets, len(keys))
	for i, key := range keys {
		listed[i] = keyBuckets{Key: key.ID, Name: key.Name, Tag: key.Tag, Buckets: []string{}}
		if key.Bucket != nil {
			listed[i].Buckets = []string{*key.Bucket}
			continue
		}

		client, err := key.Client()
		if err != nil {
			return nil, err
		}
		names, err := client.Buckets(ctx)
		if problem, isProblem := Problem(err); isProblem {
			listed[i].Problem = problem
		} else if err != nil {
			return nil, err
		} else {
			listed[i].Buckets = names
		}
	}

	return listed, nil
}

// Find returns the storage key in the route, and the bucket in the route that it opens.
func Find(r *web.Request) (models.StorageKey, string, error) {
	key, err := model.Related[models.StorageKey](models.CurrentUser(r), "storage_keys").FromRoute(r, "key")
	if err != nil {
		return key, "", err
	}

	bucket := r.PathValue("bucket")
	if !key.Opens(bucket) {
		return key, "", web.Errorf(http.StatusNotFound, "the storage key %d doesn't open the bucket %q", key.ID, bucket)
	}

	return key, bucket, nil
}

// URL is the page of a folder in a bucket.
func URL(key int64, bucket, folder string) string {
	link := fmt.Sprintf("/buckets/%d/%s", key, url.PathEscape(bucket))
	if folder != "" {
		link += "?" + url.Values{"folder": {folder}}.Encode()
	}

	return link
}

// Clean turns a folder that a link or a form gives into the path of the folder, without slashes around it.
func Clean(folder string) string {
	return strings.Trim(folder, "/")
}

// Parent is the folder that a file or folder is in, or nothing for the top of the bucket.
func Parent(file string) string {
	if parent := path.Dir(Clean(file)); parent != "." {
		return parent
	}

	return ""
}

// StayLocked sends the user to a folder, which asks to unlock the vault before anything in the bucket changes.
func StayLocked(r *web.Request, key models.StorageKey, bucket, folder string) *web.Response {
	inertia.Flash(r, "toast", "Unlock the vault to change this bucket.")

	return web.Redirect(URL(key.ID, bucket, folder))
}

// Problem is what to tell the user about an error that comes from the storage rather than from this app.
func Problem(err error) (string, bool) {
	var refused *s3.Error
	var unreachable *httpclient.ConnectionError

	switch {
	case errors.As(err, &refused):
		return refused.Error(), true
	case errors.As(err, &unreachable):
		return "The storage can't be reached.", true
	default:
		return "", false
	}
}
