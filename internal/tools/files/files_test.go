package files

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"termux-mcp/internal/config"
	"termux-mcp/internal/tools/kit"
)

func testKit(t *testing.T, roots ...string) *kit.Kit {
	t.Helper()
	if len(roots) == 0 {
		roots = []string{t.TempDir()}
	}
	cfg := config.Default()
	cfg.Tools.FileRoots = roots
	return &kit.Kit{Cfg: cfg}
}

func call(h func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), args map[string]any) *mcp.CallToolResult {
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := h(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return res
}

func textOf(res *mcp.CallToolResult) string {
	if res == nil || len(res.Content) == 0 {
		return ""
	}
	if tc, ok := res.Content[0].(mcp.TextContent); ok {
		return tc.Text
	}
	return ""
}

func TestResolveEmpty(t *testing.T) {
	_, err := Resolve("", []string{"/tmp"})
	if err == nil || !strings.Contains(err.Error(), "empty path") {
		t.Fatalf("err = %v", err)
	}
}

func TestResolveOutsideRoots(t *testing.T) {
	root := t.TempDir()
	_, err := Resolve("/etc/passwd", []string{root})
	if err == nil || !strings.Contains(err.Error(), "outside allowed roots") {
		t.Fatalf("err = %v", err)
	}
}

func TestSecretPathBlocked(t *testing.T) {
	root := t.TempDir()
	envPath := filepath.Join(root, ".env")
	if err := os.WriteFile(envPath, []byte("API_KEY=sk-test1234567890abcdef"), 0o600); err != nil {
		t.Fatal(err)
	}
	k := testKit(t, root)
	res := call(readFile(k), map[string]any{"path": envPath})
	if !res.IsError {
		t.Fatalf("expected error reading .env, got: %s", textOf(res))
	}
	if !strings.Contains(textOf(res), "secret") && !strings.Contains(textOf(res), "security") {
		t.Fatalf("unexpected error text: %s", textOf(res))
	}
}

func TestReadFileRedactsSecrets(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(p, []byte("token sk-abcdefghijklmnopqrstuvwxyz012345"), 0o644); err != nil {
		t.Fatal(err)
	}
	k := testKit(t, root)
	res := call(readFile(k), map[string]any{"path": p})
	if res.IsError {
		t.Fatalf("unexpected error: %s", textOf(res))
	}
	body := textOf(res)
	if strings.Contains(body, "sk-abcdefghijklmnopqrstuvwxyz012345") {
		t.Fatalf("secret not redacted: %s", body)
	}
	if !strings.Contains(body, "REDACTED") {
		t.Fatalf("expected REDACTED marker in: %s", body)
	}
}
