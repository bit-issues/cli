// Package gettask implements the get_task MCP tool.
package gettask

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/dto"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/tool"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	name        = "get_task"
	title       = "Get task"
	description = "Returns one task by numeric id or by project slug plus number. Returns the task fields only. Does not return comments or attachments; sibling tools list_task_comments and get_comment read comments."
)

// Input is the input of get_task.
type Input struct {
	ID      int64  `json:"id,omitempty"      jsonschema:"Numeric task id; mutually exclusive with project plus number."`
	Project string `json:"project,omitempty" jsonschema:"Project slug for a lookup by task number; requires number."`
	Number  int    `json:"number,omitempty"  jsonschema:"Task number within the project; requires project."`
}

// Output is the output of get_task.
type Output struct {
	Task dto.Task `json:"task"`
}

// Tool implements get_task.
type Tool struct {
	svc        *bitissues.Service
	staticMode bool
}

// New returns the get_task tool.
func New(svc *bitissues.Service, staticMode bool) *Tool {
	return &Tool{svc: svc, staticMode: staticMode}
}

// Register adds get_task to the server.
func (t *Tool) Register(server *mcpsdk.Server) {
	mcpsdk.AddTool(server, tool.New(name, title, description), t.handle)
}

func (t *Tool) handle(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in Input,
) (*mcpsdk.CallToolResult, Output, error) {
	task, err := t.svc.GetTask(ctx, in.ID, in.Project, in.Number)
	if err != nil {
		switch {
		case errors.Is(err, bitissues.ErrInvalidArguments):
			return nil, Output{}, fmt.Errorf("%w; use list_tasks", err)
		case toolerr.IsNotFound(err):
			return nil, Output{}, fmt.Errorf("%w: %s; use list_tasks", bitissues.ErrTaskNotFound, ref(in))
		default:
			return nil, Output{}, fmt.Errorf("%w", toolerr.MapError(err, "use list_tasks", t.staticMode))
		}
	}

	out := Output{Task: dto.TaskFrom(task)}

	return render.TextResult(out), out, nil
}

func ref(in Input) string {
	if in.ID > 0 {
		return strconv.FormatInt(in.ID, 10)
	}

	return in.Project + "/" + strconv.Itoa(in.Number)
}
