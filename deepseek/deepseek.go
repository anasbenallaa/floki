// Package deepseek is the AI provider of the assistant.
package deepseek

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/ai"
)

const providerName = "deepseek"

// Provider speaks to DeepSeek. The OpenAI-compatible provider of the AI SDK leaves DeepSeek's thinking
// mode on, which refuses a tool's result unless the reasoning is sent back, and the SDK doesn't send it. So this one
// turns thinking off.
type Provider struct {
	BaseURL, APIKey, Model string
	// Compatible is an OpenAI-compatible server, like Ollama, instead of DeepSeek.
	Compatible bool
	// AccessClientID and AccessClientSecret are a Cloudflare Access service token, when the server is behind one.
	AccessClientID, AccessClientSecret string
	// Fallback answers instead when this provider can't be reached, if it is set.
	Fallback *Provider
	// OnFallback is called when the fallback answers.
	OnFallback func()
}

func (d Provider) name() string {
	if d.Compatible {
		return "openai-compatible"
	}

	return providerName
}

func (d Provider) authorize(request *http.Request) {
	if d.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+d.APIKey)
	}
	if d.AccessClientID != "" {
		request.Header.Set("CF-Access-Client-Id", d.AccessClientID)
		request.Header.Set("CF-Access-Client-Secret", d.AccessClientSecret)
	}
}

// unreachable is a provider that couldn't be reached, or that failed on its side, which the fallback may answer.
func unreachable(err error) bool {
	var problem *ai.ProviderError
	if !errors.As(err, &problem) {
		return false
	}

	return problem.Status == 0 || problem.Status >= 500 || problem.Status == http.StatusTooManyRequests
}

var thinkBlock = regexp.MustCompile(`(?s)<think>.*?</think>`)

// stripThink removes the thinking that a model like Qwen3 writes between <think> and </think>.
func stripThink(text string) string {
	text = thinkBlock.ReplaceAllString(text, "")
	if _, after, found := strings.Cut(text, "</think>"); found {
		text = after
	}

	return text
}

var client = &http.Client{Timeout: 90 * time.Second}

func (Provider) Name() string { return providerName }

func (d Provider) DefaultModel(model ai.Model) string { return d.Model }

