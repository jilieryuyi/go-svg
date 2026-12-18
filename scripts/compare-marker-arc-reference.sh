#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
output_dir="${1:-"${TMPDIR:-/tmp}/svg2image-marker-arc-reference"}"
tolerance="${MARKER_ARC_DIFF_TOLERANCE:-0}"

if [[ ! "$tolerance" =~ ^[0-9]+$ ]]; then
  echo "MARKER_ARC_DIFF_TOLERANCE must be an integer from 0 to 255" >&2
  exit 2
fi
tolerance="${tolerance#"${tolerance%%[!0]*}"}"
tolerance="${tolerance:-0}"
if (( ${#tolerance} > 3 )) || (( 10#$tolerance > 255 )); then
  echo "MARKER_ARC_DIFF_TOLERANCE must be an integer from 0 to 255" >&2
  exit 2
fi

for tool in go rsvg-convert; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "required command not found: $tool" >&2
    exit 2
  fi
done

renderer_version="$(rsvg-convert --version 2>&1 | head -n 1)"
go_version="$(go version)"
echo "reference renderer: $renderer_version"
echo "project toolchain: $go_version"
echo "RGBA channel tolerance: $tolerance"
echo "output directory: $output_dir"

mkdir -p "$output_dir"
output_dir="$(cd "$output_dir" && pwd)"
mkdir -p "$output_dir/reference" "$output_dir/candidate" "$output_dir/reports"
printf "reference renderer: %s\nproject toolchain: %s\nRGBA channel tolerance: %s\n" "$renderer_version" "$go_version" "$tolerance" > "$output_dir/manifest.txt"

build_dir="$(mktemp -d)"
trap 'rm -rf "$build_dir"' EXIT
(
  cd "$repo_root"
  go build -o "$build_dir/svg2image" ./cmd/svg2image
  go build -o "$build_dir/pngdiff" ./cmd/pngdiff
)

fixture="$repo_root/testdata/marker-reference/elliptical-arc-orientation.svg"
reference="$output_dir/reference/elliptical-arc-orientation.png"
candidate="$output_dir/candidate/elliptical-arc-orientation.png"
report="$output_dir/reports/elliptical-arc-orientation.json"

rsvg-convert --format=png --output="$reference" "$fixture"
"$build_dir/svg2image" -input "$fixture" -output "$candidate" -width 48 -height 48
code=0
"$build_dir/pngdiff" -reference "$reference" -candidate "$candidate" -tolerance "$tolerance" -json > "$report" || code=$?
cat "$report"

case "$code" in
  0) echo "Elliptical-arc Marker fixture matched the selected librsvg renderer." ;;
  1)
    echo "Elliptical-arc Marker fixture differs from librsvg; inspect the retained PNGs and report under: $output_dir" >&2
    exit 1
    ;;
  *) echo "pngdiff failed with exit code $code" >&2; exit "$code" ;;
esac
