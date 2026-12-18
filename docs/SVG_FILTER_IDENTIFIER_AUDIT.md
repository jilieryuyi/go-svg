# SVG Filter Identifier Audit — L1327

Date: 2026-12-18

Scope: Filter Effects Level 1 common primitive attributes, CSS `<custom-ident>` result names, XML attribute normalization, dependency planning, runtime lookup, and named input-region propagation.

## L1327 — Unicode and escaped-whitespace identity

Added `filter_identifier_unicode_test.go` as one consolidated Filter-module regression file. It covers:

- Rendered lookup for non-ASCII Latin and Greek result identifiers.
- CSS escape-equivalent spellings where the result contains escaped whitespace and the input uses a hexadecimal escape.
- Exact code-point identity for composed and decomposed accented identifiers; Unicode normalization must not silently merge distinct identifiers.
- Named input-region propagation using the same normalized storage key as runtime input lookup.
- Separation between ordinary Unicode keys and protected whitespace-bearing keys.

No production behavior change was made because the source-level audit found the existing XML normalization and identifier storage path intended to preserve these distinctions.

Status: source-level regression committed; Go execution and independent-renderer comparison remain unverified. Do not count this slice as accepted conformance.

## L1328 — built-in input keyword precedence and case sensitivity

Added two grouped regressions to the existing `filter_test.go`:

- `TestSVGFilterBuiltInInputKeywordsTakePrecedenceOverResultNames` checks all six built-in input keywords against colliding custom result names in dependency planning and named input-region inference.
- `TestSVGFilterBuiltInInputKeywordMatchingIsCaseSensitive` checks differently-cased spellings resolve as ordinary custom result identifiers.

The source audit compared the dependency planner, runtime lookup, and primitive-region resolver. All three check the six exact built-in spellings before consulting custom result maps. This preserves built-in precedence and exact-case custom-name identity; no production change was indicated.

Status: tests committed in `filter_test.go` at commit `d27fe195aaab435769c705f33edf8844aa74e54c`. Go execution and independent-renderer comparison remain unverified. No test pass or complete protocol coverage is claimed.

## L1329 — runtime SourceAlpha collision regression

Added `TestSVGFilterSourceAlphaResultCannotShadowBuiltinInput` to the existing `filter_test.go`. The public `Render` path first registers a green flood under the result name `SourceAlpha`, then consumes `SourceAlpha` as the next primitive input. The expected output is the original source's alpha-only surface (approximately half alpha, with zero RGB), not the green named result.

This complements L1326's rendered `SourceGraphic` collision case and L1328's six-keyword dependency/region matrix. Source review confirms runtime lookup resolves built-in names before consulting the named-result map. No production change was indicated.

Status: committed at `fb7711493b1d223496919e712723ba4eef3eb296`; Go execution and independent-renderer comparison remain unverified.

## L1330 — backdrop and paint built-in runtime collision matrix

Added `TestSVGFilterBackdropAndPaintBuiltinsCannotBeShadowedByResults` to the existing `filter_test.go`. Four public-render cases register a lime flood under the reserved name, then consume that name as the next primitive's input:

- `BackgroundImage` must sample the active red backdrop.
- `BackgroundAlpha` must produce the backdrop's alpha-only surface (approximately 128 alpha), not the opaque lime result.
- `FillPaint` must sample the target's red fill, excluding the blue stroke.
- `StrokePaint` must sample the target's red stroke, excluding the blue fill.

Together with L1326's `SourceGraphic` collision and L1329's `SourceAlpha` collision, this completes the six-name rendered collision matrix. L1328 separately covers all six names in dependency planning and named-region inference, plus case sensitivity.

Status: test committed to `filter_test.go`; Go execution and independent-renderer comparison remain unverified. No passing test or complete SVG protocol coverage is claimed.

## L1331 — unavailable backdrop and none-valued paint inputs

Added `TestSVGFilterBackdropAndNonePaintInputsAreTransparentWhenUnavailable` to the consolidated `filter_test.go`. Four rendered cases assert a fully transparent result when:

- `BackgroundImage` is requested without an enabled backdrop.
- `BackgroundAlpha` is requested without an enabled backdrop.
- `FillPaint` is requested for an element with `fill="none"`.
- `StrokePaint` is requested for an element with `stroke="none"`.

Existing tests already cover explicit `enable-background` regions, transformed and nested scope composition, inherited/currentColor paint, nested `feImage` backdrop pinning, and restoration after nested failures. This slice adds only the missing no-backdrop and none-paint render cases; no production change was made.

Status: test committed at `3ad3e04b7d99f252e5e955b17d35d0bf5a819b73`. Go execution and independent-renderer comparison remain unverified.


## L1332 — nested enable-background scope snapshots

