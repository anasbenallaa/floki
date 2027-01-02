package assistant

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/ai"
	"go.laravel.com/model"

	"app/mcpclient"
	"app/models"
)

const (
	remoteMCPListServersTool = "mcp_list_servers"
	remoteMCPListToolsTool   = "mcp_list_tools"
	remoteMCPCallTool        = "mcp_call"
)

var (
	mcpListServersSchema = map[string]any{
		"type":                 "object",
		"properties":           map[string]any{},
		"additionalProperties": false,
	}
	mcpListToolsSchema = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"server": map[string]any{
				"type":        "string",
				"description": "Exact short name of the MCP server from mcp_list_servers",
			},
		},
		"required":             []string{"server"},
		"additionalProperties": false,
	}
	mcpCallSchema = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"server": map[string]any{
				"type":        "string",
				"description": "Exact short name of the MCP server",
			},
			"tool": map[string]any{
				"type":        "string",
				"description": "Exact tool name from mcp_list_tools",
			},
			"arguments": map[string]any{
				"type":        "object",
				"description": "Arguments to pass to the remote tool",
			},
		},
		"required":             []string{"server", "tool"},
		"additionalProperties": false,
	}
)

func remoteMCPTools(turn *Turn) []ai.Tool {
	return []ai.Tool{
		ai.Dynamic(
			remoteMCPListServersTool,
			"List the user's configured and enabled remote MCP servers (such as Coolify instances) with their short names, descriptions, and linked Vault servers. Call this first when the user asks about servers, deployments, apps, or infrastructure.",
			ai.Schema{Raw: mcpListServersSchema},
			handleMCPListServers,
		),
		ai.Dynamic(
			remoteMCPListToolsTool,
			"List the tools available on one named remote MCP server, including whether each tool is read or write. Always pass the exact server name from mcp_list_servers.",
			ai.Schema{Raw: mcpListToolsSchema},
			handleMCPListTools,
		),
		ai.Dynamic(
			remoteMCPCallTool,
			"Call a tool on a named remote MCP server. Read-only tools run immediately. Write or mutating tools (deploy, restart, stop, delete, env changes, etc.) do NOT run immediately: they prepare a confirmation card for the user to approve.",
			ai.Schema{Raw: mcpCallSchema},
			turn.handleMCPCall,
		),
	}
}

func enabledMCPServers(ctx context.Context) ([]models.MCPServer, error) {
	return model.Query[models.MCPServer]().
		WhereEq("user_id", models.CurrentUser(ctx).ID).
		WhereEq("enabled", true).
		OrderBy("name").
		Get(ctx)
}

func findEnabledMCPServer(ctx context.Context, name string) (models.MCPServer, []string, bool, error) {
	all, err := enabledMCPServers(ctx)
	if err != nil {
		return models.MCPServer{}, nil, false, err
	}
	want := strings.ToLower(strings.TrimSpace(name))
	names := make([]string, 0, len(all))
	for _, s := range all {
		names = append(names, s.Name)
		if strings.ToLower(s.Name) == want {
			return s, names, true, nil
		}
	}
	return models.MCPServer{}, names, false, nil
}

func unknownServerError(requested string, valid []string) map[string]any {
	if len(valid) == 0 {
		return refused("No enabled remote MCP servers are configured. Add one in Settings -> MCP servers.")
	}
	return refused(fmt.Sprintf("Unknown MCP server %q. Available enabled servers: %s", requested, strings.Join(valid, ", ")))
}

func endpointOf(s models.MCPServer) mcpclient.Endpoint {
	token := ""
	if s.AuthToken != nil {
		token = s.AuthToken.Value
	}
	return mcpclient.Endpoint{
		URL:        s.URL,
		AuthHeader: s.AuthHeader,
		AuthToken:  token,
	}
}

func toolCacheKey(s models.MCPServer) string {
	return fmt.Sprintf("u%d:s%d:%d", s.UserID, s.ID, s.UpdatedAt.UnixNano())
}

