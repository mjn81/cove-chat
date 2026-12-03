#!/bin/sh
# Impair the network of a Linux machine with tc netem, to test Cove calls on real devices.
#
#   sudo ./netem.sh start <interface> [loss%] [delay_ms] [jitter_ms] [reorder%]
#   sudo ./netem.sh stop  <interface>
#   ./netem.sh show <interface>
#
# Examples:
#   sudo ./netem.sh start wlan0 5            # 5% loss
#   sudo ./netem.sh start eth0 10 40 15 5    # 10% loss, 40 ms +/- 15 ms, 5% reordering
#   sudo ./netem.sh stop eth0
#
# netem shapes traffic LEAVING the interface. To impair what a phone receives, run it on the machine that forwards
# or sends to the phone (the router, the Wi-Fi access point or the Cove server's interface); to impair what the
# server receives, run it on the phone's side. Restrict it to UDP media with the optional UDP_PORT variable:
#   sudo UDP_PORT=9090 ./netem.sh start eth0 5
set -eu

cmd="${1:-}"; dev="${2:-}"
[ -n "$cmd" ] && [ -n "$dev" ] || { sed -n '2,17p' "$0"; exit 2; }

case "$cmd" in
  start)
    loss="${3:-0}"; delay="${4:-0}"; jitter="${5:-0}"; reorder="${6:-0}"
    args="loss ${loss}%"
    if [ "$delay" != "0" ]; then args="$args delay ${delay}ms ${jitter}ms"; fi
    if [ "$reorder" != "0" ]; then
      [ "$delay" != "0" ] || { echo "reordering needs a delay (netem holds packets back)"; exit 2; }
      args="$args reorder ${reorder}% 50%"
    fi
    tc qdisc del dev "$dev" root 2>/dev/null || true
    if [ -n "${UDP_PORT:-}" ]; then
      tc qdisc add dev "$dev" root handle 1: prio
      tc qdisc add dev "$dev" parent 1:3 handle 30: netem $args
      tc filter add dev "$dev" protocol ip parent 1:0 prio 3 u32 match ip protocol 17 0xff match ip sport "$UDP_PORT" 0xffff flowid 1:3
      tc filter add dev "$dev" protocol ip parent 1:0 prio 3 u32 match ip protocol 17 0xff match ip dport "$UDP_PORT" 0xffff flowid 1:3
    else
      tc qdisc add dev "$dev" root netem $args
    fi
    echo "netem on $dev: $args"
    ;;
  stop)
    tc qdisc del dev "$dev" root 2>/dev/null && echo "netem removed from $dev" || echo "nothing to remove on $dev"
    ;;
  show)
    tc qdisc show dev "$dev"
    ;;
  *)
    echo "unknown command $cmd"; exit 2 ;;
esac
