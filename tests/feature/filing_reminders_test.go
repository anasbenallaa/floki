package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func day(year int, month time.Month, d int) date.Date {
	return date.Date{Year: year, Month: month, Day: d}
}

func filed(t *testing.T, client *laraveltest.Client, organization *models.Organization, deadline models.Deadline, year int) {
	t.Helper()

	client.Create(factories.Filing.For(organization, "organization"), func(f *models.Filing) {
		f.Deadline, f.Year, f.FiledOn = deadline, year, day(year, time.January, 2)
	})
}

func TestTheAnnualReportIsDueOnTheFirstOfTheMonthThatTheCompanyWasFormedInAndComesBackEveryYear(t *testing.T) {
	organization := models.Organization{FormedOn: new(day(2026, time.September, 16))}

	next := func(filings ...models.Filing) models.NextFiling {
		t.Helper()

		report, ok := models.FindNextFiling(models.NextFilings(organization, filings), models.AnnualReportDeadline)
		if !ok {
			t.Fatal("There's no annual report.")
		}

		return report
	}

	// The company isn't due for a report in the year that it was formed...
	if report := next(); report.Year != 2027 || report.DueOn != day(2027, time.September, 1) {
		t.Errorf("first report is %d, due %v", report.Year, report.DueOn)
	}

	filed := models.Filing{Deadline: models.AnnualReportDeadline, Year: 2027, FiledOn: day(2027, time.August, 20)}
	if report := next(filed); report.Year != 2028 || report.DueOn != day(2028, time.September, 1) || report.Last == nil {
		t.Errorf("rolled over report is %d, due %v", report.Year, report.DueOn)
	}

	if _, ok := models.FindNextFiling(models.NextFilings(models.Organization{}, nil), models.AnnualReportDeadline); ok {
		t.Error("There's a report without a day that the company was formed.")
	}
}

func TestRemindersStartAWeekBeforeTheDueDayAndStayWhileItIsLate(t *testing.T) {
	report := models.NextFiling{Deadline: models.AnnualReportDeadline, DueOn: day(2027, time.September, 1)}

	for _, test := range []struct {
		today date.Date
		left  int
		sends bool
	}{
		{day(2027, time.August, 24), 8, false},
		{day(2027, time.August, 25), 7, true},
		{day(2027, time.August, 31), 1, true},
		{day(2027, time.September, 1), 0, true},
		{day(2027, time.September, 2), -1, true},
	} {
		if left := report.DaysLeft(test.today); left != test.left || report.RemindsOn(test.today) != test.sends {
			t.Errorf("%v has %d days left and sends %v", test.today, left, report.RemindsOn(test.today))
		}
	}

	if (models.NextFiling{Deadline: models.AgentRenewalDeadline, DueOn: day(2027, time.September, 1)}).RemindsOn(day(2027, time.September, 1)) {
		t.Error("The renewal of the agent has reminders.")
	}
}

func TestOwnersAreRemindedEveryDayOfTheWeekBeforeTheAnnualReportUntilItIsFiled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	organization := client.Create(factories.Organization.For(&user, "user"), func(o *models.Organization) {
		o.FormedOn = new(day(2026, time.September, 16))
	})
	// Form 5472 of the first year was filed, so only the report has reminders...
	filed(t, client, &organization, models.Form5472Deadline, 2026)
	// A company without a day that it was formed has nothing due.
	client.Create(factories.Organization.For(&other, "user"))

	remind := func(at time.Time) {
		t.Helper()
		client.TravelTo(at)
		if err := client.Tick("send-filing-reminders"); err != nil {
			t.Fatal(err)
		}
	}
	at := func(month time.Month, d, hour int) time.Time {
		return time.Date(2027, month, d, hour, 0, 0, 0, time.UTC)
	}

	// Eight days before, there's nothing...
	remind(at(time.August, 24, 9))
	client.AssertDatabaseEmpty("alerts")

	remind(at(time.August, 25, 9))
	client.AssertDatabaseCount("alerts", 1)
	client.AssertDatabaseHas("alerts", db.Values{
		"user_id":     user.ID,
		"category":    "Filings",
		"title":       "Wyoming Annual Report is due in 7 days",
		"description": "Due September 1, 2027. Mark it as filed when it's done, and the reminders stop.",
		"url":         "/settings/llc#filings",
		"read_at":     nil,
	})

	// Another server, or a later hour of the same day, doesn't remind again...
	remind(at(time.August, 25, 9))
	remind(at(time.August, 25, 20))
	client.AssertDatabaseCount("alerts", 1)

	for d := 26; d <= 31; d++ {
		remind(at(time.August, d, 8))
	}
	client.AssertDatabaseCount("alerts", 7)
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Wyoming Annual Report is due in 1 day"})

	remind(at(time.September, 1, 8))
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Wyoming Annual Report is due today"})

	// It's late, and the reminders go on...
	remind(at(time.September, 2, 8))
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Wyoming Annual Report is 1 day late"})
	client.AssertDatabaseCount("alerts", 9)
	client.AssertDatabaseCount("filing_reminders", 9)

	// Until it's filed, when the next one is a year away...
	client.ActingAs(&user).PutJSON("/income/llc/filings/annual_report/2027", map[string]any{"filed_on": "2027-09-02"}).AssertOK()
	remind(at(time.September, 3, 8))
	client.AssertDatabaseCount("alerts", 9)
	client.AssertDatabaseMissing("alerts", db.Values{"user_id": other.ID})
}

func TestForm5472HasTheSameRemindersAndEachFilingHasItsOwn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For(&user, "user"), func(o *models.Organization) {
		o.FormedOn = new(day(2026, time.April, 20))
	})
	filed(t, client, &organization, models.AnnualReportDeadline, 2027)

	client.TravelTo(time.Date(2027, time.April, 10, 9, 0, 0, 0, time.UTC))
	if err := client.Tick("send-filing-reminders"); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("alerts", 1)
	client.AssertDatabaseHas("alerts", db.Values{
		"user_id": user.ID, "title": "Form 5472 for 2026 is due in 5 days",
		"description": "Due April 15, 2027. Mark it as filed when it's done, and the reminders stop.",
	})
}

func TestOwnersOfOtherCompaniesAreNotRemindedAboutTheLLCOfOthers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Organization.For(&user, "user"), func(o *models.Organization) {
		o.Type = models.SelfEmployed
		o.FormedOn = new(day(2026, time.September, 16))
	})

	client.TravelTo(time.Date(2027, time.August, 30, 9, 0, 0, 0, time.UTC))
	if err := client.Tick("send-filing-reminders"); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseEmpty("alerts")
}
