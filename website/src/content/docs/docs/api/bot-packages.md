---
title: Bot packages
description: Write a bot that server admins upload as a .covebot file. The package format, the manifest, the sandbox limits, the host API and the Go SDK.
---

A bot package is a `.covebot` file that a server admin uploads in **Server admin > Uploaded bots**. It can hold declarative rules, code that runs in a sandbox, or both. Admins install it after reviewing what it asks for; see [Uploaded bots](/docs/administration/uploaded-bots/).

The full specification is `docs/design/bot-packages.md` in the repository. The Go SDK is in `packages/cove-bot-sdk`, and two complete examples are in `examples/bots` (`echo` and `github-releases`).

## The package

A `.covebot` is a flat zip file.

| File | When | What |
| --- | --- | --- |
| `manifest.json` | always | Identity, permissions, limits, commands and settings. |
| `rules.json` | kind `rules` or `rules+wasm` | The same rules the marketplace uses. |
| `bot.wasm` | kind `wasm` or `rules+wasm` | Your code, a WebAssembly (WASI preview 1) reactor module. |
| the avatar | optional | The PNG named in `manifest.avatar`: square, 32 to 512 px, at most 256 KB. |
| `checksums.sha256`, `checksums.sha256.sig` | optional | SHA-256 of every file, and an ed25519 signature of that list. |

Unknown fields in the manifest are errors, so a typo cannot silently drop a permission. The manifest JSON Schema is `backend/internal/botpkg/manifest.schema.json`, and a server serves it at `GET /api/admin/bot-packages/manifest-schema`.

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

- `id` is a lower case reverse-DNS name and the identity of the bot. `version` is semver; an update must be newer.
- `cove` is the oldest server version the bot works with.
- `permissions.events`: `messages`, `mentions`, `commands`, `member_join`, `reactions`, `schedule`.
- `permissions.actions`: `send_message`, `react`, `edit_own_messages`, `delete_own_messages`, `manage_pins`, `create_sub_bots`.
- `permissions.network.allow`: host names, no IP addresses. An entry may start with `*.` to cover every subdomain of a domain (`*.googleusercontent.com`, not the domain itself). A bare `*` or a wildcard over a public suffix such as `*.com` or `*.github.io` is refused. The admin sees the wildcard when approving.
- `limits`: what you ask for. The server gives you the smaller of that and its own maximum.
- `settings`: a form the admin fills in. Types are `string`, `text`, `number`, `select`, `channel` and `bool`. `secret: true` hides the value for good.

The admin sees every permission and approves it. A later version that asks for more has to be approved again.

## What the server checks

Before anything is stored, the server checks the size, the number of files, the uncompressed size and ratio (zip bombs), file names (no `..`, absolute paths or drive letters), the manifest, the rules, the avatar, the checksums and signature, and that `bot.wasm` compiles, imports only `cove_v1` and WASI, and exports what it must. The zip is never unpacked to disk.

## The sandbox

