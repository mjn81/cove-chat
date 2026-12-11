#!/usr/bin/env bash
# Tests ops/reset-demo.sh and the .last-good reader with a stubbed `docker` in PATH (no Docker needed).
# Usage: bash ops/test/reset-demo.test.sh
# The check lines deliberately pass the exit status of the test just above them.
# shellcheck disable=SC2319,SC2015
set -uo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
ops="$(dirname "$here")"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

mkdir -p "$work/bin"
# The stub records every call and the image variables it saw. FAIL_PULL=1 makes `compose pull` fail.
cat > "$work/bin/docker" <<'EOF'
#!/usr/bin/env bash
sub=""
for a in "$@"; do case "$a" in pull | down | up | config) sub="$a" ;; esac; done
if [ "$1" = compose ]; then
  echo "compose $sub TAG=${TAG:-} SERVER_IMAGE=${SERVER_IMAGE:-} WEB_IMAGE=${WEB_IMAGE:-}" >> "$CALLS"
  [ "$sub" = pull ] && [ "${FAIL_PULL:-}" = 1 ] && exit 1
  exit 0
fi
if [ "$1" = inspect ]; then echo healthy; exit 0; fi
if [ "$1" = exec ]; then echo '{"token":"t"}'; exit 0; fi
exit 0
EOF
chmod +x "$work/bin/docker"

fails=0
check() { # check <description> <condition-exit-code>
  if [ "$2" -eq 0 ]; then echo "ok   $1"; else echo "FAIL $1"; fails=$((fails + 1)); fi
}

# run_case <name> <last-good content> <env file extra> [FAIL_PULL]; sets rc and $CALLS
run_case() {
  local name="$1" content="$2" extra="$3"
  local d="$work/$name"
  mkdir -p "$d/lib" "$d/instances/demo"
  cp "$ops/reset-demo.sh" "$ops/docker-compose.yml" "$d/"
  cp "$ops/lib/last-good.sh" "$d/lib/"
  printf 'DEMO_OWNER_USER=o\nDEMO_OWNER_PASSWORD=p\n%b' "$extra" > "$d/instances/demo/.env"
  printf '%b' "$content" > "$d/instances/demo/.last-good"
  export CALLS="$d/calls.log"
  : > "$CALLS"
  env -u SERVER_IMAGE -u WEB_IMAGE PATH="$work/bin:$PATH" FAIL_PULL="${4:-}" bash "$d/reset-demo.sh" > "$d/out.log" 2>&1
  rc=$?
  calls="$(cat "$CALLS")"
}

# Full references, one per line (format written by deploy.sh).
run_case full 'ghcr.io/cove-suite/covechat-server:0.12.0\nghcr.io/cove-suite/covechat-webclient:0.12.0\n' ''
[ $rc -eq 0 ]; check "full refs: exits 0" $?
echo "$calls" | grep -q 'pull TAG=0.12.0 SERVER_IMAGE=ghcr.io/cove-suite/covechat-server WEB_IMAGE=ghcr.io/cove-suite/covechat-webclient'; check "full refs: pull gets tag and both images" $?
echo "$calls" | grep -q '^compose up TAG=0.12.0 SERVER_IMAGE=ghcr.io/cove-suite/covechat-server'; check "full refs: up gets the same values" $?
[ "$(echo "$calls" | grep -n ' pull ' | head -1 | cut -d: -f1)" -lt "$(echo "$calls" | grep -n ' down ' | head -1 | cut -d: -f1)" ]; check "full refs: pull runs before down" $?

# Legacy file with only a tag.
run_case legacy '0.9.1\n' ''
[ $rc -eq 0 ]; check "legacy tag: exits 0" $?
echo "$calls" | grep -q '^compose up TAG=0.9.1 SERVER_IMAGE=ghcr.io/cove-suite/cove-server WEB_IMAGE=ghcr.io/cove-suite/cove-webclient'; check "legacy tag: tag plus legacy image names" $?

# Legacy tag, but the instance .env picks its own images: do not override them.
run_case legacyenv '0.9.1\n' 'SERVER_IMAGE=my/server\nWEB_IMAGE=my/web\n'
echo "$calls" | grep -q '^compose up TAG=0.9.1 SERVER_IMAGE=my/server WEB_IMAGE=my/web'; check "legacy tag + .env images: .env images win" $?

# Pull fails: nothing is taken down.
run_case pullfail 'ghcr.io/cove-suite/covechat-server:0.12.0\nghcr.io/cove-suite/covechat-webclient:0.12.0\n' '' 1
[ $rc -ne 0 ]; check "pull failure: exits non-zero" $?
echo "$calls" | grep -q ' pull '; check "pull failure: pull was attempted" $?
! echo "$calls" | grep -q -e ' down ' -e ' up '; check "pull failure: no down and no up" $?

# Unreadable .last-good: nothing is taken down.
run_case empty '' ''
[ $rc -ne 0 ]; check "empty .last-good: exits non-zero" $?
! echo "$calls" | grep -q ' down '; check "empty .last-good: no down" $?

[ "$fails" -eq 0 ] && echo "all passed" || { echo "$fails failed"; exit 1; }
