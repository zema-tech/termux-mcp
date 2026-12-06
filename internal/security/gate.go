// Package security provides defense-in-depth gates used even when tool tiers are enabled.
package security

import (
	"crypto/subtle"
	"sync"
	"time"

	"termux-mcp/internal/config"
	"termux-mcp/internal/registry"
)

// Gate holds process-local elevation state and hourly counters.
type Gate struct {
	mu sync.Mutex

	elevatedUntil time.Time
	elevatedBy    string

	hourWindowStart time.Time
	hourCount       int
}

// Global is the process-wide gate (one MCP server process).
var Global = &Gate{}

// Status is a JSON-friendly view of the gate.
type Status struct {
	Elevated          bool      `json:"elevated"`
	ElevatedUntil     time.Time `json:"elevated_until,omitempty"`
	SecondsRemaining  int64     `json:"seconds_remaining,omitempty"`
	DangerousHourUsed int       `json:"dangerous_hour_used"`
	DangerousHourMax  int       `json:"dangerous_hour_max"`
}

// Elevate activates a time-boxed elevation. secret must match cfg when set.
func (g *Gate) Elevate(cfg *config.SecurityConfig, secret, by string) error {
	if cfg.ElevationSecret != "" {
		if subtle.ConstantTimeCompare([]byte(secret), []byte(cfg.ElevationSecret)) != 1 {
			return errBadSecret
		}
	}
	ttl := cfg.ElevationTTLSeconds
	if ttl <= 0 {
		ttl = 300
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.elevatedUntil = time.Now().Add(time.Duration(ttl) * time.Second)
	g.elevatedBy = by
	return nil
}

// Revoke clears elevation immediately.
func (g *Gate) Revoke() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.elevatedUntil = time.Time{}
	g.elevatedBy = ""
}

// IsElevated reports whether elevation is currently active.
func (g *Gate) IsElevated() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return time.Now().Before(g.elevatedUntil)
}

// GetStatus returns elevation and hourly usage.
func (g *Gate) GetStatus(cfg *config.SecurityConfig) Status {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	st := Status{
		DangerousHourUsed: g.hourCount,
		DangerousHourMax:  cfg.MaxDangerousPerHour,
	}
	if now.Before(g.elevatedUntil) {
		st.Elevated = true
		st.ElevatedUntil = g.elevatedUntil.UTC()
		st.SecondsRemaining = int64(g.elevatedUntil.Sub(now).Seconds())
	}
	return st
}

type denyError string

func (e denyError) Error() string { return string(e) }

var (
	errNeedConfirm   = denyError("security: set confirm=true to run this tool (hard_mode / require_confirm)")
	errNeedElevation = denyError("security: dangerous tools require an active elevation — call request_elevation first")
	errHourlyLimit   = denyError("security: max_dangerous_per_hour exceeded")
	errBadSecret     = denyError("security: invalid elevation secret")
	errPackageDenied = denyError("security: package not in security.ui_package_allowlist")
)

// Check runs before a tool handler. Returns nil if allowed.
func (g *Gate) Check(cfg *config.SecurityConfig, tier registry.Tier, tool string, args map[string]any) error {
	if cfg == nil {
		return nil
	}
	switch tool {
	case "ping", "server_status", "get_config", "list_tools", "effective_policy",
		"audit_tail", "request_elevation", "elevation_status", "revoke_elevation":
		return nil
	}

	hard := cfg.HardMode
	needConfirm := (tier == registry.TierDangerous && (hard || cfg.RequireConfirmDangerous)) ||
		(tier == registry.TierSensitive && cfg.RequireConfirmSensitive)
	if needConfirm && !truthy(args, "confirm") {
		return errNeedConfirm
	}

	if tier == registry.TierDangerous {
		needElev := hard || cfg.RequireElevationDangerous
		if needElev && !g.IsElevated() {
			return errNeedElevation
		}
		if err := g.consumeHourly(cfg.MaxDangerousPerHour); err != nil {
			return err
		}
		if pkg, ok := args["package"].(string); ok && pkg != "" && len(cfg.UIPackageAllowlist) > 0 {
			if !inList(pkg, cfg.UIPackageAllowlist) {
				return errPackageDenied
			}
		}
	}
	return nil
}

func (g *Gate) consumeHourly(max int) error {
	if max <= 0 {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if g.hourWindowStart.IsZero() || now.Sub(g.hourWindowStart) >= time.Hour {
		g.hourWindowStart = now
		g.hourCount = 0
	}
	if g.hourCount >= max {
		return errHourlyLimit
	}
	g.hourCount++
	return nil
}

func truthy(args map[string]any, key string) bool {
	if args == nil {
		return false
	}
	v, ok := args[key]
	if !ok {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1" || t == "yes"
	default:
		return false
	}
}

func inList(pkg string, list []string) bool {
	for _, a := range list {
		if a == pkg {
			return true
		}
	}
	return false
}
