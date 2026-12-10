# Cove cluster: two nodes

Two Cove servers behind Caddy, sharing PostgreSQL 17, Redis and an S3 bucket served by SeaweedFS.

```sh
cp .env.example .env     # replace every value
docker compose up -d
```

Cove is then on port 8080. For a real deployment set `COVE_PUBLIC_URL` and `COVE_SITE_ADDRESS` in `.env`, and
`server.frontend_origin` and `server.domain` in both `config.node*.toml` files.

The images must be from a release that includes clustering. An older server ignores `[cluster]`, and the two nodes would
run without knowing of each other. To build the server from this checkout:

```sh
docker build -t covechat-server:local ../../../backend    # then COVE_IMAGE=covechat-server:local in .env
```

## Ports

| Port | Used for |
|---|---|
| 8080, 8443 | Web client, API and WebSockets (Caddy) |
| 3478/udp, 50000-50049/udp | Calls hosted by node1 |
| 3479/udp, 50050-50099/udp | Calls hosted by node2 |

## Smoke test

From the repository root:

```sh
docker build -t covechat-server:local backend && bash examples/docker-compose/cluster/smoke.sh
```

It starts the setup with throwaway secrets on 127.0.0.1, signs in on one node, receives on the other, joins from node2
a call hosted on node1 (checking that the media address offered is node1's), and removes everything again. It does not
send audio or video.

What clustering does and does not do is described on the Clustering page of the documentation
(`website/src/content/docs/docs/self-hosting/clustering.md`).
