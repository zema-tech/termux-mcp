package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"termux-mcp/internal/audit"
	"termux-mcp/internal/config"
	"termux-mcp/internal/registry"
	"termux-mcp/internal/tools"
	vpkg "termux-mcp/internal/version"
)

// --- terminal styling -------------------------------------------------------
// Colors only when stdout is a terminal and NO_COLOR is unset, so piped
// output, logs and MCP stdio traffic stay clean.

func colorEnabled() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func paint(code, s string) string {
	if !colorEnabled() {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func bold(s string) string  { return paint("1", s) }
func dim(s string) string   { return paint("2", s) }
func green(s string) string { return paint("1;32", s) }
func amber(s string) string { return paint("1;33", s) }
func red(s string) string   { return paint("1;31", s) }

func section(title string) {
	fmt.Printf("\n%s %s\n", bold("▸"), bold(title))
}

func kv(key, value string) {
	fmt.Printf("  %-18s %s\n", dim(key), value)
}

func onOff(b bool) string {
	if b {
		return green("on")
	}
	return dim("off")
}

func checkMark(ok bool) string {
	if ok {
		return green("✓")
	}
	return red("✗")
}

// --- help -------------------------------------------------------------------

func printHelp() {
	printBanner()
	fmt.Printf("%s %s — MCP server for your Android device\n\n", bold("termux-mcp"), dim(vpkg.Version))
	fmt.Println(bold("Usage"))
	fmt.Println("  termux-mcp <command> [flags]")
	section("Serve")
	fmt.Println("  serve stdio            local MCP over stdio (default)")
	fmt.Println("  serve http             Streamable HTTP endpoint (LAN)")
	fmt.Println("  tunnel start           public Cloudflare quick tunnel")
	section("Inspect")
	fmt.Println("  status                 config, auth, tiers and tool counts")
	fmt.Println("  tools [--enabled]      list tools by module and tier")
	fmt.Println("  config [path|show]     config file location / sanitized config")
	fmt.Println("  doctor                 environment diagnostics")
	section("Manage")
	fmt.Println("  install                set up config, token, service and boot entry")
	fmt.Println("  token new [--write]    generate a bearer token")
	fmt.Println("  token rotate           rotate the token in config")
	fmt.Println("  update [--check]       update to the latest release (checksum-verified)")
	fmt.Println("  upgrade                alias for update")
	fmt.Println("  completion <shell>     bash | zsh | fish completion script")
	fmt.Println("  version                print version")
	fmt.Printf("\n%s\n", dim("Global: --config PATH on serve/doctor/status/tools/config · TERMUX_MCP_NO_BANNER=1 hides the banner · NO_COLOR disables colors"))
}

// --- shared loading ---------------------------------------------------------

func loadConfigForCLI(args []string) (*config.Config, string) {
	fs := flag.NewFlagSet("cli", flag.ExitOnError)
	cfgPath := fs.String("config", envOr("TERMUX_MCP_CONFIG", ""), "path to config.yaml")
	_ = fs.Parse(args)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s config: %v\n", red("✗"), err)
		os.Exit(1)
	}
	path := *cfgPath
	if path == "" {
		path = config.DefaultPath()
	}
	return cfg, path
}

func toolCatalog(cfg *config.Config) *registry.Registry {
	reg := registry.New()
	if err := tools.RegisterAll(reg, cfg, audit.Disabled(), nil); err != nil {
		fmt.Fprintf(os.Stderr, "%s tools: %v\n", red("✗"), err)
		os.Exit(1)
	}
	return reg
}

// --- status -----------------------------------------------------------------

func runStatus(args []string) {
	printBanner()
	cfg, path := loadConfigForCLI(args)
	reg := toolCatalog(cfg)
	all := reg.All()
	enabled := reg.Filtered(&cfg.Tools)

	section("Server")
	kv("version", vpkg.Version)
	kv("mode", cfg.Server.Mode)
	kv("http", "http://"+cfg.HTTPAddr())
	kv("config", path)

	section("Auth")
	if cfg.Auth.Token != "" {
		kv("token", green("set")+" "+dim("(not shown)"))
	} else {
		kv("token", red("missing")+" "+dim("— run: termux-mcp token new --write"))
	}
	kv("require", onOff(cfg.Auth.Require))
	kv("oauth", onOff(cfg.Auth.OAuth))

	section("Permission tiers")
	kv("safe", green("on"))
	kv("sensitive", onOff(cfg.Tools.EnableSensitive))
	kv("dangerous", onOff(cfg.Tools.EnableDangerous))
	kv("shell", onOff(cfg.Exec.ShellAllowed))
	kv("hard mode", onOff(cfg.Security.HardMode))

	section("Tools")
	kv("enabled", fmt.Sprintf("%s %s", bold(fmt.Sprint(len(enabled))), dim(fmt.Sprintf("of %d registered", len(all)))))
	byModule := map[string]int{}
	for _, t := range enabled {
		byModule[t.Meta.Module]++
	}
	mods := make([]string, 0, len(byModule))
	for m := range byModule {
		mods = append(mods, m)
	}
	sort.Strings(mods)
	for _, m := range mods {
		kv(m, fmt.Sprint(byModule[m]))
	}
	kv("audit", onOff(cfg.Audit.Enabled))
	fmt.Println()
}

// --- tools ------------------------------------------------------------------

func runTools(args []string) {
	onlyEnabled := false
	rest := []string{}
	for _, a := range args {
		if a == "--enabled" {
			onlyEnabled = true
		} else {
			rest = append(rest, a)
		}
	}
	cfg, _ := loadConfigForCLI(rest)
	reg := toolCatalog(cfg)
	list := reg.All()
	if onlyEnabled {
		list = reg.Filtered(&cfg.Tools)
	}
	byModule := map[string][]registry.Tool{}
	for _, t := range list {
		byModule[t.Meta.Module] = append(byModule[t.Meta.Module], t)
	}
	mods := make([]string, 0, len(byModule))
	for m := range byModule {
		mods = append(mods, m)
	}
	sort.Strings(mods)
	for _, m := range mods {
		section(fmt.Sprintf("%s %s", m, dim(fmt.Sprintf("(%d)", len(byModule[m])))))
		for _, t := range byModule[m] {
			tier := string(t.Meta.Tier)
			switch t.Meta.Tier {
			case registry.TierSensitive:
				tier = amber(tier)
			case registry.TierDangerous:
				tier = red(tier)
			default:
				tier = green(tier)
			}
			state := ""
			if !onlyEnabled && !registry.Enabled(t.Def.Name, t.Meta.Tier, &cfg.Tools) {
				state = " " + dim("(disabled)")
			}
			fmt.Printf("  %-28s %s%s\n", t.Def.Name, tier, state)
		}
	}
	fmt.Printf("\n%s\n", dim(fmt.Sprintf("%d tools · tiers: safe always on, sensitive/dangerous opt-in in config", len(list))))
}

// --- config -----------------------------------------------------------------

func runConfig(args []string) {
	sub := "show"
	rest := []string{}
	for _, a := range args {
		if a == "path" || a == "show" {
			sub = a
		} else {
			rest = append(rest, a)
		}
	}
	cfg, path := loadConfigForCLI(rest)
	if sub == "path" {
		fmt.Println(path)
		return
	}
	out, _ := yaml.Marshal(cfg.Sanitized())
	fmt.Printf("%s %s\n%s", dim("#"), path, string(out))
}

// --- completion -------------------------------------------------------------

func runCompletion(args []string) {
	shell := ""
	if len(args) > 0 {
		shell = args[0]
	}
	cmds := "serve tunnel install status tools config doctor token update upgrade completion version help"
	switch shell {
	case "bash":
		fmt.Printf("complete -W %q termux-mcp\n", cmds)
	case "zsh":
		fmt.Printf("#compdef termux-mcp\n_arguments '1:command:(%s)'\n", cmds)
	case "fish":
		for _, c := range strings.Fields(cmds) {
			fmt.Printf("complete -c termux-mcp -n '__fish_use_subcommand' -a %s\n", c)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: termux-mcp completion <bash|zsh|fish>")
		os.Exit(2)
	}
}
