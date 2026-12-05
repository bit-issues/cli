// Package dto holds the projected tool output shapes and their client-go
// projections. Free-text fields are bounded at projection time.
package dto

import (
	clientgo "github.com/bit-issues/client-go"

	"github.com/bit-issues/cli/internal/mcp/render"
)

// UserBrief is the projected author/assignee shape.
type UserBrief struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

// Project is the projected project shape.
type Project struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	RepoURL   string `json:"repo_url"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// Task is the projected task shape. Attachments are deliberately absent:
// clientgo.AttachmentResponse carries a presigned download_url that must
// never reach an MCP client (see client-go/dto_attachment.go).
type Task struct {
	ID          int64      `json:"id"`
	ProjectSlug string     `json:"project_slug"`
	Number      int        `json:"number"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Priority    string     `json:"priority"`
	Status      string     `json:"status"`
	Kind        string     `json:"kind,omitempty"`
	Author      UserBrief  `json:"author"`
	Assignee    *UserBrief `json:"assignee,omitempty"`
	DueDate     *string    `json:"due_date,omitempty"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`
}

// Comment is the projected comment shape; content is plain text.
type Comment struct {
	ID        int64     `json:"id"`
	Author    UserBrief `json:"author"`
	Content   string    `json:"content"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

// ProjectFrom projects a project.
func ProjectFrom(source clientgo.Project) Project {
	return Project{
		ID:        source.ID,
		Name:      source.Name,
		RepoURL:   source.RepoURL,
		CreatedAt: source.CreatedAt,
		UpdatedAt: source.UpdatedAt,
	}
}

// TaskFrom projects a task, truncating a long description.
func TaskFrom(source clientgo.TaskResponse) Task {
	return Task{
		ID:          source.ID,
		ProjectSlug: source.ProjectSlug,
		Number:      source.Number,
		Title:       source.Title,
		Description: render.TruncateText(source.Description),
		Priority:    source.Priority,
		Status:      source.Status,
		Kind:        source.Kind,
		Author:      userBriefFrom(source.Author),
		Assignee:    userBriefFromPtr(source.Assignee),
		DueDate:     source.DueDate,
		CreatedAt:   source.CreatedAt,
		UpdatedAt:   source.UpdatedAt,
	}
}

// CommentFrom projects a comment, truncating long plain-text content.
func CommentFrom(source clientgo.CommentResponse) Comment {
	return Comment{
		ID:        source.ID,
		Author:    userBriefFrom(source.Author),
		Content:   render.TruncateText(source.Content),
		CreatedAt: source.CreatedAt,
		UpdatedAt: source.UpdatedAt,
	}
}

func userBriefFrom(source clientgo.UserBrief) UserBrief {
	return UserBrief{
		ID:        source.ID,
		Name:      source.Name,
		Role:      source.Role,
		CreatedAt: source.CreatedAt,
	}
}

func userBriefFromPtr(source *clientgo.UserBrief) *UserBrief {
	if source == nil {
		return nil
	}

	brief := userBriefFrom(*source)

	return &brief
}
