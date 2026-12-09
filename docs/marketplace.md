# Bot Marketplace

The marketplace lets a server admin install ready-made bots published on covechat.dev. A marketplace bot is **declarative**: the catalog describes it as data (commands, a message template, a settings schema) and the server's built-in engine (`backend/internal/marketplace`) interprets it. No code is downloaded or executed.

- Catalog: `website/public/marketplace/v1/catalog.json` plus the avatars next to it. Served at `https://covechat.dev/marketplace/v1/catalog.json`.
- Built-in copy: `backend/internal/marketplace/snapshot/catalog.json`, embedded in the server as the offline fallback. Keep it identical to the website file with `node scripts/sync-marketplace-snapshot.mjs` (a backend test fails when they differ).
- Public page: `https://covechat.dev/marketplace/` (built from the same JSON). User guide: `website/src/content/docs/docs/administration/bot-marketplace.md`.

## Catalog schema (version 1)

```json
{
  "schema": 1,
  "generated_at": "2026-12-09T00:00:00Z",
  "bots": [ { "...entry..." } ]
}
```

An entry:

| Field | Meaning |
| --- | --- |
| `id` | Stable reverse-DNS identifier, for example `dev.covechat.welcome`. Never changes. |
| `name`, `username` | Display name and the suggested bot username (letters, digits, `_`). The server adds `_2`, `_3` ... when it is taken. |
| `short`, `long` | One-line and full description (plain text). |
| `translations` | Optional `{ "fa": { "name", "short", "long", "config": { "<field key>": "label", "<key>.help": "help text", "<key>.<option value>": "option label" } } }` for `fa`, `ar`, `ru`, `tr`. |
| `author` | Who made it. |
| `version` | Semver. The server offers an update when the catalog has a higher version than the install. |
| `category` | `community`, `productivity`, `fun`, `news` or `utilities`. |
| `avatar` | File name of a square PNG (at most 512 px, 256 KB) next to the catalog. The server fetches it, caches it and sends it to the admin screens inline; it also becomes the installed bot account's avatar (an update refreshes it unless the admin changed it). The starter bots' avatars are embedded in the server (`snapshot/avatars/`), so they show offline; an entry with no usable image gets a plain tile with its initial. |
| `min_server_version` | Semver. A server older than this lists the bot but refuses to install or update it (409 `marketplace_server_too_old`). A development server accepts everything. |
| `kind` | `commands`, `welcome`, `scheduled`, `rss` or `poll`. |
| `definition` | What the engine runs, see below. |

Entries that fail validation (unknown kind, bad semver, a definition that does not fit its kind, a duplicate id) are dropped by the server instead of failing the whole catalog.

### Definition

```json
{
  "config":   [ { "key": "message", "type": "text", "label": "Message", "default": "Hi", "required": true, "max_length": 300 } ],
  "commands": [ { "name": "roll", "description": "Roll a die", "reply": "{user} rolled {roll}" } ],
  "template": "Welcome {user} to {channel}!",
  "schedule": { "mode": "recurring" }
}
```

**Config fields** (`definition.config`) describe the form an admin fills in and are the validation schema for every install and settings change:

| Property | Meaning |
| --- | --- |
| `key`, `label`, `help` | Setting name (lowercase, `_`), label and help text. |
| `type` | `string` (one line), `text` (several lines), `number`, `select`, `channel` (a chat the bot is to post in; empty means every chat it is in) or `bool`. |
| `default`, `required` | Applied when the admin leaves a value out. A required field without a default must be provided. |
| `options` | `select` only: `[{ "value", "label" }]`. |
| `min`, `max` | `number` limits. |
| `max_length`, `pattern` | `string` and `text` limits; `pattern` is a Go regular expression that must match the whole value. |

A few keys have extra checks: `time` (`HH:MM`), `timezone` (an IANA name), `feed_url` (`http` or `https`, no credentials) and `dates` (see birthdays below). Unknown keys are refused. A refused value returns 400 `admin.errors.marketplace_config_invalid` with `details: { key, reason }`, where `reason` is one of `unknown`, `required`, `type`, `range`, `length`, `pattern`, `option`, `channel`, `format`.

### Kinds

- **`commands`**: `definition.commands` (at least one). Each command has `name`, `description`, and either `reply` (one template) or `replies` (one is picked at random). Optional: `require_args` with a `usage` text, and `lookup` (the key of a `text` setting holding `keywords | answer` lines; the best match answers, `not_found` is used otherwise, and with no arguments the topics are listed). People use a command as a slash command (`/roll 20`) or by starting a message with `!` or `/` and the name.
- **`welcome`**: `template`, posted when someone joins a chat the bot is in.
- **`scheduled`**: `template` plus `schedule.mode`. `recurring` needs `time`, `timezone` and (optionally) `days` (`daily`, `weekdays`, `weekends` or one weekday) settings. `dates` needs a `dates` text setting with one `MM-DD | Name | optional note` per line and posts the template with `{name}` and `{note}` on those days. A slot is claimed before posting, so it posts once even with several servers, and a missed time is caught up for up to six hours.
- **`rss`**: `template` (with `{title}`, `{link}`, `{summary}`) and a `feed_url` setting, optionally `interval_minutes` (default 60, minimum 5) and `max_items` (default 3, at most 5). The first check posts only the newest items, later checks post items not seen before. Feeds are fetched through the same private-network guard as webhooks (`bots.webhook_allow_private`).
- **`poll`**: exactly one command. `/poll Question | A | B | ...` (2 to 10 options) creates a poll message using the normal polls feature. Settings `anonymous`, `multiple` and `hours` are honored.

