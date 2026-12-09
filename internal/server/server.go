// Package server wires the registry into an mcp-go MCPServer and exposes
// stdio and Streamable HTTP entrypoints with audit + auth middleware.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	mcp "github.com/mark3labs/mcp-go/mcp"
	mcpgo "github.com/mark3labs/mcp-go/server"

	"termux-mcp/internal/audit"
	"termux-mcp/internal/auth"
	"termux-mcp/internal/config"
	"termux-mcp/internal/oauth"
	"termux-mcp/internal/registry"
	"termux-mcp/internal/security"
	"termux-mcp/internal/tasks"
	"termux-mcp/internal/tools/files"
	"termux-mcp/internal/version"
)

var started = time.Now()

var (
	dangerousMu    sync.Mutex
	dangerousCalls []time.Time
)

func allowDangerous(limitPerMin int) bool {
	if limitPerMin <= 0 {
		return true
	}
	dangerousMu.Lock()
	defer dangerousMu.Unlock()
	now := time.Now()
	cutoff := now.Add(-time.Minute)
	kept := dangerousCalls[:0]
	for _, t := range dangerousCalls {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	dangerousCalls = kept
	if len(dangerousCalls) >= limitPerMin {
		return false
	}
	dangerousCalls = append(dangerousCalls, now)
	return true
}

// BuildMCP constructs the MCPServer from the filtered registry, wrapping
// every handler with audit logging.
func BuildMCP(reg *registry.Registry, cfg *config.Config, al *audit.Logger) *mcpgo.MCPServer {
	srv := mcpgo.NewMCPServer(version.Name, version.Version,
		mcpgo.WithToolCapabilities(true),
		mcpgo.WithInstructions("Termux MCP server. Grants access to device, SMS, media, files, clipboard and (opt-in) shell/UI tools."),
	)
	var tools []mcpgo.ServerTool
	for _, t := range reg.Filtered(&cfg.Tools) {
		h := t.Handler
		tier := t.Meta.Tier
		wrapped := func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			args, _ := req.Params.Arguments.(map[string]any)
			if args == nil {
				args = map[string]any{}
			}
			if err := security.Global.Check(&cfg.Security, tier, req.Params.Name, args); err != nil {
				return mcp.NewToolResultErrorf("%v", err), nil
			}
			if tier == registry.TierDangerous && !allowDangerous(cfg.Tools.RateLimitDangerousPerMinute) {
				return mcp.NewToolResultErrorf("rate limit: too many dangerous tool calls per minute"), nil
			}
			start := time.Now()
			res, err := h(ctx, req)
			e := audit.Entry{
				Time:       time.Now(),
				Caller:     "mcp",
				Tool:       req.Params.Name,
				Args:       args,
				DurationMS: time.Since(start).Milliseconds(),
			}
			if err != nil {
				e.Error = err.Error()
			} else if res != nil && res.IsError {
				e.Error = "tool_error"
			}
			_ = al.Log(e)
			return res, err
		}
		tools = append(tools, mcpgo.ServerTool{Tool: t.Def, Handler: wrapped})
	}
	srv.AddTools(tools...)
	return srv
}

// RunStdio serves MCP over stdin/stdout (local mode).
func RunStdio(s *mcpgo.MCPServer) error {
	return mcpgo.ServeStdio(s)
}

// RunHTTP serves MCP over Streamable HTTP behind auth and logging middleware.
func RunHTTP(s *mcpgo.MCPServer, cfg *config.Config, mgr *tasks.Manager) error {
	// Stateless Streamable HTTP: required behind Cloudflare quick tunnels and
	// multi-edge clients (Grok/Claude). Stateful mode binds tools/list to an
	// in-memory Mcp-Session-Id that is often lost across tunnel hops → empty
	// tool lists after a successful OAuth handshake.
	//
	// WithDisableLocalhostProtection: mcp-go rejects non-localhost Host on
	// loopback connections (DNS rebinding protection). Tunnels (localhost.run,
	// cloudflared, …) preserve the public Host while proxying to 127.0.0.1,
	// which otherwise yields 403 and empty tools in Composio/Grok. Bearer +
	// OAuth already gate /mcp.
	mcpHandler := mcpgo.NewStreamableHTTPServer(s,
		mcpgo.WithEndpointPath("/mcp"),
		mcpgo.WithStateLess(true),
		mcpgo.WithDisableLocalhostProtection(true),
	)

	var oauthSrv *oauth.Server
	if cfg.Auth.OAuth {
		store := ""
		if cfg.Audit.Dir != "" {
			store = filepath.Join(cfg.Audit.Dir, "oauth-clients.json")
		}
		oauthSrv = oauth.New(cfg.Auth.PublicBase, store)
		oauthSrv.SetStaticBearer(cfg.Auth.Token)
		oauthSrv.SetConsentInfo(consentInfo(cfg))
	}

	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpHandler)
	mux.Handle("/terminal/stream", TerminalStreamHandler(mgr, mgr.Dir()))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":         "ok",
			"name":           version.Name,
			"version":        version.Version,
			"uptime_seconds": int64(time.Since(started).Seconds()),
			"oauth":          cfg.Auth.OAuth,
			"transport":      "streamable-http-stateless",
		})
	})
	if oauthSrv != nil {
		oauthSrv.Mount(mux)
		slog.Info("oauth 2.1 enabled", "endpoints", "/.well-known/oauth-*, /oauth/*", "clients_store", oauthSrv.StorePath)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	var h http.Handler = mux
	h = withMaxBody(h, cfg.Server.MaxBodyBytes)
	var oauthValidator auth.TokenValidator
	if oauthSrv != nil {
		oauthValidator = oauthSrv
	}
	h = auth.RequireBearer(h, cfg.Auth.Token, cfg.Auth.Require, oauthValidator)
	h = withCORS(h)
	h = withLogging(h)

	srv := &http.Server{
		Addr:    cfg.HTTPAddr(),
		Handler: h,
		// Slow-loris / idle-connection bounds. No WriteTimeout: MCP
		// Streamable HTTP and /terminal/stream are long-lived responses.
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	slog.Info("http server listening", "addr", cfg.HTTPAddr(), "mcp", "stateless streamable-http")
	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("http server: %w", err)
	}
	return nil
}

func withMaxBody(next http.Handler, max int64) http.Handler {
	if max <= 0 {
		max = 1 << 20
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, max)
		next.ServeHTTP(w, r)
	})
}

// withCORS allows browser-based MCP clients and preflight OPTIONS through
// tunnels. Credentials stay on Authorization headers (not cookies).
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Mcp-Session-Id, Mcp-Protocol-Version, Last-Event-ID")
		w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id, Mcp-Protocol-Version")
		w.Header().Set("Access-Control-Max-Age", "600")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("http", "method", r.Method, "path", r.URL.Path, "remote", r.RemoteAddr, "ms", time.Since(start).Milliseconds())
	})
}

// consentInfo builds the effective-permissions summary for the OAuth
// consent page. FileRoots goes through files.Roots so an empty config list
// shows the real defaults ($HOME + /sdcard), not "no roots".
func consentInfo(cfg *config.Config) oauth.ConsentInfo {
	return oauth.ConsentInfo{
		Sensitive: cfg.Tools.EnableSensitive,
		Dangerous: cfg.Tools.EnableDangerous,
		Shell:     cfg.Exec.ShellAllowed,
		FileRoots: files.Roots(&cfg.Tools),
	}
}
