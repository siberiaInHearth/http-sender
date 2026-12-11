# Схема базы данных

БД — SQLite (драйвер `modernc.org/sqlite`, имя драйвера `sqlite`). Открытие через DSN:

```
file:<path>?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)
```

Плюс `PRAGMA journal_mode=WAL`, пул до 8 соединений, таймзона UTC (формат RFC3339).

Пути по умолчанию:
- Desktop — `$XDG_CONFIG_HOME/http-sender/http_sender.db`.
- Web — `./data/http_sender.db`.
- Переопределяются через `HTTP_SENDER_DB_PATH` / `HTTP_SENDER_DATA_DIR`.

## Миграции

Миграции — упорядоченный список в `internal/storage/migrations.go`. Применяются ровно один раз, версии фиксируются в `schema_migrations`. Новые изменения только **добавляются** в конец списка, никогда не редактируются на месте (чтобы не ломать существующие данные пользователя).

### Таблица `schema_migrations`

| Колонка | Тип | Описание |
| --- | --- | --- |
| `version` | INTEGER PRIMARY KEY | номер миграции |
| `applied_at` | TEXT | время применения (UTC RFC3339) |

## Таблица `requests`

| Колонка | Тип | Ограничения | Описание |
| --- | --- | --- | --- |
| `id` | INTEGER | PRIMARY KEY AUTOINCREMENT | идентификатор |
| `name` | TEXT | NOT NULL DEFAULT '' | имя запроса |
| `method` | TEXT | NOT NULL DEFAULT 'GET' | HTTP-метод |
| `url` | TEXT | NOT NULL DEFAULT '' | базовый URL |
| `folder_id` | INTEGER | NULL, REFERENCES `folders(id)` ON DELETE CASCADE | родительская папка (NULL = без папки) |
| `body_type` | TEXT | NOT NULL DEFAULT 'none' | тип тела: `none`/`raw`/`form`/`urlencoded` |
| `body_raw` | TEXT | NOT NULL DEFAULT '' | тело в формате Raw |
| `body_content_type` | TEXT | NOT NULL DEFAULT '' | Content-Type для Raw-тела |
| `pre_request_script` | TEXT | NOT NULL DEFAULT '' | JS-скрипт, выполняемый перед отправкой |
| `post_response_script` | TEXT | NOT NULL DEFAULT '' | JS-скрипт, выполняемый после ответа |
| `created_at` | TEXT | NOT NULL | время создания |
| `updated_at` | TEXT | NOT NULL | время обновления |

## Таблица `request_params`

| Колонка | Тип | Ограничения | Описание |
| --- | --- | --- | --- |
| `id` | INTEGER | PRIMARY KEY AUTOINCREMENT | |
| `request_id` | INTEGER | NOT NULL, REFERENCES `requests(id)` ON DELETE CASCADE | родительский запрос |
| `key` | TEXT | NOT NULL | имя параметра (в кавычках — зарезервированное слово SQL) |
| `value` | TEXT | NOT NULL | значение |
| `enabled` | INTEGER | NOT NULL DEFAULT 1 | 1 = отправлять |
| `position` | INTEGER | NOT NULL DEFAULT 0 | порядок сохранения |

Индекс: `idx_request_params_request_id ON request_params(request_id)`.

## Таблица `request_headers`

Структура идентична `request_params`, индекс `idx_request_headers_request_id`.

## Таблица `request_form_fields`

Поля тела запроса (для `form-data` и `x-www-form-urlencoded`):

| Колонка | Тип | Ограничения | Описание |
| --- | --- | --- | --- |
| `id` | INTEGER | PRIMARY KEY AUTOINCREMENT | |
| `request_id` | INTEGER | NOT NULL, REFERENCES `requests(id)` ON DELETE CASCADE | родительский запрос |
| `key` | TEXT | NOT NULL | имя поля |
| `value` | TEXT | NOT NULL | значение |
| `enabled` | INTEGER | NOT NULL DEFAULT 1 | 1 = отправлять |
| `position` | INTEGER | NOT NULL DEFAULT 0 | порядок сохранения |

Индекс: `idx_request_form_fields_request_id`.

## Таблица `folders`

Коллекции (верхний уровень, `parent_id` NULL) и вложенные папки:

| Колонка | Тип | Ограничения | Описание |
| --- | --- | --- | --- |
| `id` | INTEGER | PRIMARY KEY AUTOINCREMENT | идентификатор |
| `name` | TEXT | NOT NULL | имя папки |
| `parent_id` | INTEGER | NULL, REFERENCES `folders(id)` ON DELETE CASCADE | родительская папка (NULL = коллекция) |
| `pre_request_script` | TEXT | NOT NULL DEFAULT '' | JS-скрипт, выполняемый перед отправкой для всех запросов папки |
| `post_response_script` | TEXT | NOT NULL DEFAULT '' | JS-скрипт, выполняемый после ответа для всех запросов папки |
| `created_at` | TEXT | NOT NULL | время создания |
| `updated_at` | TEXT | NOT NULL | время обновления |

Индекс: `idx_folders_parent_id ON folders(parent_id)`.

## Таблица `request_history`

История отправленных запросов (только метаданные, без тела/заголовков):

| Колонка | Тип | Ограничения | Описание |
| --- | --- | --- | --- |
| `id` | INTEGER | PRIMARY KEY AUTOINCREMENT | идентификатор |
| `method` | TEXT | NOT NULL | HTTP-метод |
| `url` | TEXT | NOT NULL | полный URL (с подставленными переменными) |
| `status` | TEXT | NOT NULL DEFAULT '' | статус-строка (пусто при транспортной ошибке) |
| `status_code` | INTEGER | NOT NULL DEFAULT 0 | код статуса (0 при транспортной ошибке) |
| `duration_ms` | INTEGER | NOT NULL DEFAULT 0 | длительность в мс |
| `created_at` | TEXT | NOT NULL | время записи |

Индекс: `idx_request_history_created_at ON request_history(created_at)`.

## Таблица `settings`

| Колонка | Тип | Ограничения | Описание |
| --- | --- | --- | --- |
| `key` | TEXT | PRIMARY KEY | имя настройки |
| `value` | TEXT | NOT NULL | значение |
| `updated_at` | TEXT | NOT NULL | время обновления |

Используется для темы UI и (как сериализованный JSON) для восстановления вкладок (`ui.open_tabs`).

## Таблица `variables`

| Колонка | Тип | Ограничения | Описание |
| --- | --- | --- | --- |
| `key` | TEXT | PRIMARY KEY | имя переменной |
| `value` | TEXT | NOT NULL | значение |
| `updated_at` | TEXT | NOT NULL | время обновления |

Переменные окружения для подстановки `{{name}}` в URL, параметры и заголовки. Сохраняются целиком (replace-all) при каждом сохранении из UI.

## Связи и ограничения

- `request_params`, `request_headers`, `request_form_fields` ссылаются на `requests` с `ON DELETE CASCADE` — удаление запроса удаляет его параметры, заголовки и поля тела.
- `folders.parent_id` — самореферентная связь с `ON DELETE CASCADE`: удаление папки удаляет её вложенные папки.
- `requests.folder_id` ссылается на `folders(id)` с `ON DELETE CASCADE`: удаление папки удаляет её запросы.
- Внешние ключи включены на уровне соединения (`_pragma=foreign_keys(1)`).
- Параметры, заголовки и поля формы хранятся **реляционно** (по строке на элемент), а не одним JSON-столбцом — это прямое требование ТЗ.
- Порядок элементов сохраняется через `position`.
