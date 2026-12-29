// Package aisettings has the settings page that chooses the model of the assistant.
package aisettings

import (
	"context"
	"os"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/assistant"
	"app/deepseek"
	"app/models"
	"app/services"
)

type SaveAISettings struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"base_url"`
	Model    string `json:"model"`
	// Secrets are replaced when filled in, and cleared when their clear flag is set. Empty keeps what is saved.
	APIKey             string `json:"api_key"`
	AccessClientID     string `json:"access_client_id"`
	AccessClientSecret string `json:"access_client_secret"`
	ClearAPIKey        bool   `json:"clear_api_key"`
	ClearAccess        bool   `json:"clear_access"`
	// OpenAIAPIKey is the OpenAI key for voice (Whisper). Empty keeps the saved one.
	OpenAIAPIKey      string `json:"openai_api_key"`
	ClearOpenAIAPIKey bool   `json:"clear_openai_api_key"`
	Fallback          bool   `json:"fallback"`
}

func (f *SaveAISettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Provider, rule.Required, rule.In("deepseek", "openai")),
		rule.Field(&f.BaseURL, rule.When(f.Provider == "openai", rule.Required), rule.Max(255), rule.StartsWith("http://", "https://")).Label("base URL"),
		rule.Field(&f.Model, rule.Max(100)),
		rule.Field(&f.APIKey, rule.Max(500)),
		rule.Field(&f.AccessClientID, rule.Max(500)),
		rule.Field(&f.AccessClientSecret, rule.Max(500)),
		rule.Field(&f.OpenAIAPIKey, rule.Max(500)).Label("OpenAI API key"),
	)
}

func saved(value *crypt.Encrypted[string]) bool {
	return value != nil && value.Value != ""
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// Edit shows the settings, without any secret.
func Edit(r *web.Request) *web.Response {
	setting, err := assistant.Setting(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"provider": "deepseek", "baseUrl": "", "model": "", "fallback": true,
		"hasApiKey": false, "hasAccessToken": false, "hasAccessClientSecret": false, "hasOpenAIApiKey": false,
		"openAIConfigured":   strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) != "",
		"deepseekConfigured": services.From(r).DeepSeek != nil,
	}
	if setting != nil {
		props["provider"] = setting.Provider
		props["baseUrl"] = text(setting.BaseURL)
		props["model"] = text(setting.Model)
		props["fallback"] = setting.Fallback
		props["hasApiKey"] = saved(setting.APIKey)
		props["hasAccessToken"] = saved(setting.AccessClientID) || saved(setting.AccessClientSecret)
		props["hasAccessClientSecret"] = saved(setting.AccessClientSecret)
		props["hasOpenAIApiKey"] = saved(setting.OpenaiAPIKey)
	}

	head.Merge(r, head.Head{Title: "AI"})

	return inertia.Render("settings/AI", props)
}

func encrypted(ctx *web.Request, value string) (*crypt.Encrypted[string], error) {
	if value == "" {
		return nil, nil
	}
	e := crypt.NewEncrypted(value)

	return &e, nil
}

// Update saves the settings of the signed-in user.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SaveAISettings]()
	if err != nil {
		return web.Fail(err)
	}

	setting, err := assistant.Setting(r)
	if err != nil {
		return web.Fail(err)
	}
	if setting == nil {
		setting = &models.AISetting{UserID: models.CurrentUser(r).ID, Fallback: true}
	}

	setting.Provider = form.Provider
	setting.BaseURL = optional(strings.TrimRight(strings.TrimSpace(form.BaseURL), "/"))
	setting.Model = optional(strings.TrimSpace(form.Model))
	setting.Fallback = form.Fallback

	if form.ClearAPIKey {
		setting.APIKey = nil
	} else if form.APIKey != "" {
		if setting.APIKey, err = encrypted(r, form.APIKey); err != nil {
			return web.Fail(err)
		}
	}
	if form.ClearOpenAIAPIKey {
		setting.OpenaiAPIKey = nil
	} else if key := strings.TrimSpace(form.OpenAIAPIKey); key != "" {
		if setting.OpenaiAPIKey, err = encrypted(r, key); err != nil {
			return web.Fail(err)
		}
	}
	if form.ClearAccess {
		setting.AccessClientID, setting.AccessClientSecret = nil, nil
	} else {
		if form.AccessClientID != "" {
			if setting.AccessClientID, err = encrypted(r, form.AccessClientID); err != nil {
				return web.Fail(err)
			}
		}
		if form.AccessClientSecret != "" {
			if setting.AccessClientSecret, err = encrypted(r, form.AccessClientSecret); err != nil {
				return web.Fail(err)
			}
		}
	}

	var err2 error
	if setting.ID == 0 {
		err2 = model.Create(r, setting)
	} else {
		err2 = model.Save(r, setting)
	}
	if err2 != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "AI settings saved")

	return web.Redirect("/settings/ai")
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

// Test tries the settings in the form, with the saved secrets when the form leaves them empty.
func Test(r *web.Request) *web.Response {
	form, err := r.Validate[SaveAISettings]()
	if err != nil {
		return web.Fail(err)
	}

	var provider *deepseek.Provider
	if form.Provider == "openai" {
		provider = &deepseek.Provider{BaseURL: strings.TrimRight(strings.TrimSpace(form.BaseURL), "/"),
			Model: strings.TrimSpace(form.Model), APIKey: form.APIKey, AccessClientID: form.AccessClientID,
			AccessClientSecret: form.AccessClientSecret, Compatible: true}
		if provider.Model == "" {
			provider.Model = "qwen3:14b"
		}
		setting, err := assistant.Setting(r)
		if err != nil {
			return web.Fail(err)
		}
		if setting != nil {
			if provider.APIKey == "" && !form.ClearAPIKey && setting.APIKey != nil {
				provider.APIKey = setting.APIKey.Value
			}
			if provider.AccessClientID == "" && !form.ClearAccess && setting.AccessClientID != nil {
				provider.AccessClientID = setting.AccessClientID.Value
			}
			if provider.AccessClientSecret == "" && !form.ClearAccess && setting.AccessClientSecret != nil {
				provider.AccessClientSecret = setting.AccessClientSecret.Value
			}
		}
	} else {
		provider = services.From(r).DeepSeek
	}
	if provider == nil {
		return web.JSON(map[string]any{"ok": false, "message": "DeepSeek isn't configured. Set DEEPSEEK_API_KEY."})
	}

	ctx, cancel := context.WithTimeout(r, 20*time.Second)
	defer cancel()
	if err := provider.Check(ctx); err != nil {
		return web.JSON(map[string]any{"ok": false, "message": err.Error()})
	}

	return web.JSON(map[string]any{"ok": true, "message": "Connected to " + provider.Model + "."})
}
