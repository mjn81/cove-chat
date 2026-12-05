#!/bin/sh
# Brings one stack up on a fresh volume, runs the load generator against it and takes it down again.
#
#   ./load.sh <product> [extra load flags...]
#
# LIMITS=<file> adds a second compose file (resource limits). COVE_BENCH_PORT and NEXTCLOUD_BENCH_PORT move the
# published ports. KEEP=1 leaves the stack running afterwards.
set -eu
cd "$(dirname "$0")"
product=$1
shift
case $product in
cove | cove-postgres) file=$product url=http://127.0.0.1:${COVE_BENCH_PORT:-4000}/healthz expect= ;;
mattermost) file=mattermost url=http://127.0.0.1:8065/api/v4/system/ping expect= ;;
rocketchat) file=rocketchat url=http://127.0.0.1:3000/api/info expect= ;;
synapse) file=synapse url=http://127.0.0.1:8008/health expect= ;;
nextcloud-talk) file=nextcloud url=http://127.0.0.1:${NEXTCLOUD_BENCH_PORT:-8080}/status.php expect='"installed":true' ;;
*)
	echo "unknown product: $product" >&2
	exit 2
	;;
esac

compose() {
	if [ -n "${LIMITS:-}" ]; then
		docker compose -f "compose/$file.yml" -f "$LIMITS" "$@"
	else
		docker compose -f "compose/$file.yml" "$@"
	fi
}

cleanup() {
	status=$?
	if [ -z "${KEEP:-}" ]; then
		compose down -v --remove-orphans >/dev/null 2>&1 || true
	fi
	exit $status
}
trap cleanup EXIT INT TERM

compose up -d >/dev/null 2>&1 || {
	echo "[$product] up failed" >&2
	exit 1
}
tries=0
until body=$(curl -fsS -m 5 "$url" 2>/dev/null) && case $body in *"$expect"*) true ;; *) false ;; esac do
	tries=$((tries + 1))
	# A container the kernel killed for memory and that stayed down will not become healthy: do not wait for it.
	if compose ps -aq 2>/dev/null | xargs -r docker inspect --format '{{.State.OOMKilled}} {{.State.Running}}' 2>/dev/null | grep -q '^true false'; then
		echo "[$product] never became healthy: out of memory" >&2
		exit 1
	fi
	if [ "$tries" -ge "${START_TRIES:-150}" ]; then
		echo "[$product] never became healthy" >&2
		compose ps -a >&2
		exit 1
	fi
	sleep 2
done
go run ./load -product "$product" "$@"
