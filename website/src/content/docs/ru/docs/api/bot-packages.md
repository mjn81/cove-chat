---
title: Пакеты ботов
description: Напишите бота, который администраторы сервера загружают как файл .covebot. Формат пакета, манифест, ограничения изолированной среды, API хоста и Go SDK.
---

Пакет бота — это файл `.covebot`, который администратор сервера загружает в **Server admin > Uploaded bots**. В нём могут быть декларативные правила, код, выполняемый в изолированной среде, или и то и другое. Администратор устанавливает его, проверив, что он просит; см. [Загруженные боты](/ru/docs/administration/uploaded-bots/).

Полная спецификация — `docs/design/bot-packages.md` в репозитории. Go SDK лежит в `packages/cove-bot-sdk`, два готовых примера — в `examples/bots` (`echo` и `github-releases`).

## Пакет

`.covebot` — это плоский zip-файл.

| Файл | Когда | Что |
| --- | --- | --- |
| `manifest.json` | всегда | Идентификатор, разрешения, лимиты, команды и настройки. |
| `rules.json` | тип `rules` или `rules+wasm` | Те же правила, что в каталоге ботов. |
| `bot.wasm` | тип `wasm` или `rules+wasm` | Ваш код: реактор WebAssembly (WASI preview 1). |
| аватар | по желанию | PNG, указанный в `manifest.avatar`: квадрат от 32 до 512 px, не более 256 КБ. |
| `checksums.sha256`, `checksums.sha256.sig` | по желанию | SHA-256 каждого файла и подпись ed25519 этого списка. |

Неизвестные поля манифеста считаются ошибкой, поэтому опечатка не потеряет разрешение незаметно. JSON Schema манифеста лежит в `backend/internal/botpkg/manifest.schema.json`, сервер отдаёт её по `GET /api/admin/bot-packages/manifest-schema`.

```json
{
  "schema": 1,
  "id": "dev.example.releases",
  "name": "GitHub releases",
  "version": "1.2.0",
  "description": "Posts new releases of a repository.",
  "author": "Example Ltd",
  "cove": "0.12.0",
  "avatar": "avatar.png",
  "username": "releases_bot",
  "kind": "wasm",
  "permissions": {
    "events": ["commands", "schedule"],
    "actions": ["send_message"],
    "network": { "allow": ["api.github.com"] },
    "storage": { "max_kb": 64 }
  },
  "limits": { "call_ms": 15000, "memory_mb": 32 },
  "commands": [{ "name": "releases", "description": "Show the latest release" }],
  "settings": [{ "key": "token", "type": "string", "label": "Token", "secret": true }]
}
```

- `id` — обратное DNS-имя в нижнем регистре, идентичность бота. `version` — semver; обновление должно быть новее.
- `cove` — самая старая версия сервера, с которой бот работает.
- `permissions.events`: `messages`, `mentions`, `commands`, `member_join`, `reactions`, `schedule`.
- `permissions.actions`: `send_message`, `react`, `edit_own_messages`, `delete_own_messages`, `manage_pins`, `create_sub_bots`.
- `permissions.network.allow`: точные имена хостов, без масок и IP-адресов.
- `limits`: то, что вы просите. Сервер даёт меньшее из этого и своего максимума.
- `settings`: форма для администратора. Типы: `string`, `text`, `number`, `select`, `channel` и `bool`. `secret: true` навсегда скрывает значение.

Администратор видит каждое разрешение и одобряет его. Если следующая версия просит больше, её нужно одобрить заново.

## Что проверяет сервер

Прежде чем что-либо сохранить, сервер проверяет размер, число файлов, размер после распаковки и степень сжатия (zip-бомбы), имена файлов (без `..`, абсолютных путей и букв дисков), манифест, правила, аватар, контрольные суммы и подпись, а также что `bot.wasm` компилируется, импортирует только `cove_v1` и WASI и экспортирует всё нужное. Zip никогда не распаковывается на диск.

## Изолированная среда

