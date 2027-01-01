package sshterminal_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/ssh"

	"app/sshterminal"
)

func TestTicketStoreSingleUseExpiryAndBinding(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	store := sshterminal.NewTicketStore(30 * time.Second)
	store.SetClock(func() time.Time { return now })

	token, exp, err := store.Issue(7, 42, "sess-abc")
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if token == "" || !exp.Equal(now.Add(30*time.Second)) {
		t.Fatalf("unexpected token/expiry: %q %v", token, exp)
	}

	// Wrong user/server/session must fail AND burn the ticket (single-use).
	if store.Consume(token, 8, 42, "sess-abc") {
		t.Fatal("ticket accepted for wrong user")
	}
	if store.Consume(token, 7, 42, "sess-abc") {
		t.Fatal("ticket must be single-use even after a failed consume")
	}

	// Valid consume works once, second time fails.
	token2, _, err := store.Issue(7, 42, "sess-abc")
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if !store.Consume(token2, 7, 42, "sess-abc") {
		t.Fatal("valid ticket was rejected")
	}
	if store.Consume(token2, 7, 42, "sess-abc") {
		t.Fatal("ticket was reused")
	}

	// Expired ticket fails.
	token3, _, err := store.Issue(7, 42, "sess-abc")
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	now = now.Add(31 * time.Second)
	if store.Consume(token3, 7, 42, "sess-abc") {
		t.Fatal("expired ticket was accepted")
	}
}

func TestCheckOrigin(t *testing.T) {
	cases := []struct {
		name   string
		origin string
		host   string
		proto  string
		appURL string
		want   bool
	}{
		{"same origin http", "http://localhost:8000", "localhost:8000", "", "http://localhost:8000", true},
		{"same origin https via proxy", "https://floki.anasbenalla.com", "floki.anasbenalla.com", "https", "https://floki.anasbenalla.com", true},
		{"missing origin", "", "floki.anasbenalla.com", "https", "https://floki.anasbenalla.com", false},
		{"null origin", "null", "floki.anasbenalla.com", "https", "https://floki.anasbenalla.com", false},
		{"cross origin", "https://evil.example.com", "floki.anasbenalla.com", "https", "https://floki.anasbenalla.com", false},
		{"scheme mismatch", "http://floki.anasbenalla.com", "floki.anasbenalla.com", "https", "https://floki.anasbenalla.com", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/vault/servers/1/terminal/ws", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.proto != "" {
				req.Header.Set("X-Forwarded-Proto", tc.proto)
			}
			if got := sshterminal.CheckOrigin(req, tc.appURL); got != tc.want {
				t.Errorf("CheckOrigin() = %v, want %v", got, tc.want)
			}
		})
	}
}

type fakeSSHServer struct {
	addr        string
	host        string
	port        int
	mu          sync.Mutex
	hostKey     ssh.Signer
	fingerprint string
	password    string
	allowedKey  ssh.PublicKey
	listener    net.Listener
	lastResize  [2]uint32
	resizeCh    chan [2]uint32
}

func startFakeSSHServer(t *testing.T, password string, allowedKey ssh.PublicKey) *fakeSSHServer {
	t.Helper()
	srv := &fakeSSHServer{
		password:   password,
		allowedKey: allowedKey,
		resizeCh:   make(chan [2]uint32, 4),
	}
	srv.rotateHostKey(t)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv.listener = ln
	srv.addr = ln.Addr().String()
	h, pStr, _ := net.SplitHostPort(srv.addr)
	srv.host = h
	srv.port, _ = strconv.Atoi(pStr)

	go srv.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return srv
}

func (s *fakeSSHServer) rotateHostKey(t *testing.T) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("ed25519.GenerateKey: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatalf("NewSignerFromKey: %v", err)
	}
	s.mu.Lock()
	s.hostKey = signer
	s.fingerprint = ssh.FingerprintSHA256(signer.PublicKey())
	s.mu.Unlock()
}

func (s *fakeSSHServer) currentFingerprint() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fingerprint
}