func listRemoteTools(ctx context.Context, s models.MCPServer) ([]mcpclient.Tool, error) {
	key := toolCacheKey(s)
	if cached, ok := mcpclient.DefaultToolCache().Get(key); ok {
		return cached, nil
	}
	tools, err := mcpclient.DefaultClient().ListTools(ctx, endpointOf(s))
	if err != nil {
		return nil, err
	}
	mcpclient.DefaultToolCache().Set(key, tools)
	return tools, nil
}

func handleMCPListServers(ctx context.Context, _ jsontext.Value) (any, error) {
	servers, err := enabledMCPServers(ctx)
	if err != nil {
		return nil, err
	}

	linked := map[int64]models.Server{}
	hasLinks := false
	for _, s := range servers {
		if s.ServerID != nil {
			hasLinks = true
			break
		}
	}
	if hasLinks {
		vaultServers, err := model.Query[models.Server]().
			WhereEq("user_id", models.CurrentUser(ctx).ID).
			Get(ctx)
		if err == nil {
			for _, vs := range vaultServers {
				linked[vs.ID] = vs
			}
		}
	}

	type listed struct {
		Name         string `json:"name"`
		Description  string `json:"description,omitzero"`
		LinkedServer string `json:"linked_server,omitzero"`
	}
	out := make([]listed, 0, len(servers))
	for _, s := range servers {
		item := listed{Name: s.Name}
		if s.Description != nil {
			item.Description = *s.Description
		}
		if s.ServerID != nil {
			if vs, ok := linked[*s.ServerID]; ok {
				item.LinkedServer = fmt.Sprintf("%s (%s)", vs.Name, vs.Host)
			}
		}
		out = append(out, item)
	}

	return map[string]any{"servers": out, "count": len(out)}, nil
}

func handleMCPListTools(ctx context.Context, raw jsontext.Value) (any, error) {
	args, err := decode(raw)
	if err != nil {
		return refused(err.Error()), nil
	}
	serverName, _ := args["server"].(string)
	if strings.TrimSpace(serverName) == "" {
		_, valid, _, _ := findEnabledMCPServer(ctx, "")
		return unknownServerError("", valid), nil
	}

	srv, valid, ok, err := findEnabledMCPServer(ctx, serverName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return unknownServerError(serverName, valid), nil
	}

	tools, err := listRemoteTools(ctx, srv)
	if err != nil {
		return refused(fmt.Sprintf("Could not list tools on %s: %s", srv.Name, err.Error())), nil
	}

	type listedTool struct {
		Name        string         `json:"name"`
		Description string         `json:"description,omitzero"`
		Access      string         `json:"access"`
		InputSchema jsontext.Value `json:"input_schema,omitzero"`
	}
	out := make([]listedTool, 0, len(tools))
	for _, t := range tools {
		desc := strings.TrimSpace(t.Description)
		if len(desc) > 160 {
			desc = desc[:160] + "..."
		}
		out = append(out, listedTool{
			Name:        t.Name,
			Description: desc,
			Access:      mcpclient.ClassifyTool(t),
			InputSchema: t.InputSchema,
		})
	}

	return map[string]any{
		"server": srv.Name,
		"count":  len(out),
		"tools":  out,
	}, nil
}

