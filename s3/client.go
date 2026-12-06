package s3

import (
	"cmp"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// Client speaks to storage with the S3 API, like Cloudflare R2, with the keys of one account.
type Client struct {
	endpoint *url.URL
	region   string
	keyID    string
	secret   string
}

// Error is what the storage answered when it refused a request.
type Error struct {
	Status  int    `xml:"-"`
	Code    string `xml:"Code"`
	Message string `xml:"Message"`
}

func (e *Error) Error() string {
	return cmp.Or(e.Message, e.Code, fmt.Sprintf("The storage answered with status %d.", e.Status))
}

type Folder struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type File struct {
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
}

// Listing is what a folder holds, a page of up to 1,000 at a time.
type Listing struct {
	Folders []Folder `json:"folders"`
	Files   []File   `json:"files"`
	// Next continues the listing after this page, when there's more.
	Next string `json:"next"`
}

type page struct {
	Contents []struct {
		Key          string
		Size         int64
		LastModified time.Time
	}
	CommonPrefixes []struct {
		Prefix string
	}
	IsTruncated           bool
	NextContinuationToken string
}

// awsHost has the region of an endpoint of Amazon S3, like s3.eu-west-3.amazonaws.com.
var awsHost = regexp.MustCompile(`^s3[.-](?:dualstack\.)?([a-z0-9-]+)\.amazonaws\.com$`)

// New returns a client for the endpoint, or for Amazon S3 without one.
func New(endpoint, keyID, secret string) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(cmp.Or(endpoint, "https://s3.amazonaws.com"), "/"))
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("s3: the endpoint %q isn't a URL", endpoint)
	}

	// Cloudflare R2 takes us-east-1 for its own auto, like other storage that has no regions...
	region := "us-east-1"
	if match := awsHost.FindStringSubmatch(u.Hostname()); match != nil && match[1] != "external-1" {
		region = match[1]
	}

	return &Client{endpoint: u, region: region, keyID: keyID, secret: secret}, nil
}

// IsBucketName reports whether name can be a bucket in a path, which a key without a bucket of its own can open.
func IsBucketName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.Contains(name, "/")
}

// Buckets returns the names of the buckets that the keys can open, for keys that open a whole account.
func (c *Client) Buckets(ctx context.Context) ([]string, error) {
	res, err := c.http().Get(ctx, c.url("", "", nil))

	var answer struct {
		Buckets []struct {
			Name string
		} `xml:"Buckets>Bucket"`
	}
	if err := decode(res, err, &answer); err != nil {
		return nil, err
	}

	names := make([]string, len(answer.Buckets))
	for i, bucket := range answer.Buckets {
		names[i] = bucket.Name
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })

	return names, nil
}

// List returns the folders and files in a folder of a bucket, after the page that after continues.
func (c *Client) List(ctx context.Context, bucket, folder, after string) (Listing, error) {
	prefix := ""
	if folder != "" {
		prefix = folder + "/"
	}
	query := url.Values{"list-type": {"2"}, "delimiter": {"/"}, "prefix": {prefix}, "max-keys": {"1000"}}
	if after != "" {
		query.Set("continuation-token", after)
	}

	found, err := c.page(ctx, bucket, query)
	if err != nil {
		return Listing{}, err
	}

	listing := Listing{Folders: []Folder{}, Files: []File{}}
	for _, common := range found.CommonPrefixes {
		path := strings.TrimSuffix(common.Prefix, "/")
		if name := strings.TrimPrefix(path, prefix); name != "" {
			listing.Folders = append(listing.Folders, Folder{Name: name, Path: path})
		}
	}
	for _, object := range found.Contents {
		// A folder that was made empty has an object of its own...
		if name := strings.TrimPrefix(object.Key, prefix); name != "" && !strings.HasSuffix(name, "/") {
			listing.Files = append(listing.Files, File{
				Name: name, Path: object.Key, Size: object.Size, LastModified: object.LastModified,
			})
		}
	}
	if found.IsTruncated {
		listing.Next = found.NextContinuationToken
	}

	return listing, nil
}

