package assistant

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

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
	Tool   string                `json:"tool"`
	Lines  []Line                `json:"lines"`
	Error  *string               `json:"error"`
	// Result is what the tool answered once the change was confirmed.
	Result jsontext.Value `json:"result,omitzero"`
	// Position is the number of displayed messages before this card.
	Position *int `json:"position,omitzero"`
	// Watching is true while Floki follows the remote operation in the background.
	Watching bool `json:"watching,omitzero"`
}

func describe(p models.AssistantProposal) Proposal {
	lines := []Line{}
	// The lines are written by propose, so they can be read back.
	_ = json.Unmarshal([]byte(p.Lines), &lines)

	described := Proposal{ID: p.ID, Status: p.Status, Tool: toolOf(p), Lines: lines, Error: p.Error}
	if p.Result != nil && jsontext.Value(*p.Result).IsValid() {
		described.Result = jsontext.Value(*p.Result)
	}

	return described
}

// Turn collects what the assistant prepares while it answers one message.
type Turn struct {
	prepared []models.AssistantProposal
	// unlock is set when a tool said that the buckets or the vault are locked.
	unlock *UnlockPrompt
	// pairing is the WhatsApp number whose QR code the chat shows.
	pairing *Pairing
}

// UnlockPrompt asks the user to unlock the buckets or the vault in the chat.
type UnlockPrompt struct {
	HasPasskey bool `json:"has_passkey"`
}

// Pairing is a WhatsApp number and the QR code that links it.
type Pairing struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Status   string  `json:"status"`
	QRImage  *string `json:"qr_image"`
	PairCode *string `json:"pair_code"`
	Phone    *string `json:"phone"`
}

// note remembers what the chat has to show for a tool's answer: an unlock form, or a WhatsApp QR code.
func (t *Turn) note(name string, result toolResult) {
	if result.StructuredContent == nil {
		return
	}
	var answer struct {
		Locked     bool     `json:"locked"`
		Unlock     string   `json:"unlock"`
		HasPasskey bool     `json:"has_passkey"`
		Added      *Pairing `json:"added"`
		Number     *Pairing `json:"number"`
		Pairing
	}
	if err := json.Unmarshal(result.StructuredContent, &answer); err != nil {
		return
	}
	if answer.Locked && answer.Unlock == "buckets" {
		t.unlock = &UnlockPrompt{HasPasskey: answer.HasPasskey}
	}
	switch name {
	case "get-whatsapp-number":
		if answer.ID != 0 {
			p := answer.Pairing
			t.pairing = &p
		}
	case "add-whatsapp-number", "start-whatsapp-pairing":
		for _, p := range []*Pairing{answer.Added, answer.Number} {
			if p != nil && p.ID != 0 {
				t.pairing = p
			}
		}
	}
}

// propose stands in for a tool that changes something: it checks the arguments as saving would, and changes nothing.
func (t *Turn) propose(name string) func(context.Context, jsontext.Value) (any, error) {
	return func(ctx context.Context, raw jsontext.Value) (any, error) {
		arguments, err := decode(raw)
		if err != nil {
			return refused(err.Error()), nil
		}
		delete(arguments, "confirm")

		lines, arguments, problem, err := mcpservers.Prepare(ctx, name, arguments)
		if err != nil {
			return nil, err
		}
		if problem != "" {
			return refused(problem), nil
		}

		encodedArguments, err := json.Marshal(arguments, json.Deterministic(true))
		if err != nil {
			return nil, err
		}
		encodedLines, err := json.Marshal(lines)
		if err != nil {
			return nil, err
		}

		if !slices.ContainsFunc(t.prepared, func(p models.AssistantProposal) bool {
			return p.Arguments == string(encodedArguments) && toolOf(p) == name
		}) {
			t.prepared = append(t.prepared, models.AssistantProposal{
				Arguments: string(encodedArguments), Tool: &name, Lines: string(encodedLines), Status: models.ProposalPending,
			})
		}

		return map[string]any{
			"saved":  false,
			"status": "waiting for the user to press Confirm on the card",
			"card":   lines,
		}, nil
	}
}

// toolOf is the tool of a proposal. The cards from before have none, and are transactions.
func toolOf(p models.AssistantProposal) string {
	if p.Tool == nil || *p.Tool == "" {
		return createTransaction
	}

	return *p.Tool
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

	anchor, err := lastMessageID(ctx, conversation)
	if err != nil {
		return err
	}
	for i := range t.prepared {
		t.prepared[i].UserID, t.prepared[i].ConversationID = userID, conversation
		if anchor != "" {
			t.prepared[i].AnchorID = &anchor
		}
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
	lines, err := mcpservers.TransactionLines(ctx, t)
	if err != nil {
		return nil, err
	}

	described := make([]Line, len(lines))
	for i, l := range lines {
		described[i] = Line{Label: l.Label, Value: l.Value}
	}

	return described, nil
}

func amount(cents int64, currency string) string {
	return fmt.Sprintf("%d.%02d %s", cents/100, cents%100, strings.ToUpper(currency))
}
