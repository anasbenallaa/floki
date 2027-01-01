package assistant

import (
	"context"
	"encoding/json/v2"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/mcpservers"
	"app/models"
)

// Find is the user's proposal with this ID.
func Find(ctx context.Context, id int64) (models.AssistantProposal, bool, error) {
	found, err := model.Query[models.AssistantProposal]().
		WhereEq("user_id", models.CurrentUser(ctx).ID).WhereEq("id", id).Limit(1).Get(ctx)
	if err != nil || len(found) == 0 {
		return models.AssistantProposal{}, false, err
	}

	return found[0], true, nil
}

// Cancel drops a proposal that still waits.
func Cancel(ctx context.Context, p models.AssistantProposal) (Proposal, error) {
	updated, err := waiting(p.UserID).WhereEq("id", p.ID).Update(ctx, db.Values{"status": models.ProposalCancelled})
	if err != nil {
		return Proposal{}, err
	}
	if updated > 0 && toolOf(p) == remoteMCPCallTool {
		recordRemoteMCPCancel(ctx, p)
	}

	return reload(ctx, p.ID)
}

// Confirm makes the change of a proposal that still waits, through create-transaction, which checks it again, so
// a month that was locked in between refuses it. Confirming twice adds it once.
func Confirm(ctx context.Context, p models.AssistantProposal) (Proposal, error) {
	claimed, err := waiting(p.UserID).WhereEq("id", p.ID).Update(ctx, db.Values{"status": models.ProposalSaving})
	if err != nil {
		return Proposal{}, err
	}
	if claimed == 0 {
		return reload(ctx, p.ID)
	}

	arguments := map[string]any{}
	if err := json.Unmarshal([]byte(p.Arguments), &arguments); err != nil {
		return Proposal{}, err
	}

	values := db.Values{}
	var (
		result  any
		problem string
	)
	if toolOf(p) == remoteMCPCallTool {
		result, problem, err = confirmRemoteMCPCall(ctx, p, arguments)
	} else {
		result, problem, err = mcpservers.ApplyConfirmed(ctx, toolOf(p), arguments)
	}
	switch {
	case err != nil:
		// Left as saving: whether it was added is unknown, so it isn't offered again.
		return Proposal{}, err
	case problem != "":
		values["status"], values["error"] = models.ProposalFailed, problem
	default:
		values["status"] = models.ProposalSaved
		if toolOf(p) == createTransaction {
			var added struct {
				Added struct {
					ID int64 `json:"id"`
				} `json:"added"`
			}
			if encoded, err := json.Marshal(result); err == nil {
				_ = json.Unmarshal(encoded, &added)
			}
			if added.Added.ID != 0 {
				values["transaction_id"] = added.Added.ID
			}
		}
		encoded, err := json.Marshal(result)
		if err != nil {
			return Proposal{}, err
		}
		values["result"] = string(encoded)
	}

	_, err = model.Query[models.AssistantProposal]().WhereEq("id", p.ID).Update(ctx, values)
	if err != nil {
		return Proposal{}, err
	}

	return reload(ctx, p.ID)
}

func reload(ctx context.Context, id int64) (Proposal, error) {
	found, ok, err := Find(ctx, id)
	if err != nil || !ok {
		return Proposal{}, err
	}

	return describe(found), nil
}
