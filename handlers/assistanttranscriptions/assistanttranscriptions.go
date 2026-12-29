// Package assistanttranscriptions turns a voice recording into text with OpenAI Whisper, for the assistant's
// microphone on the web and in the iOS app.
package assistanttranscriptions

import (
	"errors"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/assistant"
)

// MaxKilobytes is the largest recording accepted: 25 MB, the limit of OpenAI.
const MaxKilobytes = 25 * 1024

type Transcribe struct {
	Audio *web.Upload `json:"audio"`
}

func (f *Transcribe) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Audio, rule.Required, rule.Max(MaxKilobytes)).Label("recording"),
	)
}

// formats maps the extensions Whisper accepts to the content type sent to OpenAI.
var formats = map[string]string{
	"m4a": "audio/mp4", "mp4": "audio/mp4", "mpga": "audio/mpeg", "mp3": "audio/mpeg",
	"webm": "audio/webm", "wav": "audio/wav", "ogg": "audio/ogg", "oga": "audio/ogg", "flac": "audio/flac",
}

// format is the extension to send the recording as, from its bytes and, for containers the detector can't tell
// apart, from its name. Empty means it isn't audio Whisper takes.
func format(file *web.Upload) string {
	detected := strings.ToLower(file.Extension())
	named := strings.ToLower(strings.TrimPrefix(path.Ext(file.Name), "."))
	kind := file.ContentType()

	switch detected {
	case "mp3", "mpga":
		return "mp3"
	case "wav":
		return "wav"
	case "flac":
		return "flac"
	case "ogg", "oga":
		return "ogg"
	case "m4a":
		return "m4a"
	case "webm":
		return "webm"
	case "mp4":
		// MP4 and M4A share a container; Safari records M4A.
		return "m4a"
	}
	// MediaRecorder in some browsers writes WebM or MP4 that is detected as video, or not detected at all.
	if strings.HasPrefix(kind, "video/") || kind == "application/octet-stream" || kind == "" {
		if _, ok := formats[named]; ok {
			if named == "mp4" {
				return "m4a"
			}
			return named
		}
	}

	return ""
}

func problem(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}

// Store transcribes the uploaded recording and answers {"text": "..."}. The recording is never stored.
func Store(r *web.Request) *web.Response {
	key, err := assistant.OpenAIKey(r)
	if err != nil {
		return web.Fail(err)
	}
	if key == "" {
		return problem(http.StatusServiceUnavailable, assistant.NoOpenAIKeyMessage)
	}

	form, err := r.Validate[Transcribe]()
	if err != nil {
		return web.Fail(err)
	}
	extension := format(form.Audio)
	if extension == "" || form.Audio.Size == 0 {
		return problem(http.StatusUnprocessableEntity, "The recording isn't an audio file Floki can read.")
	}

	text, err := assistant.Transcribe(r, key, form.Audio.Path(), "voice."+extension, formats[extension])
	if assistant.BadOpenAIKey(err) {
		return problem(http.StatusBadGateway, "OpenAI refused the key. Check the OpenAI key in Settings → AI.")
	}
	if err != nil {
		if !errors.Is(err, r.Err()) {
			slog.ErrorContext(r, "the recording couldn't be transcribed", "error", err)
		}

		return problem(http.StatusBadGateway, "The recording couldn't be turned into text. Try again.")
	}

	return web.JSON(map[string]string{"text": text})
}
