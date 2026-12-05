<!--
  termux-mcp · README
  Keep commands and configuration examples aligned with the implementation.
-->

<div align="center">

# ⌁ termux-mcp

### Your Android device. Your AI agent. One MCP connection.

**Give MCP-compatible AI assistants controlled access to the tools and capabilities of your Android device through Termux.**

A lightweight Go-based MCP server for device information, Android APIs, files, media, UI automation and more. Run it locally over stdio, expose it on your network with Streamable HTTP, or connect remotely through a Cloudflare quick tunnel.

[![CI](https://github.com/zema-tech/termux-mcp/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/zema-tech/termux-mcp/actions/workflows/ci.yml)
[![GitHub stars](https://img.shields.io/github/stars/zema-tech/termux-mcp?style=flat&logo=github&color=yellow)](https://github.com/zema-tech/termux-mcp/stargazers)
[![Go](https://img.shields.io/badge/Go-1.25.5%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/platform-Android%20%7C%20Termux-3DDC84?logo=android&logoColor=white)](https://termux.dev/)
[![Protocol](https://img.shields.io/badge/protocol-MCP-7357FF)](https://modelcontextprotocol.io/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

[Demo](https://youtu.be/nLKPv9LPL1Y) · [Quick start](#quick-start) · [Documentation](#documentation) · [Security](#security) · [Contributing](#contributing)

</div>

---

## Contents

- [Why termux-mcp?](#why-termux-mcp)
- [Features](#features)
- [Tool modules](#tool-modules)
- [Quick start](#quick-start)
- [Connect an AI client](#connect-an-ai-client)
- [How it works](#how-it-works)
- [Security](#security)
- [Configuration](#configuration)
- [Development](#development)
- [Troubleshooting](#troubleshooting)
- [Documentation](#documentation)
- [Project status](#project-status)
- [Contributing](#contributing)
- [License](#license)

---

## Why termux-mcp?

Your phone already has sensors, a camera, storage, connectivity, applications and a powerful operating system. **termux-mcp makes selected capabilities available to AI agents through the Model Context Protocol (MCP).**

Instead of building a separate integration for every assistant, run one server on your Android device and connect compatible clients to it.

- **One device, many clients** — use any MCP-compatible assistant or agent that supports the chosen transport.
- **Local or remote** — choose stdio, Streamable HTTP on your LAN, or a Cloudflare quick tunnel.
- **You stay in control** — permission tiers, tool allow/deny rules, authentication and filesystem boundaries determine what a client can access.
- **Built for Termux** — integrates with Termux:API and Android command-line utilities.
- **Written in Go** — a single compiled server with a small operational footprint.

> The server does not give an AI unrestricted access to Android by itself. Each capability depends on the configured policy, installed Termux packages and Android permissions granted to Termux.

## Features

| Area | What you get |
|---|---|
| **Device access** | Device details, battery, storage, screen, brightness, volume, vibration, flashlight, Wi-Fi, telephony, sensors and location. |
| **Communication** | SMS, contacts, call log, calls, notifications and toasts, subject to permissions. |
| **Media** | Camera, audio recording, media playback, text-to-speech and speech-to-text. |
| **Files** | Sandboxed listing, reading, writing, downloading, sharing, search, metadata, moving and deletion tools. |
| **UI automation** | Screenshots, UI hierarchy inspection, taps, swipes, long-press, click-by-text, text input and key events. |
| **Shell & tasks** | Policy-controlled command execution, detached tasks, status and log inspection. |
| **Remote connectivity** | stdio, Streamable HTTP, Cloudflare quick tunnels, bearer authentication and OAuth 2.1. |
| **Operations** | Configuration validation, `doctor`, version/update commands and JSONL audit logging with sensitive-argument redaction. |

## Tool modules

Tools are grouped into modules. Their availability depends on the permission tier, configuration and Android capabilities available on the device.

| Module | Tier | Capabilities |
|---|---|---|
| **A · Device & System** | 🟢 Safe | Battery, device info, storage, screen, brightness, volume, vibration, flashlight, Wi-Fi, telephony, sensors and location. |
| **B · Communication** | 🟡 Sensitive | SMS, contacts, call log, calls, notifications and toasts. |
| **C · Media** | 🟡 Sensitive | Camera, audio recording, media player, text-to-speech and speech-to-text. |
| **D · Clipboard & Input** | 🟢 Safe | Clipboard read/write, open URL and open app. |
| **E · Files** | 🟡 Sensitive | List, read, write, download, share, media scan, search, file info, move and delete (sandboxed). |
| **F · UI Automation** | 🔴 Dangerous | Screenshots, UI dump, tap, swipe, long-press, click-by-text, text input and key events. |
| **G · Shell & Tasks** | ⚠️ Review | Policy-controlled command execution, detached task launch, task status and task logs. |
| **H · Utility** | 🟢 Safe | Ping, server status, configuration inspection and tool listing. |
| **I · Task Control** | 🔴 Dangerous | Stop and delete background tasks. |

**Permission rules**

- Modules **B, C and E** require `tools.enable_sensitive: true`.
- Modules **F and I** require `tools.enable_dangerous: true` and applicable allow/deny rules.
- Shell execution is separately controlled by `exec.shell_allowed`, `exec.shell_allow_patterns` and `exec.shell_deny_patterns`. It is **disabled by default**. Enable it only with a narrow, reviewed allowlist.

For the full tool inventory, see the source and [configuration reference](docs/CONFIGURATION.md).

## Quick start

### Requirements

- Android device with [Termux](https://termux.dev/) installed.
- [Termux:API](https://f-droid.org/packages/com.termux.api/) installed from the same trusted source as Termux.
- Network access for installation and release downloads.
- Go **1.25.5 or newer** only if building from source. The installer prefers a prebuilt release when one is available.

> Install Termux and Termux:API from the same distribution source. Mixing sources can cause signature and compatibility problems.

### Install in Termux

Run this inside Termux:

```bash
export TERMUX_MCP_REPO="https://github.com/zema-tech/termux-mcp.git"
curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash
```

The installer is designed to check the Termux environment, verify required packages, check the Termux:API bridge, install a matching release binary (or build from source), preserve an existing configuration and set up authentication when needed. It can also offer optional integrations such as `cloudflared`.

**Installer options**

| Variable | Purpose |
|---|---|
| `TERMUX_MCP_REPO` | Git repository URL to install. Useful for forks. |
| `TERMUX_MCP_VERSION` | Release tag to install instead of the latest release. |
| `TERMUX_MCP_SOURCE=yes` | Skip the prebuilt binary and build from source. |
| `TERMUX_MCP_SERVICE=no` | Do not register the supervised service. |
| `TERMUX_MCP_BOOT=no` | Do not install the Termux:Boot entry. |

Review [scripts/install.sh](scripts/install.sh) before running it if you want to inspect the installation steps.

### First run

Check your environment:

```bash
termux-mcp doctor
```

Start the server locally:

```bash
termux-mcp serve stdio
```

Or start the HTTP transport:

```bash
termux-mcp serve http
```

Useful commands:

| Command | Description |
|---|---|
| `termux-mcp doctor` | Inspect configuration, Termux commands and storage access. |
| `termux-mcp version` | Print the installed version. |
| `termux-mcp token new` | Generate a bearer token. |
| `termux-mcp token new --write` | Generate and save a token to the configuration. |
| `termux-mcp token rotate` | Rotate the configured token. |
| `termux-mcp tunnel start` | Start a Cloudflare quick tunnel after preflight checks. |
| `termux-mcp update` | Install the latest available release. |

Use `--config PATH` with supported commands to select a different configuration file.

## Connect an AI client

### 1. Local connection · stdio

For an MCP client running in the same Termux environment:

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

### 2. Local network · Streamable HTTP

Generate a token and start the HTTP server:

```bash
termux-mcp token new --write
termux-mcp serve http --config "$PREFIX/var/lib/termux-mcp/config.yaml"
```

Configure the client with your device's LAN address:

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

Replace the example IP and token with your own. For LAN access, configure a non-loopback bind address and authentication in the server configuration.

### 3. Remote connection · Cloudflare quick tunnel

Start the HTTP server, then start the tunnel:

```bash
termux-mcp serve http &
termux-mcp tunnel start
```

The tunnel command prints a public HTTPS URL and performs a TCP preflight check before launching. Remote access requires authentication: configure a static token with `auth.require: true`, or enable OAuth.

For OAuth clients, the server supports OAuth 2.1 discovery, dynamic client registration, PKCE S256 and an on-device consent step.

See **[Remote access](docs/REMOTE_ACCESS.md)** for complete setup instructions, including static-token, OAuth and stdio-bridge examples.

## How it works

At a high level, an MCP request travels through the selected transport, authentication and tool registry. The registry applies permission tiers and allow/deny policy before a tool reaches the relevant Termux or Android integration.

```mermaid
flowchart TD
    A["AI assistant / MCP client"] --> B["MCP transport"]
    B --> C["stdio"]
    B --> D["Streamable HTTP"]
    D --> E["Authentication<br/>Bearer / OAuth 2.1"]
    C --> F["MCP server"]
    E --> F
    F --> G["Tool registry<br/>tiers + allow / deny"]
    G --> H["Device & System"]
    G --> I["Communication & Media"]
    G --> J["Files & UI Automation"]
    G --> K["Shell & Background Tasks"]
    G --> L["Audit Log"]
    H --> M["Termux / Android APIs"]
    I --> M
    J --> M
    K --> M
```

### Repository layout

```text
.
├── cmd/termux-mcp/       CLI entry point
├── internal/
│   ├── config/           YAML config, env overrides and validation
│   ├── registry/         Tool catalog, permission tiers and filtering
│   ├── exec/             Command execution controls
│   ├── audit/            JSONL audit logging and redaction
│   ├── auth/             Bearer authentication
│   ├── server/           stdio and Streamable HTTP transports
│   ├── tasks/            Background task management
│   ├── tools/            Device and Android tool modules
│   ├── tunnel/           Cloudflare quick tunnel integration
│   └── version/          Build version metadata
├── scripts/              Installer and boot/service scripts
├── docs/                 Configuration, remote access and security
├── config.example.yaml   Example server configuration
└── .github/workflows/    Continuous integration
```

## Security

A phone can contain private files, messages, accounts and sensors. Treat this server as a device access boundary, not as a harmless convenience endpoint.

### Security defaults

- Shell execution is **off by default**. Avoid broad patterns such as `.*` or `*` if you explicitly enable it.
- Sensitive and dangerous tool tiers are separately gated.
- Non-loopback HTTP binds require authentication.
- Public tunnels require a configured authentication mechanism.
- Bearer tokens are compared in constant time.
- File operations are constrained to configured roots and resolve symlinks.
- File read limits, read-only roots and deny patterns can further restrict filesystem access.
- Command execution has configurable timeouts and output limits.
- Audit events are written as JSONL with sensitive argument redaction.
- OAuth access tokens are opaque, held in process memory and expire; they do not persist across server restarts.

### Before exposing your device remotely

1. Generate a strong token with `termux-mcp token new --write`, or configure OAuth.
2. Keep sensitive and dangerous modules disabled unless you need them.
3. Leave shell execution disabled, or use a narrowly scoped allowlist.
4. Keep the configuration file private. Never publish tokens in logs, screenshots or issue reports.
5. Review the audit log and rotate credentials if exposure is suspected.

Protect the configuration file:

```bash
chmod 600 "$PREFIX/var/lib/termux-mcp/config.yaml"
```

Read the complete **[Security model](docs/SECURITY.md)** before enabling remote access.

## Configuration

The default configuration file is:

```text
$PREFIX/var/lib/termux-mcp/config.yaml
```

You can also set `TERMUX_MCP_CONFIG` or pass `--config PATH`. Environment variables using the `TERMUX_MCP_*` prefix override file values.

### Recommended starting profile

This is a hardened starting point, not a copy of every shipped default. It leaves optional permission tiers and shell execution disabled until you explicitly enable them.

```yaml
server:
  mode: stdio
  bind: 127.0.0.1
  port: 3000

auth:
  token: ""
  require: false
  oauth: true

tools:
  enable_sensitive: false
  enable_dangerous: false
  allow: []
  deny: []
  file_roots:
    - /sdcard

exec:
  default_timeout_seconds: 30
  shell_allowed: false
  shell_allow_patterns: []
  shell_deny_patterns: []

audit:
  enabled: true

logging:
  level: info
  json: false
```

For every available key, default value and environment override, see **[docs/CONFIGURATION.md](docs/CONFIGURATION.md)**.

## Development

### Prerequisites

- Go version declared in `go.mod` (currently Go 1.25.5).
- Git.
- A Termux/Android device for integration checks involving Android APIs. Unit tests do not require a physical device.

### Build from source

```bash
git clone https://github.com/zema-tech/termux-mcp.git
cd termux-mcp
go mod download

GOOS=android go build -trimpath \
  -o "$PREFIX/bin/termux-mcp" ./cmd/termux-mcp
```

The Android target matters: the source build for Termux intentionally uses `GOOS=android`.

### Run checks

```bash
# Formatting
test -z "$(gofmt -l .)"

# Static analysis, tests and build
go vet ./...
go test ./...
go build ./...
```

The CI workflow runs on pushes and pull requests targeting `main`, and can also be started manually.

## Troubleshooting

| Symptom | What to check |
|---|---|
| `termux-mcp: command not found` | Confirm the binary is in `$PREFIX/bin` and that the directory is on your PATH. |
| Android tools are missing | Install Termux:API from the same source as Termux, open it and grant the required Android permissions. |
| Battery, SMS or camera tools do not respond | Run `termux-mcp doctor`, check Termux:API permissions and Android battery restrictions. |
| Storage access is unavailable | Run `termux-setup-storage` and verify `tools.file_roots`. |
| HTTP client cannot connect | Check server mode, bind address, port, LAN address and network isolation. |
| Remote tunnel refuses to start | Start the HTTP server first and verify token authentication or OAuth configuration. |
| A tool is not listed | Check its permission tier and `tools.allow` / `tools.deny` configuration. |
| A command is rejected | Inspect `exec.shell_allowed`, allow patterns and deny patterns. |

## Documentation

| Guide | Covers |
|---|---|
| [Configuration reference](docs/CONFIGURATION.md) | Configuration keys, defaults, paths and environment variables. |
| [Remote access](docs/REMOTE_ACCESS.md) | LAN, Cloudflare tunnels, OAuth and client setup. |
| [Security model](docs/SECURITY.md) | Permission tiers, authentication, filesystem sandboxing and audit redaction. |

## Project status

termux-mcp is actively evolving. Feature availability depends on Android version, installed Termux packages, granted permissions and the MCP client's transport support.

- [Source code](https://github.com/zema-tech/termux-mcp)
- [Issues](https://github.com/zema-tech/termux-mcp/issues)
- [Pull requests](https://github.com/zema-tech/termux-mcp/pulls)
- [GitHub Actions](https://github.com/zema-tech/termux-mcp/actions)

## Contributing

Contributions, bug reports and focused feature proposals are welcome.

1. Create a focused branch from `main`.
2. Keep changes scoped and document user-visible behavior.
3. Run `gofmt`, `go vet ./...`, `go test ./...` and `go build ./...`.
4. Open a pull request with a concise summary, test results and any security implications.

For security-sensitive changes, describe the threat model and explain how the change affects default permissions.

## License

Distributed under the **MIT License**. See [LICENSE](LICENSE).

---

<div align="center">

**termux-mcp** · Connect your Android device to your AI workflow.

<sub>Built with Go · Designed for Termux · Powered by MCP</sub>

</div>