Source review in `engine.go` confirms the SVG 1.1 distinction: an omitted declaration computes to the initial `accumulate` value, while only the explicit `inherit` keyword copies the parent's computed value. A child `new` scope is a separate backdrop owner; `seedCurrentBackgroundScope` seeds nested scopes from the ancestor's accumulated surface plus the current destination.

Added `TestSVGFilterNestedEnableBackgroundScopesPreserveBackdropInputs` to the consolidated `filter_test.go`. It renders the same nested backdrop fixture with the child declaration omitted, `inherit`, and `new`, and compares the resulting pixels. The fixture consumes both `BackgroundImage` and `BackgroundAlpha`, checking that all three paths begin with the same already-published ancestor backdrop.

Status: test committed at `e9c06db9a4792fb8a01f47c69fc592608520dce3`. The Go test has not been executed; the pixel-equivalence assertion remains unverified. No production change was made.


## L1333 — nested accumulate contribution publication

Reviewed `renderNodeWithBackgroundCapture`: a nested accumulate container with backdrop-reading descendants is rendered into a private layer; only after successful completion is that layer composited into the destination and accumulated into the enclosing `new` backdrop. The private scope allows descendant filters to read the preceding sibling backdrop without publishing partial container output to the parent.

Added `TestSVGFilterNestedContainerPublishesCompletedBackdropContribution` to `filter_test.go`. It compares an accumulate group against the equivalent flattened sibling sequence. A descendant filter consumes `BackgroundImage`; a later parent-level sibling consumes `BackgroundAlpha`. Pixel equality checks both intra-container visibility and publication of the completed nested contribution.

Status: test committed at `835b3bc2725815af3b72a42fc84509644a26b4cb`. Go execution and pixel-equivalence remain unverified; no production code was changed.


## L1334 — filtered nested-container publication

Reviewed the filter dispatch in `renderNode` and the enclosing capture wrapper. A filter on the container itself is applied before the node returns to `renderNodeWithBackgroundCapture`; therefore the parent snapshot should receive the filtered result layer, not the container's unfiltered child content.

Added `TestSVGFilterFilteredNestedContainerPublishesFilteredOutput` to `filter_test.go`. The nested container's filter first consumes caller `BackgroundImage`, then deliberately produces a fully transparent final result. A later sibling composites its `SourceGraphic` through parent `BackgroundAlpha`. The assertion distinguishes the expected half-alpha prior sibling from an accidentally published opaque child layer. The first assertion revision incorrectly expected transparency despite the prior sibling remaining visible; it was corrected in commit `0d46eae` to check the expected approximately 192-alpha composite instead.

Status: test committed at `6fce8bb42c88fb999ec71541daa6498961da042b`. Go execution and the expected transparent-pixel assertion remain unverified. No production change was made.

## Next slice — L1335

Review whether the same filtered-output publication guarantee holds when the nested container is subject to group opacity and viewport/clip isolation. Add a small matrix only for combinations not already covered by existing group-opacity and nested-SVG clipping tests, and ensure the parent backdrop sees the post-filter, post-group-compositing contribution.

## L1335 — group opacity before backdrop publication

Added `TestSVGFilterGroupOpacityIsAppliedBeforeBackdropPublication` to `filter_test.go`. An isolated nested group paints an opaque child at group opacity 0.5; a following sibling masks blue `SourceGraphic` through `BackgroundAlpha`. The expected source-over alpha is approximately 192. An unattenuated publication would instead make the result fully opaque.

Status: test committed in `338f2bd1c301355a37e68f7da3787eeef6e82168`; execution remains unverified.

## Next slice — L1336

Inspect nested SVG viewport clipping and explicit clip-path isolation around backdrop-reading descendants. Add coverage only where the parent backdrop should receive the clipped final contribution, while visible painting and backdrop contribution remain correctly separated.

## L1336 — nested SVG viewport clip and backdrop publication

Added `TestSVGFilterNestedSVGViewportClipLimitsBackdropPublication` to `filter_test.go`. The nested SVG viewport spans a narrow horizontal interval while its filtered child extends beyond that viewport. The child filter reads the enclosing `BackgroundAlpha`; a later parent sibling probes the completed parent snapshot on both sides of and inside the viewport. Outside probes should retain only the preceding half-alpha red contribution, while inside probes should also include the clipped green contribution.

This targets the distinction between visible nested-viewport clipping and the contribution accumulated into the parent backdrop. Status: test committed in `61fb5a513605404082d3a0c374c90fb0d5df095d`; Go execution and pixel expectations remain unverified.

## Next slice — L1337

Add a complementary explicit `clip-path` case around a backdrop-reading descendant, checking that clipped-out pixels do not enter the enclosing snapshot while in-clip pixels do. Keep the fixture independent from nested SVG viewport clipping so failures identify the responsible clipping boundary.

## L1337 — container clip-path and backdrop publication

