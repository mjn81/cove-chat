#!/usr/bin/env bash
# Tests the official-instance scripts (bootstrap-instance.sh, bootstrap-owner.sh, deploy.sh, backup-instance.sh and the
# volume guard in lib/protect.sh) with a stubbed `docker` in PATH (no Docker needed).
# Usage: bash ops/test/official.test.sh
# The check lines deliberately pass the exit status of the test just above them.
# shellcheck disable=SC2319,SC2015,SC2181,SC1091
set -uo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
ops="$(dirname "$here")"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

mkdir -p "$work/bin"
# The stub logs every call as "<directory> <arguments>" in $CALLS. Answers: containers are healthy and running, the
# server answers its API, registration and login succeed with the owner role (unless NOT_OWNER=1).
cat > "$work/bin/docker" <<'EOF'
#!/usr/bin/env bash
echo "$(basename "$PWD") $*" >> "$CALLS"
case "$1" in
  compose) exit 0 ;;
  inspect)
    case "$*" in
      *State.Running*) echo true ;;
      *Config.Image*) echo ghcr.io/cove-suite/covechat-server:0.12.1 ;;
      *) echo healthy ;;
    esac
    exit 0 ;;
  volume) exit 0 ;;
  stop | start) exit 0 ;;
  exec)
    case "$*" in *" -i "*) cat > /dev/null ;; esac
    last="${*: -1}"
    case "$*" in
      *caddy*) exit 0 ;;
      */api/version*) echo '{"version":"0.12.1"}' ;;
    esac
    case "$last" in
      /api/register) echo '{"id":"1"}' ;;
      /api/login)
        if [ "${NOT_OWNER:-}" = 1 ]; then echo '{"token":"t"}'; else echo '{"token":"t","server_role":"owner"}'; fi ;;
    esac
    exit 0 ;;
  run)
    # Backup helper: create an (empty) archive named by the second to last argument in the /backup mount.
    dest=""
    for a in "$@"; do case "$a" in *:/backup) dest="${a%:/backup}" ;; esac; done
    n=$#
    file="${*:$((n - 1)):1}"
    [ -n "$dest" ] && tar czf "$dest/$file" --files-from /dev/null
    exit 0 ;;
esac
exit 0
EOF
chmod +x "$work/bin/docker"

fails=0
check() { # check <description> <condition-exit-code>
  if [ "$2" -eq 0 ]; then echo "ok   $1"; else echo "FAIL $1"; fails=$((fails + 1)); fi
}
line_of() { grep -n -e "$1" "$CALLS" | head -1 | cut -d: -f1; }
mode_of() { stat -c %a "$1" 2> /dev/null || stat -f %Lp "$1"; }
# File modes only mean something on a real POSIX file system (not a Windows drive); there the mode checks are skipped.
touch "$work/modeprobe" && chmod 600 "$work/modeprobe"
[ "$(mode_of "$work/modeprobe")" = 600 ] && modes_work=1 || modes_work=0
mode_is_600() { [ "$modes_work" -eq 0 ] || [ "$(mode_of "$1")" = 600 ]; }

