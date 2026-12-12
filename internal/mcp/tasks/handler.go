// Package tasks implements the task MCP tools.
package tasks

import (
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/tool"
)

// Handler implements the task MCP tools.
type Handler struct {
	svc        *bitissues.Service
	staticMode bool
}

// New returns the task tool handler.
func New(svc *bitissues.Service, staticMode bool) *Handler {
	return &Handler{svc: svc, staticMode: staticMode}
}

// Register adds the task tools to the server.
func (h *Handler) Register(server *mcpsdk.Server) {
	mcpsdk.AddTool(
		server,
		tool.New(listTasksName, listTasksTitle, listTasksDescription),
		h.listTasks,
	)
	mcpsdk.AddTool(
		server,
		tool.New(getTaskName, getTaskTitle, getTaskDescription),
		h.getTask,
	)
}
