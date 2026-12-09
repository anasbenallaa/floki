package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const metrics = `# HELP monitor_uptime_ratio Uptime ratio calculated over sliding window specified by the 'window' label. (0.0 - 1.0)
# TYPE monitor_uptime_ratio gauge
monitor_uptime_ratio{monitor_id="1",monitor_name="Shop \"main\" {site}",monitor_type="http",monitor_url="https://me:secret@shop.example.com/health/?token=secret",monitor_hostname="null",monitor_port="null",window="1d"} 1
monitor_uptime_ratio{monitor_id="1",monitor_name="Shop \"main\" {site}",monitor_type="http",monitor_url="https://me:secret@shop.example.com/health/?token=secret",monitor_hostname="null",monitor_port="null",window="30d"} 0.9987
monitor_uptime_ratio{monitor_id="1",monitor_name="Shop \"main\" {site}",monitor_type="http",monitor_url="https://me:secret@shop.example.com/health/?token=secret",monitor_hostname="null",monitor_port="null",window="365d"} 0.5

# HELP monitor_response_time_seconds Average response time in seconds calculated over sliding window specified by the 'window' label
# TYPE monitor_response_time_seconds gauge
monitor_response_time_seconds{monitor_id="1",monitor_name="Shop \"main\" {site}",monitor_type="http",monitor_url="https://me:secret@shop.example.com/health/?token=secret",monitor_hostname="null",monitor_port="null",window="1d"} 0.0125
monitor_response_time_seconds{monitor_id="1",monitor_name="Shop \"main\" {site}",monitor_type="http",monitor_url="https://me:secret@shop.example.com/health/?token=secret",monitor_hostname="null",monitor_port="null",window="30d"} 0.5

# HELP monitor_response_time Monitor Response Time (ms)
# TYPE monitor_response_time gauge
monitor_response_time{monitor_id="1",monitor_name="Shop \"main\" {site}",monitor_type="http",monitor_url="https://me:secret@shop.example.com/health/?token=secret",monitor_hostname="null",monitor_port="null"} 42
monitor_response_time{monitor_id="2",monitor_name="Server",monitor_type="port",monitor_url="null",monitor_hostname="10.0.0.1",monitor_port="22"} 10007
monitor_response_time{monitor_id="5",monitor_name="Mail",monitor_type="ping",monitor_url="null",monitor_hostname="mail.example.com",monitor_port="null"} -1

# HELP monitor_status Monitor Status (1 = UP, 0= DOWN, 2= PENDING, 3= MAINTENANCE)
# TYPE monitor_status gauge
monitor_status{monitor_id="1",monitor_name="Shop \"main\" {site}",monitor_type="http",monitor_url="https://me:secret@shop.example.com/health/?token=secret",monitor_hostname="null",monitor_port="null"} 1
monitor_status{monitor_id="2",monitor_name="Server",monitor_type="port",monitor_url="null",monitor_hostname="10.0.0.1",monitor_port="22"} 0
monitor_status{monitor_id="3",monitor_name="Backup",monitor_type="push",monitor_url="https://",monitor_hostname="null",monitor_port="null"} 2
monitor_status{monitor_id="4",monitor_name="Everything",monitor_type="group",monitor_url="null",monitor_hostname="null",monitor_port="null"} 0
monitor_status{monitor_id="5",monitor_name="Mail",monitor_type="ping",monitor_url="null",monitor_hostname="mail.example.com",monitor_port="null"} 3
`

func withUptimeKuma() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"UPTIME_KUMA_URL":     "https://status.example.com/",
		"UPTIME_KUMA_API_KEY": "uk1_secret",
	})
}

func TestUptimeNeedsAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/uptime").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/uptime").AssertRedirect("/email/verify")
}

func TestUptimeShowsTheMonitorsThatNeedAttentionFirst(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	kuma := httpclienttest.New(client).
		Respond("https://status.example.com/metrics", httpclienttest.Text(metrics)).
		PreventStrayRequests()
	user := client.Create(factories.User)

	page := client.ActingAs(&user).Get("/uptime").
		AssertInertia("uptime/Index").
		AssertDeferred("uptime")
	kuma.AssertNothingSent()

	nothing := make([]string, 30)
	page.LoadDeferredProps().
		AssertProp("uptime.problem", "").
		AssertProp("uptime.monitors", []map[string]any{
			{
				"id": "2", "name": "Server", "type": "port", "address": "10.0.0.1:22", "status": "down",
				"responseTime": nil, "dayResponseTime": nil,
				"dayUptime": nil, "monthUptime": nil, "yearUptime": nil, "tags": []string{}, "recent": nothing,
			},
			{
				"id": "3", "name": "Backup", "type": "push", "address": "", "status": "pending",
				"responseTime": nil, "dayResponseTime": nil,
				"dayUptime": nil, "monthUptime": nil, "yearUptime": nil, "tags": []string{}, "recent": nothing,
			},
			{
				"id": "5", "name": "Mail", "type": "ping", "address": "mail.example.com", "status": "maintenance",
				"responseTime": nil, "dayResponseTime": nil,
				"dayUptime": nil, "monthUptime": nil, "yearUptime": nil, "tags": []string{}, "recent": nothing,
			},
			{
				"id": "1", "name": `Shop "main" {site}`, "type": "http", "address": "shop.example.com/health", "status": "up",
				"responseTime": 42, "dayResponseTime": 12.5,
				"dayUptime": 1, "monthUptime": 0.9987, "yearUptime": 0.5, "tags": []string{}, "recent": nothing,
			},
		})

	kuma.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Authorization", "Basic OnVrMV9zZWNyZXQ=")
	})
}

