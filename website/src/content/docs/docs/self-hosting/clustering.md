---
title: Clustering
description: Run two or more Cove servers behind one address, sharing Redis, PostgreSQL and S3 storage.
---

Several Cove servers (nodes) can serve one community behind a load balancer. People on different nodes chat, see each
other online and call each other as on a single server, and the clients need no changes.

One server is still the default. Without `cluster.redis_url` Cove never connects to Redis and nothing on this page
applies.

## What you need

| Piece | Requirement |
|---|---|
| Cove | Two or more servers, all of the same version, one that includes clustering |
| PostgreSQL | One database for all nodes (`database.driver = "postgres"`) |
| Object storage | One S3-compatible bucket for all nodes (`storage.backend = "s3"`) |
| Redis | One server or one managed endpoint, reachable by all nodes. Redis Cluster (sharded mode) is not supported |
| Master password | The same value on every node |
| Load balancer | Passes WebSockets through and checks `/readyz` |
| Clocks | Synchronised (NTP), because messages from different nodes are ordered by time |

A node refuses to start if `redis_url` is set and the database or the storage is local to it. It also never generates a
master password in this mode.

To move an existing server onto PostgreSQL and S3, use `cove-server migrate-db` and `cove-server migrate-files`
before turning clustering on (see [Database and file storage](/docs/configuration/database-and-storage/)).

## Configuration

```toml title="config.toml (every node)"
[database]
driver = "postgres"

[storage]
backend = "s3"

[cluster]
redis_url = "redis://:password@redis.internal:6379/0"   # rediss:// for TLS
# node_id = "node1"   # unique per node; the host name by default
```

`COVE_REDIS_URL` overrides `redis_url`, which keeps the Redis password out of the file. Give every node the same
settings apart from `node_id` and, if they share a host, the ports.

Redis should not evict keys (`maxmemory-policy noeviction`, the Redis default): leases and throttle counters live
there. Nothing in it needs to be saved to disk.

## Ready-made setups

- **Docker Compose:** [`examples/docker-compose/cluster`](https://github.com/cove-suite/cove-chat/tree/main/examples/docker-compose/cluster)
  runs two nodes, PostgreSQL 17, Redis, SeaweedFS and Caddy.
- **Kubernetes:** [`deploy/helm/cove`](https://github.com/cove-suite/cove-chat/tree/main/deploy/helm/cove) is a basic Helm
  chart for the server and the web client. PostgreSQL, Redis and the bucket are yours to provide. Server pods use the
  host network, one per host, so that call media can reach them.

Behind a load balancer, set `server.trust_proxy_headers = true` only if the nodes cannot be reached directly, and make
the balancer overwrite `X-Real-IP` and remove `CF-Connecting-IP` when it did not set them itself. No sticky sessions are
needed.

## What is shared

- **Live events** (messages, presence, read state, calls, bot events) travel between the nodes through Redis
  publish/subscribe. Cove encrypts them with a key derived from the master password, so someone who can read Redis sees
  no message text or tokens. Whisper messages only ever pass through publish/subscribe and are never stored there.
- **Sign-ins** work on every node. Signing out, ending a device or changing a password takes effect everywhere.
- **Rate limits and sign-in lockouts** count attempts across all nodes.
- **Settings changed in the admin panel** are stored in the database and apply to every node at once. They override
  `config.toml` for as long as the server runs in a cluster. If you leave the cluster, `config.toml` applies again, so
  copy those changes into it first.
- **Background work** (message retention, clean-up, update notices) runs on one node, the leader. Another takes over
  if it stops.

## Calls

The media of one call stays on one node. People connected elsewhere are relayed to it, and their client receives that
node's media address. So every node that hosts calls needs its own reachable UDP address:

- With `voice.mode = "webrtc"`, give each node its own `voice.public_ip` (or leave `auto`), and open its UDP port range
  and TURN port. Nodes on one host need different ranges and TURN ports. A node with `cluster.media = false` hosts no
  calls and only relays their signalling.
- With `voice.mode = "raw_udp"`, clients send media to the address they use for the server, so **exactly one** node may
  host calls: set `cluster.media = false` on all others, give all nodes the same `server.udp_port`, and forward that UDP
  port from the public address to the media node. If that node stops, calls are unavailable until it is back.

If the node hosting a call stops cleanly, its calls end and can be joined again at once. If it crashes, they can be
joined again on another node after about 15 seconds. People in the call have to rejoin in both cases.

## When Redis is unreachable

- `/readyz` answers 503 on the nodes that lost it, so a load balancer stops sending them new requests. With one shared
  Redis that means all of them.
- Connections that are already open stay open, but events only reach people on the same node. Messages are stored and
  appear when a client loads the history again.
- Rate limits and lockouts are still enforced by each node on its own.
- Calls in progress continue; new calls cannot be started.
- If only one node loses Redis, it keeps its calls while the others treat it as gone: someone elsewhere can start a
  second call in the same channel, and the two stay separate until the node reconnects and ends its own.
- A sign-out is refused at once by the API of every node, but a socket open on another node closes within 30 seconds.

The nodes reconnect and resubscribe by themselves.

## Limits

- Restore, reset, deleting the server, self-update, update upload and restart from the admin panel are refused. The
  buttons are still shown. Do these through your deployment, or run one node without `redis_url` for them. Backups work
  on any node.
- Settings that need a restart cannot be changed in the panel. Edit `config.toml` on every node and restart them.
- After a node crashes, its users are shown as online for up to about half a minute.
- Update by replacing every node with the same version. Do not leave mixed versions running.
- Upgrade all nodes together: stop every node, upgrade them, then start them. This release keeps a per-channel member
  index next to the membership rows, and the first node to start builds it once. A node still running an older version
  adds members without index entries, and the new nodes then do not see those members (they miss messages, bot
  events and member lists). There is no command to rebuild the index by hand; if it was ever left incomplete, restoring
  a backup rebuilds it.
- Webhook deliveries waiting for a retry are held by the node that queued them and are lost if it stops, as on a
  single server.
- One Redis and one PostgreSQL: their availability is the availability of the cluster. Use managed or replicated
  services if that is not enough.
- Redis is trusted not to drop, repeat or reorder events. Encryption hides their content but cannot stop someone with
  write access to Redis from replaying one. Protect it with a password, a private network and TLS across hosts.
- This is not federation: all nodes are one server with one database.
