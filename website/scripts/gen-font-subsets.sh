#!/bin/sh
# Regenerates the landing-only ASCII font subsets in src/assets/fonts (see src/styles/fonts-subset.css).
# Needs fonttools and brotli: pip install fonttools brotli. Run from the website/ directory after `pnpm install`.
set -e
OUT=src/assets/fonts
BASE="U+0020-007E,U+00A0,U+00B7,U+200B-200F,U+2013,U+2014,U+2018,U+2019,U+201C,U+201D,U+2022,U+2026,U+2192"
LATIN1="U+00E7,U+00FC"
sub() { # package, source file, output file, unicodes, layout features
  pyftsubset "node_modules/@fontsource-variable/$1/files/$2.woff2" --unicodes="$4" --flavor=woff2 --layout-features="$5" --output-file="$OUT/$3.woff2"
}
FEAT="kern,liga,calt,ccmp,locl,mark,mkmk"
sub shantell-sans shantell-sans-latin-wght-normal shantell-sans-ascii-wght "$BASE,$LATIN1" "$FEAT"
sub atkinson-hyperlegible-next atkinson-hyperlegible-next-latin-wght-normal atkinson-hyperlegible-next-ascii-wght "$BASE,$LATIN1" "$FEAT"
sub vazirmatn vazirmatn-latin-wght-normal vazirmatn-ascii-wght "$BASE,$LATIN1" "kern,ccmp,locl,mark,mkmk"
# The code font drops ligatures and adds the single guillemet used for the boot-line prompt.
sub jetbrains-mono jetbrains-mono-latin-wght-normal jetbrains-mono-ascii-wght "$BASE,U+203A" "kern,ccmp,locl,mark,mkmk"
ls -l "$OUT"
