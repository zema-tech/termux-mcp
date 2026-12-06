#!/data/data/com.termux/files/usr/bin/bash
# ═══════════════════════════════════════════════════════════════════════════
#  ⌁ termux-mcp · install.sh
#  One-command install on Termux — binary, config, token, optional service.
# ═══════════════════════════════════════════════════════════════════════════
#
# Usage (inside Termux on the device):
#
#   # Official one-liner
#   curl -fsSL https://github.com/zema-tech/termux-mcp/raw/main/scripts/install.sh | bash
#
#   # From a local checkout
#   bash scripts/install.sh
#
#   # Pin a release / force source / skip hooks
#   TERMUX_MCP_VERSION=v0.1.0  bash scripts/install.sh
#   TERMUX_MCP_SOURCE=yes      bash scripts/install.sh
#   TERMUX_MCP_SERVICE=no TERMUX_MCP_BOOT=no  bash scripts/install.sh
#
# What it does (idempotent — safe to re-run):
#   1. Installs termux-api (+ optional android-tools, cloudflared)
#   2. Grants storage access and checks the Termux:API bridge
#   3. Clones the repo if needed (TERMUX_MCP_REPO)
#   4. Installs $PREFIX/bin/termux-mcp (release binary, or build from source)
#   5. Creates config.yaml from the example when missing
#   6. Generates and persists an auth token (printed once)
#   7. Registers supervised service + Termux:Boot when available
#
# Env knobs:
#   TERMUX_MCP_REPO      git URL (default: https://github.com/zema-tech/termux-mcp.git)
#   TERMUX_MCP_VERSION   release tag (default: latest)
#   TERMUX_MCP_SOURCE    "yes" → always build from source
#   TERMUX_MCP_SERVICE   "yes" (default) → supervised service
#   TERMUX_MCP_BOOT      "yes" (default) → Termux:Boot entry
set -euo pipefail

log() { printf '\033[1;32m[termux-mcp]\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m[termux-mcp]\033[0m %s\n' "$*"; }
die() { printf '\033[1;31m[termux-mcp]\033[0m %s\n' "$*" >&2; exit 1; }

if [ -z "${PREFIX:-}" ]; then
  die "Not running inside Termux ($PREFIX is unset). Run this script from the Termux app."
fi
if [ ! -x "$PREFIX/bin/pkg" ] && ! command -v pkg >/dev/null 2>&1; then
  die "pkg not found — this script must run inside Termux (pkg is Termux's package manager)."
fi

# --- 1. Packages -----------------------------------------------------------
log "Installing/verifying packages..."
pkg install -y termux-api \
  || warn "could not install termux-api — device-API tools (SMS, battery, camera, ...) will be unavailable (pkg install -y termux-api)"
pkg install -y git || die "pkg install git failed"
for opt in android-tools cloudflared; do
  if command -v "$opt" >/dev/null 2>&1; then
    log "$opt already installed"
  else
    log "Installing $opt (optional)..."
    pkg install -y "$opt" || warn "could not install $opt (optional)"
  fi
done

# --- 2. Storage + API bridge ------------------------------------------------
if command -v termux-setup-storage >/dev/null 2>&1; then
  log "Granting storage access (follow the Android prompt if shown)..."
  if ! timeout 10 termux-setup-storage 2>/dev/null; then
    warn "termux-setup-storage timed out or failed — run it manually if /sdcard access is needed"
  fi
else
  warn "termux-api not installed — skipping storage grant (see message above)"
fi

log "Checking Termux:API bridge..."
if command -v termux-battery-status >/dev/null 2>&1; then
  out="$(timeout 10 termux-battery-status 2>&1 || true)"
  if printf '%s' "$out" | grep -q '"level"'; then
    log "termux-battery-status OK"
  elif [ -z "$out" ]; then
    warn "termux-battery-status timed out — the API bridge is not responding."
    warn "  1. Install Termux:API app from F-Droid (NOT Google Play)."
    warn "  2. Open the Termux:API app once and grant all permissions."
  else
    warn "termux-battery-status returned unexpected output — check Termux:API permissions"
  fi
else
  warn "termux-battery-status not found — install termux-api package"
fi

# --- 3. Source checkout -----------------------------------------------------
REPO_DIR=""
if [ -f "$PWD/scripts/install.sh" ] && [ -f "$PWD/cmd/termux-mcp/main.go" ]; then
  REPO_DIR="$PWD"
  log "Using local checkout at $REPO_DIR"
else
  if [ -n "${TERMUX_MCP_REPO:-}" ]; then
    REPO_URL="$TERMUX_MCP_REPO"
  elif [ -d "$HOME/termux-mcp/.git" ]; then
    log "Using existing clone at $HOME/termux-mcp"
    REPO_DIR="$HOME/termux-mcp"
  else
    REPO_URL="https://github.com/zema-tech/termux-mcp.git"
  fi
  if [ -z "$REPO_DIR" ]; then
    git clone --depth 1 "$REPO_URL" "$HOME/termux-mcp"
    REPO_DIR="$HOME/termux-mcp"
    log "Cloned source to $REPO_DIR"
  fi
