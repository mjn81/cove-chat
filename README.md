<div align="center">

<img src="branding/cove-icon-512.png" alt="Cove logo" width="120" />

# Cove

**Self-hosted chat for communities and teams: encrypted messages, group calls and screen sharing on a server you run.**

[![License: Cove Community](https://img.shields.io/badge/license-Cove%20Community-2E5E8C.svg)](LICENSE)
[![Stars](https://img.shields.io/github/stars/cove-suite/cove-chat?style=flat&color=2E5E8C)](https://github.com/cove-suite/cove-chat/stargazers)
[![Release](https://img.shields.io/github/v/release/cove-suite/cove-chat?color=2E5E8C)](https://github.com/cove-suite/cove-chat/releases)
[![CI](https://github.com/cove-suite/cove-chat/actions/workflows/ci.yml/badge.svg)](https://github.com/cove-suite/cove-chat/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](backend)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=white)](client-web)
[![Android](https://img.shields.io/badge/Android-Kotlin%20%2B%20Compose-3DDC84?logo=android&logoColor=white)](client-android)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white)](DOCKER.md)

[Website](https://covechat.dev) ·
[Live demo](https://demo.covechat.dev) ·
[Documentation](https://covechat.dev/docs/) ·
[Quick start](#quick-start) ·
[Releases](https://github.com/cove-suite/cove-chat/releases) ·
[Contributing](CONTRIBUTING.md)

<br />

<img src="docs/screenshots/hero.png" alt="Cove web client showing a channel conversation with replies, reactions, a pinned message and the member list" width="900" />

</div>

---

## What is Cove

Cove is a source-available, self-hosted alternative to Discord and Slack for private community and team chat. You run one small Go server, either as a single binary or with `docker compose up`, and the web, desktop and Android clients all connect to it. Accounts, message history, files and calls stay on hardware you control, and there is no telemetry.

Messages are encrypted in the client with AES-256-GCM and stored encrypted. Cove is server-trusted: the server manages channel keys, which keeps multi-device sign-in and recovery simple. For conversations the server must never be able to read, Whisper chats are end-to-end encrypted and never stored. See the [encryption model](https://covechat.dev/docs/security/encryption-model/) for exactly what the server can and cannot see.

<div align="center">
<img src="docs/screenshots/demo.webp" alt="Short demo: opening a chat, sending a message, reacting, seeing who read a message, switching theme and wallpaper, and a right-to-left layout" width="800" />
</div>

## Features

### Messaging

- Channels (public or private) and direct messages, with replies, edits, deletes, forwarding and @mentions (including `@everyone` and `@here`)
- Reactions with unicode and custom emoji, polls (single or multiple choice, public or anonymous, optional closing time), pinned messages and Saved Messages
- Scheduled messages, and drafts that follow you across devices
- Read receipts with a **Seen by** list in the message menu, typing indicators and presence (online, idle, do not disturb, invisible). Both can be switched off per account
- Message search, per-chat mute, pin and archive, friends and blocking
- Slow mode per channel (owners and admins are exempt) and optional per-channel message retention
- Link previews built on the sender's device, so neither the server nor the readers ever contact the linked site
- Emoji and sticker packs (six emoji styles, animated emoji, user-uploaded packs), GIF search (optional, needs a GIPHY key), voice notes and video messages
- Message reports for members and moderators

### Calls and media

- Group audio and video calls and screen sharing, through a WebRTC SFU built into the server, with an embedded STUN/TURN server
- An encrypted UDP media router for air-gapped networks, as an alternative to WebRTC
- File sharing with compression, encryption, thumbnails, image and video preview, and a configurable size limit

### Privacy and security

- AES-256-GCM message encryption in the client, Argon2id key derivation and an encrypted database
- **Whisper**: end-to-end encrypted, zero-persistence chats. Server admins can turn Whisper off for the whole server
- Tamper-evident audit log: hash-chained entries with in-app verification and export
- Roles (owner, admin, member), invite-only, open or closed registration, and self-hosted proof-of-work sign-up protection ([ALTCHA](https://altcha.org))
- Session management (see and end other sessions), rate limiting and CSRF protection
- Desktop app: session in the OS keystore, optional passcode lock

### Bots and automation

- Bot API over REST, with a WebSocket gateway and webhooks for events
- Slash commands, message buttons and reply keyboards
- Bot accounts with scoped installation into channels and DMs, created by admins or by all users depending on the server setting
- Sample bots in [`examples/`](examples/), including a Go bot and one backed by a local Ollama model
- Bots can create sub-bots through the Bot API, up to an admin-set limit per bot. Sub-bots carry a BOT badge and a "via @parent" tag
- Admins add ready-made bots from the [covechat.dev marketplace](https://covechat.dev/marketplace/) in Server admin > Marketplace. They run from simple rules on the server with no downloaded code, and a built-in list is used when the server is offline ([details](docs/marketplace.md))

### Self-hosting and administration

- One Go binary or a Docker image; BadgerDB by default or PostgreSQL, local or S3-compatible file storage
- Admin panel: server overview, registration mode and invites, whitelisted `config.toml` settings, admin roles, ownership transfer and server notices
- Encrypted backups and restore, data reset, one-click server updates (or upload a release file on a server without internet) and an optional restart button
- Message retention policies, optional Prometheus metrics and health endpoints
- Federation: talk to people on other Cove servers as `name@server`, with an allow list and signed requests (off by default)
- Clustering: run several nodes behind one address with Redis, PostgreSQL and S3 storage
- Push notifications for closed apps through Web Push and UnifiedPush, with no message text sent through third parties (off by default)
- Documented [REST API](docs/api-standard.md) with Swagger and a stable error and versioning contract

### Clients and platforms

- **Web** (React): the primary client, served as static files
- **Desktop** (Wails): Windows, macOS and Linux, with tray, notification popups, background auto-update with verified staging and rollback
- **Android** (Kotlin, Jetpack Compose): native client with voice and video messages, calls, Whisper and push through UnifiedPush

### Customisation

- Built-in themes in dark and light, plus a theme editor and `.covetheme` import and export ([format](docs/covetheme-format.md))
- Doodle chat wallpapers drawn in the colours of your theme
- Bubble or full-width row message layouts
- Standard or hand-drawn icon styles
- Layout direction setting (left to right or right to left), independent of the language

### Languages

- English, Persian, Arabic, Russian and Turkish in the web, desktop and Android apps and on the website, with full right-to-left layouts
- Documentation in English, Persian, Arabic, Russian and Turkish

## Screenshots

<table>
  <tr>
    <td align="center"><img src="docs/screenshots/chat.png" alt="A channel with a poll" width="440" /><br /><sub>Channels and polls</sub></td>
    <td align="center"><img src="docs/screenshots/calls.png" alt="A group call with three participants" width="440" /><br /><sub>Group calls</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/screenshots/conversations.png" alt="A direct message conversation next to the conversation list" width="440" /><br /><sub>Direct messages</sub></td>
    <td align="center"><img src="docs/screenshots/members.png" alt="Channel with the members panel open" width="440" /><br /><sub>Members and presence</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/screenshots/channel-settings.png" alt="Channel settings with retention and slow mode" width="440" /><br /><sub>Channel settings</sub></td>
    <td align="center"><img src="docs/screenshots/appearance.png" alt="Appearance settings with chat wallpapers" width="440" /><br /><sub>Themes and wallpapers</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/screenshots/light-chat.png" alt="The light theme" width="440" /><br /><sub>Light theme</sub></td>
    <td align="center"><img src="docs/screenshots/rtl.png" alt="Cove in Persian with a right-to-left layout" width="440" /><br /><sub>Persian, right-to-left</sub></td>
  </tr>
</table>

### Android

The Android app has the same channels, direct messages, polls and themes as the web client.

<table>
  <tr>
    <td align="center"><img src="docs/screenshots/android-conversations.png" alt="The Android conversation list with unread badges" width="240" /><br /><sub>Conversation list</sub></td>
    <td align="center"><img src="docs/screenshots/android-chat.png" alt="A channel on Android with replies, reactions, a pinned message and read ticks" width="240" /><br /><sub>Replies, reactions and read ticks</sub></td>
    <td align="center"><img src="docs/screenshots/android-poll.png" alt="A poll in a channel on Android" width="240" /><br /><sub>Polls</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/screenshots/android-members.png" alt="The member list of a channel on Android with online status" width="240" /><br /><sub>Members and presence</sub></td>
    <td align="center"><img src="docs/screenshots/android-appearance.png" alt="The Android appearance settings with theme choices" width="240" /><br /><sub>Themes</sub></td>
    <td align="center"><img src="docs/screenshots/android-light-chat.png" alt="A channel on Android in the light theme" width="240" /><br /><sub>Light theme</sub></td>
  </tr>
</table>

## Quick start

### Docker (recommended)

A ready-to-use setup with the server and the web client lives in [`examples/docker-compose/production`](examples/docker-compose/production/):

```bash
cd examples/docker-compose/production
docker compose up -d
```

Then open `http://localhost:3000`. The **first account you register becomes the server owner**. See the [quick start guide](https://covechat.dev/docs/getting-started/quick-start/) for the full walk-through, [DOCKER.md](DOCKER.md) for details, and [`examples/`](examples/) for more setups (reverse proxy, cluster, federation, bots).

### Binary

Download the server archive for your platform from the [releases page](https://github.com/cove-suite/cove-chat/releases), put a `config.toml` next to it (start from [`backend/config.toml.example`](backend/config.toml.example)) and run it. See [Run the binary](https://covechat.dev/docs/self-hosting/binary/) and [reverse proxy and TLS](https://covechat.dev/docs/self-hosting/reverse-proxy-tls/).

### Build from source

Requirements: Go 1.25+, Node.js with `corepack` (pnpm) and `make`.

```bash
make front/install   # install web dependencies
make dev-back        # backend in dev mode
make dev-front       # web client (Vite)
```

Run `make help` to list every target.

## Clients

| Client | Where to get it |
|---|---|
| Web | Served by your server's Docker setup, or [build it](client-web/) and host the static files |
| Desktop (Windows, macOS, Linux) | [Releases](https://github.com/cove-suite/cove-chat/releases); build with `make wails/build`, see [desktop build](docs/desktop-build.md) |
| Android | APK from [Releases](https://github.com/cove-suite/cove-chat/releases); build with `make android/install` |

On first launch, enter your server's address. See [connecting a client](https://covechat.dev/docs/clients/connect/). A public demo server is available at `demo.covechat.dev`.

## Documentation

| | |
|---|---|
| [Getting started](https://covechat.dev/docs/getting-started/quick-start/) | Docker in five minutes |
| [Self-hosting](https://covechat.dev/docs/self-hosting/docker/) | Docker, binary, reverse proxy, TLS, backups, clustering, federation |
| [Configuration](https://covechat.dev/docs/configuration/reference/) | Every `config.toml` key |
| [Administration](https://covechat.dev/docs/administration/admin-panel/) | Admin panel, audit log, updates, monitoring |
| [Security](https://covechat.dev/docs/security/encryption-model/) | Encryption model, Whisper, hardening checklist |
| [Bots](docs/bots-api.md) | Build integrations |
| [Bot marketplace](docs/marketplace.md) | Ready-made bots for admins |
| [API](https://covechat.dev/docs/api/rest/) | REST reference and the [API standard](docs/api-standard.md) |
| [UDP media protocol](docs/udp-media.md) | Air-gapped calling |

The documentation is available in English, Persian, Arabic, Russian and Turkish. See the [roadmap](https://covechat.dev/roadmap/) for what is planned and the [CHANGELOG](CHANGELOG.md) for release history.

## Repository layout

```
backend/            Go server (REST, WebSocket hub, WebRTC SFU, storage, federation, cluster)
client-web/         React, Vite and TypeScript web client
client-desktop/     Wails shell around the web client
client-android/     Kotlin and Jetpack Compose client
website/            Astro site and documentation (covechat.dev)
docs/               Protocol and design documents
examples/           Docker Compose setups and sample bots
```

## Contributing

Contributions are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md) and look for issues labelled `good first issue`. Contributions are accepted under the terms of the [license](LICENSE).

```bash
make test             # backend tests (race detector)
make lint             # golangci-lint
make front/typecheck  # web type check
make front/lint
make front/test
```

Please also read the [Code of Conduct](CODE_OF_CONDUCT.md). Documentation translations are welcome too; see the [translation guide](https://covechat.dev/docs/contributing/translations/).

The desktop screenshots and demo animation in this README are generated by [`scripts/capture-readme-media.mjs`](scripts/capture-readme-media.mjs), which seeds a scratch server with fictional data. The Android screenshots were taken from the debug app in an emulator against the same seeded data.

## Security

To report a vulnerability, follow [SECURITY.md](SECURITY.md) rather than opening a public issue. For hardening your own server, see the [hardening checklist](https://covechat.dev/docs/security/hardening-checklist/).

## Star history

<a href="https://star-history.com/#cove-suite/cove-chat&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=cove-suite/cove-chat&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=cove-suite/cove-chat&type=Date" />
    <img alt="Star history chart" src="https://api.star-history.com/svg?repos=cove-suite/cove-chat&type=Date" width="720" />
  </picture>
</a>

## License

Cove is **source-available and share-alike**, released under the [Cove Community License](LICENSE) © mjn. It is not "open source" in the OSI sense, because it limits who can use it.

- **Allowed, free:** individuals, families, communities, clubs and small teams. Run it, study it, modify it and share it.
- **Share-alike:** if you fork or change it and distribute it, or run your modified version for other people, you must publish your full source under this same license. No closed-source forks.
- **Not allowed without the creator's written permission:** reselling it or charging for access or hosting; use by large organizations (more than 200 people or USD 1M revenue/funding); use by governments, public agencies, military or state-owned entities.

Versions up to and including v0.11.4 were published under the MIT License and stay available under it. Third-party assets (emoji, fonts, libraries) keep their own licenses. To ask for permission, open a request through the [repository](https://github.com/cove-suite/cove-chat).
