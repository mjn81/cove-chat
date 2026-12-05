#!/bin/sh
# Searches for the smallest memory budget a stack serves a small team on (see minres.sh), to within a step.
#
#   ./minsearch.sh <product> <low-MiB> <high-MiB> <step-MiB> <results.tsv>
#
# CPUS (default 2) is the same for every budget, so only memory changes. A stack with a database passes a budget if it
# does so with the application given either 60 % or 75 % of it. The smallest passing budget is run a second time.
set -u
cd "$(dirname "$0")"
product=$1 low=$2 high=$3 step=$4 out=$5
cpus=${CPUS:-2}
shares="60 75"
[ "$product" = cove ] && shares=60

passes() { # MiB
	for share in $shares; do
		APP_SHARE=$share sh ./minres.sh "$product" "$out" "$1:$cpus" && return 0
	done
	return 1
}

# The low end has to fail and the high end to pass; move them until they do.
while passes "$low"; do
	high=$low
	low=$((low / 2))
done
tried_high=
while [ $((high - low)) -gt "$step" ]; do
	mid=$(((low + high) / 2 / step * step))
	[ "$mid" -le "$low" ] && mid=$((low + step))
	if passes "$mid"; then high=$mid tried_high=1; else low=$mid; fi
done
# Confirm; a budget that only passes now and then is not the minimum.
while :; do
	if [ -z "$tried_high" ] && ! passes "$high"; then
		high=$((high + step))
		continue
	fi
	passes "$high" && break
	high=$((high + step))
	tried_high=
done
printf '%s\tMINIMUM\t%s\t%s\n' "$product" "$high" "$cpus" | tee -a "$out"
