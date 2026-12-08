package projects

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/dto"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	getProjectName        = "get_project"
	getProjectTitle       = "Get project"
	getProjectDescription = "Returns one project by slug. Returns the project record. Does not return tasks, comments or attachments; sibling tool list_tasks reads a project's tasks."
)

// GetProjectInput is the input of get_project.
type GetProjectInput struct {
	Slug string `json:"slug" jsonschema:"Project slug (the project id on the wire)."`
}

// GetProjectOutput is the output of get_project.
type GetProjectOutput struct {
	Project dto.Project `json:"project"`
}

func (h *Handler) getProject(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in GetProjectInput,
) (*mcpsdk.CallToolResult, GetProjectOutput, error) {
	project, err := h.svc.GetProject(ctx, in.Slug)
	if err != nil {
		if toolerr.IsNotFound(err) {
			return nil, GetProjectOutput{}, fmt.Errorf(
				"%w: %s; %s",
				bitissues.ErrProjectNotFound,
				in.Slug,
				hintListProjects,
			)
		}

		return nil, GetProjectOutput{}, fmt.Errorf(
			"%w",
			toolerr.MapError(err, hintListProjects, h.staticMode),
		)
	}

	out := GetProjectOutput{Project: dto.ProjectFrom(project)}

	return render.TextResult(out), out, nil
}
