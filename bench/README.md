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
| Cove + PostgreSQL | `compose/cove-postgres.yml` | `/healthz` |
| Mattermost Team Edition + PostgreSQL | `compose/mattermost.yml` | `/api/v4/system/ping` |
| Rocket.Chat + MongoDB | `compose/rocketchat.yml` | `/api/info` |
| Synapse + PostgreSQL | `compose/synapse.yml` | `/health` |
| Nextcloud + Talk + PostgreSQL | `compose/nextcloud.yml` | `/status.php` (must report `"installed":true`) |

Images are pinned to explicit tags. Cove is built from `../backend`. The compose files run each product with its default
settings, on a fresh volume each time (`down -v` after every run). The only changes are the ones a load test needs:
request limits are lifted on every product and an administrator or open sign-up exists. Set `COVE_BENCH_PORT` or
`NEXTCLOUD_BENCH_PORT` if 4000 or 8080 is taken.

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

## Load

```sh
cd bench
sh ./load.sh cove                                   # up, load test, down
sh ./load.sh mattermost -users 100 -rates 25,50,100
```

`load/` connects every user to the product's own live channel (WebSocket, DDP, Matrix sync or Talk long-polling), puts
them all in one room, offers messages at a fixed rate spread over the users and times each delivery to each user. A rate
is *sustained* when at least 95 % of it is accepted, no more than 1 % of sends fail, at least 99 % of deliveries arrive
and 95 % of them within 2 s. The run stops at the first rate that is not.

Read the results with these limits in mind: one busy room, text only, short steps; the load generator runs on the same
machine as the server; Cove's server does not read text message bodies, so it does not do the mention and
search-indexing work some others do; Cove has no separate send acknowledgement, so only the delivered
fraction shows whether a message was stored. Nextcloud Talk is measured without its optional high-performance backend.

## Checks

```sh
cd bench && go vet ./... && go test ./...
```
