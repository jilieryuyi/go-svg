# SVG Protocol Development Status

Last updated: 2026-12-19

L2067 regression authored: `TestSVGFilterPositiveFilterResPreservesCompositeBlendNamedRegions` exercises the public `Render` path at non-square positive `filterRes` (28×12 for a 14×6 device output). Two disjoint named `feFlood` results pass through `feComposite operator=over` and then a downstream two-input `feBlend`; the pixel matrix asserts the red and green input rectangles remain visible and every pixel outside their union remains transparent. This combines raster-space execution, named-result propagation, and multi-input composition in one targeted regression. Authored only; Go formatting, compilation, focused/full tests, and reference comparison remain unexecuted.

L2066 coordinate-space audit: traced `svgFilterRasterMatrix`, `svgFilterSurfaceContext.deviceRectToRaster`, `svgFilterRasterRectToDevice`, `svgFilterRasterPrimitiveRegion`, `svgFilterRasterPrimitiveInputRegion`, and `svgFilterRequiredRasterPrimitiveInputRegions`. The raster adapter maps dependencies through device space and rounds outward when converting rectangles; the existing test inventory includes `TestSVGFilterRasterSpaceMapsNonSquareUserBounds`, `TestSVGFilterRasterSpaceMapsAndClipsUserSubregions`, `TestSVGFilterRasterMatrixCompositionRoundTrip`, `TestSVGFilterRasterRectToDeviceUsesOutwardBounds`, `TestSVGFilterRequiredRasterPrimitiveInputRegionsAdaptsDevicePlanner`, `TestSVGFilterPrimitiveRegionUsesInvocationRasterContext`, and positive-filterRes render tests. Separate existing tests cover rotated/skewed partial primitive defaults and inverse-bound mapping. No concrete coordinate-space defect was established by static inspection, so no behavior change was made. Wrapped the `filterPrimitiveDefaultBounds` comment in `filter.go`. Inventory/source audit only; tests and formatting remain unexecuted.

L2065 cross-review: reviewed L2058–L2061 test bodies and their nearby `filter.go` region/input-bound helpers. The explicit/implicit `feOffset` input equivalence and two-step named-result chain assertions are internally consistent; L2060 checks both disjoint `feBlend` surfaces and rejects pixels outside them; L2061 checks disjoint `over` and overlapping `in` against the operator-specific expected regions. No concrete semantic defect was established from source inspection, so no production behavior change was made. Corrected a malformed line break in the `filterPrimitiveDefaultBounds` explanatory comment (`filter.go`). This was a static source review only; no formatting, compilation, test, or renderer-parity result is claimed.

L2064 audit: `filter_test.go` already has region-specific Porter-Duff coverage for `out`, `atop`, and `xor`, including `TestSVGCompositePorterDuffOperatorsOnDisjointInputRegions`, `TestSVGCompositePorterDuffPartiallyTransparentDisjointInputs`, and `TestSVGCompositePorterDuffPartiallyTransparentOverlap`. The public pixel matrix `TestSVGFeCompositeAllOperatorsPublicRenderPixelMatrix` also covers the six Porter-Duff/arithmetic operators. No duplicate tests added. Inventory only; runtime validation remains pending.

L2063 audit: the consolidated `filter_test.go` already contains cross-composition render coverage including `TestSVGFilterMaskClipCompositionPreservesPartialAlpha`, `TestSVGFilterOutputIsConstrainedByTargetMask`, `TestSVGFilterOutputIsConstrainedByTransformedClipPath`, `TestSVGFilterMaskAndClipComposeAtNestedViewportBoundary`, `TestSVGFilterSourceGraphicOutsideMaskRegionCanContributeInside`, plus nested viewport and failure-unwind cases. The existing suite also exercises Filter/Mask/ClipPath ordering and partial-alpha preservation. Inventory audit only; tests remain unexecuted.

L2062 audit: no duplicate regression was added because `filter_test.go` already contains `TestSVGFilterPrimitiveRegionAllComponentPresenceCombinations`, `TestSVGFilterPrimitiveRegionNumericEdgeCases`, `TestSVGFilterPrimitiveUserSpaceNegativeFractionalSubregionClipsToFilterRegion`, `TestSVGFilterPrimitiveRegionAllOmittedUsesInputSubregionDefault`, `TestSVGFilterPrimitiveRegionClipsDefaultRegionToViewport`, and `TestSVGFilterMultiInputPrimitiveDefaultRegionUsesClippedOperandUnion`. This is a source/test inventory audit only; those tests have not been executed in this environment.

L2061 regression commits: `9f2b4c77adde8d5818512000e2a367022d008a3a` (test addition) and `3f54ecf4284a34f828b56ec67c9aaf8b73033a13` (imports). The grouped `feComposite` render test covers `over` with disjoint input bounds and `in` with partially overlapping bounds. Authored only; execution and acceptance remain pending.

L2060 test commit: `f3840fe67061deb4e60b7ed7bea3f2b5e828e615`. The case combines two disjoint named flood surfaces through `feBlend` while declaring a full-canvas primitive subregion; the expected output is only the union of the two source rectangles. Authored only; execution and acceptance remain pending.

L2059 test commit: `e2c1b1ab534f2a49d743a7247213f7cefdfda8b2`. This regression exercises a named 2×2 flood through two successive offsets, each declaring a full-filter primitive subregion; expected final output is restricted to the twice-translated 2×2 region. Authored only; execution and acceptance remain pending.

## Operating constraints

