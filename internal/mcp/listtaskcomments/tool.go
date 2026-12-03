// Package listtaskcomments implements the list_task_comments MCP tool.
package listtaskcomments

import (
	"context"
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
	name        = "list_task_comments"
	title       = "List task comments"
	description = "Lists the comments of a task with pagination over the embedded comment list. Returns comments, total, limit and offset. Content is plain text. Does not return attachments or task fields."
)

// Input is the input of list_task_comments.
type Input struct {
	TaskID int64 `json:"task_id"          jsonschema:"Numeric id of the task whose comments are read."`
	Limit  int   `json:"limit,omitempty"  jsonschema:"Maximum number of items to return (1-100, default 20)."`
	Offset int   `json:"offset,omitempty" jsonschema:"Number of items to skip before the page (default 0)."`
}

// Output is the output of list_task_comments.
type Output struct {
	Comments []dto.Comment `json:"comments"`
	Total    int           `json:"total"`
	Limit    int           `json:"limit"`
	Offset   int           `json:"offset"`
	Note     string        `json:"note,omitempty"`
}

// Tool implements list_task_comments.
type Tool struct {
	svc        *bitissues.Service
	staticMode bool
}

// New returns the list_task_comments tool.
func New(svc *bitissues.Service, staticMode bool) *Tool {
	return &Tool{svc: svc, staticMode: staticMode}
}

// Register adds list_task_comments to the server.
func (t *Tool) Register(server *mcpsdk.Server) {
	mcpsdk.AddTool(server, tool.New(name, title, description), t.handle)
}

func (t *Tool) handle(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	in Input,
) (*mcpsdk.CallToolResult, Output, error) {
	page, err := t.svc.ListComments(ctx, in.TaskID, in.Limit, in.Offset)
	if err != nil {
		if toolerr.IsNotFound(err) {
			return nil, Output{}, fmt.Errorf(
				"%w: %s; use list_tasks",
				bitissues.ErrTaskNotFound,
				strconv.FormatInt(in.TaskID, 10),
			)
		}

		return nil, Output{}, fmt.Errorf("%w", toolerr.MapError(err, "use list_tasks", t.staticMode))
	}

	comments := make([]dto.Comment, 0, len(page.Items))
	for _, item := range page.Items {
		comments = append(comments, dto.CommentFrom(item))
	}

	requested := len(comments)
	comments, _ = render.FitBudget(comments, func(sub []dto.Comment) ([]byte, error) {
		return render.MarshalIndented(Output{
			Comments: sub,
			Total:    page.Total,
			Limit:    page.Limit,
			Offset:   page.Offset,
			Note:     render.ListNote(page.Offset, len(sub), page.Total, requested),
		})
	})

	out := Output{
		Comments: comments,
		Total:    page.Total,
		Limit:    page.Limit,
		Offset:   page.Offset,
		Note:     render.ListNote(page.Offset, len(comments), page.Total, requested),
	}

	return render.TextResult(out), out, nil
}
