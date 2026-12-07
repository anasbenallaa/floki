package cloudflare

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Usage is what Cloudflare recorded about a bucket, by hour or by day.
type Usage struct {
	Storage    []Stored
	Operations []Operations
	Transfers  []Transferred
}

// Stored is the most that the bucket held in a part of the time.
type Stored struct {
	At          time.Time
	PayloadSize int64
	ObjectCount int64
}

// Operations counts the requests of a kind that got the same status.
type Operations struct {
	At         time.Time
	ActionType string
	StatusCode int
	Requests   int64
}

// Transferred counts the bytes that left and reached the bucket, without the transfers under 100 KiB.
type Transferred struct {
	At       time.Time
	Download int64
	Upload   int64
}

// usageQuery asks for the three datasets of R2 at once, with %[1]s as the dimension of the time.
const usageQuery = `query R2Usage($account: string!, $bucket: string!, $from: Time!, $to: Time!) {
  viewer {
    accounts(filter: {accountTag: $account}) {
      storage: r2StorageAdaptiveGroups(limit: 10000, filter: {bucketName: $bucket, datetime_geq: $from, datetime_leq: $to}) {
        max { payloadSize objectCount }
        dimensions { time: %[1]s }
      }
      operations: r2OperationsAdaptiveGroups(limit: 10000, filter: {bucketName: $bucket, datetime_geq: $from, datetime_leq: $to}) {
        sum { requests }
        dimensions { time: %[1]s actionType responseStatusCode }
      }
      transfers: r2BandwidthUsageAdaptiveGroups(limit: 10000, filter: {bucketName: $bucket, datetime_geq: $from, datetime_lt: $to}) {
        sum { bytesDownload bytesUpload }
        dimensions { time: %[1]s }
      }
    }
  }
}`

type usageAnswer struct {
	Data struct {
		Viewer struct {
			Accounts []struct {
				Storage []struct {
					Max struct {
						PayloadSize int64 `json:"payloadSize"`
						ObjectCount int64 `json:"objectCount"`
					} `json:"max"`
					Dimensions struct {
						Time string `json:"time"`
					} `json:"dimensions"`
				} `json:"storage"`
				Operations []struct {
					Sum struct {
						Requests int64 `json:"requests"`
					} `json:"sum"`
					Dimensions struct {
						Time               string `json:"time"`
						ActionType         string `json:"actionType"`
						ResponseStatusCode int    `json:"responseStatusCode"`
					} `json:"dimensions"`
				} `json:"operations"`
				Transfers []struct {
					Sum struct {
						BytesDownload int64 `json:"bytesDownload"`
						BytesUpload   int64 `json:"bytesUpload"`
					} `json:"sum"`
					Dimensions struct {
						Time string `json:"time"`
					} `json:"dimensions"`
				} `json:"transfers"`
			} `json:"accounts"`
		} `json:"viewer"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// Usage returns what was recorded about a bucket from one time to another, by hour, or by day when daily.
func (c *Client) Usage(ctx context.Context, account, jurisdiction, bucket string, from, to time.Time, daily bool) (Usage, error) {
	dimension := "datetimeHour"
	if daily {
		dimension = "date"
	}
	// The datasets name a bucket of a jurisdiction after it...
	if jurisdiction != "" {
		bucket = jurisdiction + "_" + bucket
	}

	res, err := c.http().JSON(map[string]any{
		"query": fmt.Sprintf(usageQuery, dimension),
		"variables": map[string]any{
			"account": account,
			"bucket":  bucket,
			"from":    from.UTC().Format(time.RFC3339),
			"to":      to.UTC().Format(time.RFC3339),
		},
	}).Post(ctx, "/graphql")
	if err != nil {
		return Usage{}, err
	}

	got, err := res.JSON[usageAnswer]()
	switch {
	case err != nil:
		return Usage{}, &Error{Status: res.Status, Message: fmt.Sprintf("Cloudflare answered with an error (%d).", res.Status)}
	case len(got.Errors) > 0:
		return Usage{}, &Error{Status: res.Status, Message: metricsProblem(got.Errors[0].Message)}
	case len(got.Data.Viewer.Accounts) == 0:
		return Usage{}, &Error{Status: res.Status, Message: "The token doesn't open the metrics of this account."}
	}

	found := got.Data.Viewer.Accounts[0]
	usage := Usage{}
	for _, row := range found.Storage {
		usage.Storage = append(usage.Storage, Stored{
			At: parseTime(row.Dimensions.Time), PayloadSize: row.Max.PayloadSize, ObjectCount: row.Max.ObjectCount,
		})
	}
	for _, row := range found.Operations {
		usage.Operations = append(usage.Operations, Operations{
			At:         parseTime(row.Dimensions.Time),
			ActionType: row.Dimensions.ActionType,
			StatusCode: row.Dimensions.ResponseStatusCode,
			Requests:   row.Sum.Requests,
		})
	}
	for _, row := range found.Transfers {
		usage.Transfers = append(usage.Transfers, Transferred{
			At: parseTime(row.Dimensions.Time), Download: row.Sum.BytesDownload, Upload: row.Sum.BytesUpload,
		})
	}

	return usage, nil
}

func metricsProblem(message string) string {
	message = strings.TrimSuffix(strings.TrimSpace(message), ".")
	if strings.Contains(strings.ToLower(message), "authoriz") {
		return "Cloudflare didn't give the metrics: " + message + ". The token needs Account Analytics Read."
	}

	return "Cloudflare didn't give the metrics: " + message + "."
}

// parseTime reads an hour like 2026-12-07T10:00:00Z, or a day like 2026-12-07.
func parseTime(value string) time.Time {
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return at
	}
	at, _ := time.Parse(time.DateOnly, value)

	return at
}

// CanReadMetrics asks for the least that the analytics of an account have, to know whether the token may read them.
func (c *Client) CanReadMetrics(ctx context.Context, account string) error {
	res, err := c.http().JSON(map[string]any{
		"query": `query R2Access($account: string!, $from: Time!) {
  viewer {
    accounts(filter: {accountTag: $account}) {
      r2StorageAdaptiveGroups(limit: 1, filter: {datetime_geq: $from}) { max { objectCount } }
    }
  }
}`,
		"variables": map[string]any{"account": account, "from": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)},
	}).Post(ctx, "/graphql")
	if err != nil {
		return err
	}

	got, err := res.JSON[usageAnswer]()
	switch {
	case err != nil:
		return &Error{Status: res.Status, Message: fmt.Sprintf("Cloudflare answered with an error (%d).", res.Status)}
	case len(got.Errors) > 0:
		return &Error{Status: res.Status, Message: metricsProblem(got.Errors[0].Message)}
	}

	return nil
}