- Develop directly on `main`; do not create feature branches or pull requests.
- SVG 1.1 static-rendering semantics are the primary baseline; track SVG 2 additions separately.
- Keep tests grouped by module. Prefer extending the existing module test file; introduce a new file only when the existing file cannot be safely amended through the available remote editing interface.
- GitHub Actions failures are temporarily non-blocking at the user's direction. Do not weaken workflows or count skipped/failed CI as passing validation.
- Never claim runtime, full-suite, or reference-renderer success unless it was actually executed.

## Active priority

Filter Effects primitive input/subregion propagation and cross-primitive composition.

| Increment | Scope | Implementation | Regression authored | gofmt / compile | Focused / full tests | Reference comparison | Acceptance |
|---|---|---:|---:|---:|---:|---:|---:|
| L2058 | Downstream primitive receives clipped named intermediate; implicit/explicit input equivalence | Existing path under probe; no production change asserted | 100% | 0% | 0% | 0% | 0% |
| L2059 | Clipped named result remains bounded across two downstream operations with oversized explicit primitive regions | Existing path under regression probe; no production change asserted | 100% | 0% | 0% | 0% | 0% |
| L2060 | Two-input feBlend combines disjoint clipped input surfaces without filling the full primitive subregion | Existing path under regression probe; no production change asserted | 100% | 0% | 0% | 0% | 0% |
| L2061 | Two-input feComposite: disjoint `over` union and partial-overlap `in` intersection | Existing path under regression probe; no production change asserted | 100% | 0% | 0% | 0% | 0% |
| L2062 | Audit default/explicit primitive subregions against Filter and viewport bounds, including empty and fractional cases | Existing implementation and consolidated tests inventoried; no production change asserted | Existing coverage audited | 0% | 0% | 0% | Pending execution/review |
| L2063 | Filter + Mask + ClipPath composition and nested viewport boundary behavior | Existing implementation and consolidated render tests inventoried; no production change asserted | Existing coverage audited | 0% | 0% | 0% | Pending execution/review |
| L2064 | `feComposite` out/atop/xor operator behavior across disjoint and overlapping input regions | Existing operator and region matrix tests inventoried; no production change asserted | Existing coverage audited | 0% | 0% | 0% | Pending execution/review |
| L2065 | Cross-review L2058–L2061 assertions and input/subregion helper comments | Static source review; no confirmed semantic defect | Existing regressions reviewed | 0% | 0% | 0% | Pending execution/runtime validation |
| L2066 | Trace device-space and intermediate-raster region mapping, including outward rounding and affine transforms | Both adapters and existing tests inventoried; no confirmed semantic defect | Existing coverage audited | 0% | 0% | 0% | Pending execution/runtime validation |
| L2067 | Positive `filterRes` + disjoint named inputs + `feComposite` → downstream `feBlend` region chain | Existing raster adapter path under targeted public-render regression; no production change asserted | 100% authored | 0% | 0% | 0% | Pending execution/review |
| L2068 | Positive `filterRes` fractional, partially clipped, empty, and non-zero-origin primitive/input region edge audit | Existing primitive-region, raster mapping, empty-result, and non-zero-origin tests cross-reviewed; no confirmed semantic defect | Existing coverage audited | 0% | 0% | 0% | Pending execution/review |
| L2069 | Public-render regression for positive non-square `filterRes` with fractional primitive subregion clipped at filter edge and empty-after-mapping case | Grouped table-driven regression; L2070 strengthens full expected-pixel bounds | 100% authored | 0% | 0% | 0% | Pending execution/review |
| L2070 | Cross-review fractional primitive/filter-region intersection and pixel expectations | Expected floor/ceil bounds reviewed; full interior/exterior pixel assertions added | 100% authored | 0% | 0% | 0% | Pending execution/review |
| L2071 | Make fractional-edge pixel expectations resampling-safe | Permit partially covered boundary pixels while retaining blue-only/nontransparent and exterior-transparent assertions | 100% authored | 0% | 0% | 0% | Pending execution/review |
| L2072 | Isolate filterRes fractional-edge resampling | Add a focused 28×12 raster-to-device bilinear coverage test for interior, half-edge, quarter-corner, and exterior pixels | 100% authored | 0% | 0% | 0% | Pending execution/review |
| L2073 | Repair Go statement boundaries found during static review | Restore missing newlines between adjacent statements in filter raster sampling and kernel parsing | 100% authored | 0% | 0% | 0% | Pending compilation/test execution |
| L2070 | Cross-review fractional primitive/filter-region intersection and pixel expectations | Expected floor/ceil bounds checked against implementation geometry; full interior/exterior pixel assertions added | 100% authored | 0% | 0% | 0% | Pending execution/review |

L2067 regression: `TestSVGFilterPositiveFilterResPreservesCompositeBlendNamedRegions` in `filter_chain_region_test.go`, commit `7e0711c0498e055505d73a1f6e1d8a4fe8c1a24e`; it uses a non-square 28×12 intermediate raster for a 14×6 output and verifies disjoint named `feFlood` inputs through `feComposite(over)` and downstream `feBlend(screen)`. Authored but not executed. L2068 audit: fractional negative primitive bounds and clipping are covered by `TestSVGFilterPrimitiveUserSpaceNegativeFractionalSubregionClipsToFilterRegion`; fractional named raster input is exercised by `TestSVGFilterTileUsesRasterizedFractionalNamedInputBounds`; partial/outside/disjoint/empty raster mapping is covered by `TestSVGFilterRasterSpaceMapsAndClipsUserSubregions`; empty committed primitive regions are covered by `TestSVGFilterRasterInvocationCommitsAndHardClipsPrimitiveRegion`; non-zero device origin under positive `filterRes` is covered by `TestSVGFilterPositiveFilterResBackgroundAlphaNonZeroDeviceOrigin`. These are a mixture of direct helper/adapter tests and one filterRes path test, not a single end-to-end matrix. No concrete production defect was established; the remaining evidence gap is combined public-render coverage for fractional/clipped/empty subregions under positive filterRes.  L2059 regression: commit `e2c1b1ab534f2a49d743a7247213f7cefdfda8b2`. L2060 regression: commit `f3840fe67061deb4e60b7ed7bea3f2b5e828e615`; covers disjoint red/green `feFlood` named inputs combined by `feBlend`, asserting only the two input rectangles are opaque. L2061 regression: commits `9f2b4c77adde8d5818512000e2a367022d008a3a` and `3f54ecf4284a34f828b56ec67c9aaf8b73033a13`; covers disjoint `over` and partially overlapping `in`. All four increments are authored but unexecuted; no production behavior change is claimed.

