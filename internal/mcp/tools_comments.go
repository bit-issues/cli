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
	listCommentsTitle = "List task comments"
	getCommentTitle   = "Get comment"
	listCommentsDesc  = "Lists the comments of a task with pagination over the embedded comment list. Returns comments, total, limit and offset. Content is plain text. Does not return attachments or task fields."
	getCommentDesc    = "Returns one comment of a task by task id and comment id. Returns the comment record. Does not return the other comments or task fields; sibling tool list_task_comments lists them."
)

func addCommentTools(
	server *mcpsdk.Server,
	svc *bitissues.Service,
	schemas map[string]*jsonschema.Schema,
	opts Options,
) {
	mcpsdk.AddTool(server,
		tool.New("list_task_comments", listCommentsTitle, listCommentsDesc, schemas["list_task_comments"]),
		listCommentsHandler(svc, opts),
	)
	mcpsdk.AddTool(server,
		tool.New("get_comment", getCommentTitle, getCommentDesc, schemas["get_comment"]),
		getCommentHandler(svc, opts),
	)
}

func listCommentsHandler(
	svc *bitissues.Service,
	opts Options,
) mcpsdk.ToolHandlerFor[ListTaskCommentsIn, ListCommentsOut] {
	return func(
		ctx context.Context,
		_ *mcpsdk.CallToolRequest,
		in ListTaskCommentsIn,
	) (*mcpsdk.CallToolResult, ListCommentsOut, error) {
		page, err := svc.ListComments(ctx, in.TaskID, in.Limit, in.Offset)
		if err != nil {
			if toolerr.IsNotFound(err) {
				return nil, ListCommentsOut{}, fmt.Errorf(
					"%w: %s; use list_tasks",
					bitissues.ErrTaskNotFound,
					strconv.FormatInt(in.TaskID, 10),
				)
			}

			return nil, ListCommentsOut{}, toolerr.MapError(err, "use list_tasks", opts.StaticMode)
		}

		comments := make([]Comment, 0, len(page.Items))
		for _, item := range page.Items {
			comments = append(comments, commentFrom(item))
		}

		requested := len(comments)
		comments, _ = render.FitBudget(comments, func(sub []Comment) ([]byte, error) {
			return render.MarshalIndented(ListCommentsOut{
				Comments: sub,
				Total:    page.Total,
				Limit:    page.Limit,
				Offset:   page.Offset,
				Note:     render.ListNote(page.Offset, len(sub), page.Total, requested),
			})
		})

		out := ListCommentsOut{
			Comments: comments,
			Total:    page.Total,
			Limit:    page.Limit,
			Offset:   page.Offset,
			Note:     render.ListNote(page.Offset, len(comments), page.Total, requested),
		}

		return render.TextResult(out), out, nil
	}
}

func getCommentHandler(
	svc *bitissues.Service,
	opts Options,
) mcpsdk.ToolHandlerFor[GetCommentIn, CommentResult] {
	return func(
		ctx context.Context,
		_ *mcpsdk.CallToolRequest,
		in GetCommentIn,
	) (*mcpsdk.CallToolResult, CommentResult, error) {
		comment, err := svc.GetComment(ctx, in.TaskID, in.CommentID)
		if err != nil {
			switch {
			case errors.Is(err, bitissues.ErrCommentNotFound):
				return nil, CommentResult{}, fmt.Errorf("%w; use list_task_comments", err)
			case toolerr.IsNotFound(err):
				return nil, CommentResult{}, fmt.Errorf(
					"%w: %s; use list_tasks",
					bitissues.ErrTaskNotFound,
					strconv.FormatInt(in.TaskID, 10),
				)
			default:
				return nil, CommentResult{}, toolerr.MapError(err, "use list_tasks", opts.StaticMode)
			}
		}

		out := CommentResult{Comment: commentFrom(comment)}

		return render.TextResult(out), out, nil
	}
}
