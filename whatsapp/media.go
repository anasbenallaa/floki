package whatsapp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// Types of an attachment.
const (
	MediaImage    = "image"
	MediaVideo    = "video"
	MediaAudio    = "audio"
	MediaDocument = "document"
	MediaSticker  = "sticker"
)

var (
	// ErrMediaExpired means WhatsApp's media servers no longer have the file (403, 404 or 410).
	ErrMediaExpired = errors.New("whatsapp: the media expired on WhatsApp's servers")
	// ErrMediaNotFound means Floki has no stored download keys for the requested message.
	ErrMediaNotFound = errors.New("whatsapp: no downloadable media found for this message")
	// ErrUnknownMediaType is a media type other than image, video, audio, document or sticker.
	ErrUnknownMediaType = errors.New("whatsapp: unknown media type")
)

// UploadError wraps a failed upload to WhatsApp's media servers.
type UploadError struct{ Err error }

func (e *UploadError) Error() string { return "upload to WhatsApp failed: " + e.Err.Error() }
func (e *UploadError) Unwrap() error { return e.Err }

// DownloadError wraps a failed download from WhatsApp's media servers.
type DownloadError struct{ Err error }

func (e *DownloadError) Error() string { return "download from WhatsApp failed: " + e.Err.Error() }
func (e *DownloadError) Unwrap() error { return e.Err }

// ReadError wraps a failed MarkRead call to WhatsApp.
type ReadError struct{ Err error }

func (e *ReadError) Error() string { return "mark read failed: " + e.Err.Error() }
func (e *ReadError) Unwrap() error { return e.Err }

// Limits are the largest files accepted per media type, in bytes.
type Limits struct {
	Image, Video, Audio, Document, Sticker int64
}

// DefaultLimits are WhatsApp's standard attachment caps.
var DefaultLimits = Limits{Image: 16 << 20, Video: 64 << 20, Audio: 16 << 20, Document: 100 << 20, Sticker: 500 << 10}

// LimitsFromEnv reads optional WA_MAX_*_BYTES overrides.
func LimitsFromEnv(get func(name string) string) Limits {
	limits := DefaultLimits
	for name, into := range map[string]*int64{
		"WA_MAX_IMAGE_BYTES":    &limits.Image,
		"WA_MAX_VIDEO_BYTES":    &limits.Video,
		"WA_MAX_AUDIO_BYTES":    &limits.Audio,
		"WA_MAX_DOCUMENT_BYTES": &limits.Document,
		"WA_MAX_STICKER_BYTES":  &limits.Sticker,
	} {
		var n int64
		if _, err := fmt.Sscanf(strings.TrimSpace(get(name)), "%d", &n); err == nil && n > 0 {
			*into = n
		}
	}

	return limits
}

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

func (l Limits) Max() int64 {
	return max(l.Image, l.Video, l.Audio, l.Document, l.Sticker)
}

func (l Limits) RequestBytes() int64 {
	return int64(base64.StdEncoding.EncodedLen(int(l.Max()))) + 256<<10
}

func (l Limits) UploadBytes() int64 {
	return l.Max() + 256<<10
}

func IsMediaType(kind string) bool {
	return DefaultLimits.For(kind) > 0
}

var acceptedMimetypes = map[string][]string{
	MediaImage:   {"image/jpeg", "image/png"},
	MediaVideo:   {"video/mp4", "video/3gpp"},
	MediaAudio:   {"audio/ogg", "audio/mpeg", "audio/mp4", "audio/x-m4a", "audio/aac", "audio/amr"},
	MediaSticker: {"image/webp"},
}

// Mimetype strips parameters and normalizes common aliases.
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

func MediaTypeOf(mimetype string) string {
	base := Mimetype(mimetype)
	for _, kind := range []string{MediaImage, MediaVideo, MediaAudio, MediaSticker} {
		if IsAccepted(kind, base) {
			return kind
		}
	}

	return MediaDocument
}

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

