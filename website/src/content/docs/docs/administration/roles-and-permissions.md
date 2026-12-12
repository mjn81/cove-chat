---
title: Roles and permissions
description: Server roles, channel roles and how access is enforced.
---

There are two independent role systems.

## Server roles

`owner`, `admin`, `moderator` or none, from most to least power. They gate the admin panel and the `/api/admin/*` routes. See [Admin panel](../admin-panel/) for what each role can do, and [Uploaded bots](../uploaded-bots/) for bot installs.

- **Owner:** everything.
- **Admin:** everything a moderator can do, plus installing and managing bots. Can make or remove moderators.
- **Moderator:** day-to-day server management, without installing or changing bots.

The owner can make or remove admins and moderators. The server checks the role on every request. An app that does not know the moderator role treats it as no staff rights or shows the panel read-only; the server refuses anything not allowed.

## Channel roles

| Role | Value | Typical rights |
|---|---|---|
| Member | 0 | Read and post in the channel |
| Admin | 10 | Manage members and channel settings |
| Owner | 20 | Everything in the channel, including changing roles |

## Access tiers

Every API route belongs to exactly one tier, and the access level is listed per endpoint in the [REST API reference](../../api/rest/).

| Tier | Requirement |
|---|---|
| Public | None (version, register, login only) |
| Authenticated | Valid session cookie (plus CSRF token on mutations) or Bearer token |
| Channel Member | Membership of the channel in the path |
| Channel Admin / Owner | Channel role check on top of membership |
| Server Staff (moderator, admin, owner) | Server role check, re-read from the database each request |

Failures return `401` for missing or invalid authentication and `403` for insufficient access. WebSocket and call signaling messages apply the same checks as their REST equivalents.
