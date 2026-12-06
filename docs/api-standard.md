# Cove Client/Server API Standard

Normative rules for how every Cove client (web, desktop, Android) talks to a Cove server. The key words MUST, SHOULD and MAY are used as in RFC 2119. Reference code: `backend/internal/apistd` (constants, parsing), `backend/internal/middleware/clientversion.go` (enforcement), `client-web/src/lib/api-standard.ts`, Android `ApiStandard.kt`.

Goal: an old client never crashes or loses all access when the server gains features, and a new client degrades gracefully against an old server.

## 1. Versions

- `api_version` is a single **integer** describing the wire contract. It is bumped **only on a breaking change** (removing or re-typing a field, changing the meaning of a value, removing an endpoint or event). Additive changes MUST NOT bump it. Current value: **2** (see section 12 for what changed in 2).
- The app version is separate semver (`0.9.9`). It identifies a build; it is never used to decide whether a feature exists (use capabilities, section 6).

## 2. Headers

| Header | Direction | Value |
|---|---|---|
| `X-Cove-Client` | client -> server, every request | `<platform>/<semver> (api <n>)`, e.g. `web/0.10.0 (api 2)`. Platforms: `web`, `desktop`, `android`. |
| `X-Cove-API-Version` | server -> client, every response (including errors and 404) | integer |
| `X-Cove-Server-Version` | server -> client, every response | server semver |
| `X-Cove-Client-Outdated` | server -> client | `1` when the caller is below `min_client_version` and the server only warns |

- Clients MUST send `X-Cove-Client`. Servers MUST tolerate it being absent or malformed (old clients, curl) and MUST NOT fail the request because of it, except under a hard minimum (section 7).
- Clients SHOULD read `X-Cove-API-Version`: a server `api_version` higher than the client's means the client may miss features (soft banner); lower means the server may lack features (gate on capabilities).

## 3. Version endpoint

`GET /api/version` is public, never blocked by the minimum-client check, and MUST keep its legacy fields.

```json
{
  "version": "0.9.9",
  "udp_port": 9090,
  "api_version": 2,
  "min_client_version": "0.10.0",
  "capabilities": ["invite_messages", "whisper", "webrtc_sfu"]
}
```

`min_client_version` is `""` when the admin set none. Fields are only ever added.

## 4. Error envelope

Every non-2xx JSON response MUST be:

```json
{ "error": "<human message or i18n key>", "code": "<stable_machine_code>", "details": { } }
```

- `error` is for people; clients MAY show it. It can change between releases. Clients MUST NOT branch on it.
- `code` is for programs; it is stable. Clients branch on it. A client that sees an unknown code MUST fall back to the HTTP status.
- `details` is optional and code-specific (for example `min_client_version`).
- For the user-facing handlers (channels, files, users, relationships, messages) `error` is an i18n key `apiErrors.<name>`, optionally followed by `: detail` (a limit, for example `apiErrors.file_too_large: 10`). Clients translate it from the `apiErrors` locale object and show any other text as-is. Older servers send plain English; the same rule covers them.
- When a handler gives no code, the server derives one from the status (501 maps to `feature_unsupported`, 413 to `payload_too_large`).
- Every layer (handlers, auth, rate limiting, client-version check, WebSocket upgrade) writes the envelope through the same helper (`apistd.WriteError`), always as `application/json`. JSON request bodies are size-capped; an oversize body is a 413 `payload_too_large`, never silently truncated.

Registry (`backend/internal/apistd`):

