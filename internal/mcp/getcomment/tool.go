// Package getcomment implements the get_comment MCP tool.
package getcomment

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
	name        = "get_comment"
	title       = "Get comment"
	description = "Returns one comment of a task by task id and comment id. Returns the comment record. Does not return the other comments or task fields; sibling tool list_task_comments lists them."
)

// Input is the input of get_comment.
type Input struct {
	TaskID    int64 `json:"task_id"    jsonschema:"Numeric task id."`
	CommentID int64 `json:"comment_id" jsonschema:"Numeric comment id within the task."`
}

// Output is the output of get_comment.
type Output struct {
	Comment dto.Comment `json:"comment"`
}

// Tool implements get_comment.
type Tool struct {
	svc        *bitissues.Service
	staticMode bool
}

// New returns the get_comment tool.
func New(svc *bitissues.Service, staticMode bool) *Tool {
	return &Tool{svc: svc, staticMode: staticMode}
}

// Register adds get_comment to the server.
func (t *Tool) Register(server *mcpsdk.Server) {
	mcpsdk.AddTool(server, tool.New(name, title, description), t.handle)
}

func (t *Tool) handle(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in Input,
) (*mcpsdk.CallToolResult, Output, error) {
	comment, err := t.svc.GetComment(ctx, in.TaskID, in.CommentID)
	if err != nil {
		switch {
		case errors.Is(err, bitissues.ErrCommentNotFound):
			return nil, Output{}, fmt.Errorf("%w; use list_task_comments", err)
		case toolerr.IsNotFound(err):
			return nil, Output{}, fmt.Errorf(
				"%w: %s; use list_tasks",
				bitissues.ErrTaskNotFound,
				strconv.FormatInt(in.TaskID, 10),
			)
		default:
			return nil, Output{}, fmt.Errorf("%w", toolerr.MapError(err, "use list_tasks", t.staticMode))
		}
	}

	out := Output{Comment: dto.CommentFrom(comment)}

	return render.TextResult(out), out, nil
}
