package tasks

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/dto"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	getTaskName        = "get_task"
	getTaskTitle       = "Get task"
	getTaskDescription = "Returns one task by numeric id or by project slug plus number. Returns the task fields only. Does not return comments or attachments; sibling tools list_task_comments and get_comment read comments."
)

// GetTaskInput is the input of get_task.
type GetTaskInput struct {
	ID      int64  `json:"id,omitempty"      jsonschema:"Numeric task id; mutually exclusive with project plus number."`
	Project string `json:"project,omitempty" jsonschema:"Project slug for a lookup by task number; requires number."`
	Number  int    `json:"number,omitempty"  jsonschema:"Task number within the project; requires project."`
}

// GetTaskOutput is the output of get_task.
type GetTaskOutput struct {
	Task dto.Task `json:"task"`
}

func (h *Handler) getTask(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in GetTaskInput,
) (*mcpsdk.CallToolResult, GetTaskOutput, error) {
	task, err := h.svc.GetTask(ctx, in.ID, in.Project, in.Number)
	if err != nil {
		switch {
		case errors.Is(err, bitissues.ErrInvalidArguments):
			return nil, GetTaskOutput{}, fmt.Errorf("%w; use list_tasks", err)
		case toolerr.IsNotFound(err):
			return nil, GetTaskOutput{}, fmt.Errorf(
				"%w: %s; use list_tasks",
				bitissues.ErrTaskNotFound,
				taskRef(in),
			)
		default:
			return nil, GetTaskOutput{}, fmt.Errorf(
				"%w",
				toolerr.MapError(err, "use list_tasks", h.staticMode),
			)
		}
	}

	out := GetTaskOutput{Task: dto.TaskFrom(task)}

	return render.TextResult(out), out, nil
}

func taskRef(in GetTaskInput) string {
	if in.ID > 0 {
		return strconv.FormatInt(in.ID, 10)
	}

	return in.Project + "/" + strconv.Itoa(in.Number)
}