| code | Typical status | Meaning |
|---|---|---|
| `client_outdated` | 426 | Client is below the enforced minimum. `details.min_client_version`. |
| `server_outdated` | any | Raised by a **client** when the server's `api_version` is below what it needs. |
| `feature_unsupported` | 400/501 | The server lacks a capability the request needs. |
| `unauthorized` | 401 | Missing/invalid session. |
| `forbidden` | 403 | Authenticated but not allowed. |
| `not_found` | 404 | Resource missing (also used to avoid leaking existence). |
| `validation_failed` | 400/422 | Bad input. |
| `rate_limited` | 429 | Slow down. |
| `conflict` | 409 | State conflict (duplicate, stale). |
| `payload_too_large` | 413 | Body or file over a limit. |
| `method_not_allowed` | 405 | Wrong HTTP method. |
| `service_unavailable` | 503 | Temporarily down. |
| `invite_not_allowed` | WebSocket | An `invite` message pointed at a channel the sender may not invite to (see section 8). |
| `sticker_invalid` | WebSocket | A `sticker` message names a pack, sticker or file that does not match, or a disabled pack (see section 8 and `docs/packs-api.md`). |
| `pack_not_found` | 404 | A sticker pack, sticker or custom emoji does not exist or is not visible to the caller. |
| `pack_limit_reached` | 409 | A user's pack quota (packs, stickers per pack, total size) is reached. |
| `emoji_name_taken` | 409 | Another custom emoji already uses the shortcode. |
| `pack_uploads_disabled` | 403 | The admin switched user sticker uploads off. |
| `image_invalid` | 400 | An uploaded sticker or emoji image is not an allowed raster image or is out of bounds. |
| `bots_disabled` | 403 | The admin switched the Bot API off. |
| `bot_limit_reached` | 409 | The account already owns the most bots the admin allows. |
| `bot_install_required` | 400/403 | A bot cannot be added like an ordinary member; it must be installed with scopes (see `docs/bots-api.md`). |
| `bot_contact_required` | 403 | A bot may only message users who used it first. |
| `command_invalid` | 400 | A slash command definition, or an invocation, does not match its definition. |
| `webhook_url_invalid` | 400 | A bot webhook URL is not an acceptable HTTPS address. |
| `interaction_expired` | 404 | A bot answered an interaction with an unknown, expired or used-up token. |
| `pin_unsupported` | 409 | Pinned messages are local to a server, so a chat shared with another server refuses them. |
| `pin_limit_reached` | 409 | The chat already has 50 pinned messages. |
| `scheduled_unsupported` | 409 | A chat shared with another server cannot have scheduled messages. |
| `scheduled_limit_reached` | 409 | The user already has 100 scheduled messages pending. |
| `scheduled_time_invalid` | 400 | The send time is not between 1 minute and 365 days from now. |
| `scheduled_busy` | 409 | The server is sending the scheduled message right now. |
| `draft_limit_reached` | 409 | The user already has 200 chats with a saved draft. |
| `scheduled_dropped` | 409 | The scheduled message can no longer be sent and was removed; `details.reason` says why. |
| `internal` | 5xx | Server fault; details are logged, never returned. |

New codes are additive. Never reuse or repurpose a code.

## 5. Additive-change rules (forward compatibility)

