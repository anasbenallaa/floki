// Package mcpclient connects to remote MCP servers over Streamable HTTP (JSON or SSE responses)
// with a legacy SSE transport fallback.
package mcpclient

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	ProtocolVersion  = "2025-03-26"
	DefaultTimeout   = 30 * time.Second
	MaxResponseBytes = 2 << 20 // 2 MiB
	MaxResultText    = 32 << 10
	MaxToolPages     = 5
	DefaultCacheTTL  = 2 * time.Minute
)

// Endpoint describes how to reach a remote MCP server. AuthToken is never logged.
type Endpoint struct {
	URL        string
	AuthHeader string
	AuthToken  string
}

// ToolAnnotations are optional MCP hints about a tool's side effects.
type ToolAnnotations struct {
	Title           string `json:"title,omitzero"`
	ReadOnlyHint    *bool  `json:"readOnlyHint,omitzero"`
	DestructiveHint *bool  `json:"destructiveHint,omitzero"`
	IdempotentHint  *bool  `json:"idempotentHint,omitzero"`
	OpenWorldHint   *bool  `json:"openWorldHint,omitzero"`
}

// Tool is a remote MCP tool returned by tools/list.
type Tool struct {
	Name        string           `json:"name"`
	Description string           `json:"description,omitzero"`
	InputSchema jsontext.Value   `json:"inputSchema,omitzero"`
	Annotations *ToolAnnotations `json:"annotations,omitzero"`
}

// ContentItem is one item in a tools/call content array.
type ContentItem struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitzero"`
	MimeType string `json:"mimeType,omitzero"`
}

// CallResult is the parsed response from tools/call.
type CallResult struct {
	Content           []ContentItem  `json:"content,omitzero"`
	StructuredContent jsontext.Value `json:"structuredContent,omitzero"`
	IsError           bool           `json:"isError,omitzero"`
}

// Text concatenates all text content blocks, truncated safely for model context.
func (r CallResult) Text() string {
	var parts []string
	for _, c := range r.Content {
		if c.Text != "" {
			parts = append(parts, c.Text)
		}
	}
	text := strings.Join(parts, "\n")
	if text == "" && len(r.StructuredContent) > 0 {
		text = string(r.StructuredContent)
	}
	if len(text) > MaxResultText {
		return text[:MaxResultText] + "\n...[truncated]"
	}
	return text
}

// ValidateURL enforces HTTPS URLs, allowing http:// only for localhost in non-production environments.
func ValidateURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("URL is required")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", errors.New("URL is not valid")
	}
	if parsed.User != nil {
		return "", errors.New("URL must not contain embedded credentials")
	}
	if parsed.Host == "" {
		return "", errors.New("URL must include a host")
	}
	scheme := strings.ToLower(parsed.Scheme)
	switch scheme {
	case "https":
		return parsed.String(), nil
	case "http":
		if !allowLocalHTTP() {
			return "", errors.New("URL must use https://")
		}
		if !isLocalhost(parsed.Hostname()) {
			return "", errors.New("http:// is only allowed for localhost in development")
		}
		return parsed.String(), nil
	default:
		return "", errors.New("URL must use https://")
	}
}

func allowLocalHTTP() bool {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	return env != "production" && env != "prod"
}

func isLocalhost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// Client talks to remote MCP servers.
type Client struct {
	HTTP *http.Client
}

// DefaultClient returns a Client with sensible timeouts.
func DefaultClient() *Client {
	return &Client{
		HTTP: &http.Client{Timeout: DefaultTimeout},
	}
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: DefaultTimeout}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      *int64 `json:"id,omitzero"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitzero"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id,omitzero"`
	Result  jsontext.Value `json:"result,omitzero"`
	Error   *rpcError      `json:"error,omitzero"`
}

type session struct {
	client       *Client
	endpoint     Endpoint
	sessionID    string
	nextID       atomic.Int64
	legacyPost   string
	legacyDone   chan struct{}
	legacyResp   map[int64]chan rpcResponse
	legacyMu     sync.Mutex
	legacyCancel context.CancelFunc
}

func (s *session) close() {
	if s.legacyCancel != nil {
		s.legacyCancel()
	}
}