Added `TestSVGFilterGroupClipPathLimitsBackdropPublication` to `filter_test.go`. An oversized filtered child is placed inside a group with an explicit clipPath. A later sibling probes the enclosing `BackgroundAlpha` both inside and outside the clip. The expected outside alpha remains that of the earlier half-alpha red contribution; the inside region additionally reflects the clipped green contribution.

This isolates group clip-path publication from nested SVG viewport clipping (L1336). Status: test committed in `fb7a6c5ad88c9956897c02e919e416bd1e5c5056`; Go execution and pixel expectations remain unverified.

## Next slice — L1338

Audit clip-path application on nested containers that themselves contain backdrop-reading descendants. Verify whether the clip is applied before any descendant contribution becomes visible to the enclosing background owner; add a regression test only if a distinct boundary/ordering case is not already covered by L1337.


## L1338 — nested container clip-path publication boundary

Added `TestSVGFilterNestedGroupClipPathsLimitBackdropPublication` to the existing `filter_test.go`. The fixture nests two independently clipped containers around a backdrop-reading descendant and probes the enclosing `BackgroundAlpha` from a later sibling. Only the intersection of both clip regions may include the green descendant contribution; pixels outside that intersection must retain the earlier half-alpha red backdrop. This extends L1337 from one group clip to nested clip composition without adding another test file.

Status: test committed; Go execution and pixel expectations remain unverified. No production change was made in this audit. Next L1339: audit clip-path resource reuse across multiple backdrop-reading descendants and verify that clip evaluation does not leak cached geometry or publication state between sibling targets.

## L1339 — shared clipPath reuse across backdrop-reading siblings

Code audit: clip-path evaluation allocates a per-target layer and mask, enters the referenced clip ID in the active reference stack only while rendering that target, and releases the stack entry with deferred cleanup. No persistent clip geometry cache is used in this path. Added `TestSVGFilterClipPathReuseAcrossBackdropReadingSiblings` to the existing `filter_test.go`: two translated sibling groups reuse one user-space clipPath while each descendant reads the enclosing `BackgroundAlpha`; a later sibling probes the accumulated parent snapshot. Both translated clip regions must receive their own contribution, and pixels outside both regions must remain unaffected.

Also corrected the L1338 raw-string delimiters in that test: the previous commit accidentally retained escape characters before Go raw-string backticks, making that test's source invalid.

Status: source and docs committed; Go test execution remains unavailable in this pass, so pixel expectations are not yet verified. Next L1340: extend sibling reuse to a nested clip reference and ensure active-reference cleanup permits a later independent sibling to render.

## L1340 — nested clipPath references reused across siblings

Added `TestSVGFilterNestedClipPathReuseAcrossBackdropSiblings` to `filter_test.go`. The shared outer clipPath contains a geometry child with its own `clip-path` reference to a second clipPath. Two translated sibling targets reuse the outer resource, read the enclosing `BackgroundAlpha`, and are followed by a parent-backdrop probe. The expected contributions are restricted to the intersection of the outer and nested clip geometries at both sibling transforms. This exercises nested reference-stack entry/cleanup in the actual clip geometry traversal rather than only testing independent sibling references.

Code-path review: `clipGeometryNode` preserves clip-path attributes on cloned geometry descendants, allowing nested clip evaluation; the outer and nested references each use scoped stack entry with deferred release. The regression is intended to detect a stale active reference suppressing the second sibling as well as clip leakage outside the nested intersection.

Status: test and docs committed; Go test execution and pixel expectations remain unverified. Next L1341: cover cyclic clipPath references (including a cycle reached from a nested clip geometry) and assert deterministic fail-closed behavior without suppressing unrelated later siblings.

## L1341 — cyclic clipPath references fail closed

Added `TestSVGClipPathCyclesFailClosedWithoutPoisoningSiblings` to the existing `filter_test.go`. Table-driven cases cover a clipPath that references itself and a two-resource cycle reached through nested clip geometry. The cyclic target must render transparent, while two later siblings using an unrelated valid clipPath must still render. This verifies cycle termination and that scoped reference cleanup prevents a failed cycle from suppressing subsequent independent uses.

Code-path review: `renderNode` checks the active clip reference before descending into the referenced clipPath; a repeated active reference returns without painting that cyclic geometry. The caller's deferred reference-scope cleanup then allows later siblings to proceed. Test execution and pixel expectations remain unverified in this pass.

Next L1342: extend cycle coverage to cycles reached through `<use>` inside clip geometry and validate reference-depth budget behavior at the boundary, ensuring deterministic complexity errors rather than unbounded recursion.

## L1342 — clipPath references through `<use>` and shared depth boundary

Added `TestSVGClipPathUseReferenceCycleAndDepthBoundary` to `filter_test.go`. The first subtest creates a cycle from an active clipPath through a `<use>` instance back to an element carrying the same clipPath; the cyclic area must remain transparent and unrelated later paint must remain visible. Two further subtests build generated `<use>` chains inside clip geometry: the exact shared reference limit (one clipPath plus `maxSVGReferenceDepth-1` use references) must render, while one additional use reference must return `ErrDocumentTooComplex`.

