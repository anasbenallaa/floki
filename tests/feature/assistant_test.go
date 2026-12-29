package feature_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// fakeDeepSeek stands in for DeepSeek: it gives its answers in turn, and keeps what it was sent.
type fakeDeepSeek struct {
	mu      sync.Mutex
	answers []string
	sent    []string
}

func (f *fakeDeepSeek) app(t *testing.T) *laraveltest.Client {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		f.mu.Lock()
		defer f.mu.Unlock()
		f.sent = append(f.sent, string(body))
		if len(f.answers) == 0 {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}
		if strings.Contains(string(body), `"stream":true`) {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, streamed(f.answers[0]))
		} else {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, f.answers[0])
		}
		f.answers = f.answers[1:]
	}))
	t.Cleanup(server.Close)

	return tests.New(t, laraveltest.Env(map[string]string{
		"DEEPSEEK_API_KEY": "test-key", "DEEPSEEK_BASE_URL": server.URL,
	}))
}

func saying(text string) string {
	return answerWith(map[string]any{"role": "assistant", "content": text})
}

func calling(name string, arguments map[string]any) string {
	encoded, _ := json.Marshal(arguments)

	return answerWith(map[string]any{"role": "assistant", "content": "", "tool_calls": []any{map[string]any{
		"id": "call_" + name, "type": "function",
		"function": map[string]any{"name": name, "arguments": string(encoded)},
	}}})
}

func answerWith(message map[string]any) string {
	encoded, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": message}}})

	return string(encoded)
}

type chatReply struct {
	Configured     bool   `json:"configured"`
	ConversationID string `json:"conversation_id"`
	Messages       []struct {
		Role string `json:"role"`
		Text string `json:"text"`
	} `json:"messages"`
	Proposals []proposalReply `json:"proposals"`
}

type proposalReply struct {
	ID     int64                 `json:"id"`
	Status models.ProposalStatus `json:"status"`
	Error  *string               `json:"error"`
	Lines  []struct {
		Label string `json:"label"`
		Value string `json:"value"`
	} `json:"lines"`
}

func decodeReply[T any](t *testing.T, res *webtest.Response) T {
	t.Helper()

	var reply T
	if res.Status != http.StatusOK {
		t.Fatalf("answered %d: %s", res.Status, res.Body)
	}
	if err := json.Unmarshal([]byte(res.Body), &reply); err != nil {
		t.Fatalf("%v: %s", err, res.Body)
	}

	return reply
}

func expense(account models.Account, date string) map[string]any {
	return map[string]any{
		"type": "out", "date": date, "account_id": account.ID, "amount": 25.5, "category": "software",
		"counterparty": "OpenAI",
	}
}

func confirmation(id int64) string {
	return "/assistant/proposals/" + strconv.FormatInt(id, 10) + "/confirmation"
}

func TestTheAssistantNeedsALogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/assistant").AssertRedirect("/login")
	client.PostJSON("/assistant/messages", map[string]any{"message": "Salam"}).AssertUnauthorized()
	client.PostJSON("/assistant/proposals/1/confirmation", nil).AssertUnauthorized()
	client.DeleteJSON("/assistant/proposals/1").AssertUnauthorized()
}

func TestTheAssistantSaysWhenItIsNotConfigured(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	if reply := decodeReply[chatReply](t, browser.Get("/assistant")); reply.Configured {
		t.Error("there's an assistant without a key")
	}
	res := browser.PostJSON("/assistant/messages", map[string]any{"message": "Salam"})
	if res.Status != http.StatusServiceUnavailable || !strings.Contains(res.Body, "DEEPSEEK_API_KEY") {
		t.Errorf("answered %d: %s", res.Status, res.Body)
	}
	browser.Get("/dashboard").AssertOK()
}

