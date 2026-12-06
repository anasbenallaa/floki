package commands

import (
	laravel "go.laravel.com"

	"app/actions"
)

var Ticks = []laravel.Tick{
	{
		Name:        "record-monitor-checks",
		Every:       actions.MonitorCheckInterval,
		Immediately: true,
		When:        func(host laravel.Host) bool { return host.IsServer() },
		Run:         actions.RecordMonitorChecks,
	},
	{
		Name:        "send-filing-reminders",
		Every:       actions.FilingReminderInterval,
		Immediately: true,
		When:        func(host laravel.Host) bool { return host.IsServer() },
		Run:         actions.SendFilingReminders,
	},
}
