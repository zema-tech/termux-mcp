// Package config loads, validates and sanitizes the YAML server config
// with environment-variable overrides (TERMUX_MCP_*).
package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the full server configuration tree.
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Auth     AuthConfig     `yaml:"auth"`
	Tools    ToolsConfig    `yaml:"tools"`
	Exec     ExecConfig     `yaml:"exec"`
	Audit    AuditConfig    `yaml:"audit"`
	Logging  LoggingConfig  `yaml:"logging"`
	Security SecurityConfig `yaml:"security"`
}

type ServerConfig struct {
	Mode         string `yaml:"mode"` // stdio | http
	Bind         string `yaml:"bind"` // 127.0.0.1 (loopback default)
	Port         int    `yaml:"port"`
	MaxBodyBytes int64  `yaml:"max_body_bytes"`
	MaxSessions  int    `yaml:"max_sessions"`
}

type AuthConfig struct {
	Token      string `yaml:"token"`
	Require    bool   `yaml:"require"`     // enforce token even on loopback
	OAuth      bool   `yaml:"oauth"`       // enable OAuth 2.1 + PKCE endpoints
	PublicBase string `yaml:"public_base"` // e.g. https://xxx.trycloudflare.com
}

type ToolsConfig struct {
	EnableSensitive             bool     `yaml:"enable_sensitive"`
	EnableDangerous             bool     `yaml:"enable_dangerous"`
	Allow                       []string `yaml:"allow"`
	Deny                        []string `yaml:"deny"`
	FileRoots                   []string `yaml:"file_roots"`
	FileReadonlyRoots           []string `yaml:"file_readonly_roots"`             // roots that allow only read/list (no write/move/delete)
	FileDenyPatterns            []string `yaml:"file_deny_patterns"`              // regex patterns; matching paths are always rejected
	MaxReadBytes                int64    `yaml:"max_read_bytes"`                  // hard cap for read_file (0 = use exec.max_output_bytes)
	WriteFileMode               string   `yaml:"write_file_mode"`                 // octal mode for new files, default "0600"
	RateLimitDangerousPerMinute int      `yaml:"rate_limit_dangerous_per_minute"` // 0 = disabled; soft limit for dangerous tools
}

type ExecConfig struct {
	DefaultTimeoutSeconds int      `yaml:"default_timeout_seconds"`
	MaxOutputBytes        int64    `yaml:"max_output_bytes"`
	MaxTaskLogBytes       int64    `yaml:"max_task_log_bytes"` // per-stream cap for background task logs
	ShellAllowed          bool     `yaml:"shell_allowed"`
	ShellAllowPatterns    []string `yaml:"shell_allow_patterns"`
	ShellDenyPatterns     []string `yaml:"shell_deny_patterns"`
}

type AuditConfig struct {
	Enabled bool   `yaml:"enabled"`
	Dir     string `yaml:"dir"`
}

type LoggingConfig struct {
	Level string `yaml:"level"` // debug | info | warn | error
	JSON  bool   `yaml:"json"`
}

// SecurityConfig is defense-in-depth applied even when sensitive/dangerous tiers are enabled.
type SecurityConfig struct {
	HardMode                  bool     `yaml:"hard_mode"`
	RequireConfirmDangerous   bool     `yaml:"require_confirm_dangerous"`
	RequireConfirmSensitive   bool     `yaml:"require_confirm_sensitive"`
	RequireElevationDangerous bool     `yaml:"require_elevation_dangerous"`
	ElevationTTLSeconds       int      `yaml:"elevation_ttl_seconds"`
	ElevationSecret           string   `yaml:"elevation_secret"`
	UIPackageAllowlist        []string `yaml:"ui_package_allowlist"`
	MaxDangerousPerHour       int      `yaml:"max_dangerous_per_hour"`
	BlockSymlinkWrites        bool     `yaml:"block_symlink_writes"`
}

// Default returns a safe, conservative configuration.
func Default() *Config {
	c := &Config{}
	c.Server.Mode = "stdio"
	c.Server.Bind = "127.0.0.1"
	c.Server.Port = 3000
	c.Server.MaxBodyBytes = 1 << 20 // 1 MiB
	c.Server.MaxSessions = 32
	c.Auth.OAuth = true // enable by default for HTTP clients that require OAuth
	c.Exec.DefaultTimeoutSeconds = 30
	c.Exec.MaxOutputBytes = 1 << 20  // 1 MiB
	c.Exec.MaxTaskLogBytes = 8 << 20 // 8 MiB per stream
	c.Exec.ShellAllowed = false
	c.Exec.ShellAllowPatterns = nil
	c.Tools.WriteFileMode = "0600"
	c.Tools.MaxReadBytes = 0 // 0 = fall back to Exec.MaxOutputBytes
	c.Audit.Enabled = true
	c.Audit.Dir = defaultDataDir()
	c.Logging.Level = "info"
	c.Security.HardMode = true
	c.Security.RequireConfirmDangerous = true
	c.Security.RequireConfirmSensitive = false
	c.Security.RequireElevationDangerous = true
	c.Security.ElevationTTLSeconds = 300
	c.Security.MaxDangerousPerHour = 60
	c.Security.BlockSymlinkWrites = true
	return c
}

