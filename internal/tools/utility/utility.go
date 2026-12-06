// Package utility implements Module H: liveness, status and introspection
// tools (safe tier).
package utility

import (
	"context"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/audit"
	"termux-mcp/internal/registry"
	"termux-mcp/internal/security"
	"termux-mcp/internal/tools/kit"
	"termux-mcp/internal/version"
)

var started = time.Now()

// All returns the utility module's tools.
func All(k *kit.Kit) []registry.Tool {
	return []registry.Tool{
		{Def: mcp.NewTool("ping",
			mcp.WithDescription("Liveness check; returns pong.")),
			Handler: ping(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},

		{Def: mcp.NewTool("server_status",
			mcp.WithDescription("Server version, uptime, transport mode and enabled tool count.")),
			Handler: serverStatus(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},

		{Def: mcp.NewTool("get_config",
			mcp.WithDescription("Show the sanitized server configuration (secrets removed).")),
			Handler: getConfig(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},

		{Def: mcp.NewTool("list_tools",
			mcp.WithDescription("List all registered tools with their module, tier and enabled state.")),
			Handler: listTools(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},

		{Def: mcp.NewTool("effective_policy",
			mcp.WithDescription("Show the effective security policy: enabled tiers, file roots, shell rules, rate limits and how many tools are active.")),
			Handler: effectivePolicy(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},

		{Def: mcp.NewTool("audit_tail",
			mcp.WithDescription("Read recent audit log entries (JSONL). Secrets in args are already redacted."),
			mcp.WithNumber("limit", mcp.Description("Max entries (default 50, max 200)"), mcp.Min(1)),
			mcp.WithString("tool", mcp.Description("Optional substring filter on tool name"))),
			Handler: auditTail(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},

		{Def: mcp.NewTool("request_elevation",
			mcp.WithDescription("Start a short time-boxed elevation so dangerous tools can run under hard_mode. Requires confirm=true; if security.elevation_secret is set, pass secret too."),
			mcp.WithBoolean("confirm", mcp.Description("Must be true to elevate")),
			mcp.WithString("secret", mcp.Description("Elevation PIN when security.elevation_secret is set")),
			mcp.WithString("reason", mcp.Description("Optional reason"))),
			Handler: requestElevation(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},

		{Def: mcp.NewTool("elevation_status",
			mcp.WithDescription("Show whether elevation is active and remaining seconds.")),
			Handler: elevationStatus(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},

		{Def: mcp.NewTool("revoke_elevation",
			mcp.WithDescription("Immediately revoke any active elevation.")),
			Handler: revokeElevation(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
	}
}

func ping(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return kit.ResultJSON(map[string]any{
			"pong":  true,
			"time":  time.Now().UTC().Format(time.RFC3339),
			"alive": true,
		}), nil
	}
}

func serverStatus(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tools := k.Reg.Names(&k.Cfg.Tools)
		return kit.ResultJSON(map[string]any{
			"name":           version.Name,
			"version":        version.Version,
			"mode":           k.Cfg.Server.Mode,
			"uptime_seconds": int64(time.Since(started).Seconds()),
			"tools_enabled":  len(tools),
			"tools":          tools,
		}), nil
	}
}

func getConfig(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return kit.ResultJSON(k.Cfg.Sanitized()), nil
	}
}

func listTools(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		type row struct {
			Name    string `json:"name"`
			Module  string `json:"module"`
			Tier    string `json:"tier"`
			Enabled bool   `json:"enabled"`
		}
		var rows []row
		for _, t := range k.Reg.All() {
			rows = append(rows, row{
				Name:    t.Def.Name,
				Module:  t.Meta.Module,
				Tier:    string(t.Meta.Tier),
				Enabled: registry.Enabled(t.Def.Name, t.Meta.Tier, &k.Cfg.Tools),
			})
		}
		return kit.ResultJSON(rows), nil
	}
}

func effectivePolicy(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		enabled := 0
		byTier := map[string]int{"safe": 0, "sensitive": 0, "dangerous": 0}
		for _, t := range k.Reg.All() {
			if registry.Enabled(t.Def.Name, t.Meta.Tier, &k.Cfg.Tools) {
				enabled++
				byTier[string(t.Meta.Tier)]++
			}
		}
		st := security.Global.GetStatus(&k.Cfg.Security)
		return kit.ResultJSON(map[string]any{
			"hard_mode":                       k.Cfg.Security.HardMode,
			"secret_guard_always_on":          true,
			"require_confirm_dangerous":       k.Cfg.Security.RequireConfirmDangerous || k.Cfg.Security.HardMode,
			"require_elevation_dangerous":     k.Cfg.Security.RequireElevationDangerous || k.Cfg.Security.HardMode,
			"elevation_active":                st.Elevated,
			"elevation_seconds_remaining":     st.SecondsRemaining,
			"ui_package_allowlist":            k.Cfg.Security.UIPackageAllowlist,
			"max_dangerous_per_hour":          k.Cfg.Security.MaxDangerousPerHour,
			"enable_sensitive":                k.Cfg.Tools.EnableSensitive,
			"enable_dangerous":                k.Cfg.Tools.EnableDangerous,
			"file_roots":                      k.Cfg.Tools.FileRoots,
			"file_readonly_roots":             k.Cfg.Tools.FileReadonlyRoots,
			"file_deny_patterns":              k.Cfg.Tools.FileDenyPatterns,
			"max_read_bytes":                  k.Cfg.Tools.MaxReadBytes,
			"write_file_mode":                 k.Cfg.Tools.WriteFileMode,
			"rate_limit_dangerous_per_minute": k.Cfg.Tools.RateLimitDangerousPerMinute,
			"shell_allowed":                   k.Cfg.Exec.ShellAllowed,
			"shell_allow_patterns":            k.Cfg.Exec.ShellAllowPatterns,
			"shell_deny_patterns":             k.Cfg.Exec.ShellDenyPatterns,
			"tools_enabled":                   enabled,
			"tools_by_tier":                   byTier,
			"audit_enabled":                   k.Cfg.Audit.Enabled,
			"audit_path":                      k.Audit.Path(),
		}), nil
	}
}

func auditTail(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		limit := 50
		if m := int(kit.NumArg(req, "limit")); m > 0 {
			limit = m
		}
		if limit > 200 {
			limit = 200
		}
		entries, err := k.Audit.Tail(limit, kit.StrArg(req, "tool"))
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if entries == nil {
			entries = []audit.Entry{}
		}
		return kit.ResultJSON(map[string]any{"count": len(entries), "path": k.Audit.Path(), "entries": entries}), nil
	}
}

func requestElevation(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		if args == nil {
			args = map[string]any{}
		}
		confirm := false
		switch v := args["confirm"].(type) {
		case bool:
			confirm = v
		case string:
			confirm = v == "true" || v == "1" || v == "yes"
		}
		if !confirm {
			return kit.ResultError("set confirm=true to request elevation"), nil
		}
		secret := kit.StrArg(req, "secret")
		reason := kit.StrArg(req, "reason")
		if err := security.Global.Elevate(&k.Cfg.Security, secret, reason); err != nil {
			return kit.ResultError("%v", err), nil
		}
		st := security.Global.GetStatus(&k.Cfg.Security)
		return kit.ResultJSON(map[string]any{
			"elevated":          st.Elevated,
			"elevated_until":    st.ElevatedUntil,
			"seconds_remaining": st.SecondsRemaining,
			"reason":            reason,
			"note":              "Dangerous tools still require confirm=true on each call when hard_mode is on.",
		}), nil
	}
}

func elevationStatus(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		st := security.Global.GetStatus(&k.Cfg.Security)
		return kit.ResultJSON(map[string]any{
			"elevated":                    st.Elevated,
			"elevated_until":              st.ElevatedUntil,
			"seconds_remaining":           st.SecondsRemaining,
			"dangerous_hour_used":         st.DangerousHourUsed,
			"dangerous_hour_max":          st.DangerousHourMax,
			"hard_mode":                   k.Cfg.Security.HardMode,
			"require_confirm_dangerous":   k.Cfg.Security.RequireConfirmDangerous,
			"require_elevation_dangerous": k.Cfg.Security.RequireElevationDangerous,
		}), nil
	}
}

func revokeElevation(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		security.Global.Revoke()
		return kit.ResultJSON(map[string]any{"elevated": false, "revoked": true}), nil
	}
}
