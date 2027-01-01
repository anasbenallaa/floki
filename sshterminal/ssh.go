package sshterminal

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/ssh"
)

const (
	DefaultDialTimeout        = 15 * time.Second
	DefaultIdleTimeout        = 15 * time.Minute
	DefaultMaxSessionDuration = 2 * time.Hour
	DefaultKeepaliveInterval  = 30 * time.Second
)

// Config controls SSH terminal timeouts and limits.
type Config struct {
	DialTimeout        time.Duration
	IdleTimeout        time.Duration
	MaxSessionDuration time.Duration
	KeepaliveInterval  time.Duration
}

func (c Config) withDefaults() Config {
	if c.DialTimeout <= 0 {
		c.DialTimeout = DefaultDialTimeout
	}
	if c.IdleTimeout <= 0 {
		c.IdleTimeout = DefaultIdleTimeout
	}
	if c.MaxSessionDuration <= 0 {
		c.MaxSessionDuration = DefaultMaxSessionDuration
	}
	if c.KeepaliveInterval <= 0 {
		c.KeepaliveInterval = DefaultKeepaliveInterval
	}
	return c
}

// HostKeyInfo describes a server's SSH host public key.
type HostKeyInfo struct {
	Fingerprint string
	Algorithm   string
}

// HostKeyMismatchError is returned when a server's host key no longer matches its pinned fingerprint.
type HostKeyMismatchError struct {
	Expected  string
	Actual    string
	Algorithm string
}

func (e *HostKeyMismatchError) Error() string {
	return fmt.Sprintf("SSH host key mismatch: expected %s, got %s (%s)", e.Expected, e.Actual, e.Algorithm)
}

// Credentials holds the decrypted SSH credentials in memory only for establishing the session.
type Credentials struct {
	Host              string
	Port              int
	Username          string
	AuthType          string // "password" or "private_key"
	Password          string
	PrivateKey        string
	Passphrase        string
	PinnedFingerprint string
}

// AuthMethods builds golang.org/x/crypto/ssh authentication methods from Credentials.
func AuthMethods(creds Credentials) ([]ssh.AuthMethod, error) {
	switch creds.AuthType {
	case "password":
		if creds.Password == "" {
			return nil, errors.New("no password saved for this server")
		}
		pw := creds.Password
		return []ssh.AuthMethod{
			ssh.Password(pw),
			ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = pw
				}
				return answers, nil
			}),
		}, nil
	case "private_key":
		if strings.TrimSpace(creds.PrivateKey) == "" {
			return nil, errors.New("no private key saved for this server")
		}
		var (
			signer ssh.Signer
			err    error
		)
		if creds.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(creds.PrivateKey), []byte(creds.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(creds.PrivateKey))
		}
		if err != nil {
			return nil, errors.New("could not parse private key (check the key format and passphrase)")
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	default:
		return nil, errors.New("unsupported authentication method")
	}
}

// Dial connects to the remote SSH server with TOFU host key pinning.
// If creds.PinnedFingerprint is empty, onPin is called with the presented host key before returning.
// If creds.PinnedFingerprint is set and does not match, Dial returns *HostKeyMismatchError.
func Dial(ctx context.Context, creds Credentials, cfg Config, onPin func(HostKeyInfo) error) (*ssh.Client, HostKeyInfo, bool, error) {
	cfg = cfg.withDefaults()

	authMethods, err := AuthMethods(creds)
	if err != nil {
		return nil, HostKeyInfo{}, false, err
	}

	var (
		seenInfo HostKeyInfo
		newlyPin bool
	)

	hostKeyCallback := func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		actual := ssh.FingerprintSHA256(key)
		algo := key.Type()
		seenInfo = HostKeyInfo{Fingerprint: actual, Algorithm: algo}

		if creds.PinnedFingerprint == "" {
			newlyPin = true
			if onPin != nil {
				if err := onPin(seenInfo); err != nil {
					return fmt.Errorf("failed to pin host key: %w", err)
				}
			}
			return nil
		}

		if subtle.ConstantTimeCompare([]byte(creds.PinnedFingerprint), []byte(actual)) != 1 {
			return &HostKeyMismatchError{
				Expected:  creds.PinnedFingerprint,
				Actual:    actual,
				Algorithm: algo,
			}
		}
		return nil
	}

	clientCfg := &ssh.ClientConfig{
		User:            creds.Username,
		Auth:            authMethods,
		HostKeyCallback: hostKeyCallback,
		Timeout:         cfg.DialTimeout,
	}

	addr := net.JoinHostPort(creds.Host, strconv.Itoa(creds.Port))
	dialer := net.Dialer{Timeout: cfg.DialTimeout}
	rawConn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, HostKeyInfo{}, false, fmt.Errorf("could not reach %s: %w", addr, err)
	}

	sshConn, chans, reqs, err := ssh.NewClientConn(rawConn, addr, clientCfg)
	if err != nil {
		_ = rawConn.Close()
		return nil, HostKeyInfo{}, false, err
	}

	return ssh.NewClient(sshConn, chans, reqs), seenInfo, newlyPin, nil
}

