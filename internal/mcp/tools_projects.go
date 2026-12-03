package mcp

import (
	"context"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/tool"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	listProjectsTitle = "List projects"
	getProjectTitle   = "Get project"
	listProjectsDesc  = "Lists projects with an optional name prefix search and pagination. Returns projects, total, limit and offset. Does not modify projects or return tasks, comments or attachments."
	getProjectDesc    = "Returns one project by slug. Returns the project record. Does not return tasks, comments or attachments; sibling tool list_tasks reads a project's tasks."
)

func addProjectTools(
	server *mcpsdk.Server,
	svc *bitissues.Service,
	schemas map[string]*jsonschema.Schema,
	opts Options,
) {
	mcpsdk.AddTool(server,
		tool.New("list_projects", listProjectsTitle, listProjectsDesc, schemas["list_projects"]),
		listProjectsHandler(svc, opts),
	)
	mcpsdk.AddTool(server,
		tool.New("get_project", getProjectTitle, getProjectDesc, schemas["get_project"]),
		getProjectHandler(svc, opts),
	)
}

func listProjectsHandler(
	svc *bitissues.Service,
	opts Options,
) mcpsdk.ToolHandlerFor[ListProjectsIn, ListProjectsOut] {
	return func(
		ctx context.Context,
		_ *mcpsdk.CallToolRequest,
		in ListProjectsIn,
	) (*mcpsdk.CallToolResult, ListProjectsOut, error) {
		page, err := svc.ListProjects(ctx, in.Search, in.Limit, in.Offset)
		if err != nil {
			return nil, ListProjectsOut{}, toolerr.MapError(err, "check the server configuration", opts.StaticMode)
		}

		projects := make([]Project, 0, len(page.Items))
		for _, item := range page.Items {
			projects = append(projects, projectFrom(item))
		}

		requested := len(projects)
		projects, _ = render.FitBudget(projects, func(sub []Project) ([]byte, error) {
			return render.MarshalIndented(ListProjectsOut{
				Projects: sub,
				Total:    page.Total,
				Limit:    page.Limit,
				Offset:   page.Offset,
				Note:     render.ListNote(page.Offset, len(sub), page.Total, requested),
			})
		})

		out := ListProjectsOut{
			Projects: projects,
			Total:    page.Total,
			Limit:    page.Limit,
			Offset:   page.Offset,
			Note:     render.ListNote(page.Offset, len(projects), page.Total, requested),
		}

		return render.TextResult(out), out, nil
	}
}

func getProjectHandler(
	svc *bitissues.Service,
	opts Options,
) mcpsdk.ToolHandlerFor[GetProjectIn, ProjectResult] {
	return func(
		ctx context.Context,
		_ *mcpsdk.CallToolRequest,
		in GetProjectIn,
	) (*mcpsdk.CallToolResult, ProjectResult, error) {
		project, err := svc.GetProject(ctx, in.Slug)
		if err != nil {
			if toolerr.IsNotFound(err) {
				return nil, ProjectResult{}, fmt.Errorf(
					"%w: %s; use list_projects",
					bitissues.ErrProjectNotFound,
					in.Slug,
				)
			}

			return nil, ProjectResult{}, toolerr.MapError(err, "use list_projects", opts.StaticMode)
		}

		out := ProjectResult{Project: projectFrom(project)}

		return render.TextResult(out), out, nil
	}
}
