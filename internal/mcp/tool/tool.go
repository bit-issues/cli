// Package tool builds and registers the read-only MCP tools.
package tool

import (
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Tool is one MCP tool contributed to the server.
type Tool interface {
	Register(server *mcpsdk.Server)
}

// New builds a read-only, idempotent, open-world MCP tool with a title. The
// input schema is inferred from the handler's input struct tags.
func New(name, title, description string) *mcpsdk.Tool {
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
	tool.Annotations = &annotations

	return &tool
}
