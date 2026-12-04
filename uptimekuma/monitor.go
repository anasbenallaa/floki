package uptimekuma

import (
	"cmp"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"app/search"
)

type Status string

const (
	Up          Status = "up"
	Down        Status = "down"
	Pending     Status = "pending"
	Maintenance Status = "maintenance"
)

// statuses are in the order of the numbers that Uptime Kuma gives them.
var statuses = []Status{Down, Up, Pending, Maintenance}

// Attention has the statuses in the order of how much attention they need.
var Attention = []Status{Down, Pending, Maintenance, Up}

type Monitor struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Address string `json:"address"`
	Status  Status `json:"status"`
	// ResponseTime is in milliseconds, nil when the last check got no answer, and 0 for types without one.
	ResponseTime *float64 `json:"responseTime"`
	// DayResponseTime is the average, in milliseconds too.
	DayResponseTime *float64 `json:"dayResponseTime"`
	// DayUptime, MonthUptime and YearUptime go from 0 to 1.
	DayUptime   *float64 `json:"dayUptime"`
	MonthUptime *float64 `json:"monthUptime"`
	YearUptime  *float64 `json:"yearUptime"`
}

// databases are the types that are also found as a database.
var databases = []string{"mongodb", "mysql", "oracledb", "postgres", "redis", "sqlserver"}

// Page is where Floki shows the monitor.
func (m Monitor) Page() string {
	return fmt.Sprintf("/uptime/%s/%s", m.Type, url.PathEscape(m.ID))
}

func (m Monitor) SearchEntries() []search.Entry {
	entry := search.Entry{Label: m.Name, Detail: m.Address, Keywords: []string{m.Type}, URL: m.Page()}
	if slices.Contains(databases, m.Type) {
		entry.Keywords = append(entry.Keywords, "database", "db")
	}

	return []search.Entry{entry}
}

var (
	sample = regexp.MustCompile(`(?m)^(monitor_\w+)\{(.*)\} (\S+)$`)
	label  = regexp.MustCompile(`(\w+)="((?:[^"\\]|\\.)*)"`)

	unescape = strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\n`, "\n")
)

// parseMonitors reads the Prometheus metrics of Uptime Kuma, which has no other API for its monitors.
func parseMonitors(metrics string) ([]Monitor, error) {
	// Uptime Kuma answers unknown paths with its own page, and a proxy may answer with a login...
	if !strings.Contains(metrics, "# TYPE monitor_status ") {
		return nil, ErrNoMetrics
	}

	found := map[string]*Monitor{}
	for _, match := range sample.FindAllStringSubmatch(metrics, -1) {
		value, err := strconv.ParseFloat(match[3], 64)
		if err != nil {
			continue
		}

		labels := map[string]string{}
		for _, pair := range label.FindAllStringSubmatch(match[2], -1) {
			labels[pair[1]] = unescape.Replace(pair[2])
		}

		// Version 1 doesn't give IDs...
		id := cmp.Or(labels["monitor_id"], labels["monitor_name"])
		if found[id] == nil {
			found[id] = &Monitor{
				ID:      id,
				Name:    labels["monitor_name"],
				Type:    labels["monitor_type"],
				Address: address(labels),
			}
		}
		found[id].set(match[1], labels["window"], value)
	}

	monitors := []Monitor{}
	for _, monitor := range found {
		// For a check that failed, it's the time until Uptime Kuma gave up...
		if monitor.Status != Up {
			monitor.ResponseTime = nil
		}

		// A group only repeats the status of its monitors...
		if monitor.Status != "" && monitor.Type != "group" {
			monitors = append(monitors, *monitor)
		}
	}
	slices.SortFunc(monitors, func(a, b Monitor) int {
		return cmp.Or(
			cmp.Compare(slices.Index(Attention, a.Status), slices.Index(Attention, b.Status)),
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			cmp.Compare(a.ID, b.ID),
		)
	})

	return monitors, nil
}

func (m *Monitor) set(metric, window string, value float64) {
	// What Uptime Kuma doesn't know is negative or not a number...
	if !(value >= 0) {
		return
	}

	switch metric + window {
	case "monitor_status":
		if int(value) < len(statuses) {
			m.Status = statuses[int(value)]
		}
	case "monitor_response_time":
		m.ResponseTime = &value
	case "monitor_response_time_seconds1d":
		m.DayResponseTime = new(value * 1000)
	case "monitor_uptime_ratio1d":
		m.DayUptime = &value
	case "monitor_uptime_ratio30d":
		m.MonthUptime = &value
	case "monitor_uptime_ratio365d":
		m.YearUptime = &value
	}
}

// address is what the monitor checks, without the password or token that its URL may hold.
func address(labels map[string]string) string {
	if website, err := url.Parse(labels["monitor_url"]); err == nil && website.Host != "" {
		return website.Host + strings.TrimSuffix(website.Path, "/")
	}

	// Uptime Kuma writes a missing label as null...
	host, port := labels["monitor_hostname"], labels["monitor_port"]
	if host == "" || host == "null" {
		return ""
	}
	if port == "" || port == "null" {
		return host
	}

	return net.JoinHostPort(host, port)
}
