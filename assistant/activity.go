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
	"list-options":             "Searching accounts and categories…",
	"list-transactions":        "Reading transactions…",
	"get-transaction":          "Reading a transaction…",
	"create-transaction":       "Creating a transaction…",
	"revenue-summary":          "Calculating revenue…",
	"list-accounts":            "Reading accounts…",
	"list-invoices":            "Reading invoices…",
	"get-invoice":              "Reading an invoice…",
	"list-clients":             "Reading clients…",
	"get-client":               "Reading a client…",
	"create-client":            "Creating a client…",
	"update-client":            "Updating a client…",
	"list-expenses":            "Reading expenses…",
	"get-expense":              "Reading an expense…",
	"expense-breakdown":        "Calculating expenses…",
	"add-expense":              "Creating an expense…",
	"list-income":              "Reading income…",
	"get-income":               "Reading income…",
	"add-self-employed-income": "Creating income…",
	"get-self-employed":        "Reading the self-employed profile…",
	"get-llc":                  "Reading the LLC…",
	"list-invoice-designs":     "Reading invoice designs…",
	"update-invoice-design":    "Updating the invoice design…",
	"list-electricity-records": "Reading electricity records…",
	"get-electricity-record":   "Reading an electricity record…",
	"add-electricity-record":   "Calculating the electricity record…",
	"get-uptime":               "Checking the servers…",
	"list-loans":               "Reading loans…",
	"add-loan":                 "Creating a loan…",
	"list-whatsapp-numbers":    "Reading WhatsApp numbers…",
	"get-whatsapp-number":      "Checking WhatsApp…",
	"add-whatsapp-number":      "Creating a WhatsApp number…",
	"start-whatsapp-pairing":   "Preparing the QR code…",
	"list-buckets":             "Reading buckets…",
	"list-bucket-files":        "Reading bucket files…",
	"get-bucket-metrics":       "Calculating bucket metrics…",
	"list-vault-entries":       "Reading the vault…",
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
