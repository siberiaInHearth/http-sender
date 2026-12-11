# Архитектура

HTTP Sender построен как два тонких фронтенда-адаптера над одним общим ядром. Оба режима (Desktop и Web) разделяют:

- **Фронтенд** — Vue 3 + TypeScript + Vite (собирается в `frontend/dist`).
- **HTTP-движок** — `internal/engine` (Go `net/http`).
- **Бизнес-логику** — `internal/service`.
- **Хранилище** — `internal/storage` (SQLite через `modernc.org/sqlite`).

## Слои

```
┌─────────────────────────────────────────────┐
│                 Фронтенд (Vue 3)            │
│  RequestBuilder / ResponseViewer / tabs …   │
│  frontend/src/api/ — абстракция бэкенда     │
└───────────────┬───────────────┬─────────────┘
        Wails-биндинги      fetch → /api
                │               │
┌───────────────▼──┐   ┌────────▼─────────────┐
│   Desktop (Wails) │   │   Web (Go HTTP API)  │
│   app.go (App)    │   │  internal/web/server │
└───────────────┬──┘   └────────┬─────────────┘
                │               │
        ┌───────▼───────────────▼─────────────┐
        │      internal/service (Service)      │
        └───────┬───────────────┬─────────────┘
                │               │
     ┌──────────▼─────┐   ┌─────▼─────────────┐
     │ internal/engine│   │  internal/storage  │
     │  (HTTP-движок) │   │     (SQLite)       │
     └────────────────┘   └───────────────────┘
```

## Пакеты

### `internal/config`
Централизованная конфигурация. `ports.go` — единственный источник истины для портов (5180+ фронтенд, 8190+ бэкенд) и `Listen` (bind-first выбор свободного порта без гонки). `config.go` собирает `Config` для каждого режима (`DesktopConfig`, `WebConfig`) и резолвит пути к БД и переменные окружения.

### `internal/model`
Типы данных: `RequestConfig`, `Request` (персистируемый), `QueryParam`, `Header`, `Response`, `HeaderKV`, список разрешённых методов. JSON-теги в snake_case.

### `internal/storage`
SQLite-хранилище: `Open` (создание каталога, прагмы `foreign_keys`, `busy_timeout`, `journal_mode=WAL`, пул 8 соединений), миграции (`migrations.go`), CRUD запросов (`requests.go`), настройки (`settings.go`). Все операции с параметризованными запросами; запись — в транзакциях.

### `internal/engine`
HTTP-движок. Клонирует `http.DefaultTransport`, отключает прозрачную декомпрессию (`DisableCompression`), в запрещающем режиме подменяет `DialContext` на безопасный диалер. Редиректы следуют вручную с повторной валидацией каждого шага. Ошибки транспорта (DNS/соединение/таймаут/отмена) превращаются в описательные сообщения.

### `internal/service`
Общая бизнес-логика. Держит один движок и одно хранилище. `Send` всегда возвращает `*model.Response` — при транспортной ошибке заполняется поле `Error`, чтобы фронтенду было что показать.

### `internal/web`
HTTP-сервер для web-режима: JSON API + раздача собранного фронтенда с SPA-fallback (`bufferedResponse` отбрасывает 404 и отдаёт `index.html`).

### `app.go` / `main.go` (корень)
Desktop-режим. `App` — Wails-биндинги (методы `Send`, `ListRequests`, `GetRequest`, `CreateRequest`, `UpdateRequest`, `DeleteRequest`, `GetSettings`, `SetSettings`). `main.go` встраивает `frontend/dist` через `go:embed` и запускает `wails.Run`.

## Поток запроса (отправка)

1. Фронтенд собирает `RequestConfig` из URL + параметров + заголовков.
2. Слой `frontend/src/api/` выбирает транспорт: Wails-биндинг (`window.go.main.App.Send`) в desktop или `fetch('/api/send')` в web.
3. `service.Send` → `engine.Send`:
   - загрузка переменных окружения и подстановка `{{name}}` (`engine.Substitute`),
   - нормализация метода, сборка полного URL (query-параметры кодируются ровно один раз),
   - ручной цикл редиректов с `CheckRedirect: http.ErrUseLastResponse`,
   - в web-режиме `secureDialContext` резолвит хост, отклоняет запрещённые адреса и дозванивается до проверенного IP напрямую (защита от DNS rebinding).
4. Ответ читается через `io.LimitReader(MaxResponseBytes+1)`, при превышении ставится `truncated`, невалидный UTF-8 кодируется в base64 с флагом `body_base64`.

## Ключевые решения

- **Bind-first, а не check-then-bind**: `config.Listen` сразу вызывает `net.Listen` в цикле, исключая гонку между проверкой и занятием порта.
- **Фронтенд не делает сетевые вызовы сам**: единственная точка исходящего трафика — `internal/engine`.
- **4xx/5xx — это обычные ответы**, а не транспортные ошибки.
- **`body_base64`** вместо отбрасывания бинарных тел: бинарный ответ сохраняется и помечается.
