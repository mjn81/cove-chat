# Uploaded bot packages

Server admins can upload their own bots to their server. A bot comes as a `.covebot` file. It can carry declarative
rules (the same ones the [marketplace](../marketplace.md) uses), real code that runs in a sandbox, or both. This document is the
specification; the code is in `backend/internal/botpkg` (the format), `backend/internal/botrt` (the runtime) and
`backend/internal/api/botpkgs.go` (the admin API). The Go SDK is in `packages/cove-bot-sdk`, examples in `examples/bots`.

## Who may do what

Server staff roles, high to low: owner, admin, moderator. A moderator can do what an admin could before roles were split, minus
every bot install, update, configure and remove. Moderators see the bot lists read-only and may switch off a misbehaving uploaded bot.

| | Owner | Admin | Moderator |
| --- | --- | --- | --- |
| See the bot lists and a bot's log | yes | yes | yes (read-only) |
| Upload and look at a package (inspect) | yes | yes | no |
| Install, update, change settings of a package with **rules only** | yes | yes | no |
| Install, update, change settings of a package with **code** | yes | yes | no |
| Switch a bot off | yes | yes | yes |
| Switch a bot on, uninstall it | yes | yes | no |
| Change the policy (`bots.uploads.*`) | yes | the plain switches only (`enabled`, `max_package_mb`, `max_installed`, the defaults) | no |

Installing or updating a package with code, switching a code bot on, and changing a code bot's settings also ask the caller (admin or
owner) for their password again (`password` in the request body; a wrong one is `403`). A stolen session therefore cannot put code
on the server.

A moderator who tries to install is refused with `403`, and `inspect` reports `blocked: admin_required`. The client shows:
"Only server admins can install bots. Ask an admin or the server owner."

The policy keys that widen what code may do (`code_enabled`, `require_signature`, `public_key`, every `max_*`) are owner only,
like the other keys that weaken a protection.

## Package format

A `.covebot` is a zip file. Flat: no directories.

| File | Needed | What |
| --- | --- | --- |
| `manifest.json` | always | Identity, permissions, limits, commands, settings. Schema: `backend/internal/botpkg/manifest.schema.json` (also served at `GET /api/admin/bot-packages/manifest-schema`). |
| `rules.json` | kind `rules`, `rules+wasm` | `{ "kind": "<marketplace kind>", "definition": { ... } }`. The same schema and validation as a marketplace catalog entry. |
| `bot.wasm` | kind `wasm`, `rules+wasm` | The code: a WebAssembly (WASI preview 1) reactor module. |
| the avatar | optional | The file named in `manifest.avatar`. PNG, square, 32 to 512 px, at most 256 KB. |
| `checksums.sha256` | optional | `sha256sum` format, one line per file. When present every file must match and every file must be listed. |
| `checksums.sha256.sig` | optional | Detached ed25519 signature (base64) of `checksums.sha256`, the same scheme as the marketplace catalog. |
| `README.md`, `LICENSE`, `LICENSE.md`, `CHANGELOG.md` | optional | Read for size only, never shown or run. |

### manifest.json

```json
{
  "schema": 1,
  "id": "dev.example.releases",
  "name": "GitHub releases",
  "version": "1.2.0",
  "description": "What it does in a sentence or two.",
  "author": "Example Ltd",
  "homepage": "https://example.dev/bots/releases",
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
  "limits": { "call_ms": 15000, "memory_mb": 32, "calls_per_minute": 120, "cpu_sec_per_minute": 10, "http_per_minute": 30 },
  "commands": [ { "name": "releases", "description": "Show the latest release" } ],
  "settings": [ { "key": "token", "type": "string", "label": "Token", "secret": true } ]
}
```

- `id`: reverse-DNS, lower case, at least two parts. The package's identity: updates must keep it.
- `version`: semver. An update must be newer than what is installed.
- `cove`: the oldest server version the package works with. A server that is older refuses it (not in a dev build).
- `kind`: `rules`, `wasm` or `rules+wasm`.
- `permissions.events`: `messages`, `mentions`, `commands`, `member_join`, `reactions`, `schedule`.
- `permissions.actions`: `send_message`, `react`, `edit_own_messages`, `delete_own_messages`, `manage_pins`, `create_sub_bots`.
- `permissions.network.allow`: host names (no IP addresses, no schemes). Only these can be fetched. An entry may be `*.domain` for every subdomain of a registered domain (never the domain itself, never a bare `*`, never a public suffix such as `*.com` or `*.github.io`); the review UI shows it as "any subdomain of". Redirects are checked against the same list, so a package lists every host a redirect can lead to (Google Drive and Docs downloads end on `*.googleusercontent.com`).
- `permissions.storage.max_kb`: the key-value quota the bot asks for.
- `limits`: what the bot asks for. The server grants `min(asked, server maximum)`, and its own default for what is left out.
- `commands`: slash commands. They are registered in every chat the bot is in. A typed `/name args` or `!name args` is delivered as a `command` event.
- `settings`: the form the admin fills in at install. Same field types as the marketplace (`string`, `text`, `number`, `select`, `channel`, `bool`) plus `secret: true` (code packages only, one-line strings): the value is never shown again and never put anywhere but the bot's own settings.

