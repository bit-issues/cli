package comments

import (
	"context"
	"fmt"
	"strconv"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/dto"
	"github.com/bit-issues/cli/internal/mcp/render"
	"github.com/bit-issues/cli/internal/mcp/toolerr"
)

const (
	listTaskCommentsName        = "list_task_comments"
	listTaskCommentsTitle       = "List task comments"
	listTaskCommentsDescription = "Lists the comments of a task with pagination over the embedded comment list. Returns comments, total, limit and offset. Content is plain text. Does not return attachments or task fields."
)

// ListTaskCommentsInput is the input of list_task_comments.
type ListTaskCommentsInput struct {
	TaskID int64 `json:"task_id"          jsonschema:"Numeric id of the task whose comments are read."`
	Limit  int   `json:"limit,omitempty"  jsonschema:"Maximum number of items to return (1-100, default 20)."`
	Offset int   `json:"offset,omitempty" jsonschema:"Number of items to skip before the page (default 0)."`
}

// ListTaskCommentsOutput is the output of list_task_comments.
type ListTaskCommentsOutput struct {
	Comments []dto.Comment `json:"comments"`
	Total    int           `json:"total"`
	Limit    int           `json:"limit"`
	Offset   int           `json:"offset"`
	Note     string        `json:"note,omitempty"`
}

func (h *Handler) listTaskComments(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in ListTaskCommentsInput,
) (*mcpsdk.CallToolResult, ListTaskCommentsOutput, error) {
	page, err := h.svc.ListComments(ctx, in.TaskID, in.Limit, in.Offset)
	if err != nil {
		if toolerr.IsNotFound(err) {
			return nil, ListTaskCommentsOutput{}, fmt.Errorf(
				"%w: %s; %s",
				bitissues.ErrTaskNotFound,
				strconv.FormatInt(in.TaskID, 10),
				hintListTasks,
			)
		}

		return nil, ListTaskCommentsOutput{}, fmt.Errorf(
			"%w",
			toolerr.MapError(err, hintListTasks, h.staticMode),
		)
	}

	comments := make([]dto.Comment, 0, len(page.Items))
	for _, item := range page.Items {
		comments = append(comments, dto.CommentFrom(item))
	}

	requested := len(comments)
	comments, _ = render.FitBudget(comments, func(sub []dto.Comment) ([]byte, error) {
		return render.MarshalIndented(ListTaskCommentsOutput{
			Comments: sub,
			Total:    page.Total,
			Limit:    page.Limit,
			Offset:   page.Offset,
			Note:     render.ListNote(page.Offset, len(sub), page.Total, requested),
		})
	})

	out := ListTaskCommentsOutput{
		Comments: comments,
		Total:    page.Total,
		Limit:    page.Limit,
		Offset:   page.Offset,
		Note:     render.ListNote(page.Offset, len(comments), page.Total, requested),
	}

	return render.TextResult(out), out, nil
}
