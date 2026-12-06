package models

import (
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type DashboardCardID string

const (
	OverviewCard DashboardCardID = "overview"
	IncomeCard   DashboardCardID = "income"
	UptimeCard   DashboardCardID = "uptime"
	CashFlowCard DashboardCardID = "cashflow"
	ExpensesCard DashboardCardID = "expenses"
	ClientsCard  DashboardCardID = "clients"
	LLCCard      DashboardCardID = "llc"
	SpendingCard DashboardCardID = "spending"
	VaultCard    DashboardCardID = "vault"
)

// DashboardCardSize is the share of a wide dashboard's row that a card takes.
type DashboardCardSize string

const (
	SmallCard  DashboardCardSize = "small"
	MediumCard DashboardCardSize = "medium"
	LargeCard  DashboardCardSize = "large"
	FullCard   DashboardCardSize = "full"
)

var DashboardCardSizes = []DashboardCardSize{SmallCard, MediumCard, LargeCard, FullCard}

// DashboardCard is where a card is on the user's dashboard, which keeps the cards in the order they're shown.
type DashboardCard struct {
	ID     DashboardCardID   `json:"id"`
	Size   DashboardCardSize `json:"size"`
	Hidden bool              `json:"hidden"`
}

func (c *DashboardCard) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.ID, rule.Required, rule.In(dashboardCardIDs()...)),
		rule.Field(&c.Size, rule.Required, rule.In(DashboardCardSizes...)),
	)
}

// DefaultDashboard fills the rows of a wide screen.
var DefaultDashboard = []DashboardCard{
	{ID: OverviewCard, Size: FullCard},
	{ID: IncomeCard, Size: LargeCard},
	{ID: UptimeCard, Size: SmallCard},
	{ID: CashFlowCard, Size: MediumCard},
	{ID: ExpensesCard, Size: MediumCard},
	{ID: ClientsCard, Size: SmallCard},
	{ID: LLCCard, Size: LargeCard},
	{ID: SpendingCard, Size: SmallCard},
	{ID: VaultCard, Size: LargeCard},
}

// DashboardLayout keeps the saved cards that still exist, once each, and adds the cards that came after it was saved.
func DashboardLayout(saved *db.JSON[[]DashboardCard]) []DashboardCard {
	if saved == nil {
		return slices.Clone(DefaultDashboard)
	}

	layout := []DashboardCard{}
	for _, card := range saved.V {
		isKnown := slices.Contains(dashboardCardIDs(), card.ID) && slices.Contains(DashboardCardSizes, card.Size)
		if isKnown && !slices.ContainsFunc(layout, card.hasID) {
			layout = append(layout, card)
		}
	}

	for _, card := range DefaultDashboard {
		if !slices.ContainsFunc(layout, card.hasID) {
			layout = append(layout, card)
		}
	}

	return layout
}

func (c DashboardCard) hasID(other DashboardCard) bool {
	return c.ID == other.ID
}

func dashboardCardIDs() []DashboardCardID {
	ids := make([]DashboardCardID, len(DefaultDashboard))
	for i, card := range DefaultDashboard {
		ids[i] = card.ID
	}

	return ids
}
