<!--
  termux-mcp · project landing page
  Keep commands, permissions and configuration examples aligned with the implementation.
-->

<div align="center">

<p align="center">
  <a href='https://postimg.cc/8fL4z7Gp' target='_blank'><img src='https://i.postimg.cc/8fL4z7Gp/mcp-icon-3d.png' border='0' alt='mcp-icon-3d'></a>
</p>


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

</div>

---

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

#### ⑤ Binary only · from GitHub Releases

```bash
# ⌁ termux-mcp · grab the prebuilt Android binary for this CPU
ARCH="$(uname -m)"
case "$ARCH" in
  aarch64|arm64)  ARCH=arm64 ;;
  armv7l|armv8l|arm) ARCH=arm ;;
  x86_64|amd64)   ARCH=amd64 ;;
  *) echo "unsupported arch: $(uname -m)"; exit 1 ;;
esac
TAG="$(curl -fsSL https://api.github.com/repos/zema-tech/termux-mcp/releases/latest \
  | sed -n 's/.*\"tag_name\"[[:space:]]*:[[:space:]]*\"\\([^\"]*\\)\".*/\\1/p' | head -1)"
curl -fsSL "https://github.com/zema-tech/termux-mcp/releases/download/${TAG}/termux-mcp-${TAG}-android-${ARCH}" \
  -o "$PREFIX/bin/termux-mcp"
chmod +x "$PREFIX/bin/termux-mcp"
termux-mcp version
```

##### Optional · verify the download

Every release also ships a `checksums.txt` with SHA-256 sums for all binaries. Verify before you trust the binary:

```bash
# ⌁ termux-mcp · verify binary checksum
TAG="$(curl -fsSL https://api.github.com/repos/zema-tech/termux-mcp/releases/latest \
  | sed -n 's/.*\"tag_name\"[[:space:]]*:[[:space:]]*\"\\([^\"]*\\)\".*/\\1/p' | head -1)"
curl -fsSL "https://github.com/zema-tech/termux-mcp/releases/download/${TAG}/checksums.txt" -o /tmp/checksums.txt
cd /tmp && sha256sum -c checksums.txt
```

> `checksums.txt` is generated by CI at release time. Until it exists for a given tag, prefer building from source (④).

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
| `termux-mcp version` | Prints the installed version. |
| `termux-mcp token new` | Generates a bearer token. |
| `termux-mcp token new --write` | Generates and saves a token to the configuration. |
| `termux-mcp token rotate` | Rotates the configured token. |
| `termux-mcp tunnel start` | Starts a Cloudflare quick tunnel after preflight checks. |
| `termux-mcp update` | Installs the latest available release. |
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

## Security

Hard mode, always-on secret guard, permission tiers, audit trail.

Full write-up: **[docs/SECURITY.md](docs/SECURITY.md)**.

## Documentation

- [Configuration](docs/CONFIGURATION.md)
- [Remote access](docs/REMOTE_ACCESS.md)
- [Security model](docs/SECURITY.md)
- [Contributing](CONTRIBUTING.md)
- [install.sh](scripts/install.sh)

## License

[MIT](./LICENSE)
