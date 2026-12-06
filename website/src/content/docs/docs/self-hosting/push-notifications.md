---
title: Push notifications
description: Wake people's phones and browsers when a message arrives and the app is closed, with Web Push and UnifiedPush, without sending message text through anyone else's servers.
---

Push notifications tell a person's device that something new arrived while Cove is closed. They are **off by default**.
When you turn them on, the server sends a tiny, encrypted wake-up through the push service the person's own browser or
phone uses. The device then opens its normal connection to your server, fetches the new message, decrypts it with the
channel key it holds, and shows the notification itself.

## What a push contains

A push never carries message text, a sender name, a chat name or a file name. The whole body is:

```json
{ "type": "message", "channel_id": "…", "message_id": "…", "unread": 3 }
```

- `type` is always `message` for now.
- `channel_id` and `message_id` are the opaque ids Cove already uses in its URLs. `message_id` can be left out.
- `unread` is a hint of how many new messages the person has in that chat, so one push can stand for a burst.

The body is end-to-end encrypted to the device with the Web Push scheme (RFC 8291) before it leaves your server, so the
push service that carries it only sees an opaque blob, its size class and when it was sent. It is the same trade-off every
Web Push and UnifiedPush app makes: the push service can tell that *some* wake-up happened for a device, never what it
was about.

Other limits that keep it private:

- Only people who are **offline** are woken. Someone with the app open or a live connection gets the message over that
  connection as usual.
- Chats a person muted stay silent, except for a direct @mention. `@everyone` and `@here` follow the mute unless the
  person turned on "Notify for @everyone in muted chats".
- At most one push per person per chat is sent every 10 seconds. Messages that arrive in between are folded into one
  trailing push that carries the unread count.
- Pushes are queued off the message path, so a slow or broken push service can never delay a chat. If the queue is full,
  the wake-up is dropped, never the message.
- Failures are retried with growing delays (up to 4 attempts) only for server errors and timeouts. A `404` or `410`
  from the push service means the subscription is gone and it is deleted.
- The server never writes push endpoints or keys to its log.
- A subscription belongs to one session. It is deleted when that session ends: logout, "terminate session", "terminate
  all others", password change or expiry.

## Turn it on

Add this to `config.toml` and restart:

```toml
[push]
enabled = true
```

That is all for the usual case. On the first start the server generates a **VAPID** key pair (the identity it uses
with Web Push services), encrypts the private half with a key derived from `security.master_password` and stores it in the database. Leave
`vapid_public_key` and `vapid_private_key` empty to keep it that way, and the key survives restarts and moves with your
backups. To use your own pair instead, put both in the file (the public key is the 87-character base64url form of the
uncompressed P-256 point). If you change the key, every device registers again automatically the next time it opens
the app.

| Key | Default | Meaning |
| --- | --- | --- |
| `enabled` | `false` | Turns push on. Needs a restart. |
| `vapid_public_key`, `vapid_private_key` | empty | Your own VAPID pair; leave empty to generate and keep one. |
| `subscriber` | `https://<server.domain>` | Contact URL or `mailto:` address placed in the VAPID token, so a push service operator can reach you. |
| `allow_private_endpoints` | `false` | Lets the server push to private-network addresses. See below. |

The public key is published in `GET /api/server-info` as `push.vapid_public_key`, together with `push.unified_push`.
Clients read it from there; there is nothing to copy to them.

## Browsers (Web Push)

In **Settings > Notifications** the web app shows a **Push notifications** switch when the server has push on. Turning
it on asks the browser for permission and registers a service worker (`/cove-sw.js`). While the tab is closed, the
browser's push service wakes that worker, which shows a generic "New message" notification. Because channel keys live
only in memory while Cove is open, the worker cannot decrypt anything and so cannot show text, which keeps the content
away from the browser vendor's infrastructure too. Clicking the notification opens the chat. If Cove is already open and
focused, no notification is shown.

Requirements:

- The site must be served over **HTTPS** (a browser only allows service workers and push on a secure context;
  `localhost` is exempt for testing).
