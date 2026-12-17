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
- Include `xml:space` in the compatibility table: retain its per-element expanded-name value during XML parsing, compute the effective inherited `default` / `preserve` mode during text-tree construction, and define behavior for unsupported values without silently treating them as valid modes.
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

## SVG 2 specification review notes

Initial review is based on the W3C SVG 2 Text chapter: [Text](https://www.w3.org/TR/SVG2/text.html), especially the `text` / `tspan` model, text layout introduction and algorithm, pre-formatted text, positioning lists, and `text-anchor`.

- SVG text is not simply a sequence of independently positioned code points. The specification describes a CSS text-layout stage that produces typographic characters and glyph positions, followed by SVG-specific positioning, anchoring, and (for `textPath`) path layout. A renderer that has no shaping engine must explicitly narrow its supported character/font subset.
- `tspan` is an inline text-content element that can change style and position relative to its parent. Its character data and inherited text properties must be retained in source order until the layout model is built.
- `x`, `y`, `dx`, `dy`, and `rotate` are character-indexed positioning lists. Nested ancestors participate, with nearest-ancestor precedence for applicable per-character values; extra list values have different behavior for absolute, relative, and rotation lists. Do not implement them as a single scalar offset or naïvely zip code points and glyphs.
- `text-anchor` applies to text chunks, not unconditionally to an entire document-wide string. Chunk boundaries can be introduced by absolute positioning and line breaks; multi-line chunks are anchored independently.
- The specification's distinction between typographic characters and glyphs matters: one character may map to multiple glyphs and shaping may combine characters into one typographic unit. A basic code-point-to-glyph loop is therefore not a conforming substitute for shaping.
- Pre-formatted text is the appropriate initial compatibility target because it avoids automatic line wrapping. Auto-wrapped text, CSS paragraph layout, text-on-path, bidi reordering, vertical writing, and complex shaping remain outside the first implementation increments.

Implementation consequence: begin with a deliberately documented pre-formatted subset and a deterministic font source. Only add per-character positioning after the internal model can represent source-character indices separately from emitted glyphs. Any unsupported sequence must produce an explicit, stable result rather than silently dropping text or pretending to match browser output.


## Font backend decision (L977, 2026-12-17)

The first candidate for an optional Go adapter is `golang.org/x/image` (BSD-3-Clause), whose SFNT and OpenType packages provide TTF/OTF decoding and glyph rasterization. It is not a complete browser text stack: shaping, bidi, system font discovery, and color-glyph support are not covered by the proposed minimal path. Its SFNT documentation also warns that it is not hardened against malicious or corrupt font input.

Decision: keep the root module standard-library-only and do not parse arbitrary font bytes implicitly. Before an optional adapter is added, define a caller-owned trusted-font registration boundary, immutable source lifetime, strict byte/glyph/pixel/work budgets, and deterministic face selection. Missing glyphs must follow the existing explicit fallback policy; unsupported shaping must remain a documented gap. This evaluation does not enable text painting or positive-size foreignObject.


## Trusted font resource boundary (L978, 2026-12-17)

An internal render-scoped snapshot helper now defines the proposed resource boundary without exposing a public API or adding a dependency. It accepts at most 16 explicit font resources, with an 8 MiB per-resource and 16 MiB aggregate source limit. Family names and weight/style descriptors are normalized and validated; duplicate case-insensitive family/weight/style tuples are rejected; input bytes are deep-copied so caller mutation cannot alter an in-flight resource.

The helper does not parse the font, load paths, access the network, or discover installed fonts. This is intentional: the candidate `sfnt` and `opentype` packages warn that they are not hardened against malicious input. The next step is a narrowly scoped opt-in adapter over the snapshot, with pinned parser version and malformed-font failure-atomicity tests. This work does not enable text painting.


## Optional rasterizer prototype (L979, 2026-12-17)

A separate nested module, `adapters/ximage`, now prototypes TTF/OTF glyph rasterization through `golang.org/x/image v0.49.0`. `OpenTrusted` copies the source bytes retained by SFNT, serializes calls to the non-concurrent-safe OpenType face, returns detached glyph-local alpha masks, and applies source, point-size, DPI, and glyph-raster limits. Tests use the bundled Go Regular font and cover glyphs, mask ownership, kerning, invalid inputs, and close lifecycle.

The package is deliberately not imported by the root module and is not yet wired to `foreignFontProvider`. The upstream parser explicitly is not hardened for malicious/corrupt font data, so this API must only receive application-trusted bytes. It does not solve shaping, bidi, variable fonts, font discovery, or color glyphs. The next increment must bridge the adapter to the renderer with render-scoped cleanup and failure-atomic text compositing before any text-paint feature is enabled.

Toolchain note: `adapters/ximage` requires Go 1.26.0 to match `golang.org/x/image v0.49.0`; the root renderer remains at Go 1.23.0. Run adapter tests from its own module directory.


## Public font provider bridge (L980, 2026-12-17)

The root package now exports `FontResource`, `Glyph`, `FontFace`, and `FontProvider`. Internal foreignObject glyph lookup can adapt the public interfaces without exposing internal implementation types. The optional x/image module implements the public contracts, copies explicitly registered trusted font sources, resolves exact normalized family/weight/style tuples, returns a new caller-owned face for each match, and clears its private snapshots when the provider is closed.

This establishes an external adapter contract while preserving the core's dependency policy. It is not yet wired into `Render(Options)` or foreignObject text painting. Face ownership and lifecycle at render scope must be integrated before glyph paint can be enabled. Tests are authored but unverified.


## Render-scoped provider lifecycle (L981, 2026-12-17)

`Options.FontProvider` now exposes the public provider contract to a Render call. The internal bridge registers every resolved public face with the shared render budget; Render closes registered faces in reverse order on all exit paths and propagates close errors. The provider itself is not renderer-owned and is not closed. The cleanup boundary is idempotent and tested with close failures.

Important: the foreignObject traversal has not yet been connected to provider resolution or glyph painting. Positive-size foreignObject remains unsupported. This increment must not be counted as completed text-layout/rendering coverage. Tests are authored but unverified.


## Glyph-backed line painter (L982, 2026-12-17)

The foreignObject staging-tree painter now has a glyph-backed text-line operation. For each computed text run it resolves the explicitly declared font-family list and normalized weight/style from the render's provider, measures glyphs with existing bounded lookup/fallback/kerning validation, applies supported CSS text color, and composites glyph masks at the line baseline through the affine and clip path. Any failure aborts before staging is committed.

This is not yet a user-visible SVG feature: the outer `foreignObject` traversal still returns unsupported for positive-size elements before building layout. Font-size scaling between CSS metrics and adapter face size, shaping, bidi, and broader CSS remain future work. Tests are authored but unverified.

L982 follow-up: text-line painting now resolves the declared font-family list in order and supplies all available faces to per-glyph lookup, allowing missing glyphs to fall through to later registered families. The grouped paint test exercises an unavailable first family followed by a matching second family. Still authored and unverified; outer positive-size foreignObject traversal remains fail-closed.
