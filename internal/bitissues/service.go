// Package bitissues is the domain/service layer over the BitIssues API client.
// It owns request building, filter validation, pagination and selection; the
// MCP tools only shape input and render output.
package bitissues

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	clientgo "github.com/bit-issues/client-go"
)

const (
	projectsPath = "/projects"
	tasksPath    = "/tasks"
)

// Service wraps a stateful client session with the read operations exposed to
// the MCP tools.
type Service struct {
	session *clientgo.Session
}

// New returns a Service over the session.
func New(session *clientgo.Session) *Service {
	return &Service{session: session}
}

// TaskQuery is the filter and pagination input of ListTasks.
type TaskQuery struct {
	Project    string
	Author     int64
	Assignee   *int64
	Statuses   []string
	Priorities []string
	Search     string
	Sort       string
	Limit      int
	Offset     int
}

// ProjectPage is one page of projects plus the raw total.
type ProjectPage struct {
	Items  []clientgo.Project
	Total  int
	Limit  int
	Offset int
}

// TaskPage is one page of tasks plus the raw total.
type TaskPage struct {
	Items  []clientgo.TaskResponse
	Total  int
	Limit  int
	Offset int
}

// CommentPage is one page of a task's comments plus the raw total.
type CommentPage struct {
	Items  []clientgo.CommentResponse
	Total  int
	Limit  int
	Offset int
}

// ListProjects returns a searchable, paginated page of projects.
func (s *Service) ListProjects(ctx context.Context, search string, limit, offset int) (ProjectPage, error) {
	limit = ClampLimit(limit)
	offset = clampOffset(offset)

	query := url.Values{}
	query.Set("limit", strconv.Itoa(limit))
	query.Set("offset", strconv.Itoa(offset))
	if search = strings.TrimSpace(search); search != "" {
		query.Set("search", search)
	}

	var body struct {
		Items []clientgo.Project `json:"items"`
		Total int                `json:"total"`
	}
	if err := s.session.Do(ctx, http.MethodGet, projectsPath, query, nil, &body); err != nil {
		return ProjectPage{}, fmt.Errorf("%w", err)
	}

	return ProjectPage{Items: body.Items, Total: body.Total, Limit: limit, Offset: offset}, nil
}

// GetProject returns one project by slug.
func (s *Service) GetProject(ctx context.Context, slug string) (clientgo.Project, error) {
	project, err := s.session.GetProject(ctx, slug)
	if err != nil {
		return clientgo.Project{}, fmt.Errorf("%w", err)
	}

	return *project, nil
}

// EnsureProject pre-flights a project slug so an unknown project fails with a
// classified error instead of a silently empty result. An empty slug is a
// no-op.
func (s *Service) EnsureProject(ctx context.Context, project string) error {
	if project == "" {
		return nil
	}

	_, err := s.session.GetProject(ctx, project)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

// ListTasks validates the filters and returns one page of tasks.
func (s *Service) ListTasks(ctx context.Context, q TaskQuery) (TaskPage, error) {
	if err := ValidateStatuses(q.Statuses); err != nil {
		return TaskPage{}, fmt.Errorf("%w", err)
	}
	if err := ValidatePriorities(q.Priorities); err != nil {
		return TaskPage{}, fmt.Errorf("%w", err)
	}

	search := SanitizeSearch(q.Search)
	if q.Search != "" && search == "" {
		return TaskPage{}, fmt.Errorf("%w: %q; use a different search term", ErrEmptySearch, q.Search)
	}

	limit := ClampLimit(q.Limit)
	offset := clampOffset(q.Offset)

	var list clientgo.TaskListResponse
	if err := s.session.Do(
		ctx,
		http.MethodGet,
		tasksPath,
		taskListQuery(q, search, limit, offset),
		nil,
		&list,
	); err != nil {
		return TaskPage{}, fmt.Errorf("%w", err)
	}

	return TaskPage{Items: list.Items, Total: list.Total, Limit: limit, Offset: offset}, nil
}

// GetTask returns one task by id or by project slug plus number.
func (s *Service) GetTask(ctx context.Context, id int64, project string, number int) (clientgo.TaskResponse, error) {
	byID := id > 0
	byNumber := project != "" && number > 0
	if byID == byNumber {
		return clientgo.TaskResponse{}, fmt.Errorf("%w: provide either id or project plus number", ErrInvalidArguments)
	}

	if byID {
		task, err := s.session.GetTaskByID(ctx, id)
		if err != nil {
			return clientgo.TaskResponse{}, fmt.Errorf("%w", err)
		}

		return *task, nil
	}

	task, err := s.session.GetTaskByNumber(ctx, project, number)
	if err != nil {
		return clientgo.TaskResponse{}, fmt.Errorf("%w", err)
	}

	return *task, nil
}

// ListComments returns one page of the comments embedded in a task.
func (s *Service) ListComments(ctx context.Context, taskID int64, limit, offset int) (CommentPage, error) {
	details, err := s.session.GetTaskDetails(ctx, taskID)
	if err != nil {
		return CommentPage{}, fmt.Errorf("%w", err)
	}

	limit = ClampLimit(limit)
	offset = clampOffset(offset)
	total := len(details.Comments)
	start := min(offset, total)
	end := min(start+limit, total)

	return CommentPage{Items: details.Comments[start:end], Total: total, Limit: limit, Offset: offset}, nil
}

// GetComment returns one comment of a task by task id and comment id.
func (s *Service) GetComment(ctx context.Context, taskID, commentID int64) (clientgo.CommentResponse, error) {
	details, err := s.session.GetTaskDetails(ctx, taskID)
	if err != nil {
		return clientgo.CommentResponse{}, fmt.Errorf("%w", err)
	}

	for _, item := range details.Comments {
		if item.ID == commentID {
			return item, nil
		}
	}

	return clientgo.CommentResponse{}, fmt.Errorf("%w: %s", ErrCommentNotFound, strconv.FormatInt(commentID, 10))
}

func taskListQuery(q TaskQuery, search string, limit, offset int) url.Values {
	query := url.Values{}
	query.Set("limit", strconv.Itoa(limit))
	query.Set("offset", strconv.Itoa(offset))
	query.Set("sort", NormalizeSort(q.Sort))

	if q.Project != "" {
		query.Set("project", q.Project)
	}
	if q.Author > 0 {
		query.Set("author", strconv.FormatInt(q.Author, 10))
	}
	if q.Assignee != nil {
		query.Set("assignee", strconv.FormatInt(*q.Assignee, 10))
	}
	if len(q.Statuses) > 0 {
		query.Set("statuses", JoinCSV(q.Statuses))
	}
	if len(q.Priorities) > 0 {
		query.Set("priorities", JoinCSV(q.Priorities))
	}
	if search != "" {
		query.Set("search", search)
	}

	return query
}

func clampOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	if offset > MaxOffset {
		return MaxOffset
	}

	return offset
}
