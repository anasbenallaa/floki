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
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/whatsapp"
)

// Attachment is a validated file to upload to WhatsApp before queueing. Raw bytes are never stored in Postgres.
type Attachment struct {
	Type     string
	Mimetype string
	FileName string
	PTT      bool
	SHA256   string
	Size     int64
	Data     []byte
	URL      string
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

// MediaProblem is an attachment that Floki refuses, with the HTTP status and error code for the API.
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

var hexSHA256 = regexp.MustCompile("^[0-9a-fA-F]{64}$")

// NewAttachment validates an outbound attachment against WhatsApp's type, MIME and size rules.
func NewAttachment(limits whatsapp.Limits, in AttachmentInput) (*Attachment, *MediaProblem) {
	given := 0
	for _, has := range []bool{in.Base64 != "", in.Bytes != nil, in.URL != ""} {
		if has {
			given++
		}
	}

	mimetype := whatsapp.Mimetype(in.Mimetype)
	kind := cmp.Or(strings.ToLower(strings.TrimSpace(in.Type)), whatsapp.MediaTypeOf(mimetype))
	fileName := path.Base(strings.ReplaceAll(strings.TrimSpace(in.FileName), `\`, "/"))
	if fileName == "." || fileName == "/" {
		fileName = ""
	}

	switch {
	case !whatsapp.IsMediaType(kind):
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "type", "The type must be one of image, video, audio, document, sticker.")
	case given != 1:
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "media", "Send exactly one of a file, data (base64) or url.")
	case mimetype == "":
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "mimetype", "The mimetype is required, such as image/jpeg.")
	case !whatsapp.IsAccepted(kind, mimetype):
		return nil, problem(http.StatusUnsupportedMediaType, whatsapp.CodeUnsupportedType, "mimetype",
			"WhatsApp doesn't accept "+mimetype+" as "+article(kind)+"; use "+whatsapp.AcceptedMimetypes(kind)+".")
	case kind == whatsapp.MediaDocument && fileName == "":
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "file_name", "The file_name is required for a document.")
	case len(fileName) > 255:
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "file_name", "The file_name must not be longer than 255 characters.")
	case in.Caption != "" && kind != whatsapp.MediaImage && kind != whatsapp.MediaVideo && kind != whatsapp.MediaDocument:
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "caption", "Only an image, a video or a document can have a caption.")
	case len([]rune(in.Caption)) > 4096:
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "caption", "The caption must not be longer than 4096 characters.")
	case in.PTT && kind != whatsapp.MediaAudio:
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "ptt", "Only audio can be sent as a voice note (ptt).")
	case in.PTT && mimetype != "audio/ogg":
		return nil, problem(http.StatusUnsupportedMediaType, whatsapp.CodeUnsupportedType, "ptt", "A voice note (ptt) must be Ogg audio with the Opus codec (audio/ogg).")
	case in.SHA256 != "" && !hexSHA256.MatchString(in.SHA256):
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "sha256", "The sha256 must be the file's SHA-256, as 64 hex characters.")
	}

	attachment := &Attachment{
		Type: kind, Mimetype: mimetype, FileName: fileName, PTT: in.PTT, SHA256: strings.ToLower(in.SHA256),
	}
	limit := limits.For(kind)

	switch {
	case in.URL != "":
		address, err := url.Parse(in.URL)
		if err != nil || (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" || address.User != nil || len(in.URL) > 2048 {
			return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "url", "The url must be an http or https URL without credentials, up to 2048 characters.")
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
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "media", "The file is empty.")
	case attachment.Size > limit:
		return nil, tooLarge(kind, limit)
	}
	sum := sha256Hex(attachment.Data)
	if attachment.SHA256 != "" && attachment.SHA256 != sum {
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "sha256", "The file's SHA-256 is "+sum+", not the sha256 given.")
	}
	attachment.SHA256 = sum

	return attachment, nil
}

func tooLarge(kind string, limit int64) *MediaProblem {
	return problem(http.StatusRequestEntityTooLarge, whatsapp.CodeMediaTooLarge, "media", "The file is larger than the "+byteSize(limit)+" limit for "+article(kind)+".")
}

func article(kind string) string {
	if kind == whatsapp.MediaImage || kind == whatsapp.MediaAudio {
		return "an " + kind
	}

	return "a " + kind
}

func decodeBase64(data, kind string, limit int64) ([]byte, *MediaProblem) {
	if strings.HasPrefix(data, "data:") {
		if i := strings.Index(data, ","); i > 0 && strings.HasSuffix(data[:i], ";base64") {
			data = data[i+1:]
		}
	}
	data = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			return -1
		}
		return r
	}, data)
	if data == "" {
		return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "data", "The data field is empty.")
	}
	if int64(base64.StdEncoding.DecodedLen(len(data))) > limit+3 {
		return nil, tooLarge(kind, limit)
	}

	for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if decoded, err := encoding.DecodeString(data); err == nil {
			return decoded, nil
		}
	}

	return nil, problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "data", "The data field isn't valid base64.")
}

func (a *Attachment) record() models.MessageMedia {
	return models.MessageMedia{
		Mimetype: a.Mimetype, Size: a.Size, FileName: a.FileName, SHA256: a.SHA256, PTT: a.PTT,
	}
}

// uploadAttachment prepares the file (fetching URL if needed) and uploads it to WhatsApp before the message is queued.
func uploadAttachment(ctx context.Context, number *models.WhatsappNumber, a *Attachment, caption string) (whatsapp.OutgoingMedia, models.MessageMedia, error) {
	engine := services.From(ctx).WhatsApp
	limit := engine.Limits.For(a.Type)

	data := a.Data
	if a.URL != "" {
		var err error
		data, err = whatsapp.FetchMediaURL(ctx, a.URL, limit)
		if err != nil {
			return whatsapp.OutgoingMedia{}, a.record(), problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "url", err.Error())
		}
	}

	prepared, err := whatsapp.PrepareMedia(a.Type, data, a.Mimetype, a.SHA256, a.PTT, engine.Limits)
	if err != nil {
		return whatsapp.OutgoingMedia{}, a.record(), problem(http.StatusUnprocessableEntity, whatsapp.CodeInvalidMedia, "media", err.Error())
	}

	uploaded, err := engine.Gateway.Upload(ctx, number.SessionID, a.Type, prepared.Data)
	if err != nil {
		return whatsapp.OutgoingMedia{}, a.record(), err
	}

	out := whatsapp.OutgoingMedia{
		Type: a.Type, MimeType: prepared.MimeType, FileName: a.FileName, Caption: caption, PTT: a.PTT,
		Width: prepared.Width, Height: prepared.Height, Animated: prepared.Animated, Thumbnail: prepared.Thumbnail,
		Upload: uploaded,
	}
	record := models.MessageMedia{
		Mimetype: prepared.MimeType, Size: int64(len(prepared.Data)), FileName: a.FileName, SHA256: prepared.SHA256, PTT: a.PTT,
	}

	return out, record, nil
}

func mediaOf(m whatsapp.Media) models.MessageMedia {
	return models.MessageMedia{
		Mimetype: m.MimeType, Size: int64(m.Size), Seconds: int(m.Seconds), FileName: m.FileName,
		SHA256: m.SHA256, PTT: m.PTT, Downloadable: m.Downloadable,
	}
}

func keepDownload(ctx context.Context, number *models.WhatsappNumber, m whatsapp.MessageData) error {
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
	if media.Downloadable {
		return nil
	}
	media.Downloadable = true
	media.SHA256 = cmp.Or(media.SHA256, m.Media.SHA256)

	return model.Update(ctx, &kept, db.Values{"media": db.NewJSON(media)})
}

// RememberInboundMedia stores WhatsApp download keys for inbound attachments in whatsapp_inbound_media and marks them downloadable.
func RememberInboundMedia(ctx context.Context, sessionID, chat string, messages []*whatsapp.MessageData) error {
	var rows []db.Values
	var stored []*whatsapp.MessageData
	now := date.Now(ctx).UTC()
	for _, msg := range messages {
		if msg == nil || msg.Media == nil || msg.Media.Ref == nil || msg.ID == "" {
			continue
		}
		ref := msg.Media.Ref
		messageChat := cmp.Or(msg.Chat, chat)
		var at any
		if !msg.Timestamp.IsZero() {
			at = msg.Timestamp.UTC()
		}
		rows = append(rows, db.Values{
			"session_id":      sessionID,
			"message_id":      msg.ID,
			"chat":            messageChat,
			"type":            ref.Type,
			"mimetype":        nullable(ref.MimeType),
			"file_name":       nullable(msg.Media.FileName),
			"size":            int64(ref.FileLength),
			"direct_path":     ref.DirectPath,
			"media_key":       base64.StdEncoding.EncodeToString(ref.MediaKey),
			"file_sha256":     encodeKey(ref.FileSHA256),
			"file_enc_sha256": encodeKey(ref.FileEncSHA256),
			"message_at":      at,
			"created_at":      now,
			"updated_at":      now,
		})
		stored = append(stored, msg)
	}
	if len(rows) == 0 {
		return nil
	}

	unique := map[string]int{}
	deduped := rows[:0]
	for _, row := range rows {
		id := row["message_id"].(string)
		if i, ok := unique[id]; ok {
			deduped[i] = row
			continue
		}
		unique[id] = len(deduped)
		deduped = append(deduped, row)
	}

	if _, err := db.Table("whatsapp_inbound_media").Upsert(ctx, deduped, []string{"session_id", "message_id"}, []string{
		"chat", "type", "mimetype", "file_name", "size", "direct_path", "media_key", "file_sha256", "file_enc_sha256",
		"message_at", "updated_at",
	}); err != nil {
		return fmt.Errorf("store inbound media keys: %w", err)
	}

	for _, msg := range stored {
		msg.Media.Downloadable = true
	}

	return nil
}

// DownloadInboundMedia fetches and decrypts a received attachment from WhatsApp using its stored keys.
func DownloadInboundMedia(ctx context.Context, number *models.WhatsappNumber, message models.WhatsappMessage) ([]byte, string, string, error) {
	if message.MessageID == nil || *message.MessageID == "" {
		return nil, "", "", whatsapp.ErrMediaNotFound
	}

	row, err := model.Query[models.WhatsappInboundMedia]().
		WhereEq("session_id", number.SessionID).
		WhereEq("message_id", *message.MessageID).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, "", "", whatsapp.ErrMediaNotFound
	}
	if err != nil {
		return nil, "", "", err
	}

	key, err := base64.StdEncoding.DecodeString(row.MediaKey)
	if err != nil {
		return nil, "", "", fmt.Errorf("decode media key: %w", err)
	}
	ref := whatsapp.MediaRef{
		Type:          row.Type,
		MimeType:      deref(row.MimeType),
		DirectPath:    row.DirectPath,
		MediaKey:      key,
		FileSHA256:    decodeKey(row.FileSHA256),
		FileEncSHA256: decodeKey(row.FileEncSHA256),
		FileLength:    uint64(row.Size),
	}

	data, err := services.From(ctx).WhatsApp.Gateway.Download(ctx, number.SessionID, ref)
	if err != nil {
		return nil, "", "", err
	}

	contentType := cmp.Or(deref(row.MimeType), "application/octet-stream")
	fileName := deref(row.FileName)

	return data, contentType, fileName, nil
}

// PruneInboundMedia deletes stored inbound media keys older than 90 days.
func PruneInboundMedia(ctx context.Context) error {
	_, err := db.Table("whatsapp_inbound_media").
		WhereLt("created_at", date.Now(ctx).UTC().Add(-90*24*time.Hour)).
		Delete(ctx)

	return err
}

func encodeKey(b []byte) any {
	if len(b) == 0 {
		return nil
	}

	return base64.StdEncoding.EncodeToString(b)
}

func decodeKey(s *string) []byte {
	if s == nil {
		return nil
	}
	b, _ := base64.StdEncoding.DecodeString(*s)

	return b
}

var (
	ErrUnknownChat     = errors.New("the number has no such chat")
	ErrUnknownMessages = errors.New("some of the messages aren't in this chat")
)

const UnreadBatch = 100

// MarkRead tells WhatsApp that the owner read messages in a chat, per sender in groups, and updates read_at/unread_count.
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

	if err := services.From(ctx).WhatsApp.Gateway.MarkRead(ctx, number.SessionID, chat.ChatJID, sender, ids); err != nil {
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

// IsWhatsAppError reports whether an error came from the embedded WhatsApp engine or media validation.
func IsWhatsAppError(err error) bool {
	if errors.Is(err, whatsapp.ErrNotFound) ||
		errors.Is(err, whatsapp.ErrNotLinked) ||
		errors.Is(err, whatsapp.ErrNotConnected) ||
		errors.Is(err, whatsapp.ErrInvalidPhone) ||
		errors.Is(err, whatsapp.ErrMediaNotFound) ||
		errors.Is(err, whatsapp.ErrMediaExpired) ||
		errors.Is(err, whatsapp.ErrEngineNotStarted) {
		return true
	}
	if _, ok := errors.AsType[*MediaProblem](err); ok {
		return true
	}
	if _, ok := errors.AsType[*whatsapp.UploadError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*whatsapp.DownloadError](err); ok {
		return true
	}
	_, ok := errors.AsType[*whatsapp.ReadError](err)

	return ok
}

// Classify maps an embedded WhatsApp engine error into the API's HTTP status, machine-readable code, and user message.
func Classify(err error) (status int, code, message string) {
	if bad, ok := errors.AsType[*MediaProblem](err); ok {
		return bad.Status, bad.Code, bad.Message
	}
	switch {
	case errors.Is(err, whatsapp.ErrNotLinked):
		return http.StatusConflict, whatsapp.CodeNotLinked, "This number isn't linked to WhatsApp. Scan its QR code again."
	case errors.Is(err, whatsapp.ErrNotConnected), errors.Is(err, whatsapp.ErrNotFound):
		return http.StatusConflict, whatsapp.CodeNotConnected, "This number is linked but offline right now. Try again once it's connected."
	case errors.Is(err, whatsapp.ErrMediaNotFound):
		return http.StatusNotFound, whatsapp.CodeMediaNotFound, "Floki has no downloadable file for this message."
	case errors.Is(err, whatsapp.ErrMediaExpired):
		return http.StatusGone, whatsapp.CodeMediaExpired, "WhatsApp's servers no longer have this file."
	case errors.Is(err, whatsapp.ErrEngineNotStarted):
		return http.StatusServiceUnavailable, whatsapp.CodeGatewayUnavailable, "Floki's WhatsApp engine isn't up yet. Try again in a moment."
	case errors.Is(err, whatsapp.ErrInvalidPhone):
		return http.StatusUnprocessableEntity, "invalid_request", err.Error()
	}
	if up, ok := errors.AsType[*whatsapp.UploadError](err); ok {
		return http.StatusBadGateway, whatsapp.CodeUploadFailed, up.Error()
	}
	if dl, ok := errors.AsType[*whatsapp.DownloadError](err); ok {
		return http.StatusBadGateway, whatsapp.CodeDownloadFailed, dl.Error()
	}
	if rd, ok := errors.AsType[*whatsapp.ReadError](err); ok {
		return http.StatusBadGateway, whatsapp.CodeReadFailed, rd.Error()
	}

	return http.StatusBadGateway, "whatsapp_error", err.Error()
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
