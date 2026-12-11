# shellcheck shell=bash
# Shared by deploy.sh, reset-demo.sh, backup-instance.sh and bootstrap-*.sh (source it, do not run it).
#
# Some instances hold real data and must never lose it. Their volumes are never removed by any script here.
# Protected: every name in PROTECTED_INSTANCES, plus any instance whose .env sets PROTECT_DATA=1.

PROTECTED_INSTANCES="official"

# instance_name_ok <name>: instance names are directory names under instances/, nothing else.
instance_name_ok() {
  case "$1" in
    "" | *[!a-z0-9-]* | -*) return 1 ;;
  esac
  return 0
}

# is_protected <instance> [env-file]
is_protected() {
  local name="$1" envfile="${2:-}" p
  for p in $PROTECTED_INSTANCES; do
    [ "$name" = "$p" ] && return 0
  done
  [ -n "$envfile" ] && grep -q '^PROTECT_DATA=1' "$envfile" 2>/dev/null && return 0
  return 1
}

# refuse_if_protected <instance> <env-file> <what>: stops the script (exit 1) for a protected instance.
refuse_if_protected() {
  if is_protected "$1" "$2"; then
    echo "REFUSED: $1 is a protected instance; $3 would delete its data. Its volumes are never removed by a script." >&2
    exit 1
  fi
}

# guard_compose_args <instance> <env-file> <docker compose args...>: stops the script when the arguments would remove
# volumes (down -v / --volumes) of a protected instance.
guard_compose_args() {
  local name="$1" envfile="$2" a has_down=0 has_vol=0
  shift 2
  for a in "$@"; do
    case "$a" in
      down | rm) has_down=1 ;;
      -v | --volumes) has_vol=1 ;;
    esac
  done
  if [ "$has_down" -eq 1 ] && [ "$has_vol" -eq 1 ]; then
    refuse_if_protected "$name" "$envfile" "docker compose down --volumes"
  fi
  return 0
}
