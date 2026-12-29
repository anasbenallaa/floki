package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestTheChatAsksToUnlockTheBuckets(t *testing.T) {
	deepSeek := &fakeDeepSeek{answers: []string{
		calling("list-buckets", map[string]any{}),
		saying("Unlock the buckets with the form."),
	}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)

	reply := decodeReply[map[string]any](t, client.ActingAs(&user).PostJSON("/assistant/messages", map[string]any{"message": "Show my buckets"}))
	if reply["unlock"] == nil {
		t.Errorf("the chat didn't ask to unlock: %v", reply)
	}

	browser := client.ActingAs(&user)
	browser.Post("/vault/unlock", url.Values{"password": {"password"}})
	deepSeek.answers = []string{calling("list-buckets", map[string]any{}), saying("Here.")}
	reply = decodeReply[map[string]any](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "Show my buckets"}))
	if reply["unlock"] != nil {
		t.Errorf("the chat still asks to unlock after unlocking: %v", reply["unlock"])
	}
	if len(deepSeek.sent) > 0 && strings.Contains(deepSeek.sent[len(deepSeek.sent)-1], "\"locked\":true") {
		t.Errorf("the buckets stayed locked after unlocking")
	}
}

func TestTheChatStreamsItsAnswer(t *testing.T) {
	deepSeek := &fakeDeepSeek{answers: []string{saying("Salam, labas?")}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)

	res := client.ActingAs(&user).PostJSON("/assistant/messages/stream", map[string]any{"message": "Salam"})
	if res.Status != 200 || !strings.Contains(res.Body, "event: done") || !strings.Contains(res.Body, "Salam, labas?") {
		t.Errorf("the stream answered %d: %s", res.Status, res.Body)
	}
}

func TestAChatWriteWaitsForItsCard(t *testing.T) {
	deepSeek := &fakeDeepSeek{answers: []string{
		calling("add-expense", map[string]any{"name": "Internet", "amount": 300, "month": 3, "confirm": true}),
		saying("Check the card and press Confirm."),
	}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)

	reply := decodeReply[chatReply](t, client.ActingAs(&user).PostJSON("/assistant/messages", map[string]any{"message": "Zid internet 300"}))
	if len(reply.Proposals) != 1 || reply.Proposals[0].Status != "pending" {
		t.Fatalf("the chat answered %+v", reply)
	}

	confirmed := decodeReply[proposalReply](t, client.ActingAs(&user).PostJSON(
		"/assistant/proposals/"+strconv.FormatInt(reply.Proposals[0].ID, 10)+"/confirmation", map[string]any{}))
	if confirmed.Status != "saved" {
		t.Errorf("confirming answered %+v", confirmed)
	}
	sheets, _ := model.Query[models.ExpenseSheet]().Get(client.Context())
	if len(sheets) != 1 || len(sheets[0].Lines.V) != 1 || sheets[0].Lines.V[0].Amounts[2] != 30000 {
		t.Errorf("the confirmed expense is %+v", sheets)
	}
}
