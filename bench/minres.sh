#!/bin/sh
# Finds the smallest budget a stack serves a small team on: 20 connected users in one room at 2 messages per second.
# Budgets are tried in order until one passes.
#
#   ./minres.sh <product> <results.tsv> "<MiB>:<cpus> ..."
#
# CPUs are a cpuset shared by all of the stack's containers, so the stack as a whole gets exactly that many. Memory has
# no swap; a stack with a database gets 60 % of it (APP_SHARE) for the application
# and the rest for the database.
set -u
cd "$(dirname "$0")"
product=$1
out=$2
tiers=$3
case $product in
cove) file=cove app=cove db= ;;
cove-postgres) file=cove-postgres app=cove db=db ;;
mattermost) file=mattermost app=mattermost db=db ;;
rocketchat) file=rocketchat app=rocketchat db=mongodb ;;
synapse) file=synapse app=synapse db=db ;;
nextcloud-talk) file=nextcloud app=nextcloud db=db ;;
*)
	echo "unknown product: $product" >&2
	exit 2
	;;
esac
mkdir -p "$(dirname "$out")"
limits=.limits.yml
trap 'rm -f $limits' EXIT

service() { # name MiB cpuset
	printf '  %s:\n    cpuset: "%s"\n    mem_limit: %sm\n    memswap_limit: %sm\n' "$1" "$3" "$2" "$2"
}

for tier in $tiers; do
	mem=${tier%:*}
	cpus=${tier#*:}
	set=0-$((cpus - 1))
	[ "$cpus" = 1 ] && set=0
	{
		echo "services:"
		if [ -n "$db" ]; then
			service "$app" $((mem * ${APP_SHARE:-60} / 100)) "$set"
			service "$db" $((mem * (100 - ${APP_SHARE:-60}) / 100)) "$set"
		else
			service "$app" "$mem" "$set"
		fi
	} >$limits
	report=$(dirname "$out")/min-$product-$mem-$cpus-${APP_SHARE:-60}.json
	rm -f "$report"
	LIMITS=$limits KEEP=1 sh ./load.sh "$product" -users 20 -rates 2 -duration 30s -timeout "${RUN_TIMEOUT:-4m}" -out "$report" >/dev/null 2>"$out.log"
	oom=$(docker compose -f "compose/$file.yml" ps -aq 2>/dev/null | xargs -r docker inspect --format '{{.State.OOMKilled}}' 2>/dev/null | grep -c true)
	docker compose -f "compose/$file.yml" down -v --remove-orphans >/dev/null 2>&1
	if [ -f "$report" ] && grep -q '"sustained": true' "$report" && grep -q '"connected": 20' "$report"; then
		verdict=pass
	else
		verdict=fail
	fi
	reason=$(tail -n 4 "$out.log" | grep -m1 -o '\(never became healthy\|up failed\|setup: .\{0,80\}\|could not connect.\{0,60\}\)')
	printf '%s\t%s\t%s\t%s\toom_killed=%s\t%s\tapp_share=%s\n' "$product" "$mem" "$cpus" "$verdict" "$oom" "$reason" "${APP_SHARE:-60}" | tee -a "$out"
	[ $verdict = pass ] && exit 0
done
exit 1
