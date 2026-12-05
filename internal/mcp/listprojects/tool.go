// Package listprojects implements the list_projects MCP tool.
package listprojects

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
	name        = "list_projects"
	title       = "List projects"
	description = "Lists projects with an optional name prefix search and pagination. Returns projects, total, limit and offset. Does not modify projects or return tasks, comments or attachments."
)

// Input is the input of list_projects.
type Input struct {
	Search string `json:"search,omitempty" jsonschema:"Project name prefix search; max 255 characters after sanitizing."`
	Limit  int    `json:"limit,omitempty"  jsonschema:"Maximum number of items to return (1-100, default 20)."`
	Offset int    `json:"offset,omitempty" jsonschema:"Number of items to skip before the page (default 0)."`
}

// Output is the output of list_projects.
type Output struct {
	Projects []dto.Project `json:"projects"`
	Total    int           `json:"total"`
	Limit    int           `json:"limit"`
	Offset   int           `json:"offset"`
	Note     string        `json:"note,omitempty"`
}

// Tool implements list_projects.
type Tool struct {
	svc        *bitissues.Service
	staticMode bool
}

// New returns the list_projects tool.
func New(svc *bitissues.Service, staticMode bool) *Tool {
	return &Tool{svc: svc, staticMode: staticMode}
}

// Register adds list_projects to the server.
func (t *Tool) Register(server *mcpsdk.Server) {
	mcpsdk.AddTool(server, tool.New(name, title, description), t.handle)
}

func (t *Tool) handle(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in Input,
) (*mcpsdk.CallToolResult, Output, error) {
	page, err := t.svc.ListProjects(ctx, in.Search, in.Limit, in.Offset)
	if err != nil {
		return nil, Output{}, fmt.Errorf("%w", toolerr.MapError(err, "check the server configuration", t.staticMode))
	}

	projects := make([]dto.Project, 0, len(page.Items))
	for _, item := range page.Items {
		projects = append(projects, dto.ProjectFrom(item))
	}

	requested := len(projects)
	projects, _ = render.FitBudget(projects, func(sub []dto.Project) ([]byte, error) {
		return render.MarshalIndented(Output{
			Projects: sub,
			Total:    page.Total,
			Limit:    page.Limit,
			Offset:   page.Offset,
			Note:     render.ListNote(page.Offset, len(sub), page.Total, requested),
		})
	})

	out := Output{
		Projects: projects,
		Total:    page.Total,
		Limit:    page.Limit,
		Offset:   page.Offset,
		Note:     render.ListNote(page.Offset, len(projects), page.Total, requested),
	}

	return render.TextResult(out), out, nil
}
