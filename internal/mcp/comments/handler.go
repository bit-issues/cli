// Package comments implements the task comment MCP tools.
package comments

import (
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/tool"
)

const hintListTasks = "use list_tasks"

// Handler implements the task comment MCP tools.
type Handler struct {
	svc        *bitissues.Service
	staticMode bool
}

// New returns the task comment tool handler.
func New(svc *bitissues.Service, staticMode bool) *Handler {
	return &Handler{svc: svc, staticMode: staticMode}
}

// Register adds the task comment tools to the server.
func (h *Handler) Register(server *mcpsdk.Server) {
	mcpsdk.AddTool(
		server,
		tool.New(listTaskCommentsName, listTaskCommentsTitle, listTaskCommentsDescription),
		h.listTaskComments,
	)
	mcpsdk.AddTool(
		server,
		tool.New(getCommentName, getCommentTitle, getCommentDescription),
		h.getComment,
	)
}
