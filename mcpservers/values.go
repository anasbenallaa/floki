package mcpservers

import (
	"math"

	mcp "github.com/reusserdesign/laravel-go-mcp"
)

// readOnly marks a tool that only reads.
type readOnly struct{}

func (readOnly) Annotations() mcp.ToolAnnotations {
	return mcp.ToolAnnotations{ReadOnly: true, OpenWorld: new(false)}
}

// money is an amount in whole units from cents, which is what the books keep.
func money(cents int64) float64 {
	return float64(cents) / 100
}

// cents reads an amount in whole units, which can't be finer than a cent.
func cents(amount float64) (int64, bool) {
	value := math.Round(amount * 100)

	return int64(value), math.Abs(amount*100-value) < 1e-6 && math.Abs(value) < 1e15
}

func object(properties map[string]any, required ...string) mcp.Schema {
	schema := mcp.Schema{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

func text(description string, values ...string) map[string]any {
	return property("string", description, values...)
}

func property(kind, description string, values ...string) map[string]any {
	property := map[string]any{"type": kind, "description": description}
	if len(values) > 0 {
		property["enum"] = values
	}

	return property
}
