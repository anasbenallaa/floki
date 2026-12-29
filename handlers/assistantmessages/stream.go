package assistantmessages

import (
	"errors"
	"log/slog"
	"net/http"

	"go.laravel.com/ai"
	"go.laravel.com/web"

	"app/assistant"
)

// Stream answers a message as server-sent events: each piece of the answer as the model writes it, the tools as
// they start, and the conversation at the end.
func Stream(r *web.Request) *web.Response {
	provider := assistant.Provider(r)
	if provider == nil {
		return problem(http.StatusServiceUnavailable, "The assistant isn't configured. Set DEEPSEEK_API_KEY.")
	}

	form, err := r.Validate[SendMessage]()
	if err != nil {
		return web.Fail(err)
	}

	return web.EventStream{WithoutEndEvent: true, Stream: func(send func(web.Event) error) error {
		err := assistant.Stream(r, assistant.Target(*provider), form.ConversationID, form.Message, func(event assistant.StreamEvent) error {
			return send(web.Event{Name: event.Type, Data: event})
		})
		if _, ok := errors.AsType[*ai.ConversationNotFoundError](err); ok || errors.Is(err, assistant.ErrNotFound) {
			return send(web.Event{Name: "error", Data: map[string]string{"message": "This conversation wasn't found."}})
		}
		if err != nil {
			slog.ErrorContext(r, "the assistant couldn't answer", "error", err)

			return send(web.Event{Name: "error", Data: map[string]string{
				"message": "The assistant couldn't answer. Nothing was added to the books. Try again.",
			}})
		}

		return nil
	}}.Response()
}
