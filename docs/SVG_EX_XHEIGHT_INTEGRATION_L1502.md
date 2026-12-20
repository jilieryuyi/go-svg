# SVG `ex` selected-font integration plan — L1502

Date: 2026-12-18  
Branch: `main`  
Base commit: `085fa583fbde3a8cb0ea96d5ea1abf4b25a8fcad`

## Goal

Complete the L1501 resolver plumbing by connecting the selected font's actual x-height to SVG/CSS length evaluation at the render sites that have a selected font. Preserve the CSS fallback of 0.5em whenever x-height cannot be determined. Do not claim full `ex` conformance until the render behavior is exercised.

## Current evidence

- `font.go` exposes the backward-compatible optional `FontFaceXHeightAtSize` interface.
- `engine.go` adapts and validates provider-supplied x-height, and `lookupForeignFontXHeightAtSize` can query a resolved foreignObject face.
- `svgCSSMathLength`, `nestedSVGLengthWithFont`, `svgViewportLength`, and `svg11ClipBounds` accept an optional x-height and use 0.5em when it is absent or invalid.
- ForeignObject layout now resolves the lowercase `x` glyph through the render-scoped font fallback chain before evaluating node `ex` lengths. The x-height of the face that actually supplies `x` is used for that node; unsupported optional metrics retain the 0.5em fallback, while provider errors propagate. Other SVG geometry/math call sites still need separate render-context integration.
- The renderer's explicit font-provider/fallback-chain path is presently in foreignObject text layout. It resolves faces per text run and tracks the actual face index used by glyph placements; that is the right place to derive the selected/fallback face metrics, rather than assuming the first declared family is always selected.
- The repository's known `cmd/svg2image/main.go` import path mismatch prevents Go package compilation in CI. Per user instruction, do not block feature work on that issue and do not describe unexecuted tests as passing.

## Ordered implementation checklist

| ID | Task | Status | Progress |
|---|---|---|---:|
| L1502-A | Trace all SVG/CSS `ex` consumers and classify which render paths have a selected font available (ordinary SVG text, foreignObject text, nested SVG, Pattern, Marker, clip, CSS math). | Complete | 100% |
| L1502-B | Define selected-font semantics for fallback chains: use the actual face selected for the glyph/property; distinguish unsupported x-height from provider errors; use 0.5em only when measurement is unavailable/impractical. | Complete | 100% |
| L1502-C | Thread x-height through the foreignObject style/layout length paths without changing existing public interfaces or causing a second font resolution/ownership transfer. | In progress | 70% |
| L1502-D | Thread x-height into SVG geometry, nested viewport, Pattern/Marker clip, and other SVG length call sites only where the rendering context can identify the selected font; retain fallback elsewhere. | In progress | 45% |
| L1502-E | Add provider-backed Render pixel tests using at least two distinct ratios (for example 0.62em and 0.38em), plus missing metric, invalid metric, fallback-chain selection, and provider-error cases. Keep tests in existing `engine_viewport_test.go` or the existing relevant module test file. | In progress | 60% |
| L1502-F | Run gofmt, focused tests, `go test ./...`, and `go vet ./...` when a usable Go environment is available; compare representative output with an independent SVG renderer. Record exact commands and outcomes. | Pending | 0% |

## 2026-12-18 implementation update (commit `c586c9c`)

- Added `foreignTextRunXHeightsAtSize`: it reuses the existing glyph measurement/fallback selection, returns x-height keyed by the actual face index used by glyph placements, and never queries unused fallback faces.
- Optional x-height capability absence (`ErrUnsupportedElement`) is omitted from the result so the consuming CSS length resolver can use 0.5em. Other provider/metric errors are propagated rather than hidden.
- Extended the existing `engine_viewport_test.go` fallback test face and added tests for distinct primary/fallback ratios (0.62em/0.38em), unused fallback faces, unsupported metrics, and provider errors.
- This is a reusable resolver primitive; it is **not yet wired into an SVG `ex` length consumer**, so render-time conformance remains incomplete.
- Tests have not been executed in this environment. The new tests are authored, not verified.

## 2026-12-18 foreignObject relative-length update (commit `ebb1717`)

- Added `parseForeignCSSLengthWithFont` for bounded foreignObject layout. It resolves `em`, `ex`, and `rem` alongside the existing absolute CSS units, validates finite/non-negative results, and preserves the existing extent limit.
- Threaded the inherited/current font-size context into XHTML `font-size`, `line-height`, margin, padding, width, and height calculations.
- During the current architecture's layout phase, glyph-selected faces are not yet resolved (they are resolved during paint). Therefore this layout integration deliberately uses the standards fallback of 0.5em for `ex`; it does **not** claim to consume the selected font's measured x-height. The face-indexed x-height resolver from the preceding update remains ready for a later render-context integration.
- Updated the existing `engine_viewport_test.go` with unit conversion, missing-x-height fallback, inherited font-size, and box-layout assertions. No new test file was added.
- Runtime validation remains pending: no Go compiler/test runner was invoked in this turn.

