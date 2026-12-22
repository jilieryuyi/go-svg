# Text Layout and Font Abstraction Plan

This document defines the next feature phase after Pattern paint-server acceptance. It is a design and implementation plan, not a claim that SVG text is currently supported.

## Entry gate

Parser-only Phase 2A work (ordered character data and inherited xml:space) may proceed in parallel with Pattern acceptance. Do not enable production text layout or glyph rendering until the non-CI Phase 1 gates in [PATTERN_ACCEPTANCE.md](PATTERN_ACCEPTANCE.md) are satisfied:

- Run `go test ./...` and resolve failures.
- Run `go vet ./...` and resolve or document findings.
- Review the supported Pattern subset against the relevant SVG 1.1 / SVG 2 text-independent paint-server clauses.
- Compare representative Pattern fixtures against at least one independent SVG renderer.
- Exercise repeated renders and resource limits; run race tests where supported.

GitHub Actions is an active validation gate; no runner-allocation waiver is in effect. A queued or unavailable run is not a passing result. Pattern Phase 1 remains closed to production text-rendering work until all acceptance gates are evidenced.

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


## Phase 2F — Reachable, bounded foreignObject text integration (L983 plan, 2026-12-17)

L982 completed only an internal staging-tree glyph painter. The ordinary SVG traversal still rejects every positive-size `foreignObject` before building the XHTML layout tree. Do not describe text or foreignObject as rendered until this integration phase is accepted.

### Required sequence

1. **Close the geometry contract before enabling paint.** Resolve the SVG `foreignObject` x/y/width/height against the active viewport and computed font context; compose the element transform exactly once; define the CSS-pixel-to-user-unit mapping; and intersect the foreignObject viewport clip with inherited SVG clips. Preserve zero-size no-op behavior and reject non-finite, negative, overflowing, or over-budget geometry before allocating surfaces.
2. **Define a minimal supported XHTML style contract.** Add inherited/computed values for the properties consumed by the existing layout and painter (at minimum font-family, font-size, font-weight, font-style, color, white-space, line-height, background-color, margin, padding, width, height, and overflow). Resolve presentation/style declarations in a deterministic order. Unsupported selectors, values, and active content must fail explicitly; do not silently drop inherited values.
3. **Make font sizing coherent.** The current public Glyph contract returns raster masks and advances but has no explicit units-per-em or raster-size metadata. Before scaling glyphs, extend the face contract in a backward-compatible way or define a validated optional metrics interface. Document whether a face is opened at a requested CSS size or returns design-unit metrics. Ensure advances, bounds, kerning, baseline, and mask pixels use one consistent unit system; never infer scale from an arbitrary glyph's bounds.
4. **Connect the staged pipeline transactionally.** Build the bounded XHTML tree, layout, and ordered paint operations; paint backgrounds and glyph lines to a budget-owned staging surface; apply the viewport and inherited clips; then composite once. Provider faces must be closed on every exit path. Nested SVG paint operations remain explicitly unsupported until their isolated render path, resource/ID scope, transforms, clipping, opacity, and cleanup are implemented.
5. **Add end-to-end regressions in existing files.** Keep foreignObject parser/layout/pixel tests grouped in `engine_viewport_test.go`; add only narrowly justified cases to `engine_test.go` if the main renderer's common error/transaction behavior is otherwise difficult to cover. Cover positive and zero dimensions, x/y and transforms, viewport and inherited clip intersections, XHTML namespace rejection, CSS inheritance/overrides, registered-font success, missing-font failure, fallback-family glyph coverage, nested SVG rejection, destination atomicity, provider cleanup, and resource-budget boundaries.
6. **Acceptance gate.** Run focused tests, `go test ./...`, `go vet ./...`, race tests where supported, and adapter-module tests separately. Compare a small documented fixture set with a browser/independent renderer using the same explicit font. Record known differences from the deliberately limited CSS/text subset. Until those checks execute, mark all evidence authored/unverified.

### Non-goals for this increment

No general HTML parser/error recovery, browser CSS engine, shaping, bidi, ligatures, textPath, vertical writing, external fonts, network/filesystem access, or arbitrary nested SVG rendering. Keep the renderer standard-library-only; the optional adapter remains isolated.

**Status: Planned.** L982's glyph painter and ordered family fallback are internal primitives only. Positive-size `foreignObject` remains fail-closed until steps 1–5 are implemented and end-to-end regressions exist.


## L983 progress — resolve local SVG viewport geometry (2026-12-17)

Added a bounded geometry resolver for an SVG-namespace `foreignObject`. It resolves x/y/width/height against the active viewport and computed font context, applies the existing SVG geometry-size constraint logic, preserves zero-sized geometry, and rejects invalid node identity, non-finite context/results, negative extents, and excessive coordinates/extents. Regressions are grouped in `engine_viewport_test.go` for percentage/em resolution, zero height, invalid viewport context, wrong element, and ordinary valid geometry.

