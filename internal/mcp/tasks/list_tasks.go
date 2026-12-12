package tasks

import (
	"context"
	"errors"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/dto"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	listTasksName        = "list_tasks"
	listTasksTitle       = "List tasks"
	listTasksDescription = "Lists tasks filtered by project, author, assignee, status, priority and prefix search, newest first. Returns tasks, total, limit and offset. Author and assignee take raw user ids. Does not return comments, attachments or soft-deleted tasks."
)

// ListTasksInput is the input of list_tasks.
type ListTasksInput struct {
	Project    string   `json:"project,omitempty"    jsonschema:"Project slug; when supplied the project is checked first."`
	Author     int64    `json:"author,omitempty"     jsonschema:"Raw author user id, visible only in earlier tool output; there is no user-search tool."`
	Assignee   *int64   `json:"assignee,omitempty"   jsonschema:"Raw assignee user id; 0 means unassigned only, omit to skip; visible only in earlier tool output."`
	Statuses   []string `json:"statuses,omitempty"   jsonschema:"Case-sensitive status values; valid multi-value filter, joined with commas."`
	Priorities []string `json:"priorities,omitempty" jsonschema:"Case-sensitive priority values; valid multi-value filter, joined with commas."`
	Search     string   `json:"search,omitempty"     jsonschema:"Full-text, AND-conjunctive prefix search; stripped operators are removed, empty after sanitizing is rejected, max 255 characters."`
	Sort       string   `json:"sort,omitempty"       jsonschema:"Sort key, optional leading '-' means descending; default -created_at (newest first)."`
	Limit      int      `json:"limit,omitempty"      jsonschema:"Maximum number of items to return (1-100, default 20)."`
	Offset     int      `json:"offset,omitempty"     jsonschema:"Number of items to skip before the page (default 0)."`
}

// ListTasksOutput is the output of list_tasks.
type ListTasksOutput struct {
	Tasks  []dto.Task `json:"tasks"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
	Note   string     `json:"note,omitempty"`
}

func (h *Handler) listTasks(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in ListTasksInput,
) (*mcpsdk.CallToolResult, ListTasksOutput, error) {
	if err := h.svc.EnsureProject(ctx, in.Project); err != nil {
		if toolerr.IsNotFound(err) {
			return nil, ListTasksOutput{}, fmt.Errorf(
				"%w: %s; use list_projects",
				bitissues.ErrProjectNotFound,
				in.Project,
			)
		}

		return nil, ListTasksOutput{}, fmt.Errorf(
			"%w",
			toolerr.MapError(err, "use list_projects", h.staticMode),
		)
	}

	page, err := h.svc.ListTasks(ctx, bitissues.TaskQuery{
		Project:    in.Project,
		Author:     in.Author,
		Assignee:   in.Assignee,
		Statuses:   in.Statuses,
		Priorities: in.Priorities,
		Search:     in.Search,
		Sort:       in.Sort,
		Limit:      in.Limit,
		Offset:     in.Offset,
	})
	if err != nil {
		switch {
		case errors.Is(err, bitissues.ErrEmptySearch):
			return nil, ListTasksOutput{}, fmt.Errorf("%w", err)
		case errors.Is(err, bitissues.ErrInvalidStatus), errors.Is(err, bitissues.ErrInvalidPriority):
			return nil, ListTasksOutput{}, fmt.Errorf("%w; use list_tasks", err)
		default:
			return nil, ListTasksOutput{}, fmt.Errorf(
				"%w",
				toolerr.MapError(err, "check BITISSUES_URL and that the backend is running", h.staticMode),
			)
		}
	}

	tasks := make([]dto.Task, 0, len(page.Items))
	for _, item := range page.Items {
		tasks = append(tasks, dto.TaskFrom(item))
	}

	requested := len(tasks)
	tasks, _ = render.FitBudget(tasks, func(sub []dto.Task) ([]byte, error) {
		return render.MarshalIndented(ListTasksOutput{
			Tasks:  sub,
			Total:  page.Total,
			Limit:  page.Limit,
			Offset: page.Offset,
			Note:   render.ListNote(page.Offset, len(sub), page.Total, requested),
		})
	})

	out := ListTasksOutput{
		Tasks:  tasks,
		Total:  page.Total,
		Limit:  page.Limit,
		Offset: page.Offset,
		Note:   render.ListNote(page.Offset, len(tasks), page.Total, requested),
	}

	return render.TextResult(out), out, nil
}
