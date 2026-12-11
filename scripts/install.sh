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
#   6. Generates and persists an auth token (never printed)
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
    log "Updating existing clone at $HOME/termux-mcp"
    git -C "$HOME/termux-mcp" pull --ff-only \
      || warn "git pull failed (local changes?) — continuing with the existing checkout"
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

  local arch slug tag url asset sums want got
  arch="$(arch_of)"
  [ -n "$arch" ] || return 1
  # Releases only ship an android/arm64 binary (see release.yml); other
  # architectures build from source on-device.
  if [ "$arch" != "arm64" ]; then
    log "No prebuilt binary for $arch — building from source"
    return 1
  fi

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

  asset="termux-mcp-$tag-android-$arch"
  url="https://github.com/$slug/releases/download/$tag/$asset"
  log "Downloading prebuilt $tag ($arch) ..."
  if ! curl -fsSL --max-time 120 -o "$PREFIX/bin/termux-mcp.new" "$url"; then
    rm -f "$PREFIX/bin/termux-mcp.new"
    warn "Prebuilt download failed; falling back to source build"
    return 1
  fi
  # Verify SHA-256 against the release checksums before installing.
  # A missing/mismatching checksum means: do not run this binary.
  sums="$(curl -fsSL --max-time 30 "https://github.com/$slug/releases/download/$tag/checksums.txt" 2>/dev/null || true)"
  want="$(printf '%s\n' "$sums" | awk -v a="$asset" '$2 == a || $2 == "*" a {print $1}' | head -1)"
  got="$(sha256sum "$PREFIX/bin/termux-mcp.new" 2>/dev/null | awk '{print $1}')"
  if [ -z "$want" ] || [ -z "$got" ] || [ "$want" != "$got" ]; then
    rm -f "$PREFIX/bin/termux-mcp.new"
    warn "Checksum verification failed for $asset — falling back to source build"
    return 1
  fi
  log "Checksum verified (SHA-256)"
  chmod +x "$PREFIX/bin/termux-mcp.new"
  mv "$PREFIX/bin/termux-mcp.new" "$PREFIX/bin/termux-mcp"
  log "Installed: $("$PREFIX/bin/termux-mcp" version)"
  return 0
}

build_from_source() {
  if ! command -v go >/dev/null 2>&1; then
    log "Installing golang (needed for source build) ..."
    pkg install -y golang || die "pkg install golang failed"
  fi
  log "Building termux-mcp from source ..."
  # No `go mod tidy` here: installing must not mutate the checkout.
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
  if token_out="$("$PREFIX/bin/termux-mcp" token new --write --config "$CONFIG" 2>&1)"; then
    log "Token written to $CONFIG (not printed; read it from the config if a client needs it)"
  else
    warn "token generation failed — run: termux-mcp token new --write"
    printf '%s\n' "$token_out" >&2
  fi
fi

# --- 7. Service / boot (best-effort) ----------------------------------------
# Registers (but does not start) a termux-services service and a
# Termux:Boot entry. Opt out with TERMUX_MCP_SERVICE=no / TERMUX_MCP_BOOT=no.
if [ "${TERMUX_MCP_SERVICE:-yes}" = "yes" ] && command -v sv >/dev/null 2>&1; then
  SVC_DIR="$PREFIX/var/service/termux-mcp"
  mkdir -p "$SVC_DIR/log"
  cat > "$SVC_DIR/run" <<EOF
#!/data/data/com.termux/files/usr/bin/sh
exec termux-mcp serve http --config "$CONFIG" 2>&1
EOF
  mkdir -p "$PREFIX/var/log/termux-mcp"
  cat > "$SVC_DIR/log/run" <<EOF
#!/data/data/com.termux/files/usr/bin/sh
exec svlogger "$PREFIX/var/log/termux-mcp"
EOF
  chmod +x "$SVC_DIR/run" "$SVC_DIR/log/run"
  log "termux-services service registered (start it with: sv up termux-mcp)"
fi
if [ "${TERMUX_MCP_BOOT:-yes}" = "yes" ] && [ -d "$HOME/.termux/boot" ]; then
  cp "$REPO_DIR/scripts/boot.sh" "$HOME/.termux/boot/start-mcp.sh"
  chmod +x "$HOME/.termux/boot/start-mcp.sh"
  log "Termux:Boot entry installed (~/.termux/boot/start-mcp.sh)"
fi


# --- Splash -----------------------------------------------------------------
cat <<'BANNER'

████████╗███████╗██████╗ ███╗   ███╗██╗   ██╗██╗  ██╗
╚══██╔══╝██╔════╝██╔══██╗████╗ ████║██║   ██║╚██╗██╔╝
   ██║   █████╗  ██████╔╝██╔████╔██║██║   ██║ ╚███╔╝
   ██║   ██╔══╝  ██╔══██╗██║╚██╔╝██║██║   ██║ ██╔██╗
   ██║   ███████╗██║  ██║██║ ╚═╝ ██║╚██████╔╝██╔╝ ██╗
   ╚═╝   ╚══════╝╚═╝  ╚═╝╚═╝     ╚═╝ ╚═════╝ ╚═╝  ╚═╝
                     ──  𝐌 𝐂 𝐏  ──

BANNER
log "Done. Try: termux-mcp doctor && termux-mcp serve stdio"
