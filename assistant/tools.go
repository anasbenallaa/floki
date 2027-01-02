package assistant

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/ai"

	"app/mcpservers"
)

const createTransaction = "create-transaction"

type toolResult struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
	StructuredContent jsontext.Value `json:"structuredContent"`
	IsError           bool           `json:"isError"`
}

// call runs a tool of the MCP server in this process, so the chat reads and writes the books as MCP clients do.
func call(ctx context.Context, name string, arguments map[string]any) (toolResult, error) {
	request, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": arguments},
	})
	if err != nil {
		return toolResult{}, err
	}

	var answer struct {
		Result *toolResult `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(mcpservers.Floki().Serve(ctx, request, nil), &answer); err != nil {
		return toolResult{}, err
	}
	if answer.Error != nil {
		return toolResult{}, errors.New(answer.Error.Message)
	}
	if answer.Result == nil {
		return toolResult{}, errors.New("the tool " + name + " didn't answer")
	}

	return *answer.Result, nil
}

func (r toolResult) text() string {
	if len(r.Content) == 0 {
		return ""
	}

	return r.Content[0].Text
}

// tools are those of the MCP server, except that a tool that changes something only prepares what the user has to
// confirm on its card.
func tools(turn *Turn) []ai.Tool {
	all := []ai.Tool{}
	for _, tool := range mcpservers.Floki().Tools {
		name := mcp.ToolName(tool)
		description := tool.Description()
		run := func(ctx context.Context, arguments jsontext.Value) (any, error) {
			decoded, err := decode(arguments)
			if err != nil {
				return refused(err.Error()), nil
			}

			result, err := call(ctx, name, decoded)
			if err != nil {
				return nil, err
			}
			turn.note(name, result)
			if result.IsError || result.StructuredContent == nil {
				return refused(result.text()), nil
			}

			return result.StructuredContent, nil
		}

		if _, writes := mcpservers.Writes()[name]; writes {
			description += " In this chat it only prepares the change and shows the user a card with a Confirm button. " +
				"Nothing changes until the user presses it, so don't ask for a confirmation in words first."
			run = turn.propose(name)
		}

		var schema mcp.Schema
		if described, ok := tool.(interface{ Schema() mcp.Schema }); ok {
			schema = described.Schema()
		}
		all = append(all, ai.Dynamic(name, description, ai.Schema{Raw: schema}, run))
	}

	all = append(all, remoteMCPTools(turn)...)

	return all
}

func decode(arguments jsontext.Value) (map[string]any, error) {
	decoded := map[string]any{}
	if len(arguments) == 0 {
		return decoded, nil
	}

	return decoded, json.Unmarshal(arguments, &decoded)
}

func refused(why string) map[string]any {
	return map[string]any{"error": why}
}
