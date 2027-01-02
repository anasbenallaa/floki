package feature_test

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/assistant"
	"app/database/factories"
	"app/models"
)

type deploymentServer struct {
	mu          sync.Mutex
	mode        string
	statuses    []string
	deploys     int
	polls       int
	unsafePolls int
	statusWrite bool
}

func (d *deploymentServer) start(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			ID     *int64         `json:"id"`
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		_ = json.Unmarshal(body, &req)
		w.Header().Set("Content-Type", "application/json")
		if req.ID == nil {
			w.WriteHeader(http.StatusAccepted)

			return
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		var result any
		content := func(value any) map[string]any {
			encoded, _ := json.Marshal(value)

			return map[string]any{"content": []any{map[string]any{"type": "text", "text": string(encoded)}}}
		}
		switch req.Method {
		case "initialize":
			result = map[string]any{"protocolVersion": "2023-11-25", "capabilities": map[string]any{}, "serverInfo": map[string]any{"name": "test", "version": "1"}}
		case "tools/list":
			tools := []any{
				map[string]any{
					"name": "list_applications", "description": "List applications",
					"annotations": map[string]any{"readOnlyHint": true},
					"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
				},
				map[string]any{
					"name": "deploy", "description": "Deploy an application",
					"annotations": map[string]any{"readOnlyHint": false},
					"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"uuid": map[string]any{"type": "string"}}},
				},
			}
			if d.mode != "no-status" {
				tools = append(tools, map[string]any{
					"name": "get_deployment", "description": "Get a deployment",
					"annotations": map[string]any{"readOnlyHint": !d.statusWrite},
					"inputSchema": map[string]any{
						"type":       "object",
						"properties": map[string]any{"deployment_uuid": map[string]any{"type": "string"}},
						"required":   []string{"deployment_uuid"},
					},
				})
			}
			result = map[string]any{"tools": tools}
		case "tools/call":
			name, _ := req.Params["name"].(string)
			args, _ := req.Params["arguments"].(map[string]any)
			switch name {
			case "list_applications":
				result = content([]any{map[string]any{"uuid": "app-wasla", "name": "wasla", "status": "running"}})
			case "deploy":
				d.deploys++
				result = content(map[string]any{"deployments": []any{map[string]any{
					"message": "Deployment queued", "resource_uuid": "app-wasla", "deployment_uuid": "dep-123",
				}}})
			case "get_deployment":
				d.polls++
				if d.statusWrite {
					d.unsafePolls++
				}
				if args["deployment_uuid"] != "dep-123" {
					t.Errorf("status asked for %v", args)
				}
				status := d.statuses[min(d.polls-1, len(d.statuses)-1)]
				answer := map[string]any{"deployment_uuid": "dep-123", "status": status, "logs": "failed step that was retried"}
				if status == "failed" {
					answer["error"] = "Build exited with code 1"
				}
				result = content(answer)
			default:
				t.Errorf("unexpected tool %s", name)
				result = content(map[string]any{})
			}
		default:
			result = map[string]any{}
		}
		encoded, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		_, _ = w.Write(encoded)
	}))
	t.Cleanup(server.Close)

	return server
}

type timelineReply struct {
	ConversationID string `json:"conversation_id"`
	Messages       []struct {
		Role string `json:"role"`
		Text string `json:"text"`
	} `json:"messages"`
	Proposals []assistant.Proposal `json:"proposals"`
}

