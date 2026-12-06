package files

import (
	"strings"
	"testing"
)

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