Static path review: clipPath references and `<use>` instances both contribute to `activeSVGReferenceDepth`; use traversal checks the combined depth before entering the next instance. The test therefore exercises the cross-kind budget, not only a use-only chain. Runtime execution and pixel expectations remain unverified.

Next L1343: inspect whether clipPath geometry traversal and use-instance geometry-bound prepasses account for the same reference depth and cycle state; add regression coverage where objectBoundingBox clip evaluation encounters a use cycle or an over-depth chain before raster traversal.

## L1343 — objectBoundingBox clip geometry prepass with `<use>`

Added `TestSVGObjectBoundingBoxClipUseGeometryPrepass` in the existing `filter_test.go`. It covers a cyclic `<use>` geometry chain measured for an objectBoundingBox-clipped target (the target must fail closed without suppressing unrelated sibling paint), an exact combined clipPath-plus-use reference limit, and a chain whose geometry-only prepass fits but whose actual clipped raster traversal exceeds the combined budget and must return `ErrDocumentTooComplex`.

Code-path finding: the objectBoundingBox branch calls `nodeGeometryBoundsWithViewport` before entering the clipPath into `clipStack`. Consequently, the geometry prepass counts the target's use references without the not-yet-active clipPath; the subsequent `renderNode` traversal checks the combined use/clip stacks and rejects the over-limit case. The regression test makes this sequencing explicit and guards the final render contract. Cycle handling in `nodeGeometryBoundsForUseInstance` returns empty geometry for an already-active use ID, which causes the objectBoundingBox target to contribute no paint.

Runtime tests remain unexecuted in this pass. Next L1344: inspect transform and viewport-dependent geometry used by objectBoundingBox clip prepasses for `<use>` instances, especially nested SVG/symbol viewport overrides and transform parity with raster traversal.

 
## L1344 — objectBoundingBox clip and independent use viewports

Added `TestSVGObjectBoundingBoxClipUseViewportInstances` in the existing `filter_test.go`. The same definition is instantiated twice with different x/y and width/height values; the test runs for both `symbol` and a referenced nested `svg`. A full-unit objectBoundingBox clip must follow each instance's own measured bounds: both expected viewport rectangles are painted and all pixels outside them remain transparent.

Static path review: the geometry prepass clones referenced `symbol`/`svg` definitions, applies use-level width/height overrides, enters the target reference scope, measures the nested viewport/viewBox subtree, and then applies the target transform plus use x/y. Raster traversal independently applies the same viewport overrides and use offset before entering the referenced subtree. No concrete transform-order defect was established in this review; this regression locks the per-instance viewport isolation contract. Runtime tests remain unexecuted.

Next L1345: extend viewport parity coverage to non-zero viewBox origins, preserveAspectRatio meet/slice/none, nested viewport overflow clipping, and transformed use instances.

 
## L1345 — non-zero viewBox origin, preserveAspectRatio, and transformed use

Added two focused regressions in `filter_test.go`: `TestNestedSVGViewportMatrixNonZeroViewBoxPreserveAspectRatio` directly checks nested viewport matrices for centered `meet`, centered `slice`, non-uniform `none`, and max-aligned `meet` with a negative/non-zero viewBox origin; `TestSVGObjectBoundingBoxClipUseTransformedNonZeroViewBox` exercises a transformed symbol instance under an objectBoundingBox clip.

The direct matrix expectations independently account for viewport x/y placement, alignment offsets, scale selection, and subtraction of the viewBox minimum. The render regression checks a fully covered interior region and a guard band well outside the translated/scaled instance, avoiding brittle assertions on antialiased edge pixels. This pass adds no production-code change because static review of `nestedSVGViewportMatrix` found the expected viewBox-origin and preserveAspectRatio mapping sequence.

Runtime tests remain unexecuted. Next L1346: add end-to-end objectBoundingBox clip checks for nested viewport overflow hidden/visible and compare clipped output for transformed referenced SVG instances.


## L1346 — nested SVG overflow parity inside objectBoundingBox clips

Added `TestSVGObjectBoundingBoxClipNestedSVGOverflowParity` in the existing `filter_test.go`. It compares the nested SVG viewport's default overflow behavior, explicit `hidden`, and `visible` while the nested SVG is itself clip geometry in an objectBoundingBox clipPath. Interior and exterior pixels verify that hidden/default overflow are constrained to the nested viewport while visible overflow extends beyond it.

Static path review: geometry bounds intersect nested SVG descendants with the physical viewport for default/hidden overflow; raster rendering isolates the nested SVG surface and composites it through the corresponding viewport rectangle. The visible case intentionally omits that viewport intersection. No production-code defect was established in this pass. Runtime tests remain unexecuted.

Next L1347: cover transformed nested viewport clips (rotation/skew), nested viewport clips intersecting explicit clip:rect(), and overflow declarations resolved through CSS variables and CSS-wide keywords.


