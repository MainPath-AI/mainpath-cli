#!/bin/sh
# Installs the MainPath CLI (mainpath) on macOS and Linux.
# mp and ap remain as compatibility links.
#
#   curl -fsSL https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/install.sh | sh
#
# Options (pass after `sh -s --` when piping):
#   --dir <path>       install directory (default: $HOME/.local/bin, or $AP_INSTALL_DIR)
#   --version <label>  install a specific release, e.g. 0.46.0 (default: latest, or $AP_VERSION)
#   --no-agent-setup   do not configure editors or coding agents
#   --no-modify-path   do not add the install directory to your shell profile
#   -h, --help         show this help
#
# The script reads the release manifest from https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/ap-cli-version.json,
# downloads the binary for your platform, makes it executable and puts it on your PATH.
# Environment variables: AP_INSTALL_DIR, AP_VERSION, AP_MANIFEST_URL.

set -eu

RELEASES_URL="https://github.com/MainPath-AI/mainpath-cli/releases"
MANIFEST_URL="${AP_MANIFEST_URL:-$RELEASES_URL/latest/download/ap-cli-version.json}"
INSTALL_DIR="${AP_INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${AP_VERSION:-}"
MODIFY_PATH=1
SETUP_AGENTS=1
PATH_MARKER="# ap CLI (MainPath)"

usage() {
  cat <<'EOF'
Installs the MainPath CLI (mainpath) on macOS and Linux. mp and ap remain as compatibility links.

  curl -fsSL https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/install.sh | sh
  curl -fsSL https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/install.sh | sh -s -- --dir /usr/local/bin

Options:
  --dir <path>       install directory (default: $HOME/.local/bin, or $AP_INSTALL_DIR)
  --version <label>  install a specific release, e.g. 0.46.0 (default: latest, or $AP_VERSION)
  --no-agent-setup   do not configure editors or coding agents
  --no-modify-path   do not add the install directory to your shell profile
  -h, --help         show this help
EOF
}

say() {
  printf '%s\n' "$*"
}

fail() {
  printf 'mainpath installer: %s\n' "$*" >&2
  exit 1
}

while [ $# -gt 0 ]; do
  case "$1" in
    --dir) [ $# -ge 2 ] || fail "--dir needs a path"; INSTALL_DIR="$2"; shift 2 ;;
    --dir=*) INSTALL_DIR="${1#--dir=}"; shift ;;
    --version) [ $# -ge 2 ] || fail "--version needs a label like 0.46.0"; VERSION="$2"; shift 2 ;;
    --version=*) VERSION="${1#--version=}"; shift ;;
    --no-modify-path) MODIFY_PATH=0; shift ;;
    --no-agent-setup) SETUP_AGENTS=0; shift ;;
    -h|--help) usage; exit 0 ;;
    *) fail "unknown option: $1 (try --help)" ;;
  esac
done

# --- platform -----------------------------------------------------------------

os="$(uname -s 2>/dev/null || echo unknown)"
arch="$(uname -m 2>/dev/null || echo unknown)"

case "$os" in
  Darwin) os_key="darwin" ;;
  Linux) os_key="linux" ;;
  MINGW*|MSYS*|CYGWIN*|Windows_NT)
    fail "on Windows run the PowerShell installer: irm https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/install.ps1 | iex" ;;
  *) fail "unsupported operating system: $os" ;;
esac

case "$arch" in
  x86_64|amd64) arch_key="amd64" ;;
  arm64|aarch64) arch_key="arm64" ;;
  *) fail "unsupported CPU architecture: $arch" ;;
esac

platform_key="${os_key}_${arch_key}"
asset_name="mainpath"

# --- download helpers ---------------------------------------------------------

if command -v curl >/dev/null 2>&1; then
  fetch() { curl -fsSL --retry 3 --connect-timeout 15 -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
  fetch() { wget -q -O "$2" "$1"; }
else
  fail "curl or wget is required"
fi

tmp_dir="$(mktemp -d 2>/dev/null || mktemp -d -t ap-cli)"
trap 'rm -rf "$tmp_dir"' EXIT INT TERM

# --- resolve download url -----------------------------------------------------

if [ -n "$VERSION" ] && [ -z "${AP_MANIFEST_URL:-}" ]; then
  requested_version="${VERSION#v}"
  printf '%s\n' "$requested_version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9]+)?$' \
    || fail "use a release version such as 0.46.0"
  MANIFEST_URL="$RELEASES_URL/download/v${requested_version%%-*}/ap-cli-version.json"
fi

say "Fetching release information..."
fetch "$MANIFEST_URL" "$tmp_dir/manifest.json" || fail "could not download $MANIFEST_URL"

latest_label="$(sed -n 's/.*"version_label"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$tmp_dir/manifest.json" | head -n 1)"
release_version="$(sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$tmp_dir/manifest.json" | head -n 1)"
[ -n "$latest_label" ] || latest_label="$release_version"
download_url="$(tr -d '\n' < "$tmp_dir/manifest.json" | sed -n "s/.*\"${platform_key}\"[[:space:]]*:[[:space:]]*\"\([^\"]*\)\".*/\1/p")"