- New JSON fields, new endpoints, new WebSocket events and new message types are **non-breaking**.
- Clients MUST ignore unknown JSON fields, and tolerate missing optional fields and unknown enum values.
- Clients MUST ignore unknown WebSocket event types (no crash, no disconnect).
- Message types so far: `text`, `file`, `voice`, `video`, `invite` and `sticker` (body `{pack_id, sticker_id, file_id}`, validated by the server, never edited; see `docs/packs-api.md`) and `bot` (an encrypted JSON body `{v, text, buttons}` that only a bot can send and only that bot can edit; see `docs/bots-api.md`). Custom emoji are not a type: they travel as `:name:` in ordinary text.
- **Link previews** are an additive, optional `preview` field (base64) on `text` messages, in the WebSocket `message` payload a client sends and in every Message object the server returns. It is opaque to the server (stored and returned untouched, at most 16 KiB, dropped on federated channels and never accepted on other types or edits): `nonce(12 bytes) || AES-256-GCM(channel key, nonce, UTF-8 JSON)` with JSON `{v:1, url, site?, title?, desc? (<=300 chars), img?: {file_id, nonce, mime, w?, h?}}`. `img` points at a JPEG (<= 320 px, <= 100 KB) encrypted with the channel key and uploaded through `POST /api/files` with `channel_id`. The sender's client builds it (on the device, or through the optional `POST /api/link-preview`, off by default and advertised as `link_preview` in `GET /api/server-info`); receivers decrypt it and never fetch the URL. A client shows the card only while the text's first link equals `url`; an unknown `v` or any decrypt/parse failure means no card. Old clients ignore the field.
- **GIF search** is optional and off by default (`[gifs]` in config.toml). `GET /api/server-info` carries `gifs: {provider, attribution}` only while it is on; clients hide the GIF button otherwise. `GET /api/gifs/trending`, `GET /api/gifs/search?q=`, both with `pos` (cursor from `next`) and `limit`, list `{id, title, width, height}` items; `GET /api/gifs/{id}/media?kind=preview|full` returns the bytes. The server proxies everything: clients never contact the provider and never see provider URLs. A GIF is sent as an ordinary encrypted `file` message (the downloaded `image/gif` uploaded through `POST /api/files`) whose encrypted metadata carries the extra field `"gif": true`; clients that do not know the field show an ordinary image. Rendering: autoplaying, looping, muted; paused behind a tap when the user prefers reduced motion.
- **Push notifications** (off by default) are an additive part of `GET /api/server-info`: a `push` object `{vapid_public_key, unified_push}` that is present only when the admin turned push on. Clients register with `POST /api/push/subscriptions` (`{provider: "webpush"|"unifiedpush", endpoint, keys?: {p256dh, auth}, notify_all_in_muted?}`, one per session, replacing the previous one), read it with `GET` and remove it with `DELETE` on the same path; all three answer 404 `apiErrors.push_disabled` while push is off. The server wakes only offline members, at most once per user and chat per 10 s, with an encrypted (RFC 8291) body `{type: "message", channel_id, message_id?, unread}` that never carries message text, sender or chat names; the device fetches and decrypts the message itself. Endpoints must be `https` and public (checked when the connection is made), or the request fails with 400 `apiErrors.push_invalid_endpoint`. A subscription is deleted when its session ends or the push service answers 404/410.
- Clients MUST render an unknown message type as a placeholder card ("This message needs a newer version of Cove") instead of failing; the message keeps its place in the timeline.
- Servers MUST accept requests with missing optional fields and ignore unknown ones, and MUST ignore unknown WebSocket event types from clients (logged at Debug; the connection stays open).
- A change that cannot satisfy these rules is breaking: bump `api_version` and follow the deprecation policy (section 10).

## 6. Capabilities

The server advertises `capabilities: string[]` in `/api/version` and in the WebSocket `hello` event. Clients gate UI on `capabilities.includes("x")`, never on version comparisons. A client MUST treat a missing `capabilities` field (old server) as "none of the optional features", and unknown capability names as irrelevant.

Current names: `invite_messages` (invite cards in chat), `whisper` (E2EE whisper chats), `webrtc_sfu` (WebRTC group calls and screen share), `raw_udp_voice` (UDP calls, air-gapped mode), `raw_udp_media` (air-gapped calls use the encrypted UDP media protocol of `docs/udp-media.md`: audio, video and screen share, native clients only; web clients must disable call buttons). In `raw_udp` mode the server reports `raw_udp_voice` and `raw_udp_media` and not `webrtc_sfu`. `emoji_packs` (emoji styles at `/api/emoji/styles`), `custom_emoji` (`:name:` shortcodes, `/api/emoji/custom`), `stickers` (sticker packs and the `sticker` message type) and `animated_emoji` (the big single-emoji table at `/api/emoji/animated`) are described in `docs/packs-api.md`. `bots` means the Bot API exists (bot accounts, slash commands, interactive messages, the bot gateway); see `docs/bots-api.md`.

## 7. Minimum client version

Server config (`[server]`): `min_client_version` (empty = no minimum) and `enforce_min_client = false` (default). At the release that ships API version 2, the owner SHOULD set `min_client_version = "0.10.0"` (see `backend/config.toml.example`), so clients that predate the paged envelope are told to update. Enforcement stays off by default.

- **Soft** (`enforce_min_client = false`): the server never rejects. It advertises `min_client_version`; a known client below it gets `X-Cove-Client-Outdated: 1`. Clients show a dismissible banner ("Your Cove is out of date, some features are unavailable") and stay usable.
- **Hard** (`enforce_min_client = true`): requests from a client below the minimum, or with no `X-Cove-Client` at all, get **HTTP 426** with `code: "client_outdated"` and `details.min_client_version`. Clients show a blocking screen that explains the problem and offers Reload (web) or an update link (desktop, Android).
- Never blocked, even when hard: `GET /api/version`, `GET /api/server-info`, anything outside `/api/` (static files), CORS preflights, and the WebSocket upgrade (its `hello` event carries the same data). The upgrade still carries `X-Cove-API-Version` / `X-Cove-Server-Version` and counts against the same per-IP rate limit as the REST API. `/api/login` and the other routes do return 426, so the login screen can show the explanation.

