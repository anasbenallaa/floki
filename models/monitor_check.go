package models

import (
	"time"

	"app/uptimekuma"
)

// MonitorCheck is what Uptime Kuma said about a monitor at some time.
type MonitorCheck struct {
	ID int64 `json:"-"`
	// Monitor is the ID that Uptime Kuma gave it.
	Monitor      string            `json:"-"`
	Status       uptimekuma.Status `json:"status"`
	ResponseTime *float64          `json:"response_time"`
	// Changed is whether the status was different, or unknown, before this check.
	Changed   bool      `json:"-"`
	CheckedAt time.Time `json:"checked_at"`
}