func (t *Turn) handleMCPCall(ctx context.Context, raw jsontext.Value) (any, error) {
	args, err := decode(raw)
	if err != nil {
		return refused(err.Error()), nil
	}
	serverName, _ := args["server"].(string)
	toolName, _ := args["tool"].(string)
	toolName = strings.TrimSpace(toolName)

	if strings.TrimSpace(serverName) == "" {
		_, valid, _, _ := findEnabledMCPServer(ctx, "")
		return unknownServerError("", valid), nil
	}
	if toolName == "" {
		return refused("tool name is required"), nil
	}

	srv, valid, ok, err := findEnabledMCPServer(ctx, serverName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return unknownServerError(serverName, valid), nil
	}

	toolArgs := map[string]any{}
	if provided, ok := args["arguments"].(map[string]any); ok && provided != nil {
		toolArgs = provided
	}

	// Look up tool metadata to classify accurately; default to write when unsure.
	toolMeta := mcpclient.Tool{Name: toolName}
	if tools, err := listRemoteTools(ctx, srv); err == nil {
		for _, candidate := range tools {
			if candidate.Name == toolName {
				toolMeta = candidate
				break
			}
		}
	}
	access := mcpclient.ClassifyTool(toolMeta)

	if access == mcpclient.AccessRead {
		start := time.Now()
		res, callErr := mcpclient.DefaultClient().CallTool(ctx, endpointOf(srv), toolName, toolArgs)
		durationMs := time.Since(start).Milliseconds()

		if callErr != nil {
			recordMCPAudit(ctx, srv.UserID, &srv.ID, srv.Name, toolName, access, "error", callErr.Error(), &durationMs)
			return refused(fmt.Sprintf("MCP call %s/%s failed: %s", srv.Name, toolName, callErr.Error())), nil
		}
		if res.IsError {
			msg := res.Text()
			recordMCPAudit(ctx, srv.UserID, &srv.ID, srv.Name, toolName, access, "error", msg, &durationMs)
			return refused(msg), nil
		}

		recordMCPAudit(ctx, srv.UserID, &srv.ID, srv.Name, toolName, access, "ok", "", &durationMs)
		return map[string]any{
			"server": srv.Name,
			"tool":   toolName,
			"access": access,
			"output": res.Text(),
		}, nil
	}

	// Write tool: prepare a confirmation proposal and do NOT execute yet.
	serverLabel := srv.Name
	if srv.ServerID != nil {
		if vs, err := model.Query[models.Server]().WhereEq("user_id", srv.UserID).WhereEq("id", *srv.ServerID).Limit(1).Get(ctx); err == nil && len(vs) > 0 {
			serverLabel = fmt.Sprintf("%s (%s)", srv.Name, vs[0].Name)
		}
	}

	lines := []Line{
		{Label: "MCP server", Value: serverLabel},
		{Label: "Tool", Value: toolName},
		{Label: "Access", Value: "Write (requires confirmation)"},
		{Label: "Arguments", Value: mcpclient.SanitizeArguments(toolArgs)},
	}
	proposalArgs := map[string]any{
		"server_id": srv.ID,
		"server":    srv.Name,
		"tool":      toolName,
		"arguments": toolArgs,
	}

	encodedArgs, err := json.Marshal(proposalArgs, json.Deterministic(true))
	if err != nil {
		return nil, err
	}
	encodedLines, err := json.Marshal(lines)
	if err != nil {
		return nil, err
	}

	tool := remoteMCPCallTool
	if !slices.ContainsFunc(t.prepared, func(p models.AssistantProposal) bool {
		return p.Arguments == string(encodedArgs) && toolOf(p) == remoteMCPCallTool
	}) {
		t.prepared = append(t.prepared, models.AssistantProposal{
			Arguments: string(encodedArgs),
			Tool:      &tool,
			Lines:     string(encodedLines),
			Status:    models.ProposalPending,
		})
		recordMCPAudit(ctx, srv.UserID, &srv.ID, srv.Name, toolName, mcpclient.AccessWrite, "proposed", "", nil)
	}

	return map[string]any{
		"saved":  false,
		"status": "waiting for the user to confirm on the card (or reply yes)",
		"card":   lines,
	}, nil
}