## 8. WebSocket handshake

The first frame on every connection is `hello`: `{ "type": "hello", "payload": { "version", "api_version", "min_client_version", "capabilities" } }`, the same block as `/api/version`. Clients MAY use it instead of an extra request. Clients that predate it ignore it (section 5).

Per-user chat organisation (mute, pin, archive) is private to the account and synced across its devices. `GET /api/channels` items carry `muted_until` (RFC 3339 or null; `9999-12-31T23:59:59Z` = always), `pinned`, `pin_order` (1 = top, 0 = unpinned) and `archived`. `PATCH /api/channels/{id}/me` changes any subset of them (at most 10 pinned chats, else 409; archiving unpins; a mute must end in the future), and `PUT /api/channels/pins/order` with `{ "channel_ids": [...] }` reorders the pinned chats. Every change, and a new message bringing an archived, unmuted chat back, sends `{ "type": "channel_prefs", "payload": { "channel_id", "muted_until", "pinned", "pin_order", "archived" } }` to all of that user's sockets. They are never sent to another server, so mirrored (federated) channels carry them too.

Reactions are metadata kept next to a message (never inside its encrypted body). A reaction is an emoji key (a unicode emoji, or a custom emoji written `:name:`) held by a set of users. Clients send `{ "type": "reaction_add" | "reaction_remove", "payload": { "channel_id", "message_id", "emoji" } }`; only active members of the channel may, the message must exist in that channel, and nothing happens in a direct chat with the system account or with someone who blocked you. Limits, checked by the server: at most **20** different emoji per message and at most **3** different emoji per user per message. A change that really happened is sent to every member of the channel on every node, the reactor included, as `{ "type": "reaction_update", "payload": { "channel_id", "message_id", "emoji", "user_id", "added", "count" } }` (`count` = reactors with that emoji after the change; 0 means the emoji is gone). Repeating an add or removing a reaction you do not have changes nothing and sends nothing, so clients do not update optimistically and wait for the event. A refused request is answered to the requester alone with `{ "type": "reaction_error", "payload": { "channel_id", "message_id", "emoji", "code" } }`, code one of `invalid_emoji`, `not_found`, `forbidden`, `reaction_limit`, `reaction_user_limit`, `reaction_unsupported`. `GET /api/channels/{id}/messages` adds `reactions` to each message that has any: `[{ "emoji", "count", "me", "user_ids" }]` in the order the emoji were first used, `me` for the reading user and `user_ids` the first 10 reactors (`count` is always complete). An edit (`message_update`) does not carry `reactions`; clients keep what they have. Deleting a message deletes its reactions. **Federation:** reactions are local to a server for now and are not relayed to other servers, so a federated (shared) channel refuses them with `reaction_unsupported` instead of letting the two servers disagree.


