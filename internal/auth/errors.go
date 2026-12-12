package auth

import "errors"

var (
	// ErrInvalidBaseURL classifies a base URL the client cannot parse.
	ErrInvalidBaseURL = errors.New("invalid base URL")
	// ErrSaveFailed classifies a failed credentials write.
	ErrSaveFailed = errors.New("failed to save rotated credentials - run 'bitissues-cli auth login'")
	// ErrRevokeFailed classifies a failed refresh-token revoke.
	ErrRevokeFailed = errors.New("failed to revoke credentials - try again")
	// ErrDeleteFailed classifies a failed credentials delete.
	ErrDeleteFailed = errors.New("failed to delete credentials - remove the file manually")
)
