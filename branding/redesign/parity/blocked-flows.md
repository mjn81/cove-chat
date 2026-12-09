# Blocked flows: backend feature, web entry point, Android entry point

Sweep of 2026-12-09 on main after #189. Method: every route in `backend/internal/api/handler.go` and every WebSocket
event was matched to the code that calls it (web: `client-web/src/api` and `domains/*/api`, Android: `ApiClient.kt`),
then to the button, menu item or route that leads to it. Bot-token routes (`/api/bots/me/*`, interaction callbacks)
and the push/WS plumbing are for programs, not people, and are left out. The desktop shell shows the web UI, so its
column is the web column plus the desktop-only items at the end.

Status: ok = reachable, fixed = gap found and closed in this sweep, open = gap left (reason given).

| Feature | API | Web entry | Android entry | Status |
|---|---|---|---|---|
| Sign in / register, captcha, invite code | `POST /api/login`, `/api/register`, `GET /api/captcha/challenge` | /login, /register | Login screen | ok |
| Invite link opened while signed out | `GET/POST /api/join/{link}` | `/join/<code>` route, then login | not applicable (no web address) | fixed: the web login/register kept the link only in router state and dropped it after sign-in; the visitor landed on the root. Now `postAuthTarget` returns to `/join/<code>` |
| Invite link that arrived outside Cove (email, other messenger) | `GET/POST /api/join/{link}` | sidebar + menu > Join with invite link (dialog with a paste field and the join card); also paste into Ctrl+K search, whose placeholder now says so | + menu > Join with invite link (same dialog); also paste into search | fixed |
| Invite card inside a message | `GET/POST /api/join/{link}` | message bubble card | message bubble card | ok |
| Invite link of a channel (copy, regenerate) | `POST /api/channels/{id}/invite/regenerate` | Channel info > Copy invite, Regenerate | Channel settings | ok |
| Explore / join public channels | `GET /api/channels/explore` | Search > Explore public | Search > Explore Public | ok |
| Create channel / DM, add members | `POST /api/channels`, `POST .../members` | + button, profile, Channel info | New conversation, profile, Channel settings | ok |
| Channel settings, retention, slow mode, pins permission | `PATCH /api/channels/{id}` | Channel info | Channel settings | ok |
| Per-chat prefs: mute, pin chat, archive, order | `PATCH /api/channels/{id}/me`, `PUT /api/channels/pins/order` | chat row menu | chat row menu / long press | ok |
| Clear history, delete / leave | `POST .../clear`, `DELETE /api/channels/{id}`, `DELETE .../members/{uid}` | Channel info, row menu | Channel settings, row menu | ok |
| Member roles, remove member | `PATCH/DELETE /api/channels/{id}/members/{uid}` | member list menu | member profile | ok |
| Messages: send, edit, delete, reply, forward, react, poll | WS `message*`, `reaction_*`, `poll_*` | composer, message menu | composer, message sheet | ok |
| Pins (list, pin, unpin) | `GET/POST/DELETE /api/channels/{id}/pins` | pinned bar, message menu | pinned bar, message sheet | ok |
| Mentions (jump to next mention) | `GET /api/channels/{id}/mentions` | chat header mention button | chat mention button | ok |
| Shared files / media / links / GIFs | `GET /api/channels/{id}/files` | Channel info > Files | Channel settings / DM profile > Shared media | ok |
| In-chat search, global message search | local (decrypted) | Ctrl+F **and** header search button | header search | ok (the shortcut has a visible control) |
| Conversation search | local + `GET /api/users` | Ctrl+K **and** sidebar search field | search button | ok |
| Scheduled messages: schedule, list, edit, send now, delete | `/api/channels/{id}/scheduled`, `/api/me/scheduled*` | composer clock button, per-chat list | composer menu, per-chat list | ok (no cross-chat list on either; `GET /api/me/scheduled` feeds the per-chat list) |
| Drafts | `PUT/DELETE /api/channels/{id}/draft`, `GET /api/me/drafts` | automatic, "Draft" in the chat list | automatic | ok |
| Saved messages | `POST /api/me/saved` | sidebar Saved Messages row | chat list Saved Messages | ok |
| Report a message / a person | `POST /api/reports` | message menu, profile | message sheet, profile | ok |
| Moderation queue, channel (owner/admin) | `GET /api/channels/{id}/reports`, `POST /api/reports/{id}/close` | Channel info > Reports | none | fixed: Channel settings > Reports (dismiss, resolve, delete message, warn). Jump-to-message and remove-from-channel stay on the web queue; on Android the member list removes people |
| Moderation queue, server (admin) | `GET /api/admin/reports` | Settings > Admin > Reports | none | fixed: Settings > Admin > Reports |
| Friends, requests, block | `/api/relationships*`, `PUT /api/users/{id}/relationship` | Settings > Friends, profile | Friends page, profile | ok |
| Profile, avatar gallery, banner, status | `PATCH /api/users/me` | Settings > My account | Settings > Account | ok |
| Privacy (typing, receipts, who can add/DM) | `PATCH /api/users/me` | Settings > Privacy | Settings > Privacy | ok |
| Sessions / devices, sign out others | `GET/DELETE /api/sessions*` | Settings > Privacy > devices | Settings > Devices | ok |
| Delete account | `DELETE /api/users/me` | Settings > My account | Settings > Account | ok |
| Passcode lock | desktop shell / device | Settings > Privacy | Settings > Passcode | ok |
| Notifications, push | `/api/push/subscriptions` | Settings > Notifications | Settings > Notifications | ok |
| Appearance, themes, theme editor | local | Settings > Appearance | Settings > Appearance / Themes | ok |
| Emoji, custom emoji, sticker packs (user) | `/api/emoji/*`, `/api/packs*` | Settings > Emoji & stickers, composer panel | Settings > Emoji, composer panel | ok |
| GIF search | `/api/gifs/*` | composer panel | composer panel | ok |
| Voice and video calls | WS `call_*` | chat header | chat header | ok |
| Whisper (ephemeral E2E chat) | WS `whisper_*` | profile > Whisper | profile > Whisper | ok |
| Link preview | `POST /api/link-preview` | automatic | client-side fetcher | ok |
| Bots: create, tokens, install in channel, commands, keyboards | `/api/bots*`, `/api/channels/{id}/bots` | Settings > Bots, Channel info | Settings > Bots, Channel settings | ok |
| Bot discovery | `GET /api/bots/discover` | Search > Bots | Search > Bots | ok |
| Sub-bots (created by a bot) | `/api/bots/me/sub-bots*` | tag next to the name | tag next to the name | ok (created by programs only, shown to people) |
| Admin: overview, registration and invites, settings | `/api/admin/overview`, `config`, `invites` | Settings > Admin | Admin page | ok |
| Admin: audit trail | `GET /api/admin/audit` | Admin > Overview | Admin > Overview | ok |
| Admin: audit verify and export | `/api/admin/audit/verify`, `/export` | Admin > Overview integrity card | none | open: a file export and a hash check are a desktop/browser task; owners do them from the web UI |
| Admin: admins, ownership transfer | `/api/admin/admins*`, `owner/transfer` | Admin > Admins | Admin > Admins | ok |
| Admin: notices | `POST /api/admin/notices` | Admin > Notices | Admin > Notices | ok |
| Admin: backup, restore, reset, delete server | `/api/admin/backup`... | Admin > Data | Admin > Data | ok |
| Admin: server update, restart | `/api/admin/update*`, `restart` | Admin > Overview | Admin > Overview | ok |
| Admin: bot marketplace | `/api/admin/marketplace*` | Admin > Marketplace | Admin > Marketplace | ok |
| Admin: federation peers | `/api/admin/federation*` | Admin > Federation | none | fixed: Admin > Federation (connect, pause, remove; owner: resume, accept changed key) |
| Admin: server emoji, sticker packs, user pack moderation | `/api/admin/emoji*`, `/api/admin/packs*` | Admin > Emoji & stickers | none | open: asset upload and ordering is a large, file-heavy screen; admins do it from the web UI |
| Federated chats (start, shared badge) | `GET /api/federation/lookup` | search `name@server` | search `name@server` | ok |
| Navigation: back never traps | n/a | router | NavGraph: settings, chat, call, whisper all pop to the previous screen; sign-out resets the stack | ok |
| Unknown address | n/a | NotFoundPage | n/a | ok |