func (s *session) applyAuth(req *http.Request) {
	token := strings.TrimSpace(s.endpoint.AuthToken)
	if token == "" {
		return
	}
	header := strings.TrimSpace(s.endpoint.AuthHeader)
	if header == "" {
		header = "Authorization"
	}
	if strings.EqualFold(header, "Authorization") {
		lower := strings.ToLower(token)
		if !strings.HasPrefix(lower, "bearer ") && !strings.HasPrefix(lower, "basic ") {
			token = "Bearer " + token
		}
	}
	req.Header.Set(header, token)
}

func (s *session) initialize(ctx context.Context) error {
	params := map[string]any{
		"protocolVersion": ProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo": map[string]any{
			"name":    "floki",
			"version": "1.0.0",
		},
	}

	// If URL explicitly ends in /sse, try legacy SSE transport first.
	if strings.HasSuffix(strings.ToLower(strings.TrimRight(s.endpoint.URL, "/")), "/sse") {
		if err := s.openLegacySSE(ctx); err == nil {
			if _, err := s.callLegacy(ctx, "initialize", params); err == nil {
				_ = s.notifyLegacy(ctx, "notifications/initialized", map[string]any{})
				return nil
			}
			s.close()
		}
	}

	_, status, err := s.callStreamable(ctx, "initialize", params)
	if err != nil {
		if status == http.StatusMethodNotAllowed || status == http.StatusNotFound {
			if sseErr := s.openLegacySSE(ctx); sseErr == nil {
				if _, callErr := s.callLegacy(ctx, "initialize", params); callErr == nil {
					_ = s.notifyLegacy(ctx, "notifications/initialized", map[string]any{})
					return nil
				}
				s.close()
			}
		}
		return err
	}

	_ = s.notifyStreamable(ctx, "notifications/initialized", map[string]any{})
	return nil
}

func (s *session) call(ctx context.Context, method string, params any) (jsontext.Value, error) {
	if s.legacyPost != "" {
		return s.callLegacy(ctx, method, params)
	}
	result, _, err := s.callStreamable(ctx, method, params)
	return result, err
}

func (s *session) callStreamable(ctx context.Context, method string, params any) (jsontext.Value, int, error) {
	id := s.nextID.Add(1)
	body, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		ID:      &id,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint.URL, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if s.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", s.sessionID)
	}
	s.applyAuth(req)

	resp, err := s.client.httpClient().Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("MCP request failed: %w", err)
	}
	defer resp.Body.Close()

	if sid := strings.TrimSpace(resp.Header.Get("Mcp-Session-Id")); sid != "" {
		s.sessionID = sid
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		msg := strings.TrimSpace(string(snippet))
		if msg == "" {
			msg = resp.Status
		}
		return nil, resp.StatusCode, fmt.Errorf("MCP server returned HTTP %d: %s", resp.StatusCode, msg)
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "text/event-stream") {
		rpcResp, err := parseSSEResponse(io.LimitReader(resp.Body, MaxResponseBytes), id)
		if err != nil {
			return nil, resp.StatusCode, err
		}
		if rpcResp.Error != nil {
			return nil, resp.StatusCode, fmt.Errorf("MCP error (%d): %s", rpcResp.Error.Code, rpcResp.Error.Message)
		}
		return rpcResp.Result, resp.StatusCode, nil
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if len(raw) > MaxResponseBytes {
		return nil, resp.StatusCode, errors.New("MCP response exceeded maximum allowed size")
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(raw, &rpcResp); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("invalid MCP JSON response: %w", err)
	}
	if rpcResp.Error != nil {
		return nil, resp.StatusCode, fmt.Errorf("MCP error (%d): %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	return rpcResp.Result, resp.StatusCode, nil
}

func (s *session) notifyStreamable(ctx context.Context, method string, params any) error {
	body, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if s.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", s.sessionID)
	}
	s.applyAuth(req)
	resp, err := s.client.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}

// parseSSEResponse reads an SSE stream and returns the JSON-RPC response matching targetID.
func parseSSEResponse(r io.Reader, targetID int64) (rpcResponse, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), MaxResponseBytes)

	var dataLines []string
	flush := func() (rpcResponse, bool) {
		if len(dataLines) == 0 {
			return rpcResponse{}, false
		}
		payload := strings.TrimSpace(strings.Join(dataLines, "\n"))
		dataLines = dataLines[:0]
		if payload == "" {
			return rpcResponse{}, false
		}
		var msg rpcResponse
		if err := json.Unmarshal([]byte(payload), &msg); err != nil {
			return rpcResponse{}, false
		}
		if matchesID(msg.ID, targetID) {
			return msg, true
		}
		return rpcResponse{}, false
	}

	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if line == "" {
			if msg, ok := flush(); ok {
				return msg, nil
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "data:") {
			data := strings.TrimPrefix(line, "data:")
			data = strings.TrimPrefix(data, " ")
			dataLines = append(dataLines, data)
		}
	}
	if msg, ok := flush(); ok {
		return msg, nil
	}
	if err := scanner.Err(); err != nil {
		return rpcResponse{}, fmt.Errorf("reading MCP SSE stream: %w", err)
	}
	return rpcResponse{}, errors.New("MCP SSE stream ended without a matching response")
}