L2069 regression: `TestSVGFilterPositiveFilterResFractionalPrimitiveSubregionClipping` in `filter_chain_region_test.go`; a table-driven public `Render` test uses non-square `filterRes="28 12"` and covers a fractional primitive subregion clipped by the filter's left edge plus a fully disjoint subregion that becomes empty after intersection. It asserts the visible interior remains opaque blue, pixels beyond the clipped bounds remain transparent, and the empty case contributes no pixels. Authored only; gofmt, compilation, focused/full test execution, and independent-renderer comparison remain pending.



L2070 review: strengthened L2069's positive case to assert every pixel in the expected device-space intersection (x=0..2, y=1..3) is visibly blue, while every pixel outside that rectangle is transparent. This closes the earlier gap where only one interior sample was checked. The bounds follow floor/ceil raster coverage of the fractional region [-0.5,2.5) × [1.25,3.75), clipped to the filter/viewport. Still authored-only pending execution; if filterRes resampling changes edge coverage, revise against observed and spec-conformant output rather than weakening the assertion.

L2071 review: adjusted the L2069 interior-pixel predicate to require nonzero alpha and blue contribution with no red/green contamination, rather than requiring near-opaque blue at every covered pixel. The primitive rectangle has fractional right/bottom edges (2.5, 3.75 device units); outward integer bounds include partially covered edge pixels, so a full-opacity threshold was overstrict and could reject valid filterRes resampling. Pixels outside the outward-rounded intersection must remain transparent. GitHub Actions run for prior HEAD reached Go test/vet but both stopped before package tests because cmd/svg2image imports missing module github.com/jilieryuyi/svg2image; this is the known CI/module-layout issue intentionally left untouched per instruction, not evidence that L2069 passed or failed.

L2072: added a focused resampling-unit regression in `filter_chain_region_test.go` for the same non-square 28×12 filterRes geometry. It constructs the outward-rounded raster coverage of the clipped fractional primitive and checks the expected device-space alpha sequence: fully covered interior (255), half-covered right edge (128), quarter-covered bottom-right corner (64), and transparent outside edge (0), with ±1 integer rounding tolerance. This isolates pixel-center bilinear resampling from the public Render integration case. Authored only; execution remains pending.

L2073 static source review: while preparing the focused root-package test run, inspected the filter raster sampling implementation and found two same-line statement boundaries in `filter.go` where a tab separated adjacent Go statements without a newline or semicolon. Restored the missing newlines in `sampleFilterBilinear` (maxInt/minInt declarations) and the filter kernel parser (kernel allocation/loop). These were syntax/formatting corrections only; no rendering behavior was intentionally changed. A repository-wide Go test run is still unavailable in this session, so compilation and runtime results remain unverified.

L2075: extended `filter_chain_region_test.go` with `TestSVGFilterResampleCompositeBlendScreenOverlap`. Unlike L2067's disjoint named-result case, the new public-Render case overlaps opaque red and lime inputs, runs `feComposite(over)`, then `feBlend(screen)`, and asserts red-only, yellow overlap, green-only, and transparent exterior pixels. With `color-interpolation-filters="sRGB"`, opaque red screened with opaque lime must produce opaque yellow in the overlap. This closes a concrete test-coverage gap in the compositing/blend matrix; authored only, not executed.

L2076 cross-review: compared L2067's disjoint named-result sRGB case with L2075's overlapping red/lime screen case and traced `feBlend` execution. The renderer resolves the primitive's effective `color-interpolation-filters`; for `linearRGB`, it converts both inputs before blending and converts the output back. L2075 explicitly selects sRGB, so opaque red/green screen overlap is expected to be opaque yellow; the single-input regions and transparent exterior are also internally consistent. No test expectation change was indicated. Static review only; not runtime-verified.

L2077: added `TestSVGFilterResampleCompositeBlendDefaultLinearRGB` to the existing `filter_chain_region_test.go`. It omits `color-interpolation-filters` (therefore exercising the SVG default linearRGB), screen-blends two opaque mid-gray named flood results at positive non-square `filterRes="12 8"`, and expects approximately sRGB 167 per channel after linear-light blending (rather than the approximately 191 expected from sRGB-space blending). It also checks opaque coverage only inside the primitive region. Authored only; execution and independent-renderer parity remain pending.

L2074 execution attempt: GitHub Actions push run `50481208450` for the latest prior HEAD fails in both `go test ./...` and `go vet ./...` before package tests because `cmd/svg2image/main.go` imports missing module `github.com/jilieryuyi/svg2image`. This is the known CI/module-layout issue intentionally not changed per instruction. A direct local clone/test attempt was also blocked because this execution environment cannot resolve `github.com`; therefore no focused root-package test has been executed and no runtime pass is claimed.

