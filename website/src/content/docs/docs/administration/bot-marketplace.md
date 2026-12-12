---
title: Bot marketplace
description: Add ready-made bots to your server from Server admin, what the five kinds do, why installing one is safe, and how to publish your own by pull request.
---

The Bot Marketplace is a list of ready-made bots published on [covechat.dev/marketplace](/marketplace/). An admin picks one in **Server admin > Marketplace**, adjusts a few settings and installs it. The bot appears as a normal bot account, with the BOT badge, owned by the admin who installed it.

## Install a bot

1. Open **Settings > Server admin > Marketplace** (web or Android). Only server admins see it.
2. Search or filter by category, then open a bot to read what it does.
3. Fill in its settings (the form has sensible defaults) and press **Install**.
4. Add the bot to the chats where it should work, the same way as any other bot. It only acts in chats it has been added to.

The same screen shows **Installed** and **Update available** badges. Open an installed bot to change its settings (**Save settings**), update it to a newer version, or remove it. Removing deletes the bot account and takes it out of every chat, so you are asked first.

Installing and removing bots, changing their settings and updating them are written to the [audit log](/docs/administration/audit-and-retention/).

## Who can find the bot

An installed bot is **listed** by default, so every member of the server can find it, open its profile and message it in a direct chat. The install dialog has a switch for this, **Anyone on this server can find and message this bot**, which is on by default.

- The owner and admins can change it later in the installed list. Moderators can only see it.
- Bots installed before this setting existed stay unlisted until an admin switches them on, which takes one click.
- Listing does not let channel admins add the bot to a chat. That still follows the usual rules: the bot's owner or a server admin, or a public bot.
- A disabled bot is never listed or messageable. Members see an unlisted bot as "not found".
- Listing and unlisting are written to the audit log (`bot.list` and `bot.unlist`).

## The five kinds of bot

| Kind | What it does |
| --- | --- |
| `commands` | Answers slash commands (and messages that start with `!` or `/`) with a fixed or random reply, or looks an answer up in a list you maintain (an FAQ). |
| `welcome` | Greets people when they join a chat. |
| `scheduled` | Posts a message at a time you choose (for example every weekday at 09:30), or on dates you list (birthdays). Honors a timezone. |
| `rss` | Posts new items of an RSS or Atom feed, at most a few per check. |
| `poll` | Starts a poll with the existing polls feature: `/poll Question \| Option 1 \| Option 2`. |

The starter bots are Welcome, Standup reminder, Dice and 8-ball, Newsfeed, Quick poll, FAQ and Birthdays.

## Why this is safe

- **No code is downloaded or run.** A marketplace bot is data: a list of commands, a message template and a settings form. Your server's built-in engine interprets it. There is nothing to sandbox because nothing from the internet executes.
- **Bots only reach what an ordinary bot can.** A marketplace bot has no token and no webhook. Its permissions are fixed by its kind (reading messages where it must see commands, sending messages, seeing members for welcomes) and it only acts in the chats it was added to. It is rate limited like any bot.
- **Feeds go through the same network guard as webhooks.** A newsfeed bot cannot be pointed at your internal network unless the owner allowed private webhook addresses in Settings.
- **The catalog can be signed.** Set `marketplace.public_key` and turn on `marketplace.require_signature`, and the server refuses any catalog that does not match the signature published next to it.
- **You stay in control.** An update never installs itself, a bot that needs a newer server than yours cannot be installed, and the owner can turn the whole marketplace off.

## Settings for the owner

| Setting | Meaning |
| --- | --- |
| `marketplace.enabled` | Turns the marketplace on or off (default on). Installed bots stop answering while it is off. |
| `marketplace.url` | Where the catalog is fetched from (default `https://covechat.dev/marketplace/v1/catalog.json`). Owner only. |
| `marketplace.require_signature` | Refuse a catalog without a valid signature (default off). Owner only. |
| `marketplace.public_key` | The base64 ed25519 key the signature is checked against. Owner only. |

The list is cached for an hour. If the website cannot be reached, the server shows the last list it could load, or the list that shipped with your version of the server, and says so at the top of the screen.

## Publish your own bot

Marketplace bots are published by pull request to the [Cove repository](https://github.com/cove-suite/cove-chat).

1. Add your avatar (a small square PNG, up to 512 px) next to `website/public/marketplace/v1/catalog.json`.
2. Add an entry to `catalog.json`: an `id` (reverse-DNS style, such as `com.example.greeter`), a `name`, a suggested `username`, `short` and `long` descriptions, an `author`, a semver `version`, a `category`, the `avatar` file name, the `min_server_version` it needs, its `kind` and its `definition`. Translations (`fa`, `ar`, `ru`, `tr`) are welcome but optional.
3. Describe the settings an admin may change in `definition.config` (types `string`, `text`, `number`, `select`, `channel` and `bool`, with defaults, limits and patterns). The server validates every install against this schema.
4. Run `node scripts/sync-marketplace-snapshot.mjs` so the copy built into the server matches, and run the backend tests. A test checks that your entry is valid and that the two copies are identical.
5. Open the pull request. The maintainer reviews the definition (it is only data) and signs the catalog when releasing it.

The full schema, the message template tokens and the signing steps are in [`docs/marketplace.md`](https://github.com/cove-suite/cove-chat/blob/main/docs/marketplace.md) in the repository.