## L1347 — computed overflow values in nested clip viewports

Added `TestSVGObjectBoundingBoxClipOverflowCSSComputedValues` to the existing `filter_test.go`. It covers `overflow` resolved through custom properties (`hidden` and `visible`) and explicit `inherit` from a parent group, while the nested SVG contributes objectBoundingBox clip geometry. Interior/exterior pixel samples distinguish clipping from visible overflow.

The raster path also has a separate intersection for physical viewport clipping and legacy `clip:rect()` in the mapped user coordinate system. This pass records that behavior for follow-up transformed intersection coverage; it does not claim a new implementation fix. Runtime tests remain unexecuted.

Next L1348: add pixel coverage for transformed nested viewport clipping intersected with `clip:rect()`, including non-zero viewBox origins and rotation/skew.



## L1348 — transformed nested viewport and legacy clip:rect() intersection (2026-12-18)

Added `TestNestedSVGViewportClipIntersectsLegacyClipRectUnderTransforms` to the existing `filter_test.go`. The test exercises the actual `compositeNestedSVGClip` compositor with two independent coordinate transforms: a rotated viewport with a mapped user-space clip rectangle, and a skewed viewport with non-uniform user-space mapping. Every output pixel is checked against the intersection of the physical viewport and the user-space clip rectangle, using pixel-center sampling to avoid edge ambiguity.

This is a focused compositor contract test, not a complete end-to-end SVG conformance claim. It adds no production-code change: static review found the compositor already inverts the viewport and user transforms independently before applying both predicates. Runtime execution and independent-renderer comparison remain outstanding.

Next L1349: add end-to-end SVG fixtures combining nested SVG `viewBox` with a non-zero origin, `preserveAspectRatio`, `transform-origin`/rotation or skew, and CSS-computed `clip:rect()`; verify geometry-prepass bounds and raster output agree. Then audit invalid/singular transforms and `auto` edges in `clip:rect()`.


## L1349 — end-to-end nested SVG clip:rect() with non-zero viewBox and transform (2026-12-18)

Added `TestNestedSVGClipRectNonZeroViewBoxAndTransform` to the existing `filter_test.go`. This is an end-to-end render test (SVG input through parsing, computed style, nested viewport mapping, and raster output) with two cases: a non-zero viewBox origin under `preserveAspectRatio="none"`, and a rotated nested viewport. Both use `overflow="visible"` to isolate the legacy CSS `clip:rect()` behavior and scan the full output for the painted bounds.

The expected bounds are intentionally tolerant by approximately one pixel to avoid asserting antialiasing implementation details. Runtime execution is still pending; if the test exposes a renderer defect, fix the implementation before marking this item verified.

Next L1350: run focused Go tests where execution is available; add computed CSS custom-property/inherit cases for `clip:rect()`, plus singular-transform and all-`auto` edge coverage. Compare the resulting raster bounds against the geometry prepass and record actual test outcomes.


## L1350 — clip:rect() unit resolution and singular-transform edges (2026-12-18)

Added `TestSVG11ClipRectResolutionAndSingularTransformEdges` to the existing `filter_test.go`. It checks that an all-`auto` rectangle delegates to the SVG viewport clipping path (rather than creating a redundant explicit clip rectangle), invalid percentage rejection, and safe no-op behavior when either the physical viewport transform or user-space transform is singular.

The em/ex case records the current implementation's resolved coordinates: with a viewBox origin of (-5,-7), `rect(1em, 2em, 3em, 1ex)` at 10px font size resolves to top=10, right=20, bottom=30, left=5. The test is intended to catch unit/origin regressions. Runtime execution is pending and must confirm these expectations before this item is marked verified.

Next L1351: add end-to-end CSS `var()` and explicit `inherit` cases for `clip:rect()`; then reconcile computed-style resolution, geometry-prepass bounds, and final raster bounds. Review any failing expectation before changing implementation.


## L1351 — computed clip values: var(), fallback, invalid-at-computed-value, inherit (2026-12-18)

Added `TestSVG11ClipComputedCustomPropertiesAndExplicitInherit` to the existing `filter_test.go`. The test covers a locally defined custom property, a `var()` fallback, explicit `clip:inherit` from a parent group (the property is otherwise non-inherited), and an invalid custom-property substitution resetting the computed value to `auto`.

This pass targets the computed-style contract directly through `styleFor`, isolating CSS cascade/substitution semantics from raster edge antialiasing. It does not replace the existing end-to-end raster tests. Runtime execution is pending; if a case fails, verify whether the issue is custom-property resolution, CSS-wide keyword handling, or clip grammar parsing before changing production behavior.

Next L1352: add an end-to-end nested SVG fixture combining inherited clip via explicit `inherit`, custom-property substitution, and a non-zero viewBox origin; compare final painted bounds against the computed clip rectangle and geometry prepass.


