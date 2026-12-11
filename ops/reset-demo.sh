#!/usr/bin/env bash
# Nightly demo reset: wipe all data, restart and recreate the owner account plus a welcome channel.
# Run from cron on the server (see ops/README.md). Needs ops/instances/demo/.env and a deployed demo.
# Usage: ops/reset-demo.sh [instance]   (default demo). It refuses protected instances such as official: their data is never wiped.
set -euo pipefail
cd "$(dirname "$0")"
# shellcheck source=lib/last-good.sh source-path=SCRIPTDIR
. lib/last-good.sh
# shellcheck source=lib/protect.sh source-path=SCRIPTDIR
. lib/protect.sh

instance="${1:-demo}"
instance_name_ok "$instance" || { echo "bad instance name: $instance"; exit 1; }
dir="instances/$instance"
refuse_if_protected "$instance" "$dir/.env" "a reset"
# The .env file exists only on the server, so shellcheck cannot follow it.
set -a
# shellcheck disable=SC1091
. "$dir/.env"
set +a
export INSTANCE="$instance"
# Same reading of .last-good as deploy.sh (full image references, or a bare tag on older servers).
last_good_parse "$dir/.last-good" "$dir/.env" || { echo "cannot read $dir/.last-good; $instance left running"; exit 1; }
tag="$LG_TAG"
export TAG="$LG_TAG"
[ -n "$LG_SERVER_IMAGE" ] && export SERVER_IMAGE="$LG_SERVER_IMAGE"
[ -n "$LG_WEB_IMAGE" ] && export WEB_IMAGE="$LG_WEB_IMAGE"
# Server-local overrides (raised memory/CPU caps, extra mounts) live in docker-compose.override.yml, which the
# release sync never ships or deletes. Caps can also be set per instance in instances/<name>/.env
# (SERVER_MEM, SERVER_CPUS, WEB_MEM, WEB_CPUS). Neither is ever reset by a deploy.
override=()
[ -f docker-compose.override.yml ] && override=(-f docker-compose.override.yml)
compose() {
  guard_compose_args "$instance" "$dir/.env" "$@"
  docker compose --env-file "$dir/.env" -f docker-compose.yml "${override[@]}" "$@"
}

# Resolve and fetch the images before anything is taken down: if this fails, the demo keeps running.
compose config -q || { echo "compose config failed; $instance left running"; exit 1; }
compose pull || { echo "image pull failed; $instance left running"; exit 1; }

compose down --volumes
compose up -d

for _ in $(seq 1 30); do
  [ "$(docker inspect -f '{{.State.Health.Status}}' "cove-$instance-server" 2>/dev/null)" = healthy ] && break
  sleep 4
done

# Talk to the server from inside its own container: no public route, so the per-IP signup limit and
# sign-up check do not apply to the seed. The first account on a fresh server becomes the owner.
run() { docker exec -i "cove-$instance-server" wget -qO- --header='Content-Type: application/json' --post-data="$2" "http://127.0.0.1:4000$1"; }
run /api/register "{\"username\":\"$DEMO_OWNER_USER\",\"password\":\"$DEMO_OWNER_PASSWORD\"}" >/dev/null
login="$(run /api/login "{\"username\":\"$DEMO_OWNER_USER\",\"password\":\"$DEMO_OWNER_PASSWORD\"}")"
token="$(printf '%s' "$login" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
[ -n "$token" ] || { echo "seed login failed"; exit 1; }
docker exec -i "cove-$instance-server" wget -qO- --header='Content-Type: application/json' --header="Authorization: Bearer $token" \
  --post-data='{"name":"welcome","description":"Say hi. This demo resets every night.","is_private":false,"members":[]}' \
  http://127.0.0.1:4000/api/channels >/dev/null
echo "$instance reset and seeded on $tag"