fi
cd "$REPO_DIR"

# --- 4. Binary --------------------------------------------------------------
arch_of() {
  case "$(uname -m)" in
    aarch64|arm64)   echo arm64 ;;
    armv7l|armv8l|arm) echo arm ;;
    x86_64|amd64)    echo amd64 ;;
    *)               echo "" ;;
  esac
}

repo_slug_of() {
  echo "$1" | sed -E 's|.*github\.com[:/]([^/]+/[^/]+)$|\1|; s|\.git$||'
}

install_prebuilt() {
  [ "${TERMUX_MCP_SOURCE:-no}" = "yes" ] && return 1
  command -v curl >/dev/null 2>&1 || return 1

  local arch slug tag url
  arch="$(arch_of)"
  [ -n "$arch" ] || return 1

  slug=""
  if [ -n "${TERMUX_MCP_REPO:-}" ]; then
    slug="$(repo_slug_of "$TERMUX_MCP_REPO")"
  elif git remote get-url origin >/dev/null 2>&1; then
    slug="$(repo_slug_of "$(git remote get-url origin)")"
  else
    slug="zema-tech/termux-mcp"
  fi
  [ -n "$slug" ] || return 1

  if [ -n "${TERMUX_MCP_VERSION:-}" ]; then
    tag="$TERMUX_MCP_VERSION"
  else
    tag="$(curl -fsSL --max-time 15 "https://api.github.com/repos/$slug/releases/latest" \
      2>/dev/null | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -1)"
  fi
  [ -n "$tag" ] || return 1

  url="https://github.com/$slug/releases/download/$tag/termux-mcp-$tag-android-$arch"
  log "Downloading prebuilt $tag ($arch) ..."
  if curl -fsSL --max-time 120 -o "$PREFIX/bin/termux-mcp.new" "$url"; then
    chmod +x "$PREFIX/bin/termux-mcp.new"
    mv "$PREFIX/bin/termux-mcp.new" "$PREFIX/bin/termux-mcp"
    log "Installed: $("$PREFIX/bin/termux-mcp" version)"
    return 0
  fi
  rm -f "$PREFIX/bin/termux-mcp.new"
  warn "Prebuilt download failed; falling back to source build"
  return 1
}

build_from_source() {
  if ! command -v go >/dev/null 2>&1; then
    log "Installing golang (needed for source build) ..."
    pkg install -y golang || die "pkg install golang failed"
  fi
  log "Building termux-mcp from source ..."
  go mod tidy
  VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
  GOOS=android go build -trimpath -ldflags="-s -w -X termux-mcp/internal/version.Version=$VERSION" \
    -o "$PREFIX/bin/termux-mcp" ./cmd/termux-mcp
  chmod +x "$PREFIX/bin/termux-mcp"
  log "Installed: $("$PREFIX/bin/termux-mcp" version)"
}

if ! install_prebuilt; then
  build_from_source
fi

# --- 5. Config --------------------------------------------------------------
DATA_DIR="$PREFIX/var/lib/termux-mcp"
CONFIG="$DATA_DIR/config.yaml"
mkdir -p "$DATA_DIR"
chmod 700 "$DATA_DIR"
if [ ! -f "$CONFIG" ]; then
  log "Creating config from config.example.yaml ..."
  sed "s|\$PREFIX|$PREFIX|g" "$REPO_DIR/config.example.yaml" > "$CONFIG"
  chmod 600 "$CONFIG"
fi

# --- 6. Auth token ----------------------------------------------------------
if grep -Eq '^[[:space:]]*token:[[:space:]]*"?[[:xdigit:]]' "$CONFIG"; then
  log "Auth token already set in config"
else
  log "Generating auth token ..."
  if "$PREFIX/bin/termux-mcp" token new --write --config "$CONFIG" >/tmp/tmcp-token.out 2>&1; then
    log "Token written to config (shown once below)"
    cat /tmp/tmcp-token.out || true
  else
    warn "token generation failed — run: termux-mcp token new --write"
    cat /tmp/tmcp-token.out 2>/dev/null || true
  fi
  rm -f /tmp/tmcp-token.out
fi

# --- 7. Service / boot (best-effort) ----------------------------------------
if [ "${TERMUX_MCP_SERVICE:-yes}" = "yes" ] && command -v sv >/dev/null 2>&1; then
  log "termux-services detected — see docs for supervised run"
fi
if [ "${TERMUX_MCP_BOOT:-yes}" = "yes" ] && [ -d "$HOME/.termux/boot" ]; then
  log "Termux:Boot directory present — optional boot entry can be added manually"
fi

log "Done. Try: termux-mcp doctor && termux-mcp serve stdio"
