// Package projects implements the project MCP tools.
package projects

import (
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/tool"
)

const hintListProjects = "use list_projects"

// Handler implements the project MCP tools.
type Handler struct {
	svc        *bitissues.Service
	staticMode bool
}

// New returns the project tool handler.
func New(svc *bitissues.Service, staticMode bool) *Handler {
	return &Handler{svc: svc, staticMode: staticMode}
}

// Register adds the project tools to the server.
func (h *Handler) Register(server *mcpsdk.Server) {
	mcpsdk.AddTool(
		server,
		tool.New(listProjectsName, listProjectsTitle, listProjectsDescription),
		h.listProjects,
	)
	mcpsdk.AddTool(
		server,
		tool.New(getProjectName, getProjectTitle, getProjectDescription),
		h.getProject,
	)
}