## Desktop-only (client-desktop)

| Feature | Entry | Status |
|---|---|---|
| Tray menu: open, close to tray, autostart, quit | tray + Settings > Desktop | ok |
| Change server | login page link, /connect | ok |
| Notification popup window | popup.html | ok |
| Self update | Settings > Desktop | ok |

## Other gaps found

| Problem | Fix |
|---|---|
| Web: signing out did not empty the TanStack Query cache, so the next session on the device (or the same person on another server) could briefly see the previous session's admin, report, bot, pack and message data | `queryClient.clear()` on logout (shared `lib/query-client.ts`) |
| Android: `Notifications.notify` without a permission check (5 lint errors), `InputStream.readNBytes` (Android 13+) used on all versions, key-frame flag constant mix-up, undeclared media3 opt-ins, raw bidi/BOM characters | fixed, `./gradlew lint` is at 0 errors |

## Not changed

- Unused web API helpers (`apiGetChannel`, `apiGetRelationship`, `apiGetPresence`, `apiListChannelScheduled`): the data they would return already arrives through the channel list, the relationship list, WS presence events and `GET /api/me/scheduled`. Harmless, left.
- Android has no route-style deep link: an `https://server/join/<code>` link opened from another app does not start Cove (an app link needs a verified domain, and servers are self-hosted). Pasting the link into the search is the way in.
