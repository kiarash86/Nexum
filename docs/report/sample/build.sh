#!/bin/sh
# Markdown -> HTML (pandoc) -> PDF (headless Chrome or Chromium 131+).
# Usage: sh build.sh [input.md] [output.pdf]
# If the browser has another name: CHROME=/path/to/chrome sh build.sh
set -eu
dir=$(cd "$(dirname "$0")" && pwd)
in=${1:-$dir/sample.md}
out=${2:-sample.pdf}
chrome=${CHROME:-$(command -v chromium || command -v chromium-browser || command -v google-chrome || true)}
[ -n "$chrome" ] || { echo "Chrome not found; set CHROME=/path/to/chrome" >&2; exit 1; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
pandoc "$in" --standalone --toc --toc-depth=2 --no-highlight \
    --css="$dir/report.css" --embed-resources -o "$tmp/page.html"
"$chrome" --headless --no-sandbox --no-pdf-header-footer \
    --print-to-pdf="$out" "file://$tmp/page.html"
echo "wrote $out"
