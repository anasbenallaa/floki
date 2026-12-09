package wasla

import (
	"encoding/base64"
	"fmt"
	"mime"
	"strings"
)

// Types of an attachment, as Wasla names them in media.type.
const (
	MediaImage    = "image"
	MediaVideo    = "video"
	MediaAudio    = "audio"
	MediaDocument = "document"
	MediaSticker  = "sticker"
)

// Limits are the largest files that Wasla takes, per type, in bytes. Floki checks them first, so a file that Wasla
// would refuse isn't sent over the network and base64 encoded for nothing.
type Limits struct {
	Image, Video, Audio, Document, Sticker int64
}

// DefaultLimits are Wasla's, when its WASLA_MAX_*_BYTES variables aren't set.
var DefaultLimits = Limits{Image: 16 << 20, Video: 64 << 20, Audio: 16 << 20, Document: 100 << 20, Sticker: 500 << 10}

// LimitsFromEnv reads the same WASLA_MAX_*_BYTES variables that Wasla does, so that setting them in both keeps the
// two agreeing. A missing or invalid one keeps Wasla's default.
func LimitsFromEnv(get func(name string) string) Limits {
	limits := DefaultLimits
	for name, into := range map[string]*int64{
		"WASLA_MAX_IMAGE_BYTES":    &limits.Image,
		"WASLA_MAX_VIDEO_BYTES":    &limits.Video,
		"WASLA_MAX_AUDIO_BYTES":    &limits.Audio,
		"WASLA_MAX_DOCUMENT_BYTES": &limits.Document,
		"WASLA_MAX_STICKER_BYTES":  &limits.Sticker,
	} {
		var bytes int64
		if _, err := fmt.Sscanf(strings.TrimSpace(get(name)), "%d", &bytes); err == nil && bytes > 0 {
			*into = bytes
		}
	}

	return limits
}

// For returns the limit of one type, or 0 for a type that Wasla doesn't send.
func (l Limits) For(kind string) int64 {
	switch kind {
	case MediaImage:
		return l.Image
	case MediaVideo:
		return l.Video
	case MediaAudio:
		return l.Audio
	case MediaDocument:
		return l.Document
	case MediaSticker:
		return l.Sticker
	}

	return 0
}

// Max is the largest file of any type.
func (l Limits) Max() int64 {
	return max(l.Image, l.Video, l.Audio, l.Document, l.Sticker)
}

// RequestBytes is the largest request body that carries a file as base64 JSON, with room for the other fields.
func (l Limits) RequestBytes() int64 {
	return int64(base64.StdEncoding.EncodedLen(int(l.Max()))) + 256<<10
}

// UploadBytes is the largest multipart body: the largest file, with room for the other fields.
func (l Limits) UploadBytes() int64 {
	return l.Max() + 256<<10
}

// IsMediaType reports whether kind is a type that Wasla sends.
func IsMediaType(kind string) bool {
	return DefaultLimits.For(kind) > 0
}

// acceptedMimetypes are the content types that WhatsApp plays inline, per type, which Wasla accepts: a document is
// taken in any type.
var acceptedMimetypes = map[string][]string{
	MediaImage:   {"image/jpeg", "image/png"},
	MediaVideo:   {"video/mp4", "video/3gpp"},
	MediaAudio:   {"audio/ogg", "audio/mpeg", "audio/mp4", "audio/x-m4a", "audio/aac", "audio/amr"},
	MediaSticker: {"image/webp"},
}

// Mimetype is a content type without its parameters ("audio/ogg; codecs=opus" is "audio/ogg"), in lower case and
// under the name that Wasla knows it by.
func Mimetype(declared string) string {
	base, _, err := mime.ParseMediaType(strings.TrimSpace(declared))
	if err != nil {
		return ""
	}

	switch base = strings.ToLower(base); base {
	case "image/jpg", "image/pjpeg":
		return "image/jpeg"
	case "audio/mp3", "audio/x-mpeg":
		return "audio/mpeg"
	case "audio/x-mp4a", "audio/m4a":
		return "audio/mp4"
	case "audio/amr-nb":
		return "audio/amr"
	case "video/3gp":
		return "video/3gpp"
	case "application/ogg":
		return "audio/ogg"
	}

	return base
}

// MediaTypeOf is the type that a content type is sent as when the sender doesn't say: what WhatsApp plays inline,
// and a document otherwise.
func MediaTypeOf(mimetype string) string {
	base := Mimetype(mimetype)
	for _, kind := range []string{MediaImage, MediaVideo, MediaAudio, MediaSticker} {
		if IsAccepted(kind, base) {
			return kind
		}
	}

	return MediaDocument
}

// IsAccepted reports whether Wasla takes a content type as a type of attachment.
func IsAccepted(kind, mimetype string) bool {
	if kind == MediaDocument {
		return IsMediaType(kind) && Mimetype(mimetype) != ""
	}

	base := Mimetype(mimetype)
	for _, accepted := range acceptedMimetypes[kind] {
		if accepted == base {
			return true
		}
	}

	return false
}

// AcceptedMimetypes lists what a type takes, for the messages that refuse another.
func AcceptedMimetypes(kind string) string {
	if kind == MediaDocument {
		return "any content type"
	}

	return strings.Join(acceptedMimetypes[kind], ", ")
}

// OutgoingMedia is the attachment of a message for Wasla to queue: the file as base64 data, or a URL on a host that
// Wasla's allowlist names.
type OutgoingMedia struct {
	Type     string `json:"type"`
	Data     string `json:"data,omitempty"`
	URL      string `json:"url,omitempty"`
	Mimetype string `json:"mimetype"`
	FileName string `json:"file_name,omitempty"`
	Caption  string `json:"caption,omitempty"`
	PTT      bool   `json:"ptt,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
}
