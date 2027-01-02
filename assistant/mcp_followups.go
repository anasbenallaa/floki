package assistant

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"go.laravel.com/ai"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/mcpclient"
	"app/models"
)

const (
	followupWatching = "watching"
	followupFinished = "finished"
	followupInterval = 10 * time.Second
	followupLimit    = 20 * time.Minute
)

func operationLabel(language, tool, resource string) string {
	words := wordsOf(tool)
	if hasWord(words, "deploy", "redeploy", "deployment") {
		switch language {
		case "en":
			if resource != "" {
				return "Deployment of " + resource
			}
			return "Deployment"
		case "fr":
			if resource != "" {
				return "Le déploiement de " + resource
			}
			return "Le déploiement"
		case "ar":
			if resource != "" {
				return "نشر " + resource
			}
			return "النشر"
		default:
			if resource != "" {
				return "Deploy dyal " + resource
			}
			return "Deploy"
		}
	}

	label := strings.ReplaceAll(tool, "_", " ")
	switch language {
	case "en":
		if resource != "" {
			return label + " for " + resource
		}
	case "fr":
		if resource != "" {
			return label + " pour " + resource
		}
	case "ar":
		if resource != "" {
			return label + " لـ " + resource
		}
	default:
		if resource != "" {
			return label + " dyal " + resource
		}
	}

	return label
}

func followupText(language, event, operation, detail string) string {
	detail = truncateText(detail, 400)
	switch language {
	case "en":
		switch event {
		case "started":
			return operation + " has started. It may take a few minutes; I'll let you know when it's finished."
		case "untracked":
			return operation + " has started. Ask me later for its status."
		case "done":
			if detail != "" {
				return operation + " is done ✅"
			}
			return operation + " has finished ✅"
		case "failed":
			return operation + " failed: " + detail
		case "timeout":
			return "I couldn't confirm that " + operation + " finished after 20 minutes. Ask me later for its status."
		case "unavailable":
			return "I couldn't check the status of " + operation + ": " + detail + ". Ask me later for its status."
		}
	case "fr":
		switch event {
		case "started":
			return operation + " a démarré. Cela peut prendre quelques minutes ; je vous préviendrai quand ce sera terminé."
		case "untracked":
			return operation + " a démarré. Demandez-moi l'état plus tard."
		case "done":
			return operation + " est terminé ✅"
		case "failed":
			return operation + " a échoué : " + detail
		case "timeout":
			return operation + " : je n'ai pas pu confirmer la fin après 20 minutes. Demandez-moi l'état plus tard."
		case "unavailable":
			return operation + " : impossible de vérifier l'état : " + detail + ". Demandez-moi l'état plus tard."
		}
	case "ar":
		switch event {
		case "started":
			return operation + " بدأ. قد يستغرق بضع دقائق، وسأخبرك عند انتهائه."
		case "untracked":
			return operation + " بدأ. اسألني عن الحالة لاحقاً."
		case "done":
			return operation + " انتهى ✅"
		case "failed":
			return operation + " فشل: " + detail
		case "timeout":
			return operation + ": لم أتمكن من تأكيد الانتهاء بعد 20 دقيقة. اسألني عن الحالة لاحقاً."
		case "unavailable":
			return operation + ": تعذر التحقق من الحالة: " + detail + ". اسألني عن الحالة لاحقاً."
		}
	default:
		switch event {
		case "started":
			return operation + " bda, ghayakhed chi d9aye9, ghan3lmek mli ysali."
		case "untracked":
			return operation + " bda. Swelni men b3d 3la l'état dyalo."
		case "done":
			return operation + " sala ✅"
		case "failed":
			return operation + " ma kamelch: " + detail
		case "timeout":
			return operation + ": ma9dertch nt2kked belli sala men b3d 20 d9i9a. Swelni men b3d 3la l'état dyalo."
		case "unavailable":
			return operation + ": ma9dertch nchouf l'état dyalo: " + detail + ". Swelni men b3d."
		}
	}

	return operation
}

func immediateMessage(language, operation string) string {
	switch language {
	case "en":
		return operation + " is done ✅"
	default:
		return followupText(language, "done", operation, "")
	}
}

func conversationExists(ctx context.Context, userID int64, conversation string) bool {
	rows, err := db.Select[struct{ ID string }](ctx,
		"SELECT id FROM agent_conversations WHERE id = ? AND user_id = ?", conversation, fmt.Sprint(userID))

	return err == nil && len(rows) > 0
}

func serverNumber(value any) int64 {
	switch v := value.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	}

	return 0
}

