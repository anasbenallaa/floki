package monitors

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
	"app/uptimekuma"
)

type Uptime struct {
	Monitors []listedMonitor `json:"monitors"`
	// Problem says why the monitors are unknown.
	Problem   string    `json:"problem"`
	CheckedAt time.Time `json:"checkedAt"`
}

type listedMonitor struct {
	uptimekuma.Monitor

	// Recent has the statuses of the last hour.
	Recent []uptimekuma.Status `json:"recent"`
}

func Index(r *web.Request) *web.Response {
	return render(r, inertia.Props{
		"type":    r.PathValue("type"),
		"monitor": nil,
		"period":  nil,
		"history": nil,
	})
}

func Show(r *web.Request) *web.Response {
	monitor := r.PathValue("monitor")

	name := r.URL.Query().Get("period")
	shown, ok := periods[name]
	if !ok {
		name, shown = "hour", periods["hour"]
	}

	return render(r, inertia.Props{
		"type":    r.PathValue("type"),
		"monitor": monitor,
		"period":  name,
		"history": inertia.Lazy(func(ctx context.Context) (history, error) {
			return findHistory(ctx, monitor, shown)
		}),
	})
}

// render gives all pages the same component, which keeps the monitors it has while going from one page to another.
func render(r *web.Request, props inertia.Props) *web.Response {
	head.Merge(r, head.Head{Title: "Uptime"})

	if !services.From(r).UptimeKuma.IsConnected() {
		return inertia.Render("uptime/Connect")
	}

	props["uptime"] = inertia.Defer(FindUptime)

	return inertia.Render("uptime/Index", props)
}

// FindUptime returns the monitors of Uptime Kuma with their last hour, or the problem that kept them from being read.
func FindUptime(ctx context.Context) (Uptime, error) {
	monitors, err := services.From(ctx).UptimeKuma.Monitors(ctx)
	if err != nil {
		slog.WarnContext(ctx, "The monitors couldn't be read from Uptime Kuma.", "error", err)

		return Uptime{Problem: problem(err), CheckedAt: date.Now(ctx)}, nil
	}

	ids := make([]string, len(monitors))
	for i, monitor := range monitors {
		ids[i] = monitor.ID
	}

	parts, err := findParts(ctx, recent, ids...)
	if err != nil {
		return Uptime{}, err
	}

	listed := make([]listedMonitor, len(monitors))
	for i, monitor := range monitors {
		listed[i].Monitor = monitor
		for _, part := range parts[monitor.ID] {
			listed[i].Recent = append(listed[i].Recent, part.Status)
		}
	}

	return Uptime{Monitors: listed, CheckedAt: date.Now(ctx)}, nil
}

func problem(err error) string {
	switch {
	case errors.Is(err, uptimekuma.ErrKeyRefused):
		return "Uptime Kuma refused the API key. Check that UPTIME_KUMA_API_KEY is a key that's still active."
	case errors.Is(err, uptimekuma.ErrNoMetrics):
		return "Something else than Uptime Kuma answered. Check that UPTIME_KUMA_URL is its address."
	default:
		return "Uptime Kuma isn't answering. It may be down, or UPTIME_KUMA_URL may be wrong."
	}
}