Polls are messages of type `poll`. The question and the options are message content: the client encrypts the JSON body `{ "q": "question", "o": ["option 1", "option 2"] }` with the channel key like a text message, so the server never reads them. Next to the ciphertext the sender attaches plaintext settings the server validates votes against: `"poll": { "options": 2-10, "multiple": bool, "anonymous": bool, "closes_at": "RFC 3339, optional, in the future and within a year" }` (`options` is the number of options in the body). A bad setting is refused with a `message_error` event, code `poll_invalid`; a poll in a federated (shared) channel with `poll_unsupported`. Polls cannot be edited. The server stores votes as metadata keyed by option **index** (`{ option_index -> user ids }`), never by option text. Clients send `{ "type": "poll_vote", "payload": { "channel_id", "message_id", "option_indexes": [0, 2] } }`: the user's whole new selection, replacing the previous one (an empty list retracts the vote; a single-choice poll accepts at most one index; indexes must exist and be distinct). The creator of the poll, or a channel admin or owner, closes it early with `{ "type": "poll_close", "payload": { "channel_id", "message_id" } }`. A closed poll (early, or past `closes_at`) refuses every vote including a retraction. Only active members may vote or close, and nothing happens in a direct chat with the system account or with someone who blocked you; Saved Messages work. A change that really happened is sent to every member of the channel on every node as `{ "type": "poll_update", "payload": { "channel_id", "message_id", "counts": [..], "total_voters", "closed" } }`; for a **non-anonymous** poll it also carries `voter_id` and `voter_options` (that voter's new selection, empty when retracted) so clients can keep a "who voted for what" list. The voter's own connections (on every node) additionally get `{ "type": "poll_me", "payload": { "channel_id", "message_id", "my_votes": [..] } }`; a viewer's own votes are never broadcast, and `poll_me` is also sent when a vote changed nothing. A refused request is answered to the requester alone with `{ "type": "poll_error", "payload": { "channel_id", "message_id", "code" } }`, code one of `poll_invalid`, `not_found`, `forbidden`, `poll_closed`, `poll_unsupported`. `GET /api/channels/{id}/messages` (and the pins list) adds `poll` (the settings) and `poll_state` to each poll message: `{ "counts", "total_voters", "closed", "my_votes", "voters" }`, where `voters` (per option, the first 100 user ids) is present only for a non-anonymous poll. Deleting a poll message deletes its votes. **Anonymity:** in an anonymous poll no API response or event ever contains voter ids, for anybody, the creator included; clients only get counts and their own votes. The server still stores who voted for what (it needs that to stop double voting and to move or retract a vote), so the **server operator can read the votes in the database**; anonymity is toward users, not toward the operator.

**Pinned messages.** Pins are metadata of a chat kept next to its messages (never inside an encrypted body): message ids with `pinned_by` and `pinned_at`. They are changed over REST, not the WebSocket: `POST /api/channels/{id}/pins/{messageId}` pins and `DELETE` unpins (both idempotent: the answer is `{ "status", "changed", "pinned_by", "pinned_at" }`). Who may: in a direct message and in Saved Messages everyone in the chat; in a group channel admins and the owner (role >= 10), and plain members only when the channel's `members_can_pin` setting is on (admins switch it with `PATCH /api/channels/{id}` and `{ "members_can_pin": true }`; default off; it is on `ChannelResponse` together with `can_pin`, what the caller may do). Anyone else gets 403 `forbidden`. A chat holds at most **50** pins: the 51st is refused with 409 `pin_limit_reached`. A chat shared with another server refuses with 409 `pin_unsupported` (pins are not relayed; clients hide the action there). `GET /api/channels/{id}/pins` returns `{ "items": [{ "message_id", "pinned_by", "pinned_at", "message" }] }`, newest pinned first, with the message as in history (body still encrypted); pins of messages the caller cleared from their own history are left out. A change that really happened is sent to every member on every node as `{ "type": "pins_update", "payload": { "channel_id", "message_id", "pinned", "pinned_by", "pinned_at", "actor_id" } }` (`actor_id` is who acted; for an unpin `pinned_by` is who had pinned it). Repeating a pin or unpin sends nothing. Deleting a message removes its pin (clients drop it on `message_delete`); clearing your own history does not unpin for others. The group setting change reaches clients in `channel_update` (`members_can_pin`). The "X pinned a message" line in a chat is **not** a stored message: clients draw it themselves from the pin list (`pinned_by`, `pinned_at`), so it disappears when the message is unpinned.

**Synced drafts.** The text a user typed in a chat but has not sent is saved per user and chat and follows them across their devices. The client encrypts it with the channel key like a message (the server only holds ciphertext and never reads it). `PUT /api/channels/{id}/draft` with `{ ciphertext, nonce, reply_to_id?, updated_at }` (ciphertext at most 1 MiB, nonce at most 64 bytes, else 400; `updated_at` is RFC 3339 from the client and a time more than a minute ahead of the server is cut back to now) keeps one draft per chat, last writer wins on `updated_at`: the answer is `{ applied, item }`, and when the stored draft is newer `applied` is false and `item` is the stored one. At most 200 chats can have a draft (409 `draft_limit_reached`). `DELETE /api/channels/{id}/draft` removes it (204, also when there is none) and `GET /api/me/drafts` lists the caller's drafts as `{ "items": [...] }`; only the owner ever sees them, and they are kept in chats shared with another server too, since they never leave this server. Every change is sent to the owner's own connections, on every node, and to nobody else, as `{ "type": "draft_update", "payload": { "action": "put" | "delete", "channel_id", "item"? } }` (`item` is the stored draft on put; the connection that wrote it gets it too, so compare `updated_at`). Sending a message in the chat from a connection removes the draft and announces `delete`; a scheduled message the server sends later does not. Leaving, being removed from or deleting a chat, and deleting the account, remove the drafts concerned.

