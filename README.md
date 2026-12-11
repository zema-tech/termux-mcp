<!--
  termux-mcp · project landing page
  Keep commands, permissions and configuration examples aligned with the implementation.
-->

<div align="center">

<img src="assets/img-u7536672795719625706-1-ah-davvero-per-prima-cosa-le-linee-bianche-da-te-c-a-le-lui-ia-a-aggiungi%20(2).jpg" alt="TERMUX MCP — connect your Android terminal to your AI agent" width="100%">

# ⌁ termux-mcp

### Your Android device. Your AI agent. One MCP connection.

**Your phone's real capabilities — device, files, media, messages, UI — exposed to AI agents as permission-controlled MCP tools. 9 tool modules. 3 transports. You hold the token.**

Run it locally over stdio, expose a protected Streamable HTTP endpoint on your LAN, or connect from anywhere through a Cloudflare quick tunnel with OAuth 2.1 consent.

[![CI](https://github.com/zema-tech/termux-mcp/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/zema-tech/termux-mcp/actions/workflows/ci.yml)
[![GitHub stars](https://img.shields.io/github/stars/zema-tech/termux-mcp?style=flat&logo=github&color=yellow)](https://github.com/zema-tech/termux-mcp/stargazers)
[![Go](https://img.shields.io/badge/Go-1.25.5%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Android](https://img.shields.io/badge/Android-Termux-3DDC84?logo=android&logoColor=white)](https://termux.dev/)
[![Protocol](https://img.shields.io/badge/Protocol-MCP-7357FF)](https://modelcontextprotocol.io/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

**[Watch the demo](https://youtu.be/nLKPv9LPL1Y)** · **[Quick start](#quick-start)** · **[Connect your AI](#connects-to-your-ai)** · **[Remote access](docs/REMOTE_ACCESS.md)** · **[Security model](docs/SECURITY.md)**

<p align="center">
  <a href="#quick-start"><img src="https://img.shields.io/badge/Install-one--liner-0A66C2?style=for-the-badge&logo=gnubash&logoColor=white" alt="Install one-liner" height="40"></a>
  <a href="https://github.com/zema-tech/termux-mcp/releases/latest"><img src="https://img.shields.io/badge/GitHub-Releases-181717?style=for-the-badge&logo=github&logoColor=white" alt="GitHub Releases" height="40"></a>
  <a href="https://termux.dev/"><img src="https://img.shields.io/badge/Termux-Android-3DDC84?style=for-the-badge&logo=android&logoColor=white" alt="Termux" height="40"></a>
  <a href="docs/REMOTE_ACCESS.md"><img src="https://img.shields.io/badge/Remote-Cloudflare_Tunnel-F38020?style=for-the-badge&logo=cloudflare&logoColor=white" alt="Cloudflare Tunnel" height="40"></a>
</p>

<img src="assets/content.png" alt="An AI workstation connected through a secured MCP bridge to an Android phone and its device tools" width="100%">

</div>

---

## Contents

- [Why this exists](#why-this-exists)
- [Connects to your AI](#connects-to-your-ai)
- [Features](#features)
- [Quick start](#quick-start)
- [Connect your AI client](#connect-your-ai-client)
- [How it works](#how-it-works)
- [Security](#security)
- [FAQ](#faq)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)

## Why this exists

AI agents are great at reasoning and terrible at touching your actual phone. They can't check your battery, read a file in `~/Downloads`, take a photo, send an SMS, or tap through an app — unless something bridges the gap.

**termux-mcp is that bridge.** A single Go binary running inside [Termux](https://termux.dev/) turns your Android device into an [MCP](https://modelcontextprotocol.io/) server: your AI client connects, sees a catalog of device tools, and calls them — while you decide exactly which capabilities are exposed, through permission tiers, allowlists and a bearer token only you hold.

No cloud account. No third-party relay holding your data. The server runs on your device, under your rules.

## Connects to your AI

<div align="center">
<table>
<tr>
<td align="center" width="140"><img src="https://cdn.simpleicons.org/claude/black" width="44" alt="Claude"><br/><b>Claude</b></td>
<td align="center" width="140"><img src="https://cdn.simpleicons.org/x/black" width="44" alt="Grok (xAI)"><br/><b>Grok</b></td>
<td align="center" width="140"><img src="https://cdn.simpleicons.org/googlegemini/black" width="44" alt="Gemini"><br/><b>Gemini</b></td>
<td align="center" width="140"><img src="https://cdn.simpleicons.org/cursor/black" width="44" alt="Cursor"><br/><b>Cursor</b></td>
</tr>
<tr>
<td align="center"><img src="https://cdn.simpleicons.org/windsurf/black" width="44" alt="Windsurf"><br/><b>Windsurf</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/githubcopilot/black" width="44" alt="GitHub Copilot"><br/><b>Copilot</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/cline/black" width="44" alt="Cline"><br/><b>Cline</b></td>
<td align="center"><img src="https://cdn.simpleicons.org/zedindustries/black" width="44" alt="Zed"><br/><b>Zed</b></td>
</tr>
</table>

<i>… plus Composio and any other MCP client — if it speaks MCP, it can drive your phone.</i>

</div>

termux-mcp is a standard MCP server, so compatibility comes from the protocol, not from per-vendor hacks:

- **stdio** — local clients on the same device or over SSH/ADB (Claude Code, Cursor, Cline, Zed, …)
- **Streamable HTTP + bearer token** — LAN clients and editors with remote MCP support
- **Streamable HTTP + OAuth 2.1 (PKCE)** — hosted connectors that need a consent flow; documented and tested with **Claude**, **Grok** custom connectors and **Composio** (see [Remote access](docs/REMOTE_ACCESS.md))

## Features

| Module | What your agent can do |
|---|---|
| **device** | Battery, sensors, location, Wi-Fi, telephony, storage, screen, volume, notifications |
| **communication** | SMS, contacts, call log, place calls |
| **media** | Camera, microphone recording, media playback and library scan |
| **files** | Read/write/move/delete inside configured roots, download files |
| **clipboard** | Get and set the Android clipboard |
| **utility** | Open URLs and apps, intents, toasts, vibration, flashlight |
| **shell** | Allowlisted shell commands and scripts |
| **tasks** | Scheduled/background task helpers |
| **ui** | UI automation: dump hierarchy, tap, swipe, type, screenshot |

- **Permission tiers** — safe tools always on; `sensitive` (SMS, contacts, files, media) and `dangerous` (shell, UI automation, destructive actions) are opt-in, with rate limits and optional elevation windows.
- **Three transports** — stdio, Streamable HTTP, and a Cloudflare quick tunnel for remote access without port forwarding.
- **OAuth 2.1 consent** — hosted AI connectors authorize through a consent page that shows the real permissions and file roots being granted, and fails closed without your owner token.
- **Hard mode + secret guard** — strict policy enforcement and redaction of secrets from tool output.
- **Audit trail** — every tool call can be logged for review.
- **Self-updating, verified** — `termux-mcp update` and the installer verify the release SHA-256 checksum before installing.
- **Single static binary** — Go, no runtime dependencies beyond Termux (and Termux:API for device tools).

## Quick start

### Requirements

- [Termux](https://termux.dev/) on Android (F-Droid build recommended)
- [Termux:API](https://wiki.termux.com/wiki/Termux:API) for device tools (battery, SMS, camera, …)
- Network access if you use HTTP or tunnels

### Download & install

Pick the flavour that matches how you work. Every path ends with `termux-mcp` on your `PATH`.

#### ① Official one-liner · recommended

```bash
# ⌁ termux-mcp · install latest on this device
curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash
```

#### ② Named alias · copy once into `~/.bashrc`

```bash
# ⌁ termux-mcp · personal install aliases
alias tmcp-install='curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash'
alias tmcp-update='termux-mcp update'
alias tmcp-doctor='termux-mcp doctor'
alias tmcp='termux-mcp'
alias tmcp-stdio='termux-mcp serve stdio'
alias tmcp-http='termux-mcp serve http'
alias tmcp-tunnel='termux-mcp serve http & termux-mcp tunnel start'
```

Then:

```bash
source ~/.bashrc
tmcp-install    # first install or upgrade
tmcp-doctor     # health check
tmcp-stdio      # start MCP over stdio
```

#### ③ Fixed release · pin a version

```bash
# ⌁ termux-mcp · install a specific tag (example: v0.1.0)
TERMUX_MCP_VERSION=v0.1.0 \
  curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash
```

> Tags are cut for every release, so a pinned install is reproducible and verifiable against `checksums.txt` (see ⑤).

#### ④ Build from source · always compile

```bash
# ⌁ termux-mcp · force source build (installs Go if needed)
TERMUX_MCP_SOURCE=yes \
  curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash
```

Or by hand:

```bash
# ⌁ termux-mcp · clone + build
git clone --depth 1 https://github.com/zema-tech/termux-mcp.git
cd termux-mcp
go build -o "$PREFIX/bin/termux-mcp" ./cmd/termux-mcp
termux-mcp doctor
```

#### ⑤ Binary only · from GitHub Releases (arm64)

Releases ship a prebuilt **android/arm64** binary only (modern phones).
On arm/amd64, build from source instead (④) — the installer does this
automatically.

```bash
# ⌁ termux-mcp · download + verify the prebuilt arm64 binary
TAG="$(curl -fsSL https://api.github.com/repos/zema-tech/termux-mcp/releases/latest \
  | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -1)"
ASSET="termux-mcp-${TAG}-android-arm64"
cd "$PREFIX/bin"
curl -fsSL "https://github.com/zema-tech/termux-mcp/releases/download/${TAG}/${ASSET}" -o "$ASSET"
curl -fsSL "https://github.com/zema-tech/termux-mcp/releases/download/${TAG}/checksums.txt" -o checksums.txt
sha256sum -c checksums.txt   # must print: <asset>: OK
mv "$ASSET" termux-mcp && chmod +x termux-mcp
termux-mcp version
```

> `checksums.txt` is generated by CI at release time, and both
> `termux-mcp update` and `install.sh` verify it before installing.
> Releases older than the checksum rollout have no `checksums.txt`:
> for those, build from source (④).

#### ⑥ Fork / custom repo

```bash
# ⌁ termux-mcp · install from your fork
TERMUX_MCP_REPO=https://github.com/YOUR_USER/termux-mcp.git \
  curl -fsSL https://github.com/YOUR_USER/termux-mcp/raw/main/scripts/install.sh | bash
```

#### ⑦ Quiet / no service hooks

```bash
# ⌁ termux-mcp · install without supervised service or Termux:Boot entry
TERMUX_MCP_SERVICE=no TERMUX_MCP_BOOT=no \
  curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash
```

> Prefer to read the script before piping? Open [scripts/install.sh](scripts/install.sh). Re-running never wipes your config or token.

### Start the server

```bash
# ⌁ health check
termux-mcp doctor

# ⌁ local MCP (stdio)
termux-mcp serve stdio

# ⌁ Streamable HTTP — LAN clients
termux-mcp serve http

# ⌁ HTTP + public tunnel
termux-mcp serve http &
termux-mcp tunnel start
```

### Useful commands

| Command | What it does |
|---|---|
| `termux-mcp doctor` | Checks configuration, Termux commands and storage access. |
| `termux-mcp install` | Set up config, auth token, service and boot entry (idempotent). |
| `termux-mcp status` | Config, auth, permission tiers and enabled tool counts at a glance. |
| `termux-mcp tools [--enabled]` | List tools grouped by module, with tier and disabled state. |
| `termux-mcp config [path\|show]` | Show the config file location or the sanitized config (secrets redacted). |
| `termux-mcp completion <shell>` | Print a bash/zsh/fish completion script. |
| `termux-mcp help` | Full command list. |
| `termux-mcp version` | Prints the installed version. |
| `termux-mcp token new` | Generates a bearer token. |
| `termux-mcp token new --write` | Generates and saves a token to the configuration. |
| `termux-mcp token rotate` | Rotates the configured token. |
| `termux-mcp tunnel start` | Starts a Cloudflare quick tunnel after preflight checks. |
| `termux-mcp update [--check]` | Installs the latest release (checksum-verified); `--check` only reports. `upgrade` is an alias. |
| `tmcp-install` / `tmcp-stdio` / … | Optional shell aliases from §② above. |

Use `--config PATH` with supported commands to select another configuration file.

## Connect your AI client

### Local · stdio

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

## How it works

```mermaid
flowchart LR
    A["AI client<br/>Claude · Grok · Cursor · …"] -->|"stdio"| S
    A -->|"Streamable HTTP<br/>bearer / OAuth 2.1"| T["Cloudflare<br/>quick tunnel"]
    T --> S["termux-mcp<br/>Go server in Termux"]
    S --> P{"Permission tiers<br/>safe · sensitive · dangerous"}
    P --> D["Android device tools<br/>files · media · SMS · UI · shell"]
```

The client never talks to Android directly. Every call passes through the server's policy layer — tier checks, allowlists, rate limits, secret redaction and audit logging — before it touches the device.

## Security

Giving an AI agent a phone is powerful; termux-mcp is built so you stay in control:

- **Fail-closed auth** — tunnels require a bearer token; OAuth approval is refused unless the owner token is configured and presented.
- **Consent with real permissions** — the OAuth page lists the effective file roots and which tiers are actually active, and warns which host the token will be sent to.
- **Least privilege by default** — sensitive and dangerous tiers are off until you enable them; shell runs through an allowlist.
- **Verified installs** — release binaries are checksum-verified by both the installer and `termux-mcp update`.

Full write-up: **[docs/SECURITY.md](docs/SECURITY.md)**.

## FAQ

**Do I need to root my phone?**
No. termux-mcp runs inside Termux like any other app. Some tools need Termux:API and the matching Android permissions; UI automation uses accessibility-style helpers where available.

**Which AI clients work?**
Any MCP client. Local editors/agents connect over stdio or LAN HTTP; hosted connectors (Claude, Grok, Composio, …) connect over HTTPS through the tunnel with OAuth 2.1 consent. See [Connects to your AI](#connects-to-your-ai).

**Is my phone exposed to the internet?**
Only if you start the tunnel — and even then, every request needs your bearer token or an OAuth grant you approved on the consent page. Stop the tunnel and the endpoint disappears.

**Which architectures have prebuilt binaries?**
Releases ship an **android/arm64** binary (modern phones). On other architectures the installer builds from source automatically.

## Documentation

- [Configuration](docs/CONFIGURATION.md)
- [Remote access](docs/REMOTE_ACCESS.md)
- [Security model](docs/SECURITY.md)
- [Contributing](CONTRIBUTING.md)
- [install.sh](scripts/install.sh)

## Contributing

Issues and pull requests are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for setup, code style and the PR process.

## License

[MIT](./LICENSE)