func TestTheAssistantReadsTheBooksWithTheMCPTools(t *testing.T) {
	deepSeek := &fakeDeepSeek{answers: []string{
		calling("revenue-summary", map[string]any{"organization": "llc", "year": 2026}),
		saying("Revenue dyal 2026 howa 1200.00 USD."),
	}}
	client := deepSeek.app(t)
	user, _, _ := llcOwner(client)
	browser := client.ActingAs(&user)

	reply := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "chhal revenu?"}))
	if len(reply.Messages) != 2 || reply.Messages[1].Text != "Revenue dyal 2026 howa 1200.00 USD." {
		t.Fatalf("the messages are %+v", reply.Messages)
	}
	if len(deepSeek.sent) != 2 || !strings.Contains(deepSeek.sent[1], `\"revenue\":1200`) ||
		!strings.Contains(deepSeek.sent[0], `"thinking":{"type":"disabled"}`) {
		t.Errorf("DeepSeek got %v", deepSeek.sent)
	}

	// The conversation is there on the next visit, and only for its user.
	if saved := decodeReply[chatReply](t, browser.Get("/assistant")); saved.ConversationID != reply.ConversationID ||
		len(saved.Messages) != 2 {
		t.Errorf("the history is %+v", saved)
	}
	other := client.Create(factories.User)
	if theirs := decodeReply[chatReply](t, client.ActingAs(&other).Get("/assistant")); len(theirs.Messages) != 0 {
		t.Errorf("someone else sees %+v", theirs)
	}
	client.ActingAs(&other).PostJSON("/assistant/messages",
		map[string]any{"message": "hi", "conversation_id": reply.ConversationID}).AssertNotFound()
}

func TestATransactionFromTheChatIsSavedOnlyOnceConfirmed(t *testing.T) {
	deepSeek := &fakeDeepSeek{}
	client := deepSeek.app(t)
	user, _, account := llcOwner(client)
	deepSeek.answers = []string{
		calling("create-transaction", expense(account, "2026-03-12")), saying("Wrrek 3la Confirm."),
		saying("Mazal."),
	}
	browser := client.ActingAs(&user)

	reply := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "zid 25.5"}))
	if len(reply.Proposals) != 1 || reply.Proposals[0].Status != models.ProposalPending || countTransactions(t, client) != 1 {
		t.Fatalf("got %+v with %d transactions", reply.Proposals, countTransactions(t, client))
	}
	card := ""
	for _, line := range reply.Proposals[0].Lines {
		card += line.Label + "=" + line.Value + ";"
	}
	for _, expected := range []string{"Type=Money out;", "Date=12 Mar 2026;", "Amount=25.50 USD;", "Account=Wise USD;",
		"Name=OpenAI;", "Dirham rate=1 USD = "} {
		if !strings.Contains(card, expected) {
			t.Errorf("the card %q lacks %q", card, expected)
		}
	}

	// Saying yes in words saves nothing.
	next := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages",
		map[string]any{"message": "iyeh", "conversation_id": reply.ConversationID}))
	if next.Proposals[0].Status != models.ProposalPending || countTransactions(t, client) != 1 {
		t.Fatalf("got %+v", next.Proposals)
	}

	other := client.Create(factories.User)
	client.ActingAs(&other).PostJSON(confirmation(reply.Proposals[0].ID), nil).AssertNotFound()

	for range 2 {
		saved := decodeReply[proposalReply](t, browser.PostJSON(confirmation(reply.Proposals[0].ID), nil))
		if saved.Status != models.ProposalSaved {
			t.Fatalf("got %+v", saved)
		}
	}
	if count := countTransactions(t, client); count != 2 {
		t.Fatalf("there are %d transactions", count)
	}
	added, err := model.Query[models.Transaction]().WhereEq("amount", 2550).Count(client.Context())
	if err != nil || added != 1 {
		t.Errorf("added %d, %v", added, err)
	}
}

