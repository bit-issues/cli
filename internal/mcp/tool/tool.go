// Package tool builds the read-only MCP tool definitions shared by the tools.
package tool

import (
	"github.com/google/jsonschema-go/jsonschema"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// New builds a read-only, idempotent, open-world MCP tool with a title and
// input schema.
func New(name, title, description string, schema *jsonschema.Schema) *mcpsdk.Tool {
	readOnly := true
	idempotent := true
	openWorld := true
	destructive := false

	var annotations mcpsdk.ToolAnnotations
	annotations.DestructiveHint = &destructive
	annotations.IdempotentHint = idempotent
	annotations.OpenWorldHint = &openWorld
	annotations.ReadOnlyHint = readOnly
	annotations.Title = title

	var tool mcpsdk.Tool
	tool.Name = name
	tool.Title = title
	tool.Description = description
	tool.InputSchema = schema
	tool.Annotations = &annotations

	return &tool
}
