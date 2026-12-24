// Package assistant shows the chat with the assistant.
package assistant

import (
	"go.laravel.com/web"

	chats "app/assistant"
	"app/services"
)

// Show is the last conversation, and whether the assistant has a key to answer with.
func Show(r *web.Request) *web.Response {
	chat, err := chats.Latest(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Configured bool `json:"configured"`
		chats.Chat
	}{services.From(r).Assistant != nil, chat})
}
