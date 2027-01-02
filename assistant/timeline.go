package assistant

import (
	"context"
	"encoding/json/v2"
	"slices"
	"strings"
	"time"

	"go.laravel.com/ai"
	"go.laravel.com/db"

	"app/models"
)

func storedMessages(ctx context.Context, conversation string) ([]ai.ConversationMessage, error) {
	return db.Table("agent_conversation_messages").
		WhereEq("conversation_id", conversation).
		OrderBy("created_at").
		OrderBy("id").
		Get[ai.ConversationMessage](ctx)
}

func lastMessageID(ctx context.Context, conversation string) (string, error) {
	rows, err := db.Table("agent_conversation_messages").
		WhereEq("conversation_id", conversation).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(1).
		Get[ai.ConversationMessage](ctx)
	if err != nil || len(rows) == 0 {
		return "", err
	}

	return rows[0].ID, nil
}

func storedMessage(row ai.ConversationMessage) ai.Message {
	if row.Parts != "" {
		var parts []ai.ContentPart
		if err := json.Unmarshal([]byte(row.Parts), &parts); err == nil {
			return ai.Message{Role: row.Role, Parts: parts}
		}
	}

	return ai.Message{Role: row.Role, Parts: []ai.ContentPart{ai.TextPart(row.Content)}}
}

// coherentReply keeps the answer written after the tools ran. Text written before a tool call is only used when
// the turn never wrote a final answer.
func coherentReply(turn []ai.Message) string {
	var final, interim string
	for _, message := range turn {
		if message.Role != ai.RoleAssistant {
			continue
		}
		text := strings.TrimSpace(message.Text())
		if len(message.ToolCalls()) > 0 {
			if text != "" {
				interim = text
			} else if final != "" {
				interim = final
			}
			final = ""
			continue
		}
		if text != "" {
			final = text
		}
	}
	if final != "" {
		return final
	}

	return interim
}

type historyTurn struct {
	rows     []ai.ConversationMessage
	messages []ai.Message
}

type timelineEntry struct {
	time     time.Time
	proposal *Proposal
	text     string
}

func buildTimeline(chat *Chat, history []ai.ConversationMessage, proposals []models.AssistantProposal, followups []models.AssistantMCPFollowup) []ai.Message {
	var turns []historyTurn
	all := make([]ai.Message, 0, len(history))
	location := map[string]int{}

	for _, row := range history {
		message := storedMessage(row)
		all = append(all, message)
		if len(turns) == 0 || message.Role == ai.RoleUser {
			turns = append(turns, historyTurn{})
		}
		index := len(turns) - 1
		turns[index].rows = append(turns[index].rows, row)
		turns[index].messages = append(turns[index].messages, message)
		location[row.ID] = index
	}

	endEntries := make([][]timelineEntry, len(turns))
	afterUser := make([][]timelineEntry, len(turns))

	turnAt := func(at time.Time) int {
		found := 0
		for i, turn := range turns {
			if !turn.rows[0].CreatedAt.After(at) {
				found = i
			}
		}

		return found
	}

	watching := map[int64]bool{}
	for _, f := range followups {
		if f.Status == followupWatching {
			watching[f.ProposalID] = true
		}
	}

	for _, p := range proposals {
		described := describe(p)
		described.Watching = watching[p.ID]
		if len(turns) == 0 {
			position := 0
			described.Position = &position
			chat.Proposals = append(chat.Proposals, described)
			continue
		}
		index := -1
		if p.AnchorID != nil {
			if found, ok := location[*p.AnchorID]; ok {
				index = found
			}
		}
		if index == -1 {
			index = turnAt(p.CreatedAt)
		}
		endEntries[index] = append(endEntries[index], timelineEntry{time: p.CreatedAt, proposal: &described})
	}

	for _, f := range followups {
		add := func(anchor string, at time.Time, text string) {
			if len(turns) == 0 || strings.TrimSpace(text) == "" {
				return
			}
			index, ok := location[anchor]
			if !ok {
				index = turnAt(at)
			}
			entry := timelineEntry{time: at, text: text}
			turn := turns[index]
			if len(turn.rows) > 1 && turn.rows[0].ID == anchor && turn.messages[0].Role == ai.RoleUser &&
				!at.After(turn.rows[len(turn.rows)-1].CreatedAt) {
				afterUser[index] = append(afterUser[index], entry)

				return
			}
			endEntries[index] = append(endEntries[index], entry)
		}
		add(f.StartAnchor, f.CreatedAt, f.StartMessage)
		if f.FinalMessage != nil && f.FinalAnchor != nil {
			add(*f.FinalAnchor, f.UpdatedAt, *f.FinalMessage)
		}
	}

	emit := func(entries []timelineEntry) {
		slices.SortStableFunc(entries, func(a, b timelineEntry) int { return a.time.Compare(b.time) })
		for _, entry := range entries {
			if entry.proposal != nil {
				position := len(chat.Messages)
				entry.proposal.Position = &position
				chat.Proposals = append(chat.Proposals, *entry.proposal)
			} else {
				chat.Messages = append(chat.Messages, Message{Role: string(ai.RoleAssistant), Text: entry.text})
			}
		}
	}

	for i, turn := range turns {
		for j, message := range turn.messages {
			if message.Role == ai.RoleUser {
				if text := strings.TrimSpace(message.Text()); text != "" {
					chat.Messages = append(chat.Messages, Message{Role: string(message.Role), Text: text})
				}
			}
			if j == 0 && message.Role == ai.RoleUser {
				emit(afterUser[i])
			}
		}
		if text := coherentReply(turn.messages); text != "" {
			chat.Messages = append(chat.Messages, Message{Role: string(ai.RoleAssistant), Text: text})
		}
		emit(endEntries[i])
	}
	slices.SortStableFunc(chat.Proposals, func(a, b Proposal) int {
		switch {
		case a.ID < b.ID:
			return -1
		case a.ID > b.ID:
			return 1
		default:
			return 0
		}
	})

	return all
}
