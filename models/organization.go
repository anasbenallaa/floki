package models

import (
	"fmt"
	"time"

	"go.laravel.com/date"
)

type OrganizationType string

const (
	SelfEmployed OrganizationType = "self-employed"
	LLC          OrganizationType = "llc"
)

type Organization struct {
	ID            int64            `json:"id"`
	UserID        int64            `json:"-"`
	Type          OrganizationType `json:"type"`
	Name          *string          `json:"name"`
	Address       *string          `json:"address"`
	City          *string          `json:"city"`
	ZipCode       *string          `json:"zip_code"`
	LogoPath      *string          `json:"logo_path"`
	SignaturePath *string          `json:"signature_path"`

	// Self-employed in Morocco. FiscalID is the "identifiant fiscal", or IF.
	ICE      *string `json:"ice"`
	FiscalID *string `json:"fiscal_id"`
	CNSS     *string `json:"cnss"`

	// LLC in the United States.
	EIN           *string    `json:"ein"`
	FormedOn      *date.Date `json:"formed_on"`
	State         *string    `json:"state"`
	FiscalYearEnd *string    `json:"fiscal_year_end"`
	AgentName     *string    `json:"agent_name"`
	AgentRenewsOn *date.Date `json:"agent_renews_on"`
	AgentAddress  *string    `json:"agent_address"`
	OwnerName     *string    `json:"owner_name"`
	OwnerCountry  *string    `json:"owner_country"`
	OwnerTaxID    *string    `json:"owner_tax_id"`
	OwnerTIN      *string    `json:"owner_tin"`
	OwnerAddress  *string    `json:"owner_address"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User      *User      `json:"-" model:"belongs_to"`
	Documents []Document `json:"-" model:"has_many"`
}

// Directory holds all of the organization's files, so they can be found and deleted together.
func (o Organization) Directory() string {
	return fmt.Sprintf("organizations/%d", o.ID)
}