L2078 static color-space review: verified the checked-in sRGB transfer functions and the `feBlend` linearRGB conversion path against the L2077 analytical expectation. For encoded channel 128/255, the implementation's sRGB decode gives linear ≈0.21586; screen of two equal channels gives ≈0.38513; encoding back gives ≈166.75, rounded to 167. The test's 165–169 tolerance allows small byte-rounding differences while clearly distinguishing sRGB-space screen (≈191). This validates the expectation against the implementation math only; no independent renderer or runtime test was available.

L2080: added `TestSVGFilterResampleCompositeBlendDefaultLinearRGBAlpha` to the existing filter-region test file. It screen-blends two overlapping 50%-opacity mid-gray flood inputs under the default linearRGB interpolation, asserting approximately 0.75 output alpha (≈191) and approximately sRGB 142 output channels, with transparent exterior. This extends L2077 beyond opaque inputs to exercise premultiplied-alpha blend composition. Expected values were derived analytically from the SVG blend equation and the repository transfer functions; test is authored only, not executed.

L2082: corrected the L2080 translucent-pixel assertion after tracing the public `Render` return type. `Render` returns `*image.RGBA`, whose RGB bytes are alpha-premultiplied; the approximately 142 value is the straight sRGB channel, while the stored channel at alpha 0.75 is approximately 107. Updated the expected stored-channel range to 105–109 and made the distinction explicit in the test comment/error. Analytical calculation using the implementation transfer functions gives approximately 106.82 stored channel and alpha 191. This is a test-expectation correction from source/API semantics, not a runtime test result.

L2083: added `TestSVGFilterBlendPrimitiveColorInterpolationOverridesFilter` in the existing filter-region test file. The Filter resource explicitly sets `color-interpolation-filters="sRGB"`, while its `feBlend` primitive explicitly sets `linearRGB`; two overlapping opaque mid-gray inputs use screen mode. The assertion expects encoded sRGB channels near 167, proving the primitive-level value takes precedence over the inherited Filter value (sRGB-space output would be near 191). This is source-informed regression coverage; it has not been executed.

## Next queue

1. L2074: execute root-package focused tests for L2069, L2072, L2075, L2077, and corrected L2080 and L2083 in an environment with repository checkout/network access; do not route through the currently broken cmd/svg2image package.
2. L2081: independently verify L2077 and L2080 default linearRGB outputs (opaque and translucent mid-gray), L2083 primitive-level linearRGB override, plus L2075 explicit-sRGB overlap; record renderer/version and observed pixels.
3. Run `go test ./...`, `go vet ./...`, and independent-renderer comparisons before formal acceptance. Keep the known cmd/svg2image CI failure separate from root-package test status.

## Scope and reporting

The goal remains 100% coverage of the explicitly defined SVG static-rendering protocol profile. No global percentage is published until the normative requirement denominator and exclusions are fixed. Parser acceptance, authored tests, executed tests, independent renderer parity, and formal acceptance remain separate evidence states.

L2084: added the converse precedence regression TestSVGFilterBlendPrimitiveSRGBOverridesFilterLinearRGB to the existing filter_chain_region_test.go. The Filter sets color-interpolation-filters=linearRGB while the feBlend primitive explicitly selects sRGB; two overlapping opaque mid-gray inputs use screen mode. The expected encoded channel is approximately 192, distinguishing primitive sRGB from inherited linearRGB (approximately 167). This complements L2083, which tests the opposite override direction. Source authored and committed; gofmt, compilation, focused/full runtime, independent-renderer comparison, and acceptance remain 0% / unverified. No conformance pass is claimed.

## Updated next queue

1. L2074: run focused root-package tests for L2069, L2072, L2075, L2077, L2080, L2083, and L2084 when a Go-capable checkout is available; keep the known CLI module-path failure separate.
2. L2081: compare opaque/translucent linearRGB and both directions of primitive/filter interpolation override against an independent SVG renderer; record renderer/version and observed pixels.
3. Continue SVG clause-gap audit and implementation in existing module test files; do not add per-case test files.

L2085: added TestSVGFilterDisplacementMapPublicSelectorsUsePartialAlphaChannels to the existing filter_test.go. The public Render fixture uses a 50%-opacity #ff8040 feFlood map and checks R/G/B selectors against unpremultiplied map channels and A against the 50% coverage channel. A horizontal opaque grayscale ramp makes the expected fractional source sample independently calculable. Source authored and committed; gofmt, compilation, focused/full runtime, independent-renderer comparison, and acceptance remain unverified (0%).

## Updated next queue

1. L2074: run focused root-package tests for L2069, L2072, L2075, L2077, L2080, L2083, L2084, and L2085 when a Go-capable checkout is available; separate the known CLI module-path failure.
2. L2081: independently compare Filter blend interpolation defaults/overrides and translucent output with an independent SVG renderer.
3. L2086: extend public DisplacementMap coverage to transparent map exterior and zero-alpha RGB selector behavior, then compare against an independent renderer.
4. Continue clause-level SVG static-rendering audit; retain grouped tests and do not publish an unmeasured global percentage.

L2086: added TestSVGFilterDisplacementMapTransparentExteriorUsesZeroChannels to the existing filter_test.go. Public Render fixtures use a red feFlood restricted to a subregion and exercise R/G/B/A selectors. Pixels outside the map producer's region assert the transparent-black zero-channel displacement; an interior pixel asserts the opaque red map displacement. Source authored and committed; gofmt, compilation, focused/full runtime, independent-renderer comparison, and acceptance remain unverified (0%).

## Updated next queue

