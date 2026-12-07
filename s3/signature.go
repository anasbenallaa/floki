package s3

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
)

const (
	algorithm   = "AWS4-HMAC-SHA256"
	stampLayout = "20060102T150405Z"
	// unsignedPayload lets a body stream without being read twice, which HTTPS already protects...
	unsignedPayload = "UNSIGNED-PAYLOAD"
)

type header struct {
	name  string
	value string
}

// authorize signs a request with Signature Version 4, once its URL is final.
func (c *Client) authorize(req *http.Request) error {
	at := date.Now(req.Context()).UTC()
	stamp := at.Format(stampLayout)

	req.URL.RawPath = escape(req.URL.Path, false)
	req.URL.RawQuery = canonicalQuery(req.URL.Query())
	req.Header.Set("X-Amz-Date", stamp)
	req.Header.Set("X-Amz-Content-Sha256", unsignedPayload)

	headers := []header{
		{"host", cmp.Or(req.Host, req.URL.Host)},
		{"x-amz-content-sha256", unsignedPayload},
		{"x-amz-date", stamp},
	}
	signature := c.signature(at, req.Method, req.URL.EscapedPath(), req.URL.RawQuery, headers)
	req.Header.Set("Authorization", fmt.Sprintf(
		"%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		algorithm, c.keyID, c.scope(at), signedHeaders(headers), signature,
	))

	return nil
}

// presign returns a link that sends a GET to u, with its query, without any header of its own, until lifetime has passed.
func (c *Client) presign(at time.Time, u *url.URL, lifetime time.Duration) string {
	at = at.UTC()
	headers := []header{{"host", u.Host}}
	query := u.Query()
	query.Set("X-Amz-Algorithm", algorithm)
	query.Set("X-Amz-Credential", c.keyID+"/"+c.scope(at))
	query.Set("X-Amz-Date", at.Format(stampLayout))
	query.Set("X-Amz-Expires", fmt.Sprint(int(lifetime/time.Second)))
	query.Set("X-Amz-SignedHeaders", signedHeaders(headers))

	u.RawPath = escape(u.Path, false)
	query.Set("X-Amz-Signature", c.signature(at, http.MethodGet, u.EscapedPath(), canonicalQuery(query), headers))
	u.RawQuery = canonicalQuery(query)

	return u.String()
}

func (c *Client) signature(at time.Time, method, path, query string, headers []header) string {
	var lines strings.Builder
	for _, h := range headers {
		lines.WriteString(h.name + ":" + strings.TrimSpace(h.value) + "\n")
	}

	request := strings.Join([]string{
		method, cmp.Or(path, "/"), query, lines.String(), signedHeaders(headers), unsignedPayload,
	}, "\n")
	digest := sha256.Sum256([]byte(request))
	toSign := strings.Join([]string{algorithm, at.Format(stampLayout), c.scope(at), hex.EncodeToString(digest[:])}, "\n")

	key := hmacSHA256([]byte("AWS4"+c.secret), at.Format("20060102"))
	for _, part := range []string{c.region, "s3", "aws4_request"} {
		key = hmacSHA256(key, part)
	}

	return hex.EncodeToString(hmacSHA256(key, toSign))
}

func (c *Client) scope(at time.Time) string {
	return at.Format("20060102") + "/" + c.region + "/s3/aws4_request"
}

func signedHeaders(headers []header) string {
	names := make([]string, len(headers))
	for i, h := range headers {
		names[i] = h.name
	}

	return strings.Join(names, ";")
}

func canonicalQuery(query url.Values) string {
	var pairs [][2]string
	for name, values := range query {
		for _, value := range values {
			pairs = append(pairs, [2]string{escape(name, true), escape(value, true)})
		}
	}
	slices.SortFunc(pairs, func(a, b [2]string) int {
		return cmp.Or(strings.Compare(a[0], b[0]), strings.Compare(a[1], b[1]))
	})

	encoded := make([]string, len(pairs))
	for i, pair := range pairs {
		encoded[i] = pair[0] + "=" + pair[1]
	}

	return strings.Join(encoded, "&")
}

// escape encodes all but the characters that Signature Version 4 leaves as they are, and keeps slashes in paths.
func escape(s string, isQuery bool) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		isUnreserved := 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' ||
			c == '-' || c == '_' || c == '.' || c == '~'
		if isUnreserved || c == '/' && !isQuery {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}

	return b.String()
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))

	return mac.Sum(nil)
}
