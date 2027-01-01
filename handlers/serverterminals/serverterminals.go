package serverterminals

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/vaultunlocks"
	"app/models"
	"app/services"
	"app/sshterminal"
)

type terminalServer struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	Host               string     `json:"host"`
	Port               int64      `json:"port"`
	Username           string     `json:"username"`
	AuthType           string     `json:"auth_type"`
	HostKeyFingerprint *string    `json:"host_key_fingerprint"`
	HostKeyAlgorithm   *string    `json:"host_key_algorithm"`
	HostKeyPinnedAt    *time.Time `json:"host_key_pinned_at"`
}

func Show(r *web.Request) *web.Response {
	server, err := model.Related[models.Server](models.CurrentUser(r), "servers").FromRoute(r, "server")
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: server.Name + " — Terminal"})

	if !vaultunlocks.IsUnlockedWithin(r, vaultunlocks.TerminalUnlockDuration) {
		return vaultunlocks.Locked(r, server.Name)
	}

	return inertia.Render("vault/ServerTerminal", inertia.Props{
		"server": terminalServer{
			ID:                 server.ID,
			Name:               server.Name,
			Host:               server.Host,
			Port:               server.Port,
			Username:           server.Username,
			AuthType:           server.AuthType,
			HostKeyFingerprint: server.HostKeyFingerprint,
			HostKeyAlgorithm:   server.HostKeyAlgorithm,
			HostKeyPinnedAt:    server.HostKeyPinnedAt,
		},
	})
}

func Connect(r *web.Request) *web.Response {
	svc := services.From(r)

	if !sshterminal.CheckOrigin(r.Request, svc.AppURL) {
		return web.JSON(map[string]string{"message": "Invalid origin."}).WithStatus(http.StatusForbidden)
	}

	if !vaultunlocks.IsUnlockedWithin(r, vaultunlocks.TerminalUnlockDuration) {
		return web.JSON(map[string]string{"message": "Re-authentication required."}).WithStatus(http.StatusLocked)
	}

	user := models.CurrentUser(r)
	server, err := model.Related[models.Server](user, "servers").FromRoute(r, "server")
	if err != nil {
		return web.Fail(err)
	}

	ticket := r.Request.URL.Query().Get("ticket")
	if !svc.SSHTickets.Consume(ticket, user.ID, server.ID, r.Session().ID()) {
		return web.JSON(map[string]string{"message": "Invalid or expired terminal ticket."}).WithStatus(http.StatusForbidden)
	}

	cols, _ := strconv.Atoi(r.Request.URL.Query().Get("cols"))
	rows, _ := strconv.Atoi(r.Request.URL.Query().Get("rows"))

	// Detach a DB context so audit log updates still succeed after client disconnect.
	dbCtx := context.WithoutCancel(r)
	remoteIP := clientIP(r.Request)
	startedAt := date.Now(r)

	return web.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, hr *http.Request) {
		ws, err := websocket.Accept(w, hr, &websocket.AcceptOptions{
			// Origin was strictly verified by sshterminal.CheckOrigin before upgrading.
			InsecureSkipVerify: true,
		})
		if err != nil {
			return
		}
		defer ws.CloseNow()

		var writeMu sync.Mutex

		audit := models.ServerSession{
			ServerID:  server.ID,
			UserID:    user.ID,
			RemoteIP:  remoteIP,
			Status:    "connecting",
			StartedAt: startedAt,
		}
		_ = model.Create(dbCtx, &audit)

		finishAudit := func(status string, reason string) {
			endedAt := time.Now().UTC()
			dur := int64(endedAt.Sub(startedAt).Seconds())
			if dur < 0 {
				dur = 0
			}
			audit.Status = status
			audit.EndedAt = &endedAt
			audit.DurationSeconds = &dur
			if reason != "" {
				r := reason
				if len(r) > 250 {
					r = r[:250]
				}
				audit.FailureReason = &r
			}
			_ = model.Save(dbCtx, &audit)
		}

		creds := buildCredentials(server)

		onPin := func(info sshterminal.HostKeyInfo) error {
			now := time.Now().UTC()
			fp := info.Fingerprint
			algo := info.Algorithm
			server.HostKeyFingerprint = &fp
			server.HostKeyAlgorithm = &algo
			server.HostKeyPinnedAt = &now
			return model.Save(dbCtx, &server)
		}

		sshClient, hostInfo, newlyPinned, err := sshterminal.Dial(hr.Context(), creds, svc.SSHConfig, onPin)
		if err != nil {
			var mismatch *sshterminal.HostKeyMismatchError
			if errors.As(err, &mismatch) {
				_ = sshterminal.WriteControl(hr.Context(), ws, &writeMu, sshterminal.ControlMessage{
					Type:      "host_key_mismatch",
					Expected:  mismatch.Expected,
					Actual:    mismatch.Actual,
					Algorithm: mismatch.Algorithm,
					Message:   "The server's SSH host key does not match the pinned fingerprint. Connection refused.",
				})
				finishAudit("host_key_mismatch", "Host key mismatch")
				_ = ws.Close(websocket.StatusPolicyViolation, "Host key mismatch")
				return
			}

			safeErr := sanitizeSSHError(err)
			_ = sshterminal.WriteControl(hr.Context(), ws, &writeMu, sshterminal.ControlMessage{
				Type:    "error",
				Message: safeErr,
			})
			finishAudit("failed", safeErr)
			_ = ws.Close(websocket.StatusInternalError, "SSH connection failed")
			return
		}
		defer sshClient.Close()

		connectedAt := time.Now().UTC()
		server.LastConnectedAt = &connectedAt
		_ = model.Save(dbCtx, &server)

		audit.Status = "connected"
		_ = model.Save(dbCtx, &audit)

		_ = sshterminal.Bridge(hr.Context(), ws, sshClient, cols, rows, svc.SSHConfig, hostInfo, newlyPinned)
		finishAudit("closed", "")
	}))(r)
}

func buildCredentials(server models.Server) sshterminal.Credentials {
	creds := sshterminal.Credentials{
		Host:     server.Host,
		Port:     int(server.Port),
		Username: server.Username,
		AuthType: server.AuthType,
	}
	if server.Password != nil {
		creds.Password = server.Password.Value
	}
	if server.PrivateKey != nil {
		creds.PrivateKey = server.PrivateKey.Value
	}
	if server.Passphrase != nil {
		creds.Passphrase = server.Passphrase.Value
	}
	if server.HostKeyFingerprint != nil {
		creds.PinnedFingerprint = *server.HostKeyFingerprint
	}
	return creds
}

func sanitizeSSHError(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "unable to authenticate"):
		return "Authentication failed. Check the username and saved password or private key."
	case strings.Contains(msg, "connection refused"):
		return "Connection refused by the remote host. Check the IP/hostname and SSH port."
	case strings.Contains(msg, "i/o timeout") || strings.Contains(msg, "deadline exceeded"):
		return "Connection timed out while reaching the remote host."
	case strings.Contains(msg, "no such host"):
		return "Could not resolve the hostname."
	case strings.Contains(msg, "could not parse private key"):
		return "Could not parse the saved private key (check key format and passphrase)."
	default:
		return "Could not establish an SSH connection."
	}
}

func clientIP(r *http.Request) *string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			xff = strings.TrimSpace(xff[:i])
		}
		if xff != "" {
			return &xff
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return &host
	}
	if r.RemoteAddr != "" {
		ip := r.RemoteAddr
		return &ip
	}
	return nil
}
