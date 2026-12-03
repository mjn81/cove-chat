---
title: Monitoring and logs
description: Reading the server log and checking that a Cove instance is healthy.
---

## Logs

The server writes structured log lines to standard output. Secrets, tokens, keys, passwords and message bodies are never logged; entries reference IDs instead.

- Docker: `docker compose logs -f backend`
- systemd: `journalctl -u cove -f`

Set `NO_COLOR=1` to disable ANSI colors in captured logs. Development mode (`GO_ENV=development`) adds extra detail.

## Recovering from a damaged database

A power loss or a killed process can leave one of the database's table files (`data/db/main/*.sst`) filled with zeros. The server then refuses to start and the log says `table file 000011.sst is damaged (it contains only zeros)`.

By default the server repairs this itself on the next start (`auto_repair = true` under `[database]`): it keeps running, and the owner and admins get a message from the Cove account saying which files were dropped and where the original copy is. Set `auto_repair = false` if you would rather it stop and let you decide.

To do it by hand, stop the server and run one command. It drops only the damaged file, keeps a full copy of the original next to it, and leaves every other record and the encryption keys as they were:

```bash
./cove-server repair
```

With Docker:

```bash
docker compose stop backend
docker compose run --rm backend ./cove-server repair
docker compose up -d
```

Whatever lived only in the damaged file, usually the most recent changes, is lost. If you have an admin-panel backup and need those records back, restore it afterwards with `COVE_BACKUP_PASSPHRASE=... ./cove-server restore <file> --force`. A healthy database is reported as such and not touched.

## Health checks and metrics

Three operational endpoints need no session and are meant for load balancers, Kubernetes probes and monitoring:

| Endpoint | Answers |
| --- | --- |
| `GET /healthz` | `200` while the process runs (liveness). |
| `GET /readyz` | `200` when a trivial database read and a storage check succeed. `503` while the server is shutting down or a check fails (readiness). |
| `GET /metrics` | Prometheus text format. Off by default: `404` until you enable it. |

```bash
curl -fsS https://chat.example.com/healthz
curl -fsS https://chat.example.com/readyz
```

`GET /api/version` is also public and still works as a simple probe.

### Prometheus metrics

Enable the endpoint in `config.toml`. When `token` is set, scrapers must send `Authorization: Bearer <token>`:

```toml
[metrics]
enabled = true
token = "a-long-random-string"
```

A matching scrape job:

```yaml
scrape_configs:
  - job_name: cove
    authorization:
      credentials: a-long-random-string
    static_configs:
      - targets: ["chat.example.com:443"]
    scheme: https
```

The endpoint exposes counts only, never message content or personal data:

- `cove_ws_connections`: open WebSocket connections.
- `cove_messages_sent_total`: messages stored since the process started.
- `cove_call_rooms` and `cove_call_participants`: active calls and the people in them.
- `cove_sfu_*`: joins, rejected joins, published tracks and packets and bytes relayed by the WebRTC call server.
- `cove_udpmedia_packets_total{outcome}`: packets seen by the encrypted UDP media router (air-gapped mode), by outcome.
- `go_*` and `process_*`: Go runtime and process metrics.

Keep `/metrics` on a private network or restrict it in your [reverse proxy](/docs/self-hosting/reverse-proxy-tls/), and set a token when it is reachable from elsewhere.

## Things worth watching

- Disk usage of `data/` (uploads grow over time)
- Free UDP ports and bandwidth during busy calls
- Repeated `429` responses, which mean `rate_limit` is being hit
- Server restarts after upgrades or config edits
