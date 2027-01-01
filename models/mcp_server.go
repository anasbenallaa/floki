package models

import (
	"time"

	"go.laravel.com/crypt"
)

// MCPServer is a remote MCP server connection (e.g. a Coolify MCP endpoint) used by the AI assistant.
type MCPServer struct {
	ID            int64                    `json:"id"`
	UserID        int64                    `json:"-"`
	ServerID      *int64                   `json:"server_id"`
	Name          string                   `json:"name"`
	URL           string                   `json:"url"`
	AuthHeader    string                   `json:"auth_header"`
	AuthToken     *crypt.Encrypted[string] `json:"-"`
	Description   *string                  `json:"description"`
	Enabled       bool                     `json:"enabled"`
	LastTestedAt  *time.Time               `json:"last_tested_at"`
	LastTestOK    *bool                    `json:"last_test_ok"`
	LastTestError *string                  `json:"last_test_error"`
	LastToolCount *int64                   `json:"last_tool_count"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`

	User   *User   `json:"-" model:"belongs_to"`
	Server *Server `json:"-" model:"belongs_to"`
}

// TableName overrides pluralization so the model maps to mcp_servers.
func (MCPServer) TableName() string { return "mcp_servers" }

// MCPAuditLog records every remote MCP tool call or write confirmation attempt without secrets.
type MCPAuditLog struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"-"`
	MCPServerID  *int64    `json:"mcp_server_id"`
	ServerName   string    `json:"server_name"`
	ToolName     string    `json:"tool_name"`
	Access       string    `json:"access"`
	Status       string    `json:"status"`
	ErrorMessage *string   `json:"error_message"`
	DurationMs   *int64    `json:"duration_ms"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	User      *User      `json:"-" model:"belongs_to"`
	MCPServer *MCPServer `json:"-" model:"belongs_to"`
}

// TableName overrides pluralization so the model maps to mcp_audit_logs.
func (MCPAuditLog) TableName() string { return "mcp_audit_logs" }
