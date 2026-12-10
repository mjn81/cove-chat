#!/usr/bin/env bash
# Deploy a tag to one instance on this server, with an automatic rollback.
# Usage: ops/deploy.sh <demo|staging> <tag>      (tag without the leading v, for example 0.9.1)
set -euo pipefail

instance="${1:?usage: deploy.sh <demo|staging> <tag>}"
tag="${2:?usage: deploy.sh <demo|staging> <tag>}"
cd "$(dirname "$0")"

dir="instances/$instance"
[ -f "$dir/.env" ] || { echo "missing ops/$dir/.env (copy .env.example and fill it in)"; exit 1; }
[ -f "$dir/config.toml" ] || { echo "missing ops/$dir/config.toml"; exit 1; }

# Server-local overrides (raised memory/CPU caps, extra mounts) live in docker-compose.override.yml, which the
# release sync never ships or deletes. Caps can also be set per instance in instances/<name>/.env
# (SERVER_MEM, SERVER_CPUS, WEB_MEM, WEB_CPUS). Neither is ever reset by a deploy.
override=()
[ -f docker-compose.override.yml ] && override=(-f docker-compose.override.yml)
compose() { docker compose --env-file "$dir/.env" -f docker-compose.yml "${override[@]}" "$@"; }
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

# Start the previous deploy again. $previous is "repo/name:tag" (current format) or just "tag" (written before the
# images were renamed from cove-server/cove-webclient to covechat-server/covechat-webclient: only the old names have
# that tag on this machine, unless the instance's .env picks its own images).
rollback() {
  local server_ref web_ref server_image web_image rtag
  server_ref="$previous"
  web_ref="$(sed -n 2p "$last_good_file" 2>/dev/null || true)"
  case "$server_ref" in
    */*:*)
      rtag="${server_ref##*:}"
      server_image="${server_ref%:*}"
      web_image=""
      [ -n "$web_ref" ] && web_image="${web_ref%:*}"
      ;;
    *)
      rtag="$server_ref"
      server_image=""
      web_image=""
      if [ -z "${SERVER_IMAGE:-}" ] && ! grep -q '^SERVER_IMAGE=' "$dir/.env"; then server_image="ghcr.io/cove-suite/cove-server"; fi
      if [ -z "${WEB_IMAGE:-}" ] && ! grep -q '^WEB_IMAGE=' "$dir/.env"; then web_image="ghcr.io/cove-suite/cove-webclient"; fi
      ;;
  esac
  # Only set what is known; an empty value would hide the default of docker-compose.yml.
  local env_args=("TAG=$rtag")
  [ -n "$server_image" ] && env_args+=("SERVER_IMAGE=$server_image")
  [ -n "$web_image" ] && env_args+=("WEB_IMAGE=$web_image")
  env "${env_args[@]}" docker compose --env-file "$dir/.env" -f docker-compose.yml "${override[@]}" up -d --remove-orphans
}

echo "Deploying $instance at $tag (previous: ${previous:-none})"

# Public entry point: Caddy keeps running across deploys; this only applies a changed Caddyfile.
( cd proxy && docker compose up -d >/dev/null && docker exec cove-proxy caddy reload --config /etc/caddy/Caddyfile >/dev/null )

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
  exit 0
fi

echo "Health check failed on $tag"
if [ -n "$previous" ]; then
  echo "Rolling back to $previous"
  rollback
  healthy && echo "Rolled back to $previous" || echo "Rollback is also unhealthy: check 'docker logs cove-$instance-server'"
fi
exit 1