// defaultDataDir prefers the Termux prefix so state survives app upgrades.
func defaultDataDir() string {
	if p := os.Getenv("PREFIX"); p != "" {
		return filepath.Join(p, "var", "lib", "termux-mcp")
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".termux-mcp")
	}
	return "."
}

// Load reads the YAML file at path (missing file is OK: defaults + env win),
// applies TERMUX_MCP_* environment overrides, then validates.
//
// When path is empty, the config is discovered in order:
// $TERMUX_MCP_CONFIG, $PREFIX/var/lib/termux-mcp/config.yaml, ./config.yaml.
func Load(path string) (*Config, error) {
	c := Default()
	if path == "" {
		path = discover()
	}
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("read config %s: %w", path, err)
			}
		} else if err := yaml.Unmarshal(data, c); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
	}
	// Empty fields in a user file must not wipe out safe defaults.
	if c.Audit.Dir == "" {
		c.Audit.Dir = defaultDataDir()
	}
	if c.Server.Bind == "" {
		c.Server.Bind = "127.0.0.1"
	}
	applyEnv(c)
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}

// DefaultPath returns the conventional config file location for this
// environment, without requiring that a file already exist there (unlike
// discover, which backs Load and only ever returns a path it found on
// disk). CLI commands that create or rewrite the config file (e.g.
// "token new --write" with no --config flag) use this so they target the
// same location Load would read from on a fresh install.
func DefaultPath() string {
	if p := os.Getenv("TERMUX_MCP_CONFIG"); p != "" {
		return p
	}
	if p := os.Getenv("PREFIX"); p != "" {
		return filepath.Join(p, "var", "lib", "termux-mcp", "config.yaml")
	}
	return "config.yaml"
}

