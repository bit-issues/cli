package internal_test

import (
	"os"
	"testing"

	"github.com/bit-issues/cli/internal"
)

func TestMCPInvocation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
		want bool
	}{
		{name: "empty", args: nil, want: false},
		{name: "program only", args: []string{"bitissues-cli"}, want: false},
		{name: "mcp", args: []string{"bitissues-cli", "mcp"}, want: true},
		{name: "mcp after debug", args: []string{"bitissues-cli", "--debug", "mcp"}, want: true},
		{name: "auth login", args: []string{"bitissues-cli", "auth", "login"}, want: false},
		{name: "base-url value flag", args: []string{"bitissues-cli", "--base-url", "http://x", "mcp"}, want: true},
		{name: "base-url equals form", args: []string{"bitissues-cli", "--base-url=http://x", "mcp"}, want: true},
		{
			name: "single-dash base-url value flag",
			args: []string{"bitissues-cli", "-base-url", "http://x", "mcp"},
			want: true,
		},
		{
			name: "single-dash base-url equals form",
			args: []string{"bitissues-cli", "-base-url=http://x", "mcp"},
			want: true,
		},
		{name: "command not mcp", args: []string{"bitissues-cli", "auth"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := internal.MCPInvocation(tt.args); got != tt.want {
				t.Errorf("MCPInvocation(%v) = %t, want %t", tt.args, got, tt.want)
			}
		})
	}
}

func TestLoggerConfigForcesStderrForMCP(t *testing.T) {
	// Serial: t.Setenv cannot be used in a parallel test.
	t.Setenv("LOG_OUTPUT", "stdout")

	mcpConfig := internal.LoggerConfig([]string{"bitissues-cli", "mcp"})
	if mcpConfig.Output != os.Stderr {
		t.Errorf("mcp logger output = %v, want stderr", mcpConfig.Output)
	}

	authConfig := internal.LoggerConfig([]string{"bitissues-cli", "auth", "login"})
	if authConfig.Output != os.Stdout {
		t.Errorf("auth logger output = %v, want stdout (template behavior)", authConfig.Output)
	}
}