func TestMCPStreamShowsOneReplyAndPendingConfirmation(t *testing.T) {
	for _, endpoint := range []string{"/assistant/messages/stream", "/assistant/messages"} {
		t.Run(endpoint, func(t *testing.T) {
			fake := &fakeRemoteMCP{}
			srv := fake.start(t)
			first := answerWith(map[string]any{"role": "assistant", "content": "The deployment card is ready. Press Confirm.", "tool_calls": []any{map[string]any{
				"id": "call_deploy", "type": "function",
				"function": map[string]any{"name": "mcp_call", "arguments": "{\"server\":\"ssrv\",\"tool\":\"deploy_application\",\"arguments\":{\"app\":\"api\"}}"},
			}}})
			deepSeek := &fakeDeepSeek{answers: []string{first, saying("Check the deployment card and press Confirm."), saying("You're welcome.")}}
			client := deepSeek.app(t)
			user := client.Create(factories.User)
			browser := client.ActingAs(&user)
			browser.PostJSON("/settings/mcp-servers", map[string]any{"name": "ssrv", "url": srv.URL, "enabled": true})

			res := browser.PostJSON(endpoint, map[string]any{"message": "Redeploy api on ssrv"})
			if res.Status != http.StatusOK {
				t.Fatalf("answered %d: %s", res.Status, res.Body)
			}
			loaded := decodeReply[timelineReply](t, browser.Get("/assistant"))
			if len(loaded.Messages) != 2 || loaded.Messages[1].Text != "Check the deployment card and press Confirm." {
				t.Fatalf("expected one final reply, got %+v", loaded.Messages)
			}
			if len(loaded.Proposals) != 1 || loaded.Proposals[0].Status != models.ProposalPending {
				t.Fatalf("unexpected proposals: %+v", loaded.Proposals)
			}
			if fake.deployCalls.Load() != 0 {
				t.Fatal("executed before confirmation")
			}

			later := decodeReply[timelineReply](t, browser.PostJSON("/assistant/messages", map[string]any{
				"conversation_id": loaded.ConversationID, "message": "Thanks",
			}))
			if len(later.Messages) != 4 || len(later.Proposals) != 1 {
				t.Fatalf("unexpected later conversation: %+v", later)
			}
			if p := later.Proposals[0].Position; p == nil || *p != 2 {
				t.Fatalf("the card moved from where it was proposed: %+v", later.Proposals[0])
			}

			// Cards saved before positions were recorded are placed in the same turn.
			if _, err := model.Query[models.AssistantProposal]().WhereEq("id", later.Proposals[0].ID).
				Update(client.Context(), db.Values{"anchor_id": nil}); err != nil {
				t.Fatal(err)
			}
			legacy := decodeReply[timelineReply](t, browser.Get("/assistant?conversation="+loaded.ConversationID))
			if p := legacy.Proposals[0].Position; p == nil || *p != 2 {
				t.Fatalf("the legacy card is misplaced: %+v", legacy.Proposals[0])
			}
		})
	}
}

