package buckets

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
)

type period struct {
	parts  int
	length time.Duration
	// daily asks Cloudflare by day, as a month by hour has too many rows.
	daily bool
}

// defaultPeriod is the one that a bucket shows until the user picks another.
const defaultPeriod = "month"

var periods = map[string]period{
	"day":   {parts: 24, length: time.Hour},
	"week":  {parts: 28, length: 6 * time.Hour},
	"month": {parts: 30, length: 24 * time.Hour, daily: true},
}

type part struct {
	StartsAt time.Time `json:"startsAt"`
	// Storage is in bytes, and nil, like Objects, when nothing was recorded.
	Storage   *int64 `json:"storage"`
	Objects   *int64 `json:"objects"`
	ClassA    int64  `json:"classA"`
	ClassB    int64  `json:"classB"`
	Errors    int64  `json:"errors"`
	Retrieved int64  `json:"retrieved"`
}

type errorCount struct {
	Status   int   `json:"status"`
	Requests int64 `json:"requests"`
}

type recorded struct {
	// PartLength is in seconds.
	PartLength int64        `json:"partLength"`
	Parts      []part       `json:"parts"`
	Storage    *int64       `json:"storage"`
	Objects    *int64       `json:"objects"`
	ClassA     int64        `json:"classA"`
	ClassB     int64        `json:"classB"`
	Errors     int64        `json:"errors"`
	Retrieved  int64        `json:"retrieved"`
	ByStatus   []errorCount `json:"byStatus"`
	// Problem is why Cloudflare gave no metrics.
	Problem string `json:"problem"`
}

// metricsProps adds what Cloudflare recorded in a period to the props of a bucket, which loads after the page and is
// nil for storage that has no metrics.
func metricsProps(storage Storage, bucket, asked string) inertia.Props {
	name := asked
	shown, ok := periods[name]
	if !ok {
		name, shown = defaultPeriod, periods[defaultPeriod]
	}

	props := inertia.Props{"period": name, "metrics": nil}
	if storage.Metrics != nil {
		props["metrics"] = inertia.Defer(func(ctx context.Context) (recorded, error) {
			return readMetrics(ctx, storage.Metrics, bucket, shown)
		})
	}

	return props
}

// readMetrics asks Cloudflare for what it recorded in the period, which ends with the part that's going on.
func readMetrics(ctx context.Context, source *Metrics, bucket string, shown period) (recorded, error) {
	end := date.Now(ctx).UTC().Truncate(shown.length).Add(shown.length)
	start := end.Add(-time.Duration(shown.parts) * shown.length)

	found := recorded{PartLength: int64(shown.length.Seconds()), Parts: make([]part, shown.parts), ByStatus: []errorCount{}}
	for i := range found.Parts {
		found.Parts[i].StartsAt = start.Add(time.Duration(i) * shown.length)
	}

	usage, err := source.API.Usage(ctx, source.Account, source.Jurisdiction, bucket, start, end, shown.daily)
	if problem, isProblem := Problem(err); isProblem {
		found.Problem = problem

		return found, nil
	}
	if err != nil {
		return found, err
	}

	partOf := func(at time.Time) *part {
		index := int(at.Sub(start) / shown.length)
		if at.Before(start) || index >= len(found.Parts) {
			return nil
		}

		return &found.Parts[index]
	}

	for _, stored := range usage.Storage {
		if p := partOf(stored.At); p != nil {
			p.Storage = new(max(stored.PayloadSize, ptrValue(p.Storage)))
			p.Objects = new(max(stored.ObjectCount, ptrValue(p.Objects)))
		}
	}

	byStatus := map[int]int64{}
	for _, operations := range usage.Operations {
		p := partOf(operations.At)
		if p == nil {
			continue
		}

		switch classOf(operations.ActionType) {
		case "A":
			p.ClassA += operations.Requests
			found.ClassA += operations.Requests
		case "B":
			p.ClassB += operations.Requests
			found.ClassB += operations.Requests
		}
		if operations.StatusCode >= 400 {
			p.Errors += operations.Requests
			found.Errors += operations.Requests
			byStatus[operations.StatusCode] += operations.Requests
		}
	}
	for status, requests := range byStatus {
		found.ByStatus = append(found.ByStatus, errorCount{Status: status, Requests: requests})
	}
	slices.SortFunc(found.ByStatus, func(a, b errorCount) int {
		return cmp.Or(cmp.Compare(b.Requests, a.Requests), cmp.Compare(a.Status, b.Status))
	})

	for _, transferred := range usage.Transfers {
		if p := partOf(transferred.At); p != nil {
			p.Retrieved += transferred.Download
			found.Retrieved += transferred.Download
		}
	}

	// What the bucket holds now is what it held last...
	for _, p := range slices.Backward(found.Parts) {
		if p.Storage != nil {
			found.Storage, found.Objects = p.Storage, p.Objects

			break
		}
	}

	return found, nil
}

func ptrValue(value *int64) int64 {
	if value == nil {
		return 0
	}

	return *value
}

// classB are the operations that R2 bills as Class B: the ones that read.
var classB = []string{
	"headbucket", "headobject", "getobject", "usagesummary", "getbucketencryption", "getbucketlocation",
	"getbucketcors", "getbucketlifecycleconfiguration",
}

// free are the operations that R2 doesn't bill.
var free = []string{"deleteobject", "deleteobjects", "deletebucket", "abortmultipartupload"}

// classOf says how R2 bills an operation, with the ones that write or list, and any it adds later, as Class A.
func classOf(action string) string {
	action = strings.ToLower(action)
	switch {
	case slices.Contains(classB, action):
		return "B"
	case slices.Contains(free, action):
		return ""
	default:
		return "A"
	}
}

// ReadMetrics is readMetrics for a period named day, week or month, for callers outside the pages.
func ReadMetrics(ctx context.Context, storage Storage, bucket, name string) (any, error) {
	shown, ok := periods[name]
	if !ok {
		name, shown = defaultPeriod, periods[defaultPeriod]
	}
	if storage.Metrics == nil {
		return nil, nil
	}

	return readMetrics(ctx, storage.Metrics, bucket, shown)
}
