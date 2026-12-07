package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/tools/kit"
)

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
