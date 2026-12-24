package assistant

import (
	"context"
	"encoding/json/v2"

	"go.laravel.com/db"
	"go.laravel.com/model"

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
	_, err := waiting(p.UserID).WhereEq("id", p.ID).Update(ctx, db.Values{"status": models.ProposalCancelled})
	if err != nil {
		return Proposal{}, err
	}

	return reload(ctx, p.ID)
}

// Confirm adds the transaction of a proposal that still waits, through create-transaction, which checks it again, so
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
	result, err := call(ctx, createTransaction, arguments)
	switch {
	case err != nil:
		// Left as saving: whether it was added is unknown, so it isn't offered again.
		return Proposal{}, err
	case result.IsError:
		values["status"], values["error"] = models.ProposalFailed, result.text()
	default:
		var added struct {
			Added struct {
				ID int64 `json:"id"`
			} `json:"added"`
		}
		if err := json.Unmarshal(result.StructuredContent, &added); err != nil {
			return Proposal{}, err
		}
		values["status"], values["transaction_id"] = models.ProposalSaved, added.Added.ID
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
