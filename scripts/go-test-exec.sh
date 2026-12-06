#!/bin/sh
# `go test -exec` wrapper: runs each backend test binary from a fixed path, backend/bin/test/<package>.test[.exe].
#
# `go test` links every test binary into a fresh random temp directory, and Windows Defender Firewall keys its
# allow/deny rule to the program path, so each run would look like a new program. Copying the binary to the same
# place every time keeps the path stable. Output and exit code are those of the test binary, so `go test` reports
# exactly as it would without the wrapper (-race, -cover, -count and -timeout all behave the same).
#
# Usage: go test ./... -exec "sh /path/to/scripts/go-test-exec.sh"   (see `make test`)
set -eu

bin="$1"
shift

root=$(cd "$(dirname "$0")/../backend" && pwd)
case "$PWD/" in
"$root"/*) rel=${PWD#"$root"/} ;;
*) rel=$(basename "$PWD") ;;
esac
rel=${rel%/}
# backend root itself has no package; nested packages become internal_rtc, tests, ...
name=$(printf '%s' "${rel:-root}" | tr '/' '_')

ext=""
case "$bin" in
*.exe) ext=".exe" ;;
esac

dir="$root/bin/test"
mkdir -p "$dir"
dest="$dir/$name.test$ext"
cp -f "$bin" "$dest"
chmod +x "$dest" 2>/dev/null || true

# The exit status of the test binary becomes the script's (set -e).
"$dest" "$@"
