package assistant

import (
	"context"
	"sync"

	"go.laravel.com/ai"
	"go.laravel.com/crypt"
	"go.laravel.com/model"

	"app/deepseek"
	"app/models"
	"app/services"
)

// fellBack remembers the users whose last answer came from DeepSeek because their own model couldn't be reached.
var fellBack sync.Map

func secret(value *crypt.Encrypted[string]) string {
	if value == nil {
		return ""
	}

	return value.Value
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// Setting is the user's AI setting, or nil when none is saved.
func Setting(ctx context.Context) (*models.AISetting, error) {
	found, err := model.Query[models.AISetting]().WhereEq("user_id", models.CurrentUser(ctx).ID).Limit(1).Get(ctx)
	if err != nil || len(found) == 0 {
		return nil, err
	}

	return &found[0], nil
}

// Provider is the model that answers the user's assistant: the one in their AI settings, or DeepSeek from the
// environment when none is saved. Nil means there's none.
func Provider(ctx context.Context) *deepseek.Provider {
	fromEnv := services.From(ctx).DeepSeek

	setting, err := Setting(ctx)
	if err != nil || setting == nil || setting.Provider != "openai" || derefString(setting.BaseURL) == "" {
		return fromEnv
	}

	userID := models.CurrentUser(ctx).ID
	provider := deepseek.Provider{
		BaseURL:            derefString(setting.BaseURL),
		Model:              derefString(setting.Model),
		APIKey:             secret(setting.APIKey),
		AccessClientID:     secret(setting.AccessClientID),
		AccessClientSecret: secret(setting.AccessClientSecret),
		Compatible:         true,
	}
	if provider.Model == "" {
		provider.Model = "qwen3:14b"
	}
	if setting.Fallback && fromEnv != nil {
		provider.Fallback = fromEnv
		provider.OnFallback = func() { fellBack.Store(userID, true) }
	}

	return &provider
}

// Target is the provider as the AI SDK takes it.
func Target(provider deepseek.Provider) ai.ProviderTarget {
	return ai.Custom(provider)
}