This is the first geometry primitive only. It is not yet called by the main render traversal; positive-size foreignObject remains fail-closed. Transform application, clipping, XHTML style integration, and font metric units remain pending.

Evidence: **Authored — unverified**. No gofmt, compile, Go tests, vet, race tests, or independent renderer comparison are claimed. Next increment: use the resolved rectangle to construct and validate the transformed foreignObject viewport clip, including the destination/device bounds and inherited SVG clip compositing boundary.


## L983 progress — transformed viewport clip (2026-12-17)

Added `foreignObjectViewportDeviceClip`: it resolves the bounded local viewport geometry, transforms its four corners into device space without reducing rotation/skew to an axis-aligned bounding box, then intersects the polygon with the destination surface rectangle. The surrounding SVG render layer remains responsible for inherited SVG clip-path and ancestor clipping. Grouped tests cover rotated geometry, destination-bound containment, zero-sized viewports, and fully off-surface viewports.

This remains a preparatory primitive, not ordinary SVG rendering support: the helper is not yet called by `renderNodeContent`, and positive-size foreignObject still fails closed. Next increment: define the safe traversal/compositing boundary and connect XHTML layout and paint only after inherited clipping and failure atomicity are preserved.

Evidence: **Authored — unverified**. No gofmt, compile, Go tests, vet, race tests, or independent renderer comparison are claimed.


## L983 progress — outer viewport clip at paint boundary (2026-12-17)

Refactored the foreign layout painter through `paintForeignLayoutTreeClipped`. The existing API remains as a compatibility wrapper; the new entry point accepts the already-transformed outer foreignObject viewport polygon and intersects it with each XHTML box's transformed geometry and inherited overflow clip before painting into the existing budget-owned staging layer. Invalid/non-convex viewport clips are rejected before allocation or destination mutation. Tests in `engine_viewport_test.go` verify pixels outside the outer viewport remain untouched, inside pixels render, invalid clips fail atomically, and temporary pixel accounting returns to zero.

This establishes the paint-boundary contract but is not yet called from ordinary SVG traversal. SVG ancestor clip-path/mask/filter composition, style inheritance, and the font-size/device-metric contract remain pending; positive-size foreignObject stays fail-closed.

Evidence: **Authored — unverified**. No gofmt, compile, Go tests, vet, race tests, or independent renderer comparison are claimed. Next: implement explicit inherited XHTML computed-style context from the SVG foreignObject element without leaking unsupported SVG paint properties into XHTML.


## L983 progress — inherited SVG text context (2026-12-17)

Added `foreignObjectInheritedTextMetrics` to transfer the supported inherited text properties from the SVG ancestor chain into the bounded XHTML layout context: computed host font size, font-family, font-style, font-weight, white-space, and color. It resolves the supported custom-property substitution path, validates the bounded white-space/color subset, handles CSS-wide inherit/unset/initial keywords conservatively, and deliberately does not leak SVG fill/stroke or other SVG paint properties into XHTML text styling. Grouped tests cover ancestor inheritance, foreignObject override, host font-size propagation, exclusion of SVG fill, and fail-closed unsupported values.

This helper is not yet consumed by ordinary SVG traversal. The current font-size to CSS-pixel/device metric conversion and full text painting contract remain unconnected; positive-size foreignObject remains unsupported.

Evidence: **Authored — unverified**. No gofmt, compile, Go tests, vet, race tests, or independent renderer comparison are claimed. Next: define and test the CSS-pixel to SVG user-unit conversion using the complete affine transform and font metrics contract before connecting layout and painting.


## L983 progress — affine device font metrics (2026-12-17)

Added `resolveForeignObjectDeviceFontMetrics`, which reports transformed CSS-em axis lengths plus the minimum and maximum singular-value scales for the complete affine linear transform. It preserves anisotropic scale and shear information instead of guessing one scalar from glyph bounds. Tests cover identity, non-uniform scale, rotation, shear, zero font size, singular transforms, and non-finite inputs.

Important boundary: this helper defines geometry/validation only. It is not consumed by the font provider or glyph painter. The current `FontFace.Glyph(rune)` contract has no requested-size parameter, so a correct font-size-to-glyph-raster contract still requires an explicit API decision; no size scaling is inferred here. Ordinary SVG traversal remains unconnected and positive-size foreignObject remains unsupported.

Evidence: **Authored — unverified**. No gofmt, compile, Go tests, vet, race tests, or renderer comparison are claimed. Next: inspect and evolve the public FontFace/FontProvider sizing contract (including compatibility strategy), then test glyph masks and advances against that contract before renderer integration.


## L983 progress — explicit-size font face contract (2026-12-17)

Added the optional public `FontFaceAtSize` interface without changing the existing `FontFace` method set. Its contract requires Glyph mask/bounds/advance and pair kerning to use the same CSS-pixel units for the requested font size; the renderer applies the SVG affine transform exactly once.