// StreamText asks DeepSeek for the answer as server-sent events, so the chat can show it as it is written.
func (d Provider) streamText(ctx context.Context, req ai.TextRequest) iter.Seq2[ai.StreamChunk, error] {
	return func(yield func(ai.StreamChunk, error) bool) {
		body := d.body(req)
		body["stream"] = true

		encoded, err := json.Marshal(body)
		if err != nil {
			yield(ai.StreamChunk{}, err)
			return
		}

		request, err := http.NewRequestWithContext(ctx, http.MethodPost,
			strings.TrimRight(d.BaseURL, "/")+"/chat/completions", bytes.NewReader(encoded))
		if err != nil {
			yield(ai.StreamChunk{}, err)
			return
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "text/event-stream")
		d.authorize(request)

		response, err := client.Do(request)
		if err != nil {
			yield(ai.StreamChunk{}, &ai.ProviderError{Provider: d.name(), Message: err.Error(), Err: err})
			return
		}
		defer response.Body.Close()

		if response.StatusCode != http.StatusOK {
			yield(ai.StreamChunk{}, &ai.ProviderError{
				Provider: d.name(), Status: response.StatusCode, Message: http.StatusText(response.StatusCode),
			})
			return
		}

		type partial struct {
			id, name, arguments string
		}
		calls := map[int]*partial{}
		var order []int
		finish := ai.FinishStop
		var id, model string
		var usage ai.Usage

		scanner := bufio.NewScanner(response.Body)
		scanner.Buffer(make([]byte, 0, 64<<10), 8<<20)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			data, ok := strings.CutPrefix(line, "data:")
			if !ok {
				continue
			}
			data = strings.TrimSpace(data)
			if data == "[DONE]" {
				break
			}

			var event struct {
				ID      string `json:"id"`
				Model   string `json:"model"`
				Choices []struct {
					FinishReason string `json:"finish_reason"`
					Delta        struct {
						Content   *string `json:"content"`
						ToolCalls []struct {
							Index    int    `json:"index"`
							ID       string `json:"id"`
							Function struct {
								Name      string `json:"name"`
								Arguments string `json:"arguments"`
							} `json:"function"`
						} `json:"tool_calls"`
					} `json:"delta"`
				} `json:"choices"`
				Usage *struct {
					PromptTokens     uint64 `json:"prompt_tokens"`
					CompletionTokens uint64 `json:"completion_tokens"`
				} `json:"usage"`
			}
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				yield(ai.StreamChunk{}, &ai.ProviderError{Provider: d.name(), Message: "the answer couldn't be read"})
				return
			}
			if event.ID != "" {
				id = event.ID
			}
			if event.Model != "" {
				model = event.Model
			}
			if event.Usage != nil {
				usage = ai.Usage{InputTokens: event.Usage.PromptTokens, OutputTokens: event.Usage.CompletionTokens}
			}
			if len(event.Choices) == 0 {
				continue
			}

			choice := event.Choices[0]
			if choice.Delta.Content != nil && *choice.Delta.Content != "" {
				if !yield(ai.StreamChunk{Kind: ai.ChunkTextDelta, Delta: *choice.Delta.Content}, nil) {
					return
				}
			}
			for _, call := range choice.Delta.ToolCalls {
				current, seen := calls[call.Index]
				if !seen {
					current = &partial{}
					calls[call.Index] = current
					order = append(order, call.Index)
				}
				if call.ID != "" {
					current.id = call.ID
				}
				if call.Function.Name != "" {
					current.name = call.Function.Name
				}
				current.arguments += call.Function.Arguments
			}
			switch choice.FinishReason {
			case "length":
				finish = ai.FinishLength
			case "tool_calls":
				finish = ai.FinishToolCalls
			}
		}
		if err := scanner.Err(); err != nil {
			yield(ai.StreamChunk{}, &ai.ProviderError{Provider: d.name(), Message: err.Error(), Err: err})
			return
		}

		for _, index := range order {
			call := calls[index]
			finish = ai.FinishToolCalls
			if !yield(ai.StreamChunk{Kind: ai.ChunkToolCall, ToolCall: &ai.ToolCall{
				ID: call.id, Name: call.name,
				Arguments: jsontext.Value(cmp.Or(strings.TrimSpace(call.arguments), "{}")),
			}}, nil) {
				return
			}
		}

		yield(ai.StreamChunk{Kind: ai.ChunkUsage, Usage: &usage}, nil)
		yield(ai.StreamChunk{
			Kind: ai.ChunkFinish, FinishReason: finish, ResponseID: id, Model: cmp.Or(model, d.Model),
		}, nil)
	}
}

type chatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []chatCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type chatCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func (d Provider) messages(req ai.TextRequest) []chatMessage {
	instructions := req.Instructions
	if d.Compatible {
		instructions += "\n/no_think"
	}
	sent := []chatMessage{{Role: "system", Content: instructions}}
	for _, message := range req.Messages {
		switch message.Role {
		case ai.RoleTool:
			for _, result := range message.ToolResults() {
				sent = append(sent, chatMessage{Role: "tool", ToolCallID: result.CallID, Content: string(result.Output)})
			}
		default:
			next := chatMessage{Role: string(message.Role), Content: message.Text()}
			for _, call := range message.ToolCalls() {
				encoded := chatCall{ID: call.ID, Type: "function"}
				encoded.Function.Name, encoded.Function.Arguments = call.Name, string(call.Arguments)
				next.ToolCalls = append(next.ToolCalls, encoded)
			}
			if next.Content != "" || len(next.ToolCalls) > 0 {
				sent = append(sent, next)
			}
		}
	}

	return sent
}