1. L2074: execute focused root-package tests for L2069, L2072, L2075, L2077, L2080, L2083, L2084, L2085, and L2086 when a Go-capable checkout is available; isolate the known CLI module-path failure.
2. L2081: compare Filter blend interpolation defaults/overrides and translucent output against an independent SVG renderer.
3. L2087: cover displacement-map zero-alpha input behavior and edge sampling at the primitive subregion boundary; compare against a reference renderer.
4. Continue SVG static-rendering clause audit; retain grouped tests and avoid publishing an unmeasured global percentage.

L2087: added TestSVGFilterDisplacementMapZeroAlphaMapSelectorsAgree to the existing filter_test.go. A public Render fixture feeds a fully transparent feFlood map to feDisplacementMap and verifies R/G/B selectors match Alpha when all premultiplied map channels are zero, including the expected negative half-scale sample. Source authored and committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain unverified (0%).

## Updated next queue

1. L2074: execute focused root-package tests for L2069, L2072, L2075, L2077, L2080, L2083-L2087 when a Go-capable checkout is available; isolate the known CLI module-path failure.
2. L2081: compare Filter blend interpolation defaults/overrides and translucent output against an independent SVG renderer.
3. L2088: test displacement-map sampling at primitive subregion boundaries, including fractional source coordinates and transparent source edges.
4. Continue SVG static-rendering clause audit; do not publish an unmeasured global coverage percentage.

L2088: added TestDisplacementMapBilinearSamplingAcrossTransparentSourceEdges to the existing filter_test.go. It uses non-zero image bounds and checks both left/right half-pixel source samples: the in-bounds edge pixel contributes at half weight while the out-of-bounds footprint is transparent black. Source authored and committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain unverified (0%).

## Updated next queue

1. L2074: execute focused root-package tests for L2069, L2072, L2075, L2077, L2080, and L2083-L2088 when a Go-capable checkout is available; isolate the known CLI module-path failure.
2. L2081: compare Filter blend interpolation defaults/overrides and translucent output against an independent SVG renderer.
3. L2089: exercise DisplacementMap fractional coordinates through public Render with a partially transparent SourceGraphic edge, and verify premultiplied interpolation.
4. Continue SVG static-rendering clause audit; do not publish an unmeasured global coverage percentage.

L2088 review correction: the source-edge fixture now sets the map's green channel to 128 so yChannelSelector=G produces approximately zero vertical displacement. This prevents the test from sampling outside the one-row source image vertically and makes the intended horizontal edge assertions meaningful. Correction committed with L2089.

L2089: added TestSVGFilterDisplacementMapFractionalSamplingPremultipliesSourceAlpha to the existing filter_test.go. Public Render samples halfway between an opaque red source pixel and a half-transparent blue source pixel; assertions target premultiplied RGBA storage (R≈128, B≈64, A≈191). Source authored and committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain unverified (0%).

## Updated next queue

1. L2074: execute focused root-package tests for L2069, L2072, L2075, L2077, L2080, and L2083-L2089 when a Go-capable checkout is available; isolate the known CLI module-path failure.
2. L2081: compare Filter blend interpolation defaults/overrides and translucent output against an independent SVG renderer.
3. L2090: verify two-dimensional fractional displacement and premultiplied interpolation where both x/y coordinates vary, including transparent source corners.
4. Continue SVG static-rendering clause audit; do not publish an unmeasured global coverage percentage.

L2090: added TestDisplacementMapBilinearSamplingTwoDimensionalPremultipliedCorners to filter_test.go. It samples the four corners of a 2×2 source at (0.5,0.5) through a public-to-package displacement helper path, with distinct premultiplied RGBA values and one fully transparent corner; expected interpolated premultiplied result is RGBA(64,32,32,128). Also corrected the L2089 fixture comment to match its actual #008000 displacement map (dx=-0.5, dy≈0). Source committed; gofmt, compilation, runtime, independent renderer comparison, and acceptance remain unverified.

## Updated next queue

1. L2074: run focused root-package tests for L2069, L2072, L2075, L2077, L2080, and L2083-L2090 when a Go-capable checkout is available; isolate the known CLI module-path failure.
2. L2081: compare Filter blend interpolation defaults/overrides and translucent output against an independent SVG renderer.
3. L2091: add a public Render regression for two-axis fractional DisplacementMap sampling and transparent source corners, then compare against the specification/reference renderer.
4. Continue SVG static-rendering clause audit; do not publish an unmeasured global coverage percentage.

L2091: added TestSVGFilterDisplacementMapTwoAxisFractionalTransparentCorners to filter_test.go. Public Render uses a black displacement map (half-pixel offsets on both axes) and four source corners with alpha 255, 128, 128, and 0; the destination center should have alpha approximately 128. Source committed; formatting, compilation, runtime, independent renderer comparison, and acceptance remain unverified.

## Updated next queue

1. L2074: run focused root-package tests for L2069, L2072, L2075, L2077, L2080, and L2083-L2091 when a Go-capable checkout is available; isolate the known CLI module-path failure.
2. L2081: compare Filter blend interpolation defaults/overrides and translucent output against an independent SVG renderer.
3. L2092: inspect exact SVG filter coordinate/rasterization semantics for the public two-axis fixture and extend coverage to source bounds corners on all four sides.
4. Continue SVG static-rendering clause audit; do not publish an unmeasured global coverage percentage.

L2092: added TestDisplacementMapBilinearSamplingAllFourSourceEdges to filter_test.go. A constant 2×2 source is sampled with a half-pixel footprint crossing each of left/right/top/bottom bounds in turn; each case expects exactly half of the source premultiplied RGBA contribution. This isolates each edge while keeping the orthogonal axis fully covered. Source committed; gofmt, compilation, runtime, renderer comparison, and acceptance remain unverified.

## Updated next queue

