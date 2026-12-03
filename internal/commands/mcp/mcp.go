package mcp

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/bit-issues/cli/internal/auth"
	"github.com/bit-issues/cli/internal/cli/codes"
	"github.com/bit-issues/cli/internal/config"
	"github.com/bit-issues/cli/internal/credential"
	mcpserver "github.com/bit-issues/cli/internal/mcp"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/urfave/cli/v3"
)

const (
	mcpName             = "mcp"
	mcpUsage            = "Serve read-only BitIssues tools over stdio"
	stopped             = "mcp server stopped"
	baseURLMismatchHint = "stored credentials belong to a different API base URL - run 'bitissues-cli auth login'"
)

// Command returns the stdio MCP subcommand.
func Command() *cli.Command {
	return &cli.Command{
		Name:   mcpName,
		Usage:  mcpUsage,
		Action: runMCP,
	}
}

func runMCP(ctx context.Context, cmd *cli.Command) error {
	cfg, err := config.New(cmd.Root().String("base-url"))
	if err != nil {
		return cli.Exit(err.Error(), codes.ParamsError)
	}

	bs, err := auth.Boot(cfg)
	if err != nil {
		switch {
		case errors.Is(err, credential.ErrNotFound):
			return cli.Exit("not logged in - run 'bitissues-cli auth login'", codes.ClientError)
		case errors.Is(err, credential.ErrBaseURLMismatch):
			return cli.Exit(baseURLMismatchHint, codes.ClientError)
		case errors.Is(err, auth.ErrInvalidBaseURL):
			return cli.Exit("invalid base URL", codes.ParamsError)
		default:
			return cli.Exit(err.Error(), codes.ClientError)
		}
	}

	defer func() {
		if saveErr := bs.Save(); saveErr != nil {
			_, _ = fmt.Fprintln(os.Stderr, saveErr)
		}
	}()

	server := mcpserver.NewServer(bs.Client, mcpserver.Options{Version: cmd.Root().Version, StaticMode: bs.StaticMode})
	var transport mcpsdk.StdioTransport
	if runErr := server.Run(ctx, &transport); runErr != nil {
		_, _ = fmt.Fprintln(os.Stderr, stopped+":", runErr)

		return cli.Exit(stopped, codes.InternalError)
	}

	return nil
}
