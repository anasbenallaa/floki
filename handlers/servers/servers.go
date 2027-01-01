package servers

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/vaultunlocks"
	"app/models"
)

type CreateServer struct {
	Name       string  `json:"name"`
	Tag        *string `json:"tag"`
	Host       string  `json:"host"`
	Port       int64   `json:"port"`
	Username   string  `json:"username"`
	AuthType   string  `json:"auth_type"`
	Password   *string `json:"password"`
	PrivateKey *string `json:"private_key"`
	Passphrase *string `json:"passphrase"`
	Notes      *string `json:"notes"`
}

func (f *CreateServer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Tag, rule.Max(255)),
		rule.Field(&f.Host, rule.Required, rule.Max(255), validHostRule),
		rule.Field(&f.Port, rule.Required, rule.Min(1), rule.Max(65535)),
		rule.Field(&f.Username, rule.Required, rule.Max(255), validUsernameRule),
		rule.Field(&f.AuthType, rule.Required, rule.In("password", "private_key")).Label("authentication method"),
		rule.Field(&f.Password, rule.Max(4096)),
		rule.Field(&f.PrivateKey, rule.Max(32768)),
		rule.Field(&f.Passphrase, rule.Max(4096)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

type UpdateServer struct {
	Name            string  `json:"name"`
	Tag             *string `json:"tag"`
	Host            string  `json:"host"`
	Port            int64   `json:"port"`
	Username        string  `json:"username"`
	AuthType        string  `json:"auth_type"`
	Password        *string `json:"password"`
	PrivateKey      *string `json:"private_key"`
	Passphrase      *string `json:"passphrase"`
	ClearPassphrase bool    `json:"clear_passphrase"`
	Notes           *string `json:"notes"`
}

func (f *UpdateServer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Tag, rule.Max(255)),
		rule.Field(&f.Host, rule.Required, rule.Max(255), validHostRule),
		rule.Field(&f.Port, rule.Required, rule.Min(1), rule.Max(65535)),
		rule.Field(&f.Username, rule.Required, rule.Max(255), validUsernameRule),
		rule.Field(&f.AuthType, rule.Required, rule.In("password", "private_key")).Label("authentication method"),
		rule.Field(&f.Password, rule.Max(4096)),
		rule.Field(&f.PrivateKey, rule.Max(32768)),
		rule.Field(&f.Passphrase, rule.Max(4096)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

var validHostRule = rule.Func(func(ctx context.Context, field validation.Field) error {
	val, ok := field.Value.(string)
	if !ok {
		return field.Fail("Enter a valid IP address or hostname.")
	}
	val = strings.TrimSpace(val)
	if val == "" || strings.ContainsAny(val, " \t\r\n/\\@") {
		return field.Fail("Enter a valid IP address or hostname.")
	}
	return nil
})

var validUsernameRule = rule.Func(func(ctx context.Context, field validation.Field) error {
	val, ok := field.Value.(string)
	if !ok {
		return field.Fail("Enter a valid SSH username.")
	}
	val = strings.TrimSpace(val)
	if val == "" || strings.ContainsAny(val, " \t\r\n") {
		return field.Fail("Enter a valid SSH username.")
	}
	return nil
})

// listedServer never contains any secret columns.
type listedServer struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	Tag                *string    `json:"tag"`
	Host               string     `json:"host"`
	Port               int64      `json:"port"`
	Username           string     `json:"username"`
	AuthType           string     `json:"auth_type"`
	HostKeyFingerprint *string    `json:"host_key_fingerprint"`
	LastConnectedAt    *time.Time `json:"last_connected_at"`
}

// openedServer exposes only non-secret metadata and boolean flags indicating whether secrets are saved.
// Passwords, private keys, and passphrases are write-only and NEVER returned.
type openedServer struct {
	ID                 int64                  `json:"id"`
	Name               string                 `json:"name"`
	Tag                *string                `json:"tag"`
	Host               string                 `json:"host"`
	Port               int64                  `json:"port"`
	Username           string                 `json:"username"`
	AuthType           string                 `json:"auth_type"`
	HasPassword        bool                   `json:"has_password"`
	HasPrivateKey      bool                   `json:"has_private_key"`
	HasPassphrase      bool                   `json:"has_passphrase"`
	HostKeyFingerprint *string                `json:"host_key_fingerprint"`
	HostKeyAlgorithm   *string                `json:"host_key_algorithm"`
	HostKeyPinnedAt    *time.Time             `json:"host_key_pinned_at"`
	LastConnectedAt    *time.Time             `json:"last_connected_at"`
	Notes              *string                `json:"notes"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
	Sessions           []models.ServerSession `json:"sessions"`
}

func Index(r *web.Request) *web.Response {
	servers, err := model.Related[models.Server](models.CurrentUser(r), "servers").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "tag", "host", "port", "username", "auth_type", "host_key_fingerprint", "last_connected_at").
		Get[listedServer](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Servers"})

	return inertia.Render("vault/Servers", inertia.Props{"servers": servers})
}

func Show(r *web.Request) *web.Response {
	server, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: server.Name})

	if !vaultunlocks.IsUnlocked(r) {
		return vaultunlocks.Locked(r, server.Name)
	}

	sessions, err := model.Query[models.ServerSession]().
		Where("server_id", "=", server.ID).
		Where("user_id", "=", models.CurrentUser(r).ID).
		OrderByDesc("started_at").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tags, err := distinctTags(r)
	if err != nil {
		return web.Fail(err)
	}

	opened := openedServer{
		ID:                 server.ID,
		Name:               server.Name,
		Tag:                server.Tag,
		Host:               server.Host,
		Port:               server.Port,
		Username:           server.Username,
		AuthType:           server.AuthType,
		HasPassword:        server.Password != nil && server.Password.Value != "",
		HasPrivateKey:      server.PrivateKey != nil && server.PrivateKey.Value != "",
		HasPassphrase:      server.Passphrase != nil && server.Passphrase.Value != "",
		HostKeyFingerprint: server.HostKeyFingerprint,
		HostKeyAlgorithm:   server.HostKeyAlgorithm,
		HostKeyPinnedAt:    server.HostKeyPinnedAt,
		LastConnectedAt:    server.LastConnectedAt,
		CreatedAt:          server.CreatedAt,
		UpdatedAt:          server.UpdatedAt,
		Sessions:           sessions,
	}
	if server.Notes != nil {
		opened.Notes = &server.Notes.Value
	}

	return inertia.Render("vault/Server", inertia.Props{
		"server":           opened,
		"tags":             tags,
		"terminalUnlocked": vaultunlocks.IsUnlockedWithin(r, vaultunlocks.TerminalUnlockDuration),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateServer]()
	if err != nil {
		return web.Fail(err)
	}

	if form.AuthType == "password" && (form.Password == nil || *form.Password == "") {
		return web.Fail(&web.InputError{Fields: validation.Errors{{Field: "password", Messages: []string{"The password field is required."}}}})
	}
	if form.AuthType == "private_key" && (form.PrivateKey == nil || strings.TrimSpace(*form.PrivateKey) == "") {
		return web.Fail(&web.InputError{Fields: validation.Errors{{Field: "private_key", Messages: []string{"The private key field is required."}}}})
	}

	server := models.Server{
		Name:     strings.TrimSpace(form.Name),
		Tag:      trimPtr(form.Tag),
		Host:     strings.TrimSpace(form.Host),
		Port:     form.Port,
		Username: strings.TrimSpace(form.Username),
		AuthType: form.AuthType,
	}

	if form.Password != nil && *form.Password != "" {
		server.Password = new(crypt.NewEncrypted(*form.Password))
	}
	if form.PrivateKey != nil && strings.TrimSpace(*form.PrivateKey) != "" {
		server.PrivateKey = new(crypt.NewEncrypted(*form.PrivateKey))
	}
	if form.Passphrase != nil && *form.Passphrase != "" {
		server.Passphrase = new(crypt.NewEncrypted(*form.Passphrase))
	}
	if form.Notes != nil && *form.Notes != "" {
		server.Notes = new(crypt.NewEncrypted(*form.Notes))
	}

	if err := model.CreateRelated(r, models.CurrentUser(r), &server, "servers"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Server saved")

	return web.RedirectRoute("servers.index")
}

func Update(r *web.Request) *web.Response {
	server, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, server)
	}

	form, err := r.Validate[UpdateServer]()
	if err != nil {
		return web.Fail(err)
	}

	hasPassword := server.Password != nil && server.Password.Value != ""
	hasKey := server.PrivateKey != nil && server.PrivateKey.Value != ""

	newPassword := form.Password != nil && *form.Password != ""
	newKey := form.PrivateKey != nil && strings.TrimSpace(*form.PrivateKey) != ""

	if form.AuthType == "password" && !hasPassword && !newPassword {
		return web.Fail(&web.InputError{Fields: validation.Errors{{Field: "password", Messages: []string{"Enter a password for password authentication."}}}})
	}
	if form.AuthType == "private_key" && !hasKey && !newKey {
		return web.Fail(&web.InputError{Fields: validation.Errors{{Field: "private_key", Messages: []string{"Paste a private key for key authentication."}}}})
	}

	host := strings.TrimSpace(form.Host)
	if host != server.Host || form.Port != server.Port {
		server.HostKeyFingerprint = nil
		server.HostKeyAlgorithm = nil
		server.HostKeyPinnedAt = nil
	}

	server.Name = strings.TrimSpace(form.Name)
	server.Tag = trimPtr(form.Tag)
	server.Host = host
	server.Port = form.Port
	server.Username = strings.TrimSpace(form.Username)
	server.AuthType = form.AuthType

	if newPassword {
		server.Password = new(crypt.NewEncrypted(*form.Password))
	}
	if newKey {
		server.PrivateKey = new(crypt.NewEncrypted(*form.PrivateKey))
	}
	if form.ClearPassphrase {
		server.Passphrase = nil
	} else if form.Passphrase != nil && *form.Passphrase != "" {
		server.Passphrase = new(crypt.NewEncrypted(*form.Passphrase))
	}

	server.Notes = nil
	if form.Notes != nil && *form.Notes != "" {
		server.Notes = new(crypt.NewEncrypted(*form.Notes))
	}

	if err := model.Save(r, &server); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Server saved")

	return web.RedirectRoute("servers.show", "server", server.ID)
}

func Destroy(r *web.Request) *web.Response {
	server, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if !vaultunlocks.IsUnlocked(r) {
		return stayLocked(r, server)
	}

	if err := model.Delete(r, &server); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Server deleted")

	return web.RedirectRoute("servers.index")
}

func stayLocked(r *web.Request, server models.Server) *web.Response {
	inertia.Flash(r, "toast", "Unlock the vault to change this server.")

	return web.RedirectRoute("servers.show", "server", server.ID)
}

func find(r *web.Request) (models.Server, error) {
	return model.Related[models.Server](models.CurrentUser(r), "servers").FromRoute(r, "server")
}

func distinctTags(r *web.Request) ([]string, error) {
	rows, err := model.Related[models.Server](models.CurrentUser(r), "servers").
		Select("tag").
		WhereNotNull("tag").
		OrderBy("tag").
		Get[struct{ Tag *string }](r)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(rows))
	tags := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.Tag != nil && *row.Tag != "" {
			if _, ok := seen[*row.Tag]; !ok {
				seen[*row.Tag] = struct{}{}
				tags = append(tags, *row.Tag)
			}
		}
	}
	return tags, nil
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