1. L2074: run focused root-package tests for L2069, L2072, L2075, L2077, L2080, and L2083-L2092 when a Go-capable checkout is available; isolate the known CLI module-path failure.
2. L2081: compare Filter blend interpolation defaults/overrides and translucent output against an independent SVG renderer.
3. L2093: review displacement map input subregion, filter region clipping, and source bounds interaction; add a public Render regression where sampling crosses each clipped source edge.
4. Continue SVG static-rendering clause audit; do not publish an unmeasured global coverage percentage.

L2093: added TestSVGFilterDisplacementMapRespectsFilterAndMapSubregions to filter_test.go. Public Render uses a userSpaceOnUse filter region [2,6)×[0,3) and a narrower feFlood map subregion [3,5)×[0,3). It checks final output clipping outside the filter region, transparent-black map behavior immediately outside the flood subregion, and positive red-channel displacement inside it. Expected ramp samples are x=1 at destination x=2 and x=4 at destination x=3. Source committed; gofmt, compilation, runtime, independent renderer comparison, and acceptance remain unverified.

## Updated next queue

1. L2074: run focused root-package tests for L2069, L2072, L2075, L2077, L2080, and L2083-L2093 when a Go-capable checkout is available; isolate the known CLI module-path failure.
2. L2081: compare Filter blend interpolation defaults/overrides and translucent output against an independent SVG renderer.
3. L2094: inspect whether filter-region clipping affects SourceGraphic sampling at displacement edges; compare the L2093 expected samples with the SVG filter model and an independent renderer.
4. Continue SVG static-rendering clause audit; do not publish an unmeasured global coverage percentage.


## L2107 — Negative DisplacementMap scale

- Added `TestSVGFilterDisplacementMapNegativeScaleReversesChannelOffsets` to the existing `filter_test.go`.
- Compares `scale=-4` with `#bf8040` against `scale=+4` with the exact complementary map `#407fbf`; both selected R/G offsets reverse, so full output rasters should be identical.
- **Status:** source committed; gofmt, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.
- **Next:** L2108 — affine transform coupling for DisplacementMap (rotation/shear/reflection) and primitiveUnits mapping.


## L2108 — DisplacementMap affine transform direction

- Added `TestDisplacementMapPrimitiveUnitsTransformRotationsAndReflections` to `filter_test.go`.
- Covers quarter/half turns, both axis reflections, and a coupled rotation/shear matrix. The expected source coordinates are derived from the transformed local displacement vector.
- **Status:** source committed; gofmt, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.
- **Next:** L2109 — non-uniform scale and translation in primitiveUnits, with public `Render` coverage.


## L2109 — DisplacementMap non-uniform scale and translation

- Added `TestDisplacementMapPrimitiveUnitsNonUniformScaleIgnoresTranslation` in `filter_test.go`.
- Verifies non-uniform axis scaling and that matrix e/f translation does not alter displacement-vector sampling.
- **Status:** source committed; formatting, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.


## L2110 — DisplacementMap target transform composition

- Added `TestSVGFilterDisplacementMapComposesTargetTransformThroughRender` in `filter_test.go`.
- Uses public `Render` and compares a transformed (+1,+1) displacement against the equivalent transformed `feOffset` over the complete output raster.
- **Status:** source committed; formatting, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.


## L2111 — DisplacementMap rotation/reflection/nested transforms

- Added grouped public-Render pixel comparisons in `filter_test.go`.
- Covers quarter-turn rotation, horizontal/vertical reflection, nested nonuniform scale plus rotation, and nested transform lists.
- **Status:** source committed; formatting, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.


## L2112 — Transformed filter-region boundary

- Added a grouped public-Render test comparing DisplacementMap with equivalent feOffset under a tight filter region and transformed target.
- **Status:** source committed; formatting, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.


## L2113 — Transformed fractional producer-region crop

- Added public-Render crop-equivalence coverage combining fractional named producer subregions with target translation and non-uniform scaling.
- **Status:** source committed; formatting, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.


## L2114 — Explicit transformed filter-region edge bounds

- Added table-driven direct `svgFilterRegion` assertions with explicit expected rectangles for transformed fractional edges, reflection, and viewport intersection.
- **Status:** source committed; formatting, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.


## L2115 — Rendered alpha coverage at transformed filter-region edges

- Added grouped public-Render alpha assertions to `filter_test.go` for fractional filter bounds under translated non-uniform scaling and horizontal reflection.
- The expected raster rectangles are explicit; the test checks both opaque interior pixels and transparent exterior pixels.
- **Status:** source committed; gofmt, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.
- **Next:** L2116 — execute the focused cases and compare rendered edge coverage with an independent SVG renderer.


## L2116 — Rotated fractional filter-region alpha coverage

- Extended the existing grouped public-Render alpha test with a translated 90-degree rotation and explicit expected raster bounds.
- **Status:** source committed; gofmt, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.
- **Next:** L2117 — execute L2115–L2116 and compare with an independent SVG renderer.


## L2117 — Correct rendered-alpha expectations to pixel-center clipping

- Review corrected the L2115/L2116 alpha oracle: renderer clipping tests device pixel centers, not mere membership in the outward-rounded geometric bounding rectangle.
- Updated the existing grouped test's expected opaque pixel bounds for scale, reflection, and quarter-turn rotation; no new test file.
- **Status:** correction committed; gofmt, compilation, focused runtime, full suite, independent renderer comparison, and acceptance pending. Not counted as verified conformance.
- **Next:** L2118 — execute the corrected test and compare with an independent renderer.


## L2118 — Reconcile filter-region clipping with compositor behavior

