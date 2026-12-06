package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// FilingReminderInterval is short enough to remind on the first hours of the day, and the day is only reminded once.
const FilingReminderInterval = time.Hour

// SendFilingReminders alerts the owner of every LLC, once a day, about the filings that are due within a week or late,
// until they are marked as filed.
func SendFilingReminders(ctx context.Context) error {
	organizations, err := model.Query[models.Organization]().WhereEq("type", models.LLC).WhereNotNull("formed_on").Get(ctx)
	if err != nil {
		return err
	}

	today := date.Today(ctx)
	for _, organization := range organizations {
		filings, err := model.Related[models.Filing](&organization, "filings").Get(ctx)
		if err != nil {
			return err
		}

		for _, filing := range models.NextFilings(organization, filings) {
			if !filing.RemindsOn(today) {
				continue
			}

			if err := remindAbout(ctx, organization, filing, today); err != nil {
				return err
			}
		}
	}

	return nil
}

// remindAbout alerts the owner once a day. Another server may remind at the same time, and the second one is ignored.
func remindAbout(ctx context.Context, organization models.Organization, filing models.NextFiling, today date.Date) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		sent, err := db.Table("filing_reminders").InsertOrIgnore(ctx, db.Values{
			"organization_id": organization.ID,
			"deadline":        filing.Deadline,
			"year":            filing.Year,
			"sent_on":         today,
		})
		if err != nil || sent == 0 {
			return err
		}

		return model.Create(ctx, &models.Alert{
			UserID:      organization.UserID,
			Category:    "Filings",
			Title:       filingReminderTitle(filing, today),
			Description: fmt.Sprintf("Due %s. Mark it as filed when it's done, and the reminders stop.", filing.DueOn.Format("January 2, 2006")),
			URL:         fmt.Sprintf("/income/llc/%d", today.Year),
		})
	})
}

func filingReminderTitle(filing models.NextFiling, today date.Date) string {
	left := filing.DaysLeft(today)
	label := filing.Label
	if filing.Deadline == models.Form5472Deadline {
		label = fmt.Sprintf("Form 5472 for %d", filing.Year)
	}

	switch {
	case left > 0:
		return fmt.Sprintf("%s is due in %d %s", label, left, str.Plural("day", left))
	case left == 0:
		return label + " is due today"
	default:
		return fmt.Sprintf("%s is %d %s late", label, -left, str.Plural("day", -left))
	}
}
