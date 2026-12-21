// Package whatsappdiagnostics reports the health of Floki's embedded WhatsApp engine, its linked numbers, and its
// outbound message queue.
package whatsappdiagnostics

import (
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/whatsapp"
)

const (
	OK      = "ok"
	Warning = "warning"
	Failed  = "failed"
)

type Check struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

type Line struct {
	Name         string     `json:"name"`
	SessionID    string     `json:"session_id"`
	Status       string     `json:"status"`
	EngineStatus string     `json:"engine_status"`
	LastSeenAt   *time.Time `json:"last_seen_at"`
}

func Show(r *web.Request) *web.Response {
	engine := services.From(r).WhatsApp

	owned, err := model.Related[models.WhatsappNumber](models.CurrentUser(r), "whatsapp_numbers").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	snapshots := map[string]whatsapp.Snapshot{}
	for _, snap := range engine.Gateway.List() {
		snapshots[snap.ID] = snap
	}

	checks := []Check{
		engineCheck(engine),
		numbersCheck(owned, snapshots),
	}
	sendCheck, err := sends(r, owned)
	if err != nil {
		return web.Fail(err)
	}
	checks = append(checks, sendCheck)

	lines := make([]Line, 0, len(owned))
	for _, number := range owned {
		engineStatus := "not loaded"
		if snap, ok := snapshots[number.SessionID]; ok {
			engineStatus = string(snap.Status)
		}
		lines = append(lines, Line{
			Name:         number.Name,
			SessionID:    number.SessionID,
			Status:       number.Status,
			EngineStatus: engineStatus,
			LastSeenAt:   number.LastSeenAt,
		})
	}

	head.Merge(r, head.Head{Title: "WhatsApp diagnostics"})

	return inertia.Render("whatsapp/Diagnostics", inertia.Props{
		"checks":  checks,
		"numbers": lines,
		"ranAt":   date.Now(r).UTC(),
		"config": map[string]any{
			"minIntervalSeconds": engine.MinIntervalSeconds,
		},
	})
}

func engineCheck(engine *whatsapp.Engine) Check {
	if err := engine.Gateway.RestoreError(); err != nil {
		return Check{
			Name:   "Embedded WhatsApp engine",
			Status: Failed,
			Detail: "Startup or restore failed: " + err.Error(),
			Fix:    "Check Postgres connectivity and server logs, then restart Floki (run a single replica only).",
		}
	}
	if !engine.Gateway.IsRunning() {
		return Check{
			Name:   "Embedded WhatsApp engine",
			Status: Warning,
			Detail: "Engine is not started yet in this process.",
			Fix:    "The engine starts automatically on server boot or when pairing a number.",
		}
	}

	return Check{
		Name:   "Embedded WhatsApp engine",
		Status: OK,
		Detail: fmt.Sprintf("Running in-process with Postgres device storage (%d active session(s) in memory).", len(engine.Gateway.List())),
	}
}

func numbersCheck(owned []models.WhatsappNumber, snapshots map[string]whatsapp.Snapshot) Check {
	if len(owned) == 0 {
		return Check{Name: "Linked numbers", Status: OK, Detail: "No numbers configured yet."}
	}

	connected := 0
	unlinked := 0
	for _, n := range owned {
		if snap, ok := snapshots[n.SessionID]; ok && snap.Status == whatsapp.StatusConnected {
			connected++
		} else if n.Status == models.NumberConnected {
			connected++
		}
		if !n.IsLinked() {
			unlinked++
		}
	}

	detail := fmt.Sprintf("%d of %d number(s) connected.", connected, len(owned))
	if unlinked > 0 {
		return Check{
			Name:   "Linked numbers",
			Status: Warning,
			Detail: fmt.Sprintf("%s %d need(s) QR or pairing-code linking.", detail, unlinked),
			Fix:    "Open any unlinked number and scan its QR code with WhatsApp on your phone.",
		}
	}
	if connected < len(owned) {
		return Check{
			Name:   "Linked numbers",
			Status: Warning,
			Detail: detail,
			Fix:    "Disconnected numbers reconnect automatically; if one stays offline, open it and re-link via QR.",
		}
	}

	return Check{Name: "Linked numbers", Status: OK, Detail: detail}
}

func sends(r *web.Request, owned []models.WhatsappNumber) (Check, error) {
	check := Check{Name: "Outbound queue", Status: OK}

	ids := make([]int64, 0, len(owned))
	for _, number := range owned {
		ids = append(ids, number.ID)
	}
	if len(ids) == 0 {
		check.Detail = "No numbers yet."

		return check, nil
	}

	now := date.Now(r)
	stuck, err := db.Table("whatsapp_messages").WhereIn("whatsapp_number_id", ids).WhereEq("direction", models.MessageOut).
		WhereIn("status", []string{models.MessagePending, models.MessageQueued}).WhereLt("created_at", now.Add(-5*time.Minute)).Count(r)
	if err != nil {
		return check, err
	}
	failed, err := db.Table("whatsapp_messages").WhereIn("whatsapp_number_id", ids).WhereEq("direction", models.MessageOut).
		WhereEq("status", models.MessageFailed).WhereGt("created_at", now.Add(-24*time.Hour)).Count(r)
	if err != nil {
		return check, err
	}

	check.Detail = fmt.Sprintf("%d message(s) failed in the last 24 hours; %d queued for more than 5 minutes.", failed, stuck)
	if failed > 0 {
		reason, err := db.Table("whatsapp_messages").WhereIn("whatsapp_number_id", ids).WhereEq("status", models.MessageFailed).
			WhereNotNull("error").OrderByDesc("id").Value[string](r, "error")
		if err == nil {
			check.Detail += " Latest error: " + reason
		}
		check.Status = Warning
	}
	if stuck > 0 {
		check.Status = Warning
		check.Fix = "Check that the number is connected and only a single Floki replica is running."
	}

	return check, nil
}