## 2026-12-18 root-font context correction (commit `4224b5f`)

- Added a render/layout-scoped `rootFontSize` field to foreignObject inherited layout metrics. The root size is initialized from the SVG host's inherited font size and preserved through descendant style calculations.
- This avoids incorrectly treating each descendant's current `font-size` as the `rem` reference.
- Relative-length tests remain grouped in `engine_viewport_test.go`; test execution is still pending.

## 2026-12-18 render-scoped font cache update (commit `9cf98db`)

- Added a cache keyed by requested family/weight/style to `temporarySurfaceBudget`, so repeated foreignObject paint lines reuse the same resolved face and missing-family results are not repeatedly queried.
- Cached faces are registered with render-scoped ownership once and closed once. Cleanup invalidates the cache; resolving after cleanup now fails rather than returning a closed face.
- Added grouped regression coverage for cache hits, cached misses, single ownership/close, and post-cleanup rejection in `engine_viewport_test.go`.
- This reduces repeated provider resolution and establishes the render-scoped face reuse required for the next x-height pre-layout integration. It does not yet make selected x-height affect layout values.
- Go tests remain unexecuted; source and test changes are committed but not runtime-verified.

## 2026-12-18 foreignObject root-rem height correction (commit `ec2e246`)

- Audited the foreignObject CSS length call sites and found the fixed-height path passed the element's current `font-size` as the `rem` reference, unlike width and box-edge parsing, which preserve `rootFontSize`.
- Corrected fixed-height parsing to use `metrics.rootFontSize`. A descendant that increases its font size no longer changes the meaning of `rem` for its own height.
- Added `TestForeignObjectLayoutHeightRemUsesRootFontSize` to the existing `engine_viewport_test.go`, using a 20px root size and a 30px descendant size; `2rem` must resolve to 40px.
- This is a correctness fix for the existing relative-length subset, not selected-font x-height integration. Runtime tests have not been executed.

## 2026-12-18 foreignObject selected-x-height layout integration (commit `23b04ad`)

- Added an x-height field to the internal foreignObject layout metrics context. The inherited root context starts with the standards fallback of 0.5em.
- Before resolving each block/inline node's line-height and box lengths, layout resolves the declared font-family chain through the existing render-scoped font cache and measures the lowercase `x` glyph at that node's computed font size.
- The fallback face that actually supplies `x` determines the node's `ex` metric. This avoids incorrectly taking x-height from the first declared family when that family lacks the metric glyph.
- Applied the selected x-height to `font-size` inherited-unit evaluation (using the parent metric), `line-height`, margin, padding, width, and fixed height. The Render path passes its existing budget/cache into layout; no second font ownership path was introduced.
- Added grouped tests for a fallback face with a 0.62em x-height, unsupported optional x-height fallback, and provider-error propagation. Existing tests continue to cover generic 0.5em behavior and root `rem` handling.
- This completes a meaningful part of L1502-C, but it does not complete all foreignObject semantics or provide end-to-end pixel evidence. L1502-E remains open until Render-level tests execute and cover distinct ratios, invalid metrics, and fallback selection.
- Tests have not been executed; code and test changes are committed but not runtime-verified.

## 2026-12-18 selected x-height inheritance regression update (commit `2b6268c`)

- Expanded the fallback-chain layout test to cover descendant `font-size: 2ex`: the child font size is evaluated using its parent's selected x-height, then the child's own `1ex` width/height use the child's resolved x-height at its computed size.
- The same integration test checks selected x-height for width and fixed height, so the previously found fixed-height fallback-only call site is now covered.
- Updated the parser comment to reflect that Render layout now supplies selected x-height rather than always using 0.5em.
- Tests remain authored but unexecuted.

## 2026-12-18 lazy fallback resolution correction (commit `0de6393`)

- Changed foreignObject x-height selection to resolve font families sequentially and stop as soon as the first face actually supplies lowercase `x`.
- This avoids resolving unused backup families and prevents an error in a later, unused provider entry from incorrectly failing layout. It also avoids opening resources that cannot contribute to the selected x-height.
- Added a regression test with a deliberately failing unused fallback provider; the primary face's 0.38em x-height is selected and the unused family must not be resolved.
- This is a layout-level regression test, not a Render pixel test. Runtime validation remains pending.

## 2026-12-18 invalid metric regression (commit `91ec793`)

- Added a NaN x-height provider metric case to the existing foreignObject x-height error test. Invalid numeric metrics must fail validation rather than being accepted as a computed `ex` basis or silently converted to the unsupported-capability fallback.
- Together with the prior unsupported-capability case, tests now distinguish a missing optional capability (0.5em fallback) from an invalid metric (error) and a provider failure (error).
- Test source has not been executed in this environment.

## 2026-12-18 ordinary SVG nested-viewport x-height integration (commit `53a0d1b`)

