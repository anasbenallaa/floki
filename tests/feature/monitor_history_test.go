package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/uptimekuma"
)

// noon is the start of a part in every period.
var noon = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

func createCheck(client *laraveltest.Client, at time.Time, status uptimekuma.Status, change func(*models.MonitorCheck)) {
	client.Create(factories.MonitorCheck, func(c *models.MonitorCheck) {
		c.CheckedAt, c.Status = at, status
		if change != nil {
			change(c)
		}
	})
}

func TestTheStatusOfTheMonitorsIsRecorded(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	answer := httpclienttest.Text(metrics)
	httpclienttest.New(client).Respond("*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		return answer
	}))

	record := func() {
		t.Helper()
		if err := client.Tick("record-monitor-checks"); err != nil {
			t.Fatal(err)
		}
	}

	client.TravelTo(noon.Add(time.Second))
	record()

	client.AssertDatabaseCount("monitor_checks", 4)
	client.AssertDatabaseHas("monitor_checks", db.Values{"monitor": "1", "status": "up", "response_time": 42, "changed": true, "checked_at": noon})
	client.AssertDatabaseHas("monitor_checks", db.Values{"monitor": "2", "status": "down", "response_time": nil, "changed": true})

	// Another server records the same checks...
	client.Travel(10 * time.Second)
	record()
	client.AssertDatabaseCount("monitor_checks", 4)

	client.Travel(30 * time.Second)
	record()
	client.AssertDatabaseCount("monitor_checks", 8)
	client.AssertDatabaseHas("monitor_checks", db.Values{"monitor": "1", "changed": false, "checked_at": noon.Add(30 * time.Second)})

	client.Travel(30 * time.Second)
	answer = httpclienttest.Text(strings.ReplaceAll(metrics, `monitor_hostname="null",monitor_port="null"} 1`, `monitor_hostname="null",monitor_port="null"} 0`))
	record()
	client.AssertDatabaseHas("monitor_checks", db.Values{"monitor": "1", "status": "down", "changed": true, "checked_at": noon.Add(time.Minute)})
	client.AssertDatabaseHas("monitor_checks", db.Values{"monitor": "2", "status": "down", "changed": false, "checked_at": noon.Add(time.Minute)})

	client.Travel(30 * time.Second)
	answer = httpclienttest.Status(502)
	record()
	client.AssertDatabaseCount("monitor_checks", 12)
}

func TestNothingIsRecordedWithoutUptimeKuma(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"UPTIME_KUMA_URL": "", "UPTIME_KUMA_API_KEY": ""}))
	kuma := httpclienttest.New(client)

	if err := client.Tick("record-monitor-checks"); err != nil {
		t.Fatal(err)
	}

	kuma.AssertNothingSent()
	client.AssertDatabaseCount("monitor_checks", 0)
}

func TestOldChecksAreDeletedExceptChanges(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	httpclienttest.New(client).Respond("*", httpclienttest.Text("# TYPE monitor_status gauge"))
	client.TravelTo(noon)

	createCheck(client, noon.AddDate(0, 0, -7), uptimekuma.Up, nil)
	createCheck(client, noon.AddDate(0, 0, -9), uptimekuma.Up, nil)
	createCheck(client, noon.AddDate(0, 0, -10), uptimekuma.Up, func(c *models.MonitorCheck) { c.Changed = true })

	if err := client.Tick("record-monitor-checks"); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("monitor_checks", 2)
	client.AssertDatabaseMissing("monitor_checks", db.Values{"checked_at": noon.AddDate(0, 0, -9)})
}

func TestAMonitorHasAHistory(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	httpclienttest.New(client).Respond("*", httpclienttest.Text(metrics))
	client.TravelTo(noon.Add(90 * time.Second))
	user := client.Create(factories.User)

	changed := func(c *models.MonitorCheck) { c.Changed = true }
	createCheck(client, noon.Add(-2*time.Hour), uptimekuma.Up, changed)
	createCheck(client, noon.Add(-2*time.Minute), uptimekuma.Down, func(c *models.MonitorCheck) { c.ResponseTime = nil })
	createCheck(client, noon, uptimekuma.Up, nil)
	createCheck(client, noon.Add(30*time.Second), uptimekuma.Down, func(c *models.MonitorCheck) { c.Changed, c.ResponseTime = true, nil })
	createCheck(client, noon.Add(time.Minute), uptimekuma.Up, changed)
	createCheck(client, noon.Add(90*time.Second), uptimekuma.Up, func(c *models.MonitorCheck) { c.ResponseTime = new(20.0) })
	createCheck(client, noon.Add(time.Minute), uptimekuma.Maintenance, func(c *models.MonitorCheck) { c.Monitor = "2" })

	client.Get("/uptime/http/1").AssertRedirect("/login")

	page := client.ActingAs(&user).Get("/uptime/http/1").
		AssertInertia("uptime/Index").
		AssertProp("type", "http").
		AssertProp("monitor", "1").
		AssertProp("period", "hour").
		AssertProp("history.partLength", 60).
		AssertPropMissing("history.parts.60").
		AssertProp("history.parts.56", map[string]any{"startsAt": noon.Add(-2 * time.Minute), "status": "down", "uptime": 0, "responseTime": nil}).
		AssertProp("history.parts.57", map[string]any{"startsAt": noon.Add(-time.Minute), "status": "", "uptime": nil, "responseTime": nil}).
		AssertProp("history.parts.58", map[string]any{"startsAt": noon, "status": "partial", "uptime": 0.5, "responseTime": 10}).
		AssertProp("history.parts.59", map[string]any{"startsAt": noon.Add(time.Minute), "status": "up", "uptime": 1, "responseTime": 15}).
		AssertProp("history.changes", []map[string]any{
			{"status": "up", "at": noon.Add(time.Minute), "until": nil},
			{"status": "down", "at": noon.Add(30 * time.Second), "until": noon.Add(time.Minute)},
			{"status": "up", "at": noon.Add(-2 * time.Hour), "until": noon.Add(30 * time.Second)},
		})

	page.LoadDeferredProps().
		AssertProp("uptime.monitors.0.recent.29", "maintenance").
		AssertProp("uptime.monitors.3.recent.27", "").
		AssertProp("uptime.monitors.3.recent.28", "down").
		AssertProp("uptime.monitors.3.recent.29", "partial")

	client.ActingAs(&user).Get("/uptime/http/1?period=day").
		AssertProp("period", "day").
		AssertPropMissing("history.parts.48").
		AssertProp("history.parts.43.status", "up").
		AssertProp("history.parts.44.status", "").
		AssertProp("history.parts.46.status", "down").
		AssertProp("history.parts.47.status", "partial")

	client.ActingAs(&user).Get("/uptime/http/1?period=week").
		AssertPropMissing("history.parts.56").
		AssertProp("history.parts.53.status", "").
		AssertProp("history.parts.54.status", "partial").
		AssertProp("history.parts.55.uptime", 0.75)

	client.ActingAs(&user).Get("/uptime/http/1?period=century").AssertProp("period", "hour")
}
