# Контракт API

Два транспорта с одинаковой семантикой: REST (web-режим) и Wails-биндинги (desktop). Форматы данных идентичны.

## Общие типы данных (JSON, snake_case)

### `QueryParam` / `Header` / `FormField`

```json
{ "key": "page", "value": "1", "enabled": true }
```

### `Body`

```json
{
  "type": "raw",
  "raw": "{\"a\":1}",
  "content_type": "application/json",
  "form": []
}
```

- `type` — `none` | `raw` | `form` (form-data) | `urlencoded` (x-www-form-urlencoded).
- `raw` + `content_type` используются только для `raw`.
- `form` — массив `FormField` для `form` и `urlencoded`.

### `RequestConfig` (вход движка)

```json
{
  "method": "POST",
  "url": "https://example.com/search",
  "params": [{ "key": "q", "value": "hello", "enabled": true }],
  "headers": [{ "key": "Accept", "value": "application/json", "enabled": true }],
  "body": { "type": "raw", "raw": "{}", "content_type": "application/json", "form": [] },
  "folder_id": 3,
  "pre_request_script": "",
  "post_response_script": ""
}
```

`folder_id` — `0`/`null` означает «без папки»; нужен, чтобы движок подтянул скрипты коллекции/папок, в которой лежит запрос.

### `Request` (персистируемый)

```json
{
  "id": 1,
  "name": "List users",
  "method": "GET",
  "url": "https://example.com/api/users",
  "params": [],
  "headers": [],
  "body": { "type": "none", "raw": "", "content_type": "", "form": [] },
  "pre_request_script": "",
  "post_response_script": "",
  "folder_id": 3,
  "created_at": "2026-12-09T12:00:00Z",
  "updated_at": "2026-12-09T12:00:00Z"
}
```

`folder_id` — `0`/`null` означает «без папки».

### `Folder`

```json
{
  "id": 3,
  "name": "Users",
  "parent_id": 1,
  "pre_request_script": "",
  "post_response_script": "",
  "created_at": "…",
  "updated_at": "…"
}
```

`parent_id` — `0`/`null` для коллекции (верхний уровень). `pre_request_script`/`post_response_script` — JS-скрипты, применяемые ко всем запросам этой папки (и её подпапок). Порядок выполнения: сначала pre-скрипты цепочки папок (корень → лист), затем pre-скрипт запроса; post-скрипты в обратном порядке (запрос → лист → корень).

### `HistoryEntry`

```json
{
  "id": 5,
  "method": "GET",
  "url": "https://api.example.com/users",
  "status": "200 OK",
  "status_code": 200,
  "duration_ms": 42,
  "created_at": "2026-12-09T12:00:00Z"
}
```

### `ExportData` (экспорт/импорт)

```json
{
  "version": 1,
  "folders": [
    {
      "name": "API",
      "pre_request_script": "vars.ts = Date.now();",
      "post_response_script": "",
      "folders": [
        {
          "name": "Users",
          "requests": [
            {
              "name": "List",
              "method": "GET",
              "url": "https://…",
              "params": [],
              "headers": [],
              "body": { "type": "none", "raw": "", "content_type": "", "form": [] },
              "pre_request_script": "",
              "post_response_script": ""
            }
          ]
        }
      ],
      "requests": []
    }
  ],
  "variables": {
    "base": "https://api.example.com",
    "token": "abc"
  }
}
```

- Идентификаторы и временные метки не экспортируются; при импорте присваиваются локальные.
- Импорт **аддитивный**: существующие коллекции не затрагиваются; импортированные переменные сливаются поверх существующих (ключи из импорта перезаписывают, остальные сохраняются).
- Поле `variables` опционально (старые файлы без него импортируются как «без переменных»).

### `Response`

```json
{
  "status": "200 OK",
  "status_code": 200,
  "proto": "HTTP/1.1",
  "duration_ms": 42,
  "size_bytes": 123,
  "truncated": false,
  "body": "{\"ok\":true}",
  "body_base64": false,
  "headers": [{ "key": "Content-Type", "value": "application/json" }],
  "error": "",
  "script_error": ""
}
```

- `error` заполняется только при транспортной ошибке (DNS/соединение/таймаут/отмена/блокировка SSRF); HTTP 4xx/5xx — обычный ответ, `error` пуст.
- `script_error` заполняется при ошибке pre/post-request скрипта; в отличие от `error`, успешный HTTP-ответ при ошибке post-скрипта сохраняет свой `status`/`body`.
- `body_base64 = true` означает, что `body` — base64-строка (бинарный ответ).
- `truncated = true` — ответ обрезан лимитом размера.

### `Settings` / `Variables`

Обычные объекты `{ "key": "value" }`.

## REST API (web-режим)

