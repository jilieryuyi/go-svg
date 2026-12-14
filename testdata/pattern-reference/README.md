# Pattern reference-renderer fixture corpus

These deterministic SVG documents are inputs for the Phase 1 external-renderer comparison gate. They are intentionally kept as standalone SVG files so the same bytes can be rendered by this project and by an independent implementation.

| Fixture | Coverage focus | Visual checks |
|---|---|---|
| `mixed-coordinate-modes.svg` | `patternUnits="userSpaceOnUse"` with `patternContentUnits="objectBoundingBox"`; repeated tile; rectangle and circle content | Tile period and clipping; content geometry follows the painted target bounds; no content leaks into the gray outer canvas. |
| `viewbox-preserve-aspect-ratio.svg` | Pattern `viewBox`; `preserveAspectRatio` meet/slice and alignment; href-derived Pattern override | Meet and slice differ as expected; viewBox takes precedence over patternContentUnits; inherited tile content and overridden alignment are visible. |
| `transformed-target-and-href.svg` | href inheritance; SVG `patternTransform`; inline CSS 2D `transform`; transformed target; Pattern paint on stroke | Pattern transform changes tile placement; href geometry overrides are applied; transformed target and stroke remain clipped/composited consistently. |

## Comparison protocol

1. Record the exact renderer name, version, build/runtime, and command line.
2. Render every fixture at its declared intrinsic dimensions (do not resize the output).
3. Compare output dimensions first, then alpha coverage and per-channel pixel differences.
4. Record exact-match count, differing-pixel count, maximum channel error, and a small list of representative coordinates. If a renderer uses a different color-management or antialiasing pipeline, document a justified tolerance instead of silently changing expected pixels.
5. Keep renderer outputs and comparison reports outside the source tree unless they are small, stable, and licensed for redistribution. Never update a baseline merely to make a failing comparison pass.
6. Treat unsupported behavior or implementation differences as explicit findings. A fixture existing is not evidence that this project or the reference renderer passed it.

## Current status

The corpus is committed as input material only. No independent renderer has been run against these fixtures yet; no pixel-comparison result is claimed. The local Go test/vet gates also remain unexecuted because the current development shell cannot resolve `github.com` to obtain a checkout.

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