- `/cove-sw.js` must be served from the root of the site, with its own `Cache-Control: no-cache` so browsers see a
  new version at once. The bundled `nginx.conf` of the web image already does this. If you put another reverse proxy in
  front, do not cache that one file and do not rewrite it.
- Your server needs **outbound HTTPS** to the push services the browsers use (for example `fcm.googleapis.com`,
  `updates.push.services.mozilla.com`, `*.push.apple.com`, `*.notify.windows.com`). No inbound port is added.
- The desktop app does not use Web Push; it keeps its own connection.

## Android (UnifiedPush)

[UnifiedPush](https://unifiedpush.org) lets the user choose who delivers their wake-ups: a distributor app such as ntfy
or Nextcloud Push on the phone, talking to a push server the user picks (a public one or their own). Cove for Android
has no Google services in it, so this is how it avoids keeping a connection open all day.

Under **Settings > Notifications**, the "Notify me when Cove is closed" switch has a **Background connection** choice:

- **Automatic** (default): use UnifiedPush when this server has push on and a distributor is installed, otherwise fall
  back to the persistent connection.
- **UnifiedPush**: same, but the choice is explicit.
- **Persistent connection**: the old behaviour. A foreground service holds the socket open (with its quiet
  notification). It works with no push service at all and uses more battery.

The persistent connection keeps running until the server confirms the device's push registration, so nothing is missed
while switching, and then it is stopped. If the server refuses the device's endpoint (see below), or the distributor
drops the registration, the app returns to the persistent connection by itself.

**Incoming calls:** a push only carries the message wake-up, not a ringing call. While UnifiedPush is the only background
mode, an incoming call does not ring on a closed app. Choose **Persistent connection** if you need calls to ring
when Cove is closed.

### Endpoint safety (SSRF)

A UnifiedPush endpoint is an address the **device** supplies, and your server will POST to it. To stop someone using
that to make your server call internal services, the server only accepts endpoints that:

- use `https` (no plain `http`, no credentials in the URL, at most 2048 characters), and
- resolve to a **public** address. Loopback, private ranges, link-local addresses and cloud metadata addresses
  (such as `169.254.169.254`) are refused when the connection is made, so a name that later points inside your
  network is blocked too. Redirects are never followed.

If your UnifiedPush server runs on your own network (for example an ntfy on `10.0.0.5` behind your VPN), set
`allow_private_endpoints = true`. That turns the address check off, so use it only when the people who can register are
people you trust.

## Reverse proxy notes

- Nothing special is needed for the API: `POST`/`DELETE /api/push/subscriptions` are ordinary authenticated calls
  (cookie session with the CSRF header on the web, Bearer token in the Android app).
- Keep `/cove-sw.js` un-cached and at the root (see above). Browsers also re-check the worker file themselves at
  least once a day.
- Outbound firewalls must let the server reach the push services over port 443. A proxy for outbound traffic is not
  used for pushes; if your network forces one, push will not work until it is allowed directly.
- With several nodes (clustering), the node that receives a message sends its pushes. Who counts as "offline" is decided across the whole
  cluster, so a person connected to any node is not woken.

## What is not included

- **Firebase Cloud Messaging (FCM) for Android.** It would send wake-ups through Google. It is not built, because the
  UnifiedPush route already works without Google services. A future version may add it as an optional extra.
- **Desktop push.** The desktop app keeps its own connection.
- **Message text in notifications on the web while closed.** Not possible without giving the browser vendor the keys.
  The notification is generic by design.

## For developers

The endpoints are listed in the [REST API](/docs/api/rest/) reference under `push`. A subscription is
`{ "provider": "webpush" | "unifiedpush", "endpoint": "https://…", "keys": { "p256dh": "…", "auth": "…" }, "notify_all_in_muted": false }`,
one per session; a second `POST` from the same session replaces it. `keys` is required for `webpush`, optional for
`unifiedpush` (without keys the server sends the plain JSON body, which only works with a distributor you run
yourself). `GET /api/push/subscriptions` returns `{ "subscribed", "provider", "notify_all_in_muted" }` and never echoes
the endpoint back. All three answer `404 apiErrors.push_disabled` while the feature is off.