## L1352 — end-to-end computed clip values and nested viewport raster bounds (2026-12-18)

Added `TestNestedSVGClipRectComputedValuesMatchRasterBounds` to the existing `filter_test.go`. The end-to-end cases exercise a parent-defined custom property consumed by a nested SVG through `var()`, and explicit `clip:inherit` of the parent's otherwise non-inherited legacy clip property. Both use a non-zero-origin viewBox, non-uniform viewport mapping, visible overflow, and a full-image pixel scan to ensure final raster output stays within the mapped user-space clip rectangle.

The expected painted region is approximately device coordinates (12.8, 6.4) through (19.2, 9.6). The test checks final raster pixels against this clipped region, while the geometry prepass is expected to retain the full mapped object bounds (8, 4) through (24, 12). Runtime execution is not yet confirmed. The Go workflow run 50214128229 for the production-fix commit failed in both `go test ./...` and `go vet ./...` before compiling package tests because `cmd/svg2image/main.go` imports `github.com/jilieryuyi/svg2image`, which the module does not provide. Per the current development instruction, this pre-existing CI/module-layout issue is deferred; it is not evidence that the new clip tests passed or failed.

Next L1353: audit downstream consumers of nested SVG geometry bounds, especially filter primitive regions, objectBoundingBox calculations, and temporary surface allocation. Verify that the newly tightened bounds do not under-allocate surfaces or clip filter input prematurely; add focused regression cases before broadening the implementation.


## L1353 — preserve object bounding box semantics across legacy clip (2026-12-18)

A downstream-consumer audit found that the L1352 attempt to intersect `clip:rect()` into the generic geometry prepass was semantically incorrect. SVG 1.1 defines object bounding box calculations exclusive of clipping, masking, filter effects, opacity, and stroke width. SVG 2 likewise distinguishes an object bounding box (computed with the `clipped` flag false) from a clipped bounding box. Filter, mask, and clipPath `objectBoundingBox` coordinate systems must therefore be based on unclipped geometry.

Reverted the generic prepass intersection. Updated `TestNestedSVGClipRectComputedValuesMatchRasterBounds` to assert two intentionally different contracts: raster output stays within the mapped legacy clip rectangle (approximately 12.8,6.4–19.2,9.6), while object geometry prepass retains the full mapped rectangle (8,4–24,12). This prevents clipping from shrinking the bounding box used by downstream objectBoundingBox consumers or causing incorrect filter/mask region placement.

Specification references reviewed: SVG 1.1 Object Bounding Box Units (bounding box computed exclusive of clipping, masking, filter effects, opacity, and stroke-width); SVG 2 §8.10 Bounding boxes (object bounding box uses `clipped=false`). The relevant source is the W3C SVG 2 coordinate systems specification: https://www.w3.org/TR/SVG2/coords.html.

CI remains deferred as requested. The earlier workflow failure is a module import/layout error before tests compile, so these assertions still require a runnable package test invocation.

Next L1354: add a targeted render regression in which a nested SVG with `clip:rect()` is referenced by a filter or mask using `objectBoundingBox`. Verify the effect region is based on the full unclipped object bounds, then verify final clip application occurs at the correct compositing stage. Include a filtered source extending outside the visible clip to ensure blur/offset samples are not prematurely truncated.


## L1354 — apply nested SVG legacy clipping after filter evaluation (2026-12-18)

A render-path audit confirmed that `applySVGFilter` creates SourceGraphic by cloning the filtered target, removing `filter`, then rendering the clone. For a nested `svg` target, the clone previously retained the legacy `clip:rect()` and viewport overflow behavior. The ordinary nested-SVG renderer therefore clipped the source before filter primitives ran. This incorrectly prevented pixels outside the clip from contributing to blur/offset results that should become visible inside the final clip.

Fixed the filter-specific path:

- For nested SVG SourceGraphic construction, neutralize the target's legacy `clip` and set overflow to visible on the temporary clone. This does not modify the source tree or the computed style used by final compositing.
- Resolve the original target's legacy clip rectangle in nested user space and construct its device-space inverse transform.
- Keep nested viewport clipping (including the `clip:auto` viewport case) as a post-filter condition.
- Apply legacy clip and viewport clip while compositing the final filter result, after primitive evaluation and opacity handling.
- Keep the filter region calculation based on the unclipped target geometry; the regression fixture uses `filterUnits="objectBoundingBox"`.

Added `TestNestedSVGClipRectIsAppliedAfterFilterEffects` to the existing `filter_test.go`. The fixture places a source rectangle immediately outside the nested SVG's legacy clip and applies Gaussian blur. It asserts that the blur tail reaches a pixel inside the clip, that the edge remains partially transparent, and that pixels outside all four clip edges remain transparent.

The implementation and regression test are committed, but runtime execution remains unconfirmed. The known GitHub Actions module-layout failure is still deferred per instruction; do not treat CI compilation failure as a test result.

