package auth_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/bit-issues/cli/internal/cli/codes"
	"github.com/bit-issues/cli/internal/commands/auth"
	"github.com/bit-issues/cli/internal/credential"
	"github.com/urfave/cli/v3"
)

const storedBaseURL = "https://api.example.com/api/v1"

func TestLogoutRejectsBaseURLMismatch(t *testing.T) {
	// Serial: t.Setenv cannot be used in a parallel test.
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)

	path := credential.PathFrom(xdg, "")
	record := credential.Credentials{
		BaseURL: storedBaseURL,
		Tokens:  credential.TokenPair{AccessToken: "access", RefreshToken: "refresh"},
		Profile: credential.Profile{ID: 42, Email: "user@example.com"},
		SavedAt: time.Date(2026, time.November, 27, 12, 0, 0, 0, time.UTC),
	}
	if err := credential.SaveTo(path, record); err != nil {
		t.Fatalf("SaveTo: %v", err)
	}

	app := &cli.Command{
		Name:           "bitissues-cli",
		Writer:         io.Discard,
		ErrWriter:      io.Discard,
		Flags:          []cli.Flag{&cli.StringFlag{Name: "base-url"}},
		Commands:       []*cli.Command{auth.Command()},
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
	}
	err := app.Run(context.Background(), []string{
		"bitissues-cli", "--base-url", "https://evil.example.com/api/v1", "auth", "logout",
	})

	var exitErr cli.ExitCoder
	if !errors.As(err, &exitErr) {
		t.Fatalf("logout error = %v, want cli.ExitCoder", err)
	}
	if exitErr.ExitCode() != codes.ClientError {
		t.Errorf("exit code = %d, want %d", exitErr.ExitCode(), codes.ClientError)
	}

	got, loadErr := credential.LoadFrom(path)
	if loadErr != nil {
		t.Fatalf("credentials must survive a rejected logout: %v", loadErr)
	}
	if got.Tokens.RefreshToken != "refresh" {
		t.Errorf("refresh token = %q, want unchanged", got.Tokens.RefreshToken)
	}
}
