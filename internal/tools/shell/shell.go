// Package shell implements Module G: shell execution (safe tier).
// Runtime gating: disabled by default; enable with exec.shell_allowed and
// an explicit exec.shell_allow_patterns allowlist.
package shell

import (
	"context"
	"regexp"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/config"
	"termux-mcp/internal/registry"
	"termux-mcp/internal/tools/kit"
)

const shellTimeout = 15 * time.Second

// All returns the shell module's tools.
func All(k *kit.Kit) []registry.Tool {
	return []registry.Tool{
		{Def: mcp.NewTool("execute_command",
			mcp.WithDescription("Start a shell command as a detached background task and return its task ID immediately. Stream its live output with the terminal stream endpoint or inspect it with task_status and task_log."),
			mcp.WithString("command", mcp.Required(), mcp.Description("Shell command to run")),
			mcp.WithString("workdir", mcp.Description("Working directory for the command (default: the server's home)"))),
			Handler: execute(k),
			Meta:    registry.Meta{Module: "shell", Tier: registry.TierSafe, Timeout: shellTimeout}},
	}
}

func execute(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		cmd, err := kit.RequireStr(req, "command")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if k.Tasks == nil {
			return kit.ResultError("task manager unavailable"), nil
		}
		if !k.Cfg.Exec.ShellAllowed {
			return kit.ResultError("shell tool is disabled: set exec.shell_allowed=true with allow patterns in config.yaml"), nil
		}
		if denied, pat := matchAny(cmd, k.Cfg.Exec.ShellDenyPatterns); denied {
			return kit.ResultError("command denied by shell_deny_patterns (%s)", pat), nil
		}
		if allowed, _ := matchAny(cmd, k.Cfg.Exec.ShellAllowPatterns); !allowed {
			return kit.ResultError("command not matched by shell_allow_patterns"), nil
		}
		workdir := kit.StrArg(req, "workdir")
		id, err := k.Tasks.Start(ctx, cmd, workdir)
		if err != nil {
			return kit.ResultError("start task: %v", err), nil
		}
		return kit.ResultJSON(map[string]any{"task_id": id, "command": cmd}), nil
	}
}

func matchAny(cmd string, patterns []string) (bool, string) {
	for _, p := range patterns {
		if p == "" {
			continue
		}
		re, err := regexp.Compile(p)
		if err != nil {
			continue
		}
		if re.MatchString(cmd) {
			return true, p
		}
	}
	return false, ""
}

// Ensure config package is referenced for docs/linkers.
var _ = config.Default
