// Package whatsappdiagnostics tells why WhatsApp shows nothing or sends nothing: it asks Wasla the questions that
// the logs of the two containers would answer, and puts the answers on one page.
package whatsappdiagnostics

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/wasla"
)

const (
	OK      = "ok"
	Warning = "warning"
	Failed  = "failed"
)

// Check is one thing that has to work for WhatsApp to work, with what was found and what to do if it doesn't.
type Check struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

type numberLine struct {
	Name        string     `json:"name"`
	SessionID   string     `json:"session_id"`
	FlokiStatus string     `json:"floki_status"`
	WaslaStatus string     `json:"wasla_status"`
	LastEventAt *time.Time `json:"last_event_at"`
}

func Show(r *web.Request) *web.Response {
	checks, numbers, err := Run(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "WhatsApp diagnostics"})

	hostname, _ := os.Hostname()

	return inertia.Render("whatsapp/Diagnostics", inertia.Props{
		"checks":  checks,
		"numbers": numbers,
		"ranAt":   date.Now(r),
		"setup": map[string]any{
			"waslaUrl":   services.From(r).Wasla.URL(),
			"hostname":   hostname,
			"webhookUrl": fmt.Sprintf("http://%s:8000/webhooks/wasla", hostname),
		},
	})
}

// Run asks Wasla the questions, for the user of the request. A check that can't be made says why instead of failing
// the page.
func Run(r *web.Request) ([]Check, []numberLine, error) {
	client := services.From(r).Wasla
	var checks []Check

	checks = append(checks, configuration(client))

	status, latency, serverTime, upErr := client.Up(r)
	reach := reachability(client, status, latency, upErr)
	checks = append(checks, reach)

	var sessions []wasla.Session
	signature := Check{Name: "Wasla accepts Floki's signature", Status: Failed, Detail: "Not tried: Wasla isn't reachable."}
	if reach.Status != Failed && client.IsConfigured() {
		found, err := client.Sessions(r)
		signature = signed(len(found), err)
		sessions = found
	}
	checks = append(checks, signature)

	checks = append(checks, clocks(r, serverTime))

	user := models.CurrentUser(r)
	owned, err := model.Related[models.WhatsappNumber](user, "whatsapp_numbers").OrderBy("id").Get(r)
	if err != nil {
		return nil, nil, err
	}

	lines, mismatch, err := numbers(r, owned, sessions, signature.Status == OK)
	if err != nil {
		return nil, nil, err
	}
	checks = append(checks, mismatch)

	hooks, err := webhooks(r, owned)
	if err != nil {
		return nil, nil, err
	}
	checks = append(checks, hooks)

	sending, err := sends(r, owned)
	if err != nil {
		return nil, nil, err
	}
	checks = append(checks, sending)

	return checks, lines, nil
}

func configuration(client *wasla.Client) Check {
	check := Check{Name: "Floki's settings", Status: OK}
	if !client.IsConfigured() {
		check.Status = Failed
		check.Detail = "WASLA_SECRET isn't set in Floki, so Floki neither calls Wasla nor accepts its webhooks."
		check.Fix = "Set WASLA_SECRET (openssl rand -hex 32) in Floki and in Wasla, to the same value, then redeploy both."

		return check
	}

	check.Detail = fmt.Sprintf("WASLA_URL is %s. WASLA_SECRET is set (%d characters, SHA-256 starts with %s).",
		client.URL(), client.SecretLength(), client.Fingerprint())
	if problems := client.SecretProblems(); len(problems) > 0 {
		check.Status = Warning
		check.Detail += " " + problems[0]
		check.Fix = "Fix the variable. Compare the SHA-256 start with the one in Wasla's container: printf %s \"$WASLA_SECRET\" | sha256sum | cut -c1-8"
	} else {
		check.Fix = "To compare with Wasla, run in its container: printf %s \"$WASLA_SECRET\" | sha256sum | cut -c1-8 (it must print " + client.Fingerprint() + ")."
	}
	if client.URL() == wasla.DefaultURL {
		check.Detail += " That is the default: if WASLA_URL isn't set, the container of Wasla must be named `wasla` on Floki's Docker network."
	}

	return check
}

