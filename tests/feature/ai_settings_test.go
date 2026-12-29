package feature_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// fakeOllama stands in for an OpenAI-compatible server like Ollama.
type fakeOllama struct {
	mu      sync.Mutex
	answers []string
	sent    []string
	headers []http.Header
	down    bool
}

func (f *fakeOllama) start(t *testing.T) string {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			io.WriteString(w, `{"data":[{"id":"qwen3:14b"}]}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.sent = append(f.sent, string(body))
		f.headers = append(f.headers, r.Header.Clone())
		if f.down {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if len(f.answers) == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		answer := f.answers[0]
		f.answers = f.answers[1:]
		if strings.Contains(string(body), `"stream":true`) {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, streamed(answer))
			return
		}
		io.WriteString(w, answer)
	}))
	t.Cleanup(server.Close)

	return server.URL + "/v1"
}

func TestTheAssistantUsesTheUsersOllamaModel(t *testing.T) {
	ollama := &fakeOllama{answers: []string{
		calling("list-clients", map[string]any{}),
		saying("<think>The user wants clients.</think>Ma kayn hta client."),
	}}
	base := ollama.start(t)
	deepSeek := &fakeDeepSeek{answers: []string{saying("DeepSeek")}}
	deepSeek.app(t)
	client := tests.New(t, laraveltest.Env(map[string]string{"DEEPSEEK_API_KEY": "test-key"}))
	_ = deepSeek
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PatchJSON("/settings/ai", map[string]any{"provider": "openai", "base_url": base, "model": "qwen3:14b",
		"api_key": "ollama-secret", "access_client_id": "cf-id-secret", "access_client_secret": "cf-secret-value",
		"fallback": true}).AssertRedirect("/settings/ai")

	stored, err := model.Query[models.AISetting]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.APIKey == nil || stored.APIKey.Value != "ollama-secret" {
		t.Errorf("the key wasn't saved")
	}

	page := browser.Get("/settings/ai")
	for _, secret := range []string{"ollama-secret", "cf-id-secret", "cf-secret-value"} {
		if strings.Contains(page.Body, secret) {
			t.Errorf("the settings page shows %s", secret)
		}
	}
	page.AssertInertia("settings/AI").AssertProp("hasApiKey", true).AssertProp("hasAccessToken", true)

	reply := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "Clients?"}))
	if len(reply.Messages) == 0 || reply.Messages[len(reply.Messages)-1].Text != "Ma kayn hta client." {
		t.Errorf("the chat answered %+v", reply.Messages)
	}
	if len(ollama.sent) != 2 {
		t.Fatalf("Ollama got %d requests", len(ollama.sent))
	}
	if !strings.Contains(ollama.sent[1], `"tool_call_id":"call_list-clients"`) || !strings.Contains(ollama.sent[1], `"role":"tool"`) {
		t.Errorf("the tool result didn't go back: %s", ollama.sent[1])
	}
	if !strings.Contains(ollama.sent[0], `"think":false`) || !strings.Contains(ollama.sent[0], "/no_think") {
		t.Errorf("thinking wasn't turned off: %s", ollama.sent[0])
	}
	if h := ollama.headers[0]; h.Get("CF-Access-Client-Id") != "cf-id-secret" || h.Get("Authorization") != "Bearer ollama-secret" {
		t.Errorf("the headers are %v", h)
	}
}

func TestTheAssistantFallsBackToDeepSeek(t *testing.T) {
	ollama := &fakeOllama{down: true}
	base := ollama.start(t)
	deepSeek := &fakeDeepSeek{answers: []string{saying("From DeepSeek"), saying("From DeepSeek")}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	browser.PatchJSON("/settings/ai", map[string]any{"provider": "openai", "base_url": base, "fallback": true})

	reply := decodeReply[map[string]any](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "Salam"}))
	if reply["fallback"] != true {
		t.Errorf("the chat didn't say it fell back: %v", reply)
	}

	res := browser.PostJSON("/assistant/messages/stream", map[string]any{"message": "Salam"})
	if !strings.Contains(res.Body, "From DeepSeek") || !strings.Contains(res.Body, `"fallback":true`) {
		t.Errorf("the streamed chat didn't fall back to DeepSeek: %s", res.Body)
	}
}
