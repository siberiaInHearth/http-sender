#!/usr/bin/env bash
# HTTP Sender installer.
#
# Installs:
#   1. runtime dependencies (WebKitGTK 4.1 + GTK 3) via the system package manager,
#   2. the app binary to ~/.local/bin,
#   3. the app icon and a desktop launcher so it appears in the app menu/dock.
#
# Run from the project root after building (`wails build -tags webkit2_41`), or
# point HTTP_SENDER_BIN / HTTP_SENDER_ICON at a built binary + icon elsewhere.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN="${HTTP_SENDER_BIN:-$ROOT/build/bin/http-sender}"
ICON="${HTTP_SENDER_ICON:-$ROOT/build/appicon.png}"

install_runtime_deps() {
  if command -v apt-get >/dev/null 2>&1; then
    echo "Installing runtime dependencies (apt)..."
    sudo apt-get update
    sudo apt-get install -y libwebkit2gtk-4.1-0 libgtk-3-0
  elif command -v dnf >/dev/null 2>&1; then
    echo "Installing runtime dependencies (dnf)..."
    sudo dnf install -y webkit2gtk4.1 gtk3
  elif command -v pacman >/dev/null 2>&1; then
    echo "Installing runtime dependencies (pacman)..."
    sudo pacman -S --needed --noconfirm webkit2gtk-4.1 gtk3
  else
    echo "Unsupported package manager. Install 'webkit2gtk-4.1' and 'gtk3' manually."
  fi
}

install_runtime_deps

if [ ! -f "$BIN" ]; then
  echo "Binary not found at $BIN." >&2
  echo "Build it first: wails build -tags webkit2_41" >&2
  echo "Or set HTTP_SENDER_BIN=/path/to/http-sender." >&2
  exit 1
fi

mkdir -p \
  "$HOME/.local/bin" \
  "$HOME/.local/share/icons/hicolor/512x512/apps" \
  "$HOME/.local/share/applications"

install -m 0755 "$BIN" "$HOME/.local/bin/http-sender"
if [ -f "$ICON" ]; then
  install -m 0644 "$ICON" "$HOME/.local/share/icons/hicolor/512x512/apps/http-sender.png"
fi

cat > "$HOME/.local/share/applications/http-sender.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=HTTP Sender
Comment=Minimal HTTP client
Exec=$HOME/.local/bin/http-sender
Icon=http-sender
Terminal=false
Categories=Development;Network;
EOF

update-desktop-database "$HOME/.local/share/applications" 2>/dev/null || true
echo "Done. Launch 'HTTP Sender' from the application menu, or run: $HOME/.local/bin/http-sender"
