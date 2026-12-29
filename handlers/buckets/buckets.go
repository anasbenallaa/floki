package buckets

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/httpclient"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/cloudflare"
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
	// Period is how far back the metrics of the bucket go.
	Period string `json:"period"`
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

// ListBuckets is listBuckets, for callers outside the pages, like the MCP server.
func ListBuckets(ctx context.Context, user *models.User) ([]storageBuckets, error) {
	return listBuckets(ctx, user)
}

// Open returns the storage that a ref names, and the bucket when it opens it, as Find does for a page.
func Open(ctx context.Context, ref, bucket string) (Storage, string, error) {
	storage, err := findStorage(ctx, ref)
	if err != nil {
		return storage, "", err
	}
	if !storage.opens(bucket) {
		return storage, "", web.Errorf(http.StatusNotFound, "the storage %s doesn't open the bucket %q", storage.Ref, bucket)
	}

	return storage, bucket, nil
}

// storageBuckets are the buckets that a storage key, or an account of a Cloudflare token, opens.
type storageBuckets struct {
	Ref     string   `json:"ref"`
	Name    string   `json:"name"`
	Tag     *string  `json:"tag"`
	Buckets []string `json:"buckets"`
	// Problem is why the buckets of a whole account couldn't be listed.
	Problem string `json:"problem"`
}

// Storage is what opens the buckets of a page: a storage key, or an account of a Cloudflare token.
type Storage struct {
	// Ref names it in links: the ID of a storage key, or cloudflare-<token>-<account> for an account, with -eu after
	// it for the buckets that stay in the European Union.
	Ref        string `json:"ref"`
	Name       string `json:"name"`
	HasMetrics bool   `json:"hasMetrics"`

	Client *s3.Client `json:"-"`
	// Metrics reads what Cloudflare recorded about the buckets of an account.
	Metrics *Metrics `json:"-"`
	// only is the bucket of a storage key that opens no other.
	only *string
}

type Metrics struct {
	API                   *cloudflare.Client
	Account, Jurisdiction string
}

func (s Storage) opens(bucket string) bool {
	if s.only != nil {
		return *s.only == bucket
	}

	return s3.IsBucketName(bucket)
}

// cloudflareRef is the Ref of an account of a Cloudflare token, whose ID has 32 hexadecimal digits.
var cloudflareRef = regexp.MustCompile(`^cloudflare-(\d{1,18})-([0-9a-f]{32})(?:-(eu))?$`)

// CloudflareRef is the Ref of the buckets of an account of a token, in a jurisdiction or the default one.
func CloudflareRef(token int64, account, jurisdiction string) string {
	ref := fmt.Sprintf("cloudflare-%d-%s", token, account)
	if jurisdiction != "" {
		ref += "-" + jurisdiction
	}

	return ref
}

