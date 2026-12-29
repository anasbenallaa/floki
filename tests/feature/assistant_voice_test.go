package feature_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// fakeWhisper stands in for OpenAI's transcription API.
type fakeWhisper struct {
	mu       sync.Mutex
	calls    int
	auth     string
	model    string
	filename string
	language string
	audio    []byte
	status   int
}

func (f *fakeWhisper) start(t *testing.T) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/transcriptions" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Error(err)
			return
		}
		reader := multipart.NewReader(r.Body, params["boundary"])
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls++
		f.auth = r.Header.Get("Authorization")
		for {
			part, err := reader.NextPart()
			if err != nil {
				break
			}
			data, _ := io.ReadAll(part)
			switch part.FormName() {
			case "file":
				f.filename = part.FileName()
				f.audio = data
			case "model":
				f.model = string(data)
			case "language":
				f.language = string(data)
			}
		}
		if f.status != 0 && f.status != http.StatusOK {
			w.WriteHeader(f.status)
			io.WriteString(w, `{"error":{"message":"nope"}}`)
			return
		}
		io.WriteString(w, `{"text":" Salam, chhal revenu had l3am? "}`)
	}))
	t.Cleanup(server.Close)
	t.Setenv("OPENAI_BASE_URL", server.URL+"/v1")
}

// wav is half a second of silence, a real WAV file.
func wav() []byte {
	var b bytes.Buffer
	const samples = 4000
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(36+samples*2))
	b.WriteString("WAVEfmt ")
	binary.Write(&b, binary.LittleEndian, uint32(16))
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint32(8000))
	binary.Write(&b, binary.LittleEndian, uint32(16000))
	binary.Write(&b, binary.LittleEndian, uint16(2))
	binary.Write(&b, binary.LittleEndian, uint16(16))
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, uint32(samples*2))
	b.Write(make([]byte, samples*2))

	return b.Bytes()
}

func voiceFile(name string) webtest.File {
	return webtest.File{Field: "audio", Name: name, Content: wav()}
}

func TestVoiceNeedsAnOpenAIKeyAndSaysWhereToAddOne(t *testing.T) {
	whisper := &fakeWhisper{}
	whisper.start(t)
	t.Setenv("OPENAI_API_KEY", "")

	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.Upload("/assistant/transcriptions", nil, voiceFile("voice.wav")).
		AssertServiceUnavailable().AssertJSONPath("message", "Add an OpenAI key in Settings → AI to use voice.")
	if whisper.calls != 0 {
		t.Error("OpenAI was called without a key")
	}

	client.Upload("/assistant/transcriptions", nil, voiceFile("voice.wav")).AssertRedirect("/login")
	client.Upload("/api/v1/assistant/transcriptions", nil, voiceFile("voice.wav")).AssertUnauthorized()
	client.WithToken("not-a-real-token").Upload("/api/v1/assistant/transcriptions", nil, voiceFile("voice.wav")).AssertUnauthorized()
}

func TestVoiceIsTranscribedWithTheKeyFromTheEnvironment(t *testing.T) {
	whisper := &fakeWhisper{}
	whisper.start(t)
	t.Setenv("OPENAI_API_KEY", "env-openai-key")

	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Upload("/assistant/transcriptions", nil, voiceFile("voice.wav")).
		AssertOK().AssertJSONPath("text", "Salam, chhal revenu had l3am?")

	whisper.mu.Lock()
	defer whisper.mu.Unlock()
	if whisper.auth != "Bearer env-openai-key" || whisper.model != "whisper-1" || whisper.filename != "voice.wav" {
		t.Errorf("OpenAI got auth %q, model %q, file %q", whisper.auth, whisper.model, whisper.filename)
	}
	if whisper.language != "" {
		t.Error("a language was forced")
	}
	if !bytes.Equal(whisper.audio, wav()) {
		t.Error("OpenAI didn't get the recording")
	}
}

func TestVoiceUsesTheSavedOpenAIKeyBeforeTheEnvironment(t *testing.T) {
	whisper := &fakeWhisper{}
	whisper.start(t)
	t.Setenv("OPENAI_API_KEY", "env-openai-key")

	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PatchJSON("/settings/ai", map[string]any{"provider": "deepseek", "openai_api_key": "saved-openai-key"}).
		AssertRedirect("/settings/ai")
	stored, err := model.Query[models.AISetting]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.OpenaiAPIKey == nil || stored.OpenaiAPIKey.Value != "saved-openai-key" {
		t.Fatal("the OpenAI key wasn't saved")
	}
	page := browser.Get("/settings/ai")
	page.AssertInertia("settings/AI").AssertProp("hasOpenAIApiKey", true)
	if strings.Contains(page.Body, "saved-openai-key") {
		t.Error("the settings page sends the saved OpenAI key back")
	}

	// Saving again with the field empty keeps the key.
	browser.PatchJSON("/settings/ai", map[string]any{"provider": "deepseek", "openai_api_key": ""}).AssertRedirect("/settings/ai")

	browser.Upload("/assistant/transcriptions", nil, voiceFile("voice.m4a")).AssertOK()
	whisper.mu.Lock()
	if whisper.auth != "Bearer saved-openai-key" || whisper.filename != "voice.wav" && whisper.filename != "voice.m4a" {
		t.Errorf("OpenAI got auth %q, file %q", whisper.auth, whisper.filename)
	}
	whisper.mu.Unlock()

	browser.PatchJSON("/settings/ai", map[string]any{"provider": "deepseek", "clear_openai_api_key": true}).AssertRedirect("/settings/ai")
	browser.Get("/settings/ai").AssertInertia("settings/AI").AssertProp("hasOpenAIApiKey", false)
	browser.Upload("/assistant/transcriptions", nil, voiceFile("voice.wav")).AssertOK()
	whisper.mu.Lock()
	defer whisper.mu.Unlock()
	if whisper.auth != "Bearer env-openai-key" {
		t.Errorf("after clearing, OpenAI got auth %q", whisper.auth)
	}
}

func TestTheMobileAppCanTranscribeVoice(t *testing.T) {
	whisper := &fakeWhisper{}
	whisper.start(t)
	t.Setenv("OPENAI_API_KEY", "env-openai-key")

	client := tests.New(t)
	user := client.Create(factories.User)
	app := mobileApp(t, client, &user)

	app.Upload("/api/v1/assistant/transcriptions", nil, voiceFile("voice.m4a")).
		AssertOK().AssertJSONPath("text", "Salam, chhal revenu had l3am?")
}

func TestVoiceRefusesOtherFilesAndReportsOpenAIErrors(t *testing.T) {
	whisper := &fakeWhisper{}
	whisper.start(t)
	t.Setenv("OPENAI_API_KEY", "env-openai-key")

	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.Upload("/assistant/transcriptions", nil).AssertInvalid("audio")
	browser.Upload("/assistant/transcriptions", nil, webtest.FakeImage("audio", "photo.png", 4, 4)).
		AssertStatus(http.StatusUnprocessableEntity)
	browser.Upload("/assistant/transcriptions", nil, webtest.FakeFile("audio", "voice.wav", 25*1024+512)).AssertInvalid("audio")

	whisper.status = http.StatusUnauthorized
	browser.Upload("/assistant/transcriptions", nil, voiceFile("voice.wav")).AssertStatus(http.StatusBadGateway)
	whisper.status = http.StatusInternalServerError
	browser.Upload("/assistant/transcriptions", nil, voiceFile("voice.wav")).
		AssertStatus(http.StatusBadGateway).AssertDontSee("env-openai-key")
}
