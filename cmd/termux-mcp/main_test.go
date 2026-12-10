package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	vpkg "termux-mcp/internal/version"
)

func TestVersionConst(t *testing.T) {
	if vpkg.Version == "" {
		t.Fatal("version constant must not be empty")
	}
	if vpkg.Name != "termux-mcp" {
		t.Fatalf("unexpected name %q", vpkg.Name)
	}
}

func TestNewToken(t *testing.T) {
	a := newToken()
	b := newToken()
	if len(a) != 64 {
		t.Fatalf("token length %d, want 64 hex chars", len(a))
	}
	if a == b {
		t.Fatal("two tokens must differ")
	}
	if strings.Trim(a, "0123456789abcdef") != "" {
		t.Fatalf("token %q is not hex", a)
	}
}

func TestParseTokenArgs(t *testing.T) {
	t.Setenv("TERMUX_MCP_CONFIG", "")
	cases := []struct {
		args    []string
		sub     string
		write   bool
		cfgPath string
	}{
		{args: nil, sub: "new", write: false, cfgPath: ""},
		{args: []string{"new"}, sub: "new", write: false, cfgPath: ""},
		{args: []string{"new", "--write", "--config", "/a/b.yaml"}, sub: "new", write: true, cfgPath: "/a/b.yaml"},
		{args: []string{"--write", "new", "--config=/a/b.yaml"}, sub: "new", write: true, cfgPath: "/a/b.yaml"},
		{args: []string{"rotate"}, sub: "rotate", write: false, cfgPath: ""},
		{args: []string{"new", "-c", "/c.yaml"}, sub: "new", write: false, cfgPath: "/c.yaml"},
	}
	for _, c := range cases {
		sub, write, cfgPath := parseTokenArgs(c.args)
		if sub != c.sub || write != c.write || cfgPath != c.cfgPath {
			t.Errorf("parseTokenArgs(%v) = (%q, %v, %q), want (%q, %v, %q)",
				c.args, sub, write, cfgPath, c.sub, c.write, c.cfgPath)
		}
	}
}

func TestParseTokenArgsEnvConfig(t *testing.T) {
	t.Setenv("TERMUX_MCP_CONFIG", "/env/config.yaml")
	sub, write, cfgPath := parseTokenArgs([]string{"new", "--write"})
	if sub != "new" || !write || cfgPath != "/env/config.yaml" {
		t.Fatalf("got (%q, %v, %q), want env config fallback", sub, write, cfgPath)
	}
}

func TestRepoSlug(t *testing.T) {
	cases := map[string]string{
		"TecnicalBot/termux-mcp":                    "TecnicalBot/termux-mcp",
		"https://github.com/TecnicalBot/termux-mcp": "TecnicalBot/termux-mcp",
		"git@github.com:TecnicalBot/termux-mcp.git": "TecnicalBot/termux-mcp",
		"not-a-repository":                          "",
	}
	for input, expected := range cases {
		if actual := repoSlug(input); actual != expected {
			t.Errorf("repoSlug(%q) = %q, want %q", input, actual, expected)
		}
	}
}

func TestReleaseArch(t *testing.T) {
	if arch, err := releaseArch("arm64"); err != nil || arch != "arm64" {
		t.Fatalf("releaseArch(arm64) = (%q, %v)", arch, err)
	}
	if _, err := releaseArch("amd64"); err == nil {
		t.Fatal("releaseArch(amd64) should reject an unavailable release")
	}
}

func TestProbeTunnelTarget(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	if err := probeTunnelTarget(addr); err != nil {
		t.Fatalf("probeTunnelTarget(%q) while listening = %v, want nil", addr, err)
	}
	_ = ln.Close()
	if err := probeTunnelTarget(addr); err == nil {
		t.Fatalf("probeTunnelTarget(%q) after close = nil, want error", addr)
	}
}

func TestProbeTunnelTargetWildcard(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if err := probeTunnelTarget(net.JoinHostPort("0.0.0.0", port)); err != nil {
		t.Fatalf("probeTunnelTarget(0.0.0.0) = %v, want nil (wildcard normalised to loopback)", err)
	}
}

func TestProbeTunnelTargetBadAddr(t *testing.T) {
	if err := probeTunnelTarget("not-an-address"); err == nil {
		t.Fatal("probeTunnelTarget(garbage) = nil, want error")
	}
}

func TestPersistTokenPreservesCommentsAndTightensPerms(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	original := "# my precious comment\nserver:\n  mode: http # keep me\nauth:\n  oauth: true\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := persistToken(path, "abc123"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# my precious comment", "# keep me", `token: "abc123"`, "oauth: true"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("config missing %q:\n%s", want, data)
		}
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("perms = %o, want 600", fi.Mode().Perm())
	}
	// Rotating again replaces in place, still one token line.
	if err := persistToken(path, "def456"); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if strings.Count(string(data), "token:") != 1 || !strings.Contains(string(data), "def456") {
		t.Fatalf("rotation did not replace token:\n%s", data)
	}
}

func TestPersistTokenCreatesFreshConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	if err := persistToken(path, "tok"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `token: "tok"`) {
		t.Fatalf("fresh config missing token:\n%s", data)
	}
}

func TestChecksumFor(t *testing.T) {
	content := "abc123  termux-mcp-v1-android-arm64\ndef456 *other-file\n"
	if got := checksumFor(content, "termux-mcp-v1-android-arm64"); got != "abc123" {
		t.Fatalf("got %q", got)
	}
	if got := checksumFor(content, "other-file"); got != "def456" {
		t.Fatalf("got %q", got)
	}
	if got := checksumFor(content, "missing"); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}