**Scheduled messages.** A user can have the server send a text message later, as if typed then. The client encrypts the body with the channel key when it schedules it (the same fields as a `message` event: `ciphertext`, `nonce`, `compression`, `reply_to_id`, `mentions`, `mention_everyone`, `mention_here`, `preview`), so the server only ever holds ciphertext. `POST /api/channels/{id}/scheduled` with those fields, `"type": "text"` (the only type that can be scheduled) and `"send_at"` (RFC 3339, from 1 minute to 365 days ahead, else 400 `scheduled_time_invalid`) answers 201 with the item `{ id, channel_id, type, ciphertext, nonce, compression, reply_to_id, mentions, mention_everyone, mention_here, preview, send_at, created_at, updated_at }`. At most 100 messages are pending per user (409 `scheduled_limit_reached`); a chat shared with another server refuses with 409 `scheduled_unsupported`. `GET /api/channels/{id}/scheduled` and `GET /api/me/scheduled` list the caller's pending items soonest first (`{ "items": [...] }`); only the author ever sees or changes them. `PATCH /api/me/scheduled/{sid}` changes `send_at` and/or the text (`ciphertext` and `nonce` together, with the mention fields and `preview` that replace the old ones), `DELETE /api/me/scheduled/{sid}` cancels, and `POST /api/me/scheduled/{sid}/send` sends it now (`{ "status", "message_id" }`). A message already being sent answers 409 `scheduled_busy`; one that is gone or already sent, 404. At `send_at` the server stores the message through the same path as one typed at that moment (`sent_at` is the send time; mentions, unread counts, push, bots and the preview blob behave as usual); it is sent exactly once, also in a cluster (one node runs the sender and each message is claimed in a single database transaction with its id fixed at the claim, so a crash between storing and cleaning up cannot post it twice), and what came due while the server was down is sent when it starts. If the author is no longer an active member, the chat is gone or now shared with another server, the author may no longer write there, or the channel key changed since the message was encrypted, the message is **dropped** instead: the author's devices get `scheduled_update` with `action` `dropped` and a `reason` (`not_member`, `channel_deleted`, `key_changed`, `federated`, `not_allowed`, `failed`), and the Cove account leaves a note in their Cove chat (it names the chat and time, never the text, which the server cannot read). Every change is sent to the author's devices as `{ "type": "scheduled_update", "payload": { "action": "created" | "updated" | "deleted" | "sent" | "dropped", "id", "channel_id", "item"?, "message_id"?, "reason"? } }` (`item` on created and updated, `message_id` on sent). Deleting the account removes its pending messages.

Mentions are metadata next to the encrypted body: the server cannot read the text, but the author's client tells it who the message mentions, so it can notify them. A `message` and a `message_edit` event may carry `mentions` (member user ids, at most **50**), `mention_everyone` and `mention_here`. The server validates them and never rejects the message for them: ids that are not active members of the channel, the sender's own id and duplicates are dropped, and `mention_everyone` / `mention_here` are cleared unless the sender may use them (anyone in a chat of at most **10** members, direct messages included; only admins and the owner in a bigger chat). Only `text` and `file` messages keep mentions. The validated `mentions`, `mention_everyone` and `mention_here` (omitted when empty) come back in `message` / `message_update` events and in `GET /api/channels/{id}/messages`. Who is mentioned is therefore visible to the server, like the sender and the recipients; the text is not. Each member on `mentions`, every member for `mention_everyone`, and every member who is online when the message arrives for `mention_here` (the sender never) gets one added to the `unread_mentions` counter on their membership. `GET /api/channels` items carry `unread_mentions` (omitted when 0, also in a muted chat), and every change of the counter, up as well as down, sends that user's sockets a `channel_prefs` event whose payload now includes `unread_mentions`. The counter goes back to 0 with a `read_receipt` for the channel (or when the chat is cleared). An edit replaces the message's mention metadata but never raises the counter or notifies again, so an edit that adds a mention is silent. `GET /api/channels/{id}/mentions?limit=N` (1 to 50) returns `{ "items": [message ids] }`, the newest N messages of the channel that mention the caller (also through `@everyone` / `@here`, never their own), newest first, searching the channel's latest 5000 messages: asking for as many as `unread_mentions` yields the unread ones, which a client can jump to. Notification policy is up to the client: a mention by name should notify even in a muted chat, `@everyone` / `@here` respect the mute unless the user opted in. **Federation:** mentions are local to a server for now. The federation envelope does not carry them, so a message relayed to another server arrives without mentions, and a message received from another server mentions nobody; local members of a shared channel still get mentions written by local senders.

