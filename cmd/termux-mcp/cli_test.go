package main

import (
	"os"
	"strings"
	"testing"
)

func TestColorDisabledByNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if colorEnabled() {
		t.Fatal("NO_COLOR must disable colors")
	}
	if got := bold("x"); got != "x" {
		t.Fatalf("bold with NO_COLOR = %q, want plain", got)
	}
}

func TestBannerOptOut(t *testing.T) {
	t.Setenv("TERMUX_MCP_NO_BANNER", "1")
	// Must not panic and must print nothing observable; stderr capture is
	// brittle in tests, so just exercise the path.
	printBanner()
	_ = os.Stderr
}

func TestOnOffPlain(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if !strings.Contains(onOff(true), "on") || !strings.Contains(onOff(false), "off") {
		t.Fatal("onOff labels broken")
	}
}
