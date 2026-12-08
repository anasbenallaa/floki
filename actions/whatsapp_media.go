package actions

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/wasla"
)

// Attachment is a file that Floki passes on to Wasla, which uploads it to WhatsApp. Floki keeps no copy of the file:
// Wasla answers only once the upload is done, so a failure comes back to the sender, who still has the file.
type Attachment struct {
	Type     string
	Mimetype string
	FileName string
	PTT      bool
	// SHA256 is the file's, as 64 hex characters. For a file that Floki doesn't have (a URL) it's the sender's, if any.
	SHA256 string
	Size   int64
	// Data is the file, or URL where Wasla fetches it from: exactly one is set.
	Data []byte
	URL  string
}

// AttachmentInput is what the sender of an attachment says about it. Exactly one of Base64, Bytes and URL has the file.
type AttachmentInput struct {
	Type     string
	Mimetype string
	FileName string
	Caption  string
	PTT      bool
	SHA256   string
	Base64   string
	Bytes    []byte
	URL      string
}

// MediaProblem is an attachment that Floki refuses, with the status and code that the API answers with, which are
// Wasla's own for the same refusals.
type MediaProblem struct {
	Status  int
	Code    string
	Field   string
	Message string
}

func (p *MediaProblem) Error() string { return p.Code + ": " + p.Message }

func problem(status int, code, field, message string) *MediaProblem {
	return &MediaProblem{Status: status, Code: code, Field: field, Message: message}
}

