---
title: API standard
description: The rules every Cove client and server follow so old clients keep working when the server grows, and the reverse.
---

This page is for people who build integrations or their own Cove client. It describes the contract between clients (web, desktop, Android) and the server. The key words MUST, SHOULD and MAY are meant as in RFC 2119. The per-endpoint list is in the [REST API reference](/docs/api/rest/).

The goal: an old client never crashes or loses all access when the server gains features, and a new client degrades gracefully against an old server.

## Versions

- `api_version` is one **integer** that describes the wire contract. It is raised **only on a breaking change** (removing or re-typing a field, changing what a value means, removing an endpoint or event). Additive changes never raise it. The current value is `2` (see [Version history](#version-history)).
- The app version is separate semver (for example `0.9.9`). It identifies a build. Do not use it to decide whether a feature exists; use [capabilities](#capabilities).

## Headers

| Header | Direction | Value |
|---|---|---|
| `X-Cove-Client` | client to server, every request | `<platform>/<semver> (api <n>)`, for example `web/0.10.0 (api 2)`. Platforms: `web`, `desktop`, `android` |
| `X-Cove-API-Version` | server to client, every response (errors and 404 included) | integer |
| `X-Cove-Server-Version` | server to client, every response | server semver |
| `X-Cove-Client-Outdated` | server to client | `1` when the caller is below `min_client_version` and the server only warns |

- Clients MUST send `X-Cove-Client`. The server tolerates it being absent or malformed (old clients, `curl`) and does not fail the request because of it, except under a [hard minimum](#minimum-client-version).
- A server `api_version` higher than the client's means the client may miss features (show a soft banner). Lower means the server may lack features (gate on capabilities).

## Version endpoint

`GET /api/version` is public, is never blocked by the minimum-client check, and keeps its original fields.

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

## Error envelope

Every non-2xx JSON response has this shape:

```json
{ "error": "<human message>", "code": "<stable_machine_code>", "details": {} }
```

- `error` is for people and can change between releases. Clients MAY show it and MUST NOT branch on it.
- For the user-facing handlers `error` is an i18n key `apiErrors.<name>`, optionally followed by `: detail` (for example `apiErrors.file_too_large: 10`). Clients translate it and show any other text as-is.
- `code` is for programs and is stable. A client that sees a code it does not know falls back to the HTTP status.
- `details` is optional and specific to the code (for example `min_client_version`).
- When a handler gives no specific code, the server derives one from the status.

| code | Typical status | Meaning |
|---|---|---|
| `client_outdated` | 426 | The client is below the enforced minimum. `details.min_client_version` is set |
| `server_outdated` | any | Raised by a **client** when the server's `api_version` is below what it needs |
| `feature_unsupported` | 400, 501 | The server lacks a capability the request needs |
| `unauthorized` | 401 | Missing or invalid session |
| `forbidden` | 403 | Signed in but not allowed |
| `not_found` | 404 | Resource missing (also used so existence is not leaked) |
| `validation_failed` | 400, 422 | Bad input |
| `rate_limited` | 429 | Slow down |
| `conflict` | 409 | State conflict (duplicate, stale) |
| `payload_too_large` | 413 | Body or file over a limit |
| `method_not_allowed` | 405 | Wrong HTTP method |
| `service_unavailable` | 503 | Temporarily down |
| `invite_not_allowed` | WebSocket | An `invite` message pointed at a channel the sender may not invite to |
| `sticker_invalid` | WebSocket | A `sticker` message names a pack, sticker or file that does not match, or a disabled pack |
| `pack_not_found` | 404 | A sticker pack, sticker or custom emoji does not exist or is not visible to the caller |
| `pack_limit_reached` | 409 | A user's pack quota (packs, stickers per pack, total size) is reached |
| `emoji_name_taken` | 409 | Another custom emoji already uses the shortcode |
| `pack_uploads_disabled` | 403 | The admin switched user sticker uploads off |
| `image_invalid` | 400 | An uploaded sticker or emoji image is not an allowed raster image or is out of bounds |
| `bots_disabled` | 403 | The admin switched the Bot API off |
| `bot_limit_reached` | 409 | The account already owns the most bots the admin allows |
| `sub_bot_limit` | 409 | The bot already has the most sub-bots the admin allows, or sub-bot creation is switched off |
| `sub_bot_nesting` | 403 | A sub-bot tried to create a bot; sub-bots are one level only |
| `bot_install_required` | 400/403 | A bot cannot be added like an ordinary member; it must be installed with scopes ([Bots](/docs/api/bots/)) |
| `bot_contact_required` | 403 | A bot may only message users who used it first |
| `command_invalid` | 400 | A slash command definition, or an invocation, does not match its definition |
| `webhook_url_invalid` | 400 | A bot webhook URL is not an acceptable HTTPS address |
| `interaction_expired` | 404 | A bot answered an interaction with an unknown, expired or used-up token |
| `pin_unsupported` | 409 | Pinned messages are local to a server, so a chat shared with another server refuses them |
| `pin_limit_reached` | 409 | The chat already has 50 pinned messages |
| `scheduled_unsupported` | 409 | A chat shared with another server cannot have scheduled messages. |
| `scheduled_limit_reached` | 409 | The user already has 100 scheduled messages pending. |
| `scheduled_time_invalid` | 400 | The send time is not between 1 minute and 365 days from now. |
| `scheduled_busy` | 409 | The server is sending the scheduled message right now. |
| `draft_limit_reached` | 409 | The user already has 200 chats with a saved draft. |
| `scheduled_dropped` | 409 | The scheduled message can no longer be sent and was removed; `details.reason` says why. |
| `report_duplicate` | 409 | The caller already has an open report about that message (or that person in that chat). |
| `report_rate_limited` | 429 | More than 20 reports in an hour from this user. |
| `report_closed` | 409 | The report was already handled by someone else. |
| `slow_mode` | 429 | The chat is in slow mode and the member must wait. Sent on the WebSocket `message_error` event, with `retry_after_ms` saying how long. |
| `internal` | 5xx | Server fault. Details are logged, never returned |

New codes are additive. A code is never reused for another meaning.

## Additive changes and forward compatibility

- New JSON fields, endpoints, WebSocket events and message types are **non-breaking**.
- Clients MUST ignore unknown JSON fields and tolerate missing optional fields and unknown enum values.
- Clients MUST ignore unknown WebSocket event types (no crash, no disconnect).
- Message types so far are `text`, `file`, `voice`, `video`, `invite`, `sticker` ([details](/docs/api/packs/#the-sticker-message)) and `bot` (buttons from a bot, [details](/docs/api/bots/#7-messages-and-buttons)). Custom emoji are not a type: they travel as `:name:` in ordinary text.
- **Link previews** are an additive, optional `preview` field (base64) on `text` messages, in the WebSocket `message` payload a client sends and in every Message object the server returns. It is opaque to the server (stored and returned untouched, at most 16 KiB, never accepted on other types or edits): `nonce(12 bytes) || AES-256-GCM(channel key, nonce, UTF-8 JSON)` with JSON `{v:1, url, site?, title?, desc? (<=300 chars), img?: {file_id, nonce, mime, w?, h?}}`. `img` points at a JPEG (<= 320 px, <= 100 KB) encrypted with the channel key and uploaded through `POST /api/files` with `channel_id`. The sender's client builds it (on the device, or through the optional `POST /api/link-preview`, off by default and advertised as `link_preview` in `GET /api/server-info`); receivers decrypt it and never fetch the URL. A client shows the card only while the text's first link equals `url`; an unknown `v` or any decrypt/parse failure means no card. Old clients ignore the field. See [Link previews](/docs/security/link-previews/).
- **Push notifications** (off by default) are an additive part of `GET /api/server-info`: a `push` object `{vapid_public_key, unified_push}` that is present only when the admin turned push on. Clients register with `POST /api/push/subscriptions` (`{provider: "webpush"|"unifiedpush", endpoint, keys?: {p256dh, auth}, notify_all_in_muted?}`, one per session, replacing the previous one), read it with `GET` and remove it with `DELETE` on the same path; all three answer 404 `apiErrors.push_disabled` while push is off. The server wakes only offline members, at most once per user and chat per 10 s, with an encrypted (RFC 8291) body `{type: "message", channel_id, message_id?, unread}` that never carries message text, sender or chat names; the device fetches and decrypts the message itself. Endpoints must be `https` and public (checked when the connection is made), or the request fails with 400 `apiErrors.push_invalid_endpoint`. A subscription is deleted when its session ends or the push service answers 404/410.
- Clients MUST show an unknown message type as a placeholder ("This message needs a newer version of Cove") and keep it in the timeline.
- The server accepts requests with missing optional fields, ignores unknown ones, and ignores unknown WebSocket event types from clients without closing the connection.
- A change that cannot follow these rules is breaking: raise `api_version` and follow the [deprecation policy](#deprecation-policy).

## Capabilities

The server lists the optional features it supports as `capabilities: string[]`, in `/api/version` and in the WebSocket `hello` event. Gate UI on `capabilities.includes("x")`, never on version comparisons. Treat a missing `capabilities` field (an old server) as "no optional features", and ignore names you do not know.

| Capability | Meaning |
|---|---|
| `invite_messages` | Invite cards in chat |
| `whisper` | End-to-end encrypted [Whisper](/docs/security/whisper/) chats |
| `webrtc_sfu` | WebRTC group calls and screen sharing (the default voice mode) |
| `raw_udp_voice` | UDP calls (the air-gapped voice mode, reported instead of `webrtc_sfu`) |
| `emoji_packs` | Emoji styles served by the server ([Emoji and stickers](/docs/api/packs/)) |
| `custom_emoji` | Custom emoji sent as `:name:` in ordinary text |
| `stickers` | Sticker packs and the `sticker` message type |
| `animated_emoji` | The table behind big animated single-emoji messages |
| `bots` | The Bot API: bot accounts, slash commands, interactive messages, the bot gateway ([Bots](/docs/api/bots/)) |
| `raw_udp_media` | Air-gapped calls use the encrypted UDP media protocol (audio, video, screen share) that only native clients speak; web clients disable call buttons |

## Minimum client version

Two keys in the `[server]` section of `config.toml` control it:

```toml
[server]
min_client_version = "0.9.0"
enforce_min_client = false   # default
```

- **Soft** (`enforce_min_client = false`): the server never rejects. It advertises `min_client_version`, and a known client below it gets `X-Cove-Client-Outdated: 1`. Clients show a dismissible banner and stay usable.
- **Hard** (`enforce_min_client = true`): a request from a client below the minimum, or with no `X-Cove-Client` header at all, gets **HTTP 426** with `code: "client_outdated"` and `details.min_client_version`. Clients show a blocking screen that explains the problem.
- Never blocked, even when hard: `GET /api/version`, `GET /api/server-info`, anything outside `/api/` (static files), CORS preflights and the WebSocket upgrade. Other API routes, including `/api/login`, do return 426, so the sign-in screen can explain what is wrong.

An empty `min_client_version` disables the check.

## WebSocket handshake

The first frame on every WebSocket connection is a `hello` event:

```json
{ "type": "hello", "payload": { "version": "0.9.9", "api_version": 2, "min_client_version": "0.10.0", "capabilities": ["invite_messages", "whisper", "webrtc_sfu"] } }
```

It carries the same block as `/api/version`, so a client can skip the extra request. Clients that predate it ignore it, as the rules above require.

Reactions are metadata kept next to a message (never inside its encrypted body). A reaction is an emoji key (a unicode emoji, or a custom emoji written `:name:`) held by a set of users. Clients send `{ "type": "reaction_add" | "reaction_remove", "payload": { "channel_id", "message_id", "emoji" } }`; only active members of the channel may, the message must exist in that channel, and nothing happens in a direct chat with the system account or with someone who blocked you. Limits, checked by the server: at most **20** different emoji per message and at most **3** different emoji per user per message. A change that really happened is sent to every member of the channel on every node, the reactor included, as `{ "type": "reaction_update", "payload": { "channel_id", "message_id", "emoji", "user_id", "added", "count" } }` (`count` = reactors with that emoji after the change; 0 means the emoji is gone). Repeating an add or removing a reaction you do not have changes nothing and sends nothing, so clients do not update optimistically and wait for the event. A refused request is answered to the requester alone with `{ "type": "reaction_error", "payload": { "channel_id", "message_id", "emoji", "code" } }`, code one of `invalid_emoji`, `not_found`, `forbidden`, `reaction_limit`, `reaction_user_limit`, `reaction_unsupported`. `GET /api/channels/{id}/messages` adds `reactions` to each message that has any: `[{ "emoji", "count", "me", "user_ids" }]` in the order the emoji were first used, `me` for the reading user and `user_ids` the first 10 reactors (`count` is always complete). An edit (`message_update`) does not carry `reactions`; clients keep what they have. Deleting a message deletes its reactions. **Federation:** reactions are local to a server for now and are not relayed to other servers, so a federated (shared) channel refuses them with `reaction_unsupported` instead of letting the two servers disagree.


Polls are messages of type `poll`. The question and the options are message content: the client encrypts the JSON body `{ "q": "question", "o": ["option 1", "option 2"] }` with the channel key like a text message, so the server never reads them. Next to the ciphertext the sender attaches plaintext settings the server validates votes against: `"poll": { "options": 2-10, "multiple": bool, "anonymous": bool, "closes_at": "RFC 3339, optional, in the future and within a year" }` (`options` is the number of options in the body). A bad setting is refused with a `message_error` event, code `poll_invalid`; a poll in a federated (shared) channel with `poll_unsupported`. Polls cannot be edited. The server stores votes as metadata keyed by option **index** (`{ option_index -> user ids }`), never by option text. Clients send `{ "type": "poll_vote", "payload": { "channel_id", "message_id", "option_indexes": [0, 2] } }`: the user's whole new selection, replacing the previous one (an empty list retracts the vote; a single-choice poll accepts at most one index; indexes must exist and be distinct). The creator of the poll, or a channel admin or owner, closes it early with `{ "type": "poll_close", "payload": { "channel_id", "message_id" } }`. A closed poll (early, or past `closes_at`) refuses every vote including a retraction. Only active members may vote or close, and nothing happens in a direct chat with the system account or with someone who blocked you; Saved Messages work. A change that really happened is sent to every member of the channel on every node as `{ "type": "poll_update", "payload": { "channel_id", "message_id", "counts": [..], "total_voters", "closed" } }`; for a **non-anonymous** poll it also carries `voter_id` and `voter_options` (that voter's new selection, empty when retracted) so clients can keep a "who voted for what" list. The voter's own connections (on every node) additionally get `{ "type": "poll_me", "payload": { "channel_id", "message_id", "my_votes": [..] } }`; a viewer's own votes are never broadcast, and `poll_me` is also sent when a vote changed nothing. A refused request is answered to the requester alone with `{ "type": "poll_error", "payload": { "channel_id", "message_id", "code" } }`, code one of `poll_invalid`, `not_found`, `forbidden`, `poll_closed`, `poll_unsupported`. `GET /api/channels/{id}/messages` (and the pins list) adds `poll` (the settings) and `poll_state` to each poll message: `{ "counts", "total_voters", "closed", "my_votes", "voters" }`, where `voters` (per option, the first 100 user ids) is present only for a non-anonymous poll. Deleting a poll message deletes its votes. **Anonymity:** in an anonymous poll no API response or event ever contains voter ids, for anybody, the creator included; clients only get counts and their own votes. The server still stores who voted for what (it needs that to stop double voting and to move or retract a vote), so the **server operator can read the votes in the database**; anonymity is toward users, not toward the operator.

**Pinned messages.** Pins are metadata of a chat kept next to its messages (never inside an encrypted body): message ids with `pinned_by` and `pinned_at`. They are changed over REST, not the WebSocket: `POST /api/channels/{id}/pins/{messageId}` pins and `DELETE` unpins (both idempotent: the answer is `{ "status", "changed", "pinned_by", "pinned_at" }`). Who may: in a direct message and in Saved Messages everyone in the chat; in a group channel admins and the owner (role >= 10), and plain members only when the channel's `members_can_pin` setting is on (admins switch it with `PATCH /api/channels/{id}` and `{ "members_can_pin": true }`; default off; it is on `ChannelResponse` together with `can_pin`, what the caller may do). Anyone else gets 403 `forbidden`. A chat holds at most **50** pins: the 51st is refused with 409 `pin_limit_reached`. A chat shared with another server refuses with 409 `pin_unsupported` (pins are not relayed; clients hide the action there). `GET /api/channels/{id}/pins` returns `{ "items": [{ "message_id", "pinned_by", "pinned_at", "message" }] }`, newest pinned first, with the message as in history (body still encrypted); pins of messages the caller cleared from their own history are left out. A change that really happened is sent to every member on every node as `{ "type": "pins_update", "payload": { "channel_id", "message_id", "pinned", "pinned_by", "pinned_at", "actor_id" } }` (`actor_id` is who acted; for an unpin `pinned_by` is who had pinned it). Repeating a pin or unpin sends nothing. Deleting a message removes its pin (clients drop it on `message_delete`); clearing your own history does not unpin for others. The group setting change reaches clients in `channel_update` (`members_can_pin`). The "X pinned a message" line in a chat is **not** a stored message: clients draw it themselves from the pin list (`pinned_by`, `pinned_at`), so it disappears when the message is unpinned.

**Scheduled messages.** A user can have the server send a text message later, as if typed then. The client encrypts the body with the channel key when it schedules it (the same fields as a `message` event: `ciphertext`, `nonce`, `compression`, `reply_to_id`, `mentions`, `mention_everyone`, `mention_here`, `preview`), so the server only ever holds ciphertext. `POST /api/channels/{id}/scheduled` with those fields, `"type": "text"` (the only type that can be scheduled) and `"send_at"` (RFC 3339, from 1 minute to 365 days ahead, else 400 `scheduled_time_invalid`) answers 201 with the item `{ id, channel_id, type, ciphertext, nonce, compression, reply_to_id, mentions, mention_everyone, mention_here, preview, send_at, created_at, updated_at }`. At most 100 messages are pending per user (409 `scheduled_limit_reached`); a chat shared with another server refuses with 409 `scheduled_unsupported`. `GET /api/channels/{id}/scheduled` and `GET /api/me/scheduled` list the caller's pending items soonest first (`{ "items": [...] }`); only the author ever sees or changes them. `PATCH /api/me/scheduled/{sid}` changes `send_at` and/or the text (`ciphertext` and `nonce` together, with the mention fields and `preview` that replace the old ones), `DELETE /api/me/scheduled/{sid}` cancels, and `POST /api/me/scheduled/{sid}/send` sends it now (`{ "status", "message_id" }`). A message already being sent answers 409 `scheduled_busy`; one that is gone or already sent, 404. At `send_at` the server stores the message through the same path as one typed at that moment (`sent_at` is the send time; mentions, unread counts, push, bots and the preview blob behave as usual); it is sent exactly once, also in a cluster (one node runs the sender and each message is claimed in a single database transaction with its id fixed at the claim, so a crash between storing and cleaning up cannot post it twice), and what came due while the server was down is sent when it starts. If the author is no longer an active member, the chat is gone or now shared with another server, the author may no longer write there, or the channel key changed since the message was encrypted, the message is **dropped** instead: the author's devices get `scheduled_update` with `action` `dropped` and a `reason` (`not_member`, `channel_deleted`, `key_changed`, `federated`, `not_allowed`, `slow_mode`, `failed`), and the Cove account leaves a note in their Cove chat (it names the chat and time, never the text, which the server cannot read). Every change is sent to the author's devices as `{ "type": "scheduled_update", "payload": { "action": "created" | "updated" | "deleted" | "sent" | "dropped", "id", "channel_id", "item"?, "message_id"?, "reason"? } }` (`item` on created and updated, `message_id` on sent). Deleting the account removes its pending messages.

**Reports.** Any member can report a message or a person. `POST /api/reports` takes `{ "kind": "message" | "user", "channel_id", "message_id" (message), "user_id" (user), "reason": "spam" | "harassment" | "illegal" | "other", "note"? (500 characters), "evidence"? }` and answers 201 with `{ "id" }`. You cannot report yourself, the Cove account, or a message you wrote (400); only a member of the chat can report in it (404 otherwise); a second open report about the same message or person (same chat) answers 409 `report_duplicate`; a user can file 20 reports per rolling hour (429 `report_rate_limited`). The server cannot read message bodies, so the reporter's client may attach `evidence`: `{ "message": { "text", "sender_id", "message_id", "sent_at" }, "context": [ ...up to 5 lines ] }`, the decrypted text it already shows, sent only when the reporter ticked the "share the text with the moderators" box. The text is stored with the report only (each line up to 4000 characters), the server cannot verify it, and it is erased when the report is closed. Reports about a chat shared with another server stay on the local server: they are never sent to the other server. Who sees them: server admins and moderators see every report (`GET /api/admin/reports?status=open|closed&channel_id=&before=&limit=`), the owner and admins of a channel see the reports filed in it (`GET /api/channels/{id}/reports`, the same query); a report about you is not shown to you even when you are an admin. Both answer `{ "items": [...], "next_cursor"?, "open_count" }`. `POST /api/reports/{rid}/close` with `{ "action": "dismiss" | "resolve" | "delete_message" | "warn", "note"? }` closes a report the caller can see and records who closed it and when (`resolved_by`, `resolved_at`, `status` `dismissed` or `resolved`, `action`); `delete_message` also deletes the message (as a moderator, for everyone), `warn` sends the reported person a note from the Cove account (with the optional text); a report already closed answers 409 `report_closed`. Removing someone from the chat uses the existing member endpoint; there is no separate mute or ban. Handling a report is written to the audit log (`report.dismiss`, `report.resolve`, `report.delete_message`, `report.warn`), and every change is sent live as `{ "type": "report_update", "payload": { "action": "created" | "closed", "report": {...} } }` only to the people who may see that report.

**Slow mode.** The owner or an admin of a group channel sets `slow_mode_seconds` with `PATCH /api/channels/{id}` to 0 (off), 10, 30, 60, 300, 900 or 3600 (else 400 `invalid_slow_mode`); direct chats and Saved messages have none (400 `slow_mode_group_only`) and a chat shared with another server refuses it (409 `slow_mode_federated`), because members of the other server do not send through this one. The value is in the channel (`slow_mode_seconds`, and `channel_updated` carries it); for a plain member the channel also has `slow_mode_retry_ms`, how long they still have to wait. A plain member may post one message per interval: the check is on the single send path (`Hub.sendChat`, also for messages from other nodes of a cluster), it takes the member's slot in one database transaction, so two devices or two nodes cannot both pass, and the slot is given back when the message could not be stored. A refused message answers `message_error` with `code` `slow_mode` and `retry_after_ms`. Owners and admins of the channel and bots (their `messages.send` install scope is their permission) are not held back. Scheduled messages are checked when they are sent, not when they are scheduled: one that is due while its author still has to wait, or that arrives in a chat that has since turned slow mode on, is dropped with `reason` `slow_mode` and the author is told through `scheduled_update` and the Cove account, like any other dropped message.
**Synced drafts.** The text a user typed in a chat but has not sent is saved per user and chat and follows them across their devices. The client encrypts it with the channel key like a message (the server only holds ciphertext and never reads it). `PUT /api/channels/{id}/draft` with `{ ciphertext, nonce, reply_to_id?, updated_at }` (ciphertext at most 1 MiB, nonce at most 64 bytes, else 400; `updated_at` is RFC 3339 from the client and a time more than a minute ahead of the server is cut back to now) keeps one draft per chat, last writer wins on `updated_at`: the answer is `{ applied, item }`, and when the stored draft is newer `applied` is false and `item` is the stored one. At most 200 chats can have a draft (409 `draft_limit_reached`). `DELETE /api/channels/{id}/draft` removes it (204, also when there is none) and `GET /api/me/drafts` lists the caller's drafts as `{ "items": [...] }`; only the owner ever sees them, and they are kept in chats shared with another server too, since they never leave this server. Every change is sent to the owner's own connections, on every node, and to nobody else, as `{ "type": "draft_update", "payload": { "action": "put" | "delete", "channel_id", "item"? } }` (`item` is the stored draft on put; the connection that wrote it gets it too, so compare `updated_at`). Sending a message in the chat from a connection removes the draft and announces `delete`; a scheduled message the server sends later does not. Leaving, being removed from or deleting a chat, and deleting the account, remove the drafts concerned.

**Scheduled messages.** A user can have the server send a text message later, as if typed then. The client encrypts the body with the channel key when it schedules it (the same fields as a `message` event: `ciphertext`, `nonce`, `compression`, `reply_to_id`, `mentions`, `mention_everyone`, `mention_here`, `preview`), so the server only ever holds ciphertext. `POST /api/channels/{id}/scheduled` with those fields, `"type": "text"` (the only type that can be scheduled) and `"send_at"` (RFC 3339, from 1 minute to 365 days ahead, else 400 `scheduled_time_invalid`) answers 201 with the item `{ id, channel_id, type, ciphertext, nonce, compression, reply_to_id, mentions, mention_everyone, mention_here, preview, send_at, created_at, updated_at }`. At most 100 messages are pending per user (409 `scheduled_limit_reached`); a chat shared with another server refuses with 409 `scheduled_unsupported`. `GET /api/channels/{id}/scheduled` and `GET /api/me/scheduled` list the caller's pending items soonest first (`{ "items": [...] }`); only the author ever sees or changes them. `PATCH /api/me/scheduled/{sid}` changes `send_at` and/or the text (`ciphertext` and `nonce` together, with the mention fields and `preview` that replace the old ones), `DELETE /api/me/scheduled/{sid}` cancels, and `POST /api/me/scheduled/{sid}/send` sends it now (`{ "status", "message_id" }`). A message already being sent answers 409 `scheduled_busy`; one that is gone or already sent, 404. At `send_at` the server stores the message through the same path as one typed at that moment (`sent_at` is the send time; mentions, unread counts, push, bots and the preview blob behave as usual); it is sent exactly once, also in a cluster (one node runs the sender and each message is claimed in a single database transaction with its id fixed at the claim, so a crash between storing and cleaning up cannot post it twice), and what came due while the server was down is sent when it starts. If the author is no longer an active member, the chat is gone or now shared with another server, the author may no longer write there, or the channel key changed since the message was encrypted, the message is **dropped** instead: the author's devices get `scheduled_update` with `action` `dropped` and a `reason` (`not_member`, `channel_deleted`, `key_changed`, `federated`, `not_allowed`, `failed`), and the Cove account leaves a note in their Cove chat (it names the chat and time, never the text, which the server cannot read). Every change is sent to the author's devices as `{ "type": "scheduled_update", "payload": { "action": "created" | "updated" | "deleted" | "sent" | "dropped", "id", "channel_id", "item"?, "message_id"?, "reason"? } }` (`item` on created and updated, `message_id` on sent). Deleting the account removes its pending messages.

Mentions are metadata next to the encrypted body: the server cannot read the text, but the author's client tells it who the message mentions, so it can notify them. A `message` and a `message_edit` event may carry `mentions` (member user ids, at most **50**), `mention_everyone` and `mention_here`. The server validates them and never rejects the message for them: ids that are not active members of the channel, the sender's own id and duplicates are dropped, and `mention_everyone` / `mention_here` are cleared unless the sender may use them (anyone in a chat of at most **10** members, direct messages included; only admins and the owner in a bigger chat). Only `text` and `file` messages keep mentions. The validated `mentions`, `mention_everyone` and `mention_here` (omitted when empty) come back in `message` / `message_update` events and in `GET /api/channels/{id}/messages`. Who is mentioned is therefore visible to the server, like the sender and the recipients; the text is not. Each member on `mentions`, every member for `mention_everyone`, and every member who is online when the message arrives for `mention_here` (the sender never) gets one added to the `unread_mentions` counter on their membership. `GET /api/channels` items carry `unread_mentions` (omitted when 0, also in a muted chat), and every change of the counter, up as well as down, sends that user's sockets a `channel_prefs` event whose payload now includes `unread_mentions`. The counter goes back to 0 with a `read_receipt` for the channel (or when the chat is cleared). An edit replaces the message's mention metadata but never raises the counter or notifies again, so an edit that adds a mention is silent. `GET /api/channels/{id}/mentions?limit=N` (1 to 50) returns `{ "items": [message ids] }`, the newest N messages of the channel that mention the caller (also through `@everyone` / `@here`, never their own), newest first, searching the channel's latest 5000 messages: asking for as many as `unread_mentions` yields the unread ones, which a client can jump to. Notification policy is up to the client: a mention by name should notify even in a muted chat, `@everyone` / `@here` respect the mute unless the user opted in. **Federation:** mentions are local to a server for now. The federation envelope does not carry them, so a message relayed to another server arrives without mentions, and a message received from another server mentions nobody; local members of a shared channel still get mentions written by local senders.

When the server refuses a chat message it tells the sender with a `message_error` event (`channel_id`, `code`, `error`); older clients ignore it. An `invite` message must carry a `code` for a group channel in which the sender is an active member, and an invite link can only be shared by an admin or the owner. A malformed or unknown invite is `validation_failed`, a channel the sender may not invite to is `invite_not_allowed`, and nothing is stored.

Saved Messages is each user's private chat with themselves: a real channel whose `kind` is `"saved"` (the field is absent on ordinary channels and DMs). `POST /api/me/saved` gets or creates it and returns the usual channel object with **201** when that call created it and **200** otherwise; it is idempotent and safe to call from several devices at once (its id is derived from the user id). It has its own channel key, exactly one member (the owner), an empty `name` (clients show the localized title "Saved Messages" and a bookmark avatar), no `invite_link`, and is pinned (`pin_order` 1) on creation unless the user already has 10 pinned chats; the user can unpin it. It appears in `GET /api/channels` like any chat, and messages are saved into it with the ordinary message endpoints: "Save" on a message is a client-side forward (re-encrypted with the saved chat's key, files re-uploaded) plus a first line `↪ Saved from <#channel or user> · YYYY-MM-DD`. The server refuses with **403** `apiErrors.saved_channel_restricted` to rename it or change its avatar, description or privacy, add members, regenerate an invite, leave it, change roles, or delete it (history is cleared with `POST /api/channels/{id}/clear`); `/api/join/{link}` answers 404 for it, it is never listed by explore, never shared with another server, and no bot can be installed in it.

Typing indicators are ephemeral. A client sends `typing` (`{channel_id}`) while the user types, at most once every 3 s, and `typing_stop` when the composer is cleared, sent or left. The server checks that the sender is an active member, then sends `typing` / `typing_stop` (`{channel_id, user_id}`) to the other members' sockets on every node, never to the sender's own sockets and never to a member who blocked the sender. Nothing is stored or replayed, a `typing` from the same user in the same channel within 2 s of the last relayed one is dropped, and a `typing_stop` is only relayed after a relayed `typing`. Clients expire an entry 6 s after the last event. The account setting `send_typing_indicators` (default true, `PATCH /api/users/me`) switches a user's own indicators off; the server then relays none of theirs. Typing is not relayed to other servers in federated channels.

**Seen receipts and the new-messages marker.** In a direct message or a group of up to 20 active members on this server (Saved Messages, larger groups and chats shared with other servers have none), a `read_receipt` that moves a member's `last_read_at` makes the server send `read_update` (`{channel_id, user_id, last_read_at}`) to the other members' sockets on every node. The sender's own sockets, members with a block against the reader in either direction and members who turned read receipts off get nothing. The event is ephemeral and coalesced: at most one per user per channel every 2 s, the latest read wins (a burst gives the first at once and one more when the interval ends). On load, `GET /api/channels/{id}/members` adds `last_read_at` to each other member in such a chat (left out for the caller, for members who turned read receipts off or have a block with the caller in either direction, and for everyone when the caller turned them off); a message is *seen* by a member once their `last_read_at` is at or after its `sent_at`. The account setting `send_read_receipts` (default true, in `/api/me` and `PATCH /api/users/me`) is two-way, like WhatsApp: off means the server shares none of your reads and shows you none of anyone else's. `GET /api/channels` and the other channel responses carry the caller's own `last_read_at`, the read marker clients freeze when a chat is opened to place the "N new messages" divider above the first unread message. Receipts are local to this server and are not sent to other servers in federated channels.

## Pagination

Every list that can grow without bound returns an envelope:

```json
{ "items": [], "next_cursor": "<opaque>" }
```

`next_cursor` is absent or empty on the last page.

- Query parameters: `limit` (default 50, maximum 100) and `cursor` (the previous page's `next_cursor`). A `limit` outside 1 to 100, or a `cursor` the server did not issue (garbage, tampered with, or taken from another endpoint), gets `400` with code `validation_failed`.
- Treat the cursor as opaque: never build or parse one, and stop when `next_cursor` is empty.
- Ordering is part of each endpoint's contract. Messages are **newest first**: the first page holds the latest messages and the cursor leads to older ones.
- Paged endpoints: messages, your channels, channel explore, channel members, user search (at most 50 results in total), relationships, incoming friend requests, admin invites and the admin audit trail.
- Bounded by design and still plain arrays: your own devices (`GET /api/sessions`) and the server admin list.

## Deprecation policy

A field, endpoint, event or code is first marked **deprecated** (in Swagger, in the release notes and in the standard) and keeps working for **at least 3 minor releases** before removal. Removal is a breaking change: `api_version` goes up and, if old clients would break, `min_client_version` is raised in the same release notes.

## Version history

### api_version 2 (app 0.10.0)

A breaking release; the app is in beta and no compatibility shims were kept.

- Every unbounded list uses the [paged envelope](#pagination): messages, your channels, explore, members, user search, relationships, incoming requests, admin invites (formerly `{ "invites": [] }`) and the admin audit trail (formerly `{ "entries": [] }`, cut at 200 entries, now fully pageable).
- Messages: `limit` is 1 to 100 (default 50) and the `before` parameter is replaced by the opaque `cursor`.
- `DELETE /api/users/me` needs the current password in the body (`400` without it, `403` when wrong, `429` after repeated failures).

Migration: read `items`, follow `next_cursor`, send the password when deleting an account, and send `(api 2)` in `X-Cove-Client`. When you release this version, set `min_client_version = "0.10.0"` in `config.toml` so older clients are told to update.

## Checklist for contributors

When you add an endpoint, event or message type:

1. Keep it additive: new fields optional, new events and types ignorable by old clients. Otherwise it is a breaking change.
2. Use a registry code for each realistic failure.
3. Write the Swagger block with its `**Access:**` line and run `make swagger`.
4. For a new optional feature, add a capability name, advertise it and gate the UI on it.
5. For a new message type, check that web and Android show the placeholder on older builds.
6. Do not rely on a new WebSocket event for correctness; old clients ignore it.
7. Add a backend test in `backend/tests/` and client tests for any parsing logic.
8. Raise `api_version` only for a breaking change, and update the standard.
9. A new list endpoint must use the paged envelope above (named response type, `limit` and `cursor` parameters, `400 validation_failed` on bad input) unless it is bounded by construction.

The normative text lives in `docs/api-standard.md` in the repository; the reference code is `backend/internal/apistd` and `backend/internal/middleware/clientversion.go`.
