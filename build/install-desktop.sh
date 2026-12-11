#!/usr/bin/env bash
# Installs HTTP Sender into the current user's home (no sudo): the binary, the
# app icon, and a desktop launcher so it appears in the application menu/dock.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="$ROOT/build/bin/http-sender"
ICON="$ROOT/build/appicon.png"

if [ ! -f "$BIN" ]; then
  echo "Binary not found at $BIN — run 'wails build -tags webkit2_41' first." >&2
  exit 1
fi

mkdir -p \
  "$HOME/.local/bin" \
  "$HOME/.local/share/icons/hicolor/512x512/apps" \
  "$HOME/.local/share/applications"

install -m 0755 "$BIN" "$HOME/.local/bin/http-sender"
install -m 0644 "$ICON" "$HOME/.local/share/icons/hicolor/512x512/apps/http-sender.png"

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
echo "Installed. Launch 'HTTP Sender' from your application menu or dock."