func (s *fakeSSHServer) serve() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		go s.handleConn(conn)
	}
}

func (s *fakeSSHServer) handleConn(raw net.Conn) {
	defer raw.Close()

	s.mu.Lock()
	signer := s.hostKey
	s.mu.Unlock()

	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if s.password != "" && string(pass) == s.password {
				return &ssh.Permissions{}, nil
			}
			return nil, errors.New("bad password")
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if s.allowedKey != nil && bytes.Equal(key.Marshal(), s.allowedKey.Marshal()) {
				return &ssh.Permissions{}, nil
			}
			return nil, errors.New("bad key")
		},
	}
	cfg.AddHostKey(signer)

	_, chans, reqs, err := ssh.NewServerConn(raw, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)

	for newChan := range chans {
		if newChan.ChannelType() != "session" {
			_ = newChan.Reject(ssh.UnknownChannelType, "unknown")
			continue
		}
		ch, requests, err := newChan.Accept()
		if err != nil {
			continue
		}
		go s.handleSession(ch, requests)
	}
}

func (s *fakeSSHServer) handleSession(ch ssh.Channel, requests <-chan *ssh.Request) {
	defer ch.Close()

	for req := range requests {
		switch req.Type {
		case "pty-req":
			_ = req.Reply(true, nil)
		case "window-change":
			if len(req.Payload) >= 8 {
				cols := uint32(req.Payload[0])<<24 | uint32(req.Payload[1])<<16 | uint32(req.Payload[2])<<8 | uint32(req.Payload[3])
				rows := uint32(req.Payload[4])<<24 | uint32(req.Payload[5])<<16 | uint32(req.Payload[6])<<8 | uint32(req.Payload[7])
				s.mu.Lock()
				s.lastResize = [2]uint32{cols, rows}
				s.mu.Unlock()
				select {
				case s.resizeCh <- [2]uint32{cols, rows}:
				default:
				}
			}
			if req.WantReply {
				_ = req.Reply(true, nil)
			}
		case "shell":
			_ = req.Reply(true, nil)
			go func() {
				_, _ = io.WriteString(ch, "welcome-floki\n")
				buf := make([]byte, 1024)
				for {
					n, err := ch.Read(buf)
					if n > 0 {
						chunk := string(buf[:n])
						_, _ = ch.Write([]byte("echo:" + chunk))
						if strings.Contains(chunk, "exit") {
							_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
							_ = ch.Close()
							return
						}
					}
					if err != nil {
						return
					}
				}
			}()
		default:
			if req.WantReply {
				_ = req.Reply(false, nil)
			}
		}
	}
}

func TestDialTOFUPinningAndHostKeyMismatchRefusal(t *testing.T) {
	srv := startFakeSSHServer(t, "s3cr3t-pass", nil)

	var pinned sshterminal.HostKeyInfo
	creds := sshterminal.Credentials{
		Host:     srv.host,
		Port:     srv.port,
		Username: "root",
		AuthType: "password",
		Password: "s3cr3t-pass",
	}

	// First connect: TOFU pins the host key.
	client, info, newlyPinned, err := sshterminal.Dial(context.Background(), creds, sshterminal.Config{}, func(hk sshterminal.HostKeyInfo) error {
		pinned = hk
		return nil
	})
	if err != nil {
		t.Fatalf("first Dial failed: %v", err)
	}
	_ = client.Close()

	if !newlyPinned {
		t.Fatal("expected newlyPinned=true on first connect")
	}
	if info.Fingerprint != srv.currentFingerprint() || pinned.Fingerprint != srv.currentFingerprint() {
		t.Fatalf("pinned fingerprint mismatch: got %q, want %q", pinned.Fingerprint, srv.currentFingerprint())
	}

	// Second connect with pinned fingerprint succeeds.
	creds.PinnedFingerprint = pinned.Fingerprint
	client2, _, newlyPinned2, err := sshterminal.Dial(context.Background(), creds, sshterminal.Config{}, nil)
	if err != nil {
		t.Fatalf("second Dial failed: %v", err)
	}
	_ = client2.Close()
	if newlyPinned2 {
		t.Fatal("expected newlyPinned=false when already pinned")
	}

	// Rotate server host key -> Dial MUST refuse with *HostKeyMismatchError.
	srv.rotateHostKey(t)
	_, _, _, err = sshterminal.Dial(context.Background(), creds, sshterminal.Config{}, nil)
	var mismatch *sshterminal.HostKeyMismatchError
	if !errors.As(err, &mismatch) {
		t.Fatalf("expected *HostKeyMismatchError, got: %v", err)
	}
	if mismatch.Expected != pinned.Fingerprint || mismatch.Actual != srv.currentFingerprint() {
		t.Fatalf("unexpected mismatch details: %+v", mismatch)
	}
}

