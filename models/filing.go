package models

import (
	"time"

	"go.laravel.com/date"
)

// Deadline is something that the LLC has to do every year.
type Deadline string

const (
	Form5472Deadline     Deadline = "form_5472"
	AnnualReportDeadline Deadline = "annual_report"
	AgentRenewalDeadline Deadline = "agent_renewal"
)

var Deadlines = []Deadline{Form5472Deadline, AnnualReportDeadline, AgentRenewalDeadline}

func (d Deadline) Label() string {
	switch d {
	case Form5472Deadline:
		return "Form 5472 and pro forma 1120"
	case AnnualReportDeadline:
		return "Wyoming Annual Report"
	default:
		return "Registered agent renewal"
	}
}

// ReminderDays is how many days before a deadline the reminders start. They come every day until it's filed.
const ReminderDays = 7

// Reminds is true for the deadlines of the government, as the user is reminded until they are filed.
func (d Deadline) Reminds() bool {
	return d == Form5472Deadline || d == AnnualReportDeadline
}

// FirstYear returns the first year of the deadline, or false while the settings don't say when it starts.
func (d Deadline) FirstYear(organization Organization) (int, bool) {
	switch {
	case d == AgentRenewalDeadline && organization.AgentRenewsOn != nil:
		return organization.AgentRenewsOn.Year, true
	case d == AgentRenewalDeadline || organization.FormedOn == nil:
		return 0, false
	case d == AnnualReportDeadline:
		// The first report is due in the year after the company was formed...
		return organization.FormedOn.Year + 1, true
	default:
		return organization.FormedOn.Year, true
	}
}

// DueOn is the last day for the deadline of a year, which is the tax year of Form 5472.
func (d Deadline) DueOn(organization Organization, year int) date.Date {
	switch d {
	case Form5472Deadline:
		return nextWorkday(date.Date{Year: year + 1, Month: time.April, Day: 15})
	case AnnualReportDeadline:
		return date.Date{Year: year, Month: organization.FormedOn.Month, Day: 1}
	default:
		return organization.AgentRenewsOn.AddYears(year - organization.AgentRenewsOn.Year)
	}
}

// ExtendedTo is the last day with an extension, which only Form 5472 has, with Form 7004.
func (d Deadline) ExtendedTo(year int) *date.Date {
	if d != Form5472Deadline {
		return nil
	}

	day := nextWorkday(date.Date{Year: year + 1, Month: time.October, Day: 15})

	return &day
}

// nextWorkday moves a federal deadline off the weekend. It doesn't know about holidays, so it may be a day early.
func nextWorkday(day date.Date) date.Date {
	switch day.Weekday() {
	case time.Saturday:
		return day.AddDays(2)
	case time.Sunday:
		return day.AddDays(1)
	default:
		return day
	}
}

// Filing is a deadline of a year that the LLC has met.
type Filing struct {
	ID             int64     `json:"id"`
	OrganizationID int64     `json:"-"`
	Deadline       Deadline  `json:"deadline"`
	Year           int       `json:"year"`
	FiledOn        date.Date `json:"filed_on"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
}

// NextFiling is the first year of a deadline that isn't filed yet, which may be late.
type NextFiling struct {
	Deadline   Deadline   `json:"deadline"`
	Label      string     `json:"label"`
	Year       int        `json:"year"`
	DueOn      date.Date  `json:"due_on"`
	ExtendedTo *date.Date `json:"extended_to"`
	// Last is the filing of the year before, if there's one.
	Last *Filing `json:"last"`
}

// NextFilings has one for every deadline that the settings say when it starts.
func NextFilings(organization Organization, filings []Filing) []NextFiling {
	filed := map[Deadline]map[int]Filing{}
	for _, filing := range filings {
		if filed[filing.Deadline] == nil {
			filed[filing.Deadline] = map[int]Filing{}
		}
		filed[filing.Deadline][filing.Year] = filing
	}

	next := []NextFiling{}
	for _, deadline := range Deadlines {
		year, ok := deadline.FirstYear(organization)
		if !ok {
			continue
		}

		var last *Filing
		for {
			filing, ok := filed[deadline][year]
			if !ok {
				break
			}
			last = &filing
			year++
		}

		next = append(next, NextFiling{
			Deadline:   deadline,
			Label:      deadline.Label(),
			Year:       year,
			DueOn:      deadline.DueOn(organization, year),
			ExtendedTo: deadline.ExtendedTo(year),
			Last:       last,
		})
	}

	return next
}

// FindNextFiling is the next filing of a deadline, if the settings say when it starts.
func FindNextFiling(next []NextFiling, deadline Deadline) (NextFiling, bool) {
	for _, filing := range next {
		if filing.Deadline == deadline {
			return filing, true
		}
	}

	return NextFiling{}, false
}

// DaysLeft is the number of days from today to the due day, which is below zero when it's late.
func (n NextFiling) DaysLeft(today date.Date) int {
	return today.DaysUntil(n.DueOn)
}

// RemindsOn is true on every day from a week before the due day, and after it, until the filing is marked as filed.
func (n NextFiling) RemindsOn(today date.Date) bool {
	return n.Deadline.Reminds() && n.DaysLeft(today) <= ReminderDays
}