func reachability(client *wasla.Client, status int, latency time.Duration, err error) Check {
	check := Check{Name: "Wasla is reachable"}
	switch {
	case errors.Is(err, wasla.ErrNotConfigured):
		check.Status = Failed
		check.Detail = "Floki has no WASLA_URL or WASLA_SECRET."
	case err != nil:
		check.Status = Failed
		check.Detail = err.Error()
		check.Fix = "Wasla's container isn't running, or isn't on Floki's Docker network, or WASLA_URL names it wrongly. Check `docker network inspect <network>` lists both containers, and that WASLA_URL uses the name or alias that Wasla has there."
	case status != http.StatusOK:
		check.Status = Failed
		check.Detail = fmt.Sprintf("GET %s/up answered %d.", client.URL(), status)
		check.Fix = "Something answers there, but it isn't a healthy Wasla: read Wasla's logs, and check that WASLA_URL isn't another app."
	default:
		check.Status = OK
		check.Detail = fmt.Sprintf("GET %s/up answered 200 in %d ms.", client.URL(), latency.Milliseconds())
	}

	return check
}

func signed(count int, err error) Check {
	check := Check{Name: "Wasla accepts Floki's signature"}
	if err == nil {
		check.Status = OK
		check.Detail = fmt.Sprintf("A signed GET /api/v1/sessions was accepted: Wasla has %d session(s).", count)

		return check
	}

	check.Status = Failed
	check.Detail = err.Error()
	if declined, ok := errors.AsType[*wasla.Error](err); ok {
		check.Detail = fmt.Sprintf("Wasla answered %d: %s.", declined.Status, declined.Error())
		check.Fix = declined.Hint()
	} else if errors.Is(err, wasla.ErrNotConfigured) {
		check.Fix = "Set WASLA_SECRET."
	}

	return check
}

func clocks(r *web.Request, serverTime time.Time) Check {
	check := Check{Name: "Clocks agree"}
	if serverTime.IsZero() {
		check.Status = Warning
		check.Detail = "Wasla's clock couldn't be read (no Date header)."

		return check
	}

	skew := serverTime.Sub(date.Now(r))
	// The Date header has a resolution of one second.
	switch {
	case skew.Abs() > wasla.Tolerance-30*time.Second:
		check.Status = Failed
		check.Fix = "Signatures are only good for 5 minutes: sync both servers' clocks (NTP), and compare `date -u` in both containers."
	case skew.Abs() > time.Minute:
		check.Status = Warning
		check.Fix = "Close to the 5 minute limit of signatures: sync the clocks (NTP)."
	default:
		check.Status = OK
	}
	check.Detail = fmt.Sprintf("Wasla's clock is %s Floki's.", describeSkew(skew))

	return check
}

func describeSkew(skew time.Duration) string {
	if skew.Abs() < 2*time.Second {
		return "the same as"
	}
	if skew > 0 {
		return skew.Round(time.Second).String() + " ahead of"
	}

	return (-skew).Round(time.Second).String() + " behind"
}

func numbers(r *web.Request, owned []models.WhatsappNumber, sessions []wasla.Session, known bool) ([]numberLine, Check, error) {
	check := Check{Name: "Numbers match Wasla's sessions", Status: OK}
	lines := make([]numberLine, 0, len(owned))
	var missing, differing []string

	for _, number := range owned {
		lastEvent, err := db.Table("wasla_webhook_events").WhereEq("session", number.SessionID).Max[*time.Time](r, "received_at")
		if err != nil {
			return nil, check, err
		}

		line := numberLine{Name: number.Name, SessionID: number.SessionID, FlokiStatus: number.Status, LastEventAt: lastEvent}
		if known {
			index := slices.IndexFunc(sessions, func(s wasla.Session) bool { return s.ID == number.SessionID })
			if index < 0 {
				line.WaslaStatus = "unknown to Wasla"
				missing = append(missing, number.Name)
			} else {
				line.WaslaStatus = sessions[index].Status
				if want := expected(sessions[index].Status); want != number.Status {
					differing = append(differing, fmt.Sprintf("%s (Floki %s, Wasla %s)", number.Name, number.Status, sessions[index].Status))
				}
			}
		}
		lines = append(lines, line)
	}

	switch {
	case !known:
		check.Status = Warning
		check.Detail = "Not compared: Wasla can't be asked yet."
	case len(owned) == 0:
		check.Detail = "No numbers in Floki yet."
	case len(missing) > 0:
		check.Status = Failed
		check.Detail = fmt.Sprintf("Wasla doesn't have the session of: %v.", missing)
		check.Fix = "Wasla lost its sessions (a new database or volume), or Floki points at another Wasla. Open each number and press `Show the QR code` to create the session again."
	case len(differing) > 0:
		check.Status = Warning
		check.Detail = fmt.Sprintf("Different status in Floki and Wasla: %v.", differing)
		check.Fix = "Floki follows Wasla's status through webhooks, and through polling while a number waits to be linked. A number that stays different once linked means webhooks aren't arriving: see the next check."
	default:
		check.Detail = fmt.Sprintf("%d number(s), all known to Wasla with the same status.", len(owned))
	}

	return lines, check, nil
}

