#!/usr/bin/env bash
# Nightly backup of one instance: its data volume (database and uploads) plus its .env and config.toml.
# Usage: ops/backup-instance.sh [instance]      (default official; run from cron, see ops/README.md)
#
# - Data: the volume cove-<instance>_cove-data, copied by a throw-away container started from the instance's own
#   server image (already on the box, so nothing is downloaded). By default the server is stopped for the few seconds
#   the copy takes so the database files are consistent, and is always started again, also when the copy fails.
# - Settings: .env (it holds COVE_MASTER_PASSWORD, without which the database cannot be opened), config.toml and
#   owner-credentials.txt, in a separate archive.
# - Archives are mode 600 in BACKUP_DIR (default ~/cove-backups/<instance>), kept BACKUP_KEEP_DAYS days (default 14).
#   Only files named cove-<instance>-*.tgz in that directory are ever deleted. Nothing else on the box is touched.
# - Optional off-server copy: BACKUP_RSYNC_TARGET in the instance .env.
set -euo pipefail
cd "$(dirname "$0")"
ops_dir="$PWD"
# shellcheck source=lib/protect.sh source-path=SCRIPTDIR
. lib/protect.sh
# shellcheck source=lib/envfile.sh source-path=SCRIPTDIR
. lib/envfile.sh

instance="${1:-official}"
instance_name_ok "$instance" || { echo "bad instance name: $instance"; exit 1; }
dir="$ops_dir/instances/$instance"
envfile="$dir/.env"
[ -f "$envfile" ] || { echo "missing $envfile; nothing to back up"; exit 1; }

dest="$(env_get "$envfile" BACKUP_DIR)"
dest="${dest:-$HOME/cove-backups/$instance}"
keep="$(env_get "$envfile" BACKUP_KEEP_DAYS)"
keep="${keep:-14}"
mode="$(env_get "$envfile" BACKUP_MODE)"
mode="${mode:-stop}"
rsync_target="$(env_get "$envfile" BACKUP_RSYNC_TARGET)"
case "$keep" in "" | 0 | *[!0-9]*) echo "BACKUP_KEEP_DAYS must be a number of at least 1"; exit 1 ;; esac
case "$mode" in stop | live) ;; *) echo "BACKUP_MODE must be stop or live"; exit 1 ;; esac

ctr="cove-$instance-server"
volume="cove-${instance}_cove-data"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
data_file="cove-$instance-data-$stamp.tgz"
conf_file="cove-$instance-config-$stamp.tgz"

umask 077
mkdir -p "$dest"
chmod 700 "$dest"

docker volume inspect "$volume" > /dev/null 2>&1 || { echo "volume $volume not found; nothing to back up"; exit 1; }
image="$(docker inspect -f '{{.Config.Image}}' "$ctr")" || { echo "container $ctr not found; nothing to back up"; exit 1; }
[ -n "$image" ] || { echo "cannot find the image of $ctr"; exit 1; }

was_running=0
if [ "$mode" = stop ] && [ "$(docker inspect -f '{{.State.Running}}' "$ctr" 2> /dev/null)" = true ]; then
  was_running=1
  # Always start the server again, whatever happens below.
  trap 'docker start "$ctr" > /dev/null 2>&1 || echo "WARNING: could not start $ctr again; run: docker start $ctr" >&2' EXIT
  docker stop -t 30 "$ctr" > /dev/null
fi

uid="$(id -u):$(id -g)"
# The helpers run as root (the volume is root-owned) and hand the archive back to the calling user.
docker run --rm --entrypoint sh -v "$volume:/data:ro" -v "$dest:/backup" "$image" \
  -c 'tar czf "/backup/$0" -C /data . && chown "$1" "/backup/$0" && chmod 600 "/backup/$0"' "$data_file" "$uid"
docker run --rm --entrypoint sh -v "$dir:/inst:ro" -v "$dest:/backup" "$image" \
  -c 'cd /inst && files=""; for f in .env config.toml config.toml.bak owner-credentials.txt .last-good .owner-created; do [ -f "$f" ] && files="$files $f"; done; tar czf "/backup/$0" $files && chown "$1" "/backup/$0" && chmod 600 "/backup/$0"' "$conf_file" "$uid"

if [ "$was_running" -eq 1 ]; then
  docker start "$ctr" > /dev/null
  trap - EXIT
fi

# An archive that cannot be listed is not a backup.
tar tzf "$dest/$data_file" > /dev/null || { echo "data archive is damaged: $dest/$data_file"; exit 1; }
tar tzf "$dest/$conf_file" > /dev/null || { echo "config archive is damaged: $dest/$conf_file"; exit 1; }

# Rotation: only this instance's own archives, only in the backup directory, older than the keep window.
find "$dest" -maxdepth 1 -type f -name "cove-$instance-*.tgz" -mtime "+$keep" -delete

if [ -n "$rsync_target" ]; then
  rsync -a "$dest/$data_file" "$dest/$conf_file" "$rsync_target" || echo "WARNING: rsync to the off-server target failed; the local backup is fine" >&2
fi
echo "Backup of $instance done: $dest/$data_file and $dest/$conf_file (kept $keep days)"
