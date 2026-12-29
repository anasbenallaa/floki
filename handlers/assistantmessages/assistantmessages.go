package assistantmessages

import (
	"errors"
	"log/slog"
	"net/http"

	"go.laravel.com/ai"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/assistant"
	"app/services"
)

type SendMessage struct {
	Message        string `json:"message"`
	ConversationID string `json:"conversation_id"`
}

func (f *SendMessage) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Message, rule.Required, rule.Max(2000)),
		rule.Field(&f.ConversationID, rule.Max(36)),
	), nil
}

func Store(r *web.Request) *web.Response {
	provider := services.From(r).Assistant
	if provider == nil {
		return problem(http.StatusServiceUnavailable, "The assistant isn't configured. Set DEEPSEEK_API_KEY.")
	}

	form, err := r.Validate[SendMessage]()
	if err != nil {
		return web.Fail(err)
	}

	chat, err := assistant.Send(r, *provider, form.ConversationID, form.Message)
	if _, ok := errors.AsType[*ai.ConversationNotFoundError](err); ok || errors.Is(err, assistant.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		slog.ErrorContext(r, "the assistant couldn't answer", "error", err)

		return problem(http.StatusBadGateway, "The assistant couldn't answer. Nothing was added to the books. Try again.")
	}

	return web.JSON(chat)
}

func problem(status int, message string) *web.Response {
	response := web.JSON(map[string]string{"message": message})
	response.Status = status

	return response
}
