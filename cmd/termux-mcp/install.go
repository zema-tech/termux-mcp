package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"termux-mcp/internal/config"
	vpkg "termux-mcp/internal/version"
)

// runInstall is the in-binary setup, for when the binary is already on the
// device (downloaded from Releases or built from source): it creates the
// config with a fresh auth token, registers the termux-services service and
// the Termux:Boot entry, and prints the next steps. It is idempotent —
// re-running it never wipes an existing config or token. The full
// download-and-install path remains scripts/install.sh.
func runInstall(args []string) {
	printBanner()
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	cfgPath := fs.String("config", envOr("TERMUX_MCP_CONFIG", ""), "path to config.yaml")
	noService := fs.Bool("no-service", false, "skip termux-services registration")
	noBoot := fs.Bool("no-boot", false, "skip Termux:Boot entry")
	_ = fs.Parse(args)

	path := *cfgPath
	if path == "" {
		path = config.DefaultPath()
	}
	dir := filepath.Dir(path)

	section("Install")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		fatalInstall("create config dir", err)
	}
	_ = os.Chmod(dir, 0o700)
	kv("config dir", dir)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		out, err := yaml.Marshal(config.Default())
		if err != nil {
			fatalInstall("render default config", err)
		}
		if err := os.WriteFile(path, out, 0o600); err != nil {
			fatalInstall("write config", err)
		}
		fmt.Printf("  %s config created %s\n", checkMark(true), dim(path))
	} else {
		fmt.Printf("  %s config already exists %s\n", checkMark(true), dim(path))
	}

	cfg, err := config.Load(path)
	if err != nil {
		fatalInstall("load config", err)
	}
	if cfg.Auth.Token == "" {
		if err := persistToken(path, newToken()); err != nil {
			fatalInstall("write auth token", err)
		}
		fmt.Printf("  %s auth token generated %s\n", checkMark(true), dim("(stored in config, not shown)"))
	} else {
		fmt.Printf("  %s auth token already set\n", checkMark(true))
	}

	prefix := os.Getenv("PREFIX")
	if !*noService && prefix != "" {
		if err := registerService(prefix, path); err != nil {
			fmt.Printf("  %s service registration skipped %s\n", amber("!"), dim(err.Error()))
		} else {
			fmt.Printf("  %s termux-services service registered %s\n", checkMark(true), dim("(start: sv up termux-mcp)"))
		}
	}
	if !*noBoot {
		if err := registerBoot(path); err != nil {
			fmt.Printf("  %s Termux:Boot entry skipped %s\n", amber("!"), dim(err.Error()))
		} else {
			fmt.Printf("  %s Termux:Boot entry installed\n", checkMark(true))
		}
	}

	section("Next steps")
	fmt.Println("  termux-mcp doctor        check the environment")
	fmt.Println("  termux-mcp status        see config, auth and tools")
	fmt.Println("  termux-mcp serve stdio   local MCP for your AI client")
	fmt.Println("  termux-mcp serve http    LAN endpoint · tunnel start for remote")
	fmt.Println()
}

func fatalInstall(step string, err error) {
	fmt.Fprintf(os.Stderr, "%s %s: %v\n", red("✗"), step, err)
	os.Exit(1)
}

func registerService(prefix, cfgPath string) error {
	svcDir := filepath.Join(prefix, "var", "service", "termux-mcp")
	if err := os.MkdirAll(filepath.Join(svcDir, "log"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(prefix, "var", "log", "termux-mcp"), 0o755); err != nil {
		return err
	}
	run := "#!/data/data/com.termux/files/usr/bin/sh\nexec termux-mcp serve http --config \"" + cfgPath + "\" 2>&1\n"
	if err := os.WriteFile(filepath.Join(svcDir, "run"), []byte(run), 0o755); err != nil {
		return err
	}
	logRun := "#!/data/data/com.termux/files/usr/bin/sh\nexec svlogger \"" + filepath.Join(prefix, "var", "log", "termux-mcp") + "\"\n"
	return os.WriteFile(filepath.Join(svcDir, "log", "run"), []byte(logRun), 0o755)
}

func registerBoot(cfgPath string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	bootDir := filepath.Join(home, ".termux", "boot")
	if fi, err := os.Stat(bootDir); err != nil || !fi.IsDir() {
		return fmt.Errorf("~/.termux/boot not found (install Termux:Boot)")
	}
	script := "#!/data/data/com.termux/files/usr/bin/sh\ntermux-wake-lock\nexec termux-mcp serve http --config \"" + cfgPath + "\"\n"
	return os.WriteFile(filepath.Join(bootDir, "start-mcp.sh"), []byte(script), 0o755)
}

// runUpdateCheck reports whether a newer release exists, without installing.
func runUpdateCheck() error {
	repo := repoSlug(envOr("TERMUX_MCP_REPO", defaultRepo))
	if repo == "" {
		return fmt.Errorf("invalid TERMUX_MCP_REPO")
	}
	latest, err := fetchLatestVersion(repo)
	if err != nil {
		return err
	}
	section("Update")
	kv("installed", vpkg.Version)
	kv("latest", latest)
	if latest == vpkg.Version {
		fmt.Printf("  %s already up to date\n", checkMark(true))
	} else {
		fmt.Printf("  %s update available — run: %s\n", amber("↑"), bold("termux-mcp update"))
	}
	fmt.Println()
	return nil
}
