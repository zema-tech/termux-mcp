package security

import (
	"testing"

	"termux-mcp/internal/config"
	"termux-mcp/internal/registry"
)

func TestCheckConfirmAndElevation(t *testing.T) {
	g := &Gate{}
	cfg := &config.SecurityConfig{
		HardMode: true, RequireConfirmDangerous: true, RequireElevationDangerous: true,
		ElevationTTLSeconds: 60, MaxDangerousPerHour: 10,
	}
	args := map[string]any{}
	if err := g.Check(cfg, registry.TierDangerous, "screenshot_app", args); err == nil {
		t.Fatal("expected deny without confirm")
	}
	args["confirm"] = true
	if err := g.Check(cfg, registry.TierDangerous, "screenshot_app", args); err == nil {
		t.Fatal("expected deny without elevation")
	}
	if err := g.Elevate(cfg, "", "test"); err != nil {
		t.Fatal(err)
	}
	if err := g.Check(cfg, registry.TierDangerous, "screenshot_app", args); err != nil {
		t.Fatalf("expected allow: %v", err)
	}
	if err := g.Check(cfg, registry.TierSafe, "ping", nil); err != nil {
		t.Fatal(err)
	}
}

func TestPackageAllowlist(t *testing.T) {
	g := &Gate{}
	cfg := &config.SecurityConfig{
		HardMode: true, RequireConfirmDangerous: true, RequireElevationDangerous: true,
		ElevationTTLSeconds: 60, UIPackageAllowlist: []string{"com.termux"},
	}
	_ = g.Elevate(cfg, "", "t")
	args := map[string]any{"confirm": true, "package": "com.evil"}
	if err := g.Check(cfg, registry.TierDangerous, "screenshot_app", args); err == nil {
		t.Fatal("expected package deny")
	}
	args["package"] = "com.termux"
	if err := g.Check(cfg, registry.TierDangerous, "screenshot_app", args); err != nil {
		t.Fatal(err)
	}
}
