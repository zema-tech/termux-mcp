<!--
  termux-mcp · project landing page
  Keep commands, permissions and configuration examples aligned with the implementation.
-->

<div align="center">

# ⌁ termux-mcp

### Your Android device. Your AI agent. One MCP connection.

**Turn your Android device into a permission-controlled MCP tool server.**

Connect AI assistants and agents to the capabilities already on your phone: device status, files, media, communication, UI automation and more. Run locally through stdio, expose a protected Streamable HTTP endpoint, or connect from anywhere through a Cloudflare quick tunnel.

[![CI](https://github.com/zema-tech/termux-mcp/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/zema-tech/termux-mcp/actions/workflows/ci.yml)
[![GitHub stars](https://img.shields.io/github/stars/zema-tech/termux-mcp?style=flat&logo=github&color=yellow)](https://github.com/zema-tech/termux-mcp/stargazers)
[![Go](https://img.shields.io/badge/Go-1.25.5%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Android](https://img.shields.io/badge/Android-Termux-3DDC84?logo=android&logoColor=white)](https://termux.dev/)
[![Protocol](https://img.shields.io/badge/Protocol-MCP-7357FF)](https://modelcontextprotocol.io/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

**[Watch the demo](https://youtu.be/nLKPv9LPL1Y)** · **[Quick start](#quick-start)** · **[Remote access](docs/REMOTE_ACCESS.md)** · **[Security model](docs/SECURITY.md)**

[**Documentation**](#documentation) · [**Report a bug**](https://github.com/zema-tech/termux-mcp/issues) · [**Contribute**](CONTRIBUTING.md)

<p align="center">
  <a href="#quick-start"><img src="https://img.shields.io/badge/Install-one--liner-0A66C2?style=for-the-badge&logo=gnubash&logoColor=white" alt="Install one-liner" height="40"></a>
  <a href="https://github.com/zema-tech/termux-mcp/releases/latest"><img src="https://img.shields.io/badge/GitHub-Releases-181717?style=for-the-badge&logo=github&logoColor=white" alt="GitHub Releases" height="40"></a>
  <a href="https://termux.dev/"><img src="https://img.shields.io/badge/Termux-Android-3DDC84?style=for-the-badge&logo=android&logoColor=white" alt="Termux" height="40"></a>
  <a href="docs/REMOTE_ACCESS.md"><img src="https://img.shields.io/badge/Remote-Cloudflare_Tunnel-F38020?style=for-the-badge&logo=cloudflare&logoColor=white" alt="Cloudflare Tunnel" height="40"></a>
</p>

<p align="center">
  <img src="assets/termux-mcp-hero.svg" alt="termux-mcp connects an AI client to Android device tools through a secure MCP bridge" width="100%">
</p>

<p align="center"><sub>Android · Termux · Go · Model Context Protocol · Permission-controlled device access</sub></p>

</div>

---

## Contents

- [Why termux-mcp](#why-termux-mcp)
- [Compatible AI agents & clients](#compatible-ai-agents--clients)
- [What you can do](#what-you-can-do)
- [Tool modules](#tool-modules)
- [How it fits](#how-it-fits)
- [Quick start](#quick-start)
- [Connect your AI client](#connect-your-ai-client)
- [Local, LAN and remote access](#local-lan-and-remote-access)
- [How it works](#how-it-works)
- [Security](#security)
- [Configuration](#configuration)
- [Development](#development)
- [FAQ](#faq)
- [Limitations](#limitations)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)

**Guides:** [Installation](scripts/install.sh) · [Configuration reference](docs/CONFIGURATION.md) · [Remote access](docs/REMOTE_ACCESS.md) · [Security model](docs/SECURITY.md) · [Contributing](CONTRIBUTING.md)

## Why termux-mcp

Your phone already has a camera, sensors, storage, connectivity, applications and access to Android services. But an AI agent cannot safely use those capabilities just because it can chat with you.

**termux-mcp is the controlled bridge between an MCP client and your Android device.** It exposes selected device capabilities as tools, then applies authentication, permission tiers and policy checks before those tools can run.

- **One endpoint, many agents** — connect MCP-compatible clients without writing a separate Android integration for each one.
- **Your device stays the execution environment** — Android and Termux perform the actual device-side operations.
- **Local or remote** — use stdio, Streamable HTTP on your LAN, or a Cloudflare quick tunnel.
- **Permission-aware by design** — sensitive and dangerous modules are gated; shell execution is opt-in.
- **Defense in depth** — hard mode, time-boxed elevation, and an always-on secret guard stay active even when tiers are enabled.
- **Built for automation** — device tools, files, media, UI actions and background tasks through a consistent MCP interface.
- **Small deployment footprint** — a Go binary designed to run inside Termux.

> **Important:** this is not unrestricted remote control. A tool is available only when its module is enabled, its policy allows the operation, and the required Android/Termux permissions and companion packages are present.

## Compatible AI agents & clients

Any client that speaks **MCP** (stdio or Streamable HTTP) can use termux-mcp. Point it at the local binary or at your authenticated HTTP / tunnel URL.

<div align="center">
<table>
<tr>
<td align="center" width="150"><img src="https://cdn.simpleicons.org/anthropic/191919" width="44" height="44" alt="Claude"><br/><b>Claude Code</b></td>
<td align="center" width="150"><img src="https://cdn.simpleicons.org/openai/412991" width="44" height="44" alt="OpenAI"><br/><b>Codex CLI</b></td>
<td align="center" width="150"><img src="https://cdn.simpleicons.org/googlegemini/8E75B2" width="44" height="44" alt="Gemini"><br/><b>Gemini CLI</b></td>
<td align="center" width="150"><img src="https://cdn.simpleicons.org/cursor/000000" width="44" height="44" alt="Cursor"><br/><b>Cursor</b></td>
</tr>
<tr>
<td align="center"><img src="https://cdn.simpleicons.org/visualstudiocode/007ACC" width="44" height="44" alt="VS Code"><br/><b>Cline</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/visualstudiocode/2EA44F" width="44" height="44" alt="Roo Code"><br/><b>Roo Code</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/opencode/FF5C00" width="44" height="44" alt="OpenCode"><br/><b>OpenCode</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/python/3776AB" width="44" height="44" alt="Aider"><br/><b>Aider</b></td>
</tr>
<tr>
<td align="center"><img src="https://cdn.simpleicons.org/continue/1B1B1B" width="44" height="44" alt="Continue"><br/><b>Continue</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/zedindustries/0842A0" width="44" height="44" alt="Zed"><br/><b>Zed</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/jetbrains/000000" width="44" height="44" alt="JetBrains"><br/><b>JetBrains AI</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/discord/5865F2" width="44" height="44" alt="Discord"><br/><b>Discord bots</b></td>
</tr>
</table>

<i>… plus Goose, Qwen Code, Kilo Code, Crush, Windsurf, Claude Desktop, ChatGPT (MCP), any OpenAI-compatible agent host, and custom MCP clients in Python / TypeScript / Go</i>

</div>

Most hosts only need a small MCP config that points at the local server or at your HTTP URL + bearer token.

**stdio (same device):**

```json
{
  "mcpServers": {
    "termux": {
      "command": "termux-mcp",
      "args": ["serve", "stdio"]
    }
  }
}
```

**HTTP / tunnel (laptop → phone):**

```json
{
  "mcpServers": {
    "termux": {
      "url": "https://YOUR-TUNNEL.trycloudflare.com/mcp",
      "headers": {
        "Authorization": "Bearer YOUR_TOKEN"
      }
    }
  }
}
```

Examples live under `examples/python/`, `examples/typescript/` and `examples/clients/`.

## What you can do

<div align="center">

| 📱 Device | 💬 Communication | 🎥 Media |
|:---:|:---:|:---:|
| Battery, sensors, screen, Wi-Fi, location and device details | SMS, contacts, call log, calls and notifications | Camera, audio recording, playback, text-to-speech and speech-to-text |
| 📂 Files | 🖱️ Automation | ⚙️ Operations |
| Sandboxed read/write, search, download, share, move and delete | Screenshots, UI hierarchy, taps, swipes, text input and key events | Shell policy, background tasks, audit log, config and server status |

</div>

### Feature highlights

- **MCP tool surface** — expose Android and Termux capabilities through the Model Context Protocol.
- **Three connection modes** — stdio for local clients, Streamable HTTP for LAN clients, and Cloudflare quick tunnels for remote access.
- **Bearer authentication and OAuth 2.1** — protect HTTP access with static tokens or OAuth discovery, registration, PKCE S256 and device-side consent.
- **Permission tiers** — Safe, Sensitive and Dangerous tool groups with per-tool allow/deny rules.
- **Hard mode** — `confirm=true` plus time-boxed elevation (`request_elevation`) for dangerous actions, even when those tiers are enabled.
- **Always-on secret guard** — blocks secret-like paths (`.env`, private keys, credentials) and redacts API keys / tokens in reads, shell output and audit logs. **Cannot be disabled by config.**
- **Filesystem protection** — sandbox roots, symlink resolution, read-only roots, deny patterns, read limits and restrictive write permissions.
- **Shell controls** — command execution is disabled by default and requires an explicit allowlist when enabled.
- **Background tasks** — launch, inspect and control supported detached tasks.
- **Audit trail** — JSONL events with sensitive argument redaction.
- **Multi-language clients** — examples for Python, TypeScript and common MCP hosts.
- **Termux operations** — environment diagnostics, token management, tunnel startup and updates.

## Tool modules

| Module | Risk tier | Capabilities |
|---|---|---|
| **A · Device & System** | 🟢 Safe | Device information, battery, storage, screen, brightness, volume, vibration, flashlight, Wi-Fi, telephony, sensors and location. |
| **B · Communication** | 🟡 Sensitive | SMS, contacts, call log, calls, notifications and toasts. |
| **C · Media** | 🟡 Sensitive | Camera, audio recording, media player, text-to-speech and speech-to-text. |
| **D · Clipboard & Input** | 🟢 Safe | Clipboard read/write, open URL and open app. |
| **E · Files** | 🟡 Sensitive | List, read, write, download, share, media scan, search, file info, move and delete within configured roots. |
| **F · UI Automation** | 🔴 Dangerous | Screenshots, UI dump, tap, swipe, long-press, text input, key events, wait-for-text, app intents and service status. |
| **G · Shell** | 🟢 Safe* | `execute_command` and `run_script` (python/node/bash/…); *runtime-gated by allowlist. |
| **H · Utility** | 🟢 Safe | Ping, status, config, list tools, effective policy, audit tail, elevation request/status/revoke. |
| **I · Tasks** | 🟢 Safe | Background task status, logs and control. |

\*Shell tools are registered as safe-tier but **disabled until** `exec.shell_allowed` and explicit allow patterns are set.

## How it fits

| | Ad-hoc scripts | Unrestricted ADB/bridge | **termux-mcp** |
|---|---|---|---|
| MCP-native tools | ❌ | ❌ | ✅ |
| Permission tiers | ❌ | ❌ | ✅ Safe / Sensitive / Dangerous |
| Hard mode + elevation | ❌ | ❌ | ✅ |
| Always-on secret guard | ❌ | ❌ | ✅ |
| Audit trail | ❌ | ❌ | ✅ |
| HTTP + OAuth / tunnel | ❌ | partial | ✅ |
| Runs on-device (Termux) | sometimes | host-driven | ✅ |

## Quick start

### Requirements

- [Termux](https://termux.dev/) on Android
- [Termux:API](https://wiki.termux.com/wiki/Termux:API) (for most device tools)
- Network access if you use HTTP or tunnels

### Install

**One-liner** (recommended — installs into Termux, preserves an existing config):

```bash
curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash
```

Prefer to read before you pipe to bash? See [scripts/install.sh](scripts/install.sh). Re-running is safe: configuration is kept and the binary updates to the latest release.

**From releases:** download a prebuilt binary from [GitHub Releases](https://github.com/zema-tech/termux-mcp/releases/latest), place it on `PATH`, then run `termux-mcp doctor`.

**From source:**

```bash
git clone https://github.com/zema-tech/termux-mcp.git
cd termux-mcp
go build -o termux-mcp ./cmd/termux-mcp
```

### Start the server

```bash
termux-mcp doctor          # check environment
termux-mcp serve stdio     # local MCP over stdio
termux-mcp serve http      # Streamable HTTP
```

### Useful commands

| Command | What it does |
|---|---|
| `termux-mcp doctor` | Checks configuration, Termux commands and storage access. |
| `termux-mcp version` | Prints the installed version. |
| `termux-mcp token new` | Generates a bearer token. |
| `termux-mcp token new --write` | Generates and saves a token to the configuration. |
| `termux-mcp token rotate` | Rotates the configured token. |
| `termux-mcp tunnel start` | Starts a Cloudflare quick tunnel after preflight checks. |
| `termux-mcp update` | Installs the latest available release. |

Use `--config PATH` with supported commands to select another configuration file.

## Connect your AI client

### Local · stdio

For an MCP client running in the same Termux environment (or with the binary on `PATH`):

```json
{
  "mcpServers": {
    "termux": {
      "command": "termux-mcp",
      "args": ["serve", "stdio"]
    }
  }
}
```

### LAN · Streamable HTTP

```bash
termux-mcp token new --write
termux-mcp serve http --config "$PREFIX/var/lib/termux-mcp/config.yaml"
```

```json
{
  "mcpServers": {
    "termux": {
      "url": "http://192.168.1.20:3000/mcp",
      "headers": {
        "Authorization": "Bearer YOUR_TOKEN"
      }
    }
  }
}
```

Replace the example IP and token with your own.

### Remote · Cloudflare quick tunnel

```bash
termux-mcp serve http &
termux-mcp tunnel start
```

The command prints a public HTTPS URL after checking that the local HTTP server is listening. Remote access requires authentication: configure a static token with `auth.require: true`, or enable OAuth.

## Local, LAN and remote access

| Mode | When to use | Auth |
|---|---|---|
| **stdio** | Same device / same Termux session | Process isolation |
| **HTTP (loopback)** | Local MCP clients on the phone | Optional token |
| **HTTP (LAN)** | Laptop/desktop on the same network | **Token or OAuth required** for non-loopback |
| **Cloudflare tunnel** | Internet access without opening ports | **Token or OAuth required** |

Details: [docs/REMOTE_ACCESS.md](docs/REMOTE_ACCESS.md).

## How it works

1. An MCP client connects (stdio or Streamable HTTP).
2. The server advertises only tools allowed by the current policy.
3. Each call is checked against tiers, hard-mode gates, path sandbox, shell allowlist and the always-on secret guard.
4. The handler runs via Termux / Termux:API / Android services as needed.
5. The result is returned to the client; the audit log records a redacted event.

Inspect live policy with the `effective_policy` tool.

## Security

Full write-up: **[docs/SECURITY.md](docs/SECURITY.md)**.

### Security built into the server

- **Auth** — bearer token and/or OAuth 2.1 + PKCE; non-loopback binds refuse to start without auth.
- **Tiers** — sensitive/dangerous tools stay off until explicitly enabled.
- **Hard mode** (default on) — dangerous tools need `confirm=true` and an active elevation from `request_elevation` (short TTL).
- **Always-on secret guard** — no config flag turns it off:
  - refuses paths like `.env`, `*.pem`, SSH private keys, `credentials.json`
  - redacts API keys and tokens in file content, shell output and audit args
- **Files** — root sandbox, read-only roots, deny regex, max read size, restrictive write modes, optional symlink-write block.
- **Shell** — off by default; allowlist-only when enabled.
- **Audit** — JSONL trail with redaction.

### Before exposing your device

1. Run `termux-mcp doctor`.
2. Set a strong token (`termux-mcp token new --write`) and `auth.require: true` for any non-local bind.
3. Keep `enable_dangerous` off unless you need UI automation — and keep hard mode on.
4. Prefer narrow `file_roots` and shell allow patterns.
5. Prefer Cloudflare tunnel + auth over opening a raw port to the internet.

## Configuration

Copy and adapt [config.example.yaml](config.example.yaml). Presets under `config.presets/` (`safe`, `dev`, `automation`) are starting points.

### Hardened starting profile

```yaml
server:
  mode: http
  bind: 127.0.0.1
  port: 3000

auth:
  require: true
  # token: set via termux-mcp token new --write

tools:
  enable_sensitive: false
  enable_dangerous: false
  file_roots:
    - /data/data/com.termux/files/home
  rate_limit_dangerous_per_minute: 10

exec:
  shell_allowed: false

security:
  hard_mode: true
  require_confirm_dangerous: true
  require_elevation_dangerous: true
  elevation_ttl_seconds: 300
  max_dangerous_per_hour: 60
  block_symlink_writes: true

audit:
  enabled: true
```

Environment overrides use the `TERMUX_MCP_*` prefix (see [docs/CONFIGURATION.md](docs/CONFIGURATION.md)).

## Development

### Prerequisites

- Go 1.25.5+
- Android device with Termux for integration testing

### Build from source

```bash
git clone https://github.com/zema-tech/termux-mcp.git
cd termux-mcp
go build -o termux-mcp ./cmd/termux-mcp
```

### Run checks

```bash
gofmt -l .
go test ./...
go vet ./...
```

## FAQ

**Does enabling sensitive/dangerous mean unrestricted access?**  
No. Hard mode still requires confirmation and elevation; the secret guard always runs; shell and file policies still apply.

**Can I turn off the secret guard?**  
No. Path blocks and content redaction for API keys and similar secrets are always on by design.

**How do I grant a short window for UI automation?**  
Call `request_elevation` with `confirm: true` (and `secret` if configured), then pass `confirm: true` on each dangerous tool call. Use `revoke_elevation` when done.

**Where is the audit log?**  
See `effective_policy` / `audit_tail`, or the path under `audit` in your config (defaults under `$PREFIX/var/lib/termux-mcp` on Termux).

## Limitations

- Many tools need Termux:API and matching Android permissions; without them, tools fail at runtime.
- UI automation depends on accessibility / UIAutomator availability and OEM restrictions.
- Remote access is only as safe as your token/OAuth setup and network exposure.
- This project is for personal automation and experimentation — treat production exposure with care.

## Documentation

| Doc | Topic |
|---|---|
| [docs/CONFIGURATION.md](docs/CONFIGURATION.md) | Full configuration reference |
| [docs/REMOTE_ACCESS.md](docs/REMOTE_ACCESS.md) | LAN, tunnels, OAuth |
| [docs/SECURITY.md](docs/SECURITY.md) | Security model, hard mode, secret guard |
| [docs/AI_REVIEW.md](docs/AI_REVIEW.md) | Notes for automated reviewers |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Contributor guide |

## Contributing

Issues and PRs welcome. Please:

1. Keep security defaults safe (fail closed).
2. Add or update tests for policy and path handling.
3. Run `gofmt`, `go test ./...` and `go vet ./...` before opening a PR.
4. Document user-facing tool or config changes in the relevant `docs/` page.

See [CONTRIBUTING.md](CONTRIBUTING.md).

### Contributors

Maintained by [@zema-tech](https://github.com/zema-tech). Contributions of all sizes are welcome — security reviews, new Termux tool adapters, client examples and docs fixes.

<p>
  <a href="https://github.com/zema-tech"><img src="https://images.weserv.nl/?url=github.com/zema-tech.png&w=48&h=48&fit=cover&mask=circle" width="48" height="48" alt="@zema-tech" /></a>
</p>

## License

[MIT](./LICENSE)