func (d Provider) body(req ai.TextRequest) map[string]any {
	body := map[string]any{
		"model":    cmp.Or(req.Model, d.Model),
		"messages": d.messages(req),
	}
	if d.Compatible {
		// Ollama turns Qwen3's thinking off with this.
		body["think"] = false
	} else {
		body["thinking"] = map[string]any{"type": "disabled"}
	}
	if req.MaxOutputTokens != nil {
		body["max_tokens"] = *req.MaxOutputTokens
	}

	tools := []map[string]any{}
	for _, tool := range req.Tools {
		tools = append(tools, map[string]any{"type": "function", "function": map[string]any{
			"name": tool.Name, "description": tool.Description, "parameters": tool.Schema.Raw,
		}})
	}
	if len(tools) > 0 {
		body["tools"] = tools
	}

	return body
}

func (d Provider) generateText(ctx context.Context, req ai.TextRequest) (ai.TextStep, error) {
	body := d.body(req)

	encoded, err := json.Marshal(body)
	if err != nil {
		return ai.TextStep{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(d.BaseURL, "/")+"/chat/completions", bytes.NewReader(encoded))
	if err != nil {
		return ai.TextStep{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	d.authorize(request)

	response, err := client.Do(request)
	if err != nil {
		return ai.TextStep{}, &ai.ProviderError{Provider: d.name(), Message: err.Error(), Err: err}
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return ai.TextStep{}, &ai.ProviderError{Provider: d.name(), Message: err.Error(), Err: err}
	}
	if response.StatusCode != http.StatusOK {
		// The body isn't kept, as DeepSeek repeats a part of a key that it refuses.
		return ai.TextStep{}, &ai.ProviderError{
			Provider: d.name(), Status: response.StatusCode, Message: http.StatusText(response.StatusCode),
		}
	}

	var answer struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content   *string    `json:"content"`
				ToolCalls []chatCall `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     uint64 `json:"prompt_tokens"`
			CompletionTokens uint64 `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil || len(answer.Choices) == 0 {
		return ai.TextStep{}, &ai.ProviderError{Provider: d.name(), Message: "the answer couldn't be read"}
	}

	choice := answer.Choices[0]
	step := ai.TextStep{
		Provider: d.name(), Model: cmp.Or(answer.Model, d.Model), ResponseID: answer.ID,
		FinishReason: ai.FinishStop,
		Usage:        ai.Usage{InputTokens: answer.Usage.PromptTokens, OutputTokens: answer.Usage.CompletionTokens},
	}
	if choice.Message.Content != nil {
		step.Text = *choice.Message.Content
	}
	if d.Compatible {
		step.Text = strings.TrimSpace(stripThink(step.Text))
	}
	if choice.FinishReason == "length" {
		step.FinishReason = ai.FinishLength
	}
	for _, call := range choice.Message.ToolCalls {
		step.FinishReason = ai.FinishToolCalls
		step.ToolCalls = append(step.ToolCalls, ai.ToolCall{
			ID: call.ID, Name: call.Function.Name,
			Arguments: jsontext.Value(cmp.Or(strings.TrimSpace(call.Function.Arguments), "{}")),
		})
	}

	return step, nil
}

// GenerateText asks the provider, and the fallback when it can't be reached.
func (d Provider) GenerateText(ctx context.Context, req ai.TextRequest) (ai.TextStep, error) {
	step, err := d.generateText(ctx, req)
	if err != nil && d.Fallback != nil && unreachable(err) && ctx.Err() == nil {
		if d.OnFallback != nil {
			d.OnFallback()
		}

		return d.Fallback.generateText(ctx, withoutModel(req))
	}

	return step, err
}

// withoutModel lets the fallback use its own model.
func withoutModel(req ai.TextRequest) ai.TextRequest {
	req.Model = ""

	return req
}

// StreamText streams the answer, and streams the fallback's instead when this provider can't be reached before the
// answer starts.
func (d Provider) StreamText(ctx context.Context, req ai.TextRequest) iter.Seq2[ai.StreamChunk, error] {
	return func(yield func(ai.StreamChunk, error) bool) {
		var held []ai.StreamChunk
		started := false
		var failure error
		filter := &thinkFilter{}

		for chunk, err := range d.streamText(ctx, req) {
			if err != nil {
				failure = err
				break
			}
			if d.Compatible && chunk.Kind == ai.ChunkTextDelta {
				chunk.Delta = filter.push(chunk.Delta)
				if chunk.Delta == "" {
					continue
				}
			}
			if !started && d.Fallback != nil && chunk.Kind != ai.ChunkToolCall && chunk.Kind != ai.ChunkTextDelta {
				held = append(held, chunk)
				continue
			}
			started = true
			for _, earlier := range held {
				if !yield(earlier, nil) {
					return
				}
			}
			held = nil
			if !yield(chunk, nil) {
				return
			}
		}
		if failure != nil {
			if !started && d.Fallback != nil && unreachable(failure) && ctx.Err() == nil {
				if d.OnFallback != nil {
					d.OnFallback()
				}
				for chunk, err := range d.Fallback.streamText(ctx, withoutModel(req)) {
					if !yield(chunk, err) {
						return
					}
				}
				return
			}
			yield(ai.StreamChunk{}, failure)
			return
		}
		if d.Compatible {
			if rest := filter.flush(); rest != "" {
				if !yield(ai.StreamChunk{Kind: ai.ChunkTextDelta, Delta: rest}, nil) {
					return
				}
			}
		}
		for _, earlier := range held {
			if !yield(earlier, nil) {
				return
			}
		}
	}
}

// thinkFilter drops <think>…</think> from text that arrives in pieces.
type thinkFilter struct {
	pending  string
	thinking bool
	started  bool
}

func (f *thinkFilter) push(delta string) string {
	f.pending += delta
	var out strings.Builder
	for {
		if f.thinking {
			end := strings.Index(f.pending, "</think>")
			if end < 0 {
				// Keep a tail that may be the start of the closing tag.
				if len(f.pending) > len("</think>") {
					f.pending = f.pending[len(f.pending)-len("</think>"):]
				}
				return out.String()
			}
			f.pending = f.pending[end+len("</think>"):]
			f.thinking = false
			continue
		}
		if !f.started {
			trimmed := strings.TrimLeft(f.pending, "\n ")
			if trimmed == "" || (len(trimmed) < len("<think>") && strings.HasPrefix("<think>", trimmed)) {
				return out.String()
			}
			f.started = true
			if strings.HasPrefix(trimmed, "<think>") {
				f.pending = trimmed[len("<think>"):]
				f.thinking = true
				continue
			}
			f.pending = trimmed
		}
		start := strings.Index(f.pending, "<think>")
		if start >= 0 {
			out.WriteString(f.pending[:start])
			f.pending = f.pending[start+len("<think>"):]
			f.thinking = true
			continue
		}
		// Hold back a tail that may begin a tag.
		keep := 0
		for n := 1; n < len("<think>") && n <= len(f.pending); n++ {
			if strings.HasPrefix("<think>", f.pending[len(f.pending)-n:]) {
				keep = n
			}
		}
		out.WriteString(f.pending[:len(f.pending)-keep])
		f.pending = f.pending[len(f.pending)-keep:]

		return out.String()
	}
}

func (f *thinkFilter) flush() string {
	if f.thinking {
		return ""
	}
	rest := f.pending
	f.pending = ""

	return rest
}

// Check asks the server for its models, to see that it can be reached and accepts the keys.
func (d Provider) Check(ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(d.BaseURL, "/")+"/models", nil)
	if err != nil {
		return err
	}
	d.authorize(request)

	response, err := client.Do(request)
	if err != nil {
		return errors.New("The server couldn't be reached.")
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden:
		return errors.New("The server refused the key or the Cloudflare Access token.")
	case response.StatusCode >= 400:
		return fmt.Errorf("The server answered %d.", response.StatusCode)
	}

	return nil
}
