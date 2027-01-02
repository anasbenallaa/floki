package mcpclient

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestValidateURL(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	if _, err := ValidateURL("https://ssrv.nexudev.com/mcp"); err != nil {
		t.Fatalf("expected https URL to pass: %v", err)
	}
	if _, err := ValidateURL("http://127.0.0.1:8080/mcp"); err != nil {
		t.Fatalf("expected localhost http URL to pass in dev: %v", err)
	}
	if _, err := ValidateURL("http://ssrv.nexudev.com/mcp"); err == nil {
		t.Fatalf("expected non-local http URL to fail")
	}
	if _, err := ValidateURL("https://user:pass@ssrv.nexudev.com/mcp"); err == nil {
		t.Fatalf("expected URL with embedded credentials to fail")
	}

	t.Setenv("APP_ENV", "production")
	if _, err := ValidateURL("http://127.0.0.1:8080/mcp"); err == nil {
		t.Fatalf("expected localhost http URL to fail in production")
	}
}

func TestClassifyTool(t *testing.T) {
	boolPtr := func(b bool) *bool { return &b }

	cases := []struct {
		name string
		tool Tool
		want string
	}{
		{"read by name", Tool{Name: "list_applications", Description: "List all Coolify applications"}, AccessRead},
		{"read logs", Tool{Name: "get_application_logs", Description: "Fetch container logs"}, AccessRead},
		{"write deploy", Tool{Name: "deploy_application", Description: "Deploy an app"}, AccessWrite},
		{"write restart", Tool{Name: "restart_service", Description: "Restart a service"}, AccessWrite},
		{"write env", Tool{Name: "update_env_vars", Description: "Update environment variables"}, AccessWrite},
		{"destructive annotation overrides", Tool{Name: "inspect_thing", Annotations: &ToolAnnotations{DestructiveHint: boolPtr(true)}}, AccessWrite},
		{"readOnly false overrides", Tool{Name: "get_token", Annotations: &ToolAnnotations{ReadOnlyHint: boolPtr(false)}}, AccessWrite},
		{"readOnly true with neutral name", Tool{Name: "coolify_overview", Annotations: &ToolAnnotations{ReadOnlyHint: boolPtr(true)}}, AccessRead},
		{"mutating name overrides readOnly true", Tool{Name: "delete_server", Annotations: &ToolAnnotations{ReadOnlyHint: boolPtr(true)}}, AccessWrite},
		{"ambiguous defaults to write", Tool{Name: "coolify_action", Description: "Perform an operation"}, AccessWrite},
	}

	for _, tc := range cases {
		if got := ClassifyTool(tc.tool); got != tc.want {
			t.Errorf("%s: ClassifyTool(%q) = %q, want %q", tc.name, tc.tool.Name, got, tc.want)
		}
	}
}

func TestSanitizeArguments(t *testing.T) {
	out := SanitizeArguments(map[string]any{
		"app_uuid":  "abc-123",
		"api_token": "super-secret-value",
		"password":  "hunter2",
	})
	if strings.Contains(out, "super-secret-value") || strings.Contains(out, "hunter2") {
		t.Fatalf("secret leaked in sanitized args: %s", out)
	}
	if !strings.Contains(out, "app_uuid=abc-123") || !strings.Contains(out, "api_token=[redacted]") {
		t.Fatalf("unexpected sanitized args: %s", out)
	}
}

func TestStreamableHTTPSSEAndSessionID(t *testing.T) {
	t.Setenv("APP_ENV", "testing")

	var mu sync.Mutex
	var gotSessionIDs []string
	var gotAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			ID     *int64 `json:"id"`
			Method string `json:"method"`
		}
		_ = json.Unmarshal(body, &req)

		mu.Lock()
		gotAuth = r.Header.Get("Authorization")
		if sid := r.Header.Get("Mcp-Session-Id"); sid != "" {
			gotSessionIDs = append(gotSessionIDs, sid)
		}
		mu.Unlock()

		w.Header().Set("Mcp-Session-Id", "sess-xyz-42")
		switch req.Method {
		case "initialize":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, ": keepalive\n\nevent: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\",\"params\":{}}\n\nevent: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":{\"protocolVersion\":\"2025-03-26\",\"capabilities\":{}}}\n\n", *req.ID)
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/list":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"id\":%d,\ndata: \"result\":{\"tools\":[{\"name\":\"list_apps\",\"description\":\"List apps\"},{\"name\":\"deploy_app\",\"description\":\"Deploy app\"}]}}\n\n", *req.ID)
		case "tools/call":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"apps: api, web\"}]}}\n\n", *req.ID)
		}
	}))
	defer srv.Close()

	client := DefaultClient()
	ep := Endpoint{URL: srv.URL, AuthHeader: "Authorization", AuthToken: "tok-123"}

	tools, err := client.ListTools(context.Background(), ep)
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	if len(tools) != 2 || tools[0].Name != "list_apps" || tools[1].Name != "deploy_app" {
		t.Fatalf("unexpected tools: %+v", tools)
	}

	res, err := client.CallTool(context.Background(), ep, "list_apps", nil)
	if err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}
	if res.Text() != "apps: api, web" {
		t.Fatalf("unexpected result text: %q", res.Text())
	}

	mu.Lock()
	defer mu.Unlock()
	if gotAuth != "Bearer tok-123" {
		t.Errorf("Authorization header = %q, want Bearer tok-123", gotAuth)
	}
	if len(gotSessionIDs) < 2 || gotSessionIDs[0] != "sess-xyz-42" {
		t.Errorf("expected Mcp-Session-Id propagation, got %v", gotSessionIDs)
	}
}
