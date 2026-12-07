// Package files implements Module E: filesystem tools (sensitive tier) with
// a path sandbox restricting access to configured roots.
package files

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/config"
	"termux-mcp/internal/registry"
	"termux-mcp/internal/security"
	"termux-mcp/internal/tools/kit"
)

// All returns the files module's tools.
func All(k *kit.Kit) []registry.Tool {
	return []registry.Tool{
		{Def: mcp.NewTool("list_directory",
			mcp.WithDescription("List a directory inside an allowed file root. Optional filters: name_contains, min_size, max_size."),
			mcp.WithString("path", mcp.Required(), mcp.Description("Directory path")),
			mcp.WithString("name_contains", mcp.Description("Only entries whose name contains this substring")),
			mcp.WithNumber("min_size", mcp.Description("Minimum size in bytes"), mcp.Min(0)),
			mcp.WithNumber("max_size", mcp.Description("Maximum size in bytes"), mcp.Min(0))),
			Handler: listDir(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("read_file",
			mcp.WithDescription("Read a text file inside an allowed file root. Supports offset/limit."),
			mcp.WithString("path", mcp.Required(), mcp.Description("File path")),
			mcp.WithNumber("max_chars", mcp.Description("Max characters to return"), mcp.Min(1)),
			mcp.WithNumber("offset", mcp.Description("Byte offset"), mcp.Min(0)),
			mcp.WithNumber("limit", mcp.Description("Max bytes from offset"), mcp.Min(1))),
			Handler: readFile(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("write_file",
			mcp.WithDescription("Write text to a file inside an allowed file root."),
			mcp.WithString("path", mcp.Required(), mcp.Description("File path")),
			mcp.WithString("content", mcp.Required(), mcp.Description("Content to write"))),
			Handler: writeFile(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("write_file_base64",
			mcp.WithDescription("Write binary content (base64) to a file inside an allowed root."),
			mcp.WithString("path", mcp.Required(), mcp.Description("File path")),
			mcp.WithString("content_base64", mcp.Required(), mcp.Description("Base64-encoded bytes")),
			mcp.WithBoolean("append", mcp.Description("Append instead of overwrite"))),
			Handler: writeFileBase64(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("download_file",
			mcp.WithDescription("Download a URL to a file inside an allowed root via termux-download."),
			mcp.WithString("url", mcp.Required(), mcp.Description("URL to download")),
			mcp.WithString("output", mcp.Required(), mcp.Description("Output file path (inside an allowed root)")),
			mcp.WithString("title", mcp.Description("Download title")),
			mcp.WithString("description", mcp.Description("Download description"))),
			Handler: downloadFile(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("share_file",
			mcp.WithDescription("Open the Android share sheet for a file via termux-share."),
			mcp.WithString("path", mcp.Required(), mcp.Description("File path"))),
			Handler: shareFile(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("media_scan",
			mcp.WithDescription("Scan a file or directory so it appears in the media library via termux-media-scan."),
			mcp.WithString("path", mcp.Required(), mcp.Description("File or directory path"))),
			Handler: mediaScan(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("search_files",
			mcp.WithDescription("Search for files by name pattern inside an allowed file root."),
			mcp.WithString("path", mcp.Required(), mcp.Description("Directory to search")),
			mcp.WithString("pattern", mcp.Description("Glob pattern for file names (default *)")),
			mcp.WithNumber("max_results", mcp.Description("Max results to return (default 200, cap 1000)"), mcp.Min(1)),
			mcp.WithBoolean("recursive", mcp.Description("Recurse into subdirectories (default true)"))),
			Handler: searchFiles(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("file_info",
			mcp.WithDescription("Get metadata for a file or directory inside an allowed file root."),
			mcp.WithString("path", mcp.Required(), mcp.Description("File or directory path"))),
			Handler: fileInfo(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierSensitive}},

		{Def: mcp.NewTool("move_file",
			mcp.WithDescription("Move or rename a file inside allowed roots. Falls back to copy+remove across devices."),
			mcp.WithString("source", mcp.Required(), mcp.Description("Source path")),
			mcp.WithString("destination", mcp.Required(), mcp.Description("Destination path"))),
			Handler: moveFile(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierDangerous}},

		{Def: mcp.NewTool("delete_file",
			mcp.WithDescription("Delete a file or directory inside an allowed root. Refuses to delete sandbox roots."),
			mcp.WithString("path", mcp.Required(), mcp.Description("Path to delete")),
			mcp.WithBoolean("recursive", mcp.Description("Delete directories recursively (default false)"))),
			Handler: deleteFile(k),
			Meta:    registry.Meta{Module: "files", Tier: registry.TierDangerous}},
	}
}

// Roots returns the configured sandbox roots, defaulting to the home dir
// and /sdcard when none are configured.
func Roots(tc *config.ToolsConfig) []string {
	if len(tc.FileRoots) > 0 {
		return tc.FileRoots
	}
	var roots []string
	if h, err := os.UserHomeDir(); err == nil {
		roots = append(roots, h)
	}
	roots = append(roots, "/sdcard")
	return roots
}

// resolveExistingAncestor walks up from p until it finds an existing path,
// EvalSymlinks that ancestor, then re-appends the missing rest.
func resolveExistingAncestor(p string) string {
	rest := make([]string, 0, 4)
	cur := p
	for {
		if _, err := os.Lstat(cur); err == nil {
			break
		}
		dir, base := filepath.Dir(cur), filepath.Base(cur)
		if dir == cur {
			break
		}
		rest = append(rest, base)
		cur = dir
	}
	if resolved, err := filepath.EvalSymlinks(cur); err == nil {
		cur = resolved
	}
	for i := len(rest) - 1; i >= 0; i-- {
		cur = filepath.Join(cur, rest[i])
	}
	return filepath.Clean(cur)
}

func resolveRoot(r string) string {
	rr := filepath.Clean(r)
	if !filepath.IsAbs(rr) {
		if abs, err := filepath.Abs(rr); err == nil {
			rr = abs
		}
	}
	if resolved, err := filepath.EvalSymlinks(rr); err == nil {
			rr = resolved
	}
	return filepath.Clean(rr)
}

// checkPath enforces path deny rules and read-only roots after sandbox resolution.
func checkPath(k *kit.Kit, p string, write bool) error {
	// Always-on secret path guard (cannot be disabled by config).
	if err := security.ForbiddenSecretPath(p); err != nil {
		return err
	}
	for _, pattern := range k.Cfg.Tools.FileDenyPatterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return fmt.Errorf("invalid file_deny_patterns expression %q: %w", pattern, err)
		}
		if re.MatchString(p) {
			return fmt.Errorf("path is blocked by file_deny_patterns")
		}
	}
	if write {
		for _, root := range k.Cfg.Tools.FileReadonlyRoots {
			rr := resolveRoot(root)
			if p == rr || strings.HasPrefix(p, rr+string(filepath.Separator)) {
				return fmt.Errorf("path is inside read-only root %q", rr)
			}
		}
	}
	return nil
}

func blockSymlinkWrite(k *kit.Kit, p string) error {
	if k == nil || !k.Cfg.Security.HardMode || !k.Cfg.Security.BlockSymlinkWrites {
		return nil
	}
	fi, err := os.Lstat(p)
	if err != nil {
		if os.IsNotExist(err) {
			dir := filepath.Dir(p)
			for i := 0; i < 32; i++ {
				if dir == "/" || dir == "." {
					break
				}
				li, err := os.Lstat(dir)
				if err != nil {
					break
				}
				if li.Mode()&os.ModeSymlink != 0 {
					return fmt.Errorf("refusing write via symlinked path component %q (security.block_symlink_writes)", dir)
				}
				parent := filepath.Dir(dir)
				if parent == dir {
					break
				}
				dir = parent
			}
			return nil
		}
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing write to symlink %q (security.block_symlink_writes)", p)
	}
	return nil
}

// Resolve cleans raw, makes it absolute, resolves existing symlinks along the
// path, and verifies the result stays inside one of the allowed roots.
func Resolve(raw string, roots []string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("empty path")
	}
	p, err := filepath.Abs(filepath.Clean(raw))
	if err != nil {
		return "", err
	}
	p = filepath.Clean(resolveExistingAncestor(p))
	for _, r := range roots {
		rr := resolveRoot(r)
		if rr == p || strings.HasPrefix(p, rr+string(filepath.Separator)) {
			return p, nil
		}
	}
	return "", fmt.Errorf("path %q is outside allowed roots %v", raw, roots)
}
