// Package mcp implements the read-only Model Context Protocol tools served by
// bitissues-cli over stdio.
package mcp

import (
	clientgo "github.com/bit-issues/client-go"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bit-issues/cli/internal/bitissues"
	"github.com/bit-issues/cli/internal/mcp/comments"
	"github.com/bit-issues/cli/internal/mcp/projects"
	"github.com/bit-issues/cli/internal/mcp/tasks"
	"github.com/bit-issues/cli/internal/mcp/tool"
)

const serverName = "bitissues"

// Options configures the MCP server. StaticMode changes the recovery hint for
// a 401: a static token cannot be refreshed in place.
type Options struct {
	Version    string
	StaticMode bool
}

// NewServer registers the six read-only tools over the stateful Session.
func NewServer(session *clientgo.Session, opts Options) *mcpsdk.Server {
	var impl mcpsdk.Implementation
	impl.Name = serverName
	impl.Version = opts.Version

	server := mcpsdk.NewServer(&impl, nil)
	for _, item := range tools(bitissues.New(session), opts.StaticMode) {
		item.Register(server)
	}

	return server
}

func tools(svc *bitissues.Service, staticMode bool) []tool.Tool {
	return []tool.Tool{
		projects.New(svc, staticMode),
		tasks.New(svc, staticMode),
		comments.New(svc, staticMode),
	}
}
