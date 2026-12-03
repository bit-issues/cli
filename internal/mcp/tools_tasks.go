package mcp

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/jsonschema-go/jsonschema"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/tool"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	listTasksTitle = "List tasks"
	getTaskTitle   = "Get task"
	listTasksDesc  = "Lists tasks filtered by project, author, assignee, status, priority and prefix search, newest first. Returns tasks, total, limit and offset. Author and assignee take raw user ids. Does not return comments, attachments or soft-deleted tasks."
	getTaskDesc    = "Returns one task by numeric id or by project slug plus number. Returns the task fields only. Does not return comments or attachments; sibling tools list_task_comments and get_comment read comments."
)

func addTaskTools(
	server *mcpsdk.Server,
	svc *bitissues.Service,
	schemas map[string]*jsonschema.Schema,
	opts Options,
) {
	mcpsdk.AddTool(server,
		tool.New("list_tasks", listTasksTitle, listTasksDesc, schemas["list_tasks"]),
		listTasksHandler(svc, opts),
	)
	mcpsdk.AddTool(server,
		tool.New("get_task", getTaskTitle, getTaskDesc, schemas["get_task"]),
		getTaskHandler(svc, opts),
	)
}

func listTasksHandler(
	svc *bitissues.Service,
	opts Options,
) mcpsdk.ToolHandlerFor[ListTasksIn, ListTasksOut] {
	return func(
		ctx context.Context,
		_ *mcpsdk.CallToolRequest,
		in ListTasksIn,
	) (*mcpsdk.CallToolResult, ListTasksOut, error) {
		if err := svc.EnsureProject(ctx, in.Project); err != nil {
			if toolerr.IsNotFound(err) {
				return nil, ListTasksOut{}, fmt.Errorf(
					"%w: %s; use list_projects",
					bitissues.ErrProjectNotFound,
					in.Project,
				)
			}

			return nil, ListTasksOut{}, toolerr.MapError(err, "use list_projects", opts.StaticMode)
		}

		page, err := svc.ListTasks(ctx, bitissues.TaskQuery{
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
				return nil, ListTasksOut{}, fmt.Errorf("%w", err)
			case errors.Is(err, bitissues.ErrInvalidStatus), errors.Is(err, bitissues.ErrInvalidPriority):
				return nil, ListTasksOut{}, fmt.Errorf("%w; use list_tasks", err)
			default:
				return nil, ListTasksOut{}, toolerr.MapError(
					err,
					"use list_projects to find a project slug",
					opts.StaticMode,
				)
			}
		}

		tasks := make([]Task, 0, len(page.Items))
		for _, item := range page.Items {
			tasks = append(tasks, taskFrom(item))
		}

		requested := len(tasks)
		tasks, _ = render.FitBudget(tasks, func(sub []Task) ([]byte, error) {
			return render.MarshalIndented(ListTasksOut{
				Tasks:  sub,
				Total:  page.Total,
				Limit:  page.Limit,
				Offset: page.Offset,
				Note:   render.ListNote(page.Offset, len(sub), page.Total, requested),
			})
		})

		out := ListTasksOut{
			Tasks:  tasks,
			Total:  page.Total,
			Limit:  page.Limit,
			Offset: page.Offset,
			Note:   render.ListNote(page.Offset, len(tasks), page.Total, requested),
		}

		return render.TextResult(out), out, nil
	}
}

func getTaskHandler(
	svc *bitissues.Service,
	opts Options,
) mcpsdk.ToolHandlerFor[GetTaskIn, TaskResult] {
	return func(
		ctx context.Context,
		_ *mcpsdk.CallToolRequest,
		in GetTaskIn,
	) (*mcpsdk.CallToolResult, TaskResult, error) {
		task, err := svc.GetTask(ctx, in.ID, in.Project, in.Number)
		if err != nil {
			switch {
			case errors.Is(err, bitissues.ErrInvalidArguments):
				return nil, TaskResult{}, fmt.Errorf("%w; use list_tasks", err)
			case toolerr.IsNotFound(err):
				return nil, TaskResult{}, fmt.Errorf("%w: %s; use list_tasks", bitissues.ErrTaskNotFound, taskRef(in))
			default:
				return nil, TaskResult{}, toolerr.MapError(err, "use list_tasks", opts.StaticMode)
			}
		}

		out := TaskResult{Task: taskFrom(task)}

		return render.TextResult(out), out, nil
	}
}

func taskRef(in GetTaskIn) string {
	if in.ID > 0 {
		return strconv.FormatInt(in.ID, 10)
	}

	return in.Project + "/" + strconv.Itoa(in.Number)
}
