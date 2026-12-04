package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAlertsNeedAUser(t *testing.T) {
	client := tests.New(t)
	alert := client.Create(factories.Alert.For("user", factories.User))

	client.GetJSON("/alerts").AssertUnauthorized()
	client.GetJSON("/alerts/unread").AssertUnauthorized()
	client.Patch(client.Route("alerts.update", "alert", &alert), nil).AssertRedirect("/login")
	client.Post("/alerts/read", nil).AssertRedirect("/login")

	client.AssertDatabaseHas("alerts", db.Values{"id": alert.ID, "read_at": nil})
}

func TestUsersSeeOnlyTheirOwnAlertsWithTheNewestFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	older := client.Create(factories.Alert.For("user", &user))
	newer := client.Create(factories.Alert.For("user", &user))
	client.Create(factories.Alert.For("user", factories.User))

	client.ActingAs(&user).GetJSON("/alerts").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.title", newer.Title).
		AssertJSONPath("data.1.title", older.Title).
		AssertJSONPath("next_cursor", nil)
}

func TestAlertsLoadInPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(16, factories.Alert.For("user", &user))

	first := client.ActingAs(&user).GetJSON("/alerts").AssertJSONCount("data", 15).JSON[struct {
		NextCursor string `json:"next_cursor"`
	}]()

	client.ActingAs(&user).GetJSON("/alerts?cursor="+first.NextCursor).
		AssertJSONCount("data", 1).
		AssertJSONPath("next_cursor", nil)
}

func TestUsersCanSeeOnlyUnreadAlerts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	unread := client.Create(factories.Alert.For("user", &user))
	client.Create(factories.Alert.For("user", &user), func(a *models.Alert) { a.ReadAt = new(date.Now(client.Context())) })

	client.ActingAs(&user).GetJSON("/alerts?unread=true").
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.title", unread.Title)
	client.ActingAs(&user).Get("/dashboard").AssertProp("unreadAlerts", 1)
}

func TestPagesCanAskForNewAlerts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.GetJSON("/alerts/unread").AssertJSONPath("count", 0).AssertJSONCount("latest", 0)

	client.CreateMany(2, factories.Alert.For("user", &user))
	latest := client.Create(factories.Alert.For("user", &user))
	client.Create(factories.Alert.For("user", &user), func(a *models.Alert) { a.ReadAt = new(date.Now(client.Context())) })
	client.Create(factories.Alert.For("user", factories.User))

	browser.GetJSON("/alerts/unread").
		AssertJSONPath("count", 3).
		AssertJSONCount("latest", 1).
		AssertJSONPath("latest.0.title", latest.Title)
}

func TestAskingForNewAlertsKeepsWhatWasFlashed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.WithoutRedirects().Delete("/settings/avatar")
	browser.GetJSON("/alerts/unread").AssertOK()

	browser.Get("/settings/profile").AssertFlash("toast", "Photo removed")
}

func TestOpeningAnAlertMarksItAsRead(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mine := client.Create(factories.Alert.For("user", &user), func(a *models.Alert) { a.URL = "/settings/passkeys" })
	theirs := client.Create(factories.Alert.For("user", factories.User))

	client.ActingAs(&user).Patch(client.Route("alerts.update", "alert", &theirs), nil).AssertNotFound()
	client.AssertDatabaseHas("alerts", db.Values{"id": theirs.ID, "read_at": nil})

	client.ActingAs(&user).Patch(client.Route("alerts.update", "alert", &mine), nil).
		AssertRedirect("/settings/passkeys")
	client.AssertDatabaseMissing("alerts", db.Values{"id": mine.ID, "read_at": nil})
}

func TestUsersCanMarkAllTheirAlertsAsRead(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(2, factories.Alert.For("user", &user))
	theirs := client.Create(factories.Alert.For("user", factories.User))
	browser := client.ActingAs(&user)

	browser.Get("/dashboard").AssertProp("unreadAlerts", 2)
	browser.Post("/alerts/read", nil).AssertRedirect("/dashboard")
	browser.Get("/dashboard").AssertProp("unreadAlerts", 0)

	client.AssertDatabaseHas("alerts", db.Values{"id": theirs.ID, "read_at": nil})
}
