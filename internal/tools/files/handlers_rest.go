package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/tools/kit"
)

type searchEntry struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size,omitempty"`
}

func searchFiles(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := kit.RequireStr(req, "path")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		p, err := Resolve(raw, Roots(&k.Cfg.Tools))
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := checkPath(k, p, false); err != nil {
			return kit.ResultError("%v", err), nil
		}
		pattern := kit.StrArg(req, "pattern")
		if pattern == "" {
			pattern = "*"
		}
		if _, err := filepath.Match(pattern, "x"); err != nil {
			return kit.ResultError("invalid pattern %q: %v", pattern, err), nil
		}
		max := 200
		if m := kit.NumArg(req, "max_results"); m > 0 {
			max = int(m)
		}
		if max > 1000 {
			max = 1000
		}
		recursive := true
		if _, ok := kit.Args(req)["recursive"]; ok {
			recursive = kit.BoolArg(req, "recursive")
		}
		out := make([]searchEntry, 0, max)
		truncated := false
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, werr error) error {
			if werr != nil {
				return nil
			}
			if path != p && d.IsDir() && !recursive {
				return filepath.SkipDir
			}
			if path == p {
				return nil
			}
			ok, merr := filepath.Match(pattern, d.Name())
			if merr != nil || !ok {
				return nil
			}
			sz := int64(0)
			if info, ierr := d.Info(); ierr == nil {
				sz = info.Size()
			}
			out = append(out, searchEntry{Path: path, Name: d.Name(), IsDir: d.IsDir(), Size: sz})
			if len(out) >= max {
				truncated = true
				return filepath.SkipAll
			}
			return nil
		})
		if err != nil {
			return kit.ResultError("search: %v", err), nil
		}
		return kit.ResultJSON(map[string]any{
			"path":      p,
			"pattern":   pattern,
			"count":     len(out),
			"truncated": truncated,
			"entries":   out,
		}), nil
	}
}

func fileInfo(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := kit.RequireStr(req, "path")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		p, err := Resolve(raw, Roots(&k.Cfg.Tools))
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := checkPath(k, p, false); err != nil {
			return kit.ResultError("%v", err), nil
		}
		info, err := os.Stat(p)
		if err != nil {
			return kit.ResultError("stat: %v", err), nil
		}
		return kit.ResultJSON(map[string]any{
			"name":     info.Name(),
			"path":     p,
			"size":     info.Size(),
			"mode":     info.Mode().String(),
			"is_dir":   info.IsDir(),
			"mod_time": info.ModTime().UTC().Format(time.RFC3339),
		}), nil
	}
}

func moveFile(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		srcRaw, err := kit.RequireStr(req, "source")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		dstRaw, err := kit.RequireStr(req, "destination")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		roots := Roots(&k.Cfg.Tools)
		src, err := Resolve(srcRaw, roots)
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		dst, err := Resolve(dstRaw, roots)
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := checkPath(k, src, true); err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := checkPath(k, dst, true); err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := os.Rename(src, dst); err != nil {
			if errors.Is(err, syscall.EXDEV) {
				if cerr := copyThenRemove(src, dst); cerr != nil {
					return kit.ResultError("move: %v", cerr), nil
				}
			} else {
				return kit.ResultError("move: %v", err), nil
			}
		}
		return kit.ResultJSON(map[string]any{"source": src, "destination": dst, "moved": true}), nil
	}
}

func copyThenRemove(src, dst string) error {
	fi, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("cross-device move only supports regular files")
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return os.Remove(src)
}

func deleteFile(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := kit.RequireStr(req, "path")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		roots := Roots(&k.Cfg.Tools)
		p, err := Resolve(raw, roots)
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := checkPath(k, p, true); err != nil {
			return kit.ResultError("%v", err), nil
		}
		for _, r := range roots {
			if resolveRoot(r) == p {
				return kit.ResultError("refusing to delete sandbox root %q", p), nil
			}
		}
		recursive := false
		if _, ok := kit.Args(req)["recursive"]; ok {
			recursive = kit.BoolArg(req, "recursive")
		}
		if recursive {
			err = os.RemoveAll(p)
		} else {
			err = os.Remove(p)
		}
		if err != nil {
			return kit.ResultError("delete: %v", err), nil
		}
		return kit.ResultJSON(map[string]any{"path": p, "deleted": true}), nil
	}
}
