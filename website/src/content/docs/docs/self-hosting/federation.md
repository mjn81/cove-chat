---
title: Federation
description: Let people on your Cove server talk to people on other Cove servers, in direct messages and shared channels, with an allow list and signed requests.
---

Federation lets a person on your server talk to people on other Cove servers, in direct messages and in shared
channels. They are written as
`name@server`, for example `aya@chat.partner.edu.tr` (a leading `@` is accepted too). Each server keeps its own
accounts, database and master password.

It is **off by default**. While it is off, Cove makes no federation key, answers no federation request (a request to a federation address, or for the server document, gets a 404 with
the reason `federation_disabled`, so a server that tries to reach you gives up at once instead of retrying for days;
this does reveal that the server speaks Cove federation) and contacts no
other server.

## What crosses servers

- **Direct messages** between one person on your server and one on another: text, files, voice and video messages,
  with edits and deletes.
- **Shared channels**: a group channel with people from other servers in it, with the same kinds of message.
- **Profiles** of the people who write to each other: name, profile picture, status line and banner colour.

Nothing else does. Calls, Whisper, bots, stickers and friend requests stay inside one server. Whisper is never sent to
another server, so end-to-end encrypted calls and messages stay between the devices that take part in them.

The web, desktop and Android apps can write to `name@server`. Adding someone from another server to a channel is done
in the web or desktop app.

## Federated channels

The server where a channel was created is its **home**. The home keeps the member list, the roles, the channel key
and the retention. To share a channel, an admin of it opens **Channel settings**, types `name@server` under **Add
members** and picks the person. The channel's header then says how many servers it is shared with.

The other server makes a **mirror** of the channel for its member: same name, same messages from then on, and the
home's domain shown in the header. What a member of a mirror writes goes to the home, which stores it, orders it and
passes it on to every other server with a member in the channel. Nobody's server talks to a third server for it.

- A member from another server is always a plain member. They cannot be made admin, add people, or change anything
  about the channel.
- They can **leave** at any time. Admins of the home can remove them. A deleted or removed membership closes that
  member's mirror; the other members on their server keep theirs.
- An invitation is refused if the person has blocked the inviter, accepts messages only from friends or from nobody,
  or is already in 50 channels of your server. The membership is then undone and the channel's admins are told.
- Inside a shared channel, as inside any channel, blocking someone does not hide what they write there.
- The home's retention applies to the mirrors too, within each server's own rules, and a message the home deletes or
  purges is deleted from every mirror.
- A channel with a bot in it cannot be shared, and bots cannot be added to a shared channel.
- Members of a third server are shown as `name@their-server` on the say-so of the home. Your server has not checked
  this with their server, so they cannot be messaged directly from that entry; look them up by their address instead.

## What you need

| Piece | Requirement |
|---|---|
| Domain | A public name for your server (`server.domain`), no IP address and no `localhost` |
| Certificate | Publicly trusted TLS for that domain. Cove uses the system's trusted certificate authorities and has no setting for a private one |
| Proxy | Forwards `/fed/*` and `/.well-known/cove/*` to the server, besides `/api/*` and `/ws` (see [Reverse proxy and TLS](/docs/self-hosting/reverse-proxy-tls/)) |
| Outbound access | The server connects to other servers over HTTPS (port 443, or the port in their address) |
| Clocks | Synchronised (NTP): requests are refused when they are more than five minutes old or ahead |

Cove refuses to start with federation enabled and no public domain name.

## Configuration

```toml title="config.toml"
[federation]
enabled = true
mode = "allowlist"              # only the servers in `allow`; "open" allows every server not in `deny`
allow = ["chat.partner.edu.tr"]
deny = []
```

Both servers must allow each other. With `mode = "allowlist"` nothing is sent to, or accepted from, a server that is
not in `allow`.

| Key | Meaning |
|---|---|
| `enabled` | Switches federation on. Off: no key, no route, no connection |
| `mode` | `allowlist` (default) or `open` |
| `allow` | Servers you federate with, in `allowlist` mode. A subdomain must be listed on its own |
| `deny` | Servers that are never federated with, in either mode |
| `domain` | The name other servers know you by. Default: `server.domain`. Do not change it once others know it |
| `api_url` | Where other servers reach you. Default: `https://<domain>`. Its host must be your domain or a subdomain of it |
| `allow_private_networks` | Lets other servers resolve to private addresses, for servers inside one organisation's network. Loopback and link-local addresses stay refused |
| `client_cert_file`, `client_key_file` | Optional certificate and key (PEM, relative to `config.toml`) shown to other servers that require mutual TLS |

`enabled`, `mode`, `allow` and `deny` can be changed live in **Admin > Settings > Federation** (owner only). The
other keys are set in the file and need a restart. Federation actions go to the
[audit log](/docs/administration/audit-and-retention/), as do refused requests (at most one entry per ten minutes for
each server and reason).

To check that your server publishes its key:

```sh
curl https://chat.example.org/.well-known/cove/server
```

## Admin panel

**Admin > Federation** shows every server yours has talked to: its status, key ID, version, last contact, last error
and how many messages wait for it.

