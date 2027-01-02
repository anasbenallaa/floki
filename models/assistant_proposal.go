package models

import "time"

type ProposalStatus string

const (
	ProposalPending ProposalStatus = "pending"
	// ProposalSaving is held by the one request that saves it, so a second click can't add the money twice.
	ProposalSaving    ProposalStatus = "saving"
	ProposalSaved     ProposalStatus = "saved"
	ProposalCancelled ProposalStatus = "cancelled"
	// ProposalReplaced gave way to a newer one before the user confirmed it.
	ProposalReplaced ProposalStatus = "replaced"
	ProposalFailed   ProposalStatus = "failed"
)

// AssistantProposal is a change that the assistant prepared. It isn't in the books until the user confirms it.
type AssistantProposal struct {
	ID             int64
	UserID         int64
	ConversationID string
	// Arguments are what create-transaction gets, and Lines what the user is shown, both in JSON.
	Arguments string
	// Tool is the tool that makes the change once confirmed. Empty is create-transaction, for the cards from before.
	Tool          *string
	Lines         string
	Status        ProposalStatus
	Error         *string
	TransactionID *int64
	// Result is what the tool answered once the change was confirmed, in JSON.
	Result *string
	// AnchorID is the last message of the turn that proposed the change.
	AnchorID  *string
	CreatedAt time.Time
	UpdatedAt time.Time
}
