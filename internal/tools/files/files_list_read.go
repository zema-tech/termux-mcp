package files

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/security"
	"termux-mcp/internal/tools/kit"
)

type dirEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size,omitempty"`
	ModTime string `json:"mod_time,omitempty"`
}

func listDir(k *kit.Kit) server.ToolHandlerFunc {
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
		entries, err := os.ReadDir(p)
		if err != nil {
			return kit.ResultError("read dir: %v", err), nil
		}
		nameFilter := kit.StrArg(req, "name_contains")
		minSize := int64(kit.NumArg(req, "min_size"))
		maxSize := int64(kit.NumArg(req, "max_size"))
		out := make([]dirEntry, 0, len(entries))
		for _, e := range entries {
			if nameFilter != "" && !strings.Contains(e.Name(), nameFilter) {
				continue
			}
			info, ierr := e.Info()
			sz := int64(0)
			var mod time.Time
			if ierr == nil {
				sz = info.Size()
				mod = info.ModTime()
			}
			if !e.IsDir() {
				if minSize > 0 && sz < minSize {
					continue
				}
				if maxSize > 0 && sz > maxSize {
					continue
				}
			}
			out = append(out, dirEntry{Name: e.Name(), Path: filepath.Join(p, e.Name()), IsDir: e.IsDir(), Size: sz, ModTime: mod.UTC().Format(time.RFC3339)})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		return kit.ResultJSON(map[string]any{"path": p, "count": len(out), "entries": out}), nil
	}
}

func readFile(k *kit.Kit) server.ToolHandlerFunc {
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
		limit := k.Cfg.Tools.MaxReadBytes
		if limit <= 0 {
			limit = k.Cfg.Exec.MaxOutputBytes
		}
		if limit <= 0 {
			limit = 1 << 20
		}
		max := int64(100000)
		if max > limit {
			max = limit
		}
		if m := int64(math.Round(kit.NumArg(req, "max_chars"))); m > 0 && m < max {
			max = m
		}
		if m := int64(math.Round(kit.NumArg(req, "limit"))); m > 0 {
			if m < max {
				max = m
			}
		}
		offset := int64(math.Round(kit.NumArg(req, "offset")))
		if offset < 0 {
			offset = 0
		}
		f, err := os.Open(p)
		if err != nil {
			return kit.ResultError("read file: %v", err), nil
		}
		if offset > 0 {
			if _, err := f.Seek(offset, io.SeekStart); err != nil {
				_ = f.Close()
				return kit.ResultError("seek file: %v", err), nil
			}
		}
		data, err := io.ReadAll(io.LimitReader(f, max+1))
		closeErr := f.Close()
		if err != nil {
			return kit.ResultError("read file: %v", err), nil
		}
		if closeErr != nil {
			return kit.ResultError("close file: %v", closeErr), nil
		}
		truncated := int64(len(data)) > max
		if truncated {
			data = data[:max]
		}
		content, err := security.GuardRead(p, string(data))
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		return kit.ResultJSON(map[string]any{
			"path":      p,
			"offset":    offset,
			"size":      len(content),
			"truncated": truncated,
			"content":   content,
		}), nil
	}
}