- Source tracing supersedes L2117's pixel-center interpretation: the pixel-center predicate is only for optional nested viewport/legacy clipping. Filter-region clipping is performed with the outward-rounded integer filter surface.
- Restored the original outward-rounded alpha expectations for scale, reflection, and quarter-turn rotation in the existing `filter_test.go`; no new test file.
- Prior CI failed before test execution due to the unrelated unresolved import `github.com/jilieryuyi/svg2image`; this remains outside the requested SVG coverage scope.
- **Status:** source audit and test correction committed; focused test and independent renderer comparison remain pending.


## L2119 — Filtered nested viewport and legacy clip intersection

- Added a grouped test in `filter_test.go` for the intersection of a nested SVG physical viewport clip and legacy `clip:rect()` after filtered output, under a translated parent.
- No new test file. Source committed; runtime and independent renderer comparison remain pending.
- **Next:** L2120 — negative/fractional filter-region edges against transformed and non-zero-origin viewports.


## L2120 — Negative fractional Filter regions

- Extended the existing Filter-region geometry table with negative fractional coordinates and intersection against a viewport with negative origin.
- No new test file. Source committed; runtime and independent renderer comparison remain pending.
- **Next:** L2121 — skew and non-uniform transform combinations.


## L2121 — Transformed skewed Filter bounds

- Extended the existing Filter-region test table with a translated affine transform combining skew and non-uniform scale.
- The expected transformed bounds include negative fractional edges and are outward-rounded before viewport intersection.
- No new test file. Source committed; gofmt, compilation, runtime, and independent renderer comparison remain pending.
- **Next:** L2122 — intermediate surface and final composition boundary consistency.


## L2122 — FilterRes and final clipping boundary consistency

- Added a test to the existing `filter_test.go` that checks the same half-open Filter region through intermediate raster resampling and final device composition.
- Uses non-zero destination bounds and checks all pixels inside/outside the Filter region.
- No new test file. Source committed; gofmt, compilation, runtime, and independent renderer comparison remain pending.
- **Next:** L2123 — audit Filter coverage gaps and unsupported behavior.


## L2172 — Partial feMerge primitive-subregion defaults

- Extended the existing `filter_test.go` L2171 table with `x`-only, `y`-only, `height`-only, and paired `width`/`height` cases.
- Added `TestSVGFilterMergePartialPrimitiveSubregionDefaults` in the same test file, including negative-width and negative-height empty-region cases.
- This is a source/test inventory increment only; no behavior change was needed because the implementation already maps omitted components from the clipped input subregion.
- **Status:** authored on `main`; formatting, compilation, focused runtime, full suite, race/vet, and independent-renderer comparison pending. Not counted as verified conformance.
- **Next:** L2173 — audit partial primitive subregions under non-identity transforms and `objectBoundingBox` units; add grouped geometry/render regressions where a real gap is found.


## L2173 — Transformed objectBoundingBox partial defaults

- Added `TestSVGFilterObjectBoundingBoxPartialPrimitiveDefaultsUnderRotation` to the existing `filter_test.go`.
- The regression combines a rotated target, an explicit normalized `x`, and omitted `y`/`width`/`height` inherited by inverse-mapping a clipped device-space input subregion.
- **Status:** test authored and committed pending; execution and CI verification are not yet available. No production behavior changed absent a demonstrated failure.
- **Next:** L2174 — add grouped cases for partial components with non-uniform scale/skew and compare the resolved device bounds against independently calculated expectations.


## L2173 follow-up — Correct transformed-bound expectation

- Recomputed the quarter-turn mapping from the test's actual inverse-mapped defaults: normalized input bounds are approximately u=[0.2,0.6], v=[0.067,0.533]; explicit x=0.8 gives device x bounds [73,79], y bounds [34,48].
- Corrected the expected rectangle from (71,34)-(77,48) to (73,34)-(79,48). This fixes a test expectation error; it does not change renderer behavior.
- **Status:** corrected source committed; execution and CI remain pending because the GitHub Actions queue has not started the test job.
- **Next:** L2174 — independently derive transformed partial-component cases for non-uniform scale/skew, then add only expectations verified from the full matrix composition.


## L2173 follow-up — Restore matrix-consistent expected bounds

- Re-audited the full composed mapping: device x = 80 - 15*v and device y = 10 + 30*u. Explicit x=0.8 plus inherited y=0.2, width≈0.4667, height=0.4 therefore maps to x=[71,77], y=[34,48].
- The intermediate L2173 correction to x=[73,79] was itself incorrect; restored the mathematically consistent `image.Rect(71, 34, 77, 48)` assertion.
- L2174 audit found existing grouped coverage for rotated/non-uniform transforms and skew (`TestSVGFilterPrimitiveObjectBoundingBoxPartialDefaultsComposeRotatedNonUniformTransform`, `TestSVGFilterPartialPrimitiveDefaultsMapThroughSkew`, and `TestSVGFilterObjectBoundingBoxPartialDefaultsMapThroughNonUniformTargetTransform`). Avoided duplicating these cases; next work should inspect their assertions and identify a distinct uncovered interaction.
- **Status:** source expectation corrected and committed; runtime/CI remains pending due to Actions jobs queued without runner assignment.


## L2174 — objectBoundingBox partial defaults under skew

- Added `TestSVGFilterObjectBoundingBoxPartialDefaultsUnderSkew` to the existing `filter_test.go`; no new test file.
- Uses target bbox `(10,20)-(50,40)` and an outer x-skew. The combined mapping is `x=30+40u+20v`, `y=20+20v`.
- Independently inverse-mapped input rectangle `(45,25)-(60,30)` to `u=[0.125,0.625]`, `v=[0.25,0.5]`; explicit `x=50%` and inherited remaining components forward-map to `(55,25)-(80,30)`.
- **Status:** test authored and committed; formatting, compilation, focused/full runtime, race/vet, CI, and independent-renderer comparison pending. Not counted as verified conformance.
- **Next:** L2175 — combine transformed partial defaults with filter-region clipping at non-zero/negative device origins, without duplicating existing skew/rotation cases.


