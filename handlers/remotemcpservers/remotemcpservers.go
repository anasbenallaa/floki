// Package remotemcpservers manages remote MCP server connections used by Floki's AI assistant.
package remotemcpservers

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mcpclient"
	"app/models"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

type SaveMCPServer struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	AuthHeader     string `json:"auth_header"`
	AuthToken      string `json:"auth_token"`
	ClearAuthToken bool   `json:"clear_auth_token"`
	Description    string `json:"description"`
	Enabled        bool   `json:"enabled"`
	ServerID       *int64 `json:"server_id"`
}

func (f *SaveMCPServer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(64), validSlugRule),
		rule.Field(&f.URL, rule.Required, rule.Max(512), validMCPURLRule).Label("URL"),
		rule.Field(&f.AuthHeader, rule.Max(64), validHeaderRule).Label("auth header"),
		rule.Field(&f.AuthToken, rule.Max(4096)).Label("auth token"),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

var validSlugRule = rule.Func(func(ctx context.Context, field validation.Field) error {
	val, ok := field.Value.(string)
	if !ok {
		return field.Fail("Use a short lowercase slug like ssrv or prod-eu.")
	}
	slug := strings.ToLower(strings.TrimSpace(val))
	if !slugPattern.MatchString(slug) {
		return field.Fail("Use lowercase letters, numbers, hyphens, or underscores (e.g. ssrv, prod-eu).")
	}
	return nil
})

var validMCPURLRule = rule.Func(func(ctx context.Context, field validation.Field) error {
	val, ok := field.Value.(string)
	if !ok {
		return field.Fail("Enter a valid HTTPS MCP URL.")
	}
	if _, err := mcpclient.ValidateURL(val); err != nil {
		return field.Fail(err.Error())
	}
	return nil
})

var validHeaderRule = rule.Func(func(ctx context.Context, field validation.Field) error {
	val, ok := field.Value.(string)
	if !ok || strings.TrimSpace(val) == "" {
		return nil
	}
	if strings.ContainsAny(val, " \t\r\n:") {
		return field.Fail("Header name must not contain spaces or colons.")
	}
	return nil
})

type listedServer struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	URL              string  `json:"url"`
	AuthHeader       string  `json:"auth_header"`
	HasToken         bool    `json:"has_token"`
	Description      string  `json:"description"`
	Enabled          bool    `json:"enabled"`
	ServerID         *int64  `json:"server_id"`
	LinkedServerName *string `json:"linked_server_name"`
	LastTested       *string `json:"last_tested"`
	LastTestOK       *bool   `json:"last_test_ok"`
	LastTestError    *string `json:"last_test_error"`
	LastToolCount    *int64  `json:"last_tool_count"`
}

type vaultServerOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Host string `json:"host"`
}

type listedAudit struct {
	ID           int64     `json:"id"`
	ServerName   string    `json:"server_name"`
	ToolName     string    `json:"tool_name"`
	Access       string    `json:"access"`
	Status       string    `json:"status"`
	ErrorMessage *string   `json:"error_message"`
	DurationMs   *int64    `json:"duration_ms"`
	When         string    `json:"when"`
	CreatedAt    time.Time `json:"created_at"`
}