var hexSHA256 = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// NewAttachment checks an attachment the way Wasla will, so that a file it would refuse never crosses the network.
func NewAttachment(limits wasla.Limits, in AttachmentInput) (*Attachment, *MediaProblem) {
	given := 0
	for _, has := range []bool{in.Base64 != "", in.Bytes != nil, in.URL != ""} {
		if has {
			given++
		}
	}

	mimetype := wasla.Mimetype(in.Mimetype)
	kind := cmp.Or(strings.ToLower(strings.TrimSpace(in.Type)), wasla.MediaTypeOf(mimetype))
	fileName := path.Base(strings.ReplaceAll(strings.TrimSpace(in.FileName), `\`, "/"))
	if fileName == "." || fileName == "/" {
		fileName = ""
	}

	switch {
	case !wasla.IsMediaType(kind):
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "type", "The type must be one of image, video, audio, document, sticker.")
	case given != 1:
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "media", "Send exactly one of a file, data (base64) or url.")
	case mimetype == "":
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "mimetype", "The mimetype is required, such as image/jpeg.")
	case !wasla.IsAccepted(kind, mimetype):
		return nil, problem(http.StatusUnsupportedMediaType, wasla.CodeUnsupportedType, "mimetype",
			"WhatsApp doesn't accept "+mimetype+" as "+article(kind)+"; use "+wasla.AcceptedMimetypes(kind)+".")
	case kind == wasla.MediaDocument && fileName == "":
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "file_name", "The file_name is required for a document.")
	case len(fileName) > 255:
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "file_name", "The file_name must not be longer than 255 characters.")
	case in.Caption != "" && kind != wasla.MediaImage && kind != wasla.MediaVideo && kind != wasla.MediaDocument:
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "caption", "Only an image, a video or a document can have a caption.")
	case len([]rune(in.Caption)) > 4096:
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "caption", "The caption must not be longer than 4096 characters.")
	case in.PTT && kind != wasla.MediaAudio:
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "ptt", "Only audio can be sent as a voice note (ptt).")
	case in.PTT && mimetype != "audio/ogg":
		return nil, problem(http.StatusUnsupportedMediaType, wasla.CodeUnsupportedType, "ptt", "A voice note (ptt) must be Ogg audio with the Opus codec (audio/ogg).")
	case in.SHA256 != "" && !hexSHA256.MatchString(in.SHA256):
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "sha256", "The sha256 must be the file's SHA-256, as 64 hex characters.")
	}

	attachment := &Attachment{
		Type: kind, Mimetype: mimetype, FileName: fileName, PTT: in.PTT, SHA256: strings.ToLower(in.SHA256),
	}
	limit := limits.For(kind)

	switch {
	case in.URL != "":
		address, err := url.Parse(in.URL)
		if err != nil || (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" || address.User != nil || len(in.URL) > 2048 {
			return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "url", "The url must be an http or https URL without credentials, up to 2048 characters.")
		}
		attachment.URL = in.URL
	case in.Base64 != "":
		data, bad := decodeBase64(in.Base64, kind, limit)
		if bad != nil {
			return nil, bad
		}
		attachment.Data = data
	default:
		attachment.Data = in.Bytes
	}

	if attachment.URL != "" {
		return attachment, nil
	}

	attachment.Size = int64(len(attachment.Data))
	switch {
	case attachment.Size == 0:
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "media", "The file is empty.")
	case attachment.Size > limit:
		return nil, tooLarge(kind, limit)
	}
	sum := sha256Hex(attachment.Data)
	if attachment.SHA256 != "" && attachment.SHA256 != sum {
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "sha256", "The file's SHA-256 is "+sum+", not the sha256 given.")
	}
	attachment.SHA256 = sum

	return attachment, nil
}

func tooLarge(kind string, limit int64) *MediaProblem {
	return problem(http.StatusRequestEntityTooLarge, wasla.CodeMediaTooLarge, "media", "The file is larger than the "+byteSize(limit)+" limit for "+article(kind)+".")
}

func article(kind string) string {
	if kind == wasla.MediaImage || kind == wasla.MediaAudio {
		return "an " + kind
	}

	return "a " + kind
}

// decodeBase64 reads file data in base64, in either alphabet, with or without padding or a "data:...;base64," prefix.
func decodeBase64(data, kind string, limit int64) ([]byte, *MediaProblem) {
	if strings.HasPrefix(data, "data:") {
		if i := strings.Index(data, ","); i > 0 && strings.HasSuffix(data[:i], ";base64") {
			data = data[i+1:]
		}
	}
	data = strings.TrimRight(strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}

		return r
	}, data), "=")
	if int64(base64.RawStdEncoding.DecodedLen(len(data))) > limit {
		return nil, problem(http.StatusRequestEntityTooLarge, wasla.CodeMediaTooLarge, "data", "The file is larger than the "+byteSize(limit)+" limit for "+article(kind)+".")
	}

	encoding := base64.RawStdEncoding
	if strings.ContainsAny(data, "-_") {
		encoding = base64.RawURLEncoding
	}
	decoded, err := encoding.DecodeString(data)
	if err != nil {
		return nil, problem(http.StatusUnprocessableEntity, wasla.CodeInvalidMedia, "data", "The data must be the file's content, base64 encoded.")
	}

	return decoded, nil
}

// record is what the message keeps about the file.
func (a *Attachment) record() models.MessageMedia {
	return models.MessageMedia{Mimetype: a.Mimetype, Size: a.Size, FileName: a.FileName, SHA256: a.SHA256, PTT: a.PTT}
}

// request is the attachment for Wasla, with the caption that goes with it.
func (a *Attachment) request(caption string) *wasla.OutgoingMedia {
	media := &wasla.OutgoingMedia{
		Type: a.Type, Mimetype: a.Mimetype, FileName: a.FileName, Caption: caption, PTT: a.PTT, SHA256: a.SHA256, URL: a.URL,
	}
	if a.Data != nil {
		media.Data = base64.StdEncoding.EncodeToString(a.Data)
	}

	return media
}

// mergeSentMedia completes what the message keeps about its file with what Wasla says it sent: the real size and
// checksum of a file that Floki only had a URL of, and the type that Wasla settled on.
func mergeSentMedia(kept models.MessageMedia, sent wasla.Sent) models.MessageMedia {
	if sent.Media != nil {
		kept.Mimetype = cmp.Or(sent.Media.Mimetype, kept.Mimetype)
		kept.SHA256 = cmp.Or(sent.Media.SHA256, kept.SHA256)
		kept.FileName = cmp.Or(sent.Media.FileName, kept.FileName)
		if sent.Media.Size > 0 {
			kept.Size = sent.Media.Size
		}
	}
	kept.Mimetype = cmp.Or(sent.Mimetype, kept.Mimetype)
	kept.SHA256 = cmp.Or(sent.SHA256, kept.SHA256)
	if sent.Size > 0 {
		kept.Size = sent.Size
	}

	return kept
}

// mediaOf is what a message that came in says about its file.
func mediaOf(m wasla.Media) models.MessageMedia {
	return models.MessageMedia{
		Mimetype: m.Mimetype, Size: m.Size, Seconds: m.Seconds, FileName: m.FileName, SHA256: m.SHA256, PTT: m.PTT,
		Downloadable: m.Downloadable, DownloadPath: m.DownloadPath,
	}
}

// keepDownload tells a message that Floki has already that its file can be downloaded, which a Wasla that stores the
// keys of what it receives says in each delivery of it, as in a history sync that repeats what came live before.
func keepDownload(ctx context.Context, number *models.WhatsappNumber, m wasla.Message) error {
	if m.Media == nil || !m.Media.Downloadable {
		return nil
	}

	kept, err := findTarget(ctx, number, m.ID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	media := models.MessageMedia{}
	if kept.Media != nil {
		media = kept.Media.V
	}
	if media.Downloadable && media.DownloadPath == m.Media.DownloadPath {
		return nil
	}
	media.Downloadable, media.DownloadPath = true, m.Media.DownloadPath
	media.SHA256 = cmp.Or(media.SHA256, m.Media.SHA256)

	return model.Update(ctx, &kept, db.Values{"media": db.NewJSON(media)})
}

// Problems that a request for Wasla's help can come back with.
var (
	ErrUnknownChat     = errors.New("the number has no such chat")
	ErrUnknownMessages = errors.New("some of the messages aren't in this chat")
)

// UnreadBatch is how many messages one call to Wasla marks read, which is the most it takes.
const UnreadBatch = 100

// MarkRead tells WhatsApp that the owner read messages that came into a chat: the ones given, or else every one that
// Floki hasn't marked yet. It marks them in Floki too, and keeps the chat's unread count in line, as Wasla sends no
// receipt for what it marks. It returns the WhatsApp IDs of the messages that it marked.
func MarkRead(ctx context.Context, number *models.WhatsappNumber, chatJID string, messageIDs []string) ([]string, error) {
	chat, err := model.Query[models.WhatsappChat]().
		WhereEq("whatsapp_number_id", number.ID).
		WhereEq("chat_jid", chatJID).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrUnknownChat
	}
	if err != nil {
		return nil, err
	}

	query := model.Query[models.WhatsappMessage]().
		WhereEq("whatsapp_number_id", number.ID).
		WhereEq("whatsapp_chat_id", chat.ID).
		WhereEq("direction", models.MessageIn).
		WhereNotNull("message_id")
	if len(messageIDs) > 0 {
		query = query.WhereIn("message_id", messageIDs)
	} else {
		query = query.WhereNull("read_at").OrderByDesc("sent_at").OrderByDesc("id").Limit(5 * UnreadBatch)
	}
	messages, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	if len(messageIDs) > 0 {
		found := map[string]bool{}
		for _, message := range messages {
			found[*message.MessageID] = true
		}
		for _, id := range messageIDs {
			if !found[id] {
				return nil, ErrUnknownMessages
			}
		}
	}

	// Wasla marks one sender's messages per call: in a person's chat they're all the person's...
	batches := map[string][]models.WhatsappMessage{}
	for _, message := range messages {
		if message.ReadAt != nil {
			continue
		}
		sender := ""
		if chat.IsGroup {
			sender = deref(message.SenderJID)
		}
		batches[sender] = append(batches[sender], message)
	}

	var marked []string
	for sender, group := range batches {
		if chat.IsGroup && sender == "" {
			continue
		}
		for len(group) > 0 {
			size := min(len(group), UnreadBatch)
			done, err := markBatch(ctx, number, chat, sender, group[:size])
			marked = append(marked, done...)
			if err != nil {
				return marked, err
			}
			group = group[size:]
		}
	}

	return marked, nil
}

func markBatch(ctx context.Context, number *models.WhatsappNumber, chat models.WhatsappChat, sender string, batch []models.WhatsappMessage) ([]string, error) {
	ids := make([]string, len(batch))
	rows := make([]int64, len(batch))
	for i, message := range batch {
		ids[i], rows[i] = *message.MessageID, message.ID
	}

	if err := services.From(ctx).Wasla.MarkRead(ctx, number.SessionID, chat.ChatJID, sender, ids); err != nil {
		return nil, err
	}

	if _, err := db.Table("whatsapp_messages").WhereIn("id", rows).Update(ctx, db.Values{"read_at": date.Now(ctx)}); err != nil {
		return ids, err
	}
	_, err := db.Table("whatsapp_chats").WhereEq("id", chat.ID).Update(ctx, db.Values{
		"unread_count": db.Raw("GREATEST(unread_count - ?, 0)", len(ids)),
	})

	return ids, err
}

// IsWaslaError reports whether an error is Wasla's refusal, or Wasla not answering, as opposed to a failure of Floki.
func IsWaslaError(err error) bool {
	if errors.Is(err, wasla.ErrNotConfigured) {
		return true
	}
	if _, ok := errors.AsType[*wasla.Unreachable](err); ok {
		return true
	}
	_, ok := errors.AsType[*wasla.Error](err)

	return ok
}

// Classify says how an error of Wasla is told to the caller of Floki's API: the HTTP status, a machine-readable code
// (Wasla's own, when it has one) and a message for people.
func Classify(err error) (status int, code, message string) {
	if errors.Is(err, wasla.ErrNotConfigured) {
		return http.StatusServiceUnavailable, "wasla_not_configured", "Floki isn't connected to Wasla: set WASLA_SECRET (and WASLA_URL)."
	}
	if unreachable, ok := errors.AsType[*wasla.Unreachable](err); ok {
		return http.StatusBadGateway, "wasla_unreachable", unreachable.Error()
	}
	declined, ok := errors.AsType[*wasla.Error](err)
	if !ok {
		return http.StatusBadGateway, "wasla_error", "Wasla isn't answering."
	}

	switch declined.Code {
	case wasla.CodeNotLinked:
		return http.StatusConflict, declined.Code, "This number isn't linked to WhatsApp. Scan its QR code again."
	case wasla.CodeNotConnected:
		return http.StatusConflict, declined.Code, "This number is linked but offline right now. Try again once it's connected."
	case wasla.CodeMediaTooLarge:
		return http.StatusRequestEntityTooLarge, declined.Code, declined.Message
	case wasla.CodeUnsupportedType:
		return http.StatusUnsupportedMediaType, declined.Code, declined.Message
	case wasla.CodeInvalidMedia:
		return http.StatusUnprocessableEntity, declined.Code, declined.Message
	case wasla.CodeMediaNotFound:
		return http.StatusNotFound, declined.Code, "Wasla has no downloadable file for this message."
	case wasla.CodeMediaExpired:
		return http.StatusGone, declined.Code, "WhatsApp's servers no longer have this file."
	case wasla.CodeUploadFailed, wasla.CodeDownloadFailed, wasla.CodeReadFailed:
		return http.StatusBadGateway, declined.Code, declined.Message
	case wasla.CodeGatewayUnavailable:
		return http.StatusServiceUnavailable, declined.Code, "Wasla's WhatsApp gateway isn't up yet. Try again in a moment."
	}

	switch declined.Status {
	case http.StatusConflict:
		return http.StatusConflict, wasla.CodeNotLinked, "This number isn't linked to WhatsApp. Scan its QR code again."
	case http.StatusUnprocessableEntity:
		return http.StatusUnprocessableEntity, "invalid_request", declined.Message
	case http.StatusUnauthorized:
		return http.StatusBadGateway, "wasla_unauthorized", "Wasla refused Floki's signature: WASLA_SECRET differs, or the clocks do."
	case http.StatusNotFound:
		return http.StatusBadGateway, "wasla_not_found", "Wasla doesn't know this number or this call: is it a Wasla that has media (its staging branch)?"
	case http.StatusServiceUnavailable:
		return http.StatusServiceUnavailable, wasla.CodeGatewayUnavailable, "Wasla's WhatsApp gateway isn't up yet. Try again in a moment."
	}

	return http.StatusBadGateway, "wasla_error", declined.Message
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:])
}

func byteSize(n int64) string {
	switch {
	case n >= 1<<20 && n%(1<<20) == 0:
		return fmt.Sprintf("%d MB", n>>20)
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n>>10)
	}

	return fmt.Sprintf("%d bytes", n)
}
