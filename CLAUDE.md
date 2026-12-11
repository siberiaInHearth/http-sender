# CLAUDE.md

Инструкции для работы над проектом HTTP Sender.

## Что это за проект

HTTP Sender — минимальный HTTP-клиент (в духе Postman) в двух режимах: Desktop (Wails 2) и Web (Go HTTP-сервер). Оба режима делят один фронтенд (Vue 3 + TS), один HTTP-движок (`net/http`), один слой бизнес-логики и одну SQLite-базу. См. [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Критичные правила работы

1. Проект создаётся с нуля строго в `/home/pavel/projects/http_sender`.
2. Старые проекты не изменять.
3. **Git не использовать вообще.** Не выполнять `git init`, `git status`, `commit` и другие git-команды.
4. Не использовать `sudo`.
5. Не устанавливать системные пакеты без предварительного согласования.
6. Не запускать сборки и тесты в фоне.
7. Не запускать несколько сборок одновременно.
8. Не создавать mock-функции вместо рабочего функционала.
9. Не сообщать об успешном тестировании без фактического результата и exit code.
10. Не менять заданные диапазоны портов (фронтенд ≥ 5180, бэкенд ≥ 8190).
11. Не удалять SQLite и пользовательские данные при исправлении ошибок.
12. Не использовать тестовые заглушки вместо реального взаимодействия frontend и backend.

## Соглашения по сборке и инструментам

- **Desktop-сборка на Linux** требует тега `webkit2_41` (система использует `webkit2gtk-4.1`):
  `wails build -tags webkit2_41`, `wails dev -tags webkit2_41`.
- Порты — единственный источник истины в `internal/config/ports.go`. Не хардкодить порты в других местах.
- SQLite — через `modernc.org/sqlite` (чистый Go, драйвер `sqlite`), WAL-режим, внешние ключи, транзакции, параметризованные запросы.
- Фронтенд **не** должен сам отправлять HTTP-запросы пользователя (без `fetch`/XHR на внешние адреса). Весь сетевой обмен — через слой абстракции `frontend/src/api/`, который выбирает Wails-биндинги или Web API.
- В web-режиме действует SSRF-защита (см. [docs/SECURITY.md](docs/SECURITY.md)); в desktop — разрешающая политика.

## Что НЕ реализовывать на текущем этапе

Collections, Folders, Environments/`{{variable}}`, Auth, Cookie Jar, History, cURL import/export, Multipart/Binary Body, WebSocket, GraphQL, gRPC, аккаунты. Главное сейчас — отправка HTTP-запросов с параметрами и заголовками.

## Структура

```
app.go                 Wails-биндинги (App)
main.go                точка входа desktop-режима
cmd/web/main.go        точка входа web-режима
internal/config        порты и конфигурация
internal/model         модели данных
internal/storage       SQLite (миграции, CRUD, settings)
internal/engine        HTTP-движок (таймаут, редиректы, SSRF)
internal/service       общая бизнес-логика
internal/web           HTTP-сервер + JSON API
frontend/              Vue 3 + TS
```

Документация — в `docs/`, актуальное состояние — в [docs/CURRENT_STATE.md](docs/CURRENT_STATE.md).
