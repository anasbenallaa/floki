package assistant

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strconv"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/mcpservers"
	"app/models"
)

// Line is one detail of what will be saved.
type Line struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Proposal struct {
	ID     int64                 `json:"id"`
	Status models.ProposalStatus `json:"status"`
	Lines  []Line                `json:"lines"`
	Error  *string               `json:"error"`
}

func describe(p models.AssistantProposal) Proposal {
	lines := []Line{}
	// The lines are written by propose, so they can be read back.
	_ = json.Unmarshal([]byte(p.Lines), &lines)

	return Proposal{ID: p.ID, Status: p.Status, Lines: lines, Error: p.Error}
}

// Turn collects what the assistant prepares while it answers one message.
type Turn struct {
	prepared []models.AssistantProposal
}

// propose stands in for create-transaction: it checks the arguments as saving would, and saves nothing.
func (t *Turn) propose(ctx context.Context, raw jsontext.Value) (any, error) {
	arguments, err := decode(raw)
	if err != nil {
		return refused(err.Error()), nil
	}

	preview, arguments, problem, err := mcpservers.Preview(mcp.NewRequest(ctx, arguments))
	if err != nil {
		return nil, err
	}
	if problem != "" {
		return refused(problem), nil
	}

	lines, err := describeLines(ctx, preview)
	if err != nil {
		return nil, err
	}

	encodedArguments, err := json.Marshal(arguments, json.Deterministic(true))
	if err != nil {
		return nil, err
	}
	encodedLines, err := json.Marshal(lines)
	if err != nil {
		return nil, err
	}

	if !slices.ContainsFunc(t.prepared, func(p models.AssistantProposal) bool { return p.Arguments == string(encodedArguments) }) {
		t.prepared = append(t.prepared, models.AssistantProposal{
			Arguments: string(encodedArguments), Lines: string(encodedLines), Status: models.ProposalPending,
		})
	}

	return map[string]any{
		"saved":  false,
		"status": "waiting for the user to press Confirm on the card",
		"card":   lines,
	}, nil
}

// save keeps what was prepared, in place of what still waited from before.
func (t *Turn) save(ctx context.Context, userID int64, conversation string) error {
	if len(t.prepared) == 0 {
		return nil
	}

	if _, err := waiting(userID).WhereEq("conversation_id", conversation).
		Update(ctx, db.Values{"status": models.ProposalReplaced}); err != nil {
		return err
	}

	for i := range t.prepared {
		t.prepared[i].UserID, t.prepared[i].ConversationID = userID, conversation
		if err := model.Create(ctx, &t.prepared[i]); err != nil {
			return err
		}
	}

	return nil
}

func waiting(userID int64) *model.Builder[models.AssistantProposal] {
	return model.Query[models.AssistantProposal]().WhereEq("user_id", userID).WhereEq("status", models.ProposalPending)
}

func describeLines(ctx context.Context, t models.Transaction) ([]Line, error) {
	llc, err := actions.FindOrganization(ctx, models.LLC)
	if err != nil {
		return nil, err
	}
	accounts, err := actions.FindAccounts(ctx, &llc)
	if err != nil {
		return nil, err
	}

	accountName := func(id *int64) string {
		for _, account := range accounts {
			if id != nil && account.ID == *id {
				return account.Name
			}
		}

		return "Paid by you personally"
	}

	kinds := map[models.TransactionType]string{
		models.MoneyIn: "Money in", models.MoneyOut: "Money out", models.Transfer: "Transfer",
	}
	lines := []Line{
		{"Type", kinds[t.Type]},
		{"Date", t.Date.Format("2 Jan 2006")},
		{"Amount", amount(t.Amount, t.Currency)},
	}
	add := func(label, value string) {
		if value != "" {
			lines = append(lines, Line{label, value})
		}
	}

	if t.Type == models.Transfer {
		add("From", accountName(t.AccountID))
		add("To", accountName(t.ToAccountID))
		for _, account := range accounts {
			if t.ToAccountID != nil && account.ID == *t.ToAccountID && t.ToAmount != nil {
				add("Amount received", amount(*t.ToAmount, account.Currency))
			}
		}
	} else {
		add("Account", accountName(t.AccountID))
		category := "None"
		for _, known := range models.Categories {
			if t.Category != nil && known.Value == *t.Category {
				category = known.Label
			}
		}
		add("Category", category)

		if t.ClientID != nil {
			client, err := model.Query[models.Client]().WhereEq("user_id", models.CurrentUser(ctx).ID).
				WhereEq("id", *t.ClientID).Get(ctx)
			if err != nil {
				return nil, err
			}
			for _, found := range client {
				add("Client", found.Name)
			}
		} else if t.Counterparty != nil {
			add("Name", *t.Counterparty)
		}
	}

	if t.Fee != 0 {
		add("Fee", amount(t.Fee, t.Currency))
	}
	if t.Description != nil {
		add("Description", *t.Description)
	}
	if t.Note != nil {
		add("Note", *t.Note)
	}
	if t.Currency != "USD" && t.Currency != "MAD" {
		add("Rate", "1 "+t.Currency+" = "+strconv.FormatFloat(t.USDRate, 'f', -1, 64)+" USD")
	}
	add("Dirham rate", "1 USD = "+strconv.FormatFloat(t.MADRate, 'f', -1, 64)+" MAD")
	if t.IsDraft {
		add("Draft", "Yes")
	}

	return lines, nil
}

func amount(cents int64, currency string) string {
	return fmt.Sprintf("%d.%02d %s", cents/100, cents%100, strings.ToUpper(currency))
}