// Index shows the user's remote MCP servers, Vault server link options, and recent audit log.
func Index(r *web.Request) *web.Response {
	userID := models.CurrentUser(r).ID

	servers, err := model.Query[models.MCPServer]().
		WhereEq("user_id", userID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	vaultServers, err := model.Query[models.Server]().
		WhereEq("user_id", userID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	vaultByID := make(map[int64]models.Server, len(vaultServers))
	vaultOptions := make([]vaultServerOption, len(vaultServers))
	for i, vs := range vaultServers {
		vaultByID[vs.ID] = vs
		vaultOptions[i] = vaultServerOption{ID: vs.ID, Name: vs.Name, Host: vs.Host}
	}

	listed := make([]listedServer, len(servers))
	for i, s := range servers {
		item := listedServer{
			ID:            s.ID,
			Name:          s.Name,
			URL:           s.URL,
			AuthHeader:    s.AuthHeader,
			HasToken:      s.AuthToken != nil && s.AuthToken.Value != "",
			Enabled:       s.Enabled,
			ServerID:      s.ServerID,
			LastTestOK:    s.LastTestOK,
			LastTestError: s.LastTestError,
			LastToolCount: s.LastToolCount,
		}
		if s.Description != nil {
			item.Description = *s.Description
		}
		if s.ServerID != nil {
			if vs, ok := vaultByID[*s.ServerID]; ok {
				label := fmt.Sprintf("%s (%s)", vs.Name, vs.Host)
				item.LinkedServerName = &label
			}
		}
		if s.LastTestedAt != nil {
			when := date.ForHumans(r, *s.LastTestedAt)
			item.LastTested = &when
		}
		listed[i] = item
	}

	audits, err := model.Query[models.MCPAuditLog]().
		WhereEq("user_id", userID).
		OrderByDesc("id").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	listedAudits := make([]listedAudit, len(audits))
	for i, a := range audits {
		listedAudits[i] = listedAudit{
			ID:           a.ID,
			ServerName:   a.ServerName,
			ToolName:     a.ToolName,
			Access:       a.Access,
			Status:       a.Status,
			ErrorMessage: a.ErrorMessage,
			DurationMs:   a.DurationMs,
			When:         date.ForHumans(r, a.CreatedAt),
			CreatedAt:    a.CreatedAt,
		}
	}

	head.Merge(r, head.Head{Title: "MCP servers"})

	return inertia.Render("settings/McpServers", inertia.Props{
		"mcpServers":   listed,
		"vaultServers": vaultOptions,
		"auditLogs":    listedAudits,
	})
}

// Store adds a remote MCP server connection with an encrypted write-only token.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveMCPServer]()
	if err != nil {
		return web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	slug := strings.ToLower(strings.TrimSpace(form.Name))

	existing, err := model.Query[models.MCPServer]().
		WhereEq("user_id", userID).
		WhereEq("name", slug).
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(existing) > 0 {
		return web.Fail(fieldError("name", "You already have an MCP server named "+slug+"."))
	}

	serverID, err := validateLinkedServer(r, userID, form.ServerID)
	if err != nil {
		return web.Fail(err)
	}

	normalizedURL, err := mcpclient.ValidateURL(form.URL)
	if err != nil {
		return web.Fail(fieldError("url", err.Error()))
	}

	header := strings.TrimSpace(form.AuthHeader)
	if header == "" {
		header = "Authorization"
	}

	srv := models.MCPServer{
		UserID:      userID,
		ServerID:    serverID,
		Name:        slug,
		URL:         normalizedURL,
		AuthHeader:  header,
		Description: optionalText(form.Description),
		Enabled:     form.Enabled,
	}
	if token := strings.TrimSpace(form.AuthToken); token != "" {
		enc := crypt.NewEncrypted(token)
		srv.AuthToken = &enc
	}

	if err := model.Create(r, &srv); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "MCP server added")
	return web.RedirectRoute("mcp-servers.index")
}

// Update edits a remote MCP server connection. Empty auth_token keeps the saved encrypted token.
func Update(r *web.Request) *web.Response {
	userID := models.CurrentUser(r).ID
	srv, err := model.Query[models.MCPServer]().
		WhereEq("user_id", userID).
		FromRoute(r, "server")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveMCPServer]()
	if err != nil {
		return web.Fail(err)
	}

	slug := strings.ToLower(strings.TrimSpace(form.Name))
	if slug != srv.Name {
		existing, err := model.Query[models.MCPServer]().
			WhereEq("user_id", userID).
			WhereEq("name", slug).
			Limit(1).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(existing) > 0 && existing[0].ID != srv.ID {
			return web.Fail(fieldError("name", "You already have an MCP server named "+slug+"."))
		}
	}

	serverID, err := validateLinkedServer(r, userID, form.ServerID)
	if err != nil {
		return web.Fail(err)
	}

	normalizedURL, err := mcpclient.ValidateURL(form.URL)
	if err != nil {
		return web.Fail(fieldError("url", err.Error()))
	}

	header := strings.TrimSpace(form.AuthHeader)
	if header == "" {
		header = "Authorization"
	}

	srv.Name = slug
	srv.URL = normalizedURL
	srv.AuthHeader = header
	srv.Description = optionalText(form.Description)
	srv.Enabled = form.Enabled
	srv.ServerID = serverID

	switch {
	case strings.TrimSpace(form.AuthToken) != "":
		enc := crypt.NewEncrypted(strings.TrimSpace(form.AuthToken))
		srv.AuthToken = &enc
	case form.ClearAuthToken:
		srv.AuthToken = nil
	}

	if err := model.Save(r, &srv); err != nil {
		return web.Fail(err)
	}

	mcpclient.DefaultToolCache().InvalidatePrefix(fmt.Sprintf("u%d:s%d:", userID, srv.ID))
	inertia.Flash(r, "toast", "MCP server updated")
	return web.RedirectRoute("mcp-servers.index")
}

