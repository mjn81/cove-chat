# shellcheck shell=bash
# Shared by deploy.sh and reset-demo.sh (source it, do not run it).
#
# instances/<name>/.last-good holds the images that were really running when the last deploy was healthy, one full
# reference per line (server first, then web). Servers deployed before the images were renamed from
# cove-server/cove-webclient to covechat-server/covechat-webclient have a file with only a tag; only the old names
# have that tag on such a machine, unless the instance's .env picks its own images.

# last_good_parse <last-good-file> <instance-env-file>
# Sets LG_TAG, LG_SERVER_IMAGE and LG_WEB_IMAGE (image names without the tag; empty means "keep the compose default").
# Returns 1 when the file is missing, empty or not understood.
last_good_parse() {
  local file="$1" envfile="$2" server_ref web_ref
  LG_TAG="" LG_SERVER_IMAGE="" LG_WEB_IMAGE=""
  server_ref="$(head -n1 "$file" 2>/dev/null || true)"
  web_ref="$(sed -n 2p "$file" 2>/dev/null || true)"
  [ -n "$server_ref" ] || return 1
  case "$server_ref" in
    */*:*)
      LG_TAG="${server_ref##*:}"
      LG_SERVER_IMAGE="${server_ref%:*}"
      [ -n "$web_ref" ] && LG_WEB_IMAGE="${web_ref%:*}"
      ;;
    *)
      LG_TAG="$server_ref"
      if [ -z "${SERVER_IMAGE:-}" ] && ! grep -q '^SERVER_IMAGE=' "$envfile" 2>/dev/null; then LG_SERVER_IMAGE="ghcr.io/cove-suite/cove-server"; fi
      if [ -z "${WEB_IMAGE:-}" ] && ! grep -q '^WEB_IMAGE=' "$envfile" 2>/dev/null; then LG_WEB_IMAGE="ghcr.io/cove-suite/cove-webclient"; fi
      ;;
  esac
  case "$LG_TAG" in
    "" | *[[:space:]]*) return 1 ;;
  esac
  return 0
}

# last_good_env_args: prints one KEY=VALUE per line for the parsed values. Only what is known is printed, because an
# empty value would hide the default of docker-compose.yml.
last_good_env_args() {
  echo "TAG=$LG_TAG"
  [ -n "$LG_SERVER_IMAGE" ] && echo "SERVER_IMAGE=$LG_SERVER_IMAGE"
  [ -n "$LG_WEB_IMAGE" ] && echo "WEB_IMAGE=$LG_WEB_IMAGE"
  return 0
}
