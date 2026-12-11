#!/usr/bin/env bash
# Creates instances/<name>/.env from .env.example on the first deploy, with strong random secrets.
# Usage: ops/bootstrap-instance.sh <instance>      (called by deploy.sh; safe to run by hand, any number of times)
#
# - Only runs for instances whose .env.example starts a line with "# cove-bootstrap: auto".
# - A missing .env is created (mode 600). An existing .env is NEVER overwritten: variables that the example gained
#   since are appended, every existing line stays exactly as it is.
# - Secret values are never printed. The log lists variable NAMES only: created, added, and still empty.
set -euo pipefail
cd "$(dirname "$0")"
# shellcheck source=lib/protect.sh source-path=SCRIPTDIR
. lib/protect.sh
# shellcheck source=lib/envfile.sh source-path=SCRIPTDIR
. lib/envfile.sh

instance="${1:?usage: bootstrap-instance.sh <instance>}"
instance_name_ok "$instance" || { echo "bad instance name: $instance"; exit 1; }
dir="instances/$instance"
example="$dir/.env.example"
envfile="$dir/.env"

[ -f "$example" ] || { echo "missing ops/$example"; exit 1; }
grep -q '^# cove-bootstrap: auto' "$example" || { echo "ops/$example does not allow bootstrapping"; exit 1; }

umask 077
generated=()
added=()

# process_line <example line>: prints the line to write to .env (generated values filled in).
process_line() {
  local line="$1" key value filled
  key="${line%%=*}"
  value="${line#*=}"
  filled="$(fill_template_value "$value")" || { echo "cannot generate random values (no openssl or /dev/urandom)" >&2; return 1; }
  case "$value" in
    *__GENERATE__* | *__RAND6__*) generated+=("$key") ;;
  esac
  printf '%s=%s\n' "$key" "$filled"
}

is_assignment() { [[ "$1" =~ ^[A-Za-z_][A-Za-z0-9_]*= ]]; }

if [ ! -f "$envfile" ]; then
  tmp="$envfile.tmp.$$"
  trap 'rm -f "$tmp"' EXIT
  : > "$tmp"
  while IFS= read -r line || [ -n "$line" ]; do
    # The marker line is for this script, not for the server's .env.
    case "$line" in "# cove-bootstrap:"*) continue ;; esac
    if is_assignment "$line"; then
      process_line "$line" >> "$tmp"
    else
      printf '%s\n' "$line" >> "$tmp"
    fi
  done < "$example"
  chmod 600 "$tmp"
  mv "$tmp" "$envfile"
  trap - EXIT
  echo "Created ops/$envfile (mode 600). Generated: ${generated[*]:-nothing} (values not shown)"
else
  chmod 600 "$envfile"
  while IFS= read -r line || [ -n "$line" ]; do
    is_assignment "$line" || continue
    key="${line%%=*}"
    grep -q "^$key=" "$envfile" && continue
    # Appended after a blank line; nothing above it is touched.
    if [ "${#added[@]}" -eq 0 ]; then printf '\n# Added by ops/bootstrap-instance.sh from .env.example\n' >> "$envfile"; fi
    process_line "$line" >> "$envfile"
    added+=("$key")
  done < "$example"
  if [ "${#added[@]}" -gt 0 ]; then
    echo "ops/$envfile exists and was kept. Added missing variables: ${added[*]} (generated: ${generated[*]:-none}, values not shown)"
  else
    echo "ops/$envfile exists and was kept unchanged"
  fi
fi

# Names of variables that are still empty: the feature behind them is off or degrades. Names only.
unset_names=()
while IFS= read -r line || [ -n "$line" ]; do
  is_assignment "$line" || continue
  key="${line%%=*}"
  [ -z "$(env_get "$envfile" "$key")" ] && unset_names+=("$key")
done < "$example"
if [ "${#unset_names[@]}" -gt 0 ]; then
  echo "Not set (optional, the feature stays off or falls back): ${unset_names[*]}"
fi
exit 0
