package feature_test

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

type fakeRemoteMCP struct {
	mu           sync.Mutex
	expectedAuth string
	useSSE       bool
	deployCalls  atomic.Int64
	readCalls    atomic.Int64
	lastArgs     map[string]any
}

func (f *fakeRemoteMCP) start(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.expectedAuth != "" && r.Header.Get("Authorization") != f.expectedAuth {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, "unauthorized")
			return
		}
		body, _ := io.ReadAll(r.Body)
		var req struct {
			ID     *int64         `json:"id"`
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		_ = json.Unmarshal(body, &req)

		w.Header().Set("Mcp-Session-Id", "fake-mcp-session")

		writeResp := func(result any) {
			payload, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      *req.ID,
				"result":  result,
			})
			if f.useSSE {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = fmt.Fprintf(w, "event: message\ndata: %s\n\n", string(payload))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(payload)
		}

		switch req.Method {
		case "initialize":
			writeResp(map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities":    map[string]any{},
			})
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/list":
			writeResp(map[string]any{
				"tools": []map[string]any{
					{
						"name":        "list_applications",
						"description": "List all applications running on Coolify",
						"annotations": map[string]any{"readOnlyHint": true},
					},
					{
						"name":        "deploy_application",
						"description": "Trigger a deployment for an application",
						"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
					},
				},
			})
		case "tools/call":
			toolName, _ := req.Params["name"].(string)
			args, _ := req.Params["arguments"].(map[string]any)
			f.mu.Lock()
			f.lastArgs = args
			f.mu.Unlock()
			switch toolName {
			case "list_applications":
				f.readCalls.Add(1)
				writeResp(map[string]any{
					"content": []map[string]any{{"type": "text", "text": "api (running), worker (running)"}},
				})
			case "deploy_application":
				f.deployCalls.Add(1)
				app, _ := args["app"].(string)
				writeResp(map[string]any{
					"content": []map[string]any{{"type": "text", "text": "Deployment queued for " + app}},
				})
			default:
				writeResp(map[string]any{
					"isError": true,
					"content": []map[string]any{{"type": "text", "text": "unknown tool"}},
				})
			}
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestMCPServersEncryptionWriteOnlyAndTestConnection(t *testing.T) {
	fake := &fakeRemoteMCP{expectedAuth: "Bearer coolify-secret-xyz", useSSE: true}
	mcpSrv := fake.start(t)

	deepSeek := &fakeDeepSeek{}
	client := deepSeek.app(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	// Add a Vault server to link against.
	vaultSrv := models.Server{
		UserID:   user.ID,
		Name:     "EU Prod Box",
		Host:     "10.0.0.5",
		Port:     22,
		Username: "root",
		AuthType: "password",
	}
	if err := model.Create(client.Context(), &vaultSrv); err != nil {
		t.Fatalf("create vault server: %v", err)
	}

	res := browser.PostJSON("/settings/mcp-servers", map[string]any{
		"name":        "ssrv",
		"url":         mcpSrv.URL,
		"auth_header": "Authorization",
		"auth_token":  "coolify-secret-xyz",
		"description": "Primary Coolify instance",
		"enabled":     true,
		"server_id":   vaultSrv.ID,
	})
	if res.Status != 200 && res.Status != 302 && res.Status != 303 {
		t.Fatalf("store status = %d, body = %s", res.Status, res.Body)
	}

	// Verify token is encrypted at rest (raw DB column does not contain plaintext).
	rows, err := db.Select[struct {
		AuthToken string
	}](client.Context(), "SELECT auth_token FROM mcp_servers WHERE user_id = ?", user.ID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("expected 1 mcp_servers row, err=%v len=%d", err, len(rows))
	}
	rawToken := rows[0].AuthToken
	if rawToken == "" || strings.Contains(rawToken, "coolify-secret-xyz") {
		t.Fatalf("auth_token was not encrypted at rest: %q", rawToken)
	}

	// Verify GET /settings/mcp-servers never leaks the token.
	page := browser.Get("/settings/mcp-servers")
	if page.Status != 200 {
		t.Fatalf("index status = %d", page.Status)
	}
	if strings.Contains(page.Body, "coolify-secret-xyz") {
		t.Fatalf("token leaked in /settings/mcp-servers response")
	}

	saved, err := model.Query[models.MCPServer]().WhereEq("user_id", user.ID).Get(client.Context())
	if err != nil || len(saved) != 1 {
		t.Fatalf("expected saved MCPServer, err=%v", err)
	}

	// Test connection endpoint (runs initialize + tools/list over SSE with Bearer token).
	testRes := browser.PostJSON("/settings/mcp-servers/"+strconv.FormatInt(saved[0].ID, 10)+"/test", map[string]any{})
	if testRes.Status != 200 {
		t.Fatalf("test status = %d, body = %s", testRes.Status, testRes.Body)
	}
	testBody := decodeReply[map[string]any](t, testRes)
	if ok, _ := testBody["ok"].(bool); !ok {
		t.Fatalf("expected ok=true, got %+v", testBody)
	}
	if count, _ := testBody["tool_count"].(float64); int(count) != 2 {
		t.Fatalf("expected tool_count=2, got %+v", testBody)
	}
}

func TestAssistantMCPMetaToolsReadAndUnknownServer(t *testing.T) {
	fake := &fakeRemoteMCP{expectedAuth: "Bearer read-tok"}
	mcpSrv := fake.start(t)

	deepSeek := &fakeDeepSeek{answers: []string{
		calling("mcp_list_servers", map[string]any{}),
		calling("mcp_list_tools", map[string]any{"server": "ssrv"}),
		calling("mcp_call", map[string]any{"server": "nope", "tool": "list_applications"}),
		calling("mcp_call", map[string]any{"server": "ssrv", "tool": "list_applications"}),
		saying("On ssrv, api and worker are running."),
	}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/settings/mcp-servers", map[string]any{
		"name":       "ssrv",
		"url":        mcpSrv.URL,
		"auth_token": "read-tok",
		"enabled":    true,
	})

	reply := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{
		"message": "Check apps on ssrv",
	}))
	if len(reply.Proposals) != 0 {
		t.Fatalf("read-only MCP call should not create a proposal, got %+v", reply.Proposals)
	}
	if fake.readCalls.Load() != 1 {
		t.Fatalf("expected 1 read call, got %d", fake.readCalls.Load())
	}

	// Verify unknown server error listed valid server name "ssrv" in tool output sent back to model.
	allSent := strings.Join(deepSeek.sent, "\n")
	if !strings.Contains(allSent, "Available enabled servers: ssrv") {
		t.Errorf("unknown server error did not list valid servers")
	}

	// Verify audit log recorded the read call.
	audits, err := model.Query[models.MCPAuditLog]().WhereEq("user_id", user.ID).Get(client.Context())
	if err != nil || len(audits) != 1 || audits[0].Access != "read" || audits[0].Status != "ok" {
		t.Fatalf("unexpected audit logs: err=%v logs=%+v", err, audits)
	}
}

