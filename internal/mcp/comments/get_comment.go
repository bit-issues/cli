package comments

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
	getCommentName        = "get_comment"
	getCommentTitle       = "Get comment"
	getCommentDescription = "Returns one comment of a task by task id and comment id. Returns the comment record. Does not return the other comments or task fields; sibling tool list_task_comments lists them."
)

// GetCommentInput is the input of get_comment.
type GetCommentInput struct {
	TaskID    int64 `json:"task_id"    jsonschema:"Numeric task id."`
	CommentID int64 `json:"comment_id" jsonschema:"Numeric comment id within the task."`
}

// GetCommentOutput is the output of get_comment.
type GetCommentOutput struct {
	Comment dto.Comment `json:"comment"`
}

func (h *Handler) getComment(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in GetCommentInput,
) (*mcpsdk.CallToolResult, GetCommentOutput, error) {
	comment, err := h.svc.GetComment(ctx, in.TaskID, in.CommentID)
	if err != nil {
		switch {
		case errors.Is(err, bitissues.ErrCommentNotFound):
			return nil, GetCommentOutput{}, fmt.Errorf("%w; use list_task_comments", err)
		case toolerr.IsNotFound(err):
			return nil, GetCommentOutput{}, fmt.Errorf(
				"%w: %s; %s",
				bitissues.ErrTaskNotFound,
				strconv.FormatInt(in.TaskID, 10),
				hintListTasks,
			)
		default:
			return nil, GetCommentOutput{}, fmt.Errorf(
				"%w",
				toolerr.MapError(err, hintListTasks, h.staticMode),
			)
		}
	}

	out := GetCommentOutput{Comment: dto.CommentFrom(comment)}

	return render.TextResult(out), out, nil
}