// discover locates a config.yaml in the documented default locations.
// It returns "" when none exists (pure defaults + env then apply).
func discover() string {
	if p := os.Getenv("TERMUX_MCP_CONFIG"); p != "" && fileExists(p) {
		return p
	}
	if p := os.Getenv("PREFIX"); p != "" {
		if c := filepath.Join(p, "var", "lib", "termux-mcp", "config.yaml"); fileExists(c) {
			return c
		}
	}
	if fileExists("config.yaml") {
		return "config.yaml"
	}
	return ""
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

// applyEnv overrides fields from TERMUX_MCP_* environment variables.
func applyEnv(c *Config) {
	setStr(&c.Auth.Token, os.Getenv("TERMUX_MCP_AUTH_TOKEN"))
	setBool(&c.Auth.Require, os.Getenv("TERMUX_MCP_AUTH_REQUIRE"))
	setBool(&c.Auth.OAuth, os.Getenv("TERMUX_MCP_AUTH_OAUTH"))
	setStr(&c.Auth.PublicBase, os.Getenv("TERMUX_MCP_AUTH_PUBLIC_BASE"))
	setStr(&c.Server.Mode, os.Getenv("TERMUX_MCP_SERVER_MODE"))
	setStr(&c.Server.Bind, os.Getenv("TERMUX_MCP_SERVER_BIND"))
	setInt(&c.Server.Port, os.Getenv("TERMUX_MCP_SERVER_PORT"))
	setBool(&c.Tools.EnableSensitive, os.Getenv("TERMUX_MCP_TOOLS_ENABLE_SENSITIVE"))
	setBool(&c.Tools.EnableDangerous, os.Getenv("TERMUX_MCP_TOOLS_ENABLE_DANGEROUS"))
	setList(&c.Tools.Allow, os.Getenv("TERMUX_MCP_TOOLS_ALLOW"))
	setList(&c.Tools.Deny, os.Getenv("TERMUX_MCP_TOOLS_DENY"))
	setList(&c.Tools.FileRoots, os.Getenv("TERMUX_MCP_FILE_ROOTS"))
	setList(&c.Tools.FileReadonlyRoots, os.Getenv("TERMUX_MCP_FILE_READONLY_ROOTS"))
	setList(&c.Tools.FileDenyPatterns, os.Getenv("TERMUX_MCP_FILE_DENY_PATTERNS"))
	setInt64(&c.Tools.MaxReadBytes, os.Getenv("TERMUX_MCP_MAX_READ_BYTES"))
	setStr(&c.Tools.WriteFileMode, os.Getenv("TERMUX_MCP_WRITE_FILE_MODE"))
	setBool(&c.Exec.ShellAllowed, os.Getenv("TERMUX_MCP_EXEC_SHELL_ALLOWED"))
	setInt(&c.Exec.DefaultTimeoutSeconds, os.Getenv("TERMUX_MCP_EXEC_DEFAULT_TIMEOUT_SECONDS"))
	setInt64(&c.Exec.MaxOutputBytes, os.Getenv("TERMUX_MCP_EXEC_MAX_OUTPUT_BYTES"))
	setInt64(&c.Exec.MaxTaskLogBytes, os.Getenv("TERMUX_MCP_EXEC_MAX_TASK_LOG_BYTES"))
	setBool(&c.Audit.Enabled, os.Getenv("TERMUX_MCP_AUDIT_ENABLED"))
	setStr(&c.Audit.Dir, os.Getenv("TERMUX_MCP_AUDIT_DIR"))
	setStr(&c.Logging.Level, os.Getenv("TERMUX_MCP_LOG_LEVEL"))
}

func setStr(dst *string, v string) {
	if v != "" {
		*dst = v
	}
}

func setBool(dst *bool, v string) {
	if v == "" {
		return
	}
	b, err := strconv.ParseBool(v)
	if err == nil {
		*dst = b
	}
}

func setInt(dst *int, v string) {
	if v == "" {
		return
	}
	n, err := strconv.Atoi(v)
	if err == nil {
		*dst = n
	}
}

func setInt64(dst *int64, v string) {
	if v == "" {
		return
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err == nil {
		*dst = n
	}
}

func setList(dst *[]string, v string) {
	if v == "" {
		return
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) > 0 {
		*dst = out
	}
}

// Validate checks the config for unsafe or invalid combinations.
func (c *Config) Validate() error {
	switch c.Server.Mode {
	case "", "stdio":
		c.Server.Mode = "stdio"
	case "http":
	default:
		return fmt.Errorf("server.mode must be \"stdio\" or \"http\", got %q", c.Server.Mode)
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port %d out of range 1-65535", c.Server.Port)
	}
	if c.Exec.DefaultTimeoutSeconds <= 0 {
		return fmt.Errorf("exec.default_timeout_seconds must be > 0")
	}
	if c.Exec.MaxOutputBytes <= 0 {
		return fmt.Errorf("exec.max_output_bytes must be > 0")
	}
	if c.Exec.MaxTaskLogBytes <= 0 {
		return fmt.Errorf("exec.max_task_log_bytes must be > 0")
	}

	if c.Tools.MaxReadBytes < 0 {
		return fmt.Errorf("tools.max_read_bytes must be >= 0")
	}
	if c.Tools.WriteFileMode != "" {
		mode, err := strconv.ParseUint(strings.TrimPrefix(c.Tools.WriteFileMode, "0"), 8, 32)
		if err != nil || mode > 0o777 {
			return fmt.Errorf("tools.write_file_mode must be a valid permission mode such as \"0600\"")
		}
	}
	for _, pattern := range c.Tools.FileDenyPatterns {
		if _, err := regexp.Compile(pattern); err != nil {
			return fmt.Errorf("invalid tools.file_deny_patterns expression %q: %w", pattern, err)
		}
	}

	// Refuse to expose the device without a token on non-loopback binds
	// unless OAuth is enabled (clients can complete the OAuth flow).
	if c.Server.Mode == "http" && c.IsNonLoopback() && !c.Auth.Require && c.Auth.Token == "" && !c.Auth.OAuth {
		return fmt.Errorf("refusing to bind %s without auth.token or auth.oauth: set TERMUX_MCP_AUTH_TOKEN or auth.oauth: true", c.HTTPAddr())
	}

	// Shell is opt-in and allowlist-only: enabling it requires explicit patterns.
	if c.Exec.ShellAllowed && len(c.Exec.ShellAllowPatterns) == 0 {
		return fmt.Errorf("exec.shell_allowed=true requires at least one explicit exec.shell_allow_pattern")
	}
	if c.Security.ElevationTTLSeconds < 0 {
		return fmt.Errorf("security.elevation_ttl_seconds must be >= 0")
	}
	if c.Security.ElevationTTLSeconds == 0 {
		c.Security.ElevationTTLSeconds = 300
	}
	if c.Security.ElevationTTLSeconds > 3600 {
		return fmt.Errorf("security.elevation_ttl_seconds must be <= 3600 (1h)")
	}
	if c.Security.MaxDangerousPerHour < 0 {
		return fmt.Errorf("security.max_dangerous_per_hour must be >= 0")
	}
	return nil
}

// HTTPAddr returns host:port for the HTTP mode.
func (c *Config) HTTPAddr() string {
	return net.JoinHostPort(c.Server.Bind, strconv.Itoa(c.Server.Port))
}

// IsNonLoopback reports whether the configured bind address is not loopback.
// It parses the address as an IP so the whole 127.0.0.0/8 range and ::1 are
// treated as loopback, matching auth.isLoopback. Unparseable hosts fail closed.
func (c *Config) IsNonLoopback() bool {
	h := c.Server.Bind
	if h == "" || h == "localhost" {
		return false
	}
	if ip := net.ParseIP(h); ip != nil {
		return !ip.IsLoopback()
	}
	return true
}

// Sanitized returns a copy with secrets removed, safe for logging/status.
func (c *Config) Sanitized() *Config {
	cp := *c
	cp.Auth.Token = ""
	if cp.Security.ElevationSecret != "" {
		cp.Security.ElevationSecret = "[REDACTED]"
	}
	return &cp
}
