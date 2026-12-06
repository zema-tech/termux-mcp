// Package utility implements Module H: server status and configuration tools (safe tier).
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

// All returns utility tools.
func All(k *kit.Kit) []registry.Tool {
	return []registry.Tool{
		{Def: mcp.NewTool("ping",
			mcp.WithDescription("Liveness check.")),
			Handler: ping(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
		{Def: mcp.NewTool("server_status",
			mcp.WithDescription("Server version, uptime and basic status.")),
			Handler: serverStatus(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
		{Def: mcp.NewTool("get_config",
			mcp.WithDescription("Return non-secret configuration snapshot.")),
			Handler: getConfig(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
		{Def: mcp.NewTool("list_tools",
			mcp.WithDescription("List registered tools with tier and enabled state.")),
			Handler: listTools(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
		{Def: mcp.NewTool("effective_policy",
			mcp.WithDescription("Current security and tool policy snapshot.")),
			Handler: effectivePolicy(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
		{Def: mcp.NewTool("audit_tail",
			mcp.WithDescription("Tail recent audit log entries."),
			mcp.WithNumber("limit", mcp.Description("Max entries"), mcp.Min(1)),
			mcp.WithString("tool", mcp.Description("Filter by tool name"))),
			Handler: auditTail(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
		{Def: mcp.NewTool("request_elevation",
			mcp.WithDescription("Start a short time-boxed elevation so dangerous tools can run under hard_mode. Requires confirm=true; if security.elevation_secret is set, pass secret too."),
			mcp.WithBoolean("confirm", mcp.Description("Must be true")),
			mcp.WithString("secret", mcp.Description("Elevation secret when configured")),
			mcp.WithNumber("ttl_seconds", mcp.Description("Optional TTL override"), mcp.Min(1))),
			Handler: requestElevation(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
		{Def: mcp.NewTool("elevation_status",
			mcp.WithDescription("Whether elevation is active and remaining seconds.")),
			Handler: elevationStatus(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
		{Def: mcp.NewTool("revoke_elevation",
			mcp.WithDescription("Revoke active elevation immediately.")),
			Handler: revokeElevation(k),
			Meta:    registry.Meta{Module: "utility", Tier: registry.TierSafe}},
	}
}

func ping(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return kit.ResultJSON(map[string]any{"ok": true, "ts": time.Now().UTC().Format(time.RFC3339)}), nil
	}
}

func serverStatus(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return kit.ResultJSON(map[string]any{
			"version": version.Version,
			"ok":      true,
		}), nil
	}
}

func getConfig(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return kit.ResultJSON(map[string]any{
			"server_mode":      k.Cfg.Server.Mode,
			"enable_sensitive": k.Cfg.Tools.EnableSensitive,
			"enable_dangerous": k.Cfg.Tools.EnableDangerous,
			"shell_allowed":    k.Cfg.Exec.ShellAllowed,
			"hard_mode":        k.Cfg.Security.HardMode,
			"audit_enabled":    k.Cfg.Audit.Enabled,
		}), nil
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
		return kit.ResultJSON(entries), nil
	}
}

func requestElevation(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if !kit.BoolArg(req, "confirm") {
			return kit.ResultError("confirm=true is required"), nil
		}
		secret := kit.StrArg(req, "secret")
		ttl := int(kit.NumArg(req, "ttl_seconds"))
		st, err := security.Global.RequestElevation(&k.Cfg.Security, secret, ttl)
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		return kit.ResultJSON(map[string]any{
			"elevated":          st.Elevated,
			"seconds_remaining": st.SecondsRemaining,
			"until":             st.ElevatedUntil,
			"note":              "Dangerous tools still require confirm=true on each call when hard_mode is on.",
		}), nil
	}
}

func elevationStatus(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		st := security.Global.GetStatus(&k.Cfg.Security)
		return kit.ResultJSON(map[string]any{
			"elevated":                      st.Elevated,
			"seconds_remaining":             st.SecondsRemaining,
			"until":                         st.ElevatedUntil,
			"hard_mode":                     k.Cfg.Security.HardMode,
			"require_elevation_dangerous":   k.Cfg.Security.RequireElevationDangerous || k.Cfg.Security.HardMode,
		}), nil
	}
}

func revokeElevation(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		security.Global.Revoke()
		return kit.ResultJSON(map[string]any{"revoked": true}), nil
	}
}