The foreignObject painter now requests sized glyphs and sized kerning using each computed run's CSS `font-size`. Legacy faces remain source-compatible but fail closed for this sized text path instead of silently painting at an unspecified size. Added adapter and measurement tests for size propagation, consistent advances/kerning, and legacy rejection.

This remains an internal painter capability, not ordinary SVG traversal support. Evidence: authored — unverified. No gofmt, compile, tests, vet, race, or rendering comparison is claimed.


## L983 progress — sized glyph raster verification groundwork (2026-12-17)

Extended the consolidated viewport/text tests with a deterministic size-aware fake face. The painter test now verifies that a 2 CSS-pixel glyph mask is transformed by a non-uniform SVG affine transform (2x horizontally, 3x vertically), and checks both the covered device-space region and an outside pixel. Added a transactional rejection test proving a legacy-only face cannot partially paint when the sized contract is required. Updated the existing registered-glyph painter fixture to request an explicit size.

These are authored tests only; no local Go toolchain/test execution or renderer comparison is claimed. The painter is still not reachable from ordinary SVG traversal. Next: validate the font-size-to-line-box relationship (baseline, ascent/descent and line-height), then build a full parsed-SVG foreignObject integration test behind the existing fail-closed gate.


## L983 progress — explicit-size vertical font metrics contract (2026-12-17)

Added the optional public `FontMetrics` value and `FontFaceMetricsAtSize` extension. Ascent and descent are positive CSS-pixel distances from the baseline; lineGap is non-negative extra leading. The internal adapter validates finite, bounded values and rejects unsupported legacy faces. Consolidated tests cover a valid 20px metric set, invalid requested sizes, legacy rejection, and invalid negative descent.

This defines the provider contract only. The current XHTML line-box baseline still uses the existing provisional font-size-derived placement; vertical metrics are not yet consumed to position lines. Do not claim improved baseline fidelity or ordinary SVG foreignObject support. Next work must define how mixed-size inline runs contribute ascent/descent/line-gap to a line box before connecting metrics to layout.


## L983 progress — vertical metrics consumed by line painting (2026-12-17)

The XHTML line representation now retains its top edge separately from the baseline and grows its line-box height when an inline run requests a larger line-height. The painter pre-resolves each run's font faces, obtains explicit-size vertical metrics, combines the maximum ascent, descent and line gap across runs, and centers the resulting baseline within the line box. A line box shorter than the combined vertical metrics is rejected before glyph painting. The painter then uses the computed baseline for all glyph runs in that line.

Consolidated tests cover mixed-size metric aggregation, undersized-line rejection, line-box expansion for a larger inline run, and affine glyph painting using the measured baseline. Tests are authored but not executed in this environment. The resolver currently uses the first available face in each run's family list for vertical metrics; per-glyph fallback metric reconciliation remains a follow-up. Ordinary SVG traversal is still disconnected and protocol coverage is unchanged.


## L983 progress — per-glyph fallback vertical metrics (2026-12-17)

Corrected mixed-size line metric collection to follow the face that actually supplies each glyph. Before choosing the shared line baseline, each run is measured without painting; only distinct fallback faces selected by real glyph placements contribute their explicit-size ascent, descent, and line gap. Faces that are merely present later in the family list no longer distort the line box, and a face that supplies fallback glyphs can no longer be ignored in favor of the first family. The final paint pass still remeasures at the computed baseline, preserving the existing staged/atomic paint boundary.

Grouped regressions in engine_viewport_test.go cover primary-plus-fallback glyph metrics, mixed-face baseline aggregation, and invalid vertical metrics on an unused family being ignored. This remains an internal painter improvement: ordinary SVG traversal is not connected, and positive-size foreignObject remains unsupported. Tests are authored but have not been executed; protocol coverage is unchanged.

Next L984: define and implement the smallest transactional integration from a parsed SVG foreignObject node into bounded XHTML parsing, inherited SVG transform/clip context, layout, and the existing clipped staging painter. Preserve the current fail-closed behavior until the complete path can commit atomically; do not expose partial rendering.


### L983 follow-up — per-glyph fallback vertical metrics (2026-12-17)

Vertical metrics are now gathered from the actual fallback face selected for each glyph in a run, rather than assuming the first declared family supplies every glyph. Unused fallback faces do not contribute metrics. Tests cover primary/fallback metric aggregation, ignoring unused fallback faces, and the resulting common baseline. The prior fallback-metric reconciliation item is therefore closed for the currently supported glyph-selection path; shaping and cluster-level fallback remain outside scope. Tests remain unexecuted here and ordinary SVG traversal is still not connected.


## L984 progress — SVG traversal integration (2026-12-17)

