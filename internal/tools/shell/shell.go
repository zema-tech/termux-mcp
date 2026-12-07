// Package shell implements Module G: shell execution (dangerous tier).
// Runtime gating: disabled by default; enable with tools.enable_dangerous,
// exec.shell_allowed and an explicit exec.shell_allow_patterns allowlist.
package shell

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/config"
	"termux-mcp/internal/registry"
	"termux-mcp/internal/security"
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
			Meta:    registry.Meta{Module: "shell", Tier: registry.TierDangerous, Timeout: shellTimeout}},

		{Def: mcp.NewTool("run_script",
			mcp.WithDescription("Run a short script with a language runtime (python3, node, bash, ruby, perl). Uses the same shell allow/deny policy as execute_command."),
			mcp.WithString("runtime", mcp.Required(), mcp.Description("Runtime: python3 | node | bash | ruby | perl")),
			mcp.WithString("code", mcp.Required(), mcp.Description("Script source to execute")),
			mcp.WithString("workdir", mcp.Description("Working directory")),
			mcp.WithNumber("timeout_seconds", mcp.Description("Timeout seconds"), mcp.Min(1))),
			Handler: runScript(k),
			Meta:    registry.Meta{Module: "shell", Tier: registry.TierDangerous, Timeout: shellTimeout}},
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
		if !Allowed(cmd, &k.Cfg.Exec) {
			return kit.ResultError("command rejected by shell allow/deny policy"), nil
		}
		info, err := k.Tasks.Start(cmd, kit.StrArg(req, "workdir"))
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		return kit.ResultJSON(info), nil
	}
}

// Allowed applies the allow/deny regex policy. With no allow patterns the
// command is rejected (allowlist-only), unless "*" allows everything.
// Exported so other modules can apply the exact same shell policy.
func Allowed(cmd string, ec *config.ExecConfig) bool {
	for _, d := range ec.ShellDenyPatterns {
		if ok, _ := regexp.MatchString(d, cmd); ok {
			return false
		}
	}
	if len(ec.ShellAllowPatterns) == 0 {
		return false
	}
	for _, a := range ec.ShellAllowPatterns {
		if a == "*" {
			return true
		}
		if ok, _ := regexp.MatchString(a, cmd); ok {
			return true
		}
	}
	return false
}

func runScript(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		runtime, err := kit.RequireStr(req, "runtime")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		code, err := kit.RequireStr(req, "code")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if !k.Cfg.Exec.ShellAllowed {
			return kit.ResultError("shell tool is disabled: set exec.shell_allowed=true with allow patterns"), nil
		}
		runtime = strings.ToLower(strings.TrimSpace(runtime))
		var bin string
		var args []string
		switch runtime {
		case "python", "python3":
			bin, args = "python3", []string{"-c", code}
		case "node", "nodejs":
			bin, args = "node", []string{"-e", code}
		case "bash", "sh":
			bin, args = "bash", []string{"-lc", code}
		case "ruby":
			bin, args = "ruby", []string{"-e", code}
		case "perl":
			bin, args = "perl", []string{"-e", code}
		default:
			return kit.ResultError("unsupported runtime %q", runtime), nil
		}
		cmdline := bin + " -e <script>"
		if runtime == "bash" || runtime == "sh" {
			cmdline = bin + " -lc <script>"
		} else if runtime == "python" || runtime == "python3" {
			cmdline = bin + " -c <script>"
		}
		if !Allowed(cmdline, &k.Cfg.Exec) {
			return kit.ResultError("command rejected by shell policy for runtime %s", runtime), nil
		}
		timeout := time.Duration(k.Cfg.Exec.DefaultTimeoutSeconds) * time.Second
		if sec := kit.NumArg(req, "timeout_seconds"); sec > 0 {
			timeout = time.Duration(sec) * time.Second
		}
		res, err := k.Run(ctx, bin, args, timeout)
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		stdout, _ := security.RedactText(res.Stdout)
		stderr, _ := security.RedactText(res.Stderr)
		return kit.ResultJSON(map[string]any{
			"runtime": runtime, "exit_code": res.ExitCode, "stdout": stdout, "stderr": stderr,
		}), nil
	}
}