A package of kind `rules` has no `permissions`, `limits` or `commands` in the manifest (the rules carry their own commands). Strict
decoding: an unknown field is an error, so a typo cannot silently drop a permission.

### Validation (what the server checks before anything is stored)

- Size of the file (`bots.uploads.max_package_mb`), at most 16 entries, declared **and** actual uncompressed sizes, total
  uncompressed size, and a compression-ratio limit (zip bomb). Sizes are enforced while reading, not from the header alone.
- Names: printable ASCII only, no absolute paths, `\`, `:` (drive letters), `..`, `.` or empty segments, control characters or
  NUL (zip slip), and only the known file names below are accepted. The zip is never extracted to disk.
- Only known files. Manifest and rules decoded strictly and validated; rules go through the marketplace engine's validator.
- `bot.wasm` starts with the WebAssembly header, compiles, imports only `cove_v1` and `wasi_snapshot_preview1`, exports `memory`,
  `cove_alloc` and `cove_on_event`, and is a reactor (`_initialize`, no `_start`).
- Avatar is a real PNG within the limits above.
- Checksums match; the signature verifies against `bots.uploads.public_key` when set; with `require_signature` an unsigned package is refused.

Failures are reported with a stable code (`bad_zip`, `too_large`, `too_many_files`, `unsafe_path`, `zip_bomb`, `unknown_file`,
`missing_file`, `manifest_invalid`, `rules_invalid`, `wasm_invalid`, `avatar_invalid`, `checksum_mismatch`, `bad_signature`,
`unsigned`, `server_too_old`).

## Admin flow

1. `POST /api/admin/bot-packages/inspect` (multipart `file`): validates everything, stores nothing, returns what the package
   asks for (permissions, granted limits, settings, commands, signature state), whether this caller may install it
   (`blocked`: `admin_required`, `code_disabled`, `limit_reached`) and, when the same package is installed, what changed.
2. `POST /api/admin/bot-packages` (multipart `file` and `approval`): `approval` is the admin's explicit approval:
   `package_sha256` (the file reviewed is the file installed), `permissions` (must equal what the package asks for),
   `settings`, `channels` (group chats to add the bot to), optional `username`. Creates the bot account, stores the package,
   seals the settings, adds the bot to the chats.
3. `GET /api/admin/bot-packages`, `GET /api/admin/bot-packages/{id}`: list and detail (status, version, permissions, limits,
   settings without secrets, commands, chats, usage).
4. `PATCH /api/admin/bot-packages/{id}`: `enabled` and/or `settings`.
5. `POST /api/admin/bot-packages/{id}/update` (multipart): same id, higher version, same kind. If the new version asks for anything
   the approved set does not cover, the answer is `409 bot_package_permissions_changed` with the difference; the admin sends it
   again with `permissions` set to the full new set to approve it. A shrinking set needs no approval.
6. `GET /api/admin/bot-packages/{id}/logs`: the bot's log, newest first.
7. `DELETE /api/admin/bot-packages/{id}`: removes the bot account (and its installs in chats), its key-value data, timers, log,
   usage, sealed settings, avatar file and code. Messages it sent stay.

Audit trail entries: `botpkg.install`, `botpkg.update`, `botpkg.config`, `botpkg.enable`, `botpkg.disable`, `botpkg.uninstall`.
`GET /api/server-info` has `bot_uploads` (`code_enabled`, `max_package_mb`) while uploads are on, and `/api/version` lists the
capabilities `bot_uploads` and `bot_code`.

### Policy (`[bots.uploads]`)

`enabled`, `code_enabled`, `require_signature`, `public_key`, `max_package_mb` (8), `max_installed` (20), and for call time,
memory, calls per minute, CPU seconds per minute and storage a `default_*` and a `max_*`. See `backend/config.toml.example`.
Turning `enabled` off stops every uploaded bot (rules and code) without deleting anything. Turning `code_enabled` off stops code bots.

## What a bot can see and do (security model)

- A bot is an ordinary bot account. It acts only through that account, only in chats it was added to, and the server checks
  the same things it checks for an API bot: membership, the install's scopes (derived from the approved permissions, never
  chosen by the bot or the person adding it), DM rules, rate limits.
- Scopes: `messages.read` for `messages`, `mentions`, `commands` (typed commands arrive as messages) or `reactions`;
  `messages.send` for any action; `members.read` for `member_join`. **A bot with `messages.read` sees the plaintext of the
  chats it is in**; the permission screen says so. The runtime hands the bot only the events it asked for.
- **End-to-end encryption.** Cove's chats are server-trusted: the server holds the channel keys and seals messages at rest
  (see `docs/bots-api.md`). A bot is a member of the chat and the server seals and opens messages on its behalf, exactly as for an API
  bot. There is no client-held key a bot could not reach, and nothing in this feature changes that. Admins are told on the
  review screen what reading messages means.
- Secrets (settings marked `secret`) are sealed with AES-256-GCM under a key derived from the server's master key, and are
  handed to the bot at start. They are never returned by the API.
- Code can only be installed by an admin or the owner, only while `code_enabled`, and (optionally) only when signed by a key the owner trusts.

## Sandbox runtime (`botrt`)

Code runs in [wazero](https://wazero.io) (pure Go, no cgo), WASI preview 1 with **no** file system, environment, arguments or
sockets, and no clock beyond what the host offers. The only way out is the `cove_v1` host module.

- One runtime and one instance per bot, a shared compiled-module cache, no shared memory between bots. An instance is
  closed after 10 minutes without events and recreated on the next one: bots keep state in the key-value store.
- Each event handler call has a time budget (`limits.call_ms`) enforced with `WithCloseOnContextDone`, so an infinite
  loop is killed. The budget is a stopwatch of the guest's own running time: it is paused while the guest is blocked in `http_fetch`
  (`execBudget` in `botrt/budget.go`), so waiting 20 s for an AI answer costs nothing. A second, wall-clock deadline for the whole event,
  waits included, is `bots.uploads.max_event_wall_sec` (120 s by default, never below `call_ms`); it is what stops a bot that hangs.
  A guest blocked in `http_fetch` also gives up its slot of the concurrency semaphore until the answer arrives. The memory limit (`limits.memory_mb`, in 64 KiB pages) makes a growing allocation trap. After a timeout or trap
  the instance is dropped and recreated.
- Budgets per minute per bot: handler calls, guest CPU time (wall time minus time inside host calls) and `http_fetch`
  calls. An event over budget is dropped and a line is written to the bot's log once a minute.
- Crash counter: `bots.uploads.crash_limit` failures (5 by default; traps, timeouts, bad exports; a handler that returns non-zero is not a crash) within `crash_window_min` minutes (10)
  switch the bot off (`disabled_reason` is `crashes` or `timeouts`), write a log line and message the server's admins.
- A semaphore limits how many guests run at the same time on the node.
- `log` is rate limited (burst 40, 20 a second, 500 characters a line); the last 300 lines are kept and shown to admins.
- Bot-authored messages are never delivered to bots, so two bots cannot loop each other.

### Cluster

Each bot runs on exactly one node: the one that holds the leader lease (`clusternode.Lead`), which starts `Manager.Run`. Events
that happen on other nodes are published on the cluster bus (`botpkg_event`) and the leader runs them; changes (update,
settings, enable, disable, uninstall) publish `botpkg_invalidate` so the leader reloads. When leadership moves, the new leader
starts runners on demand and the old one stops them. Timers live in the database, so they survive the move.

## Host API `cove_v1`

The guest exports:

| Export | Meaning |
| --- | --- |
| `memory` | Linear memory. |
| `cove_alloc(size i32) -> ptr i32` | Returns memory the host may write an event into. |
| `cove_free(ptr i32)` | Optional. |
| `cove_on_event(ptr i32, len i32) -> i32` | Handles one event (JSON at ptr). Return 0 for success. |
| `cove_init() -> i32` | Optional, called once after instantiation. |
| `_initialize` | Reactor start (standard Go does this for `-buildmode=c-shared`). `_start` is refused. |

Every import from `cove_v1` has the same shape: `fn(req_ptr, req_len, out_ptr, out_cap) -> i32`. The request is JSON. The host
writes a JSON envelope to `out_ptr` and returns its length: `{"ok":true,"result":{...}}` or
`{"ok":false,"error":{"code":"...","message":"..."}}`. If the reply is longer than `out_cap`, nothing is written, the full
length is returned, and the guest calls `result(out_ptr, out_cap)` to read the same reply (the call is never repeated). A negative
return value means a pointer was out of range.

| Import | Request | Result | Needs |
| --- | --- | --- | --- |
| `send_message` | `channel_id`, `text`, `reply_to?` | `message_id` | action `send_message` |
| `edit_message` | `channel_id`, `message_id`, `text` | | `edit_own_messages` |
| `delete_message` | `channel_id`, `message_id` | | `delete_own_messages` |
| `react` | `channel_id`, `message_id`, `emoji`, `remove?` | | `react` |
| `pin_message` | `channel_id`, `message_id`, `unpin?` | | `manage_pins` |
| `create_sub_bot` | `username`, `description?` | `id`, `username`, `token` | `create_sub_bots` |
| `kv_get` | `key` | `found`, `value` | storage quota > 0 |
| `kv_set` | `key`, `value` | | storage quota |
| `kv_delete` | `key` | | storage quota |
| `kv_list` | `prefix?`, `after?`, `limit?` | `keys`, `next?` | storage quota |
| `http_fetch` | `url`, `method?`, `headers?`, `body?`, `timeout_ms?` | `status`, `headers`, `body`, `body_base64?`, `truncated`, `url` | `network.allow` |
| `set_timer` | `name`, `delay_ms`, `every_ms?`, `payload?` | | event `schedule` |
| `cancel_timer` | `name` | | |
| `get_settings` | | the settings object | |
| `get_info` | | `bot`, `abi`, `limits` | |
| `log` | `level`, `message` | | |
| `result` | (buffer only) | | |

Error codes: `invalid_request`, `permission_denied`, `not_found`, `rate_limited`, `quota_exceeded`, `forbidden_host`, `reply_too_large`,
`network_error`, `not_in_channel`, `internal`.

Key-value limits: key 128 bytes, value 64 KiB, 2000 entries, total size within the approved `storage_kb`. At most 20 timers per bot.
Messages go through a per bot and chat rate limit (burst 5, 2 a second).

### Events (the JSON given to `cove_on_event`)

`{"v":1,"type":"...","bot":{"id","username"},"channel_id","user":{"id","username","is_bot"}, ...}` with one of:

| `type` | extra fields | Needs permission event |
| --- | --- | --- |
| `command` | `command: {name,args,options?}`, `message: {id,text,reply_to?,mentioned?}` | `commands` |
| `message` | `message` | `messages`, or `mentions` when the bot is mentioned |
| `member_join` | | `member_join` |
| `reaction` | `reaction: {message_id,emoji,added}` | `reactions` |
| `schedule` | `schedule: {name,payload}` | `schedule` |
| `start` | | none; sent after install, update, enable and a settings change, so a bot can set its timers |

### http_fetch rules

- `https` only, port 443 only, host exactly on `permissions.network.allow`; no credentials in the URL; no IP literals.
- The address is checked again when the connection is made (after DNS), so a name that resolves to a private address, or that
  changes between lookup and connect (DNS rebinding), is refused. Blocked: loopback, private (RFC 1918, ULA), link-local (including
  the 169.254.169.254 metadata address), CGNAT, multicast, unspecified, documentation, benchmark, reserved, NAT64 and 6to4 ranges, and IPv4-mapped forms of all of them.
- Redirects are followed at most 3 times and every hop is checked the same way. No proxy, no keep-alive, no cookies.
- Tunable in `[bots.uploads]`: `fetch_timeout_sec` (60 s), `max_fetch_request_mb` (10), `max_fetch_response_mb` (25; `truncated` says it was cut), a per-minute call budget (`default_http_per_minute`, `max_http_per_minute`). A request may pass `max_bytes` to cap its own answer, together with a `Range` header to read a big file in parts.
- A reply is copied into the guest and parsed there, which needs about three times its size, so the answer is also cut to a third of the bot's memory (a 64 MB bot gets up to about 21 MB per call, flagged `truncated`), and a reply that cannot fit at all comes back as the error `reply_too_large` instead of making the guest run out of memory.
- Raising a maximum lifts an installed bot only up to what its manifest asked for (`botrt.Clamp`); a limit it did not ask for keeps its value.

## Storage

| Data | Where |
| --- | --- |
| Package record (manifest, rules, approved permissions, granted limits, sealed settings, checksums) | `botpkg:{bot_id}` |
| Code (`bot.wasm`) | blob storage (local disk or S3), referenced by the record; its SHA-256 is checked on every load |
| Bot key-value data | `botkv:{bot_id}:{key}` |
| Log, timers, usage | `botlog:`, `bottm:`, `botuse:` |
| Rules of a package | a marketplace install record with id `pkg:{package id}`, run by the marketplace engine |

All of them are removed when the bot is uninstalled.

## Not in this version

- Android has no upload screens; it shows a note to manage uploaded bots on the web.
- A JavaScript path (QuickJS compiled to WebAssembly) is documented but not shipped.
- Uploaded bots are not shown in the marketplace list and are not shared between servers.
