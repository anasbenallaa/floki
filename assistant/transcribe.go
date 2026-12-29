package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"strings"
	"time"
)

// ErrNoOpenAIKey means neither the AI settings nor OPENAI_API_KEY has an OpenAI key for voice.
var ErrNoOpenAIKey = errors.New("no OpenAI key for voice")

// NoOpenAIKeyMessage is what the apps show when voice has no key.
const NoOpenAIKeyMessage = "Add an OpenAI key in Settings → AI to use voice."

// voicePrompt hints Whisper at the languages the user mixes, without forcing one.
const voicePrompt = "Floki, facture, client, MAD, dirham. Moroccan Darija, français, English."

var whisperClient = &http.Client{Timeout: 2 * time.Minute}

// OpenAIKey is the OpenAI key for voice: the one saved in the user's AI settings, or OPENAI_API_KEY.
func OpenAIKey(ctx context.Context) (string, error) {
	setting, err := Setting(ctx)
	if err != nil {
		return "", err
	}
	if setting != nil {
		if key := secret(setting.OpenaiAPIKey); key != "" {
			return key, nil
		}
	}

	return strings.TrimSpace(os.Getenv("OPENAI_API_KEY")), nil
}

func whisperURL() string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("OPENAI_BASE_URL")), "/")
	if base == "" {
		base = "https://api.openai.com/v1"
	}

	return base + "/audio/transcriptions"
}

// Transcribe sends an audio file to OpenAI Whisper and returns its text. The file is only read, never kept.
func Transcribe(ctx context.Context, key, path, filename, contentType string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	part, err := form.CreatePart(header)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", err
	}
	_ = form.WriteField("model", "whisper-1")
	_ = form.WriteField("response_format", "json")
	_ = form.WriteField("prompt", voicePrompt)
	if err := form.Close(); err != nil {
		return "", err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, whisperURL(), &body)
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+key)
	request.Header.Set("Content-Type", form.FormDataContentType())

	response, err := whisperClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if response.StatusCode == http.StatusUnauthorized {
		return "", errBadOpenAIKey
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OpenAI answered %d", response.StatusCode)
	}

	var result struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(answer, &result); err != nil {
		return "", err
	}

	return strings.TrimSpace(result.Text), nil
}

// errBadOpenAIKey means OpenAI refused the key.
var errBadOpenAIKey = errors.New("OpenAI refused the key")

// BadOpenAIKey reports whether err is OpenAI refusing the key.
func BadOpenAIKey(err error) bool { return errors.Is(err, errBadOpenAIKey) }