When the server refuses a chat message it tells the sender with `{ "type": "message_error", "payload": { "channel_id", "code", "error" } }` (additive; older clients ignore it). `invite` messages are validated: the body must hold a `code` that resolves to a group channel in which the sender is an active member, and an invite link (as opposed to a public channel's id) can only be shared by an admin or the owner. A malformed or unknown invite is `validation_failed`, a channel the sender may not invite to is `invite_not_allowed`, and nothing is stored in either case.

Saved Messages is each user's private chat with themselves: a real channel whose `kind` is `"saved"` (the field is absent on ordinary channels and DMs). `POST /api/me/saved` gets or creates it and returns the usual channel object with **201** when that call created it and **200** otherwise; it is idempotent and safe to call from several devices at once (its id is derived from the user id). It has its own channel key, exactly one member (the owner), an empty `name` (clients show the localized title "Saved Messages" and a bookmark avatar), no `invite_link`, and is pinned (`pin_order` 1) on creation unless the user already has 10 pinned chats; the user can unpin it. It appears in `GET /api/channels` like any chat, and messages are saved into it with the ordinary message endpoints: "Save" on a message is a client-side forward (re-encrypted with the saved chat's key, files re-uploaded) plus a first line `↪ Saved from <#channel or user> · YYYY-MM-DD`. The server refuses with **403** `apiErrors.saved_channel_restricted` to rename it or change its avatar, description or privacy, add members, regenerate an invite, leave it, change roles, or delete it (history is cleared with `POST /api/channels/{id}/clear`); `/api/join/{link}` answers 404 for it, it is never listed by explore, never shared with another server, and no bot can be installed in it.

Typing indicators are ephemeral. A client sends `typing` (`{channel_id}`) while the user types, at most once every 3 s, and `typing_stop` when the composer is cleared, sent or left. The server checks that the sender is an active member, then sends `typing` / `typing_stop` (`{channel_id, user_id}`) to the other members' sockets on every node, never to the sender's own sockets and never to a member who blocked the sender. Nothing is stored or replayed, a `typing` from the same user in the same channel within 2 s of the last relayed one is dropped, and a `typing_stop` is only relayed after a relayed `typing`. Clients expire an entry 6 s after the last event. The account setting `send_typing_indicators` (default true, `PATCH /api/users/me`) switches a user's own indicators off; the server then relays none of theirs. Typing is not relayed to other servers in federated channels.

**Seen receipts and the new-messages marker.** In a direct message or a group of up to 20 active members on this server (Saved Messages, larger groups and chats shared with other servers have none), a `read_receipt` that moves a member's `last_read_at` makes the server send `read_update` (`{channel_id, user_id, last_read_at}`) to the other members' sockets on every node. The sender's own sockets, members with a block against the reader in either direction and members who turned read receipts off get nothing. The event is ephemeral and coalesced: at most one per user per channel every 2 s, the latest read wins (a burst gives the first at once and one more when the interval ends). On load, `GET /api/channels/{id}/members` adds `last_read_at` to each other member in such a chat (left out for the caller, for members who turned read receipts off or have a block with the caller in either direction, and for everyone when the caller turned them off); a message is *seen* by a member once their `last_read_at` is at or after its `sent_at`. The account setting `send_read_receipts` (default true, in `/api/me` and `PATCH /api/users/me`) is two-way, like WhatsApp: off means the server shares none of your reads and shows you none of anyone else's. `GET /api/channels` and the other channel responses carry the caller's own `last_read_at`, the read marker clients freeze when a chat is opened to place the "N new messages" divider above the first unread message. Receipts are local to this server and are not sent to other servers in federated channels.

