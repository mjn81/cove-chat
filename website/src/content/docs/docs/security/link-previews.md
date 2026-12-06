---
title: Link previews
description: How Cove shows a title, description and picture under a link without the server or the other members ever learning or visiting it, and the one optional setting that changes that.
---

When you send a message whose first link has a preview, the people reading it see a small card: the site name, the page title, a short description and a thumbnail. Cove builds that card so that **the server never learns which links you share** and **the other members never contact the site**.

## How it works

1. **Your app builds the preview before sending.** It fetches the page itself, reads only the `<head>` (OpenGraph, Twitter card, title and description) and shrinks the picture to a small JPEG (at most about 100 KB).
2. **The preview travels inside the encrypted message.** Title, description (at most 300 characters), site name, link and the picture are encrypted with the chat's key, exactly like the message text. The thumbnail is uploaded as an encrypted file. The server stores an opaque blob and cannot read either.
3. **Readers draw the card from what they decrypt.** They never fetch the link, so a site cannot see their IP address just because a message mentioned it. Opening the card opens the link with `noopener noreferrer nofollow`.

Only the **first link** of a message gets a preview. Whisper rooms never get one. Older apps that do not know previews simply ignore the extra data and show the message as before.

## Where the page is fetched

| App | How the page is fetched | What the server sees |
| --- | --- | --- |
| Desktop and Android | On your own device, by the app itself | Nothing |
| Web browser | Browsers cannot fetch other sites' pages, so the web app asks your server (`POST /api/link-preview`), **only if the admin turned that on** | The link, only if enabled |
| Web browser, option off (default) | Not fetched; the message is sent without a preview | Nothing |

Every fetch, on the device or on the server, is limited the same way: `http` and `https` only, at most 1 MB read, 5 seconds, at most 3 redirects (each one re-checked), no cookies, a generic `User-Agent`, and **no connection to private, loopback, link-local, multicast or cloud-metadata addresses**. The address check happens on the IP that is actually connected to, so a name that changes its answer between lookups (DNS rebinding) cannot reach your network.

## Turning the server fetch on

It is **off by default**, because enabling it means the server sees every link a web user previews. It never logs them, keeps results only in memory for a few minutes and limits each account to 20 previews a minute. To enable it, add this to `config.toml` and restart:

```toml
[link_preview]
enabled = true
rate_per_minute = 20
```

`GET /api/server-info` then reports `"link_preview": true` so the web app knows it may call the endpoint. With it off the endpoint answers `404` and the web app just sends messages without previews. Desktop and Android users are not affected either way.

## Your control

- **Settings > Privacy > Generate link previews** (on by default) switches previews off for that device. Nothing is fetched while it is off.
- The small **x** on the preview chip above the message box drops the preview for that one message.