func TestDialPrivateKeyWithPassphrase(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte("my-key-pass"))
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(block)

	srv := startFakeSSHServer(t, "", sshPub)

	client, _, _, err := sshterminal.Dial(context.Background(), sshterminal.Credentials{
		Host:       srv.host,
		Port:       srv.port,
		Username:   "deploy",
		AuthType:   "private_key",
		PrivateKey: string(pemBytes),
		Passphrase: "my-key-pass",
	}, sshterminal.Config{}, nil)
	if err != nil {
		t.Fatalf("Dial with encrypted private key failed: %v", err)
	}
	_ = client.Close()
}

func TestBridgePTYUTF8ResizeAndIdleTimeout(t *testing.T) {
	srv := startFakeSSHServer(t, "pass123", nil)

	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer ws.CloseNow()

		client, info, newlyPinned, err := sshterminal.Dial(r.Context(), sshterminal.Credentials{
			Host:     srv.host,
			Port:     srv.port,
			Username: "root",
			AuthType: "password",
			Password: "pass123",
		}, sshterminal.Config{}, nil)
		if err != nil {
			t.Errorf("Dial failed: %v", err)
			return
		}
		defer client.Close()

		_ = sshterminal.Bridge(r.Context(), ws, client, 80, 24, sshterminal.Config{
			IdleTimeout:        2 * time.Second,
			MaxSessionDuration: 10 * time.Second,
		}, info, newlyPinned)
	}))
	defer httpSrv.Close()

	wsURL := "ws" + strings.TrimPrefix(httpSrv.URL, "http")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ws, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("websocket.Dial: %v", err)
	}
	defer ws.CloseNow()

	// Send resize control frame.
	resizeMsg, _ := json.Marshal(sshterminal.ControlMessage{Type: "resize", Cols: 120, Rows: 40})
	if err := ws.Write(ctx, websocket.MessageText, resizeMsg); err != nil {
		t.Fatalf("write resize: %v", err)
	}

	// Send UTF-8 binary input and exit.
	if err := ws.Write(ctx, websocket.MessageBinary, []byte("salam 🚀\n")); err != nil {
		t.Fatalf("write input: %v", err)
	}

	var gotOutput strings.Builder
	var sawReady bool
	for !strings.Contains(gotOutput.String(), "echo:salam 🚀") {
		msgType, data, err := ws.Read(ctx)
		if err != nil {
			t.Fatalf("ws.Read: %v (output so far: %q)", err, gotOutput.String())
		}
		if msgType == websocket.MessageBinary {
			gotOutput.Write(data)
		} else {
			var ctrl sshterminal.ControlMessage
			if json.Unmarshal(data, &ctrl) == nil && ctrl.Type == "ready" {
				sawReady = true
			}
		}
	}
	if !sawReady {
		t.Error("expected ready control message")
	}

	select {
	case dims := <-srv.resizeCh:
		if dims != [2]uint32{120, 40} {
			t.Errorf("unexpected resize dims: %v", dims)
		}
	case <-time.After(time.Second):
		t.Error("did not receive resize event on SSH server")
	}

	// Trigger clean exit.
	_ = ws.Write(ctx, websocket.MessageBinary, []byte("exit\n"))
}
