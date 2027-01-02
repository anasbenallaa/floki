package models

import "time"

// AssistantMCPFollowup keeps the messages posted after a confirmed remote MCP action and the operation it follows.
type AssistantMCPFollowup struct {
	ID             int64
	UserID         int64
	ProposalID     int64
	ConversationID string
	ServerID       int64
	ServerName     string
	Language       string
	Operation      string
	StartMessage   string
	StartAnchor    string
	FinalMessage   *string
	FinalAnchor    *string
	Status         string
	Tracking       string
	Failures       int64
	NextPollAt     time.Time
	Deadline       time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (AssistantMCPFollowup) TableName() string { return "assistant_mcp_followups" }
