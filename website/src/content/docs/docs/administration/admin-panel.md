---
title: Admin panel
description: Owner, admin and moderator tools for managing a Cove server from the web client.
---

Owners, admins and moderators see a **Server admin** tab in Settings. The panel is optional: everything it does can also be done by editing `config.toml`.

## Who sees it

| Role | How you get it | Can do |
|---|---|---|
| **Owner** | First account on a fresh server, or `admin.owner_username` recovery | Everything below, plus manage admins, backups, reset, delete and transfer ownership |
| **Admin** | Granted by the owner | Everything a moderator can do, plus installing and managing every kind of bot, the bots settings, and making or removing moderators |
| **Moderator** | Granted by the owner or an admin | Overview, registration mode, invites, non-sensitive settings, audit log. Sees the bot lists read-only and can switch off a misbehaving uploaded bot |
| Everyone else | | Nothing. Every `/api/admin/*` route returns 403 |

Roles are checked on the server on every request. Changing a role takes effect immediately. The owner manages roles in **Server admin > Team**, which lists the staff with their role. Admins can make or remove moderators, but not admins or the owner.

| Action | Member | Moderator | Admin | Owner |
|---|---|---|---|---|
| Use the admin panel | no | yes | yes | yes |
| Registration, invites, non-sensitive settings, audit log | no | yes | yes | yes |
| See bots (read-only) and switch off an uploaded bot | no | yes | yes | yes |
| Install, update, configure, remove and create bots, bots settings | no | no | yes | yes |
| Make or remove moderators | no | no | yes | yes |
| Make or remove admins, transfer ownership | no | no | no | yes |
| Backup, restore, reset, delete, updates and restart, owner-only settings, server notices | no | no | no | yes |

## After an upgrade

On the first start after upgrading to the version that introduced moderators, every existing admin becomes a moderator. This happens exactly once; promotions made later are never undone. The owner then promotes the people who should install bots back to admin in **Server admin > Team**. The audit log records the change as a system event, `roles.migrated`. When ownership is transferred, the old owner becomes an admin.

## What it can do

- **Registration:** switch between open, invite-only and closed, and create invitation codes.
- **Settings:** edit a whitelist of `config.toml` keys. Comments in the file are preserved and a `.bak` of the previous file is kept. Secrets are never shown. Network and session-security keys are owner-only.
- **Audit log:** recent admin actions.
- **Server update:** see when a new release is out and, as the owner, install it with one click, or upload a release file on a server without internet. Admins and moderators are also told when a release appears. See [Server updates](/docs/administration/updates/).
- **Owner tools:** download an encrypted backup, reset data (keeps the owner account), delete the server, add or remove admins and moderators. Each asks for the owner's password again; reset and delete also require typing a confirmation.

## Recovering a lost owner login

Set `admin.owner_username = "name"` in `config.toml` and restart. See [Backups and restore](../../self-hosting/backups-restore/).
