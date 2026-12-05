// Package getproject implements the get_project MCP tool.
package getproject

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/dto"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/tool"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	name        = "get_project"
	title       = "Get project"
	description = "Returns one project by slug. Returns the project record. Does not return tasks, comments or attachments; sibling tool list_tasks reads a project's tasks."
)

// Input is the input of get_project.
type Input struct {
	Slug string `json:"slug" jsonschema:"Project slug (the project id on the wire)."`
}

// Output is the output of get_project.
type Output struct {
	Project dto.Project `json:"project"`
}

// Tool implements get_project.
type Tool struct {
	svc        *bitissues.Service
	staticMode bool
}

// New returns the get_project tool.
func New(svc *bitissues.Service, staticMode bool) *Tool {
	return &Tool{svc: svc, staticMode: staticMode}
}

// Register adds get_project to the server.
func (t *Tool) Register(server *mcpsdk.Server) {
	mcpsdk.AddTool(server, tool.New(name, title, description), t.handle)
}

func (t *Tool) handle(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in Input,
) (*mcpsdk.CallToolResult, Output, error) {
	project, err := t.svc.GetProject(ctx, in.Slug)
	if err != nil {
		if toolerr.IsNotFound(err) {
			return nil, Output{}, fmt.Errorf("%w: %s; use list_projects", bitissues.ErrProjectNotFound, in.Slug)
		}

		return nil, Output{}, fmt.Errorf("%w", toolerr.MapError(err, "use list_projects", t.staticMode))
	}

	out := Output{Project: dto.ProjectFrom(project)}

	return render.TextResult(out), out, nil
}
