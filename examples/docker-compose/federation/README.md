# Cove federation: two servers on one machine

Two independent Cove servers, `a.fed.test` and `b.fed.test`, each with its own database, accounts and master password,
and each allowing the other. Caddy gives them names and certificates that exist only on the Docker network.

From this checkout (released images may not include federation yet):

```sh
docker build -t covechat-server:local ../../../backend
docker build -t covechat-webclient:local ../../../client-web
export COVE_MASTER_PASSWORD_A=$(openssl rand -hex 24) COVE_MASTER_PASSWORD_B=$(openssl rand -hex 24)
docker compose --profile web up -d
```

Open <http://a.localhost:8080> and <http://b.localhost:8080>, make an account on each, then press Ctrl+K on one and
type the other as `name@b.fed.test` (or `name@a.fed.test`). The first account of each server is its owner and finds the
peers under Settings, Admin, Federation.

Keep the two passwords if you want to start the same data again; `docker compose down -v` removes everything.

## Smoke test

From the repository root:

```sh
docker build -t covechat-server:local backend && bash examples/docker-compose/federation/smoke.sh
```

It starts the two servers with throwaway secrets on 127.0.0.1, sends a direct message and a file from one to the other,
replies, edits and deletes, and removes everything again.

## This is a demonstration

`allow_private_networks`, the local certificate authority and `SSL_CERT_FILE` are here only because both servers live
on one machine. A server on the internet needs a public domain name, a publicly trusted certificate, and a proxy that
routes `/fed/*` and `/.well-known/cove/*` to the server. Setup and the trust model are described on the Federation page
of the documentation (`website/src/content/docs/docs/self-hosting/federation.md`).
