package bitissues

import (
	"fmt"

	clientgo "github.com/bit-issues/client-go"
)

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

// Validate checks the status and priority enums and rejects a search that
// sanitizes to an empty string, in that precedence order.
func (q TaskQuery) Validate() error {
	if err := validateStatuses(q.Statuses); err != nil {
		return err
	}
	if err := validatePriorities(q.Priorities); err != nil {
		return err
	}
	if q.Search != "" && sanitizeSearch(q.Search) == "" {
		return fmt.Errorf("%w: %q; use a different search term", ErrEmptySearch, q.Search)
	}

	return nil
}

// Normalize returns a copy with search sanitized, sort defaulted to
// newest-first and limit/offset clamped to the REST contract.
func (q TaskQuery) Normalize() TaskQuery {
	q.Search = sanitizeSearch(q.Search)
	q.Sort = normalizeSort(q.Sort)
	q.Limit = clampLimit(q.Limit)
	q.Offset = clampOffset(q.Offset)

	return q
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