// Index opens the first bucket, and says why when there's none to open.
func Index(r *web.Request) *web.Response {
	listed, err := listBuckets(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	for _, group := range listed {
		if len(group.Buckets) > 0 {
			return web.Redirect(URL(group.Ref, group.Buckets[0], ""))
		}
	}

	head.Merge(r, head.Head{Title: "Buckets"})

	return inertia.Render("buckets/Index", inertia.Props{"buckets": listed})
}

func Show(r *web.Request) *web.Response {
	storage, bucket, err := Find(r)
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

	folder := Clean(query.Folder)
	listing, err := storage.Client.List(r, bucket, folder, query.After, pageSize)
	problem, isProblem := Problem(err)
	if err != nil && !isProblem {
		return web.Fail(err)
	}

	props := inertia.Props{
		"storage": storage,
		"bucket":  bucket,
		"folder":  folder,
		"listing": inertia.Scroll(folderPage{Entries: listing.Entries, after: query.After, next: listing.Next}),
		// A page that fails while the user scrolls says why too.
		"problem": inertia.Always(problem),
		"buckets": Sidebar(r),
	}
	maps.Copy(props, metricsProps(storage, bucket, query.Period))

	return inertia.Render("buckets/Show", props)
}

// Sidebar lists the buckets of every storage key and Cloudflare token once the page is shown, as listing them asks
// their storage.
func Sidebar(r *web.Request) *inertia.Prop {
	return inertia.Defer(func(ctx context.Context) ([]storageBuckets, error) {
		return listBuckets(ctx, models.CurrentUser(r))
	})
}

func listBuckets(ctx context.Context, user *models.User) ([]storageBuckets, error) {
	keys, err := model.Related[models.StorageKey](user, "storage_keys").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	listed := []storageBuckets{}
	for _, key := range keys {
		group := storageBuckets{Ref: strconv.FormatInt(key.ID, 10), Name: key.Name, Tag: key.Tag, Buckets: []string{}}
		if key.Bucket != nil {
			group.Buckets = []string{*key.Bucket}
			listed = append(listed, group)

			continue
		}

		client, err := key.Client()
		if err != nil {
			return nil, err
		}
		names, err := client.Buckets(ctx)
		if problem, isProblem := Problem(err); isProblem {
			group.Problem = problem
		} else if err != nil {
			return nil, err
		} else {
			group.Buckets = names
		}
		listed = append(listed, group)
	}

	tokens, err := model.Related[models.CloudflareToken](user, "cloudflare_tokens").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, token := range tokens {
		found, err := cloudflareBuckets(ctx, token)
		if err != nil {
			return nil, err
		}
		listed = append(listed, found...)
	}

	return listed, nil
}

// cloudflareBuckets lists the buckets of every account of a token, which go under the account's name without a tag.
func cloudflareBuckets(ctx context.Context, token models.CloudflareToken) ([]storageBuckets, error) {
	api := token.API()
	accounts, err := api.Accounts(ctx)
	if problem, isProblem := Problem(err); isProblem {
		return []storageBuckets{{
			Ref: fmt.Sprintf("cloudflare-%d", token.ID), Name: token.Name, Tag: token.Tag, Buckets: []string{}, Problem: problem,
		}}, nil
	}
	if err != nil {
		return nil, err
	}

	listed := []storageBuckets{}
	for _, account := range accounts {
		// The account that the token was given goes under the token's name, as the token may not read the account's.
		name := cmp.Or(account.Name, token.Name)
		for _, jurisdiction := range cloudflare.Jurisdictions {
			group := storageBuckets{
				Ref:     CloudflareRef(token.ID, account.ID, jurisdiction),
				Name:    name,
				Tag:     cmp.Or(token.Tag, &name),
				Buckets: []string{},
			}

			names, err := api.Buckets(ctx, account.ID, jurisdiction)
			problem, isProblem := Problem(err)
			switch {
			// An account that keeps nothing in a jurisdiction may not be allowed to list it either...
			case isProblem && jurisdiction != "":
				continue
			case isProblem:
				group.Problem = problem
			case err != nil:
				return nil, err
			default:
				group.Buckets = names
			}

			if len(group.Buckets) > 0 || group.Problem != "" {
				listed = append(listed, group)
			}
		}
	}

	return listed, nil
}

// Tags are the tags of the storage keys and Cloudflare tokens, which group their buckets in the sidebar.
func Tags(ctx context.Context, user *models.User) ([]string, error) {
	keyTags, err := model.Related[models.StorageKey](user, "storage_keys").
		WhereNotNull("tag").Distinct().
		Pluck[string](ctx, "tag")
	if err != nil {
		return nil, err
	}

	tokenTags, err := model.Related[models.CloudflareToken](user, "cloudflare_tokens").
		WhereNotNull("tag").Distinct().
		Pluck[string](ctx, "tag")
	if err != nil {
		return nil, err
	}

	tags := append(keyTags, tokenTags...)
	slices.SortFunc(tags, func(a, b string) int {
		return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
	})

	return slices.Compact(tags), nil
}

// Find returns the storage in the route, and the bucket in the route that it opens.
func Find(r *web.Request) (Storage, string, error) {
	storage, err := findStorage(r, r.PathValue("storage"))
	if err != nil {
		return storage, "", err
	}

	bucket := r.PathValue("bucket")
	if !storage.opens(bucket) {
		return storage, "", web.Errorf(http.StatusNotFound, "the storage %s doesn't open the bucket %q", storage.Ref, bucket)
	}

	return storage, bucket, nil
}

func findStorage(r context.Context, ref string) (Storage, error) {
	user := models.CurrentUser(r)

	if match := cloudflareRef.FindStringSubmatch(ref); match != nil {
		id, _ := strconv.ParseInt(match[1], 10, 64)
		token, err := model.Related[models.CloudflareToken](user, "cloudflare_tokens").Find(r, id)
		if err != nil {
			return Storage{}, err
		}

		account, jurisdiction := match[2], match[3]
		if !token.Opens(account) {
			return Storage{}, web.Errorf(http.StatusNotFound, "the token %d opens only its own account", token.ID)
		}
		client, err := token.Storage(account, jurisdiction)
		if err != nil {
			return Storage{}, err
		}

		return Storage{
			Ref: ref, Name: token.Name, HasMetrics: true, Client: client,
			Metrics: &Metrics{API: token.API(), Account: account, Jurisdiction: jurisdiction},
		}, nil
	}

	id, err := strconv.ParseInt(ref, 10, 64)
	if err != nil {
		return Storage{}, web.Errorf(http.StatusNotFound, "%q names no storage", ref)
	}
	key, err := model.Related[models.StorageKey](user, "storage_keys").Find(r, id)
	if err != nil {
		return Storage{}, err
	}

	client, err := key.Client()
	if err != nil {
		return Storage{}, err
	}

	return Storage{Ref: ref, Name: key.Name, Client: client, only: key.Bucket}, nil
}

// URL is the page of a folder in a bucket.
func URL(storage, bucket, folder string) string {
	link := fmt.Sprintf("/buckets/%s/%s", storage, url.PathEscape(bucket))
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
func StayLocked(r *web.Request, storage Storage, bucket, folder string) *web.Response {
	inertia.Flash(r, "toast", "Unlock the vault to change this bucket.")

	return web.Redirect(URL(storage.Ref, bucket, folder))
}

// Problem is what to tell the user about an error that comes from the storage rather than from this app.
func Problem(err error) (string, bool) {
	var refused *s3.Error
	var declined *cloudflare.Error
	var unreachable *httpclient.ConnectionError

	switch {
	case errors.As(err, &refused):
		return refused.Error(), true
	case errors.As(err, &declined):
		return declined.Error(), true
	case errors.As(err, &unreachable) && strings.HasPrefix(unreachable.URL, cloudflare.API):
		return "Cloudflare can't be reached.", true
	case errors.As(err, &unreachable):
		return "The storage can't be reached.", true
	default:
		return "", false
	}
}
