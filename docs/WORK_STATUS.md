# SVG Protocol Development Status

Last updated: 2026-12-20

## Current verified checkpoint

- Active branch: `main`; branch inventory currently contains only `main`.
- Current HEAD: `e36275362fc7b2489501516dd81bd38d76b1782f` (`docs: record spot exponent semantics L2192`).
- Latest implementation increment: L2192, `feSpotLight.specularExponent` now follows unrestricted finite SVG `<number>` semantics; the distinct `feSpecularLighting.specularExponent` 1–128 constraint remains.
- Recent implementation increments L2188–L2192 cover ComponentTransfer table/discrete defaults, duplicate channel precedence, lighting `kernelUnitLength` fallback, signed `surfaceScale`, and Spotlight focus exponent semantics.
- Current code/test evidence is authored and committed; local Go formatting, compilation, focused/full test execution, and independent renderer comparison have not been verified in this session. Do not report these increments as accepted.
- GitHub Actions workflow `.github/workflows/go.yml` is active and unchanged. Latest push run #17344 (ID `50510157153`) targets current HEAD and has status `queued`; its sole `test` job has no steps. The latest check-run is also queued, with no diagnostics or failure to fix yet. Older runs #17343 and preceding runs are likewise queued.
- The prior CLI import mismatch was corrected on 2026-12-19, but the correction is not yet CI-verified. Do not change or weaken CI to mask the runner queue.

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
| L2## Active priority

**First gate: obtain executable validation for the already-authored Filter Effects work before expanding the same parser matrix.** The hosted runner has remained queued, not failed; there are currently no job logs to diagnose. Continue implementation directly on `main` once this gate is resolved, or use a verified Go-capable checkout if available.

| Increment | Scope | Implementation / regression | Formatting / compile | Focused / full tests | Independent renderer | Acceptance |
|---|---|---|---:|---:|---:|---:|
| L2186 | Empty/whitespace `flood-color` and `flood-opacity` fallback | Implemented; grouped public-Render tests in `filter_test.go` | Pending | Pending | Pending | 0% |
| L2187 | Filter Effects enum/presence consistency | Source audit; no duplicate tests added | Pending | Pending | Pending | Pending |
| L2188 | `feComponentTransfer` table/discrete empty-list semantics | Implemented; grouped parser regressions | Pending | Pending | Pending | 0% |
| L2189 | Duplicate `feComponentTransfer` channel precedence | Corrected contradictory test; retained last-wins regression | Pending | Pending | Pending | 0% |
| L2190 | Lighting `kernelUnitLength` zero/negative fallback | Implemented; grouped parser regressions | Pending | Pending | Pending | 0% |
| L2191 | Signed finite `surfaceScale` | Implemented; parser/render regressions | Pending | Pending | Pending | 0% |
| L2192 | `feSpotLight.specularExponent` unrestricted finite number | Implemented; parser and attenuation formula regressions | Pending | Pending | Pending | 0% |
| L2193 | Validation gate: current HEAD, CLI module path, and Actions runner availability | Inspect current run/job state; no code change until evidence identifies a defect | Pending | Pending | Pending | Pending |

**Next execution sequence:** (1) re-check run #17344 and its job; (2) if it starts, inspect both `go test ./...` and `go vet ./...` logs and fix concrete failures; (3) if it remains queued, obtain a working Go checkout and run focused tests followed by the full suite; (4) only then resume clause-by-clause Filter Effects audit and independent-renderer comparison. Keep tests grouped in `filter_test.go`; add no one-case files.

ompilation, focused/full runtime, independent-renderer comparison, and acceptance remain unverified (0%).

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