[ -n "$download_url" ] || fail "no download for $platform_key in the release manifest"

label="$latest_label"
if [ -n "$VERSION" ] && [ "${VERSION#v}" != "$latest_label" ] && [ "${VERSION#v}" != "$release_version" ]; then
  case "$download_url" in
    */ap-cli/"$latest_label"/*)
      download_url="${download_url%%/ap-cli/*}/ap-cli/${VERSION#v}/${download_url##*/}"
      label="${VERSION#v}" ;;
    *) fail "release $VERSION is not available from this manifest" ;;
  esac
fi

# --- install ------------------------------------------------------------------

say "Downloading MainPath ${label} for ${os_key}/${arch_key}..."
fetch "$download_url" "$tmp_dir/$asset_name" || fail "download failed: $download_url"
[ -s "$tmp_dir/$asset_name" ] || fail "downloaded file is empty: $download_url"
chmod 0755 "$tmp_dir/$asset_name"
installed="$(AP_CLI_DISABLE_AUTO_UPDATE=1 "$tmp_dir/$asset_name" --version 2>/dev/null)" \
  || fail "the downloaded binary does not run"

mkdir -p "$INSTALL_DIR" 2>/dev/null || fail "cannot create $INSTALL_DIR"
if [ -w "$INSTALL_DIR" ]; then
  mv -f "$tmp_dir/$asset_name" "$INSTALL_DIR/mainpath"
  ln -sfn mainpath "$INSTALL_DIR/mp"
  ln -sfn mainpath "$INSTALL_DIR/ap"
else
  say "Installing into $INSTALL_DIR needs administrator rights."
  sudo mv -f "$tmp_dir/$asset_name" "$INSTALL_DIR/mainpath"
  sudo ln -sfn mainpath "$INSTALL_DIR/mp"
  sudo ln -sfn mainpath "$INSTALL_DIR/ap"
fi
say "Installed $installed to $INSTALL_DIR/mainpath"

# --- PATH ---------------------------------------------------------------------

on_path=0
case ":$PATH:" in
  *":$INSTALL_DIR:"*) on_path=1 ;;
esac

if [ "$on_path" -eq 0 ] && [ "$MODIFY_PATH" -eq 1 ]; then
  shell_name="$(basename "${SHELL:-sh}")"
  case "$shell_name" in
    zsh) rc_file="$HOME/.zshrc"; line="export PATH=\"$INSTALL_DIR:\$PATH\"" ;;
    bash)
      if [ "$os_key" = "darwin" ]; then rc_file="$HOME/.bash_profile"; else rc_file="$HOME/.bashrc"; fi
      line="export PATH=\"$INSTALL_DIR:\$PATH\"" ;;
    fish) rc_file="$HOME/.config/fish/config.fish"; line="fish_add_path \"$INSTALL_DIR\"" ;;
    *) rc_file="$HOME/.profile"; line="export PATH=\"$INSTALL_DIR:\$PATH\"" ;;
  esac
  if [ "$INSTALL_DIR" = "$HOME/.local/bin" ]; then
    # Same line the setup app writes, so both installers recognise each other.
    case "$shell_name" in
      fish) line='fish_add_path "$HOME/.local/bin"' ;;
      *) line='export PATH="$HOME/.local/bin:$PATH"' ;;
    esac
  fi
  mkdir -p "$(dirname "$rc_file")"
  if ! grep -qs -F "$PATH_MARKER" "$rc_file" 2>/dev/null \
    && ! grep -qs -F '# ap CLI (Application Platform)' "$rc_file" 2>/dev/null; then
    printf '\n%s\n%s\n' "$PATH_MARKER" "$line" >> "$rc_file"
    say "Added $INSTALL_DIR to your PATH in $rc_file. Open a new terminal or run: $line"
  else
    say "Your shell profile already contains a CLI PATH entry. Open a new terminal if 'mainpath' is not found."
  fi
elif [ "$on_path" -eq 0 ]; then
  say "Note: $INSTALL_DIR is not on your PATH."
fi

if [ "$SETUP_AGENTS" -eq 1 ]; then
  say ""
  say "Installing MainPath agent skills..."
  AP_CLI_DISABLE_AUTO_UPDATE=1 "$INSTALL_DIR/mainpath" agent install >/dev/null 2>&1 || say "Note: run 'mainpath agent install' after opening a new terminal."
fi

say ""
say "Next: sign in with"
say "  mainpath login"