// postRemoteFollowup writes to the conversation as soon as a confirmed remote action has answered.
func postRemoteFollowup(ctx context.Context, p models.AssistantProposal, arguments map[string]any, result any, problem string, executionErr error) error {
	if !conversationExists(ctx, p.UserID, p.ConversationID) {
		return nil
	}
	history, err := storedMessages(ctx, p.ConversationID)
	if err != nil {
		return err
	}
	anchor := ""
	if len(history) > 0 {
		anchor = history[len(history)-1].ID
	}
	tool, _ := arguments["tool"].(string)
	serverName, _ := arguments["server"].(string)
	original, _ := arguments["arguments"].(map[string]any)
	language := messageLanguage(history)
	operation := truncateText(operationLabel(language, tool, resourceName(history, original)), 250)
	now := time.Now()

	followup := models.AssistantMCPFollowup{
		UserID:         p.UserID,
		ProposalID:     p.ID,
		ConversationID: p.ConversationID,
		ServerID:       serverNumber(arguments["server_id"]),
		ServerName:     serverName,
		Language:       language,
		Operation:      operation,
		StartAnchor:    anchor,
		Status:         followupFinished,
		Tracking:       "{}",
		NextPollAt:     now.Add(followupInterval),
		Deadline:       now.Add(followupLimit),
	}

	switch {
	case executionErr != nil:
		followup.StartMessage = followupText(language, "unavailable", operation, "connection error")
	case problem != "":
		followup.StartMessage = followupText(language, "failed", operation, problem)
	default:
		values, text := resultValues(result)
		operations := extractOperations(values, text)
		initial, reason := "", ""
		if len(operations) <= 1 {
			var id any
			if len(operations) == 1 {
				id = operations[0].ID
			}
			initial, reason = statusOf(values, text, id)
		}
		asynchronous := hasWord(wordsOf(tool), "deploy", "redeploy", "deployment", "restart", "build", "rebuild", "backup", "migrate")

		if initial == "failed" {
			followup.StartMessage = followupText(language, "failed", operation, reason)
		} else if initial == "success" {
			followup.StartMessage = followupText(language, "done", operation, "")
		} else if len(operations) > 0 {
			followup.StartMessage = followupText(language, "untracked", operation, "")
			servers, err := followupServer(ctx, followup)
			if err != nil {
				return err
			}
			if servers != nil {
				tools, err := listRemoteTools(ctx, *servers)
				if err != nil {
					slog.WarnContext(ctx, "The MCP tools to follow an action couldn't be listed.", "error", err)
				} else {
					tracking := operationTracking{}
					for _, op := range operations {
						check, ok := findStatusCheck(tools, op, tool, original)
						if !ok {
							tracking.Checks = nil
							break
						}
						tracking.Checks = append(tracking.Checks, check)
					}
					if len(tracking.Checks) > 0 {
						encoded, err := json.Marshal(tracking)
						if err != nil {
							return err
						}
						followup.Tracking = string(encoded)
						followup.Status = followupWatching
						followup.StartMessage = followupText(language, "started", operation, "")
					}
				}
			}
		} else if asynchronous {
			followup.StartMessage = followupText(language, "untracked", operation, "")
		} else {
			followup.StartMessage = immediateMessage(language, operation)
		}
	}

	return model.Create(ctx, &followup)
}

func followupServer(ctx context.Context, f models.AssistantMCPFollowup) (*models.MCPServer, error) {
	query := model.Query[models.MCPServer]().WhereEq("user_id", f.UserID).WhereEq("enabled", true)
	if f.ServerID > 0 {
		query = query.WhereEq("id", f.ServerID)
	} else {
		query = query.WhereEq("name", f.ServerName)
	}
	found, err := query.Limit(1).Get(ctx)
	if err != nil || len(found) == 0 {
		return nil, err
	}

	return &found[0], nil
}

// ProcessMCPFollowups checks the remote operations confirmed in the chat. The state is in the database, so a restart
// of the server continues following them.
func ProcessMCPFollowups(ctx context.Context) error {
	now := time.Now()
	due, err := model.Query[models.AssistantMCPFollowup]().
		WhereEq("status", followupWatching).
		WhereLe("next_poll_at", now).
		OrderBy("next_poll_at").
		Limit(20).
		Get(ctx)
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	limit := make(chan struct{}, 4)
	for _, f := range due {
		// The lease keeps another server process from checking the same operation at the same time.
		claimed, err := model.Query[models.AssistantMCPFollowup]().
			WhereEq("id", f.ID).
			WhereEq("status", followupWatching).
			WhereLe("next_poll_at", time.Now()).
			Update(ctx, db.Values{"next_poll_at": time.Now().Add(3 * time.Minute)})
		if err != nil {
			wg.Wait()

			return err
		}
		if claimed == 0 {
			continue
		}
		wg.Add(1)
		go func(f models.AssistantMCPFollowup) {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			pollCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			if err := pollMCPFollowup(pollCtx, f); err != nil {
				slog.WarnContext(ctx, "Following a remote MCP action failed.", "followup", f.ID, "error", err)
			}
		}(f)
	}
	wg.Wait()

	return nil
}

func finishMCPFollowup(ctx context.Context, f models.AssistantMCPFollowup, event, detail string) error {
	anchor, err := lastMessageID(ctx, f.ConversationID)
	if err != nil {
		return err
	}
	_, err = model.Query[models.AssistantMCPFollowup]().
		WhereEq("id", f.ID).
		WhereEq("status", followupWatching).
		Update(ctx, db.Values{
			"status":        followupFinished,
			"final_message": followupText(f.Language, event, f.Operation, detail),
			"final_anchor":  anchor,
			"updated_at":    time.Now(),
		})

	return err
}