### Message templates

`{user}` (`@username`), `{username}`, `{channel}`, `{args}`, `{name}`, `{note}`, `{date}`, `{title}`, `{link}`, `{summary}`, `{config.<key>}` (a setting, expanded once), `{roll}` / `{roll:20}`, `{sides}`, `{number:1-6}`, `{pick:a|b|c}`, `{choose}`. Unknown tokens are left as written, text typed by people is never expanded again, and a message is capped at 3500 characters.

## How a marketplace bot runs

- Installing creates an ordinary bot account (BOT badge) owned by the installing admin. It records `marketplace_id` and `marketplace_version` on the bot (shown as a "Marketplace" tag in the Bots list), and the install (definition copy, settings, state) is stored under the `botmp:` key.
- It has no token and no webhook. The dispatcher hands its events to the engine before any gateway or webhook is tried, and the engine posts as the bot. Scopes are forced by kind: reading messages for `commands`/`poll`, members for `welcome`, sending for all.
- It acts only in chats it has been added to (the normal channel install), and is rate limited per bot and chat.
- `scheduled` and `rss` bots run from the leader-only job loop (the same mechanism as scheduled messages), so a cluster runs them once.
- Updating replaces the stored definition with the newer one, keeps the settings for keys that still exist, and applies defaults for new ones. An update that changes the kind, needs a newer server, or adds a required setting without a default is refused (the admin supplies it in the request).

## Signing

The signature is a detached ed25519 signature of the exact bytes of `catalog.json`, base64 encoded, served at `catalog.json.sig` next to it.

```sh
node scripts/sign-marketplace.mjs --generate --out marketplace-key.pem   # once; prints the public key
node scripts/sign-marketplace.mjs --key marketplace-key.pem              # after every catalog change
node scripts/sign-marketplace.mjs --verify --public <base64 public key>  # check
```

Keep the private key offline. The server verifies with `marketplace.public_key` (base64, raw 32 bytes):

| `public_key` | `require_signature` | Result |
| --- | --- | --- |
| set | any | The signature is fetched and checked. A catalog with a wrong signature is **always** rejected. |
| set | off | A catalog without a signature is accepted (shown as unsigned). |
| set | on | A catalog without a signature is rejected. |
| not set | off | Accepted without checks (default). |
| not set | on | Rejected (`no_public_key`). |

A rejected or unreachable catalog falls back to the last good copy, then to the built-in list; the admin screen says which and why (`fetch_failed`, `bad_signature`, `no_public_key`, `invalid_catalog`, `unsigned`).

## Settings

| Key | Default | Notes |
| --- | --- | --- |
| `marketplace.enabled` | `true` | Admins can change it. When off, the list is empty, installs are refused and installed bots stop answering. |
| `marketplace.url` | `https://covechat.dev/marketplace/v1/catalog.json` | Owner only, needs the password. `http` or `https`. |
| `marketplace.require_signature` | `false` | Owner only. |
| `marketplace.public_key` | empty | Owner only. |

In `config.toml`: `[marketplace]` with `enabled`, `url`, `require_signature`, `public_key`.

## Admin API

All routes need a server admin (403 otherwise). Errors are i18n keys under `admin.errors.marketplace_*`.

| Route | Purpose |
| --- | --- |
| `GET /api/admin/marketplace[?refresh=1]` | The catalog (cached one hour; `refresh=1` fetches again) with `source` (`remote`, `stale`, `builtin`), `error`, `signed`, `server_version`, per-item `compatible` and `installs`. |
| `POST /api/admin/marketplace/install` | `{ id, config, username? }`. 201 with the install. At most 50 installs per server. |
| `GET /api/admin/marketplace/installed` | The installs with their settings schema and `update_available`. |
| `PATCH /api/admin/marketplace/installed/{bot_id}` | `{ config }`, merged into the settings and validated. |
| `POST /api/admin/marketplace/installed/{bot_id}/update` | Applies the newer catalog version. Optional `{ config }` for settings new in that version. |
| `DELETE /api/admin/marketplace/installed/{bot_id}` | Removes the bot account and its install. |

Install, settings changes, updates and removals are audit logged as `marketplace.install`, `marketplace.config`, `marketplace.update` and `marketplace.uninstall`.

## Publishing a bot

See "Publish your own bot" in the user guide: add the avatar and the entry, run `node scripts/sync-marketplace-snapshot.mjs`, run `go test ./...` in `backend/` (it validates the catalog), and open a pull request. The maintainer signs the catalog on release.