func AcceptedMimetypes(kind string) string {
	if kind == MediaDocument {
		return "any content type"
	}

	return strings.Join(acceptedMimetypes[kind], ", ")
}

// Uploaded holds WhatsApp's encrypted upload response (no raw file bytes).
type Uploaded struct {
	URL              string `json:"url"`
	DirectPath       string `json:"direct_path"`
	MediaKey         []byte `json:"media_key"`
	FileSHA256       []byte `json:"file_sha256"`
	FileEncSHA256    []byte `json:"file_enc_sha256"`
	FileLength       uint64 `json:"file_length"`
	StreamingSidecar []byte `json:"streaming_sidecar,omitempty"`
}

// OutgoingMedia is an uploaded attachment and its protobuf metadata, stored in DB while queued.
type OutgoingMedia struct {
	Type      string   `json:"type"`
	MimeType  string   `json:"mimetype"`
	FileName  string   `json:"file_name,omitempty"`
	Caption   string   `json:"caption,omitempty"`
	PTT       bool     `json:"ptt,omitempty"`
	Seconds   uint32   `json:"seconds,omitempty"`
	Width     uint32   `json:"width,omitempty"`
	Height    uint32   `json:"height,omitempty"`
	Animated  bool     `json:"animated,omitempty"`
	Thumbnail []byte   `json:"thumbnail,omitempty"`
	Upload    Uploaded `json:"upload"`
}

// MediaRef holds the WhatsApp keys needed to download and decrypt a received attachment.
type MediaRef struct {
	Type          string `json:"type"`
	MimeType      string `json:"mimetype,omitempty"`
	DirectPath    string `json:"direct_path"`
	MediaKey      []byte `json:"media_key"`
	FileSHA256    []byte `json:"file_sha256"`
	FileEncSHA256 []byte `json:"file_enc_sha256"`
	FileLength    uint64 `json:"file_length"`
}

// MediaType maps an attachment type to whatsmeow's encryption key type.
func MediaType(kind string) (whatsmeow.MediaType, error) {
	switch kind {
	case MediaImage, MediaSticker:
		return whatsmeow.MediaImage, nil
	case MediaVideo:
		return whatsmeow.MediaVideo, nil
	case MediaAudio:
		return whatsmeow.MediaAudio, nil
	case MediaDocument:
		return whatsmeow.MediaDocument, nil
	}

	return "", ErrUnknownMediaType
}

// Upload encrypts and uploads media bytes to WhatsApp's servers over the session's live connection.
func (m *Manager) Upload(ctx context.Context, id, kind string, data []byte) (Uploaded, error) {
	sess, err := m.connected(id)
	if err != nil {
		return Uploaded{}, err
	}
	mediaType, err := MediaType(kind)
	if err != nil {
		return Uploaded{}, err
	}

	res, err := sess.client.Upload(ctx, data, mediaType)
	if err != nil {
		return Uploaded{}, &UploadError{Err: err}
	}

	return Uploaded{
		URL: res.URL, DirectPath: res.DirectPath, MediaKey: res.MediaKey, FileSHA256: res.FileSHA256,
		FileEncSHA256: res.FileEncSHA256, FileLength: res.FileLength, StreamingSidecar: res.StreamingSidecar,
	}, nil
}

// MarkRead sends read receipts for messages of a chat. In a group, sender is the participant who sent the messages.
func (m *Manager) MarkRead(ctx context.Context, id, chat, sender string, ids []string) error {
	sess, err := m.connected(id)
	if err != nil {
		return err
	}
	chatJID, err := RecipientJID(chat)
	if err != nil {
		return err
	}
	var senderJID types.JID
	if sender != "" {
		if senderJID, err = RecipientJID(sender); err != nil {
			return err
		}
	}

	if err := sess.client.MarkRead(ctx, ids, time.Now(), chatJID, senderJID); err != nil {
		return &ReadError{Err: err}
	}

	return nil
}

