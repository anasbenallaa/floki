// Package deepseek is the AI provider of the assistant.
package deepseek

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"iter"
	"net/http"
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
}

var client = &http.Client{Timeout: 90 * time.Second}

func (Provider) Name() string { return providerName }

func (d Provider) DefaultModel(model ai.Model) string { return d.Model }

func (Provider) StreamText(context.Context, ai.TextRequest) iter.Seq2[ai.StreamChunk, error] {
	return func(yield func(ai.StreamChunk, error) bool) {
		yield(ai.StreamChunk{}, errors.New("the assistant doesn't stream"))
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

func messages(req ai.TextRequest) []chatMessage {
	sent := []chatMessage{{Role: "system", Content: req.Instructions}}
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

func (d Provider) GenerateText(ctx context.Context, req ai.TextRequest) (ai.TextStep, error) {
	body := map[string]any{
		"model":    cmp.Or(req.Model, d.Model),
		"messages": messages(req),
		"thinking": map[string]any{"type": "disabled"},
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
	request.Header.Set("Authorization", "Bearer "+d.APIKey)

	response, err := client.Do(request)
	if err != nil {
		return ai.TextStep{}, &ai.ProviderError{Provider: providerName, Message: err.Error(), Err: err}
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return ai.TextStep{}, &ai.ProviderError{Provider: providerName, Message: err.Error(), Err: err}
	}
	if response.StatusCode != http.StatusOK {
		// The body isn't kept, as DeepSeek repeats a part of a key that it refuses.
		return ai.TextStep{}, &ai.ProviderError{
			Provider: providerName, Status: response.StatusCode, Message: http.StatusText(response.StatusCode),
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
		return ai.TextStep{}, &ai.ProviderError{Provider: providerName, Message: "the answer couldn't be read"}
	}

	choice := answer.Choices[0]
	step := ai.TextStep{
		Provider: providerName, Model: cmp.Or(answer.Model, d.Model), ResponseID: answer.ID,
		FinishReason: ai.FinishStop,
		Usage:        ai.Usage{InputTokens: answer.Usage.PromptTokens, OutputTokens: answer.Usage.CompletionTokens},
	}
	if choice.Message.Content != nil {
		step.Text = *choice.Message.Content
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