# fresh_ops <name>: a private copy of ops/ with the official instance, as the release sync leaves it on the server.
fresh_ops() {
  local d="$work/$1"
  mkdir -p "$d/lib" "$d/proxy" "$d/instances/official" "$d/home"
  cp "$ops"/*.sh "$ops/docker-compose.yml" "$d/"
  cp "$ops"/lib/*.sh "$d/lib/"
  cp "$ops"/proxy/Caddyfile "$ops"/proxy/docker-compose.yml "$d/proxy/"
  cp "$ops"/instances/official/config.toml "$ops"/instances/official/.env.example "$d/instances/official/"
  export CALLS="$d/calls.log"
  : > "$CALLS"
  fresh_dir="$d"
}
run_in() { # run_in <dir> <script> [args]: runs a copied script with the stub in PATH; sets rc
  local d="$1"
  shift
  ( cd "$d" && env -u SERVER_IMAGE -u WEB_IMAGE HOME="$d/home" PATH="$work/bin:$PATH" bash "$@" > "$d/out.log" 2>&1 )
  rc=$?
}

echo "--- bootstrap-instance.sh"
fresh_ops boot; d="$fresh_dir"
run_in "$d" bootstrap-instance.sh official
[ $rc -eq 0 ]; check "first run exits 0" $?
[ -f "$d/instances/official/.env" ]; check "creates .env" $?
mode_is_600 "$d/instances/official/.env"; check ".env has mode 600" $?
! grep -v '^#' "$d/instances/official/.env" | grep -q -e '__GENERATE__' -e '__RAND6__' -e 'cove-bootstrap'; check "no template markers are left in .env" $?
pw="$(sed -n 's/^COVE_MASTER_PASSWORD=//p' "$d/instances/official/.env")"
[ "${#pw}" -ge 32 ]; check "master password is long (${#pw} characters)" $?
! grep -q -F "$pw" "$d/out.log"; check "the secret is not printed" $?
grep -q '^COVE_BOOTSTRAP_OWNER_USER=owner-[0-9a-f]\{6\}$' "$d/instances/official/.env"; check "owner username is generated" $?
grep -q '^MEDIA_PORT_MIN=50400' "$d/instances/official/.env"; check "plain values are copied" $?
grep -q 'Not set.*COVE_GIFS_API_KEY' "$d/out.log"; check "log lists unset optional variables by name" $?

before="$(cksum < "$d/instances/official/.env")"
run_in "$d" bootstrap-instance.sh official
[ "$before" = "$(cksum < "$d/instances/official/.env")" ]; check "second run leaves .env byte for byte unchanged" $?
grep -q 'kept unchanged' "$d/out.log"; check "second run says it kept the file" $?

# An older .env that lacks a newer variable and has hand-edited values: only the missing key is appended.
grep -v '^BACKUP_KEEP_DAYS=' "$d/instances/official/.env" | sed 's/^SERVER_MEM=.*/SERVER_MEM=2g/' > "$d/env.old"
cp "$d/env.old" "$d/instances/official/.env"
run_in "$d" bootstrap-instance.sh official
grep -q '^SERVER_MEM=2g$' "$d/instances/official/.env"; check "hand edited value survives" $?
grep -q '^BACKUP_KEEP_DAYS=14$' "$d/instances/official/.env"; check "missing variable is appended" $?
[ "$(grep -c '^COVE_MASTER_PASSWORD=' "$d/instances/official/.env")" -eq 1 ] && grep -q "^COVE_MASTER_PASSWORD=$pw$" "$d/instances/official/.env"; check "existing secret is not regenerated" $?

# Instances without the marker are refused (demo and staging keep their hand-made .env).
mkdir -p "$d/instances/demo"
printf 'INSTANCE=demo\n' > "$d/instances/demo/.env.example"
run_in "$d" bootstrap-instance.sh demo
[ $rc -ne 0 ] && [ ! -f "$d/instances/demo/.env" ]; check "instance without the marker is not bootstrapped" $?

echo "--- deploy.sh official: step order, first deploy"
fresh_ops deploy; d="$fresh_dir"
run_in "$d" deploy.sh official 0.12.1
[ $rc -eq 0 ]; check "first deploy exits 0" $?
[ -f "$d/instances/official/.env" ]; check "first deploy created .env" $?
a="$(grep -n 'Created ops/instances/official/.env' "$d/out.log" | head -1 | cut -d: -f1)"
b="$(grep -n 'Deploying official' "$d/out.log" | head -1 | cut -d: -f1)"
[ -n "$a" ] && [ -n "$b" ] && [ "$a" -lt "$b" ]; check "order: .env is created before the deploy starts" $?
l_up="$(line_of 'proxy compose up -d')"
l_val="$(line_of 'caddy validate')"
l_rel="$(line_of 'caddy reload')"
l_pull="$(grep -n ' compose .* pull' "$CALLS" | head -1 | cut -d: -f1)"
l_cup="$(grep -n '^deploy compose .* up -d' "$CALLS" | head -1 | cut -d: -f1)"
l_reg="$(line_of '/api/register')"
[ -n "$l_up" ] && [ -n "$l_val" ] && [ -n "$l_rel" ] && [ -n "$l_pull" ] && [ -n "$l_cup" ] && [ -n "$l_reg" ]; check "all steps ran (proxy up, validate, reload, pull, up, owner)" $?
[ "$l_up" -lt "$l_val" ] && [ "$l_val" -lt "$l_rel" ] && [ "$l_rel" -lt "$l_pull" ] && [ "$l_pull" -lt "$l_cup" ] && [ "$l_cup" -lt "$l_reg" ]; check "order: proxy up, validate, reload, pull, up, then owner account" $?
! grep -q -e ' down' -e ' rm ' "$CALLS"; check "deploy never runs down or rm" $?
creds="$d/instances/official/owner-credentials.txt"
[ -f "$creds" ] && mode_is_600 "$creds"; check "owner credentials file exists with mode 600" $?
[ -f "$d/instances/official/.owner-created" ]; check "owner marker written" $?
opw="$(sed -n 's/^password: //p' "$creds")"
[ "${#opw}" -ge 20 ] && ! grep -q -F "$opw" "$d/out.log" "$CALLS" "$d/instances/official/.env"; check "owner password is only in the credentials file" $?
[ "$(head -n1 "$d/instances/official/.last-good")" = ghcr.io/cove-suite/covechat-server:0.12.1 ]; check ".last-good is written after a healthy deploy" $?

echo "--- deploy.sh official: second deploy"
: > "$CALLS"
cp "$d/instances/official/.env" "$d/env.before"
run_in "$d" deploy.sh official 0.12.2
[ $rc -eq 0 ]; check "second deploy exits 0" $?
cmp -s "$d/env.before" "$d/instances/official/.env"; check ".env untouched by the second deploy" $?
! grep -q '/api/register' "$CALLS"; check "no second owner registration" $?
! grep -q -e ' down' "$CALLS"; check "second deploy never runs down" $?

echo "--- owner bootstrap when someone else signed up first"
fresh_ops notowner; d="$fresh_dir"
run_in "$d" bootstrap-instance.sh official
NOT_OWNER=1 run_in "$d" bootstrap-owner.sh official
[ $rc -ne 0 ] && [ ! -f "$d/instances/official/.owner-created" ]; check "no marker and non-zero exit when the account is not the owner" $?
grep -q 'NOT the owner' "$d/out.log"; check "warns loudly" $?

echo "--- no script removes the volumes of a protected instance"
hits="$(cd "$ops" && grep -nE '(down|[[:space:]]rm[[:space:]])[^#]*(--volumes|[[:space:]]-v([[:space:]]|$))|volume (rm|prune)|system prune' ./*.sh lib/*.sh | grep -v '^lib/protect.sh' || true)"
only="$(printf '%s\n' "$hits" | grep -v '^$' | grep -v '^./reset-demo.sh' || true)"
[ -z "$only" ]; check "only reset-demo.sh mentions removing volumes" $?
grep -q 'refuse_if_protected' "$ops/reset-demo.sh" && grep -q 'guard_compose_args' "$ops/reset-demo.sh"; check "reset-demo.sh is guarded" $?
grep -q 'guard_compose_args' "$ops/deploy.sh"; check "deploy.sh is guarded" $?

fresh_ops reset; d="$fresh_dir"
run_in "$d" bootstrap-instance.sh official
printf 'ghcr.io/cove-suite/covechat-server:0.12.1\nghcr.io/cove-suite/covechat-webclient:0.12.1\n' > "$d/instances/official/.last-good"
printf 'DEMO_OWNER_USER=o\nDEMO_OWNER_PASSWORD=p\n' >> "$d/instances/official/.env"
: > "$CALLS"
run_in "$d" reset-demo.sh official
[ $rc -ne 0 ] && grep -q 'REFUSED' "$d/out.log"; check "reset-demo.sh official is refused" $?
[ ! -s "$CALLS" ]; check "reset-demo.sh official makes no docker call at all" $?

mkdir -p "$d/instances/scratch"
printf 'PROTECT_DATA=1\nDEMO_OWNER_USER=o\nDEMO_OWNER_PASSWORD=p\n' > "$d/instances/scratch/.env"
run_in "$d" reset-demo.sh scratch
[ $rc -ne 0 ] && grep -q 'REFUSED' "$d/out.log"; check "PROTECT_DATA=1 protects any instance" $?

( . "$ops/lib/protect.sh"; guard_compose_args official /nonexistent down --volumes ) > /dev/null 2>&1
[ $? -ne 0 ]; check "guard stops 'down --volumes' for official" $?
( . "$ops/lib/protect.sh"; guard_compose_args official /nonexistent down -v ) > /dev/null 2>&1
[ $? -ne 0 ]; check "guard stops 'down -v' for official" $?
( . "$ops/lib/protect.sh"; guard_compose_args official /nonexistent up -d --remove-orphans ) > /dev/null 2>&1
[ $? -eq 0 ]; check "guard allows 'up -d' for official" $?
( . "$ops/lib/protect.sh"; guard_compose_args demo /nonexistent down --volumes ) > /dev/null 2>&1
[ $? -eq 0 ]; check "guard still allows the demo reset" $?

echo "--- backup-instance.sh"
fresh_ops backup; d="$fresh_dir"
run_in "$d" bootstrap-instance.sh official
bk="$work/backups"
mkdir -p "$bk"
sed -i "s|^BACKUP_DIR=.*|BACKUP_DIR=$bk|" "$d/instances/official/.env"
touch -d '30 days ago' "$bk/cove-official-data-20200101T000000Z.tgz" 2> /dev/null || touch -t 202001010000 "$bk/cove-official-data-20200101T000000Z.tgz"
touch -t 202001010000 "$bk/unrelated-file.tgz"
: > "$CALLS"
run_in "$d" backup-instance.sh official
[ $rc -eq 0 ]; check "backup exits 0" $?
ls "$bk"/cove-official-data-2*.tgz > /dev/null 2>&1 && ls "$bk"/cove-official-config-2*.tgz > /dev/null 2>&1; check "data and config archives written" $?
[ ! -e "$bk/cove-official-data-20200101T000000Z.tgz" ]; check "archive older than the keep window is rotated out" $?
[ -e "$bk/unrelated-file.tgz" ]; check "files that are not this instance's archives are never deleted" $?
l_stop="$(line_of ' stop ')"
l_start="$(line_of ' start ')"
[ -n "$l_stop" ] && [ -n "$l_start" ] && [ "$l_stop" -lt "$l_start" ]; check "server is stopped for the copy and started again" $?
grep -q 'cove-official_cove-data:/data:ro' "$CALLS"; check "volume is mounted read-only" $?
! grep -q -e ' down' -e 'volume rm' -e 'rm -v' "$CALLS"; check "backup never removes anything docker-side" $?

[ "$fails" -eq 0 ] && echo "all passed" || { echo "$fails failed"; exit 1; }