Connected the positive-size SVG foreignObject branch to the existing bounded XHTML tree builder, inherited SVG text context, XHTML box layout, and clipped staging painter. The SVG viewport geometry is resolved in the active user viewport; the XHTML local origin is translated by foreignObject x/y exactly once; the viewport quadrilateral is transformed and intersected with the destination bounds; the existing ancestor clip-path wrapper remains in force. The staging painter now accepts a group-opacity value so the foreignObject subtree is composited as one unit. Layout accepts inherited text metrics rather than silently resetting every document to a hard-coded 16px default.

Grouped end-to-end tests were added to engine_viewport_test.go for actual Render traversal, translated XHTML background painting, clipping outside the foreignObject viewport, and fail-closed text rendering without an explicitly configured font provider. Tests are authored but not executed in this environment. This is the first connected render path, not complete HTML/SVG foreignObject conformance: CSS remains deliberately restricted, text requires an explicit registered size-aware font, nested SVG paint is still not delegated, and integration behavior under every reference/compositing feature requires further tests.

Next L985: validate traversal integration against SVG inherited opacity/clip/mask/filter/reference scopes and nested SVG content; add rollback and budget tests for failure after XHTML layout begins. Expand supported XHTML/CSS only after these integration invariants are verified.


## L985 progress — SVG compositing interaction regressions (2026-12-17)

Added Render-level coverage for foreignObject as a completed SVG graphics object: its own clip-path constrains the staged XHTML surface, its opacity is applied once at final surface composition, and an SVG mask constrains the completed XHTML result. These tests exercise the existing outer renderNode clip/mask wrappers rather than duplicating those effects inside the XHTML painter. The tests are authored but not executed in this environment; no passing test claim is made.

Inspection also confirmed that the parser recognizes an SVG <svg> descendant inside foreignObject, but XHTML flow layout deliberately rejects it with `nested SVG foreignObject layout integration`. Next L986: implement a bounded nested-SVG paint item that preserves mixed-content order, maps the nested viewport into the XHTML box, delegates painting to normal SVG traversal with inherited IDs/reference stacks/resource budget, and keeps failure atomic. Add end-to-end nested-SVG tests before changing the fail-closed behavior.


## L985 follow-up — use references and nested-SVG guard (2026-12-17)

Added a Render-level regression for an XHTML fragment hosted in `defs` and instantiated through SVG `<use>` with x/y translation. This verifies that the normal use/reference traversal reaches the same foreignObject layout and staged painter, rather than relying only on direct-tree tests. Added a focused L986 guard test confirming that mixed XHTML/SVG source order and the original nested SVG subtree survive tree construction, while layout continues to fail closed with `ErrUnsupportedElement` until delegated viewport mapping and atomic painting exist. Both tests are authored but unexecuted here.

Next L986 implementation boundary: represent nested SVG as an ordered replaced-content paint operation with a resolved local viewport; invoke normal SVG traversal with the current document ID map, use/clip cycle stacks, inherited SVG style, viewport context, and shared temporary-surface budget. Preserve the foreignObject staging surface as the sole commit point. Do not relax the fail-closed layout branch until this delegated operation and rollback coverage are implemented.


## L986 progress — nested SVG viewport paint planning (2026-12-17)

The foreignObject layout planner now recognizes a nested SVG as an ordered replaced-content paint item in block flow. The first deliberately narrow viewport subset accepts explicit positive fixed `width` and `height` values (unitless user units or supported absolute units), preserves the source SVG subtree, positions the viewport after preceding XHTML text, and advances subsequent flow by the viewport height. Percentage/intrinsic sizing is rejected until containing-block and viewport negotiation are implemented. The paint dispatcher still returns `ErrUnsupportedElement` for this item: no nested SVG pixels are emitted yet. This preserves fail-closed behavior while separating layout planning from the remaining delegated painter.

Next: implement a callback-based nested SVG paint operation that delegates to `renderNode` with a cloned root whose x/y are replaced by the XHTML layout position and whose fixed viewport dimensions are explicit. Render into a dedicated budget-owned sublayer, apply the effective XHTML/foreignObject clip polygon before compositing into the parent staging surface, and preserve inherited style, IDs, reference stacks, viewport context, and error rollback. Add tests for viewBox mapping, transforms, clipping, and failure atomicity before enabling the operation.

## L992 progress — nested SVG transform composition (2026-12-18)

Added a grouped Render-level regression in the existing `engine_viewport_test.go` for a nested SVG with its own `x`/`y` viewport placement and `transform="translate(...)"`. The fixture verifies that the XHTML flow offset, outer foreignObject origin, nested SVG position, and nested SVG transform are composed exactly once; it also checks the untranslated location and the outer viewport boundary remain transparent.

This closes one source-level interaction gap in the L986 nested-SVG delegation path. It does not establish runtime correctness: no Go compiler, gofmt, focused/full tests, vet, race checks, or independent renderer comparison were run in this remote-edit session.

