package bitissues

import clientgo "github.com/bit-issues/client-go"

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
