package feature_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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

func TestAISettingsKeepSavedSecretsWithoutSendingThemBack(t *testing.T) {
	var sent http.Header
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		sent = r.Header.Clone()
		io.WriteString(w, `{"data":[]}`)
	}))
	t.Cleanup(server.Close)

	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PatchJSON("/settings/ai", map[string]any{"provider": "openai", "base_url": server.URL + "/v1",
		"api_key": "first-api-secret", "access_client_id": "only-client-id"}).AssertRedirect("/settings/ai")
	browser.Get("/settings/ai").AssertInertia("settings/AI").
		AssertProp("hasApiKey", true).AssertProp("hasAccessToken", true).AssertProp("hasAccessClientSecret", false)

	browser.PatchJSON("/settings/ai", map[string]any{"provider": "openai", "base_url": server.URL + "/v1",
		"access_client_secret": "first-cf-secret"}).AssertRedirect("/settings/ai")

	browser.PatchJSON("/settings/ai", map[string]any{"provider": "openai", "base_url": server.URL + "/v1",
		"model": "qwen3:14b", "api_key": "", "access_client_id": "", "access_client_secret": ""}).AssertRedirect("/settings/ai")

	checkSaved := func(key, secret string) {
		t.Helper()
		stored, err := model.Query[models.AISetting]().Sole(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if stored.APIKey == nil || stored.APIKey.Value != key {
			t.Error("the saved API key is not the expected one")
		}
		if stored.AccessClientSecret == nil || stored.AccessClientSecret.Value != secret {
			t.Error("the saved Cloudflare secret is not the expected one")
		}

		page := browser.Get("/settings/ai")
		page.AssertInertia("settings/AI").AssertProp("hasApiKey", true).AssertProp("hasAccessClientSecret", true)
		connection := browser.PostJSON("/settings/ai/test", map[string]any{"provider": "openai", "base_url": server.URL + "/v1"})
		for _, body := range []string{page.Body, connection.Body} {
			for _, value := range []string{key, secret} {
				if strings.Contains(body, value) {
					t.Error("a response sends a saved secret back")
				}
			}
		}
		mu.Lock()
		defer mu.Unlock()
		if sent.Get("Authorization") != "Bearer "+key || sent.Get("CF-Access-Client-Secret") != secret {
			t.Error("the connection test didn't use the saved secrets")
		}
	}
	checkSaved("first-api-secret", "first-cf-secret")

	browser.PatchJSON("/settings/ai", map[string]any{"provider": "openai", "base_url": server.URL + "/v1",
		"api_key": "second-api-secret", "access_client_secret": "second-cf-secret"}).AssertRedirect("/settings/ai")
	checkSaved("second-api-secret", "second-cf-secret")

	browser.From("/settings/ai").Patch("/settings/ai", url.Values{
		"provider": {"openai"}, "base_url": {"invalid"},
		"api_key": {"invalid-api-secret"}, "access_client_id": {"invalid-client-id"},
		"access_client_secret": {"invalid-cf-secret"},
	}).AssertRedirectBackWithErrors("base_url").
		AssertSessionHasInput("base_url", "invalid").
		AssertSessionMissingInput("api_key").
		AssertSessionMissingInput("access_client_id").
		AssertSessionMissingInput("access_client_secret")

	browser.PatchJSON("/settings/ai", map[string]any{"provider": "openai", "base_url": server.URL + "/v1",
		"clear_api_key": true, "clear_access": true}).AssertRedirect("/settings/ai")
	browser.Get("/settings/ai").AssertInertia("settings/AI").
		AssertProp("hasApiKey", false).AssertProp("hasAccessToken", false).AssertProp("hasAccessClientSecret", false)
}