## L2174 follow-up — Correct inverse-mapped skew bounds

- Recomputed all four inverse-mapped corners for input `(45,25)-(60,30)` under `x=30+40u+20v`, `y=20+20v`. The normalized bounds are `u=[0.25,0.5]`, `v=[0.25,0.5]`, not the previously recorded `u=[0.125,0.625]`.
- Corrected the L2174 expected output to `image.Rect(55,25,65,30)`. The earlier assertion was not reliable and had not been executed.

## L2175 — Skewed partial defaults with filter-region clipping

- Added `TestSVGFilterObjectBoundingBoxPartialDefaultsSkewAndFilterClip` in the existing `filter_test.go`.
- Input region `(45,25)-(60,30)` is clipped to filter region `(50,26)-(70,29)` before inverse mapping. The clipped bounds map to normalized `u=[0.275,0.6]`, `v=[0.3,0.45]`.
- Explicit `x=50%` plus inherited components map to `(56,26)-(73,29)`, then final filter clipping yields `(56,26)-(70,29)`.
- **Status:** both corrected/new tests authored and committed; formatting, compilation, runtime, CI, and independent-renderer verification pending.
- **Next:** L2176 — validate the same ordering at negative/non-zero viewport origins and with fractional edges/rounding.


## L2173–L2175 geometry correction audit

- Recomputed the actual axis assignment for the quarter-turn: `deviceX=80-15*v`, `deviceY=10+30*u`. The explicit `x=0.8` changes normalized u, while inherited y/height control v. Correct output is `(72,34)-(79,46)`. Corrected L2173 assertion and comment.
- Recomputed L2174 skew inverse corners: `u=[0.125,0.625]`, `v=[0.25,0.5]`; with explicit x=0.5 and inherited y/width/height, output is `(55,25)-(70,30)`. Corrected assertion.
- L2175 forward x maximum is 72, not 73; corrected explanatory comment. Its final clipped rectangle remains `(56,26)-(70,29)`.
- These repeated expectation corrections underline that all geometry cases must remain pending until actually executed and independently checked. No conformance pass is claimed.


## L2174–L2175 follow-up — Correct object-box origin in skew matrix

- Final audit found that the target bbox origin `(10,20)` had been omitted from the skew mapping comments/calculations. The actual composed mapping is `deviceX=10+40u+20v`, `deviceY=20+20v`.
- L2174 inverse bounds for input `(45,25)-(60,30)` are `u=[0.625,1.125]`, `v=[0.25,0.5]`; explicit x=0.5 plus inherited components maps to `(35,25)-(60,30)`. Corrected the test and comment.
- L2175 clipped input `(50,26)-(60,29)` inverse-maps to `u=[0.775,1.1]`, `v=[0.3,0.45]`. Explicit x=0.5 yields pre-clip x `[36,52]`; final filter clipping yields `(50,26)-(52,29)`. Corrected the test and comment.
- **Status:** corrected expectations are still authored-only; no runtime or CI success is claimed. Pause additional geometry-case expansion until tests can execute, because successive hand calculations exposed multiple prior expectation errors.


## Authoritative L2174–L2175 matrix audit (supersedes earlier correction notes)

- The skew matrix is `matrix{a:1,c:1,d:1}`, so it maps `(x,y)` to `(x+y,y)`. Composed with the target bbox `(10,20,40,20)`, the correct map is `deviceX=30+40u+20v`, `deviceY=20+20v`. Earlier follow-up notes that omitted the `c*y` contribution were incorrect.
- L2174 input `(45,25)-(60,30)` inverse-maps to `u=[0.125,0.625]`, `v=[0.25,0.5]`. With explicit x=0.5 and inherited y=0.25, width=0.5, height=0.25, the output is `(55,25)-(80,30)`.
- L2175 clipped input `(50,26)-(60,29)` inverse-maps to `u=[0.275,0.6]`, `v=[0.3,0.45]`. The forward output is `(56,26)-(72,29)` and filter clipping yields `(56,26)-(70,29)`.
- Test expectations and comments have been restored to these matrix-consistent values. All remain authored-only pending actual test execution; no conformance pass is claimed.


## L2176 audit checkpoint — validation before further geometry expansion

- Re-inspected `svgFilterPrimitiveRegion`: it intersects the filter region with the viewport, intersects the input/default region with that clipped filter region before inverse mapping, applies only omitted primitive components from the inverse-mapped bounds, then forward-maps the primitive rectangle and clips its final device bounds.
- Re-inspected `filterPrimitiveDefaultBounds`: all four corners of the clipped device rectangle are mapped through the affine inverse; this is necessary for rotated and skewed transforms.
- Existing grouped tests already cover axis-aligned, rotated, skewed, non-invertible and extreme inverse cases, plus negative/fractional transformed dependency regions. Avoid adding duplicate coverage.
- The L2173–L2175 cases remain authored but unexecuted. Their expected values have been independently recomputed from the actual composed affine maps; they are not counted as verified.
- CI runs for consecutive main commits remain queued with no runner/job steps or logs. The local container also cannot resolve GitHub, so no local checkout or Go test execution was possible in this session.
- **Gate:** do not add further hand-derived transform cases or change production code until an actual test execution is available. Next work is to restore a runnable validation path, run focused tests and `go test ./...`, then address any concrete failure.
