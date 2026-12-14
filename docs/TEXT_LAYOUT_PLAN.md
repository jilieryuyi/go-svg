# Text Layout and Font Abstraction Plan

This document defines the next feature phase after Pattern paint-server acceptance. It is a design and implementation plan, not a claim that SVG text is currently supported.

## Entry gate

Do not begin production text rendering until the Phase 1 gates in [PATTERN_ACCEPTANCE.md](PATTERN_ACCEPTANCE.md) are satisfied:

- Run `go test ./...` and resolve failures.
- Run `go vet ./...` and resolve or document findings.
- Review the supported Pattern subset against the relevant SVG 1.1 / SVG 2 text-independent paint-server clauses.
- Compare representative Pattern fixtures against at least one independent SVG renderer.
- Exercise repeated renders and resource limits; run race tests where supported.

The user's temporary GitHub Actions runner waiver remains in effect. It is not a substitute for local validation and must not be described as a passing CI result.

## Goals

1. Replace the current blanket unsupported-element behavior for SVG text with a deterministic, explicitly bounded text pipeline.
2. Preserve the pure-Go / Go-standard-library-only runtime constraint and existing public API.
3. Separate text parsing, font resolution, layout, and rasterization so unsupported shaping is explicit and does not silently degrade.
4. Add focused tests at each layer before enabling the corresponding SVG behavior.

## Non-goals for the initial release

- Full Unicode shaping, OpenType layout, ligatures, kerning, script shaping, and bidirectional reordering.
- Browser-compatible CSS font discovery or operating-system font enumeration.
- Network or filesystem font loading.
- Embedded SVG fonts or arbitrary external font resources.
- Text-on-path, textPath, vertical writing, and advanced textLength spacing adjustment.
- Claiming full SVG 1.1 / SVG 2 text conformance.

These features remain unsupported until a separate design, implementation, and validation plan exists.

## Phase 2A — Inventory and compatibility contract

- Trace XML parsing, node representation, inherited presentation properties, transform handling, viewport mapping, clipping, opacity, and unsupported-element errors.
- Record the exact current behavior for `text`, `tspan`, `textPath`, ` tref` (where relevant), font-related presentation attributes, and text positioning lists.
- Define which attributes are parsed, inherited, ignored, or rejected. Unsupported behavior must fail explicitly rather than disappear.
- Add baseline tests that pin the current error behavior and parser handling before changing it.

Deliverable: a compatibility table in this document and tests that make the starting behavior observable.

## Phase 2B — Internal model and bounded font interface

Proposed internal concepts (names are illustrative until source inspection confirms the best fit):

- Text node/run: source text, inherited style snapshot, source order, and positioning context.
- Text style: family list, size, weight, style, stretch, fill/stroke, opacity, letter/word spacing, anchor, and baseline-related properties.
- Font resolver: deterministic lookup from the requested family/style to an explicitly registered or built-in face; no implicit host font discovery.
- Font face: metrics and glyph lookup with stable units-per-em and advance/bounds data.
- Layout result: positioned glyph identifiers/outlines or raster-ready glyph masks, plus measured run extents.

Before implementation, decide and document how a face is supplied without introducing a runtime dependency. Do not promise arbitrary system-font compatibility. If the repository has no suitable built-in font asset or glyph-outline source, keep rendering disabled and complete the model/interface tests first.

Resource limits to specify and enforce before rasterization:

- Maximum total text bytes and decoded run length.
- Maximum text nodes/runs and positioning-list entries.
- Maximum glyph count per document and per run.
- Maximum font faces and glyph-cache entries.
- Maximum glyph outline segments / points and recursion depth.
- Maximum aggregate temporary glyph-mask pixels.
- Finite-number and overflow checks for font size, advances, transforms, and accumulated pen positions.

All limits must return a stable documented error and must be tested at the boundary and one over the boundary.

## Phase 2C — Deterministic layout primitives

Implement independently testable behavior in this order:

1. Font-unit conversion and metric validation.
2. Basic horizontal pen advancement and run measurement.
3. Baseline origin and text-anchor start/middle/end alignment.
4. Inherited text spans and style overrides.
5. Per-character positioning lists (`x`, `y`, `dx`, `dy`, `rotate`) with list-length and inheritance rules.
6. Nested text transforms, viewport transforms, opacity, clipping, and fill/stroke integration.

Every increment must include unit tests and SVG-level pixel or geometry assertions. Keep glyph metrics and layout coordinates in floating point until final raster coverage.

## Phase 2D — Rasterization and integration

- Reuse the renderer's affine transform, paint sampling, opacity, clip, and temporary-surface budget contracts where applicable.
- Ensure glyph coverage is composited once per glyph/run as specified; avoid accidental repeated alpha accumulation.
- Cache immutable glyph data only with explicit size limits and deterministic keys.
- Ensure cache/resource cleanup is render-scoped or otherwise has a documented bounded lifetime.
- Add tests for repeated glyphs, multiple runs, transformed text, clipping, fill/stroke, and budget exhaustion/recovery.

## Phase 2E — Validation and acceptance

- Focused tests for parser, style inheritance, font resolution, metrics, layout, and raster integration.
- `go test ./...`, `go vet ./...`, and race testing where supported.
- Fuzz text parsing, positioning lists, numeric conversion, and layout accumulation with bounded inputs.
- Compare a documented subset of fixtures against an independent renderer using the same explicitly available font; record expected differences caused by unsupported shaping.
- Update README, ENGINE_DESIGN, and ROADMAP only after behavior and tests exist.

## Compatibility baseline to preserve

| Area | Initial target |
|---|---|
| `text` and `tspan` parsing | Explicit, bounded parsing; unsupported constructs remain errors |
| Font selection | Deterministic resolver; no ambient host lookup |
| Horizontal advances | Supported only for faces with validated metrics |
| `text-anchor` | start / middle / end after basic run measurement |
| Baseline | Explicitly documented supported baseline model; no false claim of full dominant-baseline support |
| `x/y/dx/dy/rotate` | Introduced incrementally with bounded lists |
| Shaping / bidi / ligatures | Unsupported; fail or document a clear compatibility boundary |
| `textPath`, vertical text | Unsupported in this phase |
| External fonts | Unsupported; no network or filesystem lookup |

## Work sequencing rule

Phase 2 implementation starts only after the Pattern entry gate is met. Until then, work is limited to completing Pattern acceptance evidence and refining this plan from source/specification review. Do not change the public API or add third-party runtime dependencies to shortcut font handling.
