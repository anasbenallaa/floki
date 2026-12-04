package monitors

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/uptimekuma"
)

// A period is shown as a number of parts.
type period struct {
	parts  int
	length time.Duration
}

var (
	recent  = period{30, 2 * time.Minute}
	periods = map[string]period{
		"hour": {60, time.Minute},
		"day":  {48, 30 * time.Minute},
		"week": {56, 3 * time.Hour},
	}
)

// start is the time of the first part. The last one includes now.
func (p period) start(ctx context.Context) time.Time {
	return date.Now(ctx).Truncate(p.length).Add(-time.Duration(p.parts-1) * p.length)
}

// partial is the status of a part in which a monitor was down, but not all the time.
const partial uptimekuma.Status = "partial"

type part struct {
	StartsAt time.Time `json:"startsAt"`
	// Status is the worst one, partial, or empty when nothing was recorded.
	Status       uptimekuma.Status `json:"status"`
	Uptime       *float64          `json:"uptime"`
	ResponseTime *float64          `json:"responseTime"`
}

type change struct {
	Status uptimekuma.Status `json:"status"`
	At     time.Time         `json:"at"`
	// Until is nil for the current status.
	Until *time.Time `json:"until"`
}

type history struct {
	// PartLength is in seconds.
	PartLength float64  `json:"partLength"`
	Parts      []part   `json:"parts"`
	Changes    []change `json:"changes"`
}

func findHistory(ctx context.Context, monitor string, shown period) (history, error) {
	parts, err := findParts(ctx, shown, monitor)
	if err != nil {
		return history{}, err
	}

	changes, err := findChanges(ctx, monitor)

	return history{shown.length.Seconds(), parts[monitor], changes}, err
}

// findParts returns the parts of a period for each of the monitors.
func findParts(ctx context.Context, shown period, monitors ...string) (map[string][]part, error) {
	if len(monitors) == 0 {
		return nil, nil
	}

	type row struct {
		Monitor      string
		StartsAt     time.Time
		Attention    int
		Uptime       float64
		ResponseTime *float64
	}

	start := shown.start(ctx)

	// The statuses are in the order of uptimekuma.Attention...
	rows, err := db.Select[row](ctx, `
		select monitor,
			date_bin(make_interval(secs => ?), checked_at, ?) as starts_at,
			min(array_position(array['down', 'pending', 'maintenance', 'up'], status::text)) - 1 as attention,
			avg((status in ('up', 'maintenance'))::int)::float8 as uptime,
			avg(response_time) as response_time
		from monitor_checks
		where monitor in (?) and checked_at >= ?
		group by 1, 2`,
		shown.length.Seconds(), start, db.In(monitors), start)
	if err != nil {
		return nil, err
	}

	parts := map[string][]part{}
	for _, monitor := range monitors {
		parts[monitor] = make([]part, shown.parts)
		for i := range parts[monitor] {
			parts[monitor][i].StartsAt = start.Add(time.Duration(i) * shown.length)
		}
	}
	for _, row := range rows {
		status := uptimekuma.Attention[row.Attention]
		if status == uptimekuma.Down && row.Uptime > 0 {
			status = partial
		}

		if i := int(row.StartsAt.Sub(start) / shown.length); i < shown.parts {
			parts[row.Monitor][i] = part{row.StartsAt, status, &row.Uptime, row.ResponseTime}
		}
	}

	return parts, nil
}

// findChanges returns the latest changes of a monitor's status, with the newest first.
func findChanges(ctx context.Context, monitor string) ([]change, error) {
	checks, err := model.Query[models.MonitorCheck]().
		WhereEq("monitor", monitor).
		WhereEq("changed", true).
		Latest("checked_at").
		Limit(20).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	changes := make([]change, len(checks))
	for i, check := range checks {
		changes[i] = change{Status: check.Status, At: check.CheckedAt}
		if i > 0 {
			changes[i].Until = &checks[i-1].CheckedAt
		}
	}

	return changes, nil
}