Next L1355:
1. Add the equivalent post-filter clipping regression for CSS-specified `clip:rect()` (including custom-property resolution) and a transformed nested SVG.
2. Verify `clip:auto`, default overflow clipping, and explicit `overflow:visible` combinations remain consistent between ordinary and filtered rendering.
3. Audit `maskUnits="objectBoundingBox"` and `maskContentUnits="objectBoundingBox"` with nested clipped SVG targets; verify the mask region/content coordinate frames use unclipped geometry.
4. Add an offset-based case alongside Gaussian blur to ensure filter input pixels outside the final clip can contribute after transformation.


L1354 follow-up review: retained the distinction between an absent/invalid clip value and a syntactically present but empty `clip:rect()`. The latter must suppress all filter output; it is not equivalent to having no clip. The filter compositor now tracks clip presence separately from rectangle validity and fails closed for an empty rectangle.


L1354 regression expansion: the same consolidated test now also exercises a translated nested SVG, verifying that the post-filter clip inverse includes the element transform as well as the nested viewport/viewBox mapping. It also covers a syntactically present empty `clip:rect()`; the compositor distinguishes this from an absent/invalid clip and suppresses all output. The filter fixture uses `filterUnits="objectBoundingBox"`, with an explicit region extending beyond the visible clip so the Gaussian tail can be observed after final clipping.


## L1355 — objectBoundingBox masks and deferred nested viewport clipping (2026-12-18)

Audited the nested clipped-SVG Mask path. The mask renderer obtains target geometry through `nodeGeometryBoundsWithViewport` and constructs the object-box transform from those geometry bounds. The geometry prepass intentionally excludes clip effects, so both `maskUnits="objectBoundingBox"` and `maskContentUnits="objectBoundingBox"` are based on the full, unclipped object geometry. The mask renderer also expands temporary source/mask surfaces to the destination bounds whenever the target subtree or mask contains a Filter, preventing Filter input from being prematurely cropped to the Mask region.

Added `TestNestedSVGClipDoesNotShrinkObjectBoundingBoxForMask` to `filter_test.go`. It covers two independent cases: a mask region selecting the right half of the full object box, and mask content selecting that same right half through `maskContentUnits="objectBoundingBox"`. The nested SVG is clipped to its left half; neither case may paint. If clip were incorrectly used to shrink the object box, the selected half would shift and become visible.

A second review found an interaction in L1354's SourceGraphic clone: setting its clip declaration to an invalid neutral value caused computed `clip:auto`, and SVG 1.1's independent auto viewport clip still ran even with `overflow="visible"`. That meant viewport-external source pixels could still be discarded before Filter evaluation. Added the internal `deferNestedSVGViewportClip` marker to the temporary SourceGraphic clone. The ordinary nested-SVG renderer continues to perform viewport/viewBox mapping, but skips both overflow and clip:auto viewport clipping for this temporary clone; the original target's viewport and legacy clip constraints are applied at final filter compositing.

Added `TestNestedSVGAutoClipIsAppliedAfterFilterEffects`: with `overflow="visible"` and default `clip:auto`, a source rectangle outside the nested viewport must blur into the viewport, while final output outside the viewport remains transparent.

Runtime tests remain unconfirmed. GitHub Actions' known module-layout/import failure is still deferred per instruction.

Next L1356:
1. Add a filtered nested SVG test for CSS `clip:rect()` resolved through `var()` and inherited computed values, verifying the same post-filter path.
2. Add an `feOffset` case with SourceGraphic outside the final legacy clip and assert the translated pixels become visible inside it.
3. Exercise transformed nested SVG plus `maskUnits` and `maskContentUnits` object-box masks, including nonzero viewBox origins.
4. Review nested SVG clipping when the Filter itself is referenced through `<use>`, ensuring the temporary clone marker does not leak to the source tree or referenced instances.


## L1356 — CSS-computed legacy clip and offset ordering (2026-12-18)

Added two consolidated regression tests to `filter_test.go`:

- `TestNestedSVGFilterResolvesCSSClipAfterFilterEffects` verifies that a nested SVG's CSS `clip:rect()` supplied through a same-element custom property (`var(--clip-box)`) and an explicit `clip:inherit` both remain final compositing constraints. In both cases, a source rectangle outside the clip must contribute a partial Gaussian-blur tail just inside it, while pixels beyond all four clip edges remain transparent.
- `TestNestedSVGClipIsAppliedAfterFilterOffset` verifies that SourceGraphic outside the legacy clip can be shifted into the clipped region by `feOffset`. It also checks that the original source location outside the final clip is not painted.

These tests exercise the computed-style route through `styleFor` and the filter compositor's final legacy-clip mapping, complementing L1354's presentation-attribute and transformed-target cases. They do not introduce a new test file.

Runtime execution is not confirmed in this environment. The latest GitHub Actions run is queued; do not infer test success from commit creation or queue status.

