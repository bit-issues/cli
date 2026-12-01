package internal

import (
	"fmt"
	"os"
	"strings"

	logger "github.com/go-core-fx/cli-logger"
)

const (
	mcpCommandName   = "mcp"
	baseURLFlag      = "--base-url"
	shortBaseURLFlag = "-base-url"
)

// NewLogger builds the process logger from the invocation arguments. The mcp
// subcommand always logs to stderr so an operator-set LOG_OUTPUT=stdout cannot
// interleave log lines with the stdio JSON-RPC stream; every other invocation
// keeps the template's LOG_OUTPUT-driven behavior.
func NewLogger(args []string) logger.Logger {
	log, err := logger.New(LoggerConfig(args))
	if err != nil {
		panic(fmt.Sprintf("failed to create logger: %v", err))
	}

	return log
}

// LoggerConfig resolves the logger configuration for the invocation, forcing
// stderr output for the mcp subcommand and deferring to the environment for
// everything else.
func LoggerConfig(args []string) logger.Config {
	config := logger.DefaultConfig()
	if MCPInvocation(args) {
		config.Output = os.Stderr
	}

	return config
}

// MCPInvocation reports whether args selects the mcp subcommand as its first
// positional argument, skipping the global flags a leading invocation may
// carry (--debug, --version, --base-url/-base-url <value>).
func MCPInvocation(args []string) bool {
	rest := args
	if len(rest) > 0 {
		rest = rest[1:]
	}

	expectValue := false
	for _, arg := range rest {
		if expectValue {
			expectValue = false

			continue
		}
		if isBaseURLFlag(arg) {
			expectValue = !strings.Contains(arg, "=")

			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}

		return arg == mcpCommandName
	}

	return false
}

func isBaseURLFlag(arg string) bool {
	return arg == baseURLFlag || arg == shortBaseURLFlag ||
		strings.HasPrefix(arg, baseURLFlag+"=") || strings.HasPrefix(arg, shortBaseURLFlag+"=")
}