func TestConfirmedMCPDeploymentIsFollowedUntilItEnds(t *testing.T) {
	for _, mode := range []string{"finished", "failed", "no-status", "unsafe", "timeout", "text"} {
		t.Run(mode, func(t *testing.T) {
			fake := &deploymentServer{mode: mode, statuses: []string{"queued", "in_progress", "finished"}}
			if mode == "failed" {
				fake.statuses = []string{"queued", "in_progress", "failed"}
			}
			srv := fake.start(t)
			deepSeek := &fakeDeepSeek{answers: []string{
				calling("mcp_call", map[string]any{"server": "nexudev", "tool": "list_applications"}),
				calling("mcp_call", map[string]any{"server": "nexudev", "tool": "deploy", "arguments": map[string]any{"uuid": "app-wasla"}}),
				saying("Checki l card w press Confirm."),
				saying("Wakha."),
			}}
			client := deepSeek.app(t)
			user := client.Create(factories.User)
			browser := client.ActingAs(&user)
			browser.PostJSON("/settings/mcp-servers", map[string]any{"name": "nexudev", "url": srv.URL, "enabled": true})

			first := decodeReply[timelineReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "t9der der liya re deploy l wasla?"}))
			if len(first.Proposals) != 1 || first.Proposals[0].Status != models.ProposalPending {
				t.Fatalf("expected a pending card: %+v", first)
			}
			id := first.Proposals[0].ID
			path := fmt.Sprintf("/assistant/proposals/%d/confirmation", id)
			if mode == "text" {
				browser.PostJSON("/assistant/messages", map[string]any{"conversation_id": first.ConversationID, "message": "yes"}).AssertOK()
			} else {
				confirmed := decodeReply[assistant.Proposal](t, browser.PostJSON(path, map[string]any{}))
				if confirmed.Status != models.ProposalSaved {
					t.Fatalf("expected confirmed action: %+v", confirmed)
				}
				browser.PostJSON(path, map[string]any{}).AssertOK()
			}
			if fake.deploys != 1 {
				t.Fatalf("deploy ran %d times", fake.deploys)
			}

			load := func() timelineReply {
				return decodeReply[timelineReply](t, browser.Get("/assistant?conversation="+first.ConversationID))
			}
			textOf := func(chat timelineReply) string {
				var lines []string
				for _, m := range chat.Messages {
					lines = append(lines, m.Text)
				}

				return strings.Join(lines, "\n")
			}
			started := load()
			if mode == "no-status" {
				if !strings.Contains(textOf(started), "Deploy dyal wasla bda. Swelni men b3d") || started.Proposals[0].Watching {
					t.Fatalf("expected a message to ask later:\n%s", textOf(started))
				}
				if err := assistant.ProcessMCPFollowups(client.Context()); err != nil {
					t.Fatal(err)
				}
				if fake.polls != 0 {
					t.Fatal("polled without a status tool")
				}

				return
			}
			startText := "Deploy dyal wasla bda, ghayakhed chi d9aye9, ghan3lmek mli ysali."
			if strings.Count(textOf(started), startText) != 1 || !started.Proposals[0].Watching {
				t.Fatalf("expected one start message:\n%s\n%+v", textOf(started), started.Proposals)
			}
			if mode == "text" {
				texts := textOf(started)
				yes := strings.Index(texts, "\nyes\n")
				if yes < 0 || strings.Index(texts, startText) < yes {
					t.Fatalf("the start message isn't after the confirmation:\n%s", texts)
				}
			}

			poll := func() {
				t.Helper()
				values := db.Values{"next_poll_at": time.Now().Add(-time.Second)}
				if mode == "timeout" {
					values["deadline"] = time.Now().Add(-time.Second)
				}
				if _, err := model.Query[models.AssistantMCPFollowup]().WhereEq("proposal_id", id).Update(client.Context(), values); err != nil {
					t.Fatal(err)
				}
				if err := assistant.ProcessMCPFollowups(client.Context()); err != nil {
					t.Fatal(err)
				}
			}

			if mode == "unsafe" {
				fake.mu.Lock()
				fake.statusWrite = true
				fake.mu.Unlock()
				poll()
				got := load()
				if fake.polls != 0 || fake.unsafePolls != 0 || got.Proposals[0].Watching {
					t.Fatalf("called a status tool that became a write: polls=%d\n%s", fake.polls, textOf(got))
				}

				return
			}
			if mode == "timeout" {
				poll()
				got := load()
				if got.Proposals[0].Watching || !strings.Contains(textOf(got), "20 d9i9a") || fake.polls != 0 {
					t.Fatalf("timeout wasn't recorded:\n%s", textOf(got))
				}

				return
			}

			for i := 0; i < 2; i++ {
				poll()
				if got := load(); !got.Proposals[0].Watching || len(got.Messages) != len(started.Messages) {
					t.Fatalf("ended before the deployment did:\n%s", textOf(got))
				}
			}
			poll()
			poll()
			done := load()
			want := "Deploy dyal wasla sala ✅"
			if mode == "failed" {
				want = "Deploy dyal wasla ma kamelch: Build exited with code 1"
			}
			if done.Proposals[0].Watching || strings.Count(textOf(done), want) != 1 || done.Messages[len(done.Messages)-1].Text != want {
				t.Fatalf("expected final message %q:\n%s", want, textOf(done))
			}
			if fake.polls != 3 {
				t.Fatalf("polled %d times", fake.polls)
			}
			audits, err := model.Query[models.MCPAuditLog]().WhereEq("user_id", user.ID).WhereEq("tool_name", "get_deployment").Get(client.Context())
			if err != nil || len(audits) != 3 {
				t.Fatalf("expected 3 polling audit entries, got %d: %v", len(audits), err)
			}
			for _, audit := range audits {
				if audit.Access != "read" {
					t.Errorf("poll audited as %s", audit.Access)
				}
			}
		})
	}
}