// Download fetches and decrypts a received attachment from WhatsApp's media servers.
func (m *Manager) Download(ctx context.Context, id string, ref MediaRef) ([]byte, error) {
	sess, err := m.connected(id)
	if err != nil {
		return nil, err
	}
	msg, err := ref.downloadable()
	if err != nil {
		return nil, err
	}

	data, err := sess.client.Download(ctx, msg)
	switch {
	case errors.Is(err, whatsmeow.ErrMediaDownloadFailedWith403),
		errors.Is(err, whatsmeow.ErrMediaDownloadFailedWith404),
		errors.Is(err, whatsmeow.ErrMediaDownloadFailedWith410):
		return nil, ErrMediaExpired
	case err != nil:
		return nil, &DownloadError{Err: err}
	}

	return data, nil
}

func (r MediaRef) downloadable() (whatsmeow.DownloadableMessage, error) {
	path, length, mime := proto.String(r.DirectPath), proto.Uint64(r.FileLength), proto.String(r.MimeType)
	switch r.Type {
	case MediaImage:
		return &waE2E.ImageMessage{DirectPath: path, MediaKey: r.MediaKey, FileSHA256: r.FileSHA256, FileEncSHA256: r.FileEncSHA256, FileLength: length, Mimetype: mime}, nil
	case MediaSticker:
		return &waE2E.StickerMessage{DirectPath: path, MediaKey: r.MediaKey, FileSHA256: r.FileSHA256, FileEncSHA256: r.FileEncSHA256, FileLength: length, Mimetype: mime}, nil
	case MediaVideo:
		return &waE2E.VideoMessage{DirectPath: path, MediaKey: r.MediaKey, FileSHA256: r.FileSHA256, FileEncSHA256: r.FileEncSHA256, FileLength: length, Mimetype: mime}, nil
	case MediaAudio:
		return &waE2E.AudioMessage{DirectPath: path, MediaKey: r.MediaKey, FileSHA256: r.FileSHA256, FileEncSHA256: r.FileEncSHA256, FileLength: length, Mimetype: mime}, nil
	case MediaDocument:
		return &waE2E.DocumentMessage{DirectPath: path, MediaKey: r.MediaKey, FileSHA256: r.FileSHA256, FileEncSHA256: r.FileEncSHA256, FileLength: length, Mimetype: mime}, nil
	}

	return nil, ErrUnknownMediaType
}

func (m *Manager) connected(id string) (*session, error) {
	m.mu.Lock()
	sess := m.sessions[id]
	m.mu.Unlock()

	if sess == nil {
		return nil, ErrNotConnected
	}
	if !sess.client.IsConnected() || !sess.client.IsLoggedIn() {
		return nil, ErrNotConnected
	}

	return sess, nil
}

