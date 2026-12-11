#!/usr/bin/env bash
# Deploy a tag to one instance on this server, with an automatic rollback.
# Usage: ops/deploy.sh <demo|staging|official> <tag>      (tag without the leading v, for example 0.9.1)
set -euo pipefail

instance="${1:?usage: deploy.sh <demo|staging|official> <tag>}"
tag="${2:?usage: deploy.sh <demo|staging|official> <tag>}"
cd "$(dirname "$0")"
# shellcheck source=lib/last-good.sh source-path=SCRIPTDIR
. lib/last-good.sh
# shellcheck source=lib/protect.sh source-path=SCRIPTDIR
. lib/protect.sh
# shellcheck source=lib/envfile.sh source-path=SCRIPTDIR
. lib/envfile.sh

instance_name_ok "$instance" || { echo "bad instance name: $instance"; exit 1; }
dir="instances/$instance"
# Instances whose .env.example says "# cove-bootstrap: auto" get their .env (random secrets) on the first deploy, and
# new variables of later releases appended. Others still need a hand-made .env.
if [ -f "$dir/.env.example" ] && grep -q '^# cove-bootstrap: auto' "$dir/.env.example"; then
  ./bootstrap-instance.sh "$instance"
fi
[ -f "$dir/.env" ] || { echo "missing ops/$dir/.env (copy .env.example and fill it in)"; exit 1; }
[ -f "$dir/config.toml" ] || { echo "missing ops/$dir/config.toml"; exit 1; }

# Server-local overrides (raised memory/CPU caps, extra mounts) live in docker-compose.override.yml, which the
# release sync never ships or deletes. Caps can also be set per instance in instances/<name>/.env
# (SERVER_MEM, SERVER_CPUS, WEB_MEM, WEB_CPUS). Neither is ever reset by a deploy.
override=()
[ -f docker-compose.override.yml ] && override=(-f docker-compose.override.yml)
compose() {
  guard_compose_args "$instance" "$dir/.env" "$@"
  docker compose --env-file "$dir/.env" -f docker-compose.yml "${override[@]}" "$@"
}
export INSTANCE="$instance"
# .last-good holds the images that were really running when the last deploy was healthy, one full reference per line
# (server first, then web), so a rollback starts exactly those even after an image was renamed. Older servers have a
# file with only a tag; that case is handled in rollback() below.
last_good_file="$dir/.last-good"
previous="$(head -n1 "$last_good_file" 2>/dev/null || true)"

healthy() {
  for _ in $(seq 1 30); do
    if [ "$(docker inspect -f '{{.State.Health.Status}}' "cove-$instance-server" 2>/dev/null)" = healthy ]; then return 0; fi
    sleep 4
  done
  return 1
}

# Start the previous deploy again, with the tag and images read by lib/last-good.sh (the same reader reset-demo.sh uses).
rollback() {
  local kv env_args=()
  last_good_parse "$last_good_file" "$dir/.env" || return 1
  while IFS= read -r kv; do env_args+=("$kv"); done < <(last_good_env_args)
  env "${env_args[@]}" docker compose --env-file "$dir/.env" -f docker-compose.yml "${override[@]}" up -d --remove-orphans
}

echo "Deploying $instance at $tag (previous: ${previous:-none})"

# Public entry point: Caddy keeps running across deploys; this only applies a changed Caddyfile. The new file is
# validated first (including the other projects' blocks mounted next to it), so a typo never reaches the running proxy.
( cd proxy && docker compose up -d >/dev/null \
  && docker exec cove-proxy caddy validate --config /etc/caddy/Caddyfile >/dev/null \
  && docker exec cove-proxy caddy reload --config /etc/caddy/Caddyfile >/dev/null ) \
  || { echo "Caddy rejected the Caddyfile or could not reload; nothing was deployed (the running proxy keeps its old config)"; exit 1; }

TAG="$tag" compose pull
TAG="$tag" compose up -d --remove-orphans

if healthy; then
  # The images the containers really run (full references), not just the tag: see rollback().
  if { docker inspect -f '{{.Config.Image}}' "cove-$instance-server" && docker inspect -f '{{.Config.Image}}' "cove-$instance-web"; } > "$last_good_file.tmp"; then
    mv "$last_good_file.tmp" "$last_good_file"
  else
    rm -f "$last_good_file.tmp"
    echo "$tag" > "$last_good_file"
  fi
  echo "OK: $instance is healthy on $tag"
  # A fresh instance gets its owner account right away (see bootstrap-owner.sh). A problem there is reported but never
  # rolls the deploy back: the images are fine.
  if [ -n "$(env_get "$dir/.env" COVE_BOOTSTRAP_OWNER_USER)" ] && [ ! -f "$dir/.owner-created" ]; then
    ./bootstrap-owner.sh "$instance" || echo "WARNING: owner bootstrap did not finish (see above); the deploy itself is fine"
  fi
  exit 0
fi

echo "Health check failed on $tag"
if [ -n "$previous" ]; then
  echo "Rolling back to $previous"
  rollback
  healthy && echo "Rolled back to $previous" || echo "Rollback is also unhealthy: check 'docker logs cove-$instance-server'"
fi
exit 1