func matchesID(raw jsontext.Value, target int64) bool {
	if len(raw) == 0 {
		return false
	}
	var num int64
	if err := json.Unmarshal(raw, &num); err == nil {
		return num == target
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return str == fmt.Sprintf("%d", target)
	}
	return false
}

func (s *session) openLegacySSE(ctx context.Context) error {
	sseCtx, cancel := context.WithCancel(ctx)
	req, err := http.NewRequestWithContext(sseCtx, http.MethodGet, s.endpoint.URL, nil)
	if err != nil {
		cancel()
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	s.applyAuth(req)

	// Use a client without overall timeout for the SSE stream; ctx governs cancellation.
	sseHTTP := *s.client.httpClient()
	sseHTTP.Timeout = 0
	resp, err := sseHTTP.Do(req)
	if err != nil {
		cancel()
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		resp.Body.Close()
		cancel()
		return fmt.Errorf("legacy SSE handshake failed (HTTP %d)", resp.StatusCode)
	}

	s.legacyCancel = cancel
	s.legacyDone = make(chan struct{})
	s.legacyResp = map[int64]chan rpcResponse{}
	endpointCh := make(chan string, 1)

	go func() {
		defer close(s.legacyDone)
		defer resp.Body.Close()
		scanner := bufio.NewScanner(io.LimitReader(resp.Body, MaxResponseBytes*4))
		scanner.Buffer(make([]byte, 0, 64*1024), MaxResponseBytes)
		var eventName string
		var dataLines []string
		emit := func() {
			if len(dataLines) == 0 {
				eventName = ""
				return
			}
			payload := strings.TrimSpace(strings.Join(dataLines, "\n"))
			ev := eventName
			eventName = ""
			dataLines = dataLines[:0]
			if ev == "endpoint" {
				select {
				case endpointCh <- payload:
				default:
				}
				return
			}
			var msg rpcResponse
			if err := json.Unmarshal([]byte(payload), &msg); err != nil {
				return
			}
			var id int64
			if err := json.Unmarshal(msg.ID, &id); err != nil {
				return
			}
			s.legacyMu.Lock()
			ch := s.legacyResp[id]
			s.legacyMu.Unlock()
			if ch != nil {
				select {
				case ch <- msg:
				default:
				}
			}
		}
		for scanner.Scan() {
			line := strings.TrimRight(scanner.Text(), "\r")
			if line == "" {
				emit()
				continue
			}
			if strings.HasPrefix(line, "event:") {
				eventName = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			} else if strings.HasPrefix(line, "data:") {
				data := strings.TrimPrefix(line, "data:")
				data = strings.TrimPrefix(data, " ")
				dataLines = append(dataLines, data)
			}
		}
		emit()
	}()

	select {
	case ep := <-endpointCh:
		base, err := url.Parse(s.endpoint.URL)
		if err != nil {
			s.close()
			return err
		}
		rel, err := url.Parse(ep)
		if err != nil {
			s.close()
			return err
		}
		resolved := base.ResolveReference(rel).String()
		if _, err := ValidateURL(resolved); err != nil {
			s.close()
			return err
		}
		s.legacyPost = resolved
		return nil
	case <-time.After(5 * time.Second):
		s.close()
		return errors.New("timed out waiting for legacy SSE endpoint event")
	case <-ctx.Done():
		s.close()
		return ctx.Err()
	}
}

func (s *session) callLegacy(ctx context.Context, method string, params any) (jsontext.Value, error) {
	id := s.nextID.Add(1)
	ch := make(chan rpcResponse, 1)
	s.legacyMu.Lock()
	s.legacyResp[id] = ch
	s.legacyMu.Unlock()
	defer func() {
		s.legacyMu.Lock()
		delete(s.legacyResp, id)
		s.legacyMu.Unlock()
	}()

	body, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: &id, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.legacyPost, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	s.applyAuth(req)

	resp, err := s.client.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("MCP legacy POST returned HTTP %d", resp.StatusCode)
	}

	select {
	case msg := <-ch:
		if msg.Error != nil {
			return nil, fmt.Errorf("MCP error (%d): %s", msg.Error.Code, msg.Error.Message)
		}
		return msg.Result, nil
	case <-s.legacyDone:
		return nil, errors.New("MCP SSE stream closed before response arrived")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *session) notifyLegacy(ctx context.Context, method string, params any) error {
	body, err := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: method, Params: params})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.legacyPost, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	s.applyAuth(req)
	resp, err := s.client.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}