func confirmRemoteMCPCall(ctx context.Context, p models.AssistantProposal, arguments map[string]any) (any, string, error) {
	serverName, _ := arguments["server"].(string)
	toolName, _ := arguments["tool"].(string)
	var serverID int64
	switch v := arguments["server_id"].(type) {
	case float64:
		serverID = int64(v)
	case int64:
		serverID = v
	}

	toolArgs := map[string]any{}
	if provided, ok := arguments["arguments"].(map[string]any); ok && provided != nil {
		toolArgs = provided
	}

	var found []models.MCPServer
	var err error
	if serverID > 0 {
		found, err = model.Query[models.MCPServer]().
			WhereEq("user_id", p.UserID).
			WhereEq("id", serverID).
			WhereEq("enabled", true).
			Limit(1).
			Get(ctx)
	} else {
		found, err = model.Query[models.MCPServer]().
			WhereEq("user_id", p.UserID).
			WhereEq("name", serverName).
			WhereEq("enabled", true).
			Limit(1).
			Get(ctx)
	}
	if err != nil {
		return nil, "", err
	}
	if len(found) == 0 {
		recordMCPAudit(ctx, p.UserID, nil, serverName, toolName, mcpclient.AccessWrite, "error", "MCP server not found or disabled", nil)
		return nil, fmt.Sprintf("MCP server %q is no longer available or is disabled.", serverName), nil
	}

	srv := found[0]
	start := time.Now()
	res, callErr := mcpclient.DefaultClient().CallTool(ctx, endpointOf(srv), toolName, toolArgs)
	durationMs := time.Since(start).Milliseconds()

	if callErr != nil {
		recordMCPAudit(ctx, p.UserID, &srv.ID, srv.Name, toolName, mcpclient.AccessWrite, "error", callErr.Error(), &durationMs)
		return nil, fmt.Sprintf("MCP call failed: %s", callErr.Error()), nil
	}
	if res.IsError {
		msg := res.Text()
		recordMCPAudit(ctx, p.UserID, &srv.ID, srv.Name, toolName, mcpclient.AccessWrite, "error", msg, &durationMs)
		return nil, msg, nil
	}

	recordMCPAudit(ctx, p.UserID, &srv.ID, srv.Name, toolName, mcpclient.AccessWrite, "confirmed", "", &durationMs)
	answer := map[string]any{
		"server": srv.Name,
		"tool":   toolName,
		"output": res.Text(),
	}
	if len(res.StructuredContent) > 0 {
		answer["structured"] = res.StructuredContent
	}
	return answer, "", nil
}

func recordRemoteMCPCancel(ctx context.Context, p models.AssistantProposal) {
	var arguments map[string]any
	if err := json.Unmarshal([]byte(p.Arguments), &arguments); err != nil {
		return
	}
	serverName, _ := arguments["server"].(string)
	toolName, _ := arguments["tool"].(string)
	var serverID *int64
	if v, ok := arguments["server_id"].(float64); ok && v > 0 {
		id := int64(v)
		serverID = &id
	}
	recordMCPAudit(ctx, p.UserID, serverID, serverName, toolName, mcpclient.AccessWrite, "cancelled", "", nil)
}

func recordMCPAudit(ctx context.Context, userID int64, serverID *int64, serverName, toolName, access, status, errMsg string, durationMs *int64) {
	var errPtr *string
	if trimmed := strings.TrimSpace(errMsg); trimmed != "" {
		if len(trimmed) > 500 {
			trimmed = trimmed[:500] + "..."
		}
		errPtr = &trimmed
	}
	entry := models.MCPAuditLog{
		UserID:       userID,
		MCPServerID:  serverID,
		ServerName:   serverName,
		ToolName:     toolName,
		Access:       access,
		Status:       status,
		ErrorMessage: errPtr,
		DurationMs:   durationMs,
	}
	_ = model.Create(ctx, &entry)
}

// handlePendingMCPTextReply provides a text confirmation fallback ("yes"/"no") for clients without card buttons (e.g. older iOS builds).
func handlePendingMCPTextReply(ctx context.Context, conversation, text string) []int64 {
	if conversation == "" {
		return nil
	}
	normalized := strings.ToLower(strings.TrimSpace(text))
	normalized = strings.TrimRight(normalized, ".!?,")

	var action string
	switch normalized {
	case "yes", "y", "confirm", "confirm it", "yes confirm", "ah", "oui", "ok", "wakha":
		action = "confirm"
	case "no", "n", "cancel", "la", "non":
		action = "cancel"
	default:
		return nil
	}

	pendingProposals, err := waiting(models.CurrentUser(ctx).ID).
		WhereEq("conversation_id", conversation).
		OrderByDesc("id").
		Limit(1).
		Get(ctx)
	if err != nil || len(pendingProposals) == 0 {
		return nil
	}
	latest := pendingProposals[0]
	if toolOf(latest) != remoteMCPCallTool {
		return nil
	}

	if action == "confirm" {
		_, _ = Confirm(ctx, latest)
	} else {
		_, _ = Cancel(ctx, latest)
	}
	followups, err := model.Query[models.AssistantMCPFollowup]().
		WhereEq("user_id", latest.UserID).WhereEq("proposal_id", latest.ID).Get(ctx)
	if err != nil {
		return nil
	}
	var ids []int64
	for _, f := range followups {
		ids = append(ids, f.ID)
	}

	return ids
}
