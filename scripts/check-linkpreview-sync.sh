#!/usr/bin/env bash
# The desktop app cannot import backend/internal (separate Go module), so it carries a copy of the link preview
# fetcher. A fix to the SSRF guard in one copy must reach the other: fail when they differ. Only line endings are
# ignored.
set -euo pipefail
cd "$(dirname "$0")/.."

a=backend/internal/linkpreview
b=client-desktop/internal/linkpreview
bad=0

while read -r f; do
  if [ ! -f "$a/$f" ] || [ ! -f "$b/$f" ]; then
    echo "::error::$f exists in only one of $a and $b"
    bad=1
  elif ! diff -u <(tr -d '\r' < "$a/$f") <(tr -d '\r' < "$b/$f"); then
    echo "::error::$f differs between $a and $b"
    bad=1
  fi
done < <({ (cd "$a" && ls ./*.go) ; (cd "$b" && ls ./*.go); } | sed 's#^\./##' | sort -u)

if [ "$bad" != 0 ]; then
  echo "keep backend/internal/linkpreview and client-desktop/internal/linkpreview identical"
  exit 1
fi
echo "linkpreview packages are identical"
