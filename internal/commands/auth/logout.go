package auth

import (
	"context"
	"errors"
	"fmt"
	"os"

	authsvc "github.com/bit-issues/cli/internal/auth"
	"github.com/bit-issues/cli/internal/cli/codes"
	"github.com/bit-issues/cli/internal/config"
	"github.com/bit-issues/cli/internal/credential"
	"github.com/urfave/cli/v3"
)

const (
	missingRecordHint   = "no stored credential - run 'bitissues-cli auth login'"
	baseURLMismatchHint = "stored credentials belong to a different API base URL - run 'bitissues-cli auth login'"
	logoutMessage       = "logged out"
)

func logoutCommand() *cli.Command {
	return &cli.Command{
		Name:   logoutName,
		Usage:  logoutUsage,
		Action: runLogout,
	}
}

func runLogout(ctx context.Context, cmd *cli.Command) error {
	cfg, err := config.New(cmd.Root().String("base-url"))
	if err != nil {
		// Preserve the old no-op: a missing base URL is irrelevant when there
		// is no stored credential to log out.
		if _, loadErr := credential.Load(); errors.Is(loadErr, credential.ErrNotFound) {
			_, _ = fmt.Fprintln(os.Stderr, missingRecordHint)

			return nil
		}

		return cli.Exit(err.Error(), codes.ParamsError)
	}

	logoutErr := authsvc.Logout(ctx, cfg)
	switch {
	case logoutErr == nil:
		_, _ = fmt.Fprintln(os.Stderr, logoutMessage)

		return nil
	case errors.Is(logoutErr, credential.ErrNotFound):
		_, _ = fmt.Fprintln(os.Stderr, missingRecordHint)

		return nil
	case errors.Is(logoutErr, credential.ErrBaseURLMismatch):
		return cli.Exit(baseURLMismatchHint, codes.ClientError)
	case errors.Is(logoutErr, authsvc.ErrRevokeFailed):
		return cli.Exit("failed to revoke credentials - try again", codes.ClientError)
	case errors.Is(logoutErr, authsvc.ErrDeleteFailed):
		return cli.Exit("failed to delete credentials - remove the file manually", codes.OutputError)
	case errors.Is(logoutErr, authsvc.ErrInvalidBaseURL):
		return cli.Exit("invalid base URL", codes.ParamsError)
	default:
		return cli.Exit("failed to read credentials - run 'bitissues-cli auth login'", codes.ClientError)
	}
}