func TestUptimeReadsTheTagsThatUptimeKumaAddsAsLabels(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	httpclienttest.New(client).Respond("*", httpclienttest.Text(`# TYPE monitor_status gauge
monitor_status{AcmeStaging="",env="prod,eu",monitor_id="1",monitor_name="Shop",monitor_type="http",monitor_url="https://shop.example.com",monitor_hostname="null",monitor_port="null"} 1
monitor_status{monitor_id="2",monitor_name="Server",monitor_type="port",monitor_url="null",monitor_hostname="10.0.0.1",monitor_port="22"} 1
monitor_uptime_ratio{AcmeStaging="",env="prod,eu",monitor_id="1",monitor_name="Shop",monitor_type="http",monitor_url="https://shop.example.com",monitor_hostname="null",monitor_port="null",window="1d"} 1
`))
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/uptime").LoadDeferredProps().
		AssertProp("uptime.monitors.0.name", "Server").
		AssertProp("uptime.monitors.0.tags", []string{}).
		AssertProp("uptime.monitors.1.name", "Shop").
		AssertProp("uptime.monitors.1.tags", []string{"Acme Staging", "env: eu", "env: prod"}).
		AssertProp("uptime.monitors.1.dayUptime", 1)
}

func TestUptimeCanShowOneTypeOfMonitors(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	kuma := httpclienttest.New(client).Respond("*", httpclienttest.Text(metrics))
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/uptime").AssertProp("type", "")

	page := client.ActingAs(&user).Get("/uptime/push").
		AssertInertia("uptime/Index").
		AssertProp("type", "push")
	page.ReloadOnly("type").AssertPropMissing("uptime")
	kuma.AssertNothingSent()

	// The sidebar shows the status of every type...
	page.LoadDeferredProps().AssertProp("uptime.monitors.0.type", "port")
}

func TestUptimeSaysWhyTheMonitorsAreUnknown(t *testing.T) {
	for name, test := range map[string]struct {
		answer  httpclienttest.Answer
		problem string
	}{
		"key refused": {
			httpclienttest.Status(401),
			"Uptime Kuma refused the API key. Check that UPTIME_KUMA_API_KEY is a key that's still active.",
		},
		"another address": {
			httpclienttest.Text("<!DOCTYPE html>"),
			"Something else than Uptime Kuma answered. Check that UPTIME_KUMA_URL is its address.",
		},
		"unreachable": {
			httpclienttest.FailedConnection(),
			"Uptime Kuma isn't answering. It may be down, or UPTIME_KUMA_URL may be wrong.",
		},
		"failing": {
			httpclienttest.Status(502),
			"Uptime Kuma isn't answering. It may be down, or UPTIME_KUMA_URL may be wrong.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, withUptimeKuma())
			httpclienttest.New(client).Respond("*", test.answer)
			user := client.Create(factories.User)

			client.ActingAs(&user).Get("/uptime").LoadDeferredProps().
				AssertProp("uptime.problem", test.problem).
				AssertProp("uptime.monitors", []any{})
		})
	}
}

func TestUptimeSaysHowToConnectUptimeKuma(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"UPTIME_KUMA_URL":     "https://status.example.com",
		"UPTIME_KUMA_API_KEY": "",
	}))
	kuma := httpclienttest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/uptime").AssertInertia("uptime/Connect")
	kuma.AssertNothingSent()
}

// Uptime Kuma leaves a monitor out of /metrics when it has a tag that was created after Uptime Kuma started.
// Floki shows every monitor that /metrics has, whatever its tags, so a missing monitor has to be fixed in Uptime Kuma
// by restarting it (see docs/uptime.md).
func TestUptimeShowsTheMonitorsOfEveryTag(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	httpclienttest.New(client).Respond("*", httpclienttest.Text(`# TYPE monitor_status gauge
monitor_status{NEXUDEV="",monitor_id="1",monitor_name="ND Server",monitor_type="port",monitor_url="https://",monitor_hostname="187.124.216.201",monitor_port="22"} 1
monitor_status{DENTAL="",NEXUDEV="",monitor_id="5",monitor_name="DI Server",monitor_type="port",monitor_url="https://",monitor_hostname="31.70.138.24",monitor_port="22"} 1
monitor_status{monitor_id="6",monitor_name="No tag",monitor_type="port",monitor_url="https://",monitor_hostname="10.0.0.6",monitor_port="22"} 1
`))
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/uptime").LoadDeferredProps().
		AssertProp("uptime.monitors.0.name", "DI Server").
		AssertProp("uptime.monitors.0.tags", []string{"DENTAL", "NEXUDEV"}).
		AssertProp("uptime.monitors.1.name", "ND Server").
		AssertProp("uptime.monitors.1.tags", []string{"NEXUDEV"}).
		AssertProp("uptime.monitors.2.name", "No tag").
		AssertProp("uptime.monitors.2.tags", []string{})
}
