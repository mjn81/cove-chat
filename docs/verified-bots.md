# Verified bots

Official bots show a verified badge (a blue seal with a check) between their name and the BOT tag, like the blue tick on
other messengers. The server decides who gets it. A bot can never mark itself verified, and no API request from a person
or a bot carries the flag.

## Who is verified

| Case | Verified | `verified_source` |
| --- | --- | --- |
| Installed from the built-in (embedded) catalog snapshot | yes | `marketplace` |
| Installed from the official catalog `https://covechat.dev/marketplace/v1/catalog.json` (exactly that URL) | yes | `marketplace` |
| Installed from a catalog whose signature verifies against an official Cove key | yes | `marketplace` |
| Installed from a custom catalog URL an admin configured | no | |
| Uploaded `.covebot` whose signature verifies against an official Cove publisher key | yes | `signature` |
| Uploaded `.covebot` signed with any other key (including the server's own trusted key), or unsigned | no, only "signed" | |
| Sub-bot of a verified bot | no, it shows "via @parent" only | |
| Bot of another server (federation) | no | |
| Marked by a server admin | yes | `admin` |

Notes:

- The official catalog is not signed yet, so the official URL over HTTPS (or the embedded snapshot) counts as official on
  its own. When the catalog is signed with an official key, a valid signature counts too.
- Federation never carries bots (they cannot join federated chats), and a remote account is never shown as a verified bot.
  There is no "trusted remote servers" list: a remote server cannot vouch for its bots on this one.
- A package update that is no longer signed with an official key takes back a badge that came from the signature. An
  admin's own decision (`admin`) is never overruled by an automatic check.
- On start-up the server marks bots installed from the marketplace before the badge existed, when `marketplace.url` is the
  official catalog. A custom URL never does.

## Admin control

Server admins switch the badge in **Settings > Bots > Manage > Verified (official bot)** (the bot list shows every bot
of the server to admins). The call is `PUT /api/admin/bots/{id}/verified` with `{"verified": true|false}`. It is written
to the audit log as `bot.verify` / `bot.unverify`, and connected clients get a `bot_verified` WebSocket event
(`{user_id, verified}`) so open apps redraw the badge at once.

## Data and API

- `users` record: `verified` (bool) and `verified_source` (`marketplace`, `signature` or `admin`) on a bot's user record.
  Both storage backends keep the record as JSON, so no migration is needed.
- `UserResponse.verified` (user objects, member lists, search, profile), `ChannelResponse.member_verified` (map of member
  id to true, like `member_bots`), and `BotResponse.verified` / `verified_source` (bot list and profile).

Verified bots show the same `verified` flag in search results and bot profiles (`GET /api/bots/{id}/profile`); whether a server bot is listed is a separate switch (`PUT /api/admin/bots/{id}/listed`, see [bots-api.md](bots-api.md)).

## The official publisher key

The list of official keys is `OfficialPublicKeys` in `backend/internal/marketplace/official.go`. It is empty until the
project creates its key; it is a built-in constant, not a setting, so an admin cannot add a key and mint official bots.

To add the key:

1. Generate it, either with `node scripts/sign-marketplace.mjs --generate --out marketplace-key.pem` or with
   `covebot keygen official.key`. Keep the private key offline. The command prints the public key (raw, base64).
2. Add the public key to `OfficialPublicKeys`, and ship a release.
3. Sign the catalog (`scripts/sign-marketplace.mjs`) and official `.covebot` packages (`covebot build <dir> -key official.key`)
   with the private key.

## Look

- Icon: `branding/redesign/verified-badge/verified-badge.svg` (12-scallop seal, white check). Web: `VerifiedBadge`
  component. Android: `CoveVerifiedBadge` (Compose) and `ic_cove_verified_badge.xml`.
- Colour is fixed, not the theme accent: `#4C8DD6` on dark themes, `#2F6FB5` on light themes (`--verified` on web,
  `CoveExtendedColors.verified` on Android).
- Size about 1em next to the name (14 to 16 px), centred on the text, with a small gap. Accessible name "Verified"; the
  tooltip (web) and the profile line say "Official bot, verified by this server".
