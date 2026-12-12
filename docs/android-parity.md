# Android parity audit

Compared against `client-web/src`, `website/src/data/roadmap.yaml` and the backend's advertised capabilities.
"Present" was checked against the Android source (named in the Action column), not assumed. Items marked
**Added** were implemented in the `claude/android-parity-7afcd9` branch; none could be run on a device (see the
bottom).

| Feature | Web | Android before | Action |
|---|---|---|---|
| Multi-select message actions | yes | present (`MessageSelection.kt`, tested) | none |
| Forward any message (text, voice, files, video, invites) | yes | present (`Forward.kt`, `isForwardable`) | none |
| Invite cards with Join button | yes | present (`InviteCard.kt`) | none |
| Sharing invites gated on `invite_messages` | yes (`FriendPickerModal`) | missing: capability never checked | **Added**: notice plus disabled Send on servers without it |
| Inline audio player and playlist | yes | present (`VoicePlayer.kt`, `Playlist.kt`, tested) | none |
| Chat backgrounds | yes | present (`ChatBackground.kt`) | none |
| Profile photo gallery and cropper | yes | present (`AvatarGallery*.kt`, `AvatarCrop.kt`, tested) | none |
| Whisper and call alerts, sounds | yes | present (`res/raw` call ring and whisper request, channels in `Notifications.kt`) | none |
| Cove notification icon | yes | present (`ic_notification`) | none |
| Notifications show sender photo and name | yes | name only | **Added**: profile photo as the sender icon and large icon |
| Active devices, login notices (Cove system account) | yes | present (`DevicesPage.kt`, `isSystemChat`) | none |
| Account deletion with password | yes | present (`deleteAccount`) | none |
| API standard: `X-Cove-Client`, error envelope and codes, paged lists | yes | present (`ApiStandard.kt`, `ApiErrors.kt`, `Page.kt`, tested) | none |
| Soft and hard minimum client version gate | yes | present (`ClientOutdatedDialog.kt`) | none |
| Capability checks (`webrtc_sfu`, `raw_udp_*`) | yes | missing: calls on a `raw_udp` server failed silently | **Added**: `ApiStandard.callsNeedUdpClient` and a translated message on every call entry point (tested) |
| Auto-update (check, download, install, opt-in) | n/a (desktop has it) | present (`UpdateManager.kt`, `UpdateUi.kt`, tested) | none |
| Admin: overview, users, invites, audit log | yes | present (`AdminPage.kt`) | none |
| Admin: config editor incl. calls group and `voice.mode` | yes | present (schema driven); labels for the new `captcha.*` and `update.*` keys and the Updates group were missing | **Added** labels (en, fa, ar) |
| Admin: server update panel (online, password step-up) | yes | missing | **Added** (`AdminServerPanels.kt`) with progress and wait-until-back |
| Admin: offline update upload | yes | missing | **Added** (file picker, version, checksum, install) |
| Admin: owner-only Restart server | yes | missing | **Added**, on Overview and under the calls settings, with the Docker and unsupported reasons |
| Admin: notices to every user | yes | missing | **Added** (owner-only Notices tab, confirmation) |
| Admin: backup, restore, reset, delete server | yes | present (`DataPanel`) | none |
| Admin audit action labels for restart and update events | yes | missing | **Added** |
| Settings pages (Account, Friends, Privacy, Devices, Appearance, Notifications, Voice, Storage, Admin, Updates) | yes | present (`SettingsScreen.kt`) | none |
| Passcode lock | yes | present (`AppLock.kt`, `PasscodeSettings.kt`) | none |
| Language en, fa, ar and RTL | yes | present (`I18n.kt`, layout direction from language) | none; every new string has real fa and ar text |
| Light and dark themes | yes | present (`Theme.kt`) | none |
| Emoji reactions (quick bar of six, full picker with custom emoji, chips with counts, who reacted, live `reaction_update`) | yes | present (`Reactions.kt`, `data/model/Reactions.kt`, `I18nReactions.kt`) | none; long-press opens the React sheet, which also has Select for the old selection mode |
| Pinned messages (Pin/Unpin in the message menu, "Pinned 2/5" bar that jumps and cycles, "All pinned messages" list, members-can-pin channel setting, live `pins_update`, client-rendered "X pinned a message" lines) | yes | present (`Pins.kt`, `data/model/Pins.kt`, `I18nPins.kt`) | none; refused with `pin_unsupported` and hidden in shared channels on both clients |
| Scheduled messages (long-press Send > "Schedule message", dialog with quick choices and the app's date/time pickers, text encrypted on the device with the channel key like a normal send, per-chat "Scheduled messages" list with Edit / Send now / Delete, live `scheduled_update`, a dropped message is explained) | yes | **Added**: `Scheduled.kt` (dialog + list sheet), `data/model/Scheduled.kt` (logic; tested), `scheduled_update` in `WebSocketManager`, `I18nScheduled.kt` | none; refused with `scheduled_unsupported` and hidden in shared channels on both clients |
| Reports (Report in a message's long-press menu and Report user on a profile: reason, optional note, a checkbox to share the decrypted text with the moderators, on by default; the server limits and duplicate errors are explained) | yes | **Added**: `ReportDialog.kt`, `data/model/Reports.kt`, `I18nReports.kt`, `createReport` in `ApiClient.kt` | the moderation queue (Settings > Server admin > Reports, channel Reports) is web and desktop only for now; Android moderators use those |
| Slow mode (channel setting next to "Members can pin", "Slow mode: 30s" hint above the composer, send button disabled with a countdown for members, a toast when the server refuses) | yes | **Added**: `SlowModeHint.kt`, `data/model/SlowMode.kt`, `I18nSlowMode.kt`, `ChannelDialogs.kt` | none |
| Synced drafts (unsent text kept per chat at once, sent encrypted with the channel key about 1.5 s after typing stops and on blur / chat switch / backgrounding, shown in the chat list as "Draft: ..." in the danger colour, taken from the user's other devices unless the composer is focused or an edit is open, cleared on send and on scheduling, live `draft_update`) | yes | **Added**: `data/DraftSync.kt` (sync engine), `data/model/Drafts.kt` (logic; tested), `draft_update` in `WebSocketManager`, wiring in `ChatScreen` / `ChatListPrefsUi`, `I18nDrafts.kt` | none |
| Polls (Poll entry in the attach menu and Create poll form: question, 2-10 options, multiple answers, anonymous voting, optional close time; poll message with live result bars, vote / retract / close, View votes for non-anonymous polls; live `poll_update` / `poll_me` / `poll_error`; "📊 Poll: question" in previews) | yes | missing | **Added**: `polls/PollLogic.kt` + `polls/PollModels.kt` (body JSON, vote toggle, event application, percentages, closed rule; tested in `PollLogicTest`), `Polls.kt` (card, votes list, create form), `I18nPolls.kt` (fa, ar, ru, tr with plural forms); polls are not offered in chats shared with another server (`poll_unsupported`). Not run on a device |
| Typing indicators ("X is typing", chat-list "typing…", `send_typing_indicators` privacy switch) | yes | missing | **Added**: `TypingLogic.kt` (throttle, expiry, state, text; tested), `typing` / `typing_stop` in `WebSocketManager`, `TypingUi.kt` row above the composer (dots pause in the background), switch in Settings > Privacy & Safety |
| "New messages" divider and jump to the first unread message (frozen read marker from the channel's `last_read_at`, older pages loaded until it is found, floating jump control) | yes | missing | **Added**: `SeenLogic.kt` (anchor, first-unread search; tested), divider and pill in `SeenUi.kt`, placement in `ChatScreen.kt` |
| "Seen" receipts in DMs and groups up to 20 (one tick sent, two seen, "Seen by Alice, Bob" / "Seen by 5 people", who and when on tap, `read_update`, `send_read_receipts` two-way privacy switch; local to the server, off in federated chats) | yes | missing | **Added**: `SeenLogic.kt`, `read_update` in `WebSocketManager`, member list `last_read_at` via `ApiClient.getChannelMembers`, `SeenUi.kt`, switch in Settings > Privacy & Safety, `I18nSeen.kt` with ru/ar plural forms |
| Mention notifications (`mentions`, `mention_everyone`, `mention_here` on send and edit, `@everyone` / `@here` in the picker when allowed, "@" badge on the chat-list row incl. muted chats, tinted mention rows with a stronger own `@name`, jump-to-next-unread-mention button fed by `GET /channels/{id}/mentions`, notification "X mentioned you in Y" that bypasses mute for a direct mention, setting "Notify for @everyone in muted chats", live `unread_mentions` in `channel_prefs`) | yes | **Added**: `MentionLogic.kt` (extractor, permission, notify decision, `MentionCycler`; tested in `MentionLogicTest`), `I18nMentions.kt` (en, fa, ar, ru, tr), setting in Settings > Notifications. Implemented; not run on a device |
| Saved Messages (private `kind: "saved"` chat, `POST /api/me/saved`, "Save" on any message with a `↪ Saved from … · date` header, bookmark avatar, menu entry) | yes | missing | **Added**: `SavedMessages.kt` (header + save plan, tested), `forwardMessage` takes an attribution, bookmark button in the selection toolbar and chat-list footer, `SavedAvatar`, `I18nSaved.kt` (fa, ar, ru, tr). Not yet run on a device; Clear history is offered only here (the web UI has no control for it yet) |
| Link previews (title, description, site, small image for the first link of a text message; fetched by the sender's device, sent as an extra encrypted `preview` field under the channel key, drawn by receivers from the decrypted payload; "Generate link previews" setting, chip with an x above the composer) | yes | missing | **Added**: same payload as web (`LinkPreviewPayload.kt`, `v` 1, nonce(12) + AES-256-GCM, thumbnail JPEG at most 320 px / 100 KB uploaded as an encrypted file). Fetched natively on the device, no server involved (`LinkPreviewFetcher.kt` on OkHttp: http(s) only, no cookies, 1 MB / 5 s, 3 manual redirects, every hop and the dialled IP checked by `IpGuard.kt` / `RedirectGuard.kt`), head-only parser (`LinkPreviewParser.kt`), `LinkPreviewUi.kt` (chip and card), `I18nLinkPreview.kt` (fa, ar, ru, tr). Tested on the JVM (58 tests, local 127.0.0.1 server only). Not run on a device. Whisper rooms are a separate screen that never builds previews |
| Push notifications (opt-in on the server: `[push]`; the web app uses Web Push through a service worker, Android uses UnifiedPush; content-free `{type, channel_id, message_id, unread}` wake-ups for offline members only) | yes (Settings > Notifications "Push notifications", `public/cove-sw.js`, generic notification because keys are memory-only) | missing | **Added**: UnifiedPush connector 3.x (`push/CovePushService.kt`, `PushRegistration.kt`, `PushWakeHandler.kt`: wake, short WebSocket connect, wait for the channel key, fetch, decrypt, local notification through the usual mute and @mention rules, dedupe by message id, partial wake lock). "Notify me when Cove is closed" plus a "Background connection" choice (Automatic, UnifiedPush, Persistent connection; `BackgroundMode.kt` logic): the foreground service keeps running until the server has confirmed the registration, then stops, and returns by itself when the distributor drops the registration or the server refuses the endpoint. Incoming calls only ring in persistent mode. FCM is not built. `I18nPush.kt` and four `apiErrors` (fa, ar, ru, tr). Tested on the JVM (19 tests for the wake-up parser and the mode decision). Not run on a device with a real distributor |
| Markdown rendering | in progress on web (links only today) | link rendering present (`Linkify.kt`) | none |
| Replies, edit, delete, presence and status, mentions, file limits | yes | present | none |
| In-chat message search with filters (sender, date range, has link / file / media / voice) and results that jump to the message | yes (`ChatSearchPanel`) | text-only filter over the loaded messages | **Added**: `MessageSearch.kt` over the on-device history index (`HistoryIndex.kt`, tested), same filters and rules as web |
| Links tab in the channel's Files (every shared link, newest first, open and jump to message) | yes (`ChannelLinksList`) | missing | **Added**: Links chip in `ChannelFilesDialog`, shared URL extraction (`LinkExtract.kt`, tested against the same cases as web) |
| Desktop-only: notification popups, window chrome, desktop update dialog | desktop only | not applicable (system notifications and the Android updater cover it) | none |
| Encrypted UDP calls (`raw_udp`) | desktop and web gating | in progress in another session | out of scope; only the message above |

## Not verified

Checked on an emulator against a temporary backend (`webrtc` and `raw_udp`): login, chat list, admin Overview with
the update card and Restart card, Notices, notifications with the sender photo (expanded and collapsed), selection
and forward, Appearance, Arabic RTL, dark theme, and the call message on a `raw_udp` server.

Not checked: a real server update install, the offline upload, an actual restart, invite cards, the photo gallery
and cropper, Farsi screens, and anything needing a camera, microphone or real push.

## Also fixed

`CoveApp.kt` had a stray duplicate `private set` left by the legacy UDP removal that stopped the app from
compiling; removed.

## Themes, emoji and stickers (Android)

Implemented in `client-android` (`themes/`, `emoji/`, `ui/screens/{ThemesUi,EmojiPanel,StickerUi,EmojiSettings}.kt`):
eleven built-in palettes, `.covetheme` parser/validator/ZIP hardening (JVM-tested), theme picker, preview bar (60 s auto-revert),
chat theme card, share to chat, theme chat background (pattern/colour/gradient/image); bundled Noto emoji sheet with on-demand
styles from the server, inline sprites in messages, big animated / jumbo emoji, system-glyph fallback; Telegram-style panel with
Emoji and Stickers tabs, `sticker` message type, pack share card (`cove://stickers/<id>`).
Not done: bubble tint (Android rows have no bubbles), composer-field sprites (the field shows system glyphs), a "My stickers"
creation UI (API calls exist in `ApiClient`), a downloaded fallback style (the bundled Noto sheet is the fallback), emoji in
sidebar previews / headers (`EmojiLabel` exists, not yet wired), and the theme editor.
Verified by unit tests and `make android/build` only; the emulator was unusable here (System UI not responding), so no screenshots.

Phone pass: the panel is a keyboard-replacing box at the keyboard's height (no docked or full-sidebar mode on phones); touch
targets are at least 44 dp (emoji cells, category/pack bar, tone and clear buttons, theme and preview buttons); Emoji and
Stickers swipe as pager pages; the preview bar is capped at 560 dp wide and respects the navigation bar. Noto is always the
default style: the device font only appears when the user picks "Device emoji". A docked side panel for tablets
(WindowSizeClass Medium/Expanded) is not built. Still unverified on a device (emulator unusable).

## Cold start (Android)

`data/local/ClientCache.kt` + `BodyCache.kt`: the chat list, the last 50 messages per chat and decrypted bodies are saved in
`cacheDir/cove` (wiped on sign-out) and drawn immediately on the next start while the network refresh and socket connect run
in parallel; `CryptoManager` also keeps the imported `SecretKey` per channel and answers repeat decrypts from the body cache
(keyed by channel and nonce). Channel keys are still never persisted. Timings: unmeasured (emulator unusable).

## Bot API (Android)

Implemented in `client-android` (`bots/`, `ui/screens/{BotUi,BotsPages}.kt`, `ui/components/{BotBadge,I18nBots}.kt`), mirroring `client-web/src/domains/bots`:
BOT badge on messages, the members list and DM rows (`member_bots`); `bot` messages with a glass button grid (callback buttons post
`POST /api/channels/{id}/interactions` and show a spinner, then a check; URL buttons open only http/https links); slash-command
autocomplete when typing `/` and `/name option:value` parsed into typed interactions (choices and types validated client side, the
server validates again); the action menu that replaces the composer input (persistent and one-time variants, a dismiss button that
switches back to typing, a strip to bring a persistent menu back), live through the `keyboard_update` WebSocket event; Settings > Bots
(create, copy the token once, rotate, enable/disable, webhook, delete; follows the admin policy `can_create`) and a Bots section in the
channel settings (install with a permission consent text, remove, installed commands). Everything is hidden without the `bots`
capability, and older servers are unaffected. Pure logic is unit tested (`BotLogicTest`).

The glass style uses theme tokens only (translucent background, accent or primary or error tint, hairline border); Compose has no cheap
backdrop blur, so it is translucency without blur, which is also the web fallback. Not verified on a device or emulator.
Bot discovery: listed bots show up in the search dialog's people results with the BOT tag and verified badge (`BotDiscovery.kt`, `BotProfile.kt`); a result opens the bot profile (Message, and Add to a chat for chat admins when `can_add_to_chat`), tapping a sender name or @mention opens the profile even outside the chat (`/api/users/lookup`, federation lookup for `name@domain`), `bot_listed` reloads an open profile, and the marketplace install and detail have the "Anyone on this server can find and message this bot" switch. Uploaded `.covebot` management stays web only.
Not done: per-option pickers for command options (typed text only), ephemeral replies, and the gateway `subscribe` event (not in v1).
