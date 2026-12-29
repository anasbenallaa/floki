package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// ai_settings is which model answers the assistant of each user: DeepSeek, or an OpenAI-compatible server like
// Ollama. The keys are encrypted, like the vault's secrets.
func createAISettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "ai_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("provider").Default("deepseek")
		table.String("base_url").Nullable()
		table.String("model").Nullable()
		table.Text("api_key").Nullable()
		table.Text("access_client_id").Nullable()
		table.Text("access_client_secret").Nullable()
		table.Boolean("fallback").Default(true)
		table.Timestamps()
	})
}
