package mcpservers

import (
	"context"

	"go.laravel.com/web"
)

type chatKey struct{}

// FromChat marks a call that the chat inside Floki makes, which has the user's browser session. A call over /mcp
// with a key has none.
func FromChat(ctx context.Context, r *web.Request) context.Context {
	return context.WithValue(ctx, chatKey{}, r)
}

// chatRequest is the browser request of a call from the chat, or nil for a call over /mcp.
func chatRequest(ctx context.Context) *web.Request {
	r, _ := ctx.Value(chatKey{}).(*web.Request)

	return r
}

type confirmedKey struct{}

// Confirmed marks the call that applies a change the user confirmed on its card.
func Confirmed(ctx context.Context) context.Context {
	return context.WithValue(ctx, confirmedKey{}, true)
}

func confirmed(ctx context.Context) bool {
	ok, _ := ctx.Value(confirmedKey{}).(bool)

	return ok
}