// Upload sends the file at a path on this machine to a path in the bucket, in place of any file already there.
func (c *Client) Upload(ctx context.Context, bucket, path, file, contentType string) error {
	res, err := c.http().
		BodyFile(file, cmp.Or(contentType, "application/octet-stream")).
		Timeout(30*time.Minute).
		Put(ctx, c.url(bucket, path, nil))

	return decode(res, err, nil)
}

// MakeFolder adds a folder, which storage keeps as an empty object whose name ends with a slash.
func (c *Client) MakeFolder(ctx context.Context, bucket, path string) error {
	res, err := c.http().Put(ctx, c.url(bucket, path+"/", nil))

	return decode(res, err, nil)
}

func (c *Client) Delete(ctx context.Context, bucket, path string) error {
	res, err := c.http().Delete(ctx, c.url(bucket, path, nil))

	return decode(res, err, nil)
}

// DeleteFolder deletes a folder with everything in it, a page of up to 1,000 files at a time.
func (c *Client) DeleteFolder(ctx context.Context, bucket, path string) error {
	query := url.Values{"list-type": {"2"}, "prefix": {path + "/"}, "max-keys": {"1000"}}
	for {
		found, err := c.page(ctx, bucket, query)
		if err != nil {
			return err
		}

		keys := make([]string, len(found.Contents))
		for i, object := range found.Contents {
			keys[i] = object.Key
		}
		if err := c.deleteAll(ctx, bucket, keys); err != nil {
			return err
		}

		if !found.IsTruncated || found.NextContinuationToken == "" {
			return nil
		}
		query.Set("continuation-token", found.NextContinuationToken)
	}
}

// FileURL returns a link that opens a file straight from the storage, until lifetime has passed.
func (c *Client) FileURL(ctx context.Context, bucket, path string, lifetime time.Duration) string {
	u, _ := url.Parse(c.url(bucket, path, nil))

	return c.presign(date.Now(ctx), u, lifetime)
}

func (c *Client) page(ctx context.Context, bucket string, query url.Values) (page, error) {
	var found page
	res, err := c.http().Get(ctx, c.url(bucket, "", query))

	return found, decode(res, err, &found)
}

func (c *Client) deleteAll(ctx context.Context, bucket string, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	type object struct {
		Key string
	}
	objects := make([]object, len(keys))
	for i, key := range keys {
		objects[i] = object{key}
	}
	body, err := xml.Marshal(struct {
		XMLName xml.Name `xml:"Delete"`
		Quiet   bool
		Objects []object `xml:"Object"`
	}{Quiet: true, Objects: objects})
	if err != nil {
		return err
	}

	// Deleting many at once needs a digest of what to delete...
	digest := md5.Sum(body)
	res, err := c.http().
		Body(body, "application/xml").
		Header("Content-MD5", base64.StdEncoding.EncodeToString(digest[:])).
		Post(ctx, c.url(bucket, "", url.Values{"delete": {""}}))

	var answer struct {
		Errors []Error `xml:"Error"`
	}
	if err := decode(res, err, &answer); err != nil {
		return err
	}
	if len(answer.Errors) > 0 {
		return &answer.Errors[0]
	}

	return nil
}

func (c *Client) http() *httpclient.Client {
	return httpclient.Timeout(15 * time.Second).BeforeSending(c.authorize)
}

// url returns the address of a path in a bucket, with the bucket in the path so that any name works.
func (c *Client) url(bucket, path string, query url.Values) string {
	u := *c.endpoint
	u.Path = strings.TrimRight(u.Path, "/") + "/" + bucket
	if path != "" {
		u.Path += "/" + path
	}
	u.RawPath = ""
	u.RawQuery = query.Encode()

	return u.String()
}

func decode(res *httpclient.Response, err error, into any) error {
	if err != nil {
		return err
	}
	if !res.Successful() {
		refused := &Error{Status: res.Status}
		_ = xml.Unmarshal(res.Body, refused)

		return refused
	}
	if into == nil || len(res.Body) == 0 {
		return nil
	}
	if err := xml.Unmarshal(res.Body, into); err != nil {
		return &Error{Status: res.Status, Message: "The endpoint doesn't answer like S3 storage."}
	}

	return nil
}
