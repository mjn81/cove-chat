# bench: image size, cold start and idle memory

A small harness that brings each product's stack up alone with docker compose and measures:

- **Image size**: the sum of the sizes of the stack's images (`docker image inspect`), database included.
- **Cold start**: time from `docker compose up -d` until the product's health URL answers 200 (images are already local,
  so downloads are not counted).
- **Idle memory**: the sum of `docker stats` memory usage of all the stack's containers after 60 s idle. This is cgroup
  usage (it includes page cache), not strictly resident set size.

| Product | Compose file | Health URL |
| --- | --- | --- |
| Cove (BadgerDB) | `compose/cove.yml` | `/healthz` |
| Mattermost Team Edition + PostgreSQL | `compose/mattermost.yml` | `/api/v4/system/ping` |
| Rocket.Chat + MongoDB | `compose/rocketchat.yml` | `/api/info` |
| Synapse + PostgreSQL | `compose/synapse.yml` | `/health` |
| Nextcloud + Talk + PostgreSQL | `compose/nextcloud.yml` | `/status.php` (must report `"installed":true`) |

Images are pinned to explicit tags. Cove is built from `../backend`. The compose files run each product with its default
settings and no tuning, on a fresh volume each time (`down -v` after every run).

## Run

```sh
cd bench
go run ./runner                       # all products, 60 s idle
go run ./runner -only cove            # just one
go run ./runner -only cove,synapse -idle 30s -no-pull
```

It writes `results/<date>.md` and `results/<date>.csv` (git-ignored) and prints the table. A product whose image cannot be
pulled, whose build fails or whose stack never becomes healthy within `-start-timeout` (10 minutes) is listed as
`failed` with the reason; nothing is estimated or filled in.

## Caveats

- Numbers depend on the machine, Docker's VM and what else runs; compare products from the same run only.
- Competitor stacks are started with defaults and no first-user setup beyond what the image needs to answer its health
  URL. Cold start therefore measures "ready to answer", not "ready for the first sign-up".
- The competitor compose files (image tags, Rocket.Chat replica set, Synapse init script, Nextcloud Talk hook) need a pull
  to be validated; fix a tag if a registry has dropped it.
- Docker Desktop reports memory for its Linux VM, so absolute figures differ from a native Linux host.

## Checks

```sh
cd bench && go vet ./... && go test ./...
```
