# Cove ops: demo, staging and the official server

Runbook for the shared server. Instances live in `ops/instances/`: `demo` (wiped nightly), `staging` and `official` (chat.covechat.dev, never reset; see [Official instance](#official-instance)).

Rules for this box: it also runs other projects. Only touch `cove-*` containers and volumes, and keep every Cove container under its CPU and memory cap.

## One-time setup (as the `deploy` user)

1. Copy `ops/` to `~/cove-ops` (the release workflow does this on every deploy).
2. For each instance, create its secrets file:
   ```bash
   cd ~/cove-ops/instances/demo && cp .env.example .env && chmod 600 .env && nano .env
   ```
   Use long random values for `COVE_MASTER_PASSWORD` and `DEMO_OWNER_PASSWORD`. Back the master password up: losing it makes the database unrecoverable.
3. Deploy once by hand to check it: `~/cove-ops/deploy.sh demo 0.9.1` (use a tag that has published images).

## Keeping server-side tuning across deploys

Every release overwrites the files it ships (`docker-compose.yml`, `deploy.sh`, `proxy/Caddyfile`, `proxy/docker-compose.yml`, each instance's `config.toml`). Never edit those on the server. Put local changes where the sync does not reach:

- **Memory and CPU caps:** set `SERVER_MEM`, `SERVER_CPUS`, `WEB_MEM`, `WEB_CPUS` in `instances/<name>/.env` (never synced).
- **Anything else (extra mounts, other limits):** `~/cove-ops/docker-compose.override.yml` and `~/cove-ops/proxy/docker-compose.override.yml`, picked up automatically and never shipped or deleted. The proxy already has one on the live server: it raises Caddy's cap and mounts the other projects' site blocks (the sanaii VPN) next to Cove's Caddyfile, so Cove's deploy only replaces its own file.

## HTTPS and routing (Caddy)

Caddy (`cove-proxy`, config in `proxy/Caddyfile`) is the only thing on ports 80/443. It requests and renews Let's Encrypt certificates by itself; there is no panel. To add an instance:

1. Point its DNS record (DNS-only, not proxied) at the server.
2. Add a block to `proxy/Caddyfile`, for example for staging:
   ```
   staging.covechat.dev {
   	import cove_instance cove-staging-server:4000 cove-staging-web:80
   }
   ```
3. Run `~/cove-ops/deploy.sh staging <tag>`. The script reloads Caddy.

Check a certificate: `docker logs cove-proxy 2>&1 | grep -i certificate`. Validate a Caddyfile edit before deploying: `docker run --rm -v $PWD/proxy:/etc/caddy:ro caddy:2-alpine caddy validate --config /etc/caddy/Caddyfile`.

The previous nginx-proxy-manager was stopped and archived at `/opt/backups/nginx-proxy-manager-2026-10-29.tgz`; its container still exists (not started) if you ever need it back.

## Demo reset

The demo wipes itself at 03:30 server time and recreates the owner and a `welcome` channel:

```bash
( crontab -l 2>/dev/null; echo '30 3 * * * ~/cove-ops/reset-demo.sh >> ~/cove-ops/reset.log 2>&1' ) | crontab -
```

## Rollback and inspection

- A failed deploy rolls back to the last healthy images by itself (`instances/<name>/.last-good`, read by `lib/last-good.sh`, which `deploy.sh` and `reset-demo.sh` both use).
- Manual rollback: `~/cove-ops/deploy.sh demo <older-tag>`.
- Logs: `docker logs --tail 100 cove-demo-server`. Resource use: `docker stats --no-stream cove-demo-server cove-demo-web`.
- Weekly cleanup of unused images (Cove only keeps what it needs): `docker image prune -af --filter "until=168h"` is safe here only if the other projects' images are all in use; check `docker ps -a` first.

## GitHub secrets for automatic demo deploys

Set the repository variable `DEPLOY_ENABLED=true` and these secrets (environment `demo`): `DEPLOY_HOST`, `DEPLOY_PORT`, `DEPLOY_SSH_KEY` (a dedicated key authorized only for the `deploy` user), `DEPLOY_KNOWN_HOSTS` (output of `ssh-keyscan -p <port> <host>`, checked once by eye). Without the variable the deploy job is skipped.

## Official instance

`official` is the real server at **https://chat.covechat.dev**, on the same box as the demo. It differs from the demo in three ways: it is never reset, its data is backed up every night, and its volume is protected from every script.

What it runs (`instances/official/config.toml`): calls and video (own SFU), voice and video messages (ffmpeg is in the image), files and media on the data volume, bots, sub-bots, the marketplace, Whisper, federation (open), Web Push / UnifiedPush, custom emoji and stickers, link previews. Sign-ups are open with `auth_rps = 2`, `global_rps = 50` and the proof-of-work sign-up check on. Left off: GIF search (the server will not start with it on and no GIPHY key; see below) and message retention. Cove sends no e-mail, so there are no SMTP settings.

### The config.toml is owned by the server

The server rewrites `config.toml` (admin panel changes, the generated TURN secret). So the release sync copies `instances/official/config.toml` **only when the server has none**; later edits in the repository do not reach a running server. To change a setting use the admin panel, or edit `~/cove-ops/instances/official/config.toml` on the server (root-owned, mode 600: use `sudo`) and restart: `docker restart cove-official-server`.

### Containers, volume, ports and sizing

| | official | demo | staging |
|---|---|---|---|
| containers | `cove-official-server`, `cove-official-web` | `cove-demo-*` | `cove-staging-*` |
| data volume | `cove-official_cove-data` (database and uploads) | `cove-demo_cove-data` | `cove-staging_cove-data` |
| media UDP | **50400-50500** | 50000-50100 | 50200-50300 |
| TURN | **3479/udp** | 3478/udp | off |
| server cap | 1280 MB, 2.0 CPU | 768 MB, 1.5 CPU (default) | same as demo |
| web cap | 128 MB, 0.25 CPU | 128 MB, 0.25 CPU (default) | same |

The caps are set in `docker-compose.yml` (the defaults, used by demo and staging) and overridden per instance in `.env` (`SERVER_MEM`, `SERVER_CPUS`, `WEB_MEM`, `WEB_CPUS`). Caddy has 128 MB / 0.5 CPU (raised by the live proxy override). Worst case for the three instances plus Caddy is about 3.3 GB of memory; check the box has room with `free -m` and `docker stats --no-stream`. Lower `SERVER_MEM` in the official `.env` only if you must: ffmpeg video transcoding is the memory peak. All Cove containers have `restart: unless-stopped` and a healthcheck (the server on `/api/version`, the web container on `/`).

The official volume is never removed by any script: `reset-demo.sh` and `deploy.sh` refuse `down --volumes` for it (`lib/protect.sh`, tested in `test/official.test.sh`). Do not run `docker volume prune`, `docker system prune --volumes` or `docker compose down -v` for it by hand either.

### What the first deploy does

`deploy.sh official <version>` (run by the release workflow, or by hand) does this, in order:

1. `bootstrap-instance.sh` creates `instances/official/.env` from `.env.example` (mode 600) with a random `COVE_MASTER_PASSWORD` and a random owner username. Existing values are never overwritten or printed; later releases only append new variables. The log lists, by name only, which optional variables are still empty.
2. Caddy is started if needed, the Caddyfile is checked with `caddy validate`, then `caddy reload`. A rejected Caddyfile stops the deploy before any container changes.
3. Images are pulled, the stack is started, and the script waits for the server's healthcheck. An unhealthy start rolls back to `.last-good` (there is none on the first deploy).
4. `bootstrap-owner.sh` creates the owner account from inside the server container with a random password, confirms the account really is the owner, and writes the credentials only to `instances/official/owner-credentials.txt` (mode 600). Nothing secret is logged. If someone signed up first, it warns loudly and the deploy still succeeds.

The release workflow's `deploy-official` job then checks `https://chat.covechat.dev/api/version` for the new version. It runs after `deploy-demo` (also when that failed, so neither blocks the other), only for full releases (not `-rc`), and only when the repository variable `OFFICIAL_DEPLOY_ENABLED` is `true`. It reuses the `demo` environment secrets (same server, same deploy user), so there are no new secrets. To require a manual approval for production, create a GitHub environment `official` with required reviewers, copy the four secrets (`DEPLOY_HOST`, `DEPLOY_PORT`, `DEPLOY_SSH_KEY`, `DEPLOY_KNOWN_HOSTS`) into it and change `environment: demo` of `deploy-official` to `official`.

### One-time owner checklist

1. **DNS:** add an `A` record `chat.covechat.dev` pointing at the server's IPv4 address (and `AAAA` if it has IPv6). DNS-only, not proxied: media and TURN cannot go through a proxy.
2. **Firewall (ufw):**
   ```bash
   sudo ufw allow 50400:50500/udp comment 'cove official media'
   sudo ufw allow 3479/udp comment 'cove official turn'
   ```
   Docker-published ports bypass ufw, so these rules document the intent; if the provider has a cloud firewall, open the same ports there. Ports 80, 443 and 443/udp are already open for Caddy.
3. **GitHub:** set the repository variable `OFFICIAL_DEPLOY_ENABLED` to `true` (Settings, Secrets and variables, Actions, Variables). `DEPLOY_ENABLED` and the `demo` environment secrets already exist. Nothing else to add.
4. **First deploy:** it happens with the next full (non `-rc`) release. To do it sooner, once any release has synced `ops/` to the box (the demo deploy does that), run as the `deploy` user on the server: `~/cove-ops/deploy.sh official <latest-released-version>`.
5. **Owner login:** `cat ~/cove-ops/instances/official/owner-credentials.txt`, sign in at https://chat.covechat.dev, change the password in Settings, then delete the file (`shred -u` or `rm`). If the deploy log says the account is not the owner, someone registered in the first seconds: if nobody else has used the server yet, stop it, delete the volume by hand and deploy again; otherwise recover with `admin.owner_username` in config.toml.
6. **Back up `.env` off the server now:** `scp deploy@<host>:cove-ops/instances/official/.env <safe place>`. It holds `COVE_MASTER_PASSWORD`; without it the database cannot be opened, with it a nightly backup can be restored on any box.
7. **Cron for backups** (next section). Create the backup directory first if you want somewhere other than `~/cove-backups/official`.
8. **Optional:** S3 files and GIF search (below). Everything else runs with the defaults.

### Backups and restore

`backup-instance.sh official` copies the data volume (database and uploads) and, in a second archive, `.env`, `config.toml` and the credentials file. The archives are `cove-official-data-<time>.tgz` and `cove-official-config-<time>.tgz`, mode 600, in `BACKUP_DIR` (default `~/cove-backups/official`; for `/opt/backups/cove-official` create it and give the `deploy` user write access, then set it in `.env`). Files older than `BACKUP_KEEP_DAYS` (default 14) are deleted, and only files with that exact name pattern. By default the server is stopped for the few seconds the copy takes (`BACKUP_MODE=stop`) so the database is consistent, and it is started again even when the copy fails. `BACKUP_RSYNC_TARGET` adds an off-server copy. A backup on the same disk does not protect against losing the disk: set the rsync target or copy the directory elsewhere. Files stored on S3 are not in these archives; use the bucket's own versioning or replication.

```bash
( crontab -l 2>/dev/null; echo '15 4 * * * ~/cove-ops/backup-instance.sh official >> ~/cove-ops/backup.log 2>&1' ) | crontab -
```

The demo resets at 03:30; the backup runs at 04:15. It never touches `nova-*` stacks or any other project: it only reads the official volume and instance directory and writes into its own backup directory.

Restore replaces the data of the instance, so do it only when you mean to. As the `deploy` user, with the archive names filled in:

```bash
cd ~/cove-ops
BK=~/cove-backups/official; DATA=cove-official-data-<time>.tgz
docker stop cove-official-server cove-official-web
IMG=$(docker inspect -f '{{.Config.Image}}' cove-official-server)
# 1. keep what is there now, 2. empty the volume, 3. unpack the backup
docker run --rm --entrypoint sh -v cove-official_cove-data:/data -v "$BK":/backup "$IMG" -c \
  'mkdir -p /backup/before-restore && tar czf /backup/before-restore/data-$(date +%s).tgz -C /data . && find /data -mindepth 1 -delete && tar xzf "/backup/$0" -C /data' "$DATA"
docker start cove-official-server cove-official-web
docker logs --tail 30 cove-official-server
```

On a new box: install the same ops files (a deploy does that), unpack the config archive into `instances/official/` (so `COVE_MASTER_PASSWORD` is the same; `sudo` for `config.toml`), run `touch instances/official/.owner-created` so no new owner is created, run `deploy.sh official <version>`, then restore the data as above. Try a restore once on staging's ports before you need it.

### Optional values

- **S3 files:** put `COVE_S3_ENDPOINT`, `COVE_S3_BUCKET`, `COVE_S3_REGION`, `COVE_S3_ACCESS_KEY` and `COVE_S3_SECRET_KEY` in `.env`, set `backend = "s3"` in the live config.toml, move the existing files with `docker exec cove-official-server ./cove-server migrate-files --to s3`, and restart. Until then files stay on the volume.
- **GIF search:** put a GIPHY key in `COVE_GIFS_API_KEY`, set `[gifs] enabled = true` in the live config.toml, restart.
- **Docker Hub token:** only the release workflow uses it (to push to Docker Hub as well as GHCR). The server pulls from GHCR.

### Risks to know about

- The first sign-up owns the server. The bootstrap registers the owner within seconds of the first healthy start, but a stranger could in theory win that race. The deploy checks the result and warns. Pointing DNS only after the first deploy would close even that gap, at the cost of the public health check failing once.
- Calls through the TURN relay: the embedded TURN server allocates relay ports outside the published range, so relayed media needs a code change (a port range for the relay). Direct and STUN-assisted calls work. The demo has the same limit.
- All instances share one box: a memory-hungry demo or staging can still starve the official server. Keep the caps and watch `docker stats`.
- A deploy no longer overwrites `config.toml`, so a change to the repository copy needs a manual edit on the server.
