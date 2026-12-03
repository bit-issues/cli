package bitissues

import "errors"

var (
	// ErrProjectNotFound classifies a failed project slug pre-flight or lookup.
	ErrProjectNotFound = errors.New("project not found")
	// ErrTaskNotFound classifies a missing task lookup.
	ErrTaskNotFound = errors.New("task not found")
	// ErrCommentNotFound classifies a missing comment lookup.
	ErrCommentNotFound = errors.New("comment not found")
	// ErrInvalidArguments classifies unusable task-lookup arguments.
	ErrInvalidArguments = errors.New("invalid arguments")
)