func pollMCPFollowup(ctx context.Context, f models.AssistantMCPFollowup) error {
	if !conversationExists(ctx, f.UserID, f.ConversationID) {
		_, err := model.Query[models.AssistantMCPFollowup]().WhereEq("id", f.ID).Delete(ctx)

		return err
	}
	if !time.Now().Before(f.Deadline) {
		return finishMCPFollowup(ctx, f, "timeout", "")
	}
	server, err := followupServer(ctx, f)
	if err != nil {
		return err
	}
	if server == nil {
		return finishMCPFollowup(ctx, f, "unavailable", "MCP server "+f.ServerName+" is no longer available")
	}

	var tracking operationTracking
	if err := json.Unmarshal([]byte(f.Tracking), &tracking); err != nil {
		return finishMCPFollowup(ctx, f, "unavailable", "the saved operation couldn't be read")
	}

	// Always ask the server again: a tool that is no longer read-only must never be called here.
	tools, listErr := mcpclient.DefaultClient().ListTools(ctx, endpointOf(*server))
	var pollErr error
	if listErr != nil {
		recordMCPAudit(ctx, f.UserID, &server.ID, server.Name, "tools/list", mcpclient.AccessRead, "error", listErr.Error(), nil)
		pollErr = listErr
	} else {
		for i := range tracking.Checks {
			check := &tracking.Checks[i]
			if check.Done {
				continue
			}
			if !time.Now().Before(f.Deadline) {
				return finishMCPFollowup(ctx, f, "timeout", "")
			}
			allowed := false
			for _, tool := range tools {
				if tool.Name == check.Tool && mcpclient.ClassifyTool(tool) == mcpclient.AccessRead {
					allowed = true
					break
				}
			}
			if !allowed {
				return finishMCPFollowup(ctx, f, "unavailable", "the status tool "+check.Tool+" is not available as a read-only tool")
			}

			start := time.Now()
			res, callErr := mcpclient.DefaultClient().CallTool(ctx, endpointOf(*server), check.Tool, check.Arguments)
			duration := time.Since(start).Milliseconds()
			if callErr == nil && res.IsError {
				callErr = fmt.Errorf("%s", res.Text())
			}
			if callErr != nil {
				recordMCPAudit(ctx, f.UserID, &server.ID, server.Name, check.Tool, mcpclient.AccessRead, "error", callErr.Error(), &duration)
				pollErr = callErr
				continue
			}
			recordMCPAudit(ctx, f.UserID, &server.ID, server.Name, check.Tool, mcpclient.AccessRead, "poll", "", &duration)

			envelope := map[string]any{"server": server.Name, "tool": check.Tool, "output": res.Text()}
			if len(res.StructuredContent) > 0 {
				envelope["structured"] = res.StructuredContent
			}
			values, text := resultValues(envelope)
			state, reason := statusOf(values, text, check.Operation.ID)
			switch state {
			case "success":
				check.Done = true
			case "failed":
				if reason == "" {
					reason = "failed"
				}

				return finishMCPFollowup(ctx, f, "failed", reason)
			}
		}
	}

	allDone := len(tracking.Checks) > 0
	for _, check := range tracking.Checks {
		if !check.Done {
			allDone = false
		}
	}
	if allDone {
		return finishMCPFollowup(ctx, f, "done", "")
	}

	failures := int64(0)
	if pollErr != nil {
		failures = f.Failures + 1
		if failures >= 3 {
			return finishMCPFollowup(ctx, f, "unavailable", pollErr.Error())
		}
	}
	encoded, err := json.Marshal(tracking)
	if err != nil {
		return err
	}
	next := time.Now().Add(followupInterval)
	if next.After(f.Deadline) {
		next = f.Deadline
	}
	_, err = model.Query[models.AssistantMCPFollowup]().
		WhereEq("id", f.ID).
		WhereEq("status", followupWatching).
		Update(ctx, db.Values{"tracking": string(encoded), "failures": failures, "next_poll_at": next})

	return err
}

// moveFollowupsAfter puts what a confirmation in words did after the message that confirmed it.
func moveFollowupsAfter(ctx context.Context, conversation string, ids []int64) {
	if len(ids) == 0 {
		return
	}
	rows, err := db.Table("agent_conversation_messages").
		WhereEq("conversation_id", conversation).
		WhereEq("role", "user").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(1).
		Get[ai.ConversationMessage](ctx)
	if err != nil || len(rows) == 0 {
		return
	}
	anchor := rows[0]
	for _, id := range ids {
		if _, err := model.Query[models.AssistantMCPFollowup]().WhereEq("id", id).
			Update(ctx, db.Values{"start_anchor": anchor.ID, "created_at": anchor.CreatedAt}); err != nil {
			slog.WarnContext(ctx, "The assistant's message couldn't be moved.", "error", err)
		}
	}
}