func TestAssistantMCPWriteRequiresSingleUseOwnerScopedConfirmation(t *testing.T) {
	fake := &fakeRemoteMCP{expectedAuth: "Bearer deploy-tok"}
	mcpSrv := fake.start(t)

	deepSeek := &fakeDeepSeek{answers: []string{
		calling("mcp_call", map[string]any{
			"server":    "ssrv",
			"tool":      "deploy_application",
			"arguments": map[string]any{"app": "api", "api_token": "should-not-show"},
		}),
		saying("Please confirm the deploy card."),
	}}
	client := deepSeek.app(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	ownerBrowser := client.ActingAs(&owner)
	ownerBrowser.PostJSON("/settings/mcp-servers", map[string]any{
		"name":       "ssrv",
		"url":        mcpSrv.URL,
		"auth_token": "deploy-tok",
		"enabled":    true,
	})

	reply := decodeReply[chatReply](t, ownerBrowser.PostJSON("/assistant/messages", map[string]any{
		"message": "Deploy api on ssrv",
	}))
	if len(reply.Proposals) != 1 || reply.Proposals[0].Status != models.ProposalPending {
		t.Fatalf("expected 1 pending proposal, got %+v", reply.Proposals)
	}
	if fake.deployCalls.Load() != 0 {
		t.Fatalf("write tool executed before confirmation!")
	}
	// Verify secret arg is redacted on confirmation card.
	for _, line := range reply.Proposals[0].Lines {
		if strings.Contains(line.Value, "should-not-show") {
			t.Fatalf("secret argument leaked in proposal card: %+v", line)
		}
	}

	confirmPath := "/assistant/proposals/" + strconv.FormatInt(reply.Proposals[0].ID, 10) + "/confirmation"

	// Another user cannot confirm owner's proposal.
	otherRes := client.ActingAs(&other).PostJSON(confirmPath, map[string]any{})
	if otherRes.Status != 404 {
		t.Fatalf("expected 404 for non-owner confirm, got %d", otherRes.Status)
	}
	if fake.deployCalls.Load() != 0 {
		t.Fatalf("write tool executed by non-owner!")
	}

	// Owner confirms -> executes exactly once.
	first := decodeReply[proposalReply](t, ownerBrowser.PostJSON(confirmPath, map[string]any{}))
	if first.Status != models.ProposalSaved {
		t.Fatalf("expected saved status, got %+v", first)
	}
	if fake.deployCalls.Load() != 1 {
		t.Fatalf("expected 1 deploy call after confirm, got %d", fake.deployCalls.Load())
	}

	// Confirming a second time is single-use and must NOT re-execute.
	second := decodeReply[proposalReply](t, ownerBrowser.PostJSON(confirmPath, map[string]any{}))
	if second.Status != models.ProposalSaved {
		t.Fatalf("expected saved status on second confirm, got %+v", second)
	}
	if fake.deployCalls.Load() != 1 {
		t.Fatalf("write tool executed twice on double confirm: %d", fake.deployCalls.Load())
	}
}

func TestAssistantMCPWriteTextConfirmationFallback(t *testing.T) {
	fake := &fakeRemoteMCP{expectedAuth: "Bearer mobile-tok"}
	mcpSrv := fake.start(t)

	deepSeek := &fakeDeepSeek{answers: []string{
		calling("mcp_call", map[string]any{
			"server":    "ssrv",
			"tool":      "deploy_application",
			"arguments": map[string]any{"app": "web"},
		}),
		saying("Confirm to deploy web on ssrv."),
		saying("Deployed web on ssrv."),
		saying("Already done."),
	}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/settings/mcp-servers", map[string]any{
		"name":       "ssrv",
		"url":        mcpSrv.URL,
		"auth_token": "mobile-tok",
		"enabled":    true,
	})

	first := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{
		"message": "Deploy web on ssrv",
	}))
	if len(first.Proposals) != 1 || first.Proposals[0].Status != models.ProposalPending {
		t.Fatalf("expected pending proposal, got %+v", first.Proposals)
	}
	if fake.deployCalls.Load() != 0 {
		t.Fatalf("deploy ran before text confirmation")
	}

	// Reply "yes" in the same conversation -> executes once.
	second := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{
		"conversation_id": first.ConversationID,
		"message":         "yes",
	}))
	if len(second.Proposals) != 1 || second.Proposals[0].Status != models.ProposalSaved {
		t.Fatalf("expected saved proposal after yes reply, got %+v", second.Proposals)
	}
	if fake.deployCalls.Load() != 1 {
		t.Fatalf("expected 1 deploy call after yes, got %d", fake.deployCalls.Load())
	}

	// Second "yes" must NOT re-execute.
	browser.PostJSON("/assistant/messages", map[string]any{
		"conversation_id": first.ConversationID,
		"message":         "yes",
	})
	if fake.deployCalls.Load() != 1 {
		t.Fatalf("expected deploy to remain 1 after second yes, got %d", fake.deployCalls.Load())
	}
}