## 9. Pagination

Every list that can grow without bound returns the paged envelope `{ "items": [...], "next_cursor": "<opaque>" }`; `next_cursor` is absent or empty on the last page.

- Query: `limit` (default **50**, max **100**) and `cursor` (the previous page's `next_cursor`). A `limit` that is not an integer in 1..100, or a `cursor` the server did not issue (garbage, tampered, or taken from another endpoint), is rejected with **400** `validation_failed`.
- Clients treat the cursor as opaque, never build or parse one, and stop when `next_cursor` is empty. A cursor is only valid for the endpoint and the caller that got it.
- Ordering is part of each endpoint's contract and is documented in Swagger. Messages are **newest first**: the first page is the latest messages and `next_cursor` leads to older ones.
- Paged endpoints (api 2): `GET /api/channels/{id}/messages`, `GET /api/channels`, `GET /api/channels/explore`, `GET /api/channels/{id}/members`, `GET /api/users` (still at most 50 results in total), `GET /api/relationships`, `GET /api/relationships/incoming`, `GET /api/admin/invites`, `GET /api/admin/audit`.
- Left as bare arrays because they are bounded by design: `GET /api/sessions` (the caller's own devices) and `GET /api/admin/admins` (server admins).

## 10. Deprecation policy

A field, endpoint, event or code is first marked **deprecated** (Swagger `@Deprecated`, release notes, and this document) and keeps working for **at least 3 minor releases** before removal. Removal is a breaking change: bump `api_version` and, if old clients would break, raise `min_client_version` in the same release notes.

## 11. Checklist: adding an endpoint, event or message type

1. Additive only? New fields optional, new events/types ignorable by old clients. If not, it is breaking (section 10).
2. Pick or add a registry code for each realistic failure; use `writeError` / `writeErrorCode`.
3. Swagger block with `**Access:**` line; run `make swagger`.
4. New optional feature? Add a capability name in `apistd`, advertise it, and gate the UI on it.
5. New message type? Make sure web and Android render the placeholder for it on older builds (they do by default; add a real renderer for the new build).
6. New WebSocket event? Old clients ignore it; do not rely on it for correctness.
7. Backend test in `backend/tests/`; client tests for any parsing logic.
8. Only bump `api_version` for a breaking change, and update this document.
9. **A new list endpoint MUST use the paged envelope** (section 9) unless it is bounded by construction (own devices, admins) and says so in its Swagger block: `{items, next_cursor}`, `limit` 1..100 default 50, opaque `cursor`, 400 `validation_failed` for a bad `limit`/`cursor`, a named response type in `types.go`, and the `limit`/`cursor` `@Param` lines. Use `pageParams`/`writePage` (`backend/internal/api/paging.go`) and `apistd.Paginate`. Never return a bare array for something users can grow.

## 12. Version history

### api_version 2 (breaking, app 0.10.0)

- Every unbounded list moved from a bare array (or an ad-hoc wrapper) to the paged envelope of section 9: messages, my channels, explore, channel members, user search, relationships, incoming requests, admin invites (was `{ "invites": [...] }`) and admin audit (was `{ "entries": [...] }`, silently cut at 200, now fully pageable).
- `GET /api/channels/{id}/messages`: `limit` is 1..100 (default 50, was 1..500 default 250) and the `before` parameter is replaced by the opaque `cursor`; the response carries `next_cursor` for the next older page.
- `DELETE /api/users/me` requires the caller's current password in the body (`{ "password": "..." }`): 400 without it, 403 `forbidden` when wrong, 429 after repeated failures.

**Migration.** There are no compatibility shims: an api 1 client reading these endpoints will misparse them. Clients read `items`, follow `next_cursor`, send the password when deleting an account, and send `(api 2)` in `X-Cove-Client`. Servers should set `min_client_version = "0.10.0"` when releasing it.
