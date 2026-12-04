package uptimekuma

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.laravel.com/httpclient"
)

var (
	ErrKeyRefused = errors.New("uptimekuma: the API key was refused")
	ErrNoMetrics  = errors.New("uptimekuma: the address doesn't answer with the metrics of Uptime Kuma")
)

type Client struct {
	url string
	key string
}

func NewClient(url, key string) *Client {
	return &Client{url: url, key: key}
}

func (c *Client) IsConnected() bool {
	return c.url != "" && c.key != ""
}

// Monitors returns the monitors that aren't paused, with the ones that need attention first.
func (c *Client) Monitors(ctx context.Context) ([]Monitor, error) {
	res, err := httpclient.BaseURL(c.url).BasicAuth("", c.key).Timeout(5*time.Second).Get(ctx, "/metrics")
	if err != nil {
		return nil, err
	}
	if res.Status == http.StatusUnauthorized {
		return nil, ErrKeyRefused
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, err
	}

	return parseMonitors(res.Text())
}