### Next increment L993

Continue the nested-SVG protocol interaction matrix in the same `engine_viewport_test.go`: exercise transformed nested SVG content under foreignObject group opacity and under a transformed ancestor SVG group, then cover nested-SVG reference failures and temporary-surface budget rollback at the Render boundary. Keep fixed positive width/height as the only accepted nested-SVG viewport sizing mode until percentage/intrinsic containing-block rules are explicitly designed. Do not broaden the accepted XHTML or CSS subset as part of these geometry tests.

## L993 progress — nested SVG ancestor transform and opacity (2026-12-18)

Added a Render-level regression to the existing `engine_viewport_test.go` that places nested SVG content inside a foreignObject under an SVG group with both a translation and 0.5 opacity. The test checks the transformed pixel location, confirms the untransformed location remains transparent, verifies the foreignObject viewport still clips the nested content, and expects a single group-opacity application to the completed foreignObject output.

Evidence remains **Authored — unverified**. This remote GitHub edit did not execute gofmt, compilation, focused/full Go tests, vet, race checks, or independent-renderer comparison.

### Next increment L994

Add failure-path coverage at the public Render boundary for nested SVG references and shared temporary-surface exhaustion. Verify an error leaves no partially committed foreignObject pixels and that all temporary-surface reservations are released. Keep the nested viewport fixed-size and preserve the existing fail-closed behavior for unsupported nested content.

## L994 progress — nested SVG failure atomicity and shared surface budget (2026-12-18)

Added two public-Render regressions to the existing `engine_viewport_test.go`:

- `TestForeignObjectNestedSVGInvalidTransformAbortsRender` places valid painted siblings and an XHTML background before a nested SVG with an invalid transform. It requires the Render call to return `ErrUnsupportedTransform` and no image, guarding against exposing a partially committed foreignObject result.
- `TestForeignObjectNestedSVGTemporarySurfaceBudgetExhaustion` uses a 3000×3000 output so the outer foreignObject staging surface fits the 16M-pixel temporary budget while the second, delegated nested-SVG surface cannot. It requires `ErrTemporaryPixelLimit` and a nil image, exercising shared budget enforcement at the nested delegation boundary.

The tests deliberately reuse the existing viewport test file. They do not claim to observe internal release counters through the public API; direct allocation/release accounting remains covered by the lower-level painter and temporary-surface budget tests.

Evidence: **Authored — unverified**. No gofmt, compilation, focused/full tests, vet, race checks, or independent renderer comparison were run during this remote edit.

### Next increment L995

Inspect and strengthen direct callback-level rollback tests so a nested delegate failure after it has painted into its private stage cannot mutate the parent staging surface, and verify temporary pixel reservations return to baseline after both delegate errors and successful retries. Then proceed to nested SVG reference-scope cases (outer-document IDs, shadowing, and cycle/depth limits) before expanding the fixed-size viewport subset.

## L995 progress — nested delegate reservation rollback (2026-12-18)

Added `TestForeignObjectNestedSVGDelegateReleasesNestedSurfaceOnFailure` to the existing `engine_viewport_test.go`. Unlike the public Render-level budget case, this callback-level regression allocates an additional nested-SVG surface from the shared temporary budget, composites into the private foreignObject stage, and then injects a delegate error. It asserts the caller destination remains byte-for-byte unchanged and the shared pixel reservation returns to zero. The same destination, layout plan, and budget are then reused for a successful delegate retry, which must commit the expected pixel and again leave zero outstanding temporary pixels.

This complements the existing L989 rollback/retry test: together they exercise both the outer foreignObject transaction and a nested delegate's own temporary allocation lifetime. Tests are authored but unexecuted; no gofmt, compilation, focused/full tests, vet, race checks, or external renderer comparison were performed.

### Next increment L996

Close the nested-SVG reference-scope matrix before widening viewport sizing: test local ID shadowing against an outer document ID, ensure a nested SVG's local reference wins within its own subtree while siblings still resolve the outer definition, and verify missing/wrong-type references remain fail-closed without leaking staged output. Keep these grouped with existing foreignObject Render tests in `engine_viewport_test.go`.

## L996 progress — nested SVG reference scope and local ID shadowing (2026-12-18)

Added `TestForeignObjectNestedSVGLocalIDShadowingDoesNotLeakToSibling` to the existing `engine_viewport_test.go`. The fixture defines a green paint server in the outer SVG document and a red paint server with the same ID inside the first nested SVG. It asserts the first nested SVG resolves its local red definition while a following sibling nested SVG, which has no local definition, still resolves the outer green definition. This checks both local-over-outer precedence and that the local shadow does not escape into sibling nested documents.

Together with the existing L989 local-gradient test and L990 outer-gradient test, this expands reference-scope coverage without creating another test file. Evidence is **Authored — unverified**; no gofmt, compile, focused/full tests, vet, race checks, or independent renderer comparison were run.