- **Pause** stops all exchange with that server at once. Messages for it wait and are sent when it is resumed.
- **Remove** also forgets its key and gives up on the messages waiting for it. A removed server stays refused until it
  is resumed, and its key is pinned anew on the next contact.
- **Resume** and **accept a new key** need the owner and their password.

An owner can also change `enabled`, `mode`, `allow` and `deny` under **Admin > Settings > Federation**. Pausing and
removing take effect at once, on every server of a cluster.

## How servers trust each other

- Each server makes two keys when federation is first switched on: one to sign requests and one to wrap conversation
  keys. They are stored encrypted with the master password. Losing the master password or resetting the server means
  a new key, and every server you federate with then has to accept it.
- `/.well-known/cove/server` is public. It shows the domain, the address, the public keys and the Cove version.
- The first time your server contacts a domain, it reads that document over TLS and pins the public key. This is trust
  on first use, as for SSH: the certificate authority for the domain is what proves the key belongs to it.
- If a server later presents a different key, nothing is exchanged with it until an owner accepts the new key.
- Every request between servers is signed (HTTP Message Signatures, RFC 9421). The signature covers the method, the
  path, the date, a digest of the body and the server it is meant for. A request is refused when it is older or more
  than five minutes ahead, was signed for another server, or was seen before.
- A server can only act for people of its own domain, only inside conversations its own people take part in, and it
  can only edit or delete what its own people sent. Whatever a request says about its sender is ignored; the signing
  key decides.

You trust a server you allow to say truthfully who its users are.

### Mutual TLS (optional)

Signed requests are what identify a server; a client certificate adds a second check at the network edge. To present
one, set `client_cert_file` and `client_key_file`. To require one from others, configure your reverse proxy to verify
client certificates for `/fed/*` against the certificate authorities of your peers: Cove itself does not check incoming
certificates. `/.well-known/cove/server` and your users' own connections must stay reachable without one.

## What the other server's operator can read

Cove's messages are encrypted in storage, and in transit, with a conversation key that the server holds. This does
not change across servers: the server that starts the conversation makes the key and sends it to the other one,
wrapped for it. So:

- **The operators of both servers can read the direct messages between their users**, and the files sent in them,
  exactly as the operator of one server can today. Whisper is the only form of message they cannot read.
- Both servers learn **who talks to whom and when**, and see edits and deletes.
- Your server gives the other one the **profile** of your user in the conversation. It also answers questions about
  your other users by name, but only for people who accept direct messages from everyone. Someone who accepts them
  only from friends, or from nobody, cannot be written to from another server, and their profile is not given out.
- **Files are copied** to the other server. Its storage limits, retention and backups apply to its copy.

For a shared channel, **the operator of every server with a member in it can read the channel** from the time that
member joined, including what people of third servers write, and sees the channel's name, description and member
names. You trust the home to say truthfully who wrote what.

If direct messages must stay private from every operator, use Whisper for them.

## Delivery

A message to another server shows how far it got:

- **Pending**: the other server has not accepted it yet. It is stored and sent again, with growing delays, for up to
  seven days.
- **Delivered**: the other server has stored it. This says nothing about whether the person has read it.
- **Failed**, with a reason: the person blocked the sender, does not accept the message, the server was removed or the
  message waited too long.

The other server being down never stops your users from sending. A message and its later edits and deletes always
arrive in order and never twice.

## Limits

- Blocking works across servers: your server refuses everything from a person your user has blocked.
- People on other servers always show as offline. Presence, typing and read receipts are not shared.
- Deleting the conversation offers only "for you". The other server keeps its own copy.
- A person on another server cannot sign in to your server, be a friend, or be anything but a plain member of a
  channel that was shared with them. They cannot join one by invite link.
- Your retention settings apply to the copies on your server. In a direct message, purging old messages on one server
  does not delete them on the other; deleting a message does. A shared channel follows its home, as above.
- A mirror of a channel holds only what was sent since its member joined.
- Once federation is on, new usernames cannot contain `@`. Existing ones that do simply cannot be written to from
  other servers; the log says how many there are when federation starts.
- Files are accepted up to your own upload limits. At most 10,000 accounts are remembered from one server.
- Federation can be switched off at any time. Sending in a conversation with another server is then refused, and
  what still waits is sent when it is on again.
- If both people open the conversation at about the same time, before the first message arrives, two conversations can
  appear. Writing in either works.
- If the server stops in the moment between saving a message and queueing it, that message stays "pending" until it is
  edited or deleted.
- In `open` mode any server can ask to federate. Each unknown one makes your server read its document once. Leave
  `mode` at `allowlist` unless you have a reason not to.

## Ready-made setup

[`examples/docker-compose/federation`](https://github.com/cove-suite/cove-chat/tree/main/examples/docker-compose/federation)
runs two servers on one machine, `a.fed.test` and `b.fed.test`, behind Caddy. It is a demonstration: its names and
certificates exist only inside Docker, which is why it sets `allow_private_networks = true`. A server on the internet
needs none of that.

Federation works together with [clustering](/docs/self-hosting/clustering/): the nodes act as one server, any of them
receives, and one delivers.
