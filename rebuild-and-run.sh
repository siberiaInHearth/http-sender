#!/usr/bin/env bash
# Rebuild-and-run: собирает frontend, проверяет backend, собирает desktop-бинарник
# и устанавливает приложение с ярлыком одной командой.
#
# Шаги:
#   1. Зависимости и сборка frontend (npm install + type-check + build)
#   2. Проверка backend (go test ./...)
#   3. Сборка приложения (wails build -tags webkit2_41)
#   4. Установка приложения и ярлыка (./build/install-desktop.sh)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

echo "==> 1/4 Зависимости и сборка frontend"
(
  cd frontend
  npm install
  npm run type-check
  npm run build
)

echo "==> 2/4 Проверка backend (go test ./...)"
go test ./...

echo "==> 3/4 Сборка приложения (wails build -tags webkit2_41)"
wails build -tags webkit2_41

echo "==> 4/4 Установка приложения и ярлыка"
./build/install-desktop.sh

echo "Готово. Запустите 'HTTP Sender' из меню приложений или: $HOME/.local/bin/http-sender"
