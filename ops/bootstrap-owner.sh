#!/usr/bin/env bash
# Creates the first (owner) account of a fresh instance, so a stranger cannot claim it by signing up first.
# Usage: ops/bootstrap-owner.sh <instance>      (called by deploy.sh once the server is healthy; safe to repeat)
#
# On a fresh Cove server the first account becomes the owner, whatever the registration mode. This script registers
# the name in COVE_BOOTSTRAP_OWNER_USER (instances/<name>/.env) with a generated password, from inside the server
# container (no public route, no per-IP limit), confirms the account really is the owner, and writes the credentials
# ONLY to instances/<name>/owner-credentials.txt (mode 600). Nothing secret goes to the log or the process list of
# the host. Once done it leaves instances/<name>/.owner-created and never runs again.
set -euo pipefail
cd "$(dirname "$0")"
# shellcheck source=lib/protect.sh source-path=SCRIPTDIR
. lib/protect.sh
# shellcheck source=lib/envfile.sh source-path=SCRIPTDIR
. lib/envfile.sh

instance="${1:?usage: bootstrap-owner.sh <instance>}"
instance_name_ok "$instance" || { echo "bad instance name: $instance"; exit 1; }
dir="instances/$instance"
envfile="$dir/.env"
marker="$dir/.owner-created"
creds="$dir/owner-credentials.txt"
ctr="cove-$instance-server"

[ -f "$marker" ] && exit 0
user="$(env_get "$envfile" COVE_BOOTSTRAP_OWNER_USER)"
[ -n "$user" ] || { echo "owner bootstrap: COVE_BOOTSTRAP_OWNER_USER is empty, skipped (sign up in the app to create the owner)"; exit 0; }
[[ "$user" =~ ^[A-Za-z0-9._-]{3,64}$ ]] || { echo "owner bootstrap: COVE_BOOTSTRAP_OWNER_USER must be 3-64 letters, digits, . _ -"; exit 1; }

umask 077
# The password is kept in the credentials file from the start, so a run that stops half way can pick it up again.
if [ -f "$creds" ]; then
  pass="$(sed -n 's/^password: //p' "$creds" | head -n1)"
else
  pass=""
fi
if [ -z "$pass" ]; then
  pass="$(rand_alnum 24)" || { echo "owner bootstrap: cannot generate a password"; exit 1; }
  {
    echo "Cove owner account for $instance. Created by ops/bootstrap-owner.sh."
    echo "Sign in at https://$(env_get "$envfile" INSTANCE_HOST), then change the password in Settings, and delete this file."
    echo "username: $user"
    echo "password: $pass"
  } > "$creds"
  chmod 600 "$creds"
fi

# post <path>: sends the JSON on stdin to the server from inside its container. The body travels on stdin, so the
# password is not in any host command line.
post() {
  docker exec -i "$ctr" sh -c 'wget -qO- --header="Content-Type: application/json" --post-data="$(cat)" "http://127.0.0.1:4000$0"' "$1"
}
body="{\"username\":\"$user\",\"password\":\"$pass\"}"

ready=0
for _ in $(seq 1 30); do
  if docker exec "$ctr" wget -qO- http://127.0.0.1:4000/api/version > /dev/null 2>&1; then ready=1; break; fi
  sleep 2
done
[ "$ready" -eq 1 ] || { echo "owner bootstrap: $ctr does not answer yet; run ops/bootstrap-owner.sh $instance again"; exit 1; }

printf '%s' "$body" | post /api/register > /dev/null 2>&1 || true

login=""
for _ in 1 2 3; do
  login="$(printf '%s' "$body" | post /api/login 2> /dev/null || true)"
  [ -n "$login" ] && break
  sleep 2
done

if printf '%s' "$login" | grep -q '"server_role":"owner"'; then
  touch "$marker"
  echo "Owner account '$user' is ready. The password is in ops/$creds (mode 600), not in this log. Sign in, change it, delete the file."
  exit 0
fi
if [ -n "$login" ]; then
  echo "WARNING: account '$user' exists but is NOT the owner: someone else signed up first. Check the admin panel and recover with admin.owner_username in config.toml." >&2
else
  echo "WARNING: could not create or sign in to '$user'. If the data was restored from a backup the owner already exists: then create $marker yourself. Otherwise run ops/bootstrap-owner.sh $instance again." >&2
fi
exit 1
