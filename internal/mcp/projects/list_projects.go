package projects

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/mcp/dto"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	listProjectsName        = "list_projects"
	listProjectsTitle       = "List projects"
	listProjectsDescription = "Lists projects with an optional name prefix search and pagination. Returns projects, total, limit and offset. Does not modify projects or return tasks, comments or attachments."
)

// ListProjectsInput is the input of list_projects.
type ListProjectsInput struct {
	Search string `json:"search,omitempty" jsonschema:"Project name prefix search; max 255 characters after sanitizing."`
	Limit  int    `json:"limit,omitempty"  jsonschema:"Maximum number of items to return (1-100, default 20)."`
	Offset int    `json:"offset,omitempty" jsonschema:"Number of items to skip before the page (default 0)."`
}

// ListProjectsOutput is the output of list_projects.
type ListProjectsOutput struct {
	Projects []dto.Project `json:"projects"`
	Total    int           `json:"total"`
	Limit    int           `json:"limit"`
	Offset   int           `json:"offset"`
	Note     string        `json:"note,omitempty"`
}

func (h *Handler) listProjects(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in ListProjectsInput,
) (*mcpsdk.CallToolResult, ListProjectsOutput, error) {
	page, err := h.svc.ListProjects(ctx, in.Search, in.Limit, in.Offset)
	if err != nil {
		return nil, ListProjectsOutput{}, fmt.Errorf(
			"%w",
			toolerr.MapError(err, "check the server configuration", h.staticMode),
		)
	}

	projects := make([]dto.Project, 0, len(page.Items))
	for _, item := range page.Items {
		projects = append(projects, dto.ProjectFrom(item))
	}

	requested := len(projects)
	projects, _ = render.FitBudget(projects, func(sub []dto.Project) ([]byte, error) {
		return render.MarshalIndented(ListProjectsOutput{
			Projects: sub,
			Total:    page.Total,
			Limit:    page.Limit,
			Offset:   page.Offset,
			Note:     render.ListNote(page.Offset, len(sub), page.Total, requested),
		})
	})

	out := ListProjectsOutput{
		Projects: projects,
		Total:    page.Total,
		Limit:    page.Limit,
		Offset:   page.Offset,
		Note:     render.ListNote(page.Offset, len(projects), page.Total, requested),
	}

	return render.TextResult(out), out, nil
}
