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
  <img src="assets/termux-mcp-hero.svg" alt="termux-mcp connects an AI client to Android device tools through a secure MCP bridge" width="100%">
</p>

<p align="center"><sub>Android · Termux · Go · Model Context Protocol · Permission-controlled device access</sub></p>

<sub>Go · Android · Termux:API · Model Context Protocol</sub>

</div>

---

## Contents

- [Why termux-mcp](#why-termux-mcp)
- [What you can do](#what-you-can-do)
- [Tool modules](#tool-modules)
- [How it compares](#how-it-fits)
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
- **Built for automation** — device tools, files, media, UI actions and background tasks are exposed through a consistent MCP interface.
- **Small deployment footprint** — a Go binary designed to run inside Termux.

> **Important:** this is not unrestricted remote control. A tool is available only when its module is enabled, its policy allows the operation, and the required Android/Termux permissions and companion packages are present.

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
- **Hard mode** — additional confirmation and time-boxed elevation for dangerous actions.
- **Filesystem protection** — sandbox roots, symlink resolution, read-only roots, deny patterns, read limits and restrictive write permissions.
- **Shell controls** — command execution is disabled by default and requires an explicit allowlist when enabled.
- **Background tasks** — launch, inspect and control supported detached tasks.
- **Audit trail** — JSONL events with sensitive argument redaction.
- **Termux operations** — environment diagnostics, token management, tunnel startup and updates.

## Tool modules

The tool registry groups capabilities by risk. The actual list exposed to a client depends on configuration and device support.

| Module | Risk tier | Capabilities |
|---|---|---|
| **A · Device & System** | 🟢 Safe | Device information, battery, storage, screen, brightness, volume, vibration, flashlight, Wi-Fi, telephony, sensors and location. |
| **B · Communication** | 🟡 Sensitive | SMS, contacts, call log, calls, notifications and toasts. |
| **C · Media** | 🟡 Sensitive | Camera, audio recording, media player, text-to-speech and speech-to-text. |
| **D · Clipboard & Input** | 🟢 Safe | Clipboard read/write, open URL and open app. |
| **E · Files** | 🟡 Sensitive | List, read, write, download, share, media scan, search, file info, move and delete within configured roots. |
| **F · UI Automation** | 🔴 Dangerous | Screenshots, UI dump, tap, swipe, long-press, click-by-text, text input and key events. |
| **G · Shell & Tasks** | ⚠️ Restricted | Policy-controlled command execution, detached task launch, task status and task logs. |
| **H · Utility** | 🟢 Safe | Ping, server status, configuration inspection and tool listing. |
| **I · Task Control** | 🔴 Dangerous | Stop and delete background tasks. |

**Permission gates**

- Modules **B, C and E** require `tools.enable_sensitive: true`.
- Modules **F and I** require `tools.enable_dangerous: true`, plus applicable policy checks.
- Dangerous operations are additionally protected by hard mode, including confirmation and temporary elevation.
- Shell execution is separate from module tiers and remains **disabled by default**. If enabled, use a narrow allowlist and explicit deny patterns.

See [Security model](docs/SECURITY.md) for the full policy behavior and [Configuration](docs/CONFIGURATION.md) for every option.

## How it fits

termux-mcp is the **device-side MCP server**, not a hosted AI model or an agent runtime. Your AI client decides what it wants to do; termux-mcp decides whether the requested device tool is allowed and executes it through Termux/Android.

| Component | Responsibility |
|---|---|
| **AI assistant / agent** | Plans tasks and calls MCP tools. |
| **MCP client** | Connects to the configured server transport. |
| **termux-mcp** | Authenticates requests, filters tools, enforces policy and dispatches operations. |
| **Android + Termux** | Performs the permitted device-side action. |

This separation lets you keep the device as the execution endpoint while using an MCP-capable client elsewhere. Remote access still requires a reachable server and an explicitly configured authentication method.

## Quick start

### Requirements

- Android device with [Termux](https://termux.dev/) installed.
- [Termux:API](https://f-droid.org/packages/com.termux.api/) installed from the same distribution source as Termux.
- Network access for installation and release downloads.
- Go **1.25.5 or newer** only if building from source.

> Install Termux and Termux:API from the same source. Mixing distribution sources can cause signature and compatibility problems.

### Install

Run inside Termux:

```bash
export TERMUX_MCP_REPO="https://github.com/zema-tech/termux-mcp.git"
curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash
```

The installer checks the Termux environment, verifies required packages and the Termux:API bridge, installs a matching release binary (or builds from source), preserves an existing configuration and can offer optional integrations such as `cloudflared`.

Want to inspect it first? Read [scripts/install.sh](scripts/install.sh).

### Start the server

Check the environment:

```bash
termux-mcp doctor
```

Start a local stdio server:

```bash
termux-mcp serve stdio
```

Or start Streamable HTTP:

```bash
termux-mcp serve http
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

### LAN · Streamable HTTP

Generate a token and start the HTTP server. For LAN access, configure a non-loopback bind address and authentication in your server configuration.

```bash
termux-mcp token new --write
termux-mcp serve http --config "$PREFIX/var/lib/termux-mcp/config.yaml"
```

Example MCP client configuration:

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

Start the HTTP server, then start the tunnel:

```bash
termux-mcp serve http &
termux-mcp tunnel start
```

The command prints a public HTTPS URL after checking that the local HTTP server is listening. Remote access requires authentication: configure a static token with `auth.require: true`, or enable OAuth.

For OAuth clients, termux-mcp supports OAuth 2.1 discovery, dynamic client registration, PKCE S256 and an on-device consent step.

**[Read the complete remote access guide →](docs/REMOTE_ACCESS.md)**

## Local, LAN and remote access

<div align="center">

| Mode | Best for | Transport |
|:---:|---|:---:|
| **Local** | MCP client on the same Termux environment | stdio |
| **LAN** | Desktop or another device on your private network | Streamable HTTP |
| **Remote** | An MCP client outside your local network | HTTPS via Cloudflare quick tunnel |

</div>

### Connection flow

```mermaid
flowchart LR
    A["AI assistant"] --> B["MCP client"]
    B --> C{"Connection"}
    C -->|Local| D["stdio"]
    C -->|LAN| E["Streamable HTTP"]
    C -->|Remote| F["Cloudflare tunnel"]
    D --> G["termux-mcp"]
    E --> H["Authentication"]
    F --> H
    H --> G
    G --> I["Tool registry & policy"]
    I --> J["Termux / Android APIs"]
    J --> K["Your Android device"]
```

## How it works

Every request passes through a consistent pipeline:

1. **Connect** — the MCP client opens stdio or an HTTP session.
2. **Authenticate** — HTTP requests are checked against the configured authentication mechanism.
3. **Discover** — the server exposes only tools available under the active configuration.
4. **Authorize** — permission tiers, allow/deny rules and hard-mode checks are applied.
5. **Execute** — the selected tool calls the relevant Termux command or Android API.
6. **Record** — audit events are written with sensitive argument values redacted.

The device performs the operation. The AI client receives the tool result through MCP.

## Security

An Android phone can contain private files, messages, accounts, sensors and active sessions. Treat remote access as a security boundary.

### Security built into the server

- **Default-deny permission tiers** — Sensitive and Dangerous modules are disabled until enabled.
- **Shell off by default** — command execution requires explicit opt-in and allowlist patterns.
- **Authenticated network exposure** — non-loopback HTTP binds require credentials.
- **Protected tunnels** — the tunnel command checks that authentication is configured before publishing the endpoint.
- **OAuth 2.1** — PKCE S256, dynamic client registration, consent and expiring opaque access tokens.
- **Filesystem sandbox** — configured roots, symlink resolution, read-only roots, deny patterns and read-size limits.
- **Restrictive file permissions** — newly created files default to mode `0600`.
- **Hard mode** — dangerous operations require confirmation and time-boxed elevation by default.
- **Audit redaction** — sensitive arguments are redacted in JSONL logs.
- **Execution limits** — command timeouts, output caps, request body limits and session limits.

### Before exposing your device

1. Generate a strong token with `termux-mcp token new --write`, or configure OAuth.
2. Keep Sensitive and Dangerous modules disabled unless you need them.
3. Leave shell execution disabled, or use a narrowly scoped allowlist.
4. Keep your configuration file private.
5. Review the audit log and rotate credentials if exposure is suspected.

Protect the configuration file:

```bash
chmod 600 "$PREFIX/var/lib/termux-mcp/config.yaml"
```

**[Read the full security model →](docs/SECURITY.md)**

## Configuration

Default configuration location:

```text
$PREFIX/var/lib/termux-mcp/config.yaml
```

You can also set `TERMUX_MCP_CONFIG` or pass `--config PATH`. Environment variables with the `TERMUX_MCP_*` prefix override file values.

### Hardened starting profile

This is a minimal starting profile. Optional tool tiers and shell execution remain disabled until explicitly enabled.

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

The complete reference includes defaults, environment overrides and filesystem controls: **[docs/CONFIGURATION.md](docs/CONFIGURATION.md)**.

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
test -z "$(gofmt -l .)"
go vet ./...
go test ./...
go build ./...
```

The CI workflow runs these checks on pushes and pull requests targeting `main`, and can also be started manually.

## FAQ

<details>
<summary><strong>Does termux-mcp run the AI model on my phone?</strong></summary>

No. It is an MCP server that exposes selected Android/Termux capabilities to an AI client. The model and agent runtime run wherever your chosen client runs.
</details>

<details>
<summary><strong>Can I connect from a desktop or a cloud-hosted agent?</strong></summary>

Yes, when the device is reachable through a configured network endpoint or a Cloudflare quick tunnel. Protect remote access with a static bearer token or OAuth. See [Remote access](docs/REMOTE_ACCESS.md).
</details>

<details>
<summary><strong>Does the AI get full access to my phone?</strong></summary>

No. Tools are filtered by permission tiers and policy. Android permissions, installed Termux packages, filesystem roots and hard-mode checks also affect what can run.
</details>

<details>
<summary><strong>Can it execute shell commands?</strong></summary>

The shell tool is disabled by default. Enabling it requires an explicit configuration change; use a narrow allowlist and review the security implications first.
</details>

<details>
<summary><strong>Can I use it without Termux:API?</strong></summary>

Some command-line and utility functions may work, but Android integrations that depend on Termux:API require the companion app and the relevant Android permissions.
</details>

<details>
<summary><strong>What happens if I stop the server?</strong></summary>

The MCP connection ends and the server stops accepting requests. OAuth access tokens are held in process memory and do not survive a server restart.
</details>

## Limitations

- This project requires Android with Termux; it is not a general-purpose MCP server for desktop operating systems.
- Tool availability varies with Android version, Termux packages, Android permissions and device vendor restrictions.
- Remote operations depend on network availability and the configured tunnel or LAN route.
- Background execution and battery behavior are subject to Android power-management policies.
- A tool being available does not bypass Android's own permission prompts or restrictions.

## Documentation

| Guide | What it covers |
|---|---|
| [Configuration reference](docs/CONFIGURATION.md) | Configuration keys, defaults, paths, environment variables and filesystem sandbox. |
| [Remote access](docs/REMOTE_ACCESS.md) | LAN, Cloudflare quick tunnels, OAuth and MCP client setup. |
| [Security model](docs/SECURITY.md) | Permission tiers, hard mode, authentication, filesystem protection and audit redaction. |
| [Installer](scripts/install.sh) | Termux installation and setup behavior. |
| [Issues](https://github.com/zema-tech/termux-mcp/issues) | Bug reports and feature requests. |
| [Releases](https://github.com/zema-tech/termux-mcp/releases) | Published versions and binaries, when available. |

## Contributing

Contributions, bug reports and focused feature proposals are welcome.

1. Create a focused branch from `main`.
2. Keep changes scoped and document user-visible behavior.
3. Run `gofmt`, `go vet ./...`, `go test ./...` and `go build ./...`.
4. Open a pull request with a concise summary, test results and any security implications.

For security-sensitive changes, describe the threat model and explain how the change affects default permissions.

**[Open an issue](https://github.com/zema-tech/termux-mcp/issues)** · **[Browse pull requests](https://github.com/zema-tech/termux-mcp/pulls)**

## License

Distributed under the **MIT License**. See [LICENSE](LICENSE).

---

<div align="center">

**termux-mcp** · Give your AI agent a secure bridge to Android.

<sub>Built with Go · Designed for Termux · Powered by MCP</sub>

</div>
