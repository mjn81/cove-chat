#!/usr/bin/env bash
# Starts the two federating servers with throwaway secrets on the loopback interface, runs TestSmokeFederation against
# them (a direct message with a file across the two, edited and deleted) and removes everything, volumes included.
# From the repository root:
#   docker build -t covechat-server:local backend && bash examples/docker-compose/federation/smoke.sh
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
work=$(mktemp -d)
cp "$here"/docker-compose.yml "$here"/docker-compose.smoke.yml "$here"/Caddyfile "$here"/config.a.toml "$here"/config.b.toml "$work"/

secret() { od -An -N24 -tx1 /dev/urandom | tr -d ' \n'; }
{
	echo "COVE_MASTER_PASSWORD_A=$(secret)"
	echo "COVE_MASTER_PASSWORD_B=$(secret)"
	echo "COVE_DEMO_PORT=${SMOKE_PROXY_PORT:-14100}"
	echo "COVE_IMAGE=${COVE_IMAGE:-covechat-server:local}"
} >"$work/.env"

compose() {
	(cd "$work" && docker compose -p cove-federation-smoke -f docker-compose.yml -f docker-compose.smoke.yml "$@")
}
cleanup() {
	status=$?
	if [ "$status" -ne 0 ]; then
		compose ps -a || true
		compose logs --no-color --tail 100 server-a server-b caddy || true
	fi
	compose down -v --remove-orphans || true
	rm -rf "$work"
	exit "$status"
}
trap cleanup EXIT

compose up -d --wait --wait-timeout 180

cd "$root/backend"
COVE_SMOKE_FED_A="http://127.0.0.1:${SMOKE_A_PORT:-14101}" \
	COVE_SMOKE_FED_B="http://127.0.0.1:${SMOKE_B_PORT:-14102}" \
	go test -count=1 -run '^TestSmokeFederation$' -v ./tests/