func TestACancelledTransactionIsNotSaved(t *testing.T) {
	deepSeek := &fakeDeepSeek{}
	client := deepSeek.app(t)
	user, _, account := llcOwner(client)
	deepSeek.answers = []string{calling("create-transaction", expense(account, "2026-03-12")), saying("Ok.")}
	browser := client.ActingAs(&user)

	reply := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "zid 25.5"}))
	id := reply.Proposals[0].ID
	cancelled := decodeReply[proposalReply](t, browser.DeleteJSON("/assistant/proposals/"+strconv.FormatInt(id, 10)))
	confirmed := decodeReply[proposalReply](t, browser.PostJSON(confirmation(id), nil))

	if cancelled.Status != models.ProposalCancelled || confirmed.Status != models.ProposalCancelled ||
		countTransactions(t, client) != 1 {
		t.Errorf("got %s then %s", cancelled.Status, confirmed.Status)
	}
}

func TestTheAssistantRefusesALockedMonth(t *testing.T) {
	deepSeek := &fakeDeepSeek{}
	client := deepSeek.app(t)
	user, llc, account := llcOwner(client)
	lock := func(month int) {
		_, _, err := model.FirstOrCreate[models.LockedMonth](client.Context(),
			db.Values{"organization_id": llc.ID, "year": 2026, "month": month}, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	lock(2)
	deepSeek.answers = []string{
		calling("create-transaction", expense(account, "2026-02-12")), saying("Chher msdoud."),
		calling("create-transaction", expense(account, "2026-03-12")), saying("Confirmi."),
	}
	browser := client.ActingAs(&user)

	refused := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages", map[string]any{"message": "zid f February"}))
	if len(refused.Proposals) != 0 || !strings.Contains(deepSeek.sent[1], "This month is locked") {
		t.Fatalf("got %+v, sent %s", refused.Proposals, deepSeek.sent[1])
	}

	// A month that's locked while the card waits refuses it too.
	reply := decodeReply[chatReply](t, browser.PostJSON("/assistant/messages",
		map[string]any{"message": "zid f March", "conversation_id": refused.ConversationID}))
	lock(3)
	failed := decodeReply[proposalReply](t, browser.PostJSON(confirmation(reply.Proposals[0].ID), nil))

	if failed.Status != models.ProposalFailed || failed.Error == nil || !strings.Contains(*failed.Error, "locked") ||
		countTransactions(t, client) != 1 {
		t.Errorf("got %+v", failed)
	}
}

func TestTheAssistantAnswersWhenDeepSeekFails(t *testing.T) {
	client := (&fakeDeepSeek{}).app(t)
	user := client.Create(factories.User)

	res := client.ActingAs(&user).PostJSON("/assistant/messages", map[string]any{"message": "Salam"})
	if res.Status != http.StatusBadGateway || strings.Contains(res.Body, "test-key") {
		t.Errorf("answered %d: %s", res.Status, res.Body)
	}
}

// streamed turns an answer into the server-sent events of a streamed answer, a few characters at a time.
func streamed(answer string) string {
	var message struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				ToolCalls []any  `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	_ = json.Unmarshal([]byte(answer), &message)
	var out strings.Builder
	event := func(delta map[string]any, finish any) {
		encoded, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": delta, "finish_reason": finish}}})
		out.WriteString("data: " + string(encoded) + "\n\n")
	}
	if len(message.Choices) > 0 {
		choice := message.Choices[0].Message
		run := []rune(choice.Content)
		for i := 0; i < len(run); i += 4 {
			event(map[string]any{"content": string(run[i:min(i+4, len(run))])}, nil)
		}
		for i, call := range choice.ToolCalls {
			c := call.(map[string]any)
			function := c["function"].(map[string]any)
			arguments := function["arguments"].(string)
			event(map[string]any{"tool_calls": []any{map[string]any{"index": i, "id": c["id"],
				"function": map[string]any{"name": function["name"], "arguments": arguments[:len(arguments)/2]}}}}, nil)
			event(map[string]any{"tool_calls": []any{map[string]any{"index": i,
				"function": map[string]any{"arguments": arguments[len(arguments)/2:]}}}}, nil)
		}
	}
	event(map[string]any{}, "stop")
	out.WriteString("data: [DONE]\n\n")

	return out.String()
}