// ControlMessage is sent as a JSON text frame between browser and server.
type ControlMessage struct {
	Type        string `json:"type"`
	Cols        int    `json:"cols,omitempty"`
	Rows        int    `json:"rows,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	Algorithm   string `json:"algorithm,omitempty"`
	Expected    string `json:"expected,omitempty"`
	Actual      string `json:"actual,omitempty"`
	Message     string `json:"message,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

func clampDimensions(cols, rows int) (int, int) {
	if cols < 20 {
		cols = 80
	} else if cols > 500 {
		cols = 500
	}
	if rows < 5 {
		rows = 24
	} else if rows > 200 {
		rows = 200
	}
	return cols, rows
}

// WriteControl sends a JSON control message to the WebSocket client.
func WriteControl(ctx context.Context, ws *websocket.Conn, mu *sync.Mutex, msg ControlMessage) error {
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return ws.Write(writeCtx, websocket.MessageText, payload)
}

// Bridge runs an interactive PTY shell over an established SSH client and WebSocket connection.
func Bridge(ctx context.Context, ws *websocket.Conn, client *ssh.Client, cols, rows int, cfg Config, hostInfo HostKeyInfo, newlyPinned bool) error {
	cfg = cfg.withDefaults()
	cols, rows = clampDimensions(cols, rows)

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to open SSH session: %w", err)
	}
	defer session.Close()

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := session.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		return fmt.Errorf("failed to request PTY: %w", err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to open stdin: %w", err)
	}
	stdout, err := session.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to open stdout: %w", err)
	}
	stderr, err := session.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to open stderr: %w", err)
	}

	if err := session.Shell(); err != nil {
		return fmt.Errorf("failed to start remote shell: %w", err)
	}

	sessCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var writeMu sync.Mutex

	if newlyPinned {
		_ = WriteControl(sessCtx, ws, &writeMu, ControlMessage{
			Type:        "host_key_pinned",
			Fingerprint: hostInfo.Fingerprint,
			Algorithm:   hostInfo.Algorithm,
			Message:     "First connection: host key fingerprint pinned.",
		})
	}
	_ = WriteControl(sessCtx, ws, &writeMu, ControlMessage{
		Type:        "ready",
		Fingerprint: hostInfo.Fingerprint,
		Algorithm:   hostInfo.Algorithm,
	})

	// Activity signal resets the idle timer on user input.
	activity := make(chan struct{}, 1)
	touchActivity := func() {
		select {
		case activity <- struct{}{}:
		default:
		}
	}

	var closeReasonMu sync.Mutex
	closeReason := "Session closed"
	setCloseReason := func(r string) {
		closeReasonMu.Lock()
		if closeReason == "Session closed" {
			closeReason = r
		}
		closeReasonMu.Unlock()
	}

	// Idle & max-duration watchdog + SSH keepalive.
	go func() {
		idleTimer := time.NewTimer(cfg.IdleTimeout)
		defer idleTimer.Stop()
		maxTimer := time.NewTimer(cfg.MaxSessionDuration)
		defer maxTimer.Stop()
		keepalive := time.NewTicker(cfg.KeepaliveInterval)
		defer keepalive.Stop()

		for {
			select {
			case <-sessCtx.Done():
				return
			case <-activity:
				if !idleTimer.Stop() {
					select {
					case <-idleTimer.C:
					default:
					}
				}
				idleTimer.Reset(cfg.IdleTimeout)
			case <-idleTimer.C:
				setCloseReason("Session closed due to inactivity")
				_ = WriteControl(context.Background(), ws, &writeMu, ControlMessage{
					Type:   "closed",
					Reason: "Session closed due to inactivity",
				})
				cancel()
				_ = session.Close()
				return
			case <-maxTimer.C:
				setCloseReason("Maximum session duration reached")
				_ = WriteControl(context.Background(), ws, &writeMu, ControlMessage{
					Type:   "closed",
					Reason: "Maximum session duration reached",
				})
				cancel()
				_ = session.Close()
				return
			case <-keepalive.C:
				_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()

	// Forward PTY output (stdout + stderr) to WebSocket as binary frames.
	var outWG sync.WaitGroup
	forwardOutput := func(r io.Reader) {
		defer outWG.Done()
		buf := make([]byte, 16*1024)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				writeMu.Lock()
				writeCtx, wCancel := context.WithTimeout(sessCtx, 10*time.Second)
				wErr := ws.Write(writeCtx, websocket.MessageBinary, buf[:n])
				wCancel()
				writeMu.Unlock()
				if wErr != nil {
					cancel()
					return
				}
			}
			if err != nil {
				return
			}
		}
	}
	outWG.Add(2)
	go forwardOutput(stdout)
	go forwardOutput(stderr)

	// Read WebSocket frames (binary -> stdin, text -> control JSON).
	go func() {
		defer func() {
			_ = stdin.Close()
			cancel()
		}()
		for {
			msgType, data, err := ws.Read(sessCtx)
			if err != nil {
				return
			}
			switch msgType {
			case websocket.MessageBinary:
				if len(data) > 0 {
					touchActivity()
					if _, err := stdin.Write(data); err != nil {
						return
					}
				}
			case websocket.MessageText:
				var ctrl ControlMessage
				if err := json.Unmarshal(data, &ctrl); err != nil {
					continue
				}
				switch ctrl.Type {
				case "resize":
					c, r := clampDimensions(ctrl.Cols, ctrl.Rows)
					_ = session.WindowChange(r, c)
				case "ping":
					_ = WriteControl(sessCtx, ws, &writeMu, ControlMessage{Type: "pong"})
				}
			}
		}
	}()

	// Wait for remote shell to exit or context cancellation.
	waitCh := make(chan error, 1)
	go func() {
		waitCh <- session.Wait()
	}()

	var waitErr error
	select {
	case waitErr = <-waitCh:
		setCloseReason("Remote shell exited")
		outWG.Wait()
		_ = WriteControl(context.Background(), ws, &writeMu, ControlMessage{
			Type:   "closed",
			Reason: "Remote shell exited",
		})
	case <-sessCtx.Done():
		_ = session.Close()
		outWG.Wait()
	}

	_ = ws.Close(websocket.StatusNormalClosure, closeReason)
	return waitErr
}
