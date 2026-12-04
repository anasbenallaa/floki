package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/database/factories"
	"app/tests"
)

func TestUsersAreAlertedWhenAMonitorGoesDown(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	shopIsDown := strings.ReplaceAll(metrics, `monitor_hostname="null",monitor_port="null"} 1`, `monitor_hostname="null",monitor_port="null"} 0`)
	answer := httpclienttest.Text(metrics)
	httpclienttest.New(client).Respond("*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		return answer
	}))
	user := client.Create(factories.User)
	client.Create(factories.User)
	client.TravelTo(noon)

	recordAfter := func(wait time.Duration, metrics string) {
		t.Helper()
		client.Travel(wait)
		answer = httpclienttest.Text(metrics)
		if err := client.Tick("record-monitor-checks"); err != nil {
			t.Fatal(err)
		}
	}

	// The server is down from the start...
	recordAfter(0, metrics)
	client.AssertDatabaseCount("alerts", 2)
	client.AssertDatabaseHas("alerts", db.Values{
		"user_id":     user.ID,
		"category":    "Uptime",
		"title":       "Server is down",
		"description": "Uptime Kuma's check of 10.0.0.1:22 failed.",
		"url":         "/uptime/port/2",
		"read_at":     nil,
	})

	// Another server records the same checks, and later it's still down...
	recordAfter(10*time.Second, shopIsDown)
	recordAfter(20*time.Second, metrics)
	client.AssertDatabaseCount("alerts", 2)

	recordAfter(30*time.Second, shopIsDown)
	client.AssertDatabaseCount("alerts", 4)
	client.AssertDatabaseHas("alerts", db.Values{
		"user_id":     user.ID,
		"title":       `Shop "main" {site} is down`,
		"description": "Uptime Kuma's check of shop.example.com/health failed.",
		"url":         "/uptime/http/1",
	})

	// It comes back, and goes down again...
	recordAfter(30*time.Second, metrics)
	client.AssertDatabaseCount("alerts", 4)
	recordAfter(30*time.Second, shopIsDown)
	client.AssertDatabaseCount("alerts", 6)
}
