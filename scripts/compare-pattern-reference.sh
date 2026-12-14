#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
output_dir="${1:-"${TMPDIR:-/tmp}/svg2image-pattern-reference"}"
tolerance="${PATTERN_DIFF_TOLERANCE:-0}"

if [[ ! "$tolerance" =~ ^[0-9]+$ ]]; then
  echo "PATTERN_DIFF_TOLERANCE must be an integer from 0 to 255" >&2
  exit 2
fi

# Strip leading zeroes before arithmetic so values such as 08 are decimal,
# not invalid octal literals in Bash arithmetic evaluation.
tolerance="${tolerance#"${tolerance%%[!0]*}"}"
tolerance="${tolerance:-0}"
if (( ${#tolerance} > 3 )) || (( 10#$tolerance > 255 )); then
  echo "PATTERN_DIFF_TOLERANCE must be an integer from 0 to 255" >&2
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

mismatches=0
compare_fixture() {
  local fixture="$1"
  local width="$2"
  local height="$3"
  local name
  name="$(basename "$fixture" .svg)"
  local reference="$output_dir/reference/$name.png"
  local candidate="$output_dir/candidate/$name.png"
  local report="$output_dir/reports/$name.json"

  echo
  echo "== $fixture ($width x $height) =="
  rsvg-convert --format=png --output="$reference" "$repo_root/$fixture"
  "$build_dir/svg2image" \
    -input "$repo_root/$fixture" \
    -output "$candidate" \
    -width "$width" \
    -height "$height"

  local code=0
  "$build_dir/pngdiff" \
    -reference "$reference" \
    -candidate "$candidate" \
    -tolerance "$tolerance" \
    -json > "$report" || code=$?
  cat "$report"

  case "$code" in
    0)
      ;;
    1)
      mismatches=1
      ;;
    *)
      echo "pngdiff failed with exit code $code for $fixture" >&2
      return "$code"
      ;;
  esac
}

cd "$repo_root"
compare_fixture testdata/pattern-reference/mixed-coordinate-modes.svg 96 48
compare_fixture testdata/pattern-reference/viewbox-preserve-aspect-ratio.svg 120 80
compare_fixture testdata/pattern-reference/transformed-target-and-href.svg 128 96
compare_fixture testdata/pattern-reference/object-bbox-pattern-units.svg 120 80
compare_fixture testdata/pattern-reference/xlink-href-template.svg 96 48

if [[ "$mismatches" -ne 0 ]]; then
  echo
  echo "Pattern reference comparison found pixel differences."
  echo "Review the reference/, candidate/, and reports/ outputs under: $output_dir"
  exit 1
fi

echo
echo "All Pattern fixtures matched the selected librsvg renderer."
