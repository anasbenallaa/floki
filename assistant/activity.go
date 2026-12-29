package assistant

import (
	"context"
	"sync"
)

// Activity is what the assistant is doing while it answers, for the chat to show.
type Activity struct {
	// Tool is the tool running now, or empty while the assistant thinks.
	Tool  string `json:"tool"`
	Label string `json:"label"`
}

var labels = map[string]string{
	"list-options":       "Looking up accounts and categories…",
	"list-transactions":  "Reading transactions…",
	"get-transaction":    "Reading a transaction…",
	"create-transaction": "Preparing a transaction…",
	"revenue-summary":    "Reading income…",
	"list-accounts":      "Reading accounts…",
	"list-invoices":      "Reading invoices…",
	"get-invoice":        "Reading an invoice…",
	"list-clients":       "Reading clients…",
	"list-expenses":      "Reading expenses…",
}

// running is the tool each user's assistant runs now, kept in memory: it only lives while a message is answered.
var running sync.Map

func noteActivity(_ context.Context, userID int64, tool string) {
	running.Store(userID, tool)
}

func clearActivity(_ context.Context, userID int64) {
	running.Delete(userID)
}

// CurrentActivity is what the user's assistant is doing, or thinking when no tool runs.
func CurrentActivity(_ context.Context, userID int64) Activity {
	value, found := running.Load(userID)
	tool, _ := value.(string)
	if !found || tool == "" {
		return Activity{Label: "Thinking…"}
	}

	label, known := labels[tool]
	if !known {
		label = "Working…"
	}

	return Activity{Tool: tool, Label: label}
}