Next L1357:
1. Exercise CSS `var()` clip on a transformed nested SVG with a nonzero viewBox origin, including a custom property inherited from an ancestor.
2. Verify objectBoundingBox Mask region and content coordinates on transformed nested SVG targets with nonzero viewBox origins; distinguish full object geometry from viewport geometry.
3. Audit Filter applied through `<use>` for nested SVG references, ensuring deferred viewport clipping remains scoped to the cloned SourceGraphic and does not leak across instances.
4. Add an interaction matrix for nested viewport `overflow` initial/visible/hidden and `clip:auto`/explicit `clip:rect()`, comparing filtered and unfiltered behavior.


## L1357 — Filtered nested SVG instances through use (2026-12-18)

Reviewed the `use` instance path in `renderNodeContent`. Each use instance shallow-copies the referenced root node and then renders it under the use instance's transform and computed context. When the referenced root is a nested `svg` carrying a Filter, `applySVGFilter` receives that instance clone as its target. Its SourceGraphic clone is a second, local shallow copy; `deferNestedSVGViewportClip` is set only on this temporary SourceGraphic copy. The original referenced node and the per-use instance root are not modified, and the flag is not stored in the ID map or shared between uses.

Added `TestUseReferencedFilteredNestedSVGDefersViewportClipPerInstance` to `filter_test.go`. Two separate `use` instances reference the same filtered nested SVG. Each must retain the blur contribution from SourceGraphic just outside its own viewport, while pixels outside each viewport and in the gap between instances remain transparent. A third `use` instance references an otherwise equivalent unfiltered nested SVG with source geometry outside its viewport; it must remain fully clipped. This guards both per-instance behavior and against accidental leakage of the temporary deferral state.

Static review confirms that the marker is set only on the SourceGraphic clone inside `applySVGFilter`, checked only by nested-SVG viewport clipping in `renderNode`, and not assigned to the use-instance clone. Runtime tests remain unconfirmed.

Next L1358:
1. Add transformed nested-SVG `use` instances with nonzero viewBox origins and CSS `clip:var()` inherited from an ancestor, validating both transform composition and per-instance custom-property scope.
2. Exercise objectBoundingBox Mask region and content coordinates on transformed nested-SVG use instances with nonzero viewBox origins.
3. Build a focused matrix for `overflow` initial/visible/hidden crossed with `clip:auto` and explicit `clip:rect()`, comparing filtered and unfiltered references.
4. Review whether Filter effects on a `use` host (rather than on the referenced SVG root) require propagating deferred SourceGraphic clipping through referenced descendants; keep this separate from the already-covered case where the referenced SVG itself owns the Filter.


## L1358 — Transformed nested viewport with inherited CSS clip variable (2026-12-18)

Added `TestNestedSVGTransformedNonZeroViewBoxInheritedVarClip` to the existing `filter_test.go` module. The fixture places a custom property on an ancestor group, resolves the nested SVG's `clip:var(--nested-clip)`, uses a non-zero viewBox origin, and applies a translation to the nested SVG. Raster assertions constrain the painted bounds to the transformed user-space clip and require substantial coverage of the expected region. This complements L1352's nonzero-origin computed-clip coverage by adding an explicit nested-element transform.

A further static review of Filter-on-`use` host semantics found an important distinction that remains open: `renderNode` dispatches the host's Filter before the ordinary `use` group rendering path. The Filter SourceGraphic clone is therefore the `use` node, and its referenced nested SVG is expanded while rendering the SourceGraphic. That referenced SVG currently applies its own viewport/legacy clip during SourceGraphic generation. The existing deferred-clip flag only handles the case where the Filter target itself is a nested `svg`; it does not by itself defer clipping on nested SVG descendants reached through a filtered `use` host. The final compositor also currently has a dedicated nested-SVG post-clip path keyed to `n.name == "svg"`, so a correct fix must preserve and apply the referenced viewport constraints after the host Filter rather than merely suppressing clipping in the SourceGraphic. This is an implementation gap to resolve, not a passing behavior claim.

Runtime test execution is not confirmed. Static test review and source-path inspection are not substitutes for executing the Go test suite.

Next L1359:
1. Design a scoped deferred-viewport-clip collection for Filter SourceGraphic traversal, capable of recording nested SVG viewport and legacy clip constraints encountered inside a referenced `use` subtree.
2. Apply the recorded constraints after the host Filter result is produced, preserving each referenced instance's composed transforms, viewBox mapping, and independent clip stack; avoid mutating source-tree nodes or sharing instance state.
3. Add a regression where a Filter is attached to the `use` host and the referenced nested SVG has source geometry outside its viewport that blurs into the viewport. Include two use instances and an unfiltered control instance.
4. Continue the objectBoundingBox Mask matrix for transformed nested SVG/use instances with nonzero viewBox origins only after the deferred-clip behavior is isolated.
