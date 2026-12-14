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