### Next increment L997

Continue reference-target failure semantics in the same grouped test file: cover a missing paint-server ID and an ID bound to the wrong SVG element type from inside nested SVG content, asserting that neither case paints stale pixels or leaks content outside the nested viewport. Also verify a failed nested reference does not poison a later sibling that uses a valid outer paint server. Keep the current fixed positive nested viewport restriction.

## L997 progress — nested SVG unresolved and wrong-type paint references (2026-12-18)

Added `TestForeignObjectNestedSVGInvalidPaintReferencesDoNotPoisonSibling` to the existing `engine_viewport_test.go`. Three consecutive nested SVG viewports exercise reference failure behavior:

- A missing paint-server ID without fallback must remain transparent.
- An ID that resolves to a non-gradient element, when used as a gradient paint server with an explicit SVG2 fallback, must paint the fallback color.
- A following sibling nested SVG must still resolve a valid gradient declared by the outer SVG document.

The test also checks that the final nested viewport does not paint outside the foreignObject boundary. This complements L996 local-ID shadowing and the existing outer/local gradient reference cases. Evidence is **Authored — unverified**; no gofmt, compile, focused/full tests, vet, race checks, or independent renderer comparison were run.

### Next increment L998

Extend the nested SVG reference matrix beyond paint servers: verify missing and wrong-type references used by `<use>` and clip-path fail closed, unwind their reference stacks, and do not affect subsequent valid siblings. Keep cycle/depth behavior bounded and tests grouped in `engine_viewport_test.go`. Do not expand XHTML/CSS or nested viewport sizing until these reference interactions are covered.

## L998 progress — nested SVG use and clipPath invalid-reference behavior (2026-12-18)

Added two grouped Render regressions to `engine_viewport_test.go`:

- `TestForeignObjectNestedSVGUseMissingAndWrongTypeReferences`: a missing `<use>` target and a target resolving to a non-graphics `linearGradient` must paint no pixels; a later sibling `<use>` of a valid graphics group must still paint.
- `TestForeignObjectNestedSVGClipPathMissingAndWrongTypeReferences`: missing and wrong-type clipPath URLs behave as an absent clip resource (the target geometry remains visible, matching the renderer's current SVG invalid-resource handling); a subsequent valid clipPath still clips to its geometry.

The distinction is intentional: unresolved `<use>` has no referenced instance to paint, while an invalid clip-path resource is treated as no clip rather than suppressing the target element. The valid sibling cases guard against reference-scope state leaking from either invalid reference. Evidence is **Authored — unverified**; no gofmt, compile, focused/full tests, vet, race checks, or independent renderer comparison were run.

### Next increment L999

Add explicit public-Render coverage for nested-SVG `<use>` reference cycles and the exact shared cross-kind depth boundary when the use is nested beneath clipPath/mask references. Existing tests cover a basic use cycle, use-stack cleanup after a delegate failure, and helper-level combined depth accounting; close the integration gaps without duplicating those tests. Then move to nested SVG viewport sizing and percentage/physical-unit geometry cases.

## L999 progress — nested SVG use-cycle sibling isolation (2026-12-18)

Added `TestForeignObjectNestedSVGUseCycleDoesNotPoisonSibling` to the existing `engine_viewport_test.go`. The public-Render fixture places a cyclic pair of outer-document `<g>` targets inside one nested SVG, then renders a second nested SVG that references a valid outer-document target. It asserts the cyclic instance paints nothing and the later sibling still paints opaque green. This complements the existing standalone nested-SVG cycle termination test and the lower-level use-reference stack unwind/retry test, covering cycle containment across separate foreignObject nested-document scopes.

The current direct tests already exercise the aggregate reference-depth rejection for use, clipPath and mask, including no destination mutation and no temporary pixel reservation at the rejected boundary. The added public integration case therefore focuses on the uncovered sibling-isolation behavior rather than duplicating those unit-level boundary checks. Evidence is **Authored — unverified**; no gofmt, compile, focused/full tests, vet, race checks, or independent renderer comparison were run.

### Next increment L1000

Begin the nested SVG viewport geometry subset while retaining the fixed-size replaced-content boundary: cover percentage width/height resolution against the XHTML containing block, explicit nested viewBox mapping, and zero/negative/invalid viewport dimensions. Verify clipping at all four edges and that invalid nested viewport geometry does not expose partial output or affect following foreignObject siblings. Keep related tests in `engine_viewport_test.go`; defer broader CSS layout and external-resource support.

## L1000 progress — percentage and zero-sized nested SVG viewports (2026-12-18)

Added two public-Render regressions to `engine_viewport_test.go`:

- `TestForeignObjectNestedSVGPercentageViewportUsesContainingBlock`: a nested SVG uses percentage x/y and width/height inside a fixed XHTML containing block, with a non-zero viewBox origin and `preserveAspectRatio="none"`. Pixel assertions verify the expected offset, scale, and viewport edge clipping.
- `TestForeignObjectNestedSVGZeroViewportDoesNotPoisonSibling`: a zero-width nested SVG paints nothing, while the immediately following valid nested SVG still paints.

The existing renderer already resolves nested SVG percentage geometry through `nestedSVGViewportSizeInParent` and `nestedSVGViewportOrigin`; these tests make that behavior explicit at the public Render boundary. Negative dimensions and malformed dimension tokens remain for a follow-up focused increment after the percentage geometry tests are verified. Evidence is **Authored — unverified**; no gofmt, compile, focused/full tests, vet, race checks, or independent renderer comparison were run.

### Next increment L1001

Complete nested SVG viewport invalid-dimension behavior: negative width/height computing to auto, invalid/variable dimension fallback, zero viewBox extents, and malformed viewBox rejection. Add edge assertions for clipping on all four viewport boundaries and ensure malformed geometry fails transactionally without affecting later siblings. Keep the cases grouped in `engine_viewport_test.go`; then proceed to physical-unit viewport lengths.

## L1001 progress — negative nested SVG viewport dimensions (2026-12-18)

Added `TestForeignObjectNestedSVGNegativeViewportDimensionsUseAutoSize` to the existing `engine_viewport_test.go`. The public-Render fixture supplies negative width and height on a nested SVG inside a fixed XHTML containing block. Per the existing SVG sizing path, negative viewport dimensions compute to auto and auto resolves to the containing viewport. Pixel assertions check all four included corners and all four outside edges, including overflow content that must remain clipped.

Existing lower-level and public coverage already exercises zero viewBox extents, malformed viewBox parsing, percentage sizing, and transformed viewport clipping. This increment therefore adds the missing negative-dimension integration case rather than duplicating those checks. Evidence is **Authored — unverified**; no gofmt, compile, focused/full tests, vet, race checks, or independent renderer comparison were run.

### Next increment L1002

Add public foreignObject integration coverage for physical-unit nested viewport width/height and x/y (inches, millimetres, centimetres, and points), comparing equivalent absolute lengths and percentage dimensions where useful. Verify fractional device-pixel boundaries and all four viewport edges; then audit invalid numeric dimension tokens and malformed computed values against the established initial-value behavior. Keep tests grouped in `engine_viewport_test.go` unless an existing module-specific file is clearly more appropriate.

## L1002 progress — physical-unit nested SVG viewport lengths (2026-12-18)

Added `TestForeignObjectNestedSVGPhysicalUnitViewportLengths` to `engine_viewport_test.go`. The public Render fixture combines inch-based x, millimetre-based y, centimetre-based width, and point-based height inside a fixed XHTML containing block. The chosen values convert to CSS-pixel viewport geometry with a fractional horizontal origin. Assertions probe all four inner edges, immediately adjacent outside pixels, and the foreignObject clipping boundary. The test ensures physical-unit conversion, XHTML flow offset composition, and nested viewport clipping work together rather than only validating the standalone length helper.

Evidence is **Authored — unverified**; no gofmt, compile, focused/full tests, vet, race checks, or independent renderer comparison were run.

### Next increment L1003

Audit invalid physical-unit and numeric dimension tokens on nested SVG viewports through the public foreignObject path. Add a compact table covering unsupported units, non-finite values, malformed numeric suffixes, and CSS custom properties that become invalid at computed-value time. Compare output to the SVG initial/auto geometry behavior already established by the lower-level tests, and verify later sibling content remains unaffected. Keep tests grouped in `engine_viewport_test.go`.

## L1003 progress — invalid nested SVG viewport lengths (2026-12-18)

Added `TestForeignObjectNestedSVGInvalidViewportLengthsUseFallbacks` to `engine_viewport_test.go`. The public foreignObject Render test compares malformed nested viewport geometry against an explicit zero-origin, auto-sized reference. Its table covers unsupported viewport units, malformed unit suffixes, non-finite numeric values, and custom properties whose substituted token streams are invalid for length properties. The image comparison checks the combined x/y and width/height fallback behavior without duplicating the lower-level parser tests.

The implementation audit found the existing length resolver already rejects unsupported units and non-finite conversions by returning the supplied fallback; nested SVG width/height pass the containing viewport as fallback, while x/y pass zero. This increment adds integration evidence and does not change renderer behavior.

Evidence is **Authored — unverified**; no gofmt, compile, focused/full tests, vet, race checks, or independent renderer comparison were run.

### Next increment L1004

Review nested SVG viewport sizing across font-relative units (`em`, `rem`, `ex`) and CSS custom-property inheritance. Confirm which font-size and root-font-size values are passed into nested viewport geometry after XHTML layout and ancestor CSS cascade. Add public Render coverage for relative-unit width/height and x/y, including nested inheritance and a following sibling to detect scope leakage. If the foreignObject-specific viewport path intentionally does not support a unit, document and test its defined fallback rather than silently broadening support.


## 2026-12-18 — SVG path-distance dependency note (L1431)

The renderer's current element dispatch returns `ErrUnsupportedElement` for `text`. Consequently, `textPath` cannot yet be rendered, and SVG 2 path-distance behavior for text-on-path is not implemented. This is a dependency, not a narrow `path-length` dash-calibration defect: a correct implementation first requires text shaping/layout, glyph placement, text-anchor/direction handling, path traversal and startOffset semantics, and a stable text paint pipeline. Do not add `textPath` to the supported feature matrix until those prerequisites and the relevant SVG text clauses have tests. The existing text-layout roadmap remains the prerequisite workstream.



## L2157 — parser and renderer boundary clarification (2026-12-19)

Source inspection confirms that ordinary SVG character data is not currently retained in the generic `svgNode.text` or ordered `svgNode.content` representation. The parser retains text for style elements and for the bounded foreignObject mixed-content path only. The main SVG renderer also explicitly rejects `text`. Consequently, the existing font-provider, glyph-rasterizer, and foreignObject painter work must not be described as SVG `text` support.

Before Phase 2C layout work can be exposed through SVG, Phase 2A must first add an ordered mixed-content representation for ordinary SVG text containers and preserve expanded-name `xml:space` so inherited `default` / `preserve` processing can be computed. The representation must retain source-character positions independently of eventual glyph count. Keep `text`, `tspan`, `tref`, and `textPath` fail-closed until their respective content/reference/layout semantics are implemented. Preserve the existing foreignObject mixed-content behavior and its resource bounds.

### Next parser increment L2158

Define the text-content node representation and XML-space inheritance algorithm. Add focused cases to existing `xml_test.go` for interleaved text and child spans, CDATA boundaries, comments, empty spans, explicit `xml:space=default/preserve`, inherited overrides, and unsupported XML-space values. These tests should assert source order and effective whitespace mode, not prematurely assert rendered glyph pixels. Do not begin production glyph rendering until the Pattern entry gate is met.



## L2158 — text parser baseline and gate status (2026-12-19)

A baseline test now pins the current parser limitation for ordinary SVG text: mixed character data around a `tspan`, including CDATA, is not retained as an ordered text/child sequence. The parser only sets `hasText` for these nodes and preserves child elements separately. The test lives in existing `xml_test.go`; it is authored but has not been executed. It must be updated when the new model is introduced rather than retained as a permanent expected limitation.

The parser already stores explicit per-element `xml:space` declarations under the expanded XML namespace key, including declarations using an alternate prefix. It does not yet compute inherited effective whitespace mode. Avoid duplicating namespace-preservation tests; add inheritance tests alongside the eventual text-tree builder.

**Gate status:** Pattern acceptance remains incomplete and its accumulated regressions are still marked authored/unverified. Therefore production SVG text layout and glyph rendering remain gated, but parser-only SVG text capture is now authorized as a parallel protocol-coverage task. The intended model is an ordered sequence of text segments and child-element references, with source character offsets preserved independently of glyph count; effective `xml:space` is computed during text-tree construction. The generic parser must continue preserving existing foreignObject mixed-content behavior and resource limits. CI is ignored; local execution and reference evidence remain separately tracked.


## L2159 — Explicit SVG Text versus foreignObject boundary (2026-12-20)

The current font abstractions and optional x/image adapter must not be mistaken for SVG Text support. `FontProvider` is wired to the bounded foreignObject rendering path; `foreignObject` contains XHTML content and is a separate embedding/layout feature. The main SVG element renderer still rejects ordinary `<text>`. This means `<text>`, `<tspan>`, `<tref>`, and `<textPath>` remain unsupported in the SVG document tree.

The generic XML node model retains ordered foreignObject mixed content, but ordinary SVG nodes retain child elements separately and only a text-presence marker. Before layout, implement the Phase 2A ordered text/child representation and inherited `xml:space` processing described above. Do not expose the existing glyph contracts as SVG text support, and do not bypass the Pattern acceptance entry gate.

**Current status:** audit complete; parser/layout/raster implementation not started; production text work remains gated. No test execution or conformance acceptance is claimed.

## L2160 — DEV-174 parser-first authorization (2026-12-22)

Parser-only work is authorized before Pattern Phase 1 closes because retaining XML character data and child order does not enable text rendering or change paint output. Implement only the ordered SVG text-content representation and effective inherited xml:space model. Keep text layout, font selection, shaping, glyph rasterization, and textPath gated until the non-CI Pattern acceptance evidence is complete. Add parser regressions to the existing xml_test.go; do not create a separate text_parser_test.go.

Status: scope authorized; implementation and tests not yet started. CI is ignored by user instruction; no CI evidence is requested or used.
