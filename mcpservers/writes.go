package mcpservers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Line is one detail of a change, as the card that asks to confirm it shows it.
type Line struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Write is a tool that changes something. Nothing changes until the change is confirmed: in the chat, the user
// presses Confirm on its card; over /mcp, the client calls the tool again with confirm true.
type Write interface {
	mcp.Tool
	// Preview checks the arguments as applying them would, and describes the change. The arguments come back as
	// they will be applied, with defaults filled in.
	Preview(r *mcp.Request) (lines []Line, arguments map[string]any, problem string, err error)
	// Apply makes the change, checking it again.
	Apply(r *mcp.Request) (result map[string]any, problem string, err error)
}

// Writes are the tools that change something, by name.
func Writes() map[string]Write {
	writes := map[string]Write{}
	for _, tool := range Floki().Tools {
		if write, ok := tool.(Write); ok {
			writes[mcp.ToolName(write)] = write
		}
	}

	return writes
}

// Prepare checks a change without making it.
func Prepare(ctx context.Context, name string, arguments map[string]any) (lines []Line, prepared map[string]any, problem string, err error) {
	write, ok := Writes()[name]
	if !ok {
		return nil, nil, "The tool " + name + " doesn't change anything.", nil
	}

	return write.Preview(mcp.NewRequest(ctx, arguments))
}

// ApplyConfirmed makes a change that the user confirmed on its card.
func ApplyConfirmed(ctx context.Context, name string, arguments map[string]any) (map[string]any, string, error) {
	write, ok := Writes()[name]
	if !ok {
		return nil, "The tool " + name + " doesn't change anything.", nil
	}

	return write.Apply(mcp.NewRequest(Confirmed(ctx), arguments))
}

const confirmHelp = " Nothing changes until it is confirmed: in Floki, the user presses Confirm on the card. " +
	"From another MCP client, call it once to see what would change, then again with confirm true once the user agrees."

// gate answers a write tool: it applies the change only when it is confirmed, and otherwise describes it.
func gate(r *mcp.Request, write Write) (*mcp.Response, error) {
	arguments := r.Arguments()
	asked, _ := arguments["confirm"].(bool)
	if confirmed(r) || (chatRequest(r) == nil && asked) {
		result, problem, err := write.Apply(r)
		if err != nil || problem != "" {
			return mcp.Error(problem), err
		}

		return mcp.Structured(result), nil
	}

	lines, _, problem, err := write.Preview(r)
	if err != nil || problem != "" {
		return mcp.Error(problem), err
	}

	next := "Ask the user to confirm, then call this tool again with the same arguments and confirm true."
	if chatRequest(r) != nil {
		next = "The user confirms it on the card."
	}

	return mcp.Structured(map[string]any{
		"saved": false, "status": "waiting for confirmation", "would_change": lines, "next": next,
	}), nil
}

// confirming adds the confirm argument to a schema.
func confirming(schema mcp.Schema) mcp.Schema {
	properties, _ := schema["properties"].(map[string]any)
	if properties == nil {
		properties = map[string]any{}
		schema["properties"] = properties
	}
	properties["confirm"] = property("boolean", "Only from an MCP client outside Floki: true applies the change, "+
		"after the user agreed to what the first call showed. Without it, nothing changes.")

	return schema
}

// invalid turns validation errors into a problem for the model.
func invalid(err error, verb string) (string, error) {
	var input *web.InputError
	if !errors.As(err, &input) {
		return "", err
	}

	messages := []string{verb}
	for _, field := range input.Fields {
		messages = append(messages, field.Field+": "+strings.Join(field.Messages, " "))
	}

	return strings.Join(messages, "\n"), nil
}

func explainErrors(failed validation.Errors, verb string) string {
	if len(failed) == 0 {
		return ""
	}
	messages := []string{verb}
	for _, field := range failed {
		messages = append(messages, field.Field+": "+strings.Join(field.Messages, " "))
	}

	return strings.Join(messages, "\n")
}

func line(label string, value any) Line {
	return Line{Label: label, Value: fmt.Sprint(value)}
}
