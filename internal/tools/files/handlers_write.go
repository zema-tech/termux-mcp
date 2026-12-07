package files

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/tools/kit"
)

func writeFile(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := kit.RequireStr(req, "path")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		content, err := kit.RequireStr(req, "content")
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
		if err := checkPath(k, p, true); err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := blockSymlinkWrite(k, p); err != nil {
			return kit.ResultError("%v", err), nil
		}
		if int64(len(content)) > k.Cfg.Exec.MaxOutputBytes {
			return kit.ResultError("content too large (%d bytes, cap %d)", len(content), k.Cfg.Exec.MaxOutputBytes), nil
		}
		mode := os.FileMode(0o600)
		if configured := k.Cfg.Tools.WriteFileMode; configured != "" {
			n, err := strconv.ParseUint(strings.TrimPrefix(configured, "0"), 8, 32)
			if err != nil {
				return kit.ResultError("invalid tools.write_file_mode %q: %v", configured, err), nil
			}
			mode = os.FileMode(n)
		}
		if err := os.WriteFile(p, []byte(content), mode); err != nil {
			return kit.ResultError("write file: %v", err), nil
		}
		return kit.ResultJSON(map[string]any{"path": p, "bytes_written": len(content)}), nil
	}
}

func writeFileBase64(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := kit.RequireStr(req, "path")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		b64, err := kit.RequireStr(req, "content_base64")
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
		if err := checkPath(k, p, true); err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := blockSymlinkWrite(k, p); err != nil {
			return kit.ResultError("%v", err), nil
		}
		data, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			data, err = base64.RawStdEncoding.DecodeString(b64)
			if err != nil {
				return kit.ResultError("invalid base64: %v", err), nil
			}
		}
		if int64(len(data)) > k.Cfg.Exec.MaxOutputBytes {
			return kit.ResultError("content too large (%d bytes)", len(data)), nil
		}
		mode := os.FileMode(0o600)
		if configured := k.Cfg.Tools.WriteFileMode; configured != "" {
			n, err := strconv.ParseUint(strings.TrimPrefix(configured, "0"), 8, 32)
			if err != nil {
				return kit.ResultError("invalid write_file_mode: %v", err), nil
			}
			mode = os.FileMode(n)
		}
		appendMode := false
		if args, ok := req.Params.Arguments.(map[string]any); ok {
			if v, ok := args["append"].(bool); ok {
				appendMode = v
			}
		}
		if appendMode {
			f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, mode)
			if err != nil {
				return kit.ResultError("open: %v", err), nil
			}
			_, werr := f.Write(data)
			cerr := f.Close()
			if werr != nil {
				return kit.ResultError("write: %v", werr), nil
			}
			if cerr != nil {
				return kit.ResultError("close: %v", cerr), nil
			}
		} else {
			if err := os.WriteFile(p, data, mode); err != nil {
				return kit.ResultError("write: %v", err), nil
			}
		}
		fi, _ := os.Stat(p)
		sz := int64(0)
		if fi != nil {
			sz = fi.Size()
		}
		return kit.ResultJSON(map[string]any{"path": p, "bytes": len(data), "size": sz, "append": appendMode}), nil
	}
}

func downloadFile(k *kit.Kit) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url, err := kit.RequireStr(req, "url")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		out, err := kit.RequireStr(req, "output")
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		p, err := Resolve(out, Roots(&k.Cfg.Tools))
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if err := checkPath(k, p, true); err != nil {
			return kit.ResultError("%v", err), nil
		}
		args := []string{"-o", p}
		if t := kit.StrArg(req, "title"); t != "" {
			args = append(args, "-t", t)
		}
		if d := kit.StrArg(req, "description"); d != "" {
			args = append(args, "-d", d)
		}
		args = append(args, url)
		res, err := k.Run(ctx, "termux-download", args, 0)
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if res.ExitCode != 0 {
			return kit.ResultError("termux-download exited %d: %s", res.ExitCode, strings.TrimSpace(res.Stderr)), nil
		}
		return kit.ResultText("downloaded to %s", p), nil
	}
}

func shareFile(k *kit.Kit) server.ToolHandlerFunc {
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
		res, err := k.Run(ctx, "termux-share", []string{p}, 0)
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if res.ExitCode != 0 {
			return kit.ResultError("termux-share exited %d: %s", res.ExitCode, strings.TrimSpace(res.Stderr)), nil
		}
		return kit.ResultText("share sheet opened for %s", p), nil
	}
}

func mediaScan(k *kit.Kit) server.ToolHandlerFunc {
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
		res, err := k.Run(ctx, "termux-media-scan", []string{p}, 0)
		if err != nil {
			return kit.ResultError("%v", err), nil
		}
		if res.ExitCode != 0 {
			return kit.ResultError("termux-media-scan exited %d: %s", res.ExitCode, strings.TrimSpace(res.Stderr)), nil
		}
		return kit.ResultText("media scan queued for %s", p), nil
	}
}
