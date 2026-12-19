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
| L2070 | Cross-review fractional primitive/filter-region intersection and pixel expectations | Expected floor/ceil bounds checked against implementation geometry; full interior/exterior pixel assertions added | 100% authored | 0% | 0% | 0% | Pending execution/review |

L2067 regression: `TestSVGFilterPositiveFilterResPreservesCompositeBlendNamedRegions` in `filter_chain_region_test.go`, commit `7e0711c0498e055505d73a1f6e1d8a4fe8c1a24e`; it uses a non-square 28×12 intermediate raster for a 14×6 output and verifies disjoint named `feFlood` inputs through `feComposite(over)` and downstream `feBlend(screen)`. Authored but not executed. L2068 audit: fractional negative primitive bounds and clipping are covered by `TestSVGFilterPrimitiveUserSpaceNegativeFractionalSubregionClipsToFilterRegion`; fractional named raster input is exercised by `TestSVGFilterTileUsesRasterizedFractionalNamedInputBounds`; partial/outside/disjoint/empty raster mapping is covered by `TestSVGFilterRasterSpaceMapsAndClipsUserSubregions`; empty committed primitive regions are covered by `TestSVGFilterRasterInvocationCommitsAndHardClipsPrimitiveRegion`; non-zero device origin under positive `filterRes` is covered by `TestSVGFilterPositiveFilterResBackgroundAlphaNonZeroDeviceOrigin`. These are a mixture of direct helper/adapter tests and one filterRes path test, not a single end-to-end matrix. No concrete production defect was established; the remaining evidence gap is combined public-render coverage for fractional/clipped/empty subregions under positive filterRes.  L2059 regression: commit `e2c1b1ab534f2a49d743a7247213f7cefdfda8b2`. L2060 regression: commit `f3840fe67061deb4e60b7ed7bea3f2b5e828e615`; covers disjoint red/green `feFlood` named inputs combined by `feBlend`, asserting only the two input rectangles are opaque. L2061 regression: commits `9f2b4c77adde8d5818512000e2a367022d008a3a` and `3f54ecf4284a34f828b56ec67c9aaf8b73033a13`; covers disjoint `over` and partially overlapping `in`. All four increments are authored but unexecuted; no production behavior change is claimed.

L2069 regression: `TestSVGFilterPositiveFilterResFractionalPrimitiveSubregionClipping` in `filter_chain_region_test.go`; a table-driven public `Render` test uses non-square `filterRes="28 12"` and covers a fractional primitive subregion clipped by the filter's left edge plus a fully disjoint subregion that becomes empty after intersection. It asserts the visible interior remains opaque blue, pixels beyond the clipped bounds remain transparent, and the empty case contributes no pixels. Authored only; gofmt, compilation, focused/full test execution, and independent-renderer comparison remain pending.



L2070 review: strengthened L2069's positive case to assert every pixel in the expected device-space intersection (x=0..2, y=1..3) is visibly blue, while every pixel outside that rectangle is transparent. This closes the earlier gap where only one interior sample was checked. The bounds follow floor/ceil raster coverage of the fractional region [-0.5,2.5) × [1.25,3.75), clipped to the filter/viewport. Still authored-only pending execution; if filterRes resampling changes edge coverage, revise against observed and spec-conformant output rather than weakening the assertion.

## Next queue

1. L2071: execute L2069/L2070 focused regressions and inspect any edge-pixel differences caused by filterRes resampling; correct test expectations or production behavior only with normative evidence.
2. Review L2067 pixel expectations for compositing color-space and antialiasing assumptions; adjust only if a concrete mismatch is found.
3. Run focused Go tests, `go test ./...`, `go vet ./...`, and independent-renderer comparisons before formal acceptance.

## Scope and reporting

The goal remains 100% coverage of the explicitly defined SVG static-rendering protocol profile. No global percentage is published until the normative requirement denominator and exclusions are fixed. Parser acceptance, authored tests, executed tests, independent renderer parity, and formal acceptance remain separate evidence states.
