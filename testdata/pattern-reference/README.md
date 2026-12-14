# Pattern reference-renderer fixture corpus

These deterministic SVG documents are inputs for the Phase 1 external-renderer comparison gate. They are intentionally kept as standalone SVG files so the same bytes can be rendered by this project and by an independent implementation.

| Fixture | Coverage focus | Visual checks |
|---|---|---|
| `mixed-coordinate-modes.svg` | `patternUnits="userSpaceOnUse"` with `patternContentUnits="objectBoundingBox"`; repeated tile; rectangle and circle content | Tile period and clipping; content geometry follows the painted target bounds; no content leaks into the gray outer canvas. |
| `viewbox-preserve-aspect-ratio.svg` | Pattern `viewBox`; `preserveAspectRatio` meet/slice and alignment; href-derived Pattern override | Meet and slice differ as expected; viewBox takes precedence over patternContentUnits; inherited tile content and overridden alignment are visible. |
| `transformed-target-and-href.svg` | href inheritance; SVG `patternTransform`; inline CSS 2D `transform`; transformed target; Pattern paint on stroke | Pattern transform changes tile placement; href geometry overrides are applied; transformed target and stroke remain clipped/composited consistently. |
| `object-bbox-pattern-units.svg` | `patternUnits="objectBoundingBox"` with `patternContentUnits="userSpaceOnUse"`; one Pattern reused by targets with different aspect ratios | Tile geometry follows each target's object bounds while tile content remains in the referencing user coordinate system; both targets remain clipped to their own bounds. |
| `xlink-href-template.svg` | Legacy `xlink:href`-only Pattern template reference; inherited children and coordinate attributes with a derived tile-width override | The derived Pattern inherits drawable content and base coordinate mode through `xlink:href`, while its explicit width changes the repeat period; a direct base reference provides a side-by-side control. |

## Comparison protocol

1. Record the exact renderer name, version, build/runtime, and command line.
2. Render every fixture at its declared intrinsic dimensions (do not resize the output).
3. Compare output dimensions first, then alpha coverage and per-channel pixel differences.
4. Record exact-match count, differing-pixel count, maximum channel error, and a small list of representative coordinates. If a renderer uses a different color-management or antialiasing pipeline, document a justified tolerance instead of silently changing expected pixels.
5. Keep renderer outputs and comparison reports outside the source tree unless they are small, stable, and licensed for redistribution. Never update a baseline merely to make a failing comparison pass.
6. Treat unsupported behavior or implementation differences as explicit findings. A fixture existing is not evidence that this project or the reference renderer passed it.

## Current status

The corpus is committed as input material only. No independent renderer has been run against these fixtures yet; no pixel-comparison result is claimed. The local Go test/vet gates also remain unexecuted because the current development shell cannot resolve `github.com` to obtain a checkout.

## Reproducible local comparison

On a Linux environment with the repository's required Go toolchain and `librsvg`'s `rsvg-convert` installed, run:

```sh
sudo apt-get install librsvg2-bin
bash scripts/compare-pattern-reference.sh
```

The script builds the project's `cmd/svg2image` and `cmd/pngdiff` commands, renders each fixture with `rsvg-convert`, renders the same fixture with this project at the fixture's declared intrinsic dimensions, and compares the PNGs with zero tolerance. It records the renderer version and Go toolchain in `manifest.txt`, retains both sets of PNGs, and writes one JSON comparison report per fixture. Pass an output directory as the first argument to choose where those artifacts are stored. By default the harness requires exact RGBA equality. To investigate a renderer-specific antialiasing difference without changing the default gate, set `PATTERN_DIFF_TOLERANCE` to an integer from 0 to 255; the value is applied independently to each RGBA channel and is recorded in `manifest.txt` and every JSON report. A non-zero tolerance is an explicit experimental comparison setting, not an automatic acceptance waiver; document why it is justified before using it for an acceptance decision. The value is parsed as decimal (so `08` means eight), normalized before it is recorded, and rejected if it is non-numeric or outside the supported range.

The script is a repeatable comparison harness, not a declaration that librsvg is a normative oracle or that pixel-identical output is required. Review version information, dimensions, alpha behavior, channel metrics, and representative differences before classifying a result. Differences are findings to investigate, not automatic proof of a project defect. No comparison is considered run until the script has actually executed in an environment with the required tools.

## Local PNG comparison tool

The repository includes `cmd/pngdiff`, a standard-library-only comparator for two PNG files. Render each fixture with the project and an independent renderer at the same intrinsic dimensions, then compare the resulting files:

```sh
go run ./cmd/pngdiff -reference reference.png -candidate candidate.png -json
```

Use `-tolerance N` to allow an absolute difference of at most N in **each** 8-bit RGBA channel (default: 0, exact comparison), and `-max-diffs N` to cap the number of reported differing-pixel samples (default: 20; zero disables samples). The JSON report includes the configured tolerance and:

- image dimensions and total pixel count; dimension mismatch is a comparison failure;
- exact-match pixels, non-exact pixels accepted by tolerance, and pixels exceeding tolerance;
- pixels with any alpha-channel difference;
- maximum absolute R, G, B, and A channel errors, including differences within tolerance;
- up to the requested number of zero-based sample coordinates and their RGBA values.

Pixels are compared as straight-alpha 8-bit RGBA values. RGB values are compared even when alpha is zero; transparent-pixel RGB differences are not silently discarded. The comparator reads `NRGBA` pixels without premultiplication so hidden RGB channels survive PNG decoding and comparison. Sixteen-bit `NRGBA64` channels are rounded to 8-bit values using full-range scaling before comparison. Tolerance applies independently to all four channels. Exit status is 0 for a match within tolerance, 1 for a pixel or dimension mismatch, and 2 for invalid arguments or file/decode errors. The tool reports differences; it does not create or update golden images.
```
