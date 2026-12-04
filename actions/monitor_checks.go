package actions

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/uptimekuma"
)

// MonitorCheckInterval is short enough to notice every change of monitors that Uptime Kuma checks once a minute.
const MonitorCheckInterval = 30 * time.Second

// RecordMonitorChecks keeps the history of the monitors, as Uptime Kuma only tells how they are right now.
func RecordMonitorChecks(ctx context.Context) error {
	kuma := services.From(ctx).UptimeKuma
	if !kuma.IsConnected() {
		return nil
	}

	monitors, err := kuma.Monitors(ctx)
	if err != nil {
		slog.WarnContext(ctx, "The monitors couldn't be read from Uptime Kuma.", "error", err)

		return nil
	}

	statuses, err := lastStatuses(ctx)
	if err != nil {
		return err
	}

	// During a deployment, two servers may record the same checks, and the second ones are ignored...
	checkedAt := date.Now(ctx).Truncate(MonitorCheckInterval)

	var checks []db.Values
	var wentDown []uptimekuma.Monitor
	for _, monitor := range monitors {
		changed := monitor.Status != statuses[monitor.ID]
		if changed && monitor.Status == uptimekuma.Down {
			wentDown = append(wentDown, monitor)
		}

		checks = append(checks, db.Values{
			"monitor":       monitor.ID,
			"status":        monitor.Status,
			"response_time": monitor.ResponseTime,
			"changed":       changed,
			"checked_at":    checkedAt,
		})
	}

	if len(checks) > 0 {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			recorded, err := db.Table("monitor_checks").InsertOrIgnore(ctx, checks...)
			if err != nil || recorded == 0 {
				return err
			}

			return alertAbout(ctx, wentDown)
		})
		if err != nil {
			return err
		}
	}

	_, err = model.Query[models.MonitorCheck]().
		WhereEq("changed", false).
		Where("checked_at", "<", checkedAt.AddDate(0, 0, -8)).
		Delete(ctx)

	return err
}

// alertAbout tells every user which monitors went down.
func alertAbout(ctx context.Context, monitors []uptimekuma.Monitor) error {
	if len(monitors) == 0 {
		return nil
	}

	users, err := model.Query[models.User]().Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	var alerts []models.Alert
	for _, user := range users {
		for _, monitor := range monitors {
			check := "check"
			if monitor.Address != "" {
				check += " of " + monitor.Address
			}

			alerts = append(alerts, models.Alert{
				UserID:      user,
				Category:    "Uptime",
				Title:       monitor.Name + " is down",
				Description: fmt.Sprintf("Uptime Kuma's %s failed.", check),
				URL:         fmt.Sprintf("/uptime/%s/%s", monitor.Type, url.PathEscape(monitor.ID)),
			})
		}
	}

	return model.CreateMany(ctx, alerts)
}

func lastStatuses(ctx context.Context) (map[string]uptimekuma.Status, error) {
	changes, err := db.Select[models.MonitorCheck](ctx,
		"select distinct on (monitor) * from monitor_checks where changed order by monitor, checked_at desc")
	if err != nil {
		return nil, err
	}

	statuses := map[string]uptimekuma.Status{}
	for _, change := range changes {
		statuses[change.Monitor] = change.Status
	}

	return statuses, nil
}