// Destroy removes a remote MCP server connection.
func Destroy(r *web.Request) *web.Response {
	userID := models.CurrentUser(r).ID
	srv, err := model.Query[models.MCPServer]().
		WhereEq("user_id", userID).
		FromRoute(r, "server")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &srv); err != nil {
		return web.Fail(err)
	}

	mcpclient.DefaultToolCache().InvalidatePrefix(fmt.Sprintf("u%d:s%d:", userID, srv.ID))
	inertia.Flash(r, "toast", "MCP server removed")
	return web.RedirectRoute("mcp-servers.index")
}

// Test runs MCP initialize + tools/list against the saved server and reports tool count or error.
func Test(r *web.Request) *web.Response {
	userID := models.CurrentUser(r).ID
	srv, err := model.Query[models.MCPServer]().
		WhereEq("user_id", userID).
		FromRoute(r, "server")
	if err != nil {
		return web.Fail(err)
	}

	ctx, cancel := context.WithTimeout(r, 20*time.Second)
	defer cancel()

	token := ""
	if srv.AuthToken != nil {
		token = srv.AuthToken.Value
	}
	ep := mcpclient.Endpoint{
		URL:        srv.URL,
		AuthHeader: srv.AuthHeader,
		AuthToken:  token,
	}

	tools, testErr := mcpclient.DefaultClient().ListTools(ctx, ep)
	now := time.Now().UTC()
	srv.LastTestedAt = &now

	if testErr != nil {
		ok := false
		msg := strings.TrimSpace(testErr.Error())
		if len(msg) > 500 {
			msg = msg[:500] + "..."
		}
		srv.LastTestOK = &ok
		srv.LastTestError = &msg
		_ = model.Save(r, &srv)

		return web.JSON(map[string]any{
			"ok":      false,
			"message": msg,
		})
	}

	ok := true
	count := int64(len(tools))
	srv.LastTestOK = &ok
	srv.LastTestError = nil
	srv.LastToolCount = &count
	_ = model.Save(r, &srv)

	mcpclient.DefaultToolCache().InvalidatePrefix(fmt.Sprintf("u%d:s%d:", userID, srv.ID))
	mcpclient.DefaultToolCache().Set(fmt.Sprintf("u%d:s%d:%d", srv.UserID, srv.ID, srv.UpdatedAt.UnixNano()), tools)

	type toolPreview struct {
		Name   string `json:"name"`
		Access string `json:"access"`
	}
	preview := make([]toolPreview, 0, len(tools))
	readCount, writeCount := 0, 0
	for _, t := range tools {
		acc := mcpclient.ClassifyTool(t)
		if acc == mcpclient.AccessRead {
			readCount++
		} else {
			writeCount++
		}
		preview = append(preview, toolPreview{Name: t.Name, Access: acc})
	}

	return web.JSON(map[string]any{
		"ok":          true,
		"tool_count":  len(tools),
		"read_count":  readCount,
		"write_count": writeCount,
		"tools":       preview,
		"message":     fmt.Sprintf("Connected — %d tools (%d read, %d write).", len(tools), readCount, writeCount),
	})
}

func validateLinkedServer(ctx context.Context, userID int64, serverID *int64) (*int64, error) {
	if serverID == nil || *serverID <= 0 {
		return nil, nil
	}
	found, err := model.Query[models.Server]().
		WhereEq("user_id", userID).
		WhereEq("id", *serverID).
		Limit(1).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, fieldError("server_id", "Select one of your Vault servers.")
	}
	return serverID, nil
}

func optionalText(s string) *string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func fieldError(field, message string) error {
	return &web.InputError{
		Fields: validation.Errors{{Field: field, Messages: []string{message}}},
	}
}