| Метод | Путь | Успех | Ошибки | Тело |
| --- | --- | --- | --- | --- |
| GET | `/api/health` | 200 `{"status":"ok"}` | — | — |
| POST | `/api/send` | 200 `Response` | 400 | `RequestConfig` |
| GET | `/api/requests` | 200 `Request[]` | 500 | — |
| POST | `/api/requests` | 201 `Request` | 400/500 | `Request` |
| GET | `/api/requests/{id}` | 200 `Request` | 404 | — |
| PUT | `/api/requests/{id}` | 204 | 400/404 | `Request` |
| DELETE | `/api/requests/{id}` | 204 | 404 | — |
| GET | `/api/settings` | 200 `Settings` | 500 | — |
| PUT | `/api/settings` | 204 | 400/500 | `Settings` |
| GET | `/api/variables` | 200 `Variables` | 500 | — |
| PUT | `/api/variables` | 204 | 400/500 | `Variables` |
| PUT | `/api/variables/{key}` | 204 | 400/500 | `{"value":"…"}` |
| GET | `/api/folders` | 200 `Folder[]` | 500 | — |
| POST | `/api/folders` | 201 `Folder` | 400/500 | `{"name":"…","parent_id":0}` |
| PUT | `/api/folders/{id}` | 204 | 400/404 | `{"name":"…","pre_request_script":"…","post_response_script":"…"}` |
| DELETE | `/api/folders/{id}` | 204 | 404 | — |
| GET | `/api/history` | 200 `HistoryEntry[]` | 500 | — |
| GET | `/api/export` | 200 `ExportData` | 500 | — |
| POST | `/api/import` | 204 | 400/500 | `ExportData` |

Особенности:

- `POST /api/send` **всегда** возвращает HTTP 200; транспортные ошибки передаются в поле `Response.error`, а не статусом 5xx.
- Ошибки API отдаются как `{"error":"сообщение"}`.
- Ограничение тела запроса — 1 МиБ (`maxJSONBody`).
- `DELETE /api/folders/{id}` каскадно удаляет вложенные папки и запросы.
- Статические ассеты фронтенда раздаются по `/`, с SPA-fallback на `index.html` для глубоких клиентских маршрутов.

## Wails-биндинги (desktop-режим)

Доступны на `window.go.main.App`:

| Метод | Сигнатура | Возврат |
| --- | --- | --- |
| `Send` | `Send(cfg RequestConfig)` | `Promise<Response>` |
| `ListRequests` | `ListRequests()` | `Promise<Request[]>` |
| `GetRequest` | `GetRequest(id number)` | `Promise<Request>` |
| `CreateRequest` | `CreateRequest(r Request)` | `Promise<Request>` |
| `UpdateRequest` | `UpdateRequest(r Request)` | `Promise<void>` |
| `DeleteRequest` | `DeleteRequest(id number)` | `Promise<void>` |
| `GetSettings` | `GetSettings()` | `Promise<Record<string,string>>` |
| `SetSettings` | `SetSettings(v Record<string,string>)` | `Promise<void>` |
| `GetVariables` | `GetVariables()` | `Promise<Record<string,string>>` |
| `SetVariables` | `SetVariables(v Record<string,string>)` | `Promise<void>` |
| `ListFolders` | `ListFolders()` | `Promise<Folder[]>` |
| `CreateFolder` | `CreateFolder(name string, parentId number)` | `Promise<Folder>` |
| `UpdateFolder` | `UpdateFolder(f Folder)` | `Promise<void>` |
| `DeleteFolder` | `DeleteFolder(id number)` | `Promise<void>` |
| `ListHistory` | `ListHistory()` | `Promise<HistoryEntry[]>` |
| `Export` | `Export()` | `Promise<ExportData>` |
| `Import` | `Import(data ExportData)` | `Promise<void>` |

> Метод `Send` в Go **не** принимает `context.Context`: Wails связывает `context.Context` как обычный аргумент (а не подставляет автоматически), поэтому контекст приложения сохраняется в `OnStartup` и используется внутри `Send`. Из JS метод вызывается как `Send(cfg)`.

Фронтенд обращается к биндингам напрямую через `window.go.main.App` (см. `frontend/src/api/wails.ts`), а не через сгенерированные файлы `wailsjs`, чтобы сборка была идентичной для web и desktop.

### Переменные и подстановка

`Variables` — обычный объект `{ "domain": "https://api.example.com", "token": "abc" }`, хранится в таблице `variables`.

При отправке запроса сервисный слой загружает переменные и заменяет `{{name}}` в URL, а также в ключах/значениях параметров и заголовков (`internal/engine.Substitute`). Неизвестные плейсхолдеры остаются как есть (и обычно приводят к ошибке невалидного URL при отправке). Подстановка происходит на бэкенде в момент отправки — фронтенд хранит и показывает текст с `{{name}}` без изменений.
