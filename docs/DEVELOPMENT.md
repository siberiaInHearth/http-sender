# Разработка

## Требования

- Go 1.27+.
- Node.js и npm (для фронтенда).
- Linux: WebKitGTK **4.1** (`webkit2gtk-4.1`), не 4.0 — сборка идёт с тегом `webkit2_41`.

## Установка зависимостей

```bash
go mod download
cd frontend && npm install && cd ..
```

## Web-режим

```bash
# собрать фронтенд
cd frontend && npm run build && cd ..

# запустить бэкенд (по умолчанию 127.0.0.1:8190)
go run ./cmd/web
```

В разработке можно поднять Vite-дев-сервер отдельно (он проксирует `/api` на бэкенд):

```bash
# терминал 1: бэкенд
go run ./cmd/web

# терминал 2: фронтенд (порт 5180+)
cd frontend && npm run dev
```

## Desktop-режим (Wails)

```bash
# production-сборка
wails build -tags webkit2_41
./build/bin/http-sender

# dev-режим с горячей перезагрузкой
wails dev -tags webkit2_41
```

Тег `webkit2_41` обязателен на системах с WebKitGTK 4.1 (без него Wails ищет `webkit2gtk-4.0` и сборка падает).

## Порты

- Фронтенд: минимум **5180** (`HTTP_SENDER_FRONTEND_PORT`).
- Бэкенд: минимум **8190** (`HTTP_SENDER_BACKEND_PORT`).

Значение ниже диапазона из окружения → ошибка запуска с явным сообщением. Занятый порт → следующий свободный (bind-first). Менять диапазоны запрещено.

## Переменные окружения

| Переменная | Назначение |
| --- | --- |
| `HTTP_SENDER_FRONTEND_PORT` | порт фронтенда (мин. 5180) |
| `HTTP_SENDER_BACKEND_PORT` | порт бэкенда (мин. 8190) |
| `HTTP_SENDER_BACKEND_HOST` | адрес бинда бэкенда (по умолчанию `127.0.0.1`) |
| `HTTP_SENDER_DB_PATH` | полный путь к SQLite |
| `HTTP_SENDER_DATA_DIR` | каталог для `http_sender.db` |
| `HTTP_SENDER_FRONTEND_DIR` | каталог собранного фронтенда (web-режим) |

## Проверки

```bash
# Go-тесты
go test ./...

# типизация фронтенда
cd frontend && npm run type-check

# production-сборка фронтенда
cd frontend && npm run build
```

## Структура фронтенда

- `src/api/` — абстракция бэкенда: `backend.ts` (интерфейс), `wails.ts` (Wails-биндинги), `web.ts` (fetch → `/api`), `index.ts` (фабрика `createBackend()`).
- `src/composables/useWorkspace.ts` — модульный синглтон состояния (вкладки, сохранённые запросы, автосохранение с debounce).
- `src/components/` — RequestBuilder, ResponseViewer, JsonTree, KeyValueTable, RequestTabs, SavedRequests, SettingsModal.
- `src/lib/url.ts` — синхронизация URL ↔ параметры.

Фронтенд **не** отправляет пользовательские HTTP-запросы самостоятельно — только через `internal/engine` (в desktop) или `POST /api/send` (в web).
