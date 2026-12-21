package whatsapp

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestRecipientJID(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"+212 600-123456", "212600123456@s.whatsapp.net", false},
		{"212600123456@s.whatsapp.net", "212600123456@s.whatsapp.net", false},
		{"120363012345@g.us", "120363012345@g.us", false},
		{"1234567890@lid", "1234567890@lid", false},
		{"0600123456", "", true},
		{"123", "", true},
		{"not-a-phone", "", true},
		{"123@broadcast", "", true},
	}

	for _, tc := range cases {
		got, err := RecipientJID(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("RecipientJID(%q) succeeded (%s), expected error", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("RecipientJID(%q) error: %v", tc.in, err)
			continue
		}
		if got.String() != tc.want {
			t.Errorf("RecipientJID(%q) = %q, want %q", tc.in, got.String(), tc.want)
		}
	}
}

func TestBuildMessage(t *testing.T) {
	plain, err := BuildMessage(Outgoing{To: "212600123456", Text: "Salam"})
	if err != nil || plain.GetConversation() != "Salam" {
		t.Fatalf("plain message = %+v, err = %v", plain, err)
	}

	quoted, err := BuildMessage(Outgoing{
		To:      "212600123456",
		Text:    "Reply",
		ReplyTo: &ReplyTo{ID: "MSG-1", Sender: "212600123456@s.whatsapp.net", Text: "Original"},
	})
	if err != nil {
		t.Fatalf("quoted message error: %v", err)
	}
	ext := quoted.GetExtendedTextMessage()
	if ext == nil || ext.GetText() != "Reply" || ext.GetContextInfo().GetStanzaID() != "MSG-1" {
		t.Fatalf("unexpected quoted message: %+v", quoted)
	}

	imgMsg, err := BuildMessage(Outgoing{
		To: "212600123456",
		Media: &OutgoingMedia{
			Type: MediaImage, MimeType: "image/jpeg", Caption: "Receipt",
			Width: 100, Height: 80, Thumbnail: []byte{1, 2, 3},
			Upload: Uploaded{URL: "https://mmg.whatsapp.net/x", DirectPath: "/v/x", MediaKey: []byte{4}, FileLength: 99},
		},
	})
	if err != nil || imgMsg.GetImageMessage().GetCaption() != "Receipt" || imgMsg.GetImageMessage().GetWidth() != 100 {
		t.Fatalf("unexpected image message: %+v, err=%v", imgMsg, err)
	}

	pttMsg, err := BuildMessage(Outgoing{
		To: "212600123456",
		Media: &OutgoingMedia{
			Type: MediaAudio, MimeType: "audio/ogg; codecs=opus", PTT: true,
			Upload: Uploaded{URL: "https://mmg.whatsapp.net/a", DirectPath: "/v/a", MediaKey: []byte{5}, FileLength: 42},
		},
	})
	if err != nil || !pttMsg.GetAudioMessage().GetPTT() {
		t.Fatalf("unexpected ptt message: %+v, err=%v", pttMsg, err)
	}
}

func TestPrepareMediaAndThumbnail(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 120, 60))
	for y := range 60 {
		for x := range 120 {
			img.Set(x, y, color.RGBA{R: 20, G: 120, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	sum := sha256.Sum256(data)
	hexSum := hex.EncodeToString(sum[:])

	prepared, err := PrepareMedia(MediaImage, data, "image/png", hexSum, false, DefaultLimits)
	if err != nil {
		t.Fatalf("PrepareMedia failed: %v", err)
	}
	if prepared.Width != 120 || prepared.Height != 60 || len(prepared.Thumbnail) == 0 {
		t.Fatalf("expected 120x60 thumbnail, got %dx%d len=%d", prepared.Width, prepared.Height, len(prepared.Thumbnail))
	}

	if _, err := PrepareMedia(MediaImage, data, "image/png", "0000000000000000000000000000000000000000000000000000000000000000", false, DefaultLimits); err == nil {
		t.Fatal("expected SHA-256 mismatch error")
	}
}

func TestLimitsFromEnv(t *testing.T) {
	env := map[string]string{"WA_MAX_IMAGE_BYTES": "1048576", "WA_MAX_STICKER_BYTES": "bad"}
	limits := LimitsFromEnv(func(k string) string { return env[k] })
	if limits.Image != 1048576 {
		t.Fatalf("expected overridden image limit, got %d", limits.Image)
	}
	if limits.Sticker != DefaultLimits.Sticker {
		t.Fatalf("expected default sticker limit on invalid value, got %d", limits.Sticker)
	}
}

func TestMessageFromExtractsMediaRefAndChanges(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	chat := types.NewJID("212600111222", types.DefaultUserServer)

	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chat, Sender: chat},
			ID:            "WA-IMG-1",
			Timestamp:     now,
			PushName:      "Karim",
		},
		Message: &waE2E.Message{
			ImageMessage: &waE2E.ImageMessage{
				Caption:    proto.String("Invoice"),
				Mimetype:   proto.String("image/jpeg"),
				DirectPath: proto.String("/v/t62.7118-24/abc"),
				MediaKey:   []byte{1, 2, 3, 4},
				FileLength: proto.Uint64(512),
			},
		},
	}

	data, ok := MessageFrom(evt)
	if !ok {
		t.Fatal("expected MessageFrom to accept image message")
	}
	if data.Kind != KindImage || data.Text != "Invoice" || data.Media == nil || data.Media.Ref == nil {
		t.Fatalf("unexpected extracted message: %+v", data)
	}
	if data.Media.Ref.DirectPath != "/v/t62.7118-24/abc" || data.Media.Ref.FileLength != 512 {
		t.Fatalf("unexpected media ref: %+v", data.Media.Ref)
	}

	// Broadcasts should be skipped.
	bcast := &events.Message{
		Info:    types.MessageInfo{MessageSource: types.MessageSource{Chat: types.NewJID("status", types.BroadcastServer)}},
		Message: &waE2E.Message{Conversation: proto.String("ignore")},
	}
	if _, ok := MessageFrom(bcast); ok {
		t.Fatal("expected status broadcast to be skipped")
	}
}