func mediaMessage(media *OutgoingMedia, ctxInfo *waE2E.ContextInfo) (*waE2E.Message, error) {
	up := media.Upload
	u, path, length, mtype := proto.String(up.URL), proto.String(up.DirectPath), proto.Uint64(up.FileLength), proto.String(media.MimeType)
	stamp := proto.Int64(time.Now().Unix())
	optional := func(s string) *string {
		if s == "" {
			return nil
		}
		return proto.String(s)
	}
	dims := func(v uint32) *uint32 {
		if v == 0 {
			return nil
		}
		return proto.Uint32(v)
	}

	switch media.Type {
	case MediaImage:
		return &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			URL: u, DirectPath: path, MediaKey: up.MediaKey, FileSHA256: up.FileSHA256, FileEncSHA256: up.FileEncSHA256,
			FileLength: length, Mimetype: mtype, MediaKeyTimestamp: stamp, Caption: optional(media.Caption),
			JPEGThumbnail: media.Thumbnail, Width: dims(media.Width), Height: dims(media.Height), ContextInfo: ctxInfo,
		}}, nil
	case MediaVideo:
		return &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			URL: u, DirectPath: path, MediaKey: up.MediaKey, FileSHA256: up.FileSHA256, FileEncSHA256: up.FileEncSHA256,
			FileLength: length, Mimetype: mtype, MediaKeyTimestamp: stamp, Caption: optional(media.Caption),
			Seconds: dims(media.Seconds), Width: dims(media.Width), Height: dims(media.Height),
			StreamingSidecar: up.StreamingSidecar, ContextInfo: ctxInfo,
		}}, nil
	case MediaAudio:
		return &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
			URL: u, DirectPath: path, MediaKey: up.MediaKey, FileSHA256: up.FileSHA256, FileEncSHA256: up.FileEncSHA256,
			FileLength: length, Mimetype: mtype, MediaKeyTimestamp: stamp, PTT: proto.Bool(media.PTT),
			Seconds: dims(media.Seconds), StreamingSidecar: up.StreamingSidecar, ContextInfo: ctxInfo,
		}}, nil
	case MediaDocument:
		return &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
			URL: u, DirectPath: path, MediaKey: up.MediaKey, FileSHA256: up.FileSHA256, FileEncSHA256: up.FileEncSHA256,
			FileLength: length, Mimetype: mtype, MediaKeyTimestamp: stamp, FileName: optional(media.FileName),
			Title: optional(media.FileName), Caption: optional(media.Caption), ContextInfo: ctxInfo,
		}}, nil
	case MediaSticker:
		return &waE2E.Message{StickerMessage: &waE2E.StickerMessage{
			URL: u, DirectPath: path, MediaKey: up.MediaKey, FileSHA256: up.FileSHA256, FileEncSHA256: up.FileEncSHA256,
			FileLength: length, Mimetype: mtype, MediaKeyTimestamp: stamp, IsAnimated: proto.Bool(media.Animated),
			Width: dims(media.Width), Height: dims(media.Height), ContextInfo: ctxInfo,
		}}, nil
	}

	return nil, ErrUnknownMediaType
}

// PreparedMedia is a validated attachment ready for upload to WhatsApp.
type PreparedMedia struct {
	Data      []byte
	MimeType  string
	SHA256    string
	Width     uint32
	Height    uint32
	Animated  bool
	Thumbnail []byte
}

// PrepareMedia sniffs MIME, checks SHA-256, generates JPEG/PNG thumbnails or reads WebP sticker dimensions.
func PrepareMedia(kind string, data []byte, declaredMime, expectedSHA256 string, ptt bool, limits Limits) (PreparedMedia, error) {
	if len(data) == 0 {
		return PreparedMedia{}, errors.New("media file is empty")
	}
	if limit := limits.For(kind); limit > 0 && int64(len(data)) > limit {
		return PreparedMedia{}, fmt.Errorf("media exceeds limit of %d bytes", limit)
	}

	sum := sha256.Sum256(data)
	hexSum := hex.EncodeToString(sum[:])
	if expectedSHA256 != "" && !strings.EqualFold(expectedSHA256, hexSum) {
		return PreparedMedia{}, fmt.Errorf("file SHA-256 is %s, not %s", hexSum, expectedSHA256)
	}

	mimeType := Mimetype(declaredMime)
	if detected := Mimetype(mimetype.Detect(data).String()); detected != "" && (mimeType == "" || mimeType == "application/octet-stream") {
		mimeType = detected
	}
	if ptt && mimeType == "audio/ogg" {
		mimeType = "audio/ogg; codecs=opus"
	}

	out := PreparedMedia{Data: data, MimeType: mimeType, SHA256: hexSum}
	switch kind {
	case MediaImage:
		out.Thumbnail, out.Width, out.Height = Thumbnail(data)
	case MediaSticker:
		out.Width, out.Height, out.Animated = WebPSize(data)
	}

	return out, nil
}

