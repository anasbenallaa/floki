package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func init() {
	All = append(All, db.Migration{Name: "2026_12_29_190000_add_openai_api_key_to_ai_settings_table", Run: addOpenAIAPIKeyToAISettingsTable})
}

// The OpenAI key that turns voice into text with Whisper. It is nullable, so the saved settings stay as they are,
// and encrypted, like the other keys of ai_settings.
func addOpenAIAPIKeyToAISettingsTable(ctx context.Context) error {
	return schema.Alter(ctx, "ai_settings", func(table *schema.Blueprint) {
		table.Text("openai_api_key").Nullable()
	})
}
