package s3

import (
	"net/url"
	"testing"
	"time"
)

// The example of a presigned URL in the documentation of Amazon S3, which signs with the same steps as a request...
func TestLinksAreSignedAsAmazonS3Documents(t *testing.T) {
	client, err := New("", "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("https://examplebucket.s3.amazonaws.com/test.txt")

	link := client.presign(time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC), u, 24*time.Hour)

	want := "https://examplebucket.s3.amazonaws.com/test.txt" +
		"?X-Amz-Algorithm=AWS4-HMAC-SHA256" +
		"&X-Amz-Credential=AKIAIOSFODNN7EXAMPLE%2F20130524%2Fus-east-1%2Fs3%2Faws4_request" +
		"&X-Amz-Date=20130524T000000Z&X-Amz-Expires=86400" +
		"&X-Amz-Signature=aeeed9bbccd4d02ee5c0109b86d86835f995330da4c265957d157751f604d404" +
		"&X-Amz-SignedHeaders=host"
	if link != want {
		t.Errorf("the link is signed as\n%s\nnot\n%s", link, want)
	}
}

func TestTheRegionComesFromTheEndpoint(t *testing.T) {
	for endpoint, region := range map[string]string{
		"":                                    "us-east-1",
		"https://s3.eu-west-3.amazonaws.com":  "eu-west-3",
		"https://s3-external-1.amazonaws.com": "us-east-1",
		"https://account.r2.cloudflarestorage.com": "us-east-1",
	} {
		client, err := New(endpoint, "id", "secret")
		if err != nil {
			t.Fatal(err)
		}
		if client.region != region {
			t.Errorf("the region of %q is %q, not %q", endpoint, client.region, region)
		}
	}
}
