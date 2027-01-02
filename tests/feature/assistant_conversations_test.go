package feature_test

import (
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/db"

	"app/mcpservers"

	"app/database/factories"
)

type conversationsReply struct {
	chatReply
	Title         string `json:"title"`
	Conversations []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"conversations"`
}

func titles(reply conversationsReply) []string {
	list := []string{}
	for _, c := range reply.Conversations {
		list = append(list, c.Title)
	}

	return list
}

func TestTheChatHasOnlyTheToolsOfTheMCPServer(t *testing.T) {
	deepSeek := &fakeDeepSeek{answers: []string{saying("Salam")}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)

	decodeReply[chatReply](t, client.ActingAs(&user).PostJSON("/assistant/messages", map[string]any{"message": "Salam"}))

	var sent struct {
		Tools []struct {
			Function struct {
				Name string `json:"name"`
			} `json:"function"`
		} `json:"tools"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(deepSeek.sent[0]), &sent); err != nil {
		t.Fatal(err)
	}

	mcpTools := []string{"mcp_list_servers", "mcp_list_tools", "mcp_call"}
	for _, tool := range mcpservers.Floki().Tools {
		mcpTools = append(mcpTools, mcp.ToolName(tool))
	}

	chatTools := []string{}
	for _, tool := range sent.Tools {
		chatTools = append(chatTools, tool.Function.Name)
	}
	slices.Sort(chatTools)
	slices.Sort(mcpTools)
	if len(mcpTools) == 0 || !slices.Equal(chatTools, mcpTools) {
		t.Errorf("the chat has %v, the MCP server %v", chatTools, mcpTools)
	}
	if len(sent.Messages) == 0 || !strings.Contains(sent.Messages[0].Content, "only do what your tools do") {
		t.Errorf("the instructions don't limit the assistant to its tools: %+v", sent.Messages)
	}
}

func TestConversationsAreListedRenamedAndDeletedForTheirUserOnly(t *testing.T) {
	deepSeek := &fakeDeepSeek{answers: []string{saying("Salam"), saying("Labas"), saying("Bikhir")}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	first := decodeReply[conversationsReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "Chhal revenu had l3am?"}))
	second := decodeReply[conversationsReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "Werrini akhir facture"}))
	if first.ConversationID == second.ConversationID {
		t.Fatal("a new chat continued the last one")
	}
	if second.Title != "Werrini akhir facture" {
		t.Errorf("the title is %q", second.Title)
	}
	if got := titles(second); !slices.Equal(got, []string{"Werrini akhir facture", "Chhal revenu had l3am?"}) {
		t.Errorf("the conversations are %v", got)
	}

	// A new conversation is empty but still lists the past ones, and an old one opens again.
	fresh := decodeReply[conversationsReply](t, browser.Get("/assistant?new=1"))
	if fresh.ConversationID != "" || len(fresh.Messages) != 0 || len(fresh.Conversations) != 2 {
		t.Errorf("the new chat is %+v", fresh)
	}
	old := decodeReply[conversationsReply](t, browser.Get("/assistant?conversation="+first.ConversationID))
	if old.ConversationID != first.ConversationID || len(old.Messages) != 2 {
		t.Errorf("the old chat is %+v", old)
	}

	renamed := decodeReply[conversationsReply](t, browser.PatchJSON("/assistant/conversations/"+first.ConversationID,
		map[string]any{"title": "Revenu 2026"}))
	if !slices.Contains(titles(renamed), "Revenu 2026") {
		t.Errorf("after renaming: %v", titles(renamed))
	}

	other := client.Create(factories.User)
	stranger := client.ActingAs(&other)
	stranger.Get("/assistant?conversation=" + first.ConversationID).AssertNotFound()
	stranger.PatchJSON("/assistant/conversations/"+first.ConversationID, map[string]any{"title": "Mine"}).AssertNotFound()
	stranger.DeleteJSON("/assistant/conversations/" + first.ConversationID).AssertNotFound()
	if theirs := decodeReply[conversationsReply](t, stranger.Get("/assistant?new=1")); len(theirs.Conversations) != 0 {
		t.Errorf("someone else sees %v", titles(theirs))
	}

	deleted := decodeReply[conversationsReply](t, browser.DeleteJSON("/assistant/conversations/"+second.ConversationID))
	if !slices.Equal(titles(deleted), []string{"Revenu 2026"}) {
		t.Errorf("after deleting: %v", titles(deleted))
	}
	browser.Get("/assistant?conversation=" + second.ConversationID).AssertNotFound()

	browser.Get("/ai").AssertOK()
	client.Get("/ai").AssertRedirect("/login")
}

func TestDeletingAConversationKeepsTheTransactionsConfirmedFromIt(t *testing.T) {
	deepSeek := &fakeDeepSeek{}
	client := deepSeek.app(t)
	user, _, account := llcOwner(client)
	deepSeek.answers = []string{calling("create-transaction", expense(account, "2026-03-12")), saying("Confirmi.")}
	browser := client.ActingAs(&user)

	reply := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "zid 25.5"}))
	browser.PostJSON(confirmation(reply.Proposals[0].ID), nil).AssertOK()
	browser.DeleteJSON("/assistant/conversations/" + reply.ConversationID).AssertOK()

	if count := countTransactions(t, client); count != 2 {
		t.Errorf("there are %d transactions", count)
	}
	left, err := db.Table("assistant_proposals").WhereEq("conversation_id", reply.ConversationID).Count(client.Context())
	if err != nil || left != 0 {
		t.Errorf("%d cards left, %v", left, err)
	}
}
