package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheAppCanBeInstalled(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().
		AssertSeeHTML(`rel="manifest" href="/manifest.json"`).
		AssertSeeHTML(`href="/apple-touch-icon.png"`)
	client.Get("/apple-touch-icon.png").AssertOK().AssertHeader("Content-Type", "image/png")

	manifest := client.Get("/manifest.json").AssertOK().JSON[struct {
		Icons []struct {
			Src string `json:"src"`
		} `json:"icons"`
	}]()
	if len(manifest.Icons) == 0 {
		t.Fatal("the manifest has no icons")
	}
	for _, icon := range manifest.Icons {
		client.Get(icon.Src).AssertOK().AssertHeader("Content-Type", "image/png")
	}
}
