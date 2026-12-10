#!/usr/bin/env bash
# Starts this example with throwaway secrets on the loopback interface, runs TestSmokeCluster against it (sign in on
# node 1, receive on node 2, join from node 2 a call hosted on node 1) and removes everything, volumes included.
# From the repository root:
#   docker build -t covechat-server:local backend && bash examples/docker-compose/cluster/smoke.sh
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
work=$(mktemp -d)
cp "$here"/docker-compose.yml "$here"/docker-compose.smoke.yml "$here"/Caddyfile "$here"/config.node1.toml "$here"/config.node2.toml "$work"/
# Calls are only tried from this machine, and no STUN server needs to be asked for the public address.
sed -i 's/^public_ip = .*/public_ip = "127.0.0.1"/' "$work"/config.node1.toml "$work"/config.node2.toml

secret() { od -An -N24 -tx1 /dev/urandom | tr -d ' \n'; }
{
	for name in POSTGRES_PASSWORD REDIS_PASSWORD S3_ACCESS_KEY S3_SECRET_KEY COVE_MASTER_PASSWORD; do
		echo "$name=$(secret)"
	done
	echo "COVE_BIND=127.0.0.1"
	echo "COVE_HTTP_PORT=${SMOKE_PROXY_PORT:-14000}"
	echo "COVE_HTTPS_PORT=${SMOKE_PROXY_TLS_PORT:-14443}"
	echo "COVE_IMAGE=${COVE_IMAGE:-covechat-server:local}"
} >"$work/.env"

compose() {
	(cd "$work" && docker compose -p cove-cluster-smoke -f docker-compose.yml -f docker-compose.smoke.yml "$@")
}
cleanup() {
	status=$?
	if [ "$status" -ne 0 ]; then
		compose ps -a || true
		compose logs --no-color --tail 100 node1 node2 caddy || true
	fi
	compose down -v --remove-orphans || true
	rm -rf "$work"
	exit "$status"
}
trap cleanup EXIT

compose up -d --wait --wait-timeout 180 node1 node2 caddy

cd "$root/backend"
COVE_SMOKE_NODE1="http://127.0.0.1:${SMOKE_NODE1_PORT:-14001}" \
	COVE_SMOKE_NODE2="http://127.0.0.1:${SMOKE_NODE2_PORT:-14002}" \
	COVE_SMOKE_PROXY="http://127.0.0.1:${SMOKE_PROXY_PORT:-14000}" \
	COVE_SMOKE_NODE1_PORTS=50000-50049 \
	go test -count=1 -run '^TestSmokeCluster$' -v ./tests/