Code runs in [wazero](https://wazero.io) with WASI preview 1 and no file system, environment or sockets. The only way out is the `cove_v1` host module.

- One instance per bot. `limits.call_ms` is the time one event may spend running your code. Time spent waiting for an `http_fetch` answer does not count, so a slow AI service does not use it up; an infinite loop is still killed. A separate cap on the whole event, waiting included, is set by the server owner (120 seconds by default). Growing past `limits.memory_mb` traps.
- Per-minute budgets for events, run time and HTTP calls. An event over budget is dropped.
- By default five failures within ten minutes switch the bot off and notify the admins. The server owner can change both numbers.
- Bots never receive messages written by bots, so two bots cannot loop each other.
- In a cluster each bot runs on one node only, the leader.

Keep state in the key-value store, not in memory: the instance is closed after ten idle minutes and may be recreated at any time.

## Events

Your `cove_on_event(ptr, len)` gets one JSON event:

```json
{ "v": 1, "type": "command", "bot": { "id": "...", "username": "echo_bot" },
  "channel_id": "...", "user": { "id": "...", "username": "ann", "is_bot": false },
  "command": { "name": "echo", "args": "hello" }, "message": { "id": "...", "text": "/echo hello" } }
```

| `type` | Extra fields | Needs |
| --- | --- | --- |
| `command` | `command`, `message` | `commands` |
| `message` | `message` | `messages` (or `mentions` when mentioned) |
| `member_join` | | `member_join` |
| `reaction` | `reaction` | `reactions` |
| `schedule` | `schedule: {name, payload}` | `schedule` |
| `start` | | nothing; sent after install, update, switching on and a settings change |

In the web app a command argument with spaces has to be written in quotes, for example `/echo "hello there"`.

## Host API `cove_v1`

Every import takes `(req_ptr, req_len, out_ptr, out_cap)` and returns a length. The request is JSON. The reply is `{"ok":true,"result":...}` or `{"ok":false,"error":{"code":"...","message":"..."}}`. If the reply is larger than `out_cap`, call `result` to read it. A negative return means a pointer was out of range.

| Import | Request | Needs |
| --- | --- | --- |
| `send_message` | `channel_id`, `text`, `reply_to?` | `send_message` |
| `edit_message`, `delete_message` | `channel_id`, `message_id`, `text?` | `edit_own_messages`, `delete_own_messages` |
| `react` | `channel_id`, `message_id`, `emoji`, `remove?` | `react` |
| `pin_message` | `channel_id`, `message_id`, `unpin?` | `manage_pins` |
| `create_sub_bot` | `username`, `description?` | `create_sub_bots` |
| `kv_get`, `kv_set`, `kv_delete`, `kv_list` | `key`, `value`, `prefix`... | `storage.max_kb` above 0 |
| `http_fetch` | `url`, `method?`, `headers?`, `body?`, `timeout_ms?`, `max_bytes?` | `network.allow` |
| `set_timer`, `cancel_timer` | `name`, `delay_ms`, `every_ms?`, `payload?` | `schedule` |
| `get_settings`, `get_info`, `log` | | |

Error codes: `invalid_request`, `permission_denied`, `not_found`, `rate_limited`, `quota_exceeded`, `forbidden_host`, `network_error`, `not_in_channel`, `internal`.

Limits: a key is at most 128 bytes, a value 64 KiB, at most 2000 entries, at most 20 timers. Messages are rate limited per chat.

`http_fetch` only speaks HTTPS to port 443 and only to hosts you listed. The address is checked again when the connection is made, so names that point to private, loopback, link-local or metadata addresses are refused, and each redirect (at most three) is checked the same way: **list every host a redirect can lead to.** Google Drive and Docs downloads, for example, redirect to `*.googleusercontent.com`, so list that too or the redirect is refused. By default a request body is at most 10 MB, a response at most 25 MB and one call at most 60 seconds; the server owner can change these. `max_bytes` makes the server cut the answer at that size (`truncated` is then true). A reply is copied into your memory and parsed there, so the server also cuts it to about a third of `limits.memory_mb`: a bot with 64 MB reads up to about 21 MB in one answer. For bigger files read in parts with `max_bytes` and a `Range` header, or ask for more memory.

## Build one with Go

The SDK uses the standard Go toolchain, `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`. A bot registers a handler in `init()` and keeps `main()` empty:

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

Then build and pack it:

```
node packages/cove-bot-sdk/build.mjs examples/bots/echo
```

This produces `examples/bots/echo.covebot`, ready to upload. The `covebot` command (`backend/cmd/covebot`) offers `build`, `pack`, `check` and `keygen` for signing. Write bots in another language by compiling to a WASI reactor that exports `memory`, `cove_alloc` and `cove_on_event` and imports `cove_v1`; the Go SDK shows the shape. A JavaScript path is planned, not shipped yet.
