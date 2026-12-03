// Package mcp implements the read-only Model Context Protocol tools served by
// bitissues-cli over stdio.
package mcp

import (
	clientgo "github.com/bit-issues/client-go"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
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
	schemas := Schemas()

	addProjectTools(server, session, schemas, opts)
	addTaskTools(server, session, schemas, opts)
	addCommentTools(server, session, schemas, opts)

	return server
}

func clampOffset(offset int) int {
	if offset < 0 {
		return 0
	}

	return offset
}