Код выполняется в [wazero](https://wazero.io) с WASI preview 1, без файловой системы, окружения и сокетов. Единственный выход наружу — модуль хоста `cove_v1`.

- Один экземпляр на бота. У каждого события есть лимит времени (`limits.call_ms`), бесконечный цикл прерывается. Выход за `limits.memory_mb` приводит к ошибке выполнения.
- Бюджеты в минуту на события, время работы и HTTP-запросы. Событие сверх бюджета отбрасывается.
- Пять сбоев за десять минут выключают бота и уведомляют администраторов.
- Боты не получают сообщения, написанные ботами, поэтому два бота не зациклят друг друга.
- В кластере каждый бот работает только на одном узле — лидере.

Храните состояние в хранилище «ключ-значение», а не в памяти: экземпляр закрывается после десяти минут простоя и может быть создан заново в любой момент.

## События

Ваша `cove_on_event(ptr, len)` получает одно JSON-событие:

```json
{ "v": 1, "type": "command", "bot": { "id": "...", "username": "echo_bot" },
  "channel_id": "...", "user": { "id": "...", "username": "ann", "is_bot": false },
  "command": { "name": "echo", "args": "hello" }, "message": { "id": "...", "text": "/echo hello" } }
```

| `type` | Дополнительные поля | Нужно |
| --- | --- | --- |
| `command` | `command`, `message` | `commands` |
| `message` | `message` | `messages` (или `mentions`, если бота упомянули) |
| `member_join` | | `member_join` |
| `reaction` | `reaction` | `reactions` |
| `schedule` | `schedule: {name, payload}` | `schedule` |
| `start` | | ничего; приходит после установки, обновления, включения и смены настроек |

В веб-приложении аргумент команды с пробелами нужно писать в кавычках, например `/echo "hello there"`.

## API хоста `cove_v1`

Каждый импорт принимает `(req_ptr, req_len, out_ptr, out_cap)` и возвращает длину. Запрос — JSON. Ответ — `{"ok":true,"result":...}` или `{"ok":false,"error":{"code":"...","message":"..."}}`. Если ответ больше `out_cap`, прочитайте его вызовом `result`. Отрицательное значение означает, что указатель вне допустимой области.

| Импорт | Запрос | Нужно |
| --- | --- | --- |
| `send_message` | `channel_id`, `text`, `reply_to?` | `send_message` |
| `edit_message`, `delete_message` | `channel_id`, `message_id`, `text?` | `edit_own_messages`, `delete_own_messages` |
| `react` | `channel_id`, `message_id`, `emoji`, `remove?` | `react` |
| `pin_message` | `channel_id`, `message_id`, `unpin?` | `manage_pins` |
| `create_sub_bot` | `username`, `description?` | `create_sub_bots` |
| `kv_get`, `kv_set`, `kv_delete`, `kv_list` | `key`, `value`, `prefix`... | `storage.max_kb` больше 0 |
| `http_fetch` | `url`, `method?`, `headers?`, `body?`, `timeout_ms?` | `network.allow` |
| `set_timer`, `cancel_timer` | `name`, `delay_ms`, `every_ms?`, `payload?` | `schedule` |
| `get_settings`, `get_info`, `log` | | |

Коды ошибок: `invalid_request`, `permission_denied`, `not_found`, `rate_limited`, `quota_exceeded`, `forbidden_host`, `network_error`, `not_in_channel`, `internal`.

Лимиты: ключ — до 128 байт, значение — до 64 КиБ, до 2000 записей, до 20 таймеров. Сообщения ограничены по частоте на каждый чат.

`http_fetch` работает только по HTTPS на порт 443 и только с перечисленными вами хостами. Адрес проверяется ещё раз при подключении, поэтому имена, указывающие на частные, локальные, link-local и служебные адреса, отклоняются, а каждое перенаправление (не более трёх) проверяется так же. Запрос — до 256 КиБ, ответ — до 1 МиБ и десять секунд.

## Бот на Go

SDK использует стандартный набор инструментов Go: `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`. Бот регистрирует обработчик в `init()` и оставляет `main()` пустой:

```go
package main

import covebot "github.com/cove-suite/cove-chat/packages/cove-bot-sdk/go"

func init() {
	covebot.OnEvent(func(ev *covebot.Event) error {
		if ev.Type == "command" && ev.Command.Name == "echo" {
			_, err := covebot.Reply(ev, ev.Command.Args)
			return err
		}
		return nil
	})
}

func main() {}
```

Затем соберите и упакуйте его:

```
node packages/cove-bot-sdk/build.mjs examples/bots/echo
```

Получится `examples/bots/echo.covebot`, готовый к загрузке. Команда `covebot` (`backend/cmd/covebot`) умеет `build`, `pack`, `check` и `keygen` для подписи. Ботов на других языках можно писать, компилируя в реактор WASI, который экспортирует `memory`, `cove_alloc` и `cove_on_event` и импортирует `cove_v1`; форму показывает Go SDK. Путь для JavaScript запланирован, но пока не выпущен.