// ListTools initializes a session and returns all tools exposed by the remote MCP server.
func (c *Client) ListTools(ctx context.Context, ep Endpoint) ([]Tool, error) {
	if _, err := ValidateURL(ep.URL); err != nil {
		return nil, err
	}
	s := &session{client: c, endpoint: ep}
	defer s.close()

	if err := s.initialize(ctx); err != nil {
		return nil, err
	}

	var all []Tool
	cursor := ""
	for page := 0; page < MaxToolPages; page++ {
		params := map[string]any{}
		if cursor != "" {
			params["cursor"] = cursor
		}
		raw, err := s.call(ctx, "tools/list", params)
		if err != nil {
			return nil, err
		}
		var listResp struct {
			Tools      []Tool `json:"tools"`
			NextCursor string `json:"nextCursor,omitzero"`
		}
		if err := json.Unmarshal(raw, &listResp); err != nil {
			return nil, fmt.Errorf("invalid tools/list result: %w", err)
		}
		all = append(all, listResp.Tools...)
		if listResp.NextCursor == "" {
			break
		}
		cursor = listResp.NextCursor
	}
	return all, nil
}

// CallTool initializes a session and invokes one remote MCP tool.
func (c *Client) CallTool(ctx context.Context, ep Endpoint, toolName string, arguments map[string]any) (CallResult, error) {
	if _, err := ValidateURL(ep.URL); err != nil {
		return CallResult{}, err
	}
	if arguments == nil {
		arguments = map[string]any{}
	}
	s := &session{client: c, endpoint: ep}
	defer s.close()

	if err := s.initialize(ctx); err != nil {
		return CallResult{}, err
	}

	raw, err := s.call(ctx, "tools/call", map[string]any{
		"name":      toolName,
		"arguments": arguments,
	})
	if err != nil {
		return CallResult{}, err
	}

	var res CallResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return CallResult{}, fmt.Errorf("invalid tools/call result: %w", err)
	}
	return res, nil
}

// ToolCache briefly caches tools/list responses per server to avoid repeated handshakes during one chat.
type ToolCache struct {
	mu      sync.Mutex
	entries map[string]cachedTools
	ttl     time.Duration
}

type cachedTools struct {
	tools     []Tool
	expiresAt time.Time
}

var defaultCache = &ToolCache{
	entries: map[string]cachedTools{},
	ttl:     DefaultCacheTTL,
}

// DefaultToolCache returns the process-wide tool list cache.
func DefaultToolCache() *ToolCache { return defaultCache }

func (tc *ToolCache) Get(key string) ([]Tool, bool) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	entry, ok := tc.entries[key]
	if !ok || time.Now().After(entry.expiresAt) {
		delete(tc.entries, key)
		return nil, false
	}
	out := make([]Tool, len(entry.tools))
	copy(out, entry.tools)
	return out, true
}

func (tc *ToolCache) Set(key string, tools []Tool) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	copied := make([]Tool, len(tools))
	copy(copied, tools)
	tc.entries[key] = cachedTools{tools: copied, expiresAt: time.Now().Add(tc.ttl)}
}

func (tc *ToolCache) InvalidatePrefix(prefix string) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	for k := range tc.entries {
		if strings.HasPrefix(k, prefix) {
			delete(tc.entries, k)
		}
	}
}