// Thumbnail decodes a JPEG or PNG photo and returns a small JPEG preview (max 72px) and original dimensions.
func Thumbnail(data []byte) ([]byte, uint32, uint32) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > 50_000_000 {
		return nil, 0, 0
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, uint32(cfg.Width), uint32(cfg.Height)
	}

	out := new(bytes.Buffer)
	if err := jpeg.Encode(out, shrinkImage(src, 72), &jpeg.Options{Quality: 60}); err != nil {
		return nil, uint32(cfg.Width), uint32(cfg.Height)
	}

	return out.Bytes(), uint32(cfg.Width), uint32(cfg.Height)
}

func shrinkImage(src image.Image, size int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	tw, th := w, h
	if w >= h && w > size {
		tw, th = size, max(1, h*size/w)
	} else if h > w && h > size {
		tw, th = max(1, w*size/h), size
	}

	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	for y := range th {
		y0, y1 := b.Min.Y+y*h/th, b.Min.Y+max((y+1)*h/th, y*h/th+1)
		for x := range tw {
			x0, x1 := b.Min.X+x*w/tw, b.Min.X+max((x+1)*w/tw, x*w/tw+1)
			var r, g, bl, a, n uint64
			sx, sy := max(1, (x1-x0)/8), max(1, (y1-y0)/8)
			for yy := y0; yy < y1; yy += sy {
				for xx := x0; xx < x1; xx += sx {
					cr, cg, cb, ca := src.At(xx, yy).RGBA()
					r, g, bl, a, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca), n+1
				}
			}
			white := 0xffff - a/n
			i := dst.PixOffset(x, y)
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = uint8((r/n+white)>>8), uint8((g/n+white)>>8), uint8((bl/n+white)>>8), 0xff
		}
	}

	return dst
}

// WebPSize reads the canvas size and animated flag from a WebP header.
func WebPSize(data []byte) (width, height uint32, animated bool) {
	if len(data) < 30 || !bytes.HasPrefix(data, []byte("RIFF")) || !bytes.Equal(data[8:12], []byte("WEBP")) {
		return 0, 0, false
	}
	switch string(data[12:16]) {
	case "VP8X":
		animated = data[20]&0x02 != 0
		width = 1 + (uint32(data[24]) | uint32(data[25])<<8 | uint32(data[26])<<16)
		height = 1 + (uint32(data[27]) | uint32(data[28])<<8 | uint32(data[29])<<16)
	case "VP8 ":
		width = (uint32(data[26]) | uint32(data[27])<<8) & 0x3fff
		height = (uint32(data[28]) | uint32(data[29])<<8) & 0x3fff
	case "VP8L":
		if data[20] != 0x2f {
			return 0, 0, false
		}
		bits := uint32(data[21]) | uint32(data[22])<<8 | uint32(data[23])<<16 | uint32(data[24])<<24
		width = 1 + bits&0x3fff
		height = 1 + (bits>>14)&0x3fff
	}

	return width, height, animated
}

// FetchMediaURL downloads a media attachment from an http(s) URL, refusing redirects and private/loopback IPs.
func FetchMediaURL(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("media.url must be a valid http or https URL")
	}

	host := u.Hostname()
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("could not resolve host %s", host)
	}
	var allowedIP net.IP
	for _, ip := range ips {
		if ip.IP.IsLoopback() || ip.IP.IsPrivate() || ip.IP.IsLinkLocalUnicast() || ip.IP.IsLinkLocalMulticast() || ip.IP.IsUnspecified() {
			return nil, errors.New("media.url cannot point to a private or loopback address")
		}
		if allowedIP == nil {
			allowedIP = ip.IP
		}
	}

	port := u.Port()
	if port == "" {
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	target := net.JoinHostPort(allowedIP.String(), port)
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	errNoRedirect := errors.New("redirects are not allowed")

	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			Proxy: nil,
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, target)
			},
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			DisableKeepAlives:     true,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return errNoRedirect },
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Floki/1")

	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("media.url answered %d", res.StatusCode)
	}
	if res.ContentLength > limit {
		return nil, fmt.Errorf("media file exceeds %d byte limit", limit)
	}

	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("media file exceeds %d byte limit", limit)
	}

	return data, nil
}