// expected is Floki's status for a status of Wasla's session.
func expected(waslaStatus string) string {
	switch waslaStatus {
	case wasla.StatusQR:
		return models.NumberPairing
	case wasla.StatusNew, "":
		return models.NumberPending
	}

	return waslaStatus
}

func webhooks(r *web.Request, owned []models.WhatsappNumber) (Check, error) {
	check := Check{Name: "Wasla's webhooks arrive"}

	last, err := db.Table("wasla_webhook_events").Max[*time.Time](r, "received_at")
	if err != nil {
		return check, err
	}
	day, err := db.Table("wasla_webhook_events").WhereGt("received_at", date.Now(r).Add(-24*time.Hour)).Count(r)
	if err != nil {
		return check, err
	}
	rejected, rejections := wasla.LastRejection()

	hostname, _ := os.Hostname()
	url := fmt.Sprintf("http://%s:8000/webhooks/wasla", hostname)
	linked := slices.ContainsFunc(owned, func(n models.WhatsappNumber) bool { return n.IsLinked() })

	switch {
	case rejected != nil && (last == nil || rejected.At.After(*last)):
		check.Status = Failed
		check.Detail = fmt.Sprintf("Floki refused %d webhook(s) since it started; the latest at %s: %s (timestamp %s of Floki's clock).",
			rejections, rejected.At.UTC().Format("15:04:05 UTC"), rejected.Reason, rejected.Skew.Round(time.Second))
		check.Fix = "Reason `does not match`: WASLA_SECRET differs between the two. Reason `outside the tolerance`: the clocks differ. Grep Floki's logs for `wasla webhook refused`."
	case last == nil && linked:
		check.Status = Failed
		check.Detail = "Wasla has never posted an event to Floki, though a number is linked: it can't be getting to /webhooks/wasla, so no chats arrive and sent messages stay queued."
		check.Fix = "In Wasla, FLOKI_WEBHOOK_URL must be an address that Wasla's container reaches, such as " + url +
			" (this container's hostname) or the name that Floki has on the shared network. Wasla retries for a day: grep its logs for `floki webhook answered`."
	case last == nil:
		check.Status = Warning
		check.Detail = "No event has arrived yet. It's expected until a number is linked, since the first one comes with the QR code."
		check.Fix = "Wasla's FLOKI_WEBHOOK_URL should be " + url + " (this container's hostname) or the name that Floki has on the shared network."
	default:
		check.Status = OK
		check.Detail = fmt.Sprintf("The latest event arrived %s ago (%s); %d in the last 24 hours.",
			date.Now(r).Sub(*last).Round(time.Second), last.UTC().Format("2006-01-02 15:04:05 UTC"), day)
	}

	return check, nil
}

func sends(r *web.Request, owned []models.WhatsappNumber) (Check, error) {
	check := Check{Name: "Messages go out", Status: OK}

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

	check.Detail = fmt.Sprintf("%d message(s) failed in the last 24 hours; %d still wait to be sent for more than 5 minutes.", failed, stuck)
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
		check.Fix = "Wasla accepted them, but Floki hasn't heard that they went out: webhooks aren't arriving (see the check above), or Wasla can't send (grep its logs for `messages.send`)."
	}

	return check, nil
}