- Extended the computed SVG style context with inherited `font-family`, `font-weight`, and `font-style` descriptors. CSS custom-property substitution and CSS-wide inherit/initial/unset handling are applied when computing these descriptors.
- Added `svgComputedFontXHeight`, which uses the existing render-scoped provider cache, resolves families lazily, selects the first face that actually supplies lowercase `x`, and follows the same unsupported-metric fallback versus provider-error distinction used by foreignObject.
- The ordinary SVG Render content path now computes the selected x-height alongside computed font size. Nested SVG viewport width/height and x/y origin length parsing receive that metric, so their `ex` units no longer unconditionally use 0.5em when a measurable face is selected.
- Added `TestNestedSVGViewportUsesSelectedFontXHeight` to the existing `engine_viewport_test.go`, checking 0.62em metrics in nested viewport dimensions and origins.
- This is a bounded first slice of L1502-D. It does not yet cover ordinary shape geometry, `use` positioning, Pattern, Marker, clip paths, or CSS math consumers; those remain explicitly open.
- The test is authored but not executed. No runtime or pixel-render validation is claimed.

## 2026-12-18 basic-shape and use x-height integration (code commit `2e0fdc8`, test commit `7545f31`)

- Threaded the selected computed font x-height into ordinary SVG rect position/size lengths, circle/ellipse centers and radii, rounded-rectangle corner radii, line endpoints, and `use` instance x/y plus use-level referenced-viewport width/height overrides.
- Extended the existing geometry helpers with optional x-height parameters so existing internal callers retain their previous 0.5em behavior until their own selected-font context is available.
- Added `TestSVGShapeGeometryUsesSelectedFontXHeight` to the existing viewport test file. It exercises line endpoints, circle/ellipse radii, rounded-rectangle radii, and use offsets using a 0.62em x-height.
- This advances the ordinary geometry slice but does not yet wire x-height into min/max geometry constraints, image geometry, path point-list attributes, Pattern/Marker, clip paths, or CSS math consumers.
- The helper regression test is authored but unexecuted. No gofmt, compile, package test, or Render pixel result is claimed.

## 2026-12-18 image geometry x-height integration (code commits `9880d6c`, `da72824`; test commit `783f7c8`)

- Geometry-only bounds now compute the node's selected computed-font x-height from the render-scoped provider cache and attach it to the node style context. This allows image geometry consumers to use the same actual face selection rather than assuming 0.5em.
- Threaded x-height through image x/y offsets, explicit width/height, negative-dimension checks (including CSS math), intrinsic/auto sizing entry points, and image min/max width/height constraints. The image replaced-element constraint table now resolves its font-relative limits with the same x-height.
- Added `TestSVGImageSizingUsesSelectedFontXHeight` to `engine_viewport_test.go`, covering image offsets, explicit dimensions, min/max constraints, and a negative `calc()` expression with 0.62em.
- The test is authored but not executed. No compile, gofmt, package test, or Render pixel result is claimed.
- Remaining ordinary SVG consumers include further CSS math/geometry call sites, Pattern/Marker, clip-path bounds, and provider-backed end-to-end pixel tests.

## Guardrails

1. Do not silently treat a provider error as a missing metric. Define and test the error policy explicitly.
2. Do not use a metric from a declared family that did not supply the glyph/run being laid out.
3. Do not repeatedly resolve fonts for each length token; reuse render-scoped resolved faces and existing ownership/budget rules.
4. Do not pass x-height across unrelated SVG coordinate contexts or inherit it as a CSS property.
5. Keep regression tests grouped with existing font/viewport tests; do not create a new test file for this workstream.
6. Do not mark any item runtime-verified until the corresponding Go tests have actually executed.

## Acceptance criteria

L1502 is complete only when the applicable render paths pass provider-backed pixel tests for non-half-em x-heights, fallback behavior is verified, all relevant resolver call sites are audited, and the exact validation state is recorded. This workstream alone is not a claim of 100% SVG 1.1 or SVG 2.0 coverage.
 

## 2026-12-18 selected-x-height geometry-bounds parity (L1503)

- Fixed the analytical geometry-bounds path to pass the computed selected-font x-height through rectangle x/y/width/height and min/max constraints, circle center/radius, ellipse center/radii, and line endpoints.
- The same geometry-only traversal now passes the active x-height into nested SVG viewport sizing, origin, and viewBox mapping. This keeps transform/reference-box measurement aligned with the selected-font-aware render path.
- Added `TestSVGGeometryBoundsUseSelectedFontXHeight` to the existing `engine_viewport_test.go`. The grouped table covers rect, circle, ellipse, and line bounds with a provider-selected 0.62em x-height. No new test file was created.
- Source changes are committed in `a4fe4f1`; the regression is committed in `58ec51e`.
- This closes one geometry/bounds parity gap only. Pattern/Marker and clip resource length consumers, additional CSS math paths, and Render-level pixel acceptance remain open.
- Test source is authored but unexecuted. No gofmt, compilation, `go test`, `go vet`, race/fuzz, or independent-renderer pass is claimed.
