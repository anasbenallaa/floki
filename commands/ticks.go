package commands

import (
	"time"

	laravel "go.laravel.com"

	"app/actions"
	"app/assistant"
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
	{
		Name:        "sync-wise",
		Every:       actions.WiseCheckInterval,
		Immediately: true,
		When:        func(host laravel.Host) bool { return host.IsServer() },
		Run:         actions.SyncWiseWhenDue,
	},
	{
		Name:        "whatsapp-outbound",
		Every:       2 * time.Second,
		Immediately: true,
		When:        func(host laravel.Host) bool { return host.IsServer() },
		Run:         actions.ProcessOutboundWhatsAppMessages,
	},
	{
		Name:        "assistant-mcp-followups",
		Every:       5 * time.Second,
		Immediately: true,
		When:        func(host laravel.Host) bool { return host.IsServer() },
		Run:         assistant.ProcessMCPFollowups,
	},
	{
		Name:        "invoice-exports",
		Every:       actions.InvoiceExportInterval,
		Immediately: true,
		When:        func(host laravel.Host) bool { return host.IsServer() },
		Run:         actions.ProcessInvoiceExports,
	},
	{
		Name:  "whatsapp-prune-media",
		Every: time.Hour,
		When:  func(host laravel.Host) bool { return host.IsServer() },
		Run:   actions.PruneInboundMedia,
	},
	{
		Name:          "whatsapp-shutdown",
		Every:         365 * 24 * time.Hour,
		RunOnShutdown: true,
		When:          func(host laravel.Host) bool { return host.IsServer() },
		Run:           actions.ShutdownWhatsAppEngine,
	},
}
