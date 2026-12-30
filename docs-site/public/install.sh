#!/bin/sh
# DisiScanner installer for Linux and macOS.
#   curl -fsSL https://disiscanner.example.com/install.sh | sh
#
# Downloads the latest prebuilt binary from GitHub releases and installs it.
# Override the install dir with DISISCANNER_INSTALL_DIR, or the version with DISISCANNER_VERSION.
set -eu

REPO="${DISISCANNER_REPO:-YOUR-ORG/disiscanner}"
BIN="disiscanner"

say() { printf '\033[36m==>\033[0m %s\n' "$1"; }
err() { printf '\033[31merror:\033[0m %s\n' "$1" >&2; exit 1; }

case "$REPO" in YOUR-ORG/*) err "set REPO in this script (or DISISCANNER_REPO) to your release repository" ;; esac

# --- detect platform --------------------------------------------------------
os="$(uname -s)"
arch="$(uname -m)"
case "$os" in
  Linux)  os="linux" ;;
  Darwin) os="darwin" ;;
  *) err "unsupported OS: $os (try: building from source: go install ./cmd/disiscanner)" ;;
esac
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *) err "unsupported architecture: $arch" ;;
esac

asset="disiscanner_${os}_${arch}.tar.gz"
if [ -n "${DISISCANNER_VERSION:-}" ]; then
  url="https://github.com/$REPO/releases/download/${DISISCANNER_VERSION}/${asset}"
else
  url="https://github.com/$REPO/releases/latest/download/${asset}"
fi

# --- download & extract -----------------------------------------------------
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
say "Downloading $asset"
if command -v curl >/dev/null 2>&1; then
  curl -fsSL "$url" -o "$tmp/$asset" || err "download failed: $url"
elif command -v wget >/dev/null 2>&1; then
  wget -qO "$tmp/$asset" "$url" || err "download failed: $url"
else
  err "need curl or wget"
fi
tar -xzf "$tmp/$asset" -C "$tmp" || err "extract failed"
[ -f "$tmp/$BIN" ] || err "binary not found in archive"
chmod +x "$tmp/$BIN"

# --- install ----------------------------------------------------------------
dir="${DISISCANNER_INSTALL_DIR:-/usr/local/bin}"
if [ -w "$dir" ] 2>/dev/null; then
  mv "$tmp/$BIN" "$dir/$BIN"
elif command -v sudo >/dev/null 2>&1 && [ "$dir" = "/usr/local/bin" ]; then
  say "Installing to $dir (needs sudo)"
  sudo mv "$tmp/$BIN" "$dir/$BIN"
else
  dir="$HOME/.local/bin"
  mkdir -p "$dir"
  mv "$tmp/$BIN" "$dir/$BIN"
fi

say "Installed $BIN to $dir/$BIN"
if ! command -v disiscanner >/dev/null 2>&1; then
  printf '\033[33mnote:\033[0m add %s to your PATH:\n  export PATH="%s:$PATH"\n' "$dir" "$dir"
fi

# Warn if a different disiscanner is earlier on PATH and would shadow this install.
onpath="$(command -v disiscanner 2>/dev/null || true)"
if [ -n "$onpath" ] && [ "$onpath" != "$dir/$BIN" ]; then
  printf '\033[33mnote:\033[0m another disiscanner is earlier on your PATH: %s\n' "$onpath"
  printf '      it will shadow this install. Remove it, or put %s first in PATH\n' "$dir"
  printf '      (e.g. the one in "$(go env GOPATH)/bin").\n'
fi

"$dir/$BIN" version 2>/dev/null || true
say "Done. Try:  disiscanner scan --target http://localhost:3000"
