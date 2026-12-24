# Development plan addendum

This file records incremental plan entries that are appended without rewriting the large historical DEVELOPMENT_PLAN.md. The active branch remains main. CI results are ignored; a test is marked passed only after local execution.

## Current priority snapshot

## DEV-783 — Fail closed on repeated ClipPath child edges (2026-12-25)

- A repeated ClipPath reference encountered while painting a child silhouette now contributes no geometry. Previously, the general unavailable-clip fallback painted that child's raw geometry into the mask, leaking pixels from self/mutual cycles.
- Normal host elements outside ClipPath geometry retain the existing behavior: paint normally when their clip effect is unavailable. This distinction prevents the cycle fix from suppressing unrelated host geometry.
- Commit: `b108707363573e66929e543c6e6d072c53421a10`.
- **Status:** source fix committed; local focused tests pending; no PASS claimed. CI ignored.
- **Next:** verify transformed ClipPath rendering, self/mutual resource cycles, mixed child/resource cycles, and sibling reuse after a cycle.


## DEV-782 — Preserve fractional ClipPath edge coverage (2026-12-25)

- ClipPath geometry now uses the shared 4×4 subpixel coverage rasterizer instead of binary pixel-center membership. This restores partial alpha at fractional clip boundaries and aligns clip geometry with normal SVG paint coverage.
- Removed the obsolete center-only rasterizer. Updated the prior subpixel-boundary test to assert quarter/three-quarter AA coverage on the common sample grid.
- Existing test files only; no new test file.
- Commits: `b04bb4f03634eb03ba237022c5e424a644f0e08e`, `c361a04640330de7720297823eb8989ef3cf2d87`, `e7496da2855a7b93925613343c3ed9f710dfdc6a`.
- **Status:** implementation and tests committed; local Go test execution pending; no PASS claim. CI ignored.
- **Next:** validate fractional ClipPath edges, pixel-center edge coverage, and transformed/nested clip regressions.


## DEV-781 — Honor explicit CSS inherit for non-inherited clip-path (2026-12-25)

- Explicit `clip-path: inherit` was incorrectly grouped with `initial` and `unset` in `styleProperty`, returning none without consulting the parent.
- Narrowed that early-return condition to `initial` and `unset`. The general CSS-wide inherit resolver now walks the parent chain; default clip-path inheritance remains disabled.
- Existing direct-parent and nested-SVG inheritance tests retained; no new test file.
- Commit: `e8945455c0a700340bf7472aa8fadac3a244351a`.
- **Status:** production fix committed; focused local test execution pending; no pass claimed. CI ignored.
- **Next:** run direct-parent, nested-SVG explicit-inherit, unset, and CSS cascade regressions.


## DEV-780 — Exercise ClipPath scope rollback on a real descendant failure (2026-12-25)

- The prior fixture contained only a valid SVG `g` with a valid `rect`. Since groups are accepted ClipPath geometry and the child is supported, nil was the correct renderer result; the fixture did not induce a failure.
- Retained the valid rect and appended an unsupported SVG `text` descendant. This forces an error after partial temporary-mask painting and meaningfully checks clip/use reference-stack restoration, temporary pixel-budget release, and unchanged destination.
- Production code unchanged; no new test file.
- Commit: `b98b98f0887b2dcbfe56949d2851218e71e16024`.
- **Status:** fixture correction committed; focused local test execution pending; no pass claimed. CI ignored.
- **Next:** run focused rollback and adjacent unsupported ClipPath descendant tests.


## DEV-779 — Correct explicit transform-origin comparison for offset viewBox (2026-12-25)

- The explicit comparison in `TestClipPathDefaultTransformBoxUsesNonzeroViewBoxOrigin` used `transform-origin:0 0`. CSS lengths are offsets from the reference-box top-left, so with viewBox origin `(-10,5)`, this pivot is `(-10,5)`, not global `(0,0)`.
- Corrected the explicit equivalent to `transform-origin:10px -5px`, which resolves to global user-space `(0,0)`; retained the expected `translate(55px,-5px) rotate(90deg)` matrix. Production implementation unchanged.
- No new test file.
- Commit: `744fe91e94afabd519417186e08750228fafef6e`.
- **Status:** fixture math corrected; local focused test execution pending; no pass claimed. CI ignored.
- **Next:** run focused and neighboring transform-origin equivalence tests.


## DEV-778 — Verify mixed-sign shear clip failure against sampling fix (2026-12-25)

- The reported opaque green sibling (expected alpha 143 / 9⁄16) matches the previously identified fixed-sample-count defect.
- Existing main commit `5711b1c987c0c8978370c10f98178325c5e30f54` already fixes this: `rasterizeFloatPaintWithSamples` honors its `samples` parameter. Current `paint.go` confirms the clip center-sampling path passes 1 and normal paint passes 4.
- No duplicate production change or test expectation change is justified from this failure report alone.
- **Status:** current-main source audit complete; local focused execution unavailable; test result remains unverified against the current source. CI ignored.
- **Next:** rerun the focused test after synchronizing the latest main checkout and clearing stale build artifacts; if reproducible, inspect exact source revision and transformed sibling coverage.


## DEV-777 — Correct partial filter-surface intersection assertion (2026-12-25)

- The test surface bounds are `[3,8) × [4,7)`; clip rectangle `[1,5) × [5,9)` intersects it as `[3,5) × [5,7)`. Thus pixel (3,6) must be retained; the old test predicate incorrectly allowed only y=5.
- Updated the existing test predicate to cover both rows and both columns in the intersection. The production `clipFilterSurface` implementation was left unchanged.
- No additional test files.
- Commit: `f9390aebd69422122e12a9906fb96b409b41bf68`.
- **Status:** geometry audit and assertion correction complete; local focused test execution pending; no pass claimed. CI ignored.
- **Next:** execute the focused test and neighboring empty-region/SubImage clip tests.


## DEV-776 — Correct extreme-viewBox clip sibling fixture (2026-12-25)

- The reported green sibling used y=`1.05e150`, but the root viewBox y interval is `[1e150, 1.0000000001e150]`. The sibling was therefore outside the viewport; expecting it to paint contradicted SVG viewport clipping.
- Corrected the existing `clip_test.go` fixture to y=`1.0000000005e150`, the midpoint of the viewBox's vertical extent. The extreme-coordinate stress condition is retained.
- No production rendering changes and no additional test files.
- Commit: `e9de851198cbedcd31df96d5d27fe039168fdfdc`.
- **Status:** source/coordinate audit complete; focused local Go execution pending; no test pass claimed. CI ignored.
- **Next:** execute the focused test on synchronized `main`, then adjacent clip/viewport extreme-coordinate regressions.


## DEV-730 — Align bilinear image fuzz inputs with absolute source coordinates (2026-12-24)

- **Reported failures:** `FuzzBilinearImageColorNonZeroBounds` failed all three seed cases when the generated source image had negative/non-zero `Bounds().Min`; the fuzz loop passed local pixel offsets (0,0), (1,0), etc. to `bilinearImageColor`.
- **Contract audit:** `bilinearImageColor` explicitly accepts absolute source-image coordinates and converts them to bounds-relative coordinates internally. The production draw path also supplies absolute coordinates through `svgImageSampleCoordinates`; `TestBilinearImageColorUsesAbsoluteBoundsCoordinates` independently asserts this contract.
- **Correction:** Updated the existing grouped tests in `image_element_test.go` to pass `originX+x` / `originY+y` for integer pixel centers and to offset interpolation probes by the generated origin. Corrected adjacent non-zero-bounds and premultiplied-alpha test calls to use absolute coordinates as well. No production sampler change is warranted; changing it to accept local coordinates would contradict its established callers and absolute-coordinate regression.
- **Scope:** Test-contract correction only; no new test file and no production behavior change.
- **Additional evidence (2026-12-24):** The subsequent user report still shows the old failure signature: sampling local (0,0) with a negative-origin source produces the last-edge pixel, which is exactly what the pre-correction call `bilinearImageColor(src, float64(x), float64(y))` would do after subtracting Bounds.Min. The current main test source passes absolute coordinates. This report therefore does not validate the corrected source; synchronize the checkout before interpreting the result as a remaining production defect.
- **Additional regression:** Added deterministic `TestBilinearImageColorUsesNegativeBoundsOrigin` in the existing `image_element_test.go`, and expanded the fuzz failure diagnostic to print both local and absolute coordinates.
- **Status:** source corrections committed; focused local execution on the synchronized main checkout still pending. The 1683 failures remain unclassified until rerun against this exact source.
- **Next commands:** `go test -run '^FuzzBilinearImageColorNonZeroBounds
| Priority | Workstream | Status | Progress | Next focus |
|---|---|---|---:|---|
| P0 | CSS selector parsing, nesting bounds, specificity | In progress | 75% | Continue selector-list, pseudo-class and namespace boundary audit |
| P0 | SVG path parsing, command semantics and complexity budgets | In progress | 88% | Reconcile post-close implicit-subpath budget regression on exact main HEAD; then continue numeric grammar and marker tangent boundaries |
| P0 | CSS selector lists, pseudo-classes and namespaces | In progress | 60% | Continue functional selector-list and namespace resolution |
| P0 | CSS declaration parsing and cascade | In progress | 69% | Verify normal/important, shorthand/longhand and rollback boundaries |
| P1 | SVG document structure, namespaces and references | In progress | 62% | Continue use/nested viewport/reference boundary coverage |
| P1 | SVG geometry, transforms, clipping and markers | In progress | 62% | Verify matrix, viewport clip, marker and stroke bounds |
| P1 | SVG painting, opacity, filters and compositing | In progress | 56% | Continue filter graph, backdrop inputs and temporary-surface limits |
| P1 | SVG gradients, patterns, colors and paint servers | In progress | 68% | Continue coordinate systems, interpolation and contextual cache isolation |
| P2 | SVG text, fonts and foreignObject | In progress | 47% | Continue layout, font metrics, bidi/whitespace and XHTML integration |
| P2 | SVG animation, interaction and extensions | Not started | 0% | Define static-renderer scope and explicit unsupported behavior |
| P2 | Protocol coverage matrix and final acceptance | Not started | 0% | Reconcile clause ledger and establish evidence-based acceptance |

Progress values are workstream estimates, not percentages of the SVG specification.


## DEV-735 — CSS math percentages for transformed nested `<use>` coordinates (2026-12-24, expanded)

- **Protocol gap addressed:** `<use>` x/y accept SVG length-percentage values; CSS math percentage terms must resolve against the containing nested viewport's corresponding axis before host and viewport transforms are composed.
- **Regression:** `TestUsePercentagePositionCSSMathComposesWithNestedSVGTransform` in the existing `use_test.go` now covers both x and y. It compares `calc(75% + 1px)` with resolved user-space coordinates (x=13 in a 16-unit viewBox width; y=7 in an 8-unit viewBox height), under a non-zero viewBox origin and composed ancestor/nested transforms. Explicit 2×2 instance dimensions keep the painted geometry constrained.
- **Implementation review:** `svgViewportCoordinate` delegates to `svgViewportLength` / `svgCSSMathLength` and does not add the active viewBox origin a second time. No production change is justified without a failing runtime reproduction.
- **Commits:** initial test `c661919f751b8b9bdeef5d5ca42b53a074c65ff4`; x/y expansion `307dd14335de15db8a509aac4dc433fffbde7ad7`.
- **Validation:** Go test execution unavailable in this GitHub editing workflow; focused local execution pending. No pass claimed. CI ignored.
- **Next:** run the focused x/y CSS-math and adjacent nested-use coordinate tests, then audit equivalent percentage resolution for nested SVG x/y, geometry coordinates and marker positions.
- **Progress:** source audit 100%; grouped regression authored 100%; local execution 0%; conformance acceptance 0%.


## DEV-734 — Reject stale validation report for nested-use clip and XML namespace fixes (2026-12-24)

- The latest user-supplied test output still reports the pre-fix XML assertion text `want only xml:lang`. The current `main` version of `xml_test.go` instead requires exactly two accepted keys (expanded XML namespace lang plus canonical alias), so the reported test was not executed from the current main source.
- The same report cannot validate the nested-use clip fix: current `engine.go` composes `svgUsePlacementWithViewportOrigin` into the userSpaceOnUse clip base, matching the use-instance placement path. The reported pixels are from a run that does not establish this code was present.
- No further production changes made based on this stale report; changing geometry again without running the committed fix would risk compounding an unverified patch.
- **Required validation:** synchronize to the latest main commit, verify the exact source snippets, run the two nested-use tests and XML test individually, then run the package/full suite. Local execution is unavailable in this workflow; CI remains ignored.
- **Status:** code and tests committed; user-side synchronized validation pending. The reported 1676 failures are not counted as resolved.

## DEV-735 — Confirm stale test binary/source using exact line evidence (2026-12-24)

- Rechecked the latest `main` source after the repeated report. In `xml_test.go`, line 34 is a comment describing the canonical `xml:lang` alias; the assertion at line 38 says `want expanded xml:lang and its canonical alias`. The reported failure says `xml_test.go:34` and `want only xml:lang`, which cannot be emitted by this source revision.
- The two use-test failure locations also align with the same current test bodies, but line numbers alone do not establish that the test binary was rebuilt from current source. The identical pixel results are therefore not sufficient to justify another matrix change.
- Static review confirms both instance rendering and host userSpaceOnUse clip construction call `svgUsePlacementWithViewportOrigin`; clip construction additionally composes the host transform list. No production change made without a current-source reproduction.
- **Gate:** user-side test output must include the current `xml_test.go` assertion wording (or at minimum the synchronized `HEAD`/ `origin/main` SHAs and a fresh targeted test run). The reported 1672 failures remain unresolved/unverified. CI ignored.

## DEV-737 — Correct nested-use transform bounds and percentage fixtures (2026-12-24)

- **Implementation:** bounds traversal now includes a direct `<use>` host transform only when the caller does not own it. Parent group and referenced-target traversals explicitly defer it to the caller, avoiding missing or duplicate transforms. Symbol viewport mapping is appended to the already composed host/placement/target matrix, preserving the host transform.
- **Regression fixture correction:** percentage coordinates resolve against the active viewport extent; explicit equivalents must not add viewBox minima again. Corrected the three-level references: nested viewport x/y 30/10, inner use 40/10, sibling use 50/10.
- **Commits:** final bounds implementation `5572fcd3f588273c9ed29b11728f50f6822cf6a0`, symbol viewport composition correction `fcc92803235bce3f97f54eed8328ae511794d42f`, fixture correction `297a433bbabb9c195ba14b99657e830aad1f5753`. Earlier intermediate attempt `1ddb94e...` was superseded.
- **Validation:** source-level only; local Go execution pending. No pass claimed. CI ignored.


## DEV-736 — Resolve CSS math in `<use>` user-space Mask transforms (2026-12-24)

- **Audit finding:** the shared `svgUseSupplementalTransform` helper, used to position `userSpaceOnUse` Mask regions and Mask content, resolved x/y with `nestedSVGLengthWithFont`. That parser handled simple percentages and units but did not evaluate CSS math functions such as `calc()`, unlike ordinary `<use>` placement.
- **Implementation:** switched the helper to `svgViewportCoordinate` for both axes, aligning Mask host-effect placement with the renderer's `<use>` coordinate resolver and CSS math support.
- **Regression:** added `TestUseUserSpaceOnUseMaskResolvesCSSMathXY` to existing `use_test.go`; it compares x/y `calc(25% + 1px)` against axis-specific absolute equivalents (x=7 in a 24-unit viewport, y=5 in a 16-unit viewport), comparing every output pixel.
- **Commits:** implementation `82946d533de8d8327c512933e676804fd4833611`; regression `ff2e89eb4cb0b0a14b66ec7414a42145741c831b`.
- **Validation:** source-level review complete; Go tests were not executable in this GitHub editing workflow. Focused test remains pending; no pass claimed. CI ignored.
- **Next:** audit equivalent CSS math and viewport-basis handling across userSpaceOnUse ClipPath and Mask resource transforms; then run focused effect parity tests.
- **Progress:** implementation 100%; regression authored 100%; local execution 0%; protocol acceptance pending.


## DEV-737 — Preserve clip geometry at repeated resource edges (2026-12-24)

- Follow-up review found a remaining raster-time guard in `renderNode`: when a clip-path edge repeated while `parent.clipGeometry` was true, it returned an empty contribution. This contradicted DEV-736's intended edge-local cycle semantics and erased the self-cycle silhouette.
- Removed the special empty return. A repeated edge now skips only the recursive clip application and continues rendering the current node's own geometry. This preserves the self-cycle shape; in a mutual cycle, the nested resource's own shape is retained and naturally intersects the outer shape.
- Implementation commit: `f60316180e7ecf445eb1511e72e08c7736ad02b1`.
- The reported indirect-`use` error text is absent from current `engine.go` and `svg2image.go`; current renderer branches return the host content for an invalid clip resource. The unchanged log therefore still does not establish execution of current main. Search-index inspection also found no matching source text.
- **Verification:** static source change only; Go tests not executable in this GitHub editing workflow. Focused test execution remains pending. CI ignored.


## DEV-738 — Restore inline-style precedence for referenced SVG viewport properties (2026-12-24)

- **Reported regressions:** inline `overflow:hidden` must override a stylesheet `overflow:visible`, and inline `overflow:visible` must override stylesheet `overflow:hidden`, including when the SVG is instantiated through `<use>`.
- **Root cause:** two manually constructed `cssCascadeCandidate` values in `styleProperty` and `nestedSVGOverflowDeclarationIsInherit` omitted `layerRank`. Their zero-value rank incorrectly allowed an unlayered stylesheet candidate (rank `1<<30` for normal declarations) to outrank an inline declaration before the inline-specificity tie-breaker was considered.
- **Fix:** assign inline candidates the same unlayered rank used by `cssCascadeCandidates`: `1<<30` for normal declarations and `-1` for important declarations. This keeps the shared cascade comparator consistent in both property resolution and the overflow-inheritance fast path.
- **Regression coverage:** the existing four-case matrix in `use_test.go`, `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG`, already covers stylesheet-vs-presentation and stylesheet-vs-inline precedence. No additional test file or duplicate test was added.
- **Still open in this report:** `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` reports geometry bounds `[14,12]-[34,22]` instead of `[10,10]-[50,30]`. The raster viewport sizing path and analytical `nodeGeometryBoundsForUseInstance` path still need a focused parity audit; no speculative bounds change is included in this increment.
- **Validation:** source change committed as `5f4a3ebabd9e18b1f7a60b39f8a65c1fced4047b`. This GitHub editing workflow cannot execute the Go test binary. Focused tests and the package suite remain pending user-side execution; no test pass or reduction in the 1667 reported failures is claimed. CI ignored.
- **Status:** inline cascade implementation committed; runtime verification pending. Nested-use viewport geometry remains open.


## DEV-739 — Referenced SVG overflow cascade and viewport-aware use bounds (2026-12-24)

- **Follow-up evidence:** the user reran the package suite after DEV-738 and both inline-overflow subtests still failed; the geometry-bounds mismatch also remained. DEV-738's rank normalization alone was therefore insufficient to close the regression.
- **Overflow change:** `nestedSVGOverflowDeclarationIsInherit` no longer reconstructs a second inline-vs-stylesheet candidate comparison. It now evaluates the canonical `cssCascadeCandidates` stream (which already includes inline declarations and their cascade-layer metadata) through `resolveCSSCascadeCandidates`. This removes the duplicated cascade implementation from the special `inherit` detection path.
- **Bounds change:** when the referenced root is an SVG viewport with computed overflow clipping and a viewBox, the use-instance bounds now include the transformed root viewBox rectangle in addition to descendant bounds. This preserves the explicit XML width/height viewport rectangle for the referenced instance, rather than reporting only the smaller nested child geometry. The viewport contribution is restricted to overflow-clipped referenced SVG roots.
- **Regression coverage:** retained the existing `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` and four-case `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG` matrix in `use_test.go`; no new test file.
- **Implementation commit:** `9bcf9a61caf10eb8fa92eb59c6054b1f56011210`.
- **Validation:** Go tests cannot be executed in this GitHub editing workflow. Focused test and full-suite results are pending user-side execution; no pass is claimed. CI ignored.
- **Status:** source changes committed; runtime verification pending.


## DEV-740 — Referenced SVG viewport bounds coordinate-space correction (2026-12-24)

- **Root-cause refinement:** the prior DEV-739 bounds addition used the referenced root's viewBox rectangle as though it were still in viewBox user coordinates. However, `nodeGeometryBoundsWithViewport` has already mapped descendant bounds through the root nested-viewport matrix before returning. The added rectangle therefore used a different coordinate space from `targetBounds`.
- **Correction:** compute the referenced instance's used viewport width/height and x/y origin against the containing viewport, construct the viewport rectangle in the mapped parent user coordinate space, and then apply the same instance transform used for descendant bounds. This keeps the viewport rectangle aligned with `targetBounds` and avoids adding raw viewBox coordinates after the viewBox mapping.
- **Existing regression:** `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` in `use_test.go`; no new test file.
- **Implementation commits:** `92d818e9c31226ecceb2035106726d06c42d4ebd` (initial coordinate-space correction), `a986e90af20fd95fb7941e6010e28a86b8f0a6d4` (short-declaration compile correction and explicit containing-viewport origin arguments).
- **Validation:** tests not executable in this GitHub editing workflow; focused user-side verification pending. CI ignored.
- **Status:** coordinate-space correction committed; test result pending. The two overflow-cascade pixel failures remain open and must not be marked fixed based only on source inspection.


## DEV-741 — Non-zero viewBox origins in nested viewport percentages (2026-12-24)

- **Failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` and `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` compare percentage x/y values with equivalent explicit user-space coordinates. The failing cases use containing viewBoxes with non-zero minima (for example `20 30 ...` and `100 200 ...`).
- **Root cause:** `nestedSVGViewportOriginWithParentOrigin` accepted the active user-space viewport origin but discarded it, returning only the percentage offset. This placed nested SVG viewports at e.g. 30/20 rather than 20+30/30+20, and broke nested use placement under composed affine transforms as well as sibling viewport restoration.
- **Fix:** add the active viewport origin to the resolved percentage offset. Both raster viewport mapping and analytical nested-viewport clipping already pass the active origin into this shared helper, so one correction aligns both paths.
- **Regression coverage:** keep the existing three-level use-chain tests grouped in `use_test.go`; no additional test file.
- **Implementation commit:** `92a276f952629fedd230c5c7799fffedcc04c57c`.
- **Validation:** Go tests not executable in this GitHub editing workflow; focused user-side verification pending. CI ignored.
- **Status:** code committed; runtime verification pending. `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` remains open and requires separate bounds-path diagnosis.


## DEV-742 — Nested viewport origin semantics and clipped Use bounds (2026-12-24)

- **Failure evidence:** `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` reported an expanded outer bound instead of the inner clipped viewport. `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice` reported a left bound of 10 instead of 20 for both meet and slice.
- **Root cause confirmed:** the DEV-741 origin adjustment added the active viewBox origin to absolute x/y lengths as well as percentages. Absolute coordinates already belong to the current user coordinate system; only percentage coordinate values need the active origin. In addition, referenced-root viewport expansion must not re-expand geometry when a descendant nested SVG establishes a tighter overflow clip.
- **Fix committed:** route nested viewport x/y through `svgViewportCoordinate`, which adds the active origin only when the coordinate contains a percentage. Guard the referenced-root viewport-bounds expansion with `!svgSubtreeHasClippedNestedViewport(instance)`.
- **Implementation commit:** `5859f7e2f186f862a3cfef6e93313c5867f94be1`.
- **Remaining issue:** the meet/slice bounds mismatch is not yet explained or fixed; the new commit addresses the coordinate-semantics and nested-clip defects, but that specific regression still needs focused diagnosis and user-side verification.
- **Validation:** no Go tests run in this GitHub editing workflow. CI ignored.
- **Status:** partial fix committed; meet/slice bounds remain open.


## DEV-743 — Transform nested viewport clips into viewBox user space (2026-12-24)

- **Failure evidence:** `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` reported bounds `[20,10]-[120,60]` instead of the nested physical viewport's clipped bounds `[25,15]-[75,45]`.
- **Root cause:** `nodeGeometryBoundsWithViewport` intersected descendant bounds (which are in the nested SVG's viewBox user space) with the physical x/y/width/height rectangle (which is in the containing user space). This only works when the viewport mapping is identity; non-zero viewBox origins and scaling put the two rectangles in different coordinate spaces.
- **Fix:** map all four corners of the physical viewport rectangle through the inverse of the complete nested viewport transform, form the local clip AABB, intersect child geometry in that coordinate space, and let the existing forward mapping transform the clipped bounds afterward. Singular/non-finite mapping fails closed with `ErrUnsupportedTransform`.
- **Regression coverage:** existing `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` in `use_test.go`; no new test file.
- **Implementation commit:** `76a9c4c1ed13f22f1e2513416b4f9c002e75a59d`.
- **Open failures:** the two three-level use-chain raster equivalence tests still fail after DEV-742. Their percentage origin propagation needs a separate render-path trace; do not mark them fixed based on analytical-bounds changes.
- **Validation:** Go tests not executed in the GitHub editing workflow. CI ignored.
- **Status:** clip coordinate-space fix committed; three-level render-origin issue remains open.


## DEV-744 — Diagnose non-zero-origin three-level use-chain raster mismatches (2026-12-24)

- **Failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` and `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` still report raster inequality after DEV-742. The current failure output does not identify whether the mismatch is confined to the nested viewport, the following sibling, or both.
- **Change:** added a shared diagnostic helper in the existing `use_test.go` module group. On failure it reports mismatch count, bounding extent, first differing pixel and RGBA values, and image bounds. Both existing tests now use it; no new test file.
- **Implementation commit:** `ee62be03771bb8a087700902dd6af39ef48d092e`.
- **Next step:** use the first-pixel/extent report to isolate the responsible viewport transition before changing production coordinate logic. Avoid speculative origin changes.
- **Validation:** Go tests not executed here. CI ignored.
- **Status:** diagnostic instrumentation committed; underlying raster mismatch remains open.


## DEV-745 — Restore nested viewport clip coordinate-space consistency (2026-12-24)

- **Failure evidence:** after DEV-743, `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` returned invalid bounds and `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds/zero-css` leaked beyond the use viewport.
- **Correction:** the geometry traversal maps child bounds through `nestedViewport` before applying `intersectFloatBounds`. Therefore the physical viewport clip must remain in the containing-user coordinate system. DEV-743's inverse mapping put the clip in viewBox coordinates and mixed spaces at the intersection; removed that inverse mapping and restored the parent-space clip rectangle.
- **Implementation commit:** `70c2b643a22c8f66d57fe9cc058122ad2466ab56`.
- **Still open:** `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice/slice` previously showed minX 20 vs explicit expansion minX 15. This needs separate path comparison; no speculative adjustment included.
- **Validation:** Go tests not executed here. CI ignored.
- **Status:** coordinate-space regression correction committed; all three user-reported cases await rerun.


## DEV-746 — Instrument referenced viewport bounds divergence (2026-12-24)

- **Scope:** investigate remaining `<use>` viewport geometry discrepancies without introducing speculative renderer changes.
- **CSS sizing diagnostic:** the zero-CSS case now reports the `<use>` XML width/height, resolved XML geometry values, CSS cascade width/height, and the referenced SVG's un-overridden viewport size when the assertion fails. This distinguishes CSS declarations that must not apply to `<use>` from XML viewport overrides.
- **meet/slice diagnostic:** the failing bounds comparison now reports the referenced SVG viewport matrix and the equivalent explicit nested SVG viewport matrix, plus the `<use>` and explicit SVG attributes. This isolates placement, sizing, and preserveAspectRatio mapping differences.
- **Commits:** `a7e18bd` (diagnostics), `4459326` (diagnostic target correction).
- **Validation:** tests not run here; diagnostics require the user's focused Go test run. CI ignored.
- **Status:** diagnostic instrumentation committed; root causes remain open pending values.


## DEV-747 — Align `<use>` analytical placement with active viewport origin (2026-12-24)

- **Implementation:** `nodeGeometryBoundsForUseInstance` now resolves `<use>` x/y with `svgViewportCoordinate`, matching the renderer's `svgUsePlacementWithViewportOrigin`. Percentage positions inside non-zero-origin viewBoxes therefore include the active viewport origin in geometry bounds too.
- **Commit:** `d6e8b232b645c98415817ef647b4b5436baddb0a`.
- **Diagnostics:** focused failure assertions now include the resolved XML/CSS sizing values, viewport parent/overflow state, and referenced-vs-expanded viewport matrices. Commit: `6c7bd4fc2b93085d3bb50090a541ee32c91002b8`.
- **Open failures:** zero-css viewport size leakage, nested non-zero-origin clip bounds returning invalid, and slice minX mismatch remain unverified/root causes not yet fully isolated. The placement change directly addresses percentage `<use>` x/y in non-zero-origin viewports, not the absolute-x slice fixture.
- **Validation:** Go tests not executed here; CI ignored.
- **Status:** implementation fix and diagnostics committed; focused rerun required.


## DEV-748 — Reconcile referenced-SVG use sizing and clipPath-cycle regressions (2026-12-24)

- **Branch/base:** `main`; source HEAD before this documentation checkpoint: `2f66c1205114734856bd94086904f9c916ba2507`.
- **Scope:** Continue the P1 document/reference and geometry/clipping workstreams. Keep all regressions in `use_test.go`.
- **Current focused cases:** `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds` (including `zero-css`), `TestUseCircularClipPathReferencesAreIgnored`, and adjacent `TestUseClipPathRejectsIndirectUseReferences`.
- **Source audit:** `svgGeometryCSSPropertyApplies` intentionally excludes `use` from CSS `width`/`height` applicability; `svgUseViewportDimensionAttribute` therefore reads the XML geometry attributes through `svgGeometryProperty`. The referenced SVG clone applies valid XML `use` viewport overrides before analytical bounds are calculated. The renderer and analytical-bounds paths share the nested viewport overflow policy. This confirms the intended contract, but does not identify the runtime divergence reported by the focused test.
- **Cycle audit:** Current main contains the DEV-736/DEV-737 clipPath repeated-edge handling and grouped regressions. An indirect `use` child in a clipPath is treated as an unavailable clip resource; repeated clipPath edges are ignored without discarding the current node's own silhouette.
- **Decision:** Do not add another speculative transform/clip patch. The current diagnostics in `use_test.go` must provide the exact resolved XML dimensions, CSS cascade values, referenced viewport size, and failing pixel/bounds before changing production semantics. This avoids reintroducing the coordinate-space regression already corrected by DEV-745.
- **Next implementation step:** Reproduce the two focused tests on the synchronized `main` checkout; fix the first demonstrated root cause in `engine.go`, retain the regression in `use_test.go`, then run the adjacent use/clipPath group. If the diagnostics show a stale checkout, synchronize to the current `main` HEAD before editing.
- **Status:** Source audit complete; root cause for the current `zero-css` report not yet isolated; no new production change and no test pass claimed. Local execution is not available in this GitHub editing workflow. CI ignored.
- **Progress:** source-contract audit 100%; runtime reproduction 0%; root-cause isolation 0%; implementation 0%; focused Go validation 0%.


## DEV-749 — Restrict CSS viewport sizing to the outermost SVG (2026-12-24)

- **Normative basis:** SVG 2 §7.8 specifies that CSS width/height size rect, image, foreignObject, and the outermost svg element. Nested svg, use, and symbol retain XML width/height attributes but do not accept same-named CSS sizing properties.
- **Root cause:** `svgGeometryCSSPropertyApplies` treated every `svg` element as accepting CSS width/height. This widened CSS applicability beyond the SVG 2 sizing-property rule and allowed nested viewport dimensions to be changed by stylesheets.
- **Implementation:** added `svgElementHasSVGViewportAncestor`, considering ancestor `svg` and `symbol` viewport elements; CSS width/height now apply to an `svg` only when it has no SVG viewport ancestor. XML geometry attribute resolution remains unchanged.
- **Regression coverage:** added `TestNestedSVGViewportIgnoresCSSWidthAndHeight` to the existing `use_test.go` module group. It compares a nested viewport with stylesheet width/height declarations against the same XML-only viewport and checks the right viewport edge.
- **Commits:** implementation `e1a2667feb808e37acf2eb89cb6906010a910ad4`; regression `715f08fbdf5791e2a5a25dccfee6032221985675`.
- **Validation:** Go tests not executed in the GitHub editing workflow; no pass claimed. CI ignored. Focused command for local verification: `go test -run '^TestNestedSVGViewportIgnoresCSSWidthAndHeight$' -count=1 -timeout=60s -v .`, followed by the nested viewport and use geometry test group.
- **Status:** implementation and regression test committed; local runtime validation pending.
- **Progress:** normative audit 100%; implementation 100%; regression authored 100%; focused Go validation 0%; broader compatibility validation 0%.


## DEV-750 — Isolate Gradient template style scopes and symbol viewport sizing (2026-12-24)

- **Reported regressions:** `TestNestedUseInstancesRecomputeGradientStopsAtNearestHost` painted the outer Use host's red instead of the nearer nested host's blue; `TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition` resolved an external definition's `var()` from the Use host instead of its local fallback; `TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions` showed stylesheet width/height affecting a symbol's XML viewport dimensions.
- **Gradient root cause:** `svgStyleForUseInstanceNode` deliberately retained an external resource's original DOM-inherited style, but then copied the consuming Use instance's custom-property fallback scopes onto that external resource. That allowed external Gradient definitions to read variables from unrelated Use hosts. It also meant the template's precomputed stop values could be evaluated in the wrong host context before a derived Gradient rebound its inherited stops.
- **Gradient correction:** external resources now retain their original DOM-inherited style without importing the consuming instance's custom-property fallback scopes. Inherited template stops continue to be rebound through the derived Gradient's `{host,targetRoot}` scope, so the nearest derived Gradient host can supply its own inherited style and variables.
- **Symbol sizing correction:** a symbol promoted to an SVG viewport by `<use>` is explicitly kept outside CSS width/height applicability. Its source symbol's XML dimensions remain the sizing attributes, while the referencing `<use>` dimensions still override them when present.
- **Files changed:** `gradient.go` and `engine.go`; regressions remain grouped in existing `use_test.go` (no new test file).
- **Commits:** symbol viewport sizing `c4f051cc885e55ccf5526af12923ed027c7e65e9`; external Gradient style isolation `d036f3b9f9829dc77637afbceaa06193954ea686`.
- **Validation:** Go tests have not been executed in this editing environment. The three reported cases must be rerun on the updated `main` before marking fixed; no pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** code corrections committed; runtime verification pending.
- **Progress:** source triage 100%; external-resource scope correction 100%; symbol sizing guard 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-751 — Correct nested Use host scope boundaries (2026-12-24)

- **Observed failures:** nested instance Gradient stops select the outer Use host's red custom property instead of the nearer nested host's blue; external Gradient variable fallback is contaminated by the same instance-scope path; symbol viewport CSS sizing regression remains under investigation.
- **Root cause identified:** Use instances are shallow clones. Their child nodes retain parent pointers into the original referenced subtree. The nested-Use custom-property scope incorrectly used the enclosing clone (`instanceRoot`) as `hostBoundary`. Since the nested host and its declarations are not descendants of that detached clone, the boundary check rejected the nested host's own declarations and allowed the outer scope to win.
- **Correction:** use the enclosing scope's original `targetRoot` as the reachable ancestor boundary. This lets the nested host and its original-subtree ancestors participate, while stopping lookup at the referenced source root and preventing leakage into document-level `defs` ancestors.
- **Symbol viewport path:** verified both symbol-to-SVG clone construction paths now carry `useInstanceStyleRoot`; the analytical bounds path and raster path therefore apply the same CSS geometry-property exclusion to promoted symbol viewports.
- **Files changed:** `engine.go`. Existing three reported regression tests remain in `use_test.go`.
- **Commit:** `abcc11115dc48d6832ddd2e92c80dc29304b7cce`.
- **Validation:** tests not executed by the remote editing workflow; the reported three tests must be rerun. No pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** nested scope-boundary correction committed; external Gradient fallback and symbol viewport runtime outcomes remain unverified pending the focused run.
- **Progress:** root-cause isolation for nested-host scope 100%; code correction 100%; external Gradient validation 0%; symbol sizing validation 0%; focused Go validation 0%.


## DEV-752 — Enforce XML-only dimensions for symbol instance viewports (2026-12-24)

- **Follow-up hardening:** although both symbol promotion paths carry the `useInstanceStyleRoot` marker and the generic CSS geometry applicability table rejects CSS sizing on that instance, viewport dimension resolution is now independently guarded as well.
- **Implementation:** `nestedSVGViewportProperty` returns only the promoted symbol instance's XML `width`/`height` attributes (or values explicitly copied from the referencing `<use>`) and validates them as presentation-attribute lengths. Stylesheet declarations matching the source symbol's ID/class cannot resize the instance viewport through this resolver.
- **Commit:** `4b3e7b29f4905e204b6319a87039dffa82974ff0`.
- **Validation:** focused Go tests remain unexecuted here. This is a defense-in-depth correction, not a claimed test pass.
- **Status:** viewport resolver guard committed; runtime confirmation pending.


## DEV-753 — Stop Use-host custom-property lookup at external resource boundaries (2026-12-24)

- **Observed regression:** `TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition` still produced the consuming Use host's red value instead of the external Gradient stop's `var()` fallback (lime).
- **Root cause:** `resolveCSSCustomPropertiesWithFallbacks` correctly detected that a node outside the active referenced subtree had no local instance boundary, but then unconditionally searched every inherited Use-host scope. This contradicted the resource's original DOM style environment and allowed the referencing element's custom properties to leak into an external paint server.
- **Correction:** compute whether the value's node belongs to the active instance subtree. Only nodes within that subtree may search inherited Use-host scopes. Nodes outside it continue to resolve against their own DOM ancestors and their own `var()` fallback, without consulting the consuming Use host. Template-stop rebinding remains supported because its explicit `{host,targetRoot}` scope makes the template stop part of the active template boundary.
- **Files changed:** `gradient.go`; existing regression remains grouped in `use_test.go`.
- **Commit:** `f0bcd22b970dedf9310dc519940b4e7cc40b1e3f`.
- **Validation:** no Go execution in the remote editing workflow; this is a source-level correction only. CI ignored and no pass claimed.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** external-resource scope isolation committed; runtime validation pending.
- **Progress:** root-cause isolation 100%; implementation 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-754 — Verify nested Use variable fallback ordering (2026-12-24)

- **Coverage added:** extended the existing nested-Use Gradient regression in `use_test.go` with a second rendering case. The nearer nested `<use>` intentionally omits the custom property; the enclosing `<use>` defines it as red, while the inner host has an unrelated blue `currentColor`. The expected pixel is enclosing-host red.
- **Purpose:** complement the nearest-host-wins case (inner blue) with the next-nearest-scope fallback case (outer red), ensuring the nested boundary change does not merely suppress the outer scope.
- **Maintenance:** removed contradictory comments that described shallow-cloned instance roots as ancestors of original descendant nodes; documented the actual parent-pointer and boundary relationship in `engine.go`. Clarified external Gradient style isolation in `gradient.go`.
- **Files changed:** `use_test.go`, `engine.go`, `gradient.go`.
- **Commits:** `edf63f4adaedadb3fbd26b074e31d84d54bf88ff`, `0b39f7f093ddba5f16950c02f673bbb23acc56c4`, `ebfaab0b040b4493bf08366770982b7578945a52`.
- **Validation:** source edits committed; Go tests have not been executed in this remote editing workflow. CI ignored; no test pass claimed.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** additional fallback-order regression coverage committed; runtime validation pending.
- **Progress:** nested scope code review 100%; outer-fallback test authored 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-755 — Correct symbol instance bounds, context-paint viewport frame, and cyclic var() fallback (2026-12-24)

- **Reported regressions:** symbol bounds incorrectly expanded to the complete `<use>` viewport; a Pattern supplied as `context-fill` in a non-uniformly scaled symbol was sampled in the wrong coordinate frame; a cyclic custom property failed to use the consuming `var()` fallback.
- **Symbol bounds correction:** the optional viewport-rectangle contribution in `nodeGeometryBoundsForUseInstance` is retained for directly referenced SVG viewport elements, but excluded for promoted Symbol instances. A symbol's `<use>` bounding box describes its painted descendant geometry; the viewport clips that geometry but does not independently enlarge its geometric bounds.
- **Context paint correction:** compose the promoted symbol/referenced-SVG viewBox viewport mapping into `contextFrameTransform`, in the same order as the instance geometry mapping. The computed context bounds and the paint server now share the symbol user-space-to-parent-space transform. The separate `contextUserTransform` remains the use-host user coordinate frame.
- **Custom property correction:** when a winning custom property's own `var()` expansion is cyclic/invalid, the referenced custom property is guaranteed-invalid at computed-value time. The consuming `var()` now uses its explicit fallback rather than returning invalid immediately.
- **Files changed:** `engine.go`, `gradient.go`. Existing focused tests already cover the three reported cases; no new test file was created.
- **Validation:** source-level corrections committed; no Go execution in the remote editing workflow. No pass is claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback)$' -count=1 -timeout=60s -v .`
- **Status:** three source corrections committed; focused runtime validation pending.
- **Progress:** symbol bounds fix 100%; context paint frame correction 100%; cyclic fallback correction 100%; focused Go validation 0%; broad suite validation 0%.

## DEV-756 — Separate Symbol user-space bounds from instance viewport; restore context-paint frame; detect custom-property cycles (2026-12-24)

- **Symbol geometry:** measure the referenced `<symbol>` subtree in its own viewBox user coordinate system, then apply the instance's preserveAspectRatio viewport mapping exactly once before `<use>` placement. This avoids treating the promoted SVG viewport rectangle as painted geometry and avoids measuring an already-mapped subtree as if it were source user space.
- **Context paint:** removed the previous DEV-755 viewport transform from `contextFrameTransform`. A context-fill supplied on `<use>` is anchored in the `<use>` host's user coordinate system; adding the referenced symbol's viewBox mapping incorrectly rescales/repositions a userSpaceOnUse Pattern. The target geometry and paint server coordinate frames remain separate.
- **Custom property cycles:** added an explicit per-resolution stack keyed by declaration node and custom-property name. A repeated key is a CSS custom-property cycle and becomes guaranteed-invalid immediately, allowing the consuming `var()` fallback to run. The stack is scoped to one property substitution and unwound on return.
- **Files changed:** `engine.go`, `gradient.go`; tests remain grouped in `use_test.go`.
- **Validation:** source corrections committed; Go tests have not been executed in the remote editing workflow. No test pass claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback)$' -count=1 -timeout=60s -v .`
- **Status:** targeted source paths corrected; runtime validation pending.
- **Progress:** symbol source-space measurement 100%; context paint frame correction 100%; cycle detection 100%; focused validation 0%; broad suite validation 0%.

## DEV-757 — Reuse declaration-graph cycle analysis during scoped var() substitution (2026-12-24)

- **CSS variable resolution:** `resolveCSSCustomPropertiesWithFallbackStack` now consults the existing `cssCustomPropertyHasDependencyCycle` analysis against the winning declaration before expanding a custom property. This makes scoped `var()` substitution share the renderer's declaration-graph cycle semantics instead of relying only on the local expansion stack. A cyclic winning value becomes invalid at computed-value time and the consuming `var()` fallback is eligible.
- **Defensive guard:** retain the per-resolution declaration/name stack for recursive substitution and depth protection.
- **Files changed:** `gradient.go`; existing nested Use coverage remains in `use_test.go`.
- **Validation:** not run in the remote GitHub editing environment. No Go test pass claimed; CI results remain ignored.
- **Focused verification:** `go test -run '^(TestNestedUseCustomPropertyScopeAndVarFallback|TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade)$' -count=1 -timeout=60s -v .`
- **Status:** declaration-graph integration committed; runtime verification pending.
- **Progress:** resolver integration 100%; focused validation 0%; broad suite validation 0%.

## DEV-758 — Map context-paint user-space sampling through referenced viewports (2026-12-24)

- **Context Paint Pattern sampling:** preserve the `<use>` host transform, then compose the referenced `<symbol>` / nested `<svg>` viewport and viewBox mapping into `contextUserTransform`. Contextual `userSpaceOnUse` Gradients and Patterns use this matrix as their sampling CTM; without it, a Pattern declared on `<use>` is sampled in the outer viewport's units instead of the referenced instance's viewBox user units.
- **Coordinate-frame separation:** keep `contextFrameTransform` for the full referenced geometry/object-bounding-box frame, while `contextUserTransform` receives host placement plus the referenced viewport mapping. Pattern-tile raster CTM remains separate.
- **Files changed:** `engine.go`; tests remain grouped in `use_test.go`.
- **Validation:** not run in the remote GitHub editing workflow. This is a source-level correction only; no test pass claimed and CI is ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback|TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade)$' -count=1 -timeout=60s -v .`
- **Status:** viewport sampling mapping committed; runtime verification pending.
- **Progress:** viewport CTM propagation 100%; focused validation 0%; broad suite validation 0%.

## DEV-759 — Align nested SVG and Symbol viewport transform order (2026-12-24)

- **Nested SVG raster CTM:** compose the element transform outside viewport placement/viewBox mapping (`parent × elementTransform × viewportTransform`). The previous order disagreed with analytical bounds traversal and diverged for rotation/skew combined with non-uniform viewBox scaling.
- **Symbol `<use>` geometry:** compose use placement, referenced root transform, then Symbol viewport mapping, matching raster traversal.
- **Context paint frames:** include the referenced root transform and viewport mapping in captured frame/user-space CTMs so Context Paint sampling follows the rendered instance.
- **Files changed:** `engine.go`; regression cases remain grouped in `use_test.go`.
- **Validation:** not run in remote editing workflow; no Go test pass claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects|TestNonCommutingAffineUseMatchesDirectNestedSVGEffects|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale)$' -count=1 -timeout=60s -v .`
- **Status:** transform-order correction committed; runtime verification pending.
- **Progress:** transform-order alignment 100%; focused validation 0%; broad suite validation 0%.## DEV-760 — Isolate nested `<use>` Symbol viewport sizing (2026-12-24)

- **Reported case:** `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`. An outer `<use>` references an inner `<use>`; the inner `<use>` references a Symbol with its own `3×2` instance viewport. The outer host's `8×6` dimensions must not resize the inner Symbol viewport because the outer reference target is a `<use>`, not a `symbol` or `svg` viewport root.
- **Source audit:** the raster path applies `use` width/height overrides only when the direct target is `symbol` or `svg`; the recursive inner `<use>` then resolves its own dimensions. The analytical path separately recurses through `nodeGeometryBoundsForUseInstance`. No production transform or viewport change is justified until these paths are compared using fresh diagnostics.
- **Regression improvement:** extended the existing test in `use_test.go` to assert analytical bounds `[6,3]-[9,5]` independently of raster pixels and to include actual NRGBA values for failed inside/outside samples. No new test file.
- **Commit:** `790d90db69bcbdf86a1752884e3fb72420fb305d`.
- **Validation:** Go tests not executed in the remote GitHub editing workflow; no pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions$' -count=1 -timeout=60s -v .`, followed by `go test -run '^(TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions|TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport|TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder|TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects)$' -count=1 -timeout=60s -v .`.
- **Status:** diagnostic and analytical regression authored; production root cause remains open pending fresh focused output.
- **Progress:** source audit 100%; bounds regression 100%; pixel diagnostics 100%; production correction 0%; focused Go validation 0%; adjacent Use validation 0%.## DEV-761 — Nested `<use>` raster-footprint diagnostics (2026-12-24)

- **Input evidence:** user reported 1,684 failing tests in the broad run; the three retained failures are `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`, `TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport`, and `TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder`.
- **Version check:** the reported failure strings do not include the NRGBA details already present in the previous `use_test.go` revision. Treat that run as a pre-diagnostic checkout/result; do not infer exact painted coordinates from it.
- **Change:** existing tests now scan the rendered image and log the full bounding rectangle of lime/blue/red painted pixels. No new test files; no production code changed pending this evidence.
- **Commit:** `97b61538737e5e25d0e5c31ab675454a01df57a3`.
- **Validation:** not run in this remote editing workflow; CI ignored. The 1,684 broad-suite failures remain user-reported, not independently reproduced.
- **Next acceptance:** run the three focused tests against the latest `main` HEAD and include `-v` so the painted bounds are visible. Then compare those footprints with the analytical bounds and only patch the diverging stage (viewport sizing, matrix composition, or referenced-node context).
- **Status:** diagnostic instrumentation committed; root cause and production correction open.
- **Progress:** failure classification 100%; source-version discrepancy identified 100%; raster-footprint diagnostics 100%; root-cause isolation 0%; production correction 0%; focused verification 0%.

## DEV-762 — Correct nested-use lime assertion and expose pixel values (2026-12-24)

- **Evidence:** latest user output reports the expected lime pixel `[6,3]` as `color.NRGBA{R:0,G:255,B:0,A:255}`. The test predicate incorrectly required both `G > 220` and `R > 220`, which rejects actual lime green. This is a test-oracle defect, not a renderer failure for that pixel.
- **Change:** corrected the lime predicate to require `R < 40`, and added NRGBA values to the remaining percentage/transform assertion failures. Kept all tests in `use_test.go`.
- **Commit:** `5f1a41ce752bc6edf33601b1c951336ae88383b3`.
- **Validation:** not run here; no claim of test success. CI ignored.
- **Next:** run the three focused tests on latest `main`. The lime case should now progress to its outside-viewport assertions; blue and red output will reveal actual pixel values. Only then decide whether a production rendering fix is required.
- **Status:** lime oracle corrected 100%; percentage and transform diagnosis pending; production code correction pending.
- **Progress:** user evidence analyzed 100%; lime predicate correction 100%; remaining raster root cause 0%; focused verification 0%.

## DEV-763 — Nested-use analytical bounds oracles (2026-12-24)

- Added independent analytical geometry expectations to the existing percentage-sized and transformed nested-use tests.
- Expected percentage case bounds: [6,3.6]-[14,8.4]. Expected transformed case bounds: [7,3]-[9,5].
- Purpose: distinguish errors in geometry/transform composition from errors introduced later by viewport clipping or rasterization. The outer use references an inner use, so its width/height do not override the inner Symbol viewport.
- Commit: 8838d5340d600202986abf8d42a4e43669772009.
- Validation: not run in this remote editing workflow; no test pass claimed. CI ignored.
- Next acceptance: run the three nested-use tests with -v on current main; compare analytical bounds and logged raster footprints before modifying production code.
- Status: analytical assertions authored; focused validation pending.
- Progress: percentage geometry oracle 100%; transform geometry oracle 100%; production correction 0%; focused validation 0%.


## DEV-764 — Nested-use pixel sampling and transform diagnostics (2026-12-24)

- Percentage viewport test: updated pixel-center samples to match continuous bounds [6,3.6]-[14,8.4] and observed raster footprint (6,4)-(14,8). y=3 is outside and y=7 is inside; this was a test-oracle error, not a renderer defect.
- Lime scan now reads RGBAAt directly because the supplied output combined a false scan result with opaque lime at the same sample coordinates, which cannot occur with the current predicate. This also checks whether the reported run used the latest source.
- Transform test now logs the outer and inner use transform matrices. Raster footprint (6,3)-(8,5) differs from analytical bounds [7,3]-[9,5]; root cause remains open pending the new matrix trace.
- Commit: 3970362aa696147c69b459bf0e9a5a7aa76da137.
- Validation: not run remotely; no pass claimed. CI ignored.
- Next acceptance: run the three focused tests and inspect transform matrices; then fix the exact matrix composition path if the mismatch reproduces.
- Progress: percentage pixel oracle corrected 100%; lime scan made deterministic 100%; transform diagnosis instrumentation 100%; production correction 0%; focused validation pending.


## DEV-765 — Nested-use affine fixture corrections (2026-12-24)

The latest user run exposed edge-sampling errors in the new regression fixtures rather than enough evidence for a production renderer patch:

- For `translate(1 0)` on the outer use, `translate(8 2)` placement, and inner `rotate(90)`, the resulting symbol footprint is [6,8]×[3,5]. Updated expected geometry and sample points accordingly.
- Rotate/skew percentage fixture samples moved away from fractional antialiased edges; edge alpha values such as 0x50/0x63 are not evidence of incorrect fill opacity or leakage.
- Nested percentage symbol viewport is 8×4.8. y=7 is inside and y=8 touches the antialiased lower edge; outside sampling now uses y=9.
- No production code changed. Commits: 86b0875f7cac23f89a67c4bea8ea518d25cc2506; b32fc3677162e3742a07b5a1764ddf4cf96c927d.
- Validation pending on user's local Go toolchain; no pass claimed. CI ignored.


## DEV-766 — Resolve percentage geometry without adding viewBox origin (2026-12-24)

- **Failure:** `TestUsePercentagePositionComposesWithNestedSVGTransform` paints no red pixels at the expected nested-viewport coordinates.
- **Root cause:** `svgViewportCoordinate` converted percentages against the active viewport and then added the active viewBox minX/minY. The viewBox origin is already represented by the viewport mapping matrix; adding it to geometry coordinates double-counts the translation.
- **Change:** Removed the origin addition from the shared percentage-coordinate resolver. This applies consistently to geometry properties routed through the helper, including `<use>` x/y and shape/image coordinates.
- **Commit:** `ad7db1d0ea1c92a52b87a24c396860c30cfc22cf`.
- **Validation:** No Go tests executed in the remote GitHub editing workflow; no pass claimed; CI ignored.
- **Next acceptance:** focused nested-SVG percentage-use test, then non-zero-viewBox percentage geometry and Use/viewport regression groups.
- **Status:** production fix committed; local focused verification pending.

 -count=1 -timeout=60s -v .`; then continue auditing percentage coordinates across geometry nodes and image/marker contexts.
- **Progress:** regression authored 100%; source audit 100%; local execution 0%; conformance acceptance 0%.

## DEV-722 — Reconcile post-close curve point-budget regression (2026-12-24)

- **Reported symptom:** The focused TestParsePathImplicitCurveStartCountsTowardPointBudget run returned "path data must begin with moveto command" instead of ErrDocumentTooComplex.
- **Exact-main source audit:** path_parser_test.go on current main constructs every case with the explicit prefix M0 0 Z; path.go sets hasMoveTo = true when parsing M, and intentionally keeps that document-level state across Z. The post-close C/S/Q/T branches each create and charge the implicit restored start point before flattening the curve. The test remains grouped in the existing path_parser_test.go.
- **Triage decision:** No speculative production-code change was made because the current source state already contains the required initial-moveto and post-close accounting paths. The reported error is inconsistent with the fetched exact-main source and must be reproduced against the current branch head before changing parser semantics.
- **Required verification:** Sync the local checkout to current main, then run go test -run '^TestParsePathImplicitCurveStartCountsTowardPointBudget$' -count=1 -timeout=60s -v . If it still fails, retain the complete failing subtest name and exact checked-out HEAD SHA; inspect tokenizer output and the first command token before modifying the guard.
- **Status:** Source audit complete; regression reproduction unresolved; no test pass claimed. CI ignored.
- **Progress:** source audit 100%; exact-head reproduction 0%; production correction 0%; local Go execution 0%.

## DEV-721 — Overflow-safe path marker tangents (2026-12-24)

- **Goal:** Keep marker-start/mid/end tangent vectors finite when path endpoints are finite but their direct float64 difference overflows.
- **Root cause:** Line, horizontal/vertical, curve-control, closepath and zero-radius-arc tangent calculations directly subtracted endpoint coordinates. Finite endpoints such as -1e308 and +1e308 can produce an infinite difference.
- **Change:** Added pathDirection. It preserves direct differences when representable and falls back to a coordinate-normalized direction only when subtraction overflows. Applied it to L/H/V, C/S/Q/T, closepath and zero-radius A tangent calculations. Path geometry coordinates are unchanged.
- **Regression:** Added TestPathMarkerTangentsRemainFiniteForExtremeFiniteCoordinates to the existing path_parser_test.go; it covers L/H/V/C/S/Q/T, closepath and zero-radius A. No new test file.
- **Commits:** 464a47e09e9e90049948892b2ac334feae01f8ea (implementation), 649cc4900e407f342b043a12df281d0ada690bc1 (initial test), cbd59b1f1e1ead93117ce02f039cef61d8990cca (cleanup), 475db96a74b3423940eed1ddeff1fabc64885717 (closepath regression).
- **Status:** Code and regression test committed to main; local Go execution pending. No pass is claimed. CI ignored.
- **Progress:** root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-724 — CSS Form Feed whitespace in selector tokenization (2026-12-24)

- **Gap:** CSS Syntax whitespace consists of SPACE, TAB, LF, CR, and FORM FEED. `cssTrimWhitespace` already recognized all five, but `cssWhitespaceFields` omitted FORM FEED.
- **Impact:** Class-token matching, `[attr~=value]`, attribute-selector flags, and `:nth-child(... of ...)` clause splitting could treat form feed as part of a token instead of a separator.
- **Fix:** `cssWhitespaceFields` now splits on `\f`. XML whitespace handling remains unchanged because FORM FEED is not an XML 1.0 whitespace character.
- **Tests:** Extended `TestCSSNthOfClauseWhitespace` and `TestCSSAttributeSelectorFlagParsing`; added `TestCSSWhitespaceFieldsIncludeFormFeed` in existing `color_test.go`, including class-token and `~=` matching. No new test file.
- **Commits:** implementation `56ccf2bda0f4ceb244aef5faf23c8842be76d384`; tests `75d9dd77f2ae7e05053202b68cd9a8bedcf965ce`.
- **Status:** Source and regression tests committed to main. Go tests not executed in the GitHub connector environment; no pass claimed. CI ignored.
- **Acceptance:** `go test -run '^(TestCSSNthOfClauseWhitespace|TestCSSWhitespaceFieldsIncludeFormFeed|TestCSSAttributeSelectorFlagParsing)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-724 — Preserve source compatibility for internal Background filter helpers (2026-12-24)

- **Follow-up to DEV-723:** The user reran a build that still contains pre-update direct test calls (three-argument BackgroundAlpha helper and compositor without the final flag), despite current main background_test.go already containing the corrected calls in commit c20f54291ce8171b8089e6a0b1868b1336f4f3a2.
- **Compatibility hardening:** Changed makeBackgroundAlphaRasterSurface to accept zero or one optional *backgroundContext. Omitted context preserves the old unrestricted sampling behavior; production BackgroundAlpha invocation continues to pass its frame explicitly. More than one context returns a clear error.
- **Compositor compatibility:** Changed compositeSVGFilterRasterSurface's final replaceBackdrop flag to an optional variadic bool. Omitted flag preserves the historical false behavior; current production callers can still pass true/false explicitly. More than one flag returns an error.
- **Scope:** Only internal helper signatures changed; raster semantics for current production callers remain unchanged. No tests or production behavior weakened.
- **Validation:** Static source audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Sync main and rerun the full build. If the same errors persist, confirm the checked-out HEAD and whether background_test.go is locally modified; the current helper signatures now accept both call forms.

## DEV-725 — Restore compatibility for nested SVG and filter device helpers (2026-12-24)

- **Reported blocker:** Full-package compilation reported stale calls to foreignNestedSVGFixedViewport, compositeSVGFilterDeviceSurface, and an invalid image.RGBA.NRGBAAt test accessor.
- **Nested SVG viewport:** Added a typed optional foreignNestedSVGViewportContext. The renderer supplies its containing-block dimensions and font metrics explicitly; legacy direct calls remain compilable. Without a context, percentage dimensions remain explicitly unsupported, and oversized numeric dimensions return ErrUnsupportedElement as required by existing regression tests.
- **Filter compositor:** Made replaceBackdrop an optional variadic bool, defaulting to false, preserving historical five-argument direct calls while retaining explicit production behavior.
- **Filter test accessor:** Replaced the nonexistent image.RGBA.NRGBAAt call with color.NRGBAModel.Convert(img.At(...)), preserving the test's intent to inspect straight-alpha channels.
- **Test organization:** Kept changes in existing engine_viewport_test.go/filter_test.go; no new test files.
- **Validation:** Static source edits and signature audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Run go test ./... -json -timeout=300s against latest main. Resolve any newly exposed build diagnostics, then resume focused filter and foreignObject nested-SVG conformance cases.

## DEV-726 — Repeated build log is from a pre-compatibility checkout (2026-12-24)

- **User rerun:** The reported diagnostics exactly repeat the pre-DEV-725 signatures: foreignNestedSVGFixedViewport requires four fixed arguments; compositeSVGFilterDeviceSurface requires a fixed final bool; filter_test.go calls image.RGBA.NRGBAAt.
- **Remote main audit:** Current main contains the variadic foreignNestedSVGFixedViewport(node, ...foreignNestedSVGViewportContext), variadic compositeSVGFilterDeviceSurface(..., ...bool), and the filter test no longer calls NRGBAAt. Existing old-arity direct calls in engine_viewport_test.go and filter_test.go are intentionally valid against these updated signatures.
- **Latest main commit:** 17d80e2c157d29afe5af4ca4256ba75d928726f5.
- **Conclusion:** This exact diagnostic set cannot be produced by compiling the current remote main source files together. It indicates the tested worktree/module cache/alternate checkout has not incorporated the latest source, or the command is being run from another checkout. No additional source edits are justified until the tested HEAD is identified.
- **Next diagnostic:** Run git remote -v; git status --short --branch; git fetch origin; git rev-parse HEAD; git rev-parse origin/main; git log -1 --oneline; then inspect the actual signatures in engine.go and filter.go. If origin/main is the intended branch and the worktree is clean, git pull --ff-only origin main, then rerun go test ./... -json -timeout=300s.
- **Validation:** Remote source and commit history audited; no local Go execution available. No test pass claimed. CI ignored.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.
 -count=1 -timeout=60s -v .`, followed by the CSS selector regression group.
- **Progress:** Root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.

## DEV-727 — Preserve the legacy SVG image drawing helper (2026-12-24)

- **Reported build failure:** Existing image_element_test.go calls use the historical five-argument drawSVGImage(dst, node, transform, opacity, budget), while the helper had been expanded to require clip, font metrics, and custom-property scope arguments.
- **Change:** Restored drawSVGImage with its original five-argument internal signature as a compatibility wrapper. It delegates to drawSVGImageWithContext using the prior neutral defaults (empty clip, 16px font/root font, nil custom-property fallback). Production rendering now calls drawSVGImageWithContext and continues to pass the full inherited context; no production context is discarded.
- **Test organization:** Kept existing image element tests in image_element_test.go; no new test file.
- **Validation:** Source changes committed to main. Go tests were not run in this environment; no passing result claimed. CI results remain out of scope.

## DEV-728 — Marker helper API compatibility and transformed Mask bounds (2026-12-24)

- **Reported build failures:** Legacy marker tests call computedMarkerReferenceCoordinate without rootFontSize, renderMarkers without the newly introduced objectBounds argument, and markerUserSpaceMaskRegionBounds with a transform.
- **Changes:** Made rootFontSize optional with a 16px default; restored the prior renderMarkers signature as a wrapper that derives object bounds from marker paths and delegates to renderMarkersWithBounds; production engine calls the explicit-bounds implementation. Restored optional transform handling for markerUserSpaceMaskRegionBounds and apply the affine transform to the region AABB when supplied. The production path can continue requesting local coordinates without a transform.
- **Tests:** Existing marker tests remain in marker_test.go; no additional test files.
- **Validation:** Source commits completed. No Go test execution available here; test pass not claimed. CI ignored.

## DEV-729 — Enforce CSS angle dimension token boundaries (2026-12-24)

- **Gap:** `parseMarkerAngle` trimmed whitespace between a numeric value and its `deg`, `grad`, `rad`, or `turn` suffix. CSS angle dimensions are single dimension tokens, so forms such as `90 deg` are invalid rather than equivalent to `90deg`.
- **Change:** Preserve the numeric component exactly after removing the recognized unit suffix; `strconv.ParseFloat` now rejects intervening whitespace instead of silently accepting it.
- **Regression:** Extended the existing invalid-angle table in `marker_test.go` with spaced `deg`, `rad`, `turn`, and `grad` values. No new test file.
- **Validation:** Source and regression commits are on `main`. Tests were not executed in this environment; no pass or coverage increase is claimed. CI ignored.
 -count=1 -timeout=60s -v .`; then `go test ./... -json -timeout=300s`.
- **Progress:** contract audit 100%; regression correction 100%; local verification 0%; SVG conformance acceptance unchanged. CI ignored.


| Priority | Workstream | Status | Progress | Next focus |
|---|---|---|---:|---|
| P0 | CSS selector parsing, nesting bounds, specificity | In progress | 75% | Continue selector-list, pseudo-class and namespace boundary audit |
| P0 | SVG path parsing, command semantics and complexity budgets | In progress | 88% | Reconcile post-close implicit-subpath budget regression on exact main HEAD; then continue numeric grammar and marker tangent boundaries |
| P0 | CSS selector lists, pseudo-classes and namespaces | In progress | 60% | Continue functional selector-list and namespace resolution |
| P0 | CSS declaration parsing and cascade | In progress | 69% | Verify normal/important, shorthand/longhand and rollback boundaries |
| P1 | SVG document structure, namespaces and references | In progress | 62% | Continue use/nested viewport/reference boundary coverage |
| P1 | SVG geometry, transforms, clipping and markers | In progress | 62% | Verify matrix, viewport clip, marker and stroke bounds |
| P1 | SVG painting, opacity, filters and compositing | In progress | 56% | Continue filter graph, backdrop inputs and temporary-surface limits |
| P1 | SVG gradients, patterns, colors and paint servers | In progress | 68% | Continue coordinate systems, interpolation and contextual cache isolation |
| P2 | SVG text, fonts and foreignObject | In progress | 47% | Continue layout, font metrics, bidi/whitespace and XHTML integration |
| P2 | SVG animation, interaction and extensions | Not started | 0% | Define static-renderer scope and explicit unsupported behavior |
| P2 | Protocol coverage matrix and final acceptance | Not started | 0% | Reconcile clause ledger and establish evidence-based acceptance |

Progress values are workstream estimates, not percentages of the SVG specification.

## DEV-722 — Reconcile post-close curve point-budget regression (2026-12-24)

- **Reported symptom:** The focused TestParsePathImplicitCurveStartCountsTowardPointBudget run returned "path data must begin with moveto command" instead of ErrDocumentTooComplex.
- **Exact-main source audit:** path_parser_test.go on current main constructs every case with the explicit prefix M0 0 Z; path.go sets hasMoveTo = true when parsing M, and intentionally keeps that document-level state across Z. The post-close C/S/Q/T branches each create and charge the implicit restored start point before flattening the curve. The test remains grouped in the existing path_parser_test.go.
- **Triage decision:** No speculative production-code change was made because the current source state already contains the required initial-moveto and post-close accounting paths. The reported error is inconsistent with the fetched exact-main source and must be reproduced against the current branch head before changing parser semantics.
- **Required verification:** Sync the local checkout to current main, then run go test -run '^TestParsePathImplicitCurveStartCountsTowardPointBudget$' -count=1 -timeout=60s -v . If it still fails, retain the complete failing subtest name and exact checked-out HEAD SHA; inspect tokenizer output and the first command token before modifying the guard.
- **Status:** Source audit complete; regression reproduction unresolved; no test pass claimed. CI ignored.
- **Progress:** source audit 100%; exact-head reproduction 0%; production correction 0%; local Go execution 0%.

## DEV-721 — Overflow-safe path marker tangents (2026-12-24)

- **Goal:** Keep marker-start/mid/end tangent vectors finite when path endpoints are finite but their direct float64 difference overflows.
- **Root cause:** Line, horizontal/vertical, curve-control, closepath and zero-radius-arc tangent calculations directly subtracted endpoint coordinates. Finite endpoints such as -1e308 and +1e308 can produce an infinite difference.
- **Change:** Added pathDirection. It preserves direct differences when representable and falls back to a coordinate-normalized direction only when subtraction overflows. Applied it to L/H/V, C/S/Q/T, closepath and zero-radius A tangent calculations. Path geometry coordinates are unchanged.
- **Regression:** Added TestPathMarkerTangentsRemainFiniteForExtremeFiniteCoordinates to the existing path_parser_test.go; it covers L/H/V/C/S/Q/T, closepath and zero-radius A. No new test file.
- **Commits:** 464a47e09e9e90049948892b2ac334feae01f8ea (implementation), 649cc4900e407f342b043a12df281d0ada690bc1 (initial test), cbd59b1f1e1ead93117ce02f039cef61d8990cca (cleanup), 475db96a74b3423940eed1ddeff1fabc64885717 (closepath regression).
- **Status:** Code and regression test committed to main; local Go execution pending. No pass is claimed. CI ignored.
- **Progress:** root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-724 — CSS Form Feed whitespace in selector tokenization (2026-12-24)

- **Gap:** CSS Syntax whitespace consists of SPACE, TAB, LF, CR, and FORM FEED. `cssTrimWhitespace` already recognized all five, but `cssWhitespaceFields` omitted FORM FEED.
- **Impact:** Class-token matching, `[attr~=value]`, attribute-selector flags, and `:nth-child(... of ...)` clause splitting could treat form feed as part of a token instead of a separator.
- **Fix:** `cssWhitespaceFields` now splits on `\f`. XML whitespace handling remains unchanged because FORM FEED is not an XML 1.0 whitespace character.
- **Tests:** Extended `TestCSSNthOfClauseWhitespace` and `TestCSSAttributeSelectorFlagParsing`; added `TestCSSWhitespaceFieldsIncludeFormFeed` in existing `color_test.go`, including class-token and `~=` matching. No new test file.
- **Commits:** implementation `56ccf2bda0f4ceb244aef5faf23c8842be76d384`; tests `75d9dd77f2ae7e05053202b68cd9a8bedcf965ce`.
- **Status:** Source and regression tests committed to main. Go tests not executed in the GitHub connector environment; no pass claimed. CI ignored.
- **Acceptance:** `go test -run '^(TestCSSNthOfClauseWhitespace|TestCSSWhitespaceFieldsIncludeFormFeed|TestCSSAttributeSelectorFlagParsing)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-724 — Preserve source compatibility for internal Background filter helpers (2026-12-24)

- **Follow-up to DEV-723:** The user reran a build that still contains pre-update direct test calls (three-argument BackgroundAlpha helper and compositor without the final flag), despite current main background_test.go already containing the corrected calls in commit c20f54291ce8171b8089e6a0b1868b1336f4f3a2.
- **Compatibility hardening:** Changed makeBackgroundAlphaRasterSurface to accept zero or one optional *backgroundContext. Omitted context preserves the old unrestricted sampling behavior; production BackgroundAlpha invocation continues to pass its frame explicitly. More than one context returns a clear error.
- **Compositor compatibility:** Changed compositeSVGFilterRasterSurface's final replaceBackdrop flag to an optional variadic bool. Omitted flag preserves the historical false behavior; current production callers can still pass true/false explicitly. More than one flag returns an error.
- **Scope:** Only internal helper signatures changed; raster semantics for current production callers remain unchanged. No tests or production behavior weakened.
- **Validation:** Static source audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Sync main and rerun the full build. If the same errors persist, confirm the checked-out HEAD and whether background_test.go is locally modified; the current helper signatures now accept both call forms.

## DEV-725 — Restore compatibility for nested SVG and filter device helpers (2026-12-24)

- **Reported blocker:** Full-package compilation reported stale calls to foreignNestedSVGFixedViewport, compositeSVGFilterDeviceSurface, and an invalid image.RGBA.NRGBAAt test accessor.
- **Nested SVG viewport:** Added a typed optional foreignNestedSVGViewportContext. The renderer supplies its containing-block dimensions and font metrics explicitly; legacy direct calls remain compilable. Without a context, percentage dimensions remain explicitly unsupported, and oversized numeric dimensions return ErrUnsupportedElement as required by existing regression tests.
- **Filter compositor:** Made replaceBackdrop an optional variadic bool, defaulting to false, preserving historical five-argument direct calls while retaining explicit production behavior.
- **Filter test accessor:** Replaced the nonexistent image.RGBA.NRGBAAt call with color.NRGBAModel.Convert(img.At(...)), preserving the test's intent to inspect straight-alpha channels.
- **Test organization:** Kept changes in existing engine_viewport_test.go/filter_test.go; no new test files.
- **Validation:** Static source edits and signature audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Run go test ./... -json -timeout=300s against latest main. Resolve any newly exposed build diagnostics, then resume focused filter and foreignObject nested-SVG conformance cases.

## DEV-726 — Repeated build log is from a pre-compatibility checkout (2026-12-24)

- **User rerun:** The reported diagnostics exactly repeat the pre-DEV-725 signatures: foreignNestedSVGFixedViewport requires four fixed arguments; compositeSVGFilterDeviceSurface requires a fixed final bool; filter_test.go calls image.RGBA.NRGBAAt.
- **Remote main audit:** Current main contains the variadic foreignNestedSVGFixedViewport(node, ...foreignNestedSVGViewportContext), variadic compositeSVGFilterDeviceSurface(..., ...bool), and the filter test no longer calls NRGBAAt. Existing old-arity direct calls in engine_viewport_test.go and filter_test.go are intentionally valid against these updated signatures.
- **Latest main commit:** 17d80e2c157d29afe5af4ca4256ba75d928726f5.
- **Conclusion:** This exact diagnostic set cannot be produced by compiling the current remote main source files together. It indicates the tested worktree/module cache/alternate checkout has not incorporated the latest source, or the command is being run from another checkout. No additional source edits are justified until the tested HEAD is identified.
- **Next diagnostic:** Run git remote -v; git status --short --branch; git fetch origin; git rev-parse HEAD; git rev-parse origin/main; git log -1 --oneline; then inspect the actual signatures in engine.go and filter.go. If origin/main is the intended branch and the worktree is clean, git pull --ff-only origin main, then rerun go test ./... -json -timeout=300s.
- **Validation:** Remote source and commit history audited; no local Go execution available. No test pass claimed. CI ignored.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.
 -count=1 -timeout=60s -v .`, followed by the CSS selector regression group.
- **Progress:** Root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.

## DEV-727 — Preserve the legacy SVG image drawing helper (2026-12-24)

- **Reported build failure:** Existing image_element_test.go calls use the historical five-argument drawSVGImage(dst, node, transform, opacity, budget), while the helper had been expanded to require clip, font metrics, and custom-property scope arguments.
- **Change:** Restored drawSVGImage with its original five-argument internal signature as a compatibility wrapper. It delegates to drawSVGImageWithContext using the prior neutral defaults (empty clip, 16px font/root font, nil custom-property fallback). Production rendering now calls drawSVGImageWithContext and continues to pass the full inherited context; no production context is discarded.
- **Test organization:** Kept existing image element tests in image_element_test.go; no new test file.
- **Validation:** Source changes committed to main. Go tests were not run in this environment; no passing result claimed. CI results remain out of scope.

## DEV-728 — Marker helper API compatibility and transformed Mask bounds (2026-12-24)

- **Reported build failures:** Legacy marker tests call computedMarkerReferenceCoordinate without rootFontSize, renderMarkers without the newly introduced objectBounds argument, and markerUserSpaceMaskRegionBounds with a transform.
- **Changes:** Made rootFontSize optional with a 16px default; restored the prior renderMarkers signature as a wrapper that derives object bounds from marker paths and delegates to renderMarkersWithBounds; production engine calls the explicit-bounds implementation. Restored optional transform handling for markerUserSpaceMaskRegionBounds and apply the affine transform to the region AABB when supplied. The production path can continue requesting local coordinates without a transform.
- **Tests:** Existing marker tests remain in marker_test.go; no additional test files.
- **Validation:** Source commits completed. No Go test execution available here; test pass not claimed. CI ignored.

## DEV-729 — Enforce CSS angle dimension token boundaries (2026-12-24)

- **Gap:** `parseMarkerAngle` trimmed whitespace between a numeric value and its `deg`, `grad`, `rad`, or `turn` suffix. CSS angle dimensions are single dimension tokens, so forms such as `90 deg` are invalid rather than equivalent to `90deg`.
- **Change:** Preserve the numeric component exactly after removing the recognized unit suffix; `strconv.ParseFloat` now rejects intervening whitespace instead of silently accepting it.
- **Regression:** Extended the existing invalid-angle table in `marker_test.go` with spaced `deg`, `rad`, `turn`, and `grad` values. No new test file.
- **Validation:** Source and regression commits are on `main`. Tests were not executed in this environment; no pass or coverage increase is claimed. CI ignored.

## DEV-731 — Correct remaining non-zero-bounds bilinear test coordinates (2026-12-24)

- **Audit finding:** A repository-wide scan of every direct `bilinearImageColor` test call found two additional callers still supplying local coordinates despite non-zero/negative source bounds. `TestBilinearImageColorInterpolatesFourPixelNeighborhood` used (0.5,0.5) for bounds (-3,11)-(-1,13), and `TestBilinearImageColorPreservesRGBA64PrecisionAndNonZeroBounds` used (0,0) for bounds (-7,11)-(-5,13).
- **Correction:** Changed the four-pixel midpoint to absolute coordinate (-2.5,11.5), and the RGBA64 pixel-center sample to (-7,11). Updated the diagnostic to say absolute origin. No production code change; no new test file.
- **Commit:** 1c73643ce870ea035172f0c097ecff0c010041cb.
- **Validation:** Static call-site audit only; Go tests have not been executed here. Do not infer that the reported 1683 failures are resolved. Rerun the focused bilinear test group on synchronized main, then the full suite. CI ignored.

## DEV-732 — Use absolute coordinates in bilinear edge-clamping cases (2026-12-24)

- **Audit finding:** The extreme-coordinate cases in `TestBilinearImageColorClampsExtremeCoordinatesSafely` also encoded local-coordinate expectations for a source with bounds (5,7)-(7,9). The four infinity cases used y=0/1 and x=0/1, causing the expected edge pixel to depend on a local-origin assumption.
- **Correction:** Rebased finite companion coordinates onto the absolute source bounds: negative-infinity x uses y=7; positive-infinity x uses y=8; negative-infinity y uses x=6; positive-infinity y uses x=5. Expected edge pixels remain unchanged. No production change and no new test file.
- **Commit:** dcb506b1417c6c52c18c1804ba98acfed42602f1.
- **Validation:** Static test-fixture audit only; Go execution pending. Do not claim the full-suite failure count is resolved until focused tests run on synchronized main. CI ignored.

## DEV-733 — Include <use> x/y in userSpaceOnUse clipPath transform (2026-12-24)

- **Failures:** `TestNestedUseReferencedSVGViewportOverflowAndExplicitClipIntersection` reported a missing pixel at (30,11); `TestNestedUseNegativeViewportPlacementPartialVisibilityAndClipIntersection` reported an extra pixel at (3,4).
- **Root cause:** In the `renderNode` clipPath branch, the `userSpaceOnUse` clip base for a `<use>` host composed the host transform property but intentionally omitted the SVG 2 supplemental x/y placement. The referenced instance was translated by x/y while its host clip remained at the unshifted origin. The explicit-reference fixtures use a translated `<g>`, whose clipPath follows the group transform; the use and explicit forms therefore diverged.
- **Fix:** Resolve `svgUsePlacementWithViewportOrigin` using the active viewport, origin, and computed font metrics, then compose it after the host transform into `clipBase`. The `objectBoundingBox` branch remains unchanged because it builds its clip frame from the instance's geometry bounds.
- **Commit:** bd5902b6a98ea9ba260669d9e5b60a08cb22b685.
- **XML test correction:** `TestParseSVGDoesNotExposeNamespaceDeclarationsAsAttributes` expected one map entry while also requiring both expanded `xml:lang` and canonical `xml:lang` aliases. The parser intentionally retains both for namespace-aware selectors and language inheritance. The test now requires exactly those two keys and rejects namespace declarations/other keys. Commit: 87576de6e2dfabf6f7e6a3e4559f922a4dd66af8.
- **Validation:** Source-level reasoning and static inspection only; local Go execution pending. No test pass claimed. CI ignored.

## DEV-734 — Reject stale validation report for nested-use clip and XML namespace fixes (2026-12-24)

- The latest user-supplied test output still reports the pre-fix XML assertion text `want only xml:lang`. The current `main` version of `xml_test.go` instead requires exactly two accepted keys (expanded XML namespace lang plus canonical alias), so the reported test was not executed from the current main source.
- The same report cannot validate the nested-use clip fix: current `engine.go` composes `svgUsePlacementWithViewportOrigin` into the userSpaceOnUse clip base, matching the use-instance placement path. The reported pixels are from a run that does not establish this code was present.
- No further production changes made based on this stale report; changing geometry again without running the committed fix would risk compounding an unverified patch.
- **Required validation:** synchronize to the latest main commit, verify the exact source snippets, run the two nested-use tests and XML test individually, then run the package/full suite. Local execution is unavailable in this workflow; CI remains ignored.
- **Status:** code and tests committed; user-side synchronized validation pending. The reported 1676 failures are not counted as resolved.

## DEV-735 — Confirm stale test binary/source using exact line evidence (2026-12-24)

- Rechecked the latest `main` source after the repeated report. In `xml_test.go`, line 34 is a comment describing the canonical `xml:lang` alias; the assertion at line 38 says `want expanded xml:lang and its canonical alias`. The reported failure says `xml_test.go:34` and `want only xml:lang`, which cannot be emitted by this source revision.
- The two use-test failure locations also align with the same current test bodies, but line numbers alone do not establish that the test binary was rebuilt from current source. The identical pixel results are therefore not sufficient to justify another matrix change.
- Static review confirms both instance rendering and host userSpaceOnUse clip construction call `svgUsePlacementWithViewportOrigin`; clip construction additionally composes the host transform list. No production change made without a current-source reproduction.
- **Gate:** user-side test output must include the current `xml_test.go` assertion wording (or at minimum the synchronized `HEAD`/ `origin/main` SHAs and a fresh targeted test run). The reported 1672 failures remain unresolved/unverified. CI ignored.

## DEV-736 — ClipPath cycles and invalid indirect use references (2026-12-24)

- Fixed resource-level clipPath cycles so only the repeated dependency edge is ignored. The clipPath's own child silhouettes remain available; mutual cycles retain the non-cyclic geometry intersection. This covers self-cycle and mutual-cycle behavior in `TestUseCircularClipPathReferencesAreIgnored`.
- Changed invalid indirect `<use>` references inside clipPath from document-fatal errors to an unavailable clip resource. The referencing graphics element is rendered without that invalid clip, matching `TestUseClipPathRejectsIndirectUseReferences`.
- Removed the obsolete document-wide preflight that rejected indirect clipPath use references before rendering. Runtime resource validation still enforces the reference-depth limit.
- Relevant implementation commits: `19413dd`, `3f26450`, `a772f1e`, `4bdbb0c`, `cde78e4`.
- **Verification:** source reviewed on `main`; Go tests cannot be executed in this GitHub editing workflow. No pass claimed. Focused user-side validation pending; CI ignored.

## DEV-737 — Preserve clip geometry at repeated resource edges (2026-12-24)

- Follow-up review found a remaining raster-time guard in `renderNode`: when a clip-path edge repeated while `parent.clipGeometry` was true, it returned an empty contribution. This contradicted DEV-736's intended edge-local cycle semantics and erased the self-cycle silhouette.
- Removed the special empty return. A repeated edge now skips only the recursive clip application and continues rendering the current node's own geometry. This preserves the self-cycle shape; in a mutual cycle, the nested resource's own shape is retained and naturally intersects the outer shape.
- Implementation commit: `f60316180e7ecf445eb1511e72e08c7736ad02b1`.
- The reported indirect-`use` error text is absent from current `engine.go` and `svg2image.go`; current renderer branches return the host content for an invalid clip resource. The unchanged log therefore still does not establish execution of current main. Search-index inspection also found no matching source text.
- **Verification:** static source change only; Go tests not executable in this GitHub editing workflow. Focused test execution remains pending. CI ignored.


## DEV-738 — Restore inline-style precedence for referenced SVG viewport properties (2026-12-24)

- **Reported regressions:** inline `overflow:hidden` must override a stylesheet `overflow:visible`, and inline `overflow:visible` must override stylesheet `overflow:hidden`, including when the SVG is instantiated through `<use>`.
- **Root cause:** two manually constructed `cssCascadeCandidate` values in `styleProperty` and `nestedSVGOverflowDeclarationIsInherit` omitted `layerRank`. Their zero-value rank incorrectly allowed an unlayered stylesheet candidate (rank `1<<30` for normal declarations) to outrank an inline declaration before the inline-specificity tie-breaker was considered.
- **Fix:** assign inline candidates the same unlayered rank used by `cssCascadeCandidates`: `1<<30` for normal declarations and `-1` for important declarations. This keeps the shared cascade comparator consistent in both property resolution and the overflow-inheritance fast path.
- **Regression coverage:** the existing four-case matrix in `use_test.go`, `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG`, already covers stylesheet-vs-presentation and stylesheet-vs-inline precedence. No additional test file or duplicate test was added.
- **Still open in this report:** `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` reports geometry bounds `[14,12]-[34,22]` instead of `[10,10]-[50,30]`. The raster viewport sizing path and analytical `nodeGeometryBoundsForUseInstance` path still need a focused parity audit; no speculative bounds change is included in this increment.
- **Validation:** source change committed as `5f4a3ebabd9e18b1f7a60b39f8a65c1fced4047b`. This GitHub editing workflow cannot execute the Go test binary. Focused tests and the package suite remain pending user-side execution; no test pass or reduction in the 1667 reported failures is claimed. CI ignored.
- **Status:** inline cascade implementation committed; runtime verification pending. Nested-use viewport geometry remains open.


## DEV-739 — Referenced SVG overflow cascade and viewport-aware use bounds (2026-12-24)

- **Follow-up evidence:** the user reran the package suite after DEV-738 and both inline-overflow subtests still failed; the geometry-bounds mismatch also remained. DEV-738's rank normalization alone was therefore insufficient to close the regression.
- **Overflow change:** `nestedSVGOverflowDeclarationIsInherit` no longer reconstructs a second inline-vs-stylesheet candidate comparison. It now evaluates the canonical `cssCascadeCandidates` stream (which already includes inline declarations and their cascade-layer metadata) through `resolveCSSCascadeCandidates`. This removes the duplicated cascade implementation from the special `inherit` detection path.
- **Bounds change:** when the referenced root is an SVG viewport with computed overflow clipping and a viewBox, the use-instance bounds now include the transformed root viewBox rectangle in addition to descendant bounds. This preserves the explicit XML width/height viewport rectangle for the referenced instance, rather than reporting only the smaller nested child geometry. The viewport contribution is restricted to overflow-clipped referenced SVG roots.
- **Regression coverage:** retained the existing `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` and four-case `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG` matrix in `use_test.go`; no new test file.
- **Implementation commit:** `9bcf9a61caf10eb8fa92eb59c6054b1f56011210`.
- **Validation:** Go tests cannot be executed in this GitHub editing workflow. Focused test and full-suite results are pending user-side execution; no pass is claimed. CI ignored.
- **Status:** source changes committed; runtime verification pending.


## DEV-740 — Referenced SVG viewport bounds coordinate-space correction (2026-12-24)

- **Root-cause refinement:** the prior DEV-739 bounds addition used the referenced root's viewBox rectangle as though it were still in viewBox user coordinates. However, `nodeGeometryBoundsWithViewport` has already mapped descendant bounds through the root nested-viewport matrix before returning. The added rectangle therefore used a different coordinate space from `targetBounds`.
- **Correction:** compute the referenced instance's used viewport width/height and x/y origin against the containing viewport, construct the viewport rectangle in the mapped parent user coordinate space, and then apply the same instance transform used for descendant bounds. This keeps the viewport rectangle aligned with `targetBounds` and avoids adding raw viewBox coordinates after the viewBox mapping.
- **Existing regression:** `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` in `use_test.go`; no new test file.
- **Implementation commits:** `92d818e9c31226ecceb2035106726d06c42d4ebd` (initial coordinate-space correction), `a986e90af20fd95fb7941e6010e28a86b8f0a6d4` (short-declaration compile correction and explicit containing-viewport origin arguments).
- **Validation:** tests not executable in this GitHub editing workflow; focused user-side verification pending. CI ignored.
- **Status:** coordinate-space correction committed; test result pending. The two overflow-cascade pixel failures remain open and must not be marked fixed based only on source inspection.


## DEV-741 — Non-zero viewBox origins in nested viewport percentages (2026-12-24)

- **Failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` and `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` compare percentage x/y values with equivalent explicit user-space coordinates. The failing cases use containing viewBoxes with non-zero minima (for example `20 30 ...` and `100 200 ...`).
- **Root cause:** `nestedSVGViewportOriginWithParentOrigin` accepted the active user-space viewport origin but discarded it, returning only the percentage offset. This placed nested SVG viewports at e.g. 30/20 rather than 20+30/30+20, and broke nested use placement under composed affine transforms as well as sibling viewport restoration.
- **Fix:** add the active viewport origin to the resolved percentage offset. Both raster viewport mapping and analytical nested-viewport clipping already pass the active origin into this shared helper, so one correction aligns both paths.
- **Regression coverage:** keep the existing three-level use-chain tests grouped in `use_test.go`; no additional test file.
- **Implementation commit:** `92a276f952629fedd230c5c7799fffedcc04c57c`.
- **Validation:** Go tests not executable in this GitHub editing workflow; focused user-side verification pending. CI ignored.
- **Status:** code committed; runtime verification pending. `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` remains open and requires separate bounds-path diagnosis.


## DEV-742 — Nested viewport origin semantics and clipped Use bounds (2026-12-24)

- **Failure evidence:** `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` reported an expanded outer bound instead of the inner clipped viewport. `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice` reported a left bound of 10 instead of 20 for both meet and slice.
- **Root cause confirmed:** the DEV-741 origin adjustment added the active viewBox origin to absolute x/y lengths as well as percentages. Absolute coordinates already belong to the current user coordinate system; only percentage coordinate values need the active origin. In addition, referenced-root viewport expansion must not re-expand geometry when a descendant nested SVG establishes a tighter overflow clip.
- **Fix committed:** route nested viewport x/y through `svgViewportCoordinate`, which adds the active origin only when the coordinate contains a percentage. Guard the referenced-root viewport-bounds expansion with `!svgSubtreeHasClippedNestedViewport(instance)`.
- **Implementation commit:** `5859f7e2f186f862a3cfef6e93313c5867f94be1`.
- **Remaining issue:** the meet/slice bounds mismatch is not yet explained or fixed; the new commit addresses the coordinate-semantics and nested-clip defects, but that specific regression still needs focused diagnosis and user-side verification.
- **Validation:** no Go tests run in this GitHub editing workflow. CI ignored.
- **Status:** partial fix committed; meet/slice bounds remain open.


## DEV-743 — Transform nested viewport clips into viewBox user space (2026-12-24)

- **Failure evidence:** `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` reported bounds `[20,10]-[120,60]` instead of the nested physical viewport's clipped bounds `[25,15]-[75,45]`.
- **Root cause:** `nodeGeometryBoundsWithViewport` intersected descendant bounds (which are in the nested SVG's viewBox user space) with the physical x/y/width/height rectangle (which is in the containing user space). This only works when the viewport mapping is identity; non-zero viewBox origins and scaling put the two rectangles in different coordinate spaces.
- **Fix:** map all four corners of the physical viewport rectangle through the inverse of the complete nested viewport transform, form the local clip AABB, intersect child geometry in that coordinate space, and let the existing forward mapping transform the clipped bounds afterward. Singular/non-finite mapping fails closed with `ErrUnsupportedTransform`.
- **Regression coverage:** existing `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` in `use_test.go`; no new test file.
- **Implementation commit:** `76a9c4c1ed13f22f1e2513416b4f9c002e75a59d`.
- **Open failures:** the two three-level use-chain raster equivalence tests still fail after DEV-742. Their percentage origin propagation needs a separate render-path trace; do not mark them fixed based on analytical-bounds changes.
- **Validation:** Go tests not executed in the GitHub editing workflow. CI ignored.
- **Status:** clip coordinate-space fix committed; three-level render-origin issue remains open.


## DEV-744 — Diagnose non-zero-origin three-level use-chain raster mismatches (2026-12-24)

- **Failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` and `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` still report raster inequality after DEV-742. The current failure output does not identify whether the mismatch is confined to the nested viewport, the following sibling, or both.
- **Change:** added a shared diagnostic helper in the existing `use_test.go` module group. On failure it reports mismatch count, bounding extent, first differing pixel and RGBA values, and image bounds. Both existing tests now use it; no new test file.
- **Implementation commit:** `ee62be03771bb8a087700902dd6af39ef48d092e`.
- **Next step:** use the first-pixel/extent report to isolate the responsible viewport transition before changing production coordinate logic. Avoid speculative origin changes.
- **Validation:** Go tests not executed here. CI ignored.
- **Status:** diagnostic instrumentation committed; underlying raster mismatch remains open.


## DEV-745 — Restore nested viewport clip coordinate-space consistency (2026-12-24)

- **Failure evidence:** after DEV-743, `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` returned invalid bounds and `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds/zero-css` leaked beyond the use viewport.
- **Correction:** the geometry traversal maps child bounds through `nestedViewport` before applying `intersectFloatBounds`. Therefore the physical viewport clip must remain in the containing-user coordinate system. DEV-743's inverse mapping put the clip in viewBox coordinates and mixed spaces at the intersection; removed that inverse mapping and restored the parent-space clip rectangle.
- **Implementation commit:** `70c2b643a22c8f66d57fe9cc058122ad2466ab56`.
- **Still open:** `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice/slice` previously showed minX 20 vs explicit expansion minX 15. This needs separate path comparison; no speculative adjustment included.
- **Validation:** Go tests not executed here. CI ignored.
- **Status:** coordinate-space regression correction committed; all three user-reported cases await rerun.


## DEV-746 — Instrument referenced viewport bounds divergence (2026-12-24)

- **Scope:** investigate remaining `<use>` viewport geometry discrepancies without introducing speculative renderer changes.
- **CSS sizing diagnostic:** the zero-CSS case now reports the `<use>` XML width/height, resolved XML geometry values, CSS cascade width/height, and the referenced SVG's un-overridden viewport size when the assertion fails. This distinguishes CSS declarations that must not apply to `<use>` from XML viewport overrides.
- **meet/slice diagnostic:** the failing bounds comparison now reports the referenced SVG viewport matrix and the equivalent explicit nested SVG viewport matrix, plus the `<use>` and explicit SVG attributes. This isolates placement, sizing, and preserveAspectRatio mapping differences.
- **Commits:** `a7e18bd` (diagnostics), `4459326` (diagnostic target correction).
- **Validation:** tests not run here; diagnostics require the user's focused Go test run. CI ignored.
- **Status:** diagnostic instrumentation committed; root causes remain open pending values.


## DEV-747 — Align `<use>` analytical placement with active viewport origin (2026-12-24)

- **Implementation:** `nodeGeometryBoundsForUseInstance` now resolves `<use>` x/y with `svgViewportCoordinate`, matching the renderer's `svgUsePlacementWithViewportOrigin`. Percentage positions inside non-zero-origin viewBoxes therefore include the active viewport origin in geometry bounds too.
- **Commit:** `d6e8b232b645c98415817ef647b4b5436baddb0a`.
- **Diagnostics:** focused failure assertions now include the resolved XML/CSS sizing values, viewport parent/overflow state, and referenced-vs-expanded viewport matrices. Commit: `6c7bd4fc2b93085d3bb50090a541ee32c91002b8`.
- **Open failures:** zero-css viewport size leakage, nested non-zero-origin clip bounds returning invalid, and slice minX mismatch remain unverified/root causes not yet fully isolated. The placement change directly addresses percentage `<use>` x/y in non-zero-origin viewports, not the absolute-x slice fixture.
- **Validation:** Go tests not executed here; CI ignored.
- **Status:** implementation fix and diagnostics committed; focused rerun required.


## DEV-748 — Reconcile referenced-SVG use sizing and clipPath-cycle regressions (2026-12-24)

- **Branch/base:** `main`; source HEAD before this documentation checkpoint: `2f66c1205114734856bd94086904f9c916ba2507`.
- **Scope:** Continue the P1 document/reference and geometry/clipping workstreams. Keep all regressions in `use_test.go`.
- **Current focused cases:** `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds` (including `zero-css`), `TestUseCircularClipPathReferencesAreIgnored`, and adjacent `TestUseClipPathRejectsIndirectUseReferences`.
- **Source audit:** `svgGeometryCSSPropertyApplies` intentionally excludes `use` from CSS `width`/`height` applicability; `svgUseViewportDimensionAttribute` therefore reads the XML geometry attributes through `svgGeometryProperty`. The referenced SVG clone applies valid XML `use` viewport overrides before analytical bounds are calculated. The renderer and analytical-bounds paths share the nested viewport overflow policy. This confirms the intended contract, but does not identify the runtime divergence reported by the focused test.
- **Cycle audit:** Current main contains the DEV-736/DEV-737 clipPath repeated-edge handling and grouped regressions. An indirect `use` child in a clipPath is treated as an unavailable clip resource; repeated clipPath edges are ignored without discarding the current node's own silhouette.
- **Decision:** Do not add another speculative transform/clip patch. The current diagnostics in `use_test.go` must provide the exact resolved XML dimensions, CSS cascade values, referenced viewport size, and failing pixel/bounds before changing production semantics. This avoids reintroducing the coordinate-space regression already corrected by DEV-745.
- **Next implementation step:** Reproduce the two focused tests on the synchronized `main` checkout; fix the first demonstrated root cause in `engine.go`, retain the regression in `use_test.go`, then run the adjacent use/clipPath group. If the diagnostics show a stale checkout, synchronize to the current `main` HEAD before editing.
- **Status:** Source audit complete; root cause for the current `zero-css` report not yet isolated; no new production change and no test pass claimed. Local execution is not available in this GitHub editing workflow. CI ignored.
- **Progress:** source-contract audit 100%; runtime reproduction 0%; root-cause isolation 0%; implementation 0%; focused Go validation 0%.


## DEV-749 — Restrict CSS viewport sizing to the outermost SVG (2026-12-24)

- **Normative basis:** SVG 2 §7.8 specifies that CSS width/height size rect, image, foreignObject, and the outermost svg element. Nested svg, use, and symbol retain XML width/height attributes but do not accept same-named CSS sizing properties.
- **Root cause:** `svgGeometryCSSPropertyApplies` treated every `svg` element as accepting CSS width/height. This widened CSS applicability beyond the SVG 2 sizing-property rule and allowed nested viewport dimensions to be changed by stylesheets.
- **Implementation:** added `svgElementHasSVGViewportAncestor`, considering ancestor `svg` and `symbol` viewport elements; CSS width/height now apply to an `svg` only when it has no SVG viewport ancestor. XML geometry attribute resolution remains unchanged.
- **Regression coverage:** added `TestNestedSVGViewportIgnoresCSSWidthAndHeight` to the existing `use_test.go` module group. It compares a nested viewport with stylesheet width/height declarations against the same XML-only viewport and checks the right viewport edge.
- **Commits:** implementation `e1a2667feb808e37acf2eb89cb6906010a910ad4`; regression `715f08fbdf5791e2a5a25dccfee6032221985675`.
- **Validation:** Go tests not executed in the GitHub editing workflow; no pass claimed. CI ignored. Focused command for local verification: `go test -run '^TestNestedSVGViewportIgnoresCSSWidthAndHeight$' -count=1 -timeout=60s -v .`, followed by the nested viewport and use geometry test group.
- **Status:** implementation and regression test committed; local runtime validation pending.
- **Progress:** normative audit 100%; implementation 100%; regression authored 100%; focused Go validation 0%; broader compatibility validation 0%.


## DEV-750 — Isolate Gradient template style scopes and symbol viewport sizing (2026-12-24)

- **Reported regressions:** `TestNestedUseInstancesRecomputeGradientStopsAtNearestHost` painted the outer Use host's red instead of the nearer nested host's blue; `TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition` resolved an external definition's `var()` from the Use host instead of its local fallback; `TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions` showed stylesheet width/height affecting a symbol's XML viewport dimensions.
- **Gradient root cause:** `svgStyleForUseInstanceNode` deliberately retained an external resource's original DOM-inherited style, but then copied the consuming Use instance's custom-property fallback scopes onto that external resource. That allowed external Gradient definitions to read variables from unrelated Use hosts. It also meant the template's precomputed stop values could be evaluated in the wrong host context before a derived Gradient rebound its inherited stops.
- **Gradient correction:** external resources now retain their original DOM-inherited style without importing the consuming instance's custom-property fallback scopes. Inherited template stops continue to be rebound through the derived Gradient's `{host,targetRoot}` scope, so the nearest derived Gradient host can supply its own inherited style and variables.
- **Symbol sizing correction:** a symbol promoted to an SVG viewport by `<use>` is explicitly kept outside CSS width/height applicability. Its source symbol's XML dimensions remain the sizing attributes, while the referencing `<use>` dimensions still override them when present.
- **Files changed:** `gradient.go` and `engine.go`; regressions remain grouped in existing `use_test.go` (no new test file).
- **Commits:** symbol viewport sizing `c4f051cc885e55ccf5526af12923ed027c7e65e9`; external Gradient style isolation `d036f3b9f9829dc77637afbceaa06193954ea686`.
- **Validation:** Go tests have not been executed in this editing environment. The three reported cases must be rerun on the updated `main` before marking fixed; no pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** code corrections committed; runtime verification pending.
- **Progress:** source triage 100%; external-resource scope correction 100%; symbol sizing guard 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-751 — Correct nested Use host scope boundaries (2026-12-24)

- **Observed failures:** nested instance Gradient stops select the outer Use host's red custom property instead of the nearer nested host's blue; external Gradient variable fallback is contaminated by the same instance-scope path; symbol viewport CSS sizing regression remains under investigation.
- **Root cause identified:** Use instances are shallow clones. Their child nodes retain parent pointers into the original referenced subtree. The nested-Use custom-property scope incorrectly used the enclosing clone (`instanceRoot`) as `hostBoundary`. Since the nested host and its declarations are not descendants of that detached clone, the boundary check rejected the nested host's own declarations and allowed the outer scope to win.
- **Correction:** use the enclosing scope's original `targetRoot` as the reachable ancestor boundary. This lets the nested host and its original-subtree ancestors participate, while stopping lookup at the referenced source root and preventing leakage into document-level `defs` ancestors.
- **Symbol viewport path:** verified both symbol-to-SVG clone construction paths now carry `useInstanceStyleRoot`; the analytical bounds path and raster path therefore apply the same CSS geometry-property exclusion to promoted symbol viewports.
- **Files changed:** `engine.go`. Existing three reported regression tests remain in `use_test.go`.
- **Commit:** `abcc11115dc48d6832ddd2e92c80dc29304b7cce`.
- **Validation:** tests not executed by the remote editing workflow; the reported three tests must be rerun. No pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** nested scope-boundary correction committed; external Gradient fallback and symbol viewport runtime outcomes remain unverified pending the focused run.
- **Progress:** root-cause isolation for nested-host scope 100%; code correction 100%; external Gradient validation 0%; symbol sizing validation 0%; focused Go validation 0%.


## DEV-752 — Enforce XML-only dimensions for symbol instance viewports (2026-12-24)

- **Follow-up hardening:** although both symbol promotion paths carry the `useInstanceStyleRoot` marker and the generic CSS geometry applicability table rejects CSS sizing on that instance, viewport dimension resolution is now independently guarded as well.
- **Implementation:** `nestedSVGViewportProperty` returns only the promoted symbol instance's XML `width`/`height` attributes (or values explicitly copied from the referencing `<use>`) and validates them as presentation-attribute lengths. Stylesheet declarations matching the source symbol's ID/class cannot resize the instance viewport through this resolver.
- **Commit:** `4b3e7b29f4905e204b6319a87039dffa82974ff0`.
- **Validation:** focused Go tests remain unexecuted here. This is a defense-in-depth correction, not a claimed test pass.
- **Status:** viewport resolver guard committed; runtime confirmation pending.


## DEV-753 — Stop Use-host custom-property lookup at external resource boundaries (2026-12-24)

- **Observed regression:** `TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition` still produced the consuming Use host's red value instead of the external Gradient stop's `var()` fallback (lime).
- **Root cause:** `resolveCSSCustomPropertiesWithFallbacks` correctly detected that a node outside the active referenced subtree had no local instance boundary, but then unconditionally searched every inherited Use-host scope. This contradicted the resource's original DOM style environment and allowed the referencing element's custom properties to leak into an external paint server.
- **Correction:** compute whether the value's node belongs to the active instance subtree. Only nodes within that subtree may search inherited Use-host scopes. Nodes outside it continue to resolve against their own DOM ancestors and their own `var()` fallback, without consulting the consuming Use host. Template-stop rebinding remains supported because its explicit `{host,targetRoot}` scope makes the template stop part of the active template boundary.
- **Files changed:** `gradient.go`; existing regression remains grouped in `use_test.go`.
- **Commit:** `f0bcd22b970dedf9310dc519940b4e7cc40b1e3f`.
- **Validation:** no Go execution in the remote editing workflow; this is a source-level correction only. CI ignored and no pass claimed.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** external-resource scope isolation committed; runtime validation pending.
- **Progress:** root-cause isolation 100%; implementation 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-754 — Verify nested Use variable fallback ordering (2026-12-24)

- **Coverage added:** extended the existing nested-Use Gradient regression in `use_test.go` with a second rendering case. The nearer nested `<use>` intentionally omits the custom property; the enclosing `<use>` defines it as red, while the inner host has an unrelated blue `currentColor`. The expected pixel is enclosing-host red.
- **Purpose:** complement the nearest-host-wins case (inner blue) with the next-nearest-scope fallback case (outer red), ensuring the nested boundary change does not merely suppress the outer scope.
- **Maintenance:** removed contradictory comments that described shallow-cloned instance roots as ancestors of original descendant nodes; documented the actual parent-pointer and boundary relationship in `engine.go`. Clarified external Gradient style isolation in `gradient.go`.
- **Files changed:** `use_test.go`, `engine.go`, `gradient.go`.
- **Commits:** `edf63f4adaedadb3fbd26b074e31d84d54bf88ff`, `0b39f7f093ddba5f16950c02f673bbb23acc56c4`, `ebfaab0b040b4493bf08366770982b7578945a52`.
- **Validation:** source edits committed; Go tests have not been executed in this remote editing workflow. CI ignored; no test pass claimed.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** additional fallback-order regression coverage committed; runtime validation pending.
- **Progress:** nested scope code review 100%; outer-fallback test authored 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-755 — Correct symbol instance bounds, context-paint viewport frame, and cyclic var() fallback (2026-12-24)

- **Reported regressions:** symbol bounds incorrectly expanded to the complete `<use>` viewport; a Pattern supplied as `context-fill` in a non-uniformly scaled symbol was sampled in the wrong coordinate frame; a cyclic custom property failed to use the consuming `var()` fallback.
- **Symbol bounds correction:** the optional viewport-rectangle contribution in `nodeGeometryBoundsForUseInstance` is retained for directly referenced SVG viewport elements, but excluded for promoted Symbol instances. A symbol's `<use>` bounding box describes its painted descendant geometry; the viewport clips that geometry but does not independently enlarge its geometric bounds.
- **Context paint correction:** compose the promoted symbol/referenced-SVG viewBox viewport mapping into `contextFrameTransform`, in the same order as the instance geometry mapping. The computed context bounds and the paint server now share the symbol user-space-to-parent-space transform. The separate `contextUserTransform` remains the use-host user coordinate frame.
- **Custom property correction:** when a winning custom property's own `var()` expansion is cyclic/invalid, the referenced custom property is guaranteed-invalid at computed-value time. The consuming `var()` now uses its explicit fallback rather than returning invalid immediately.
- **Files changed:** `engine.go`, `gradient.go`. Existing focused tests already cover the three reported cases; no new test file was created.
- **Validation:** source-level corrections committed; no Go execution in the remote editing workflow. No pass is claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback)$' -count=1 -timeout=60s -v .`
- **Status:** three source corrections committed; focused runtime validation pending.
- **Progress:** symbol bounds fix 100%; context paint frame correction 100%; cyclic fallback correction 100%; focused Go validation 0%; broad suite validation 0%.

## DEV-756 — Separate Symbol user-space bounds from instance viewport; restore context-paint frame; detect custom-property cycles (2026-12-24)

- **Symbol geometry:** measure the referenced `<symbol>` subtree in its own viewBox user coordinate system, then apply the instance's preserveAspectRatio viewport mapping exactly once before `<use>` placement. This avoids treating the promoted SVG viewport rectangle as painted geometry and avoids measuring an already-mapped subtree as if it were source user space.
- **Context paint:** removed the previous DEV-755 viewport transform from `contextFrameTransform`. A context-fill supplied on `<use>` is anchored in the `<use>` host's user coordinate system; adding the referenced symbol's viewBox mapping incorrectly rescales/repositions a userSpaceOnUse Pattern. The target geometry and paint server coordinate frames remain separate.
- **Custom property cycles:** added an explicit per-resolution stack keyed by declaration node and custom-property name. A repeated key is a CSS custom-property cycle and becomes guaranteed-invalid immediately, allowing the consuming `var()` fallback to run. The stack is scoped to one property substitution and unwound on return.
- **Files changed:** `engine.go`, `gradient.go`; tests remain grouped in `use_test.go`.
- **Validation:** source corrections committed; Go tests have not been executed in the remote editing workflow. No test pass claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback)$' -count=1 -timeout=60s -v .`
- **Status:** targeted source paths corrected; runtime validation pending.
- **Progress:** symbol source-space measurement 100%; context paint frame correction 100%; cycle detection 100%; focused validation 0%; broad suite validation 0%.

## DEV-757 — Reuse declaration-graph cycle analysis during scoped var() substitution (2026-12-24)

- **CSS variable resolution:** `resolveCSSCustomPropertiesWithFallbackStack` now consults the existing `cssCustomPropertyHasDependencyCycle` analysis against the winning declaration before expanding a custom property. This makes scoped `var()` substitution share the renderer's declaration-graph cycle semantics instead of relying only on the local expansion stack. A cyclic winning value becomes invalid at computed-value time and the consuming `var()` fallback is eligible.
- **Defensive guard:** retain the per-resolution declaration/name stack for recursive substitution and depth protection.
- **Files changed:** `gradient.go`; existing nested Use coverage remains in `use_test.go`.
- **Validation:** not run in the remote GitHub editing environment. No Go test pass claimed; CI results remain ignored.
- **Focused verification:** `go test -run '^(TestNestedUseCustomPropertyScopeAndVarFallback|TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade)$' -count=1 -timeout=60s -v .`
- **Status:** declaration-graph integration committed; runtime verification pending.
- **Progress:** resolver integration 100%; focused validation 0%; broad suite validation 0%.

## DEV-758 — Map context-paint user-space sampling through referenced viewports (2026-12-24)

- **Context Paint Pattern sampling:** preserve the `<use>` host transform, then compose the referenced `<symbol>` / nested `<svg>` viewport and viewBox mapping into `contextUserTransform`. Contextual `userSpaceOnUse` Gradients and Patterns use this matrix as their sampling CTM; without it, a Pattern declared on `<use>` is sampled in the outer viewport's units instead of the referenced instance's viewBox user units.
- **Coordinate-frame separation:** keep `contextFrameTransform` for the full referenced geometry/object-bounding-box frame, while `contextUserTransform` receives host placement plus the referenced viewport mapping. Pattern-tile raster CTM remains separate.
- **Files changed:** `engine.go`; tests remain grouped in `use_test.go`.
- **Validation:** not run in the remote GitHub editing workflow. This is a source-level correction only; no test pass claimed and CI is ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback|TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade)$' -count=1 -timeout=60s -v .`
- **Status:** viewport sampling mapping committed; runtime verification pending.
- **Progress:** viewport CTM propagation 100%; focused validation 0%; broad suite validation 0%.

## DEV-759 — Align nested SVG and Symbol viewport transform order (2026-12-24)

- **Nested SVG raster CTM:** compose the element transform outside viewport placement/viewBox mapping (`parent × elementTransform × viewportTransform`). The previous order disagreed with analytical bounds traversal and diverged for rotation/skew combined with non-uniform viewBox scaling.
- **Symbol `<use>` geometry:** compose use placement, referenced root transform, then Symbol viewport mapping, matching raster traversal.
- **Context paint frames:** include the referenced root transform and viewport mapping in captured frame/user-space CTMs so Context Paint sampling follows the rendered instance.
- **Files changed:** `engine.go`; regression cases remain grouped in `use_test.go`.
- **Validation:** not run in remote editing workflow; no Go test pass claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects|TestNonCommutingAffineUseMatchesDirectNestedSVGEffects|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale)$' -count=1 -timeout=60s -v .`
- **Status:** transform-order correction committed; runtime verification pending.
- **Progress:** transform-order alignment 100%; focused validation 0%; broad suite validation 0%.## DEV-760 — Isolate nested `<use>` Symbol viewport sizing (2026-12-24)

- **Reported case:** `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`. An outer `<use>` references an inner `<use>`; the inner `<use>` references a Symbol with its own `3×2` instance viewport. The outer host's `8×6` dimensions must not resize the inner Symbol viewport because the outer reference target is a `<use>`, not a `symbol` or `svg` viewport root.
- **Source audit:** the raster path applies `use` width/height overrides only when the direct target is `symbol` or `svg`; the recursive inner `<use>` then resolves its own dimensions. The analytical path separately recurses through `nodeGeometryBoundsForUseInstance`. No production transform or viewport change is justified until these paths are compared using fresh diagnostics.
- **Regression improvement:** extended the existing test in `use_test.go` to assert analytical bounds `[6,3]-[9,5]` independently of raster pixels and to include actual NRGBA values for failed inside/outside samples. No new test file.
- **Commit:** `790d90db69bcbdf86a1752884e3fb72420fb305d`.
- **Validation:** Go tests not executed in the remote GitHub editing workflow; no pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions$' -count=1 -timeout=60s -v .`, followed by `go test -run '^(TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions|TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport|TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder|TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects)$' -count=1 -timeout=60s -v .`.
- **Status:** diagnostic and analytical regression authored; production root cause remains open pending fresh focused output.
- **Progress:** source audit 100%; bounds regression 100%; pixel diagnostics 100%; production correction 0%; focused Go validation 0%; adjacent Use validation 0%.## DEV-761 — Nested `<use>` raster-footprint diagnostics (2026-12-24)

- **Input evidence:** user reported 1,684 failing tests in the broad run; the three retained failures are `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`, `TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport`, and `TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder`.
- **Version check:** the reported failure strings do not include the NRGBA details already present in the previous `use_test.go` revision. Treat that run as a pre-diagnostic checkout/result; do not infer exact painted coordinates from it.
- **Change:** existing tests now scan the rendered image and log the full bounding rectangle of lime/blue/red painted pixels. No new test files; no production code changed pending this evidence.
- **Commit:** `97b61538737e5e25d0e5c31ab675454a01df57a3`.
- **Validation:** not run in this remote editing workflow; CI ignored. The 1,684 broad-suite failures remain user-reported, not independently reproduced.
- **Next acceptance:** run the three focused tests against the latest `main` HEAD and include `-v` so the painted bounds are visible. Then compare those footprints with the analytical bounds and only patch the diverging stage (viewport sizing, matrix composition, or referenced-node context).
- **Status:** diagnostic instrumentation committed; root cause and production correction open.
- **Progress:** failure classification 100%; source-version discrepancy identified 100%; raster-footprint diagnostics 100%; root-cause isolation 0%; production correction 0%; focused verification 0%.

## DEV-762 — Correct nested-use lime assertion and expose pixel values (2026-12-24)

- **Evidence:** latest user output reports the expected lime pixel `[6,3]` as `color.NRGBA{R:0,G:255,B:0,A:255}`. The test predicate incorrectly required both `G > 220` and `R > 220`, which rejects actual lime green. This is a test-oracle defect, not a renderer failure for that pixel.
- **Change:** corrected the lime predicate to require `R < 40`, and added NRGBA values to the remaining percentage/transform assertion failures. Kept all tests in `use_test.go`.
- **Commit:** `5f1a41ce752bc6edf33601b1c951336ae88383b3`.
- **Validation:** not run here; no claim of test success. CI ignored.
- **Next:** run the three focused tests on latest `main`. The lime case should now progress to its outside-viewport assertions; blue and red output will reveal actual pixel values. Only then decide whether a production rendering fix is required.
- **Status:** lime oracle corrected 100%; percentage and transform diagnosis pending; production code correction pending.
- **Progress:** user evidence analyzed 100%; lime predicate correction 100%; remaining raster root cause 0%; focused verification 0%.

## DEV-763 — Nested-use analytical bounds oracles (2026-12-24)

- Added independent analytical geometry expectations to the existing percentage-sized and transformed nested-use tests.
- Expected percentage case bounds: [6,3.6]-[14,8.4]. Expected transformed case bounds: [7,3]-[9,5].
- Purpose: distinguish errors in geometry/transform composition from errors introduced later by viewport clipping or rasterization. The outer use references an inner use, so its width/height do not override the inner Symbol viewport.
- Commit: 8838d5340d600202986abf8d42a4e43669772009.
- Validation: not run in this remote editing workflow; no test pass claimed. CI ignored.
- Next acceptance: run the three nested-use tests with -v on current main; compare analytical bounds and logged raster footprints before modifying production code.
- Status: analytical assertions authored; focused validation pending.
- Progress: percentage geometry oracle 100%; transform geometry oracle 100%; production correction 0%; focused validation 0%.


## DEV-764 — Nested-use pixel sampling and transform diagnostics (2026-12-24)

- Percentage viewport test: updated pixel-center samples to match continuous bounds [6,3.6]-[14,8.4] and observed raster footprint (6,4)-(14,8). y=3 is outside and y=7 is inside; this was a test-oracle error, not a renderer defect.
- Lime scan now reads RGBAAt directly because the supplied output combined a false scan result with opaque lime at the same sample coordinates, which cannot occur with the current predicate. This also checks whether the reported run used the latest source.
- Transform test now logs the outer and inner use transform matrices. Raster footprint (6,3)-(8,5) differs from analytical bounds [7,3]-[9,5]; root cause remains open pending the new matrix trace.
- Commit: 3970362aa696147c69b459bf0e9a5a7aa76da137.
- Validation: not run remotely; no pass claimed. CI ignored.
- Next acceptance: run the three focused tests and inspect transform matrices; then fix the exact matrix composition path if the mismatch reproduces.
- Progress: percentage pixel oracle corrected 100%; lime scan made deterministic 100%; transform diagnosis instrumentation 100%; production correction 0%; focused validation pending.


## DEV-765 — Nested-use affine fixture corrections (2026-12-24)

The latest user run exposed edge-sampling errors in the new regression fixtures rather than enough evidence for a production renderer patch:

- For `translate(1 0)` on the outer use, `translate(8 2)` placement, and inner `rotate(90)`, the resulting symbol footprint is [6,8]×[3,5]. Updated expected geometry and sample points accordingly.
- Rotate/skew percentage fixture samples moved away from fractional antialiased edges; edge alpha values such as 0x50/0x63 are not evidence of incorrect fill opacity or leakage.
- Nested percentage symbol viewport is 8×4.8. y=7 is inside and y=8 touches the antialiased lower edge; outside sampling now uses y=9.
- No production code changed. Commits: 86b0875f7cac23f89a67c4bea8ea518d25cc2506; b32fc3677162e3742a07b5a1764ddf4cf96c927d.
- Validation pending on user's local Go toolchain; no pass claimed. CI ignored.


## DEV-766 — Resolve percentage geometry without adding viewBox origin (2026-12-24)

- **Failure:** `TestUsePercentagePositionComposesWithNestedSVGTransform` paints no red pixels at the expected nested-viewport coordinates.
- **Root cause:** `svgViewportCoordinate` converted percentages against the active viewport and then added the active viewBox minX/minY. The viewBox origin is already represented by the viewport mapping matrix; adding it to geometry coordinates double-counts the translation.
- **Change:** Removed the origin addition from the shared percentage-coordinate resolver. This applies consistently to geometry properties routed through the helper, including `<use>` x/y and shape/image coordinates.
- **Commit:** `ad7db1d0ea1c92a52b87a24c396860c30cfc22cf`.
- **Validation:** No Go tests executed in the remote GitHub editing workflow; no pass claimed; CI ignored.
- **Next acceptance:** focused nested-SVG percentage-use test, then non-zero-viewBox percentage geometry and Use/viewport regression groups.
- **Status:** production fix committed; local focused verification pending.

## DEV-767 — Reconcile nested-use transform work and establish current validation gate (2026-12-24)

- **Main-source audit:** reviewed the current `use_test.go` regressions and corresponding `engine.go` paths after DEV-737–DEV-766. Active work spans (1) host `<use>` transform ownership, (2) referenced SVG/Symbol viewport mapping, (3) percentage lengths in the active user coordinate system, (4) analytical geometry bounds versus raster clipping, and (5) Context Paint sampling CTMs.
- **Current source invariants:** `svgViewportCoordinate` resolves percentage lengths against the active viewport extent without adding viewBox minima a second time; the viewBox transform owns that translation. Nested viewport clipping must intersect geometry in the same coordinate space as the geometry bounds. Symbol painted bounds must not be expanded to the entire instance viewport. Context-paint sampling CTM remains distinct from the full geometry/object-bounds frame.
- **Test organization:** keep nested-use, symbol viewport, affine composition, percentage, and context-paint regressions in `use_test.go`; do not add another test file for these cases.
- **Validation status:** all DEV-737–DEV-766 source changes remain **runtime-unverified** in this workflow. Reported package failure counts are not treated as resolved by source inspection, and no test pass is claimed. CI remains ignored.
- **Next acceptance sequence:** run the focused nested-use group on the synchronized `main` checkout, starting with `TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder`, `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`, `TestUsePercentagePositionComposesWithNestedSVGTransform`, `TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects`, `TestNonCommutingAffineUseMatchesDirectNestedSVGEffects`, and `TestUseCSSDimensionsDoNotOverrideNestedUseViewport`. Then run the full `use_test.go` group and adjacent viewport/clip/paint-server tests. If a focused case fails, use its current diagnostics to isolate the first divergent frame before changing production matrices.
- **Progress:** source audit 100%; targeted regression coverage authored 100%; local execution 0%; SVG conformance acceptance pending.

## DEV-768 — Isolate three-level Use viewport leakage and Mask CSS-math placement (2026-12-24)

- **User failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` reports 1,508 differing pixels (first unexpected red pixel at 22,10); `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` reports 982 differing pixels (first differing edge pixel at 40,2); `TestUseUserSpaceOnUseMaskResolvesCSSMathXY` reports navy at (7,5) where the literal-coordinate reference is transparent.
- **Source audit:** `renderNodeContent` scopes nested SVG viewport width/height and viewBox origin with `budget.pushViewport` and defers restoration; the `<use>` branch separately scopes the referenced instance's containing viewport. Do not change shared viewport stack semantics without isolating whether the mismatch belongs to the first referenced instance, the sibling instance, or affine clipping/compositing.
- **Diagnostic change in `use_test.go`:** the three-level non-affine regression now rerenders each outer `<use>` instance independently and reports which half diverges. The Mask regression now compares CSS-math and literal x/y resolution and compares the ordinary `<use>` placement matrix against the Mask supplemental placement matrix before pixel comparison.
- **Test organization:** diagnostics remain in the existing `use_test.go`; no new test file.
- **Production change:** none in this step. The three failures do not yet identify a safe production patch; changing viewBox origin arithmetic again would risk regressing the DEV-766 correction.
- **Validation:** no Go execution is available in this remote GitHub editing workflow. Diagnostics are committed but not run; no test pass is claimed. CI ignored.
- **Next acceptance:** run the three named tests on the latest `main`. For the viewport case, use the per-instance results to identify whether the first instance or sibling restoration fails. For the affine case, capture its mismatch extent and compare the same isolated variants. For the Mask case, first check whether the new coordinate/matrix diagnostic fails; if it passes, inspect Mask region/content matrix composition and the first differing coverage pixel rather than changing CSS math parsing speculatively.
- **Progress:** source-path audit 100%; first/sibling isolation instrumentation 100%; render-vs-mask placement instrumentation 100%; production root cause 0%; focused runtime validation 0%; SVG conformance acceptance pending.

## DEV-769 — Correct filtered nested-SVG viewport regression fixture (2026-12-24)

- **User failure:** `TestUseReferencedFilteredNestedSVGDefersViewportClipPerInstance` reports premultiplied `RGBA(9,0,0,9)` at the first instance's post-filter tail sample.
- **Root-cause classification:** the test fixture explicitly set `overflow="visible"` while simultaneously requiring pixels outside the nested SVG viewport to be transparent. Those expectations conflict: visible overflow must not apply the viewport clip. The low red channel is also not evidence of a lost tail: Go's `image.RGBA` stores premultiplied channels, so a faint red tail legitimately has `R == A == 9`.
- **Test correction in existing `filter_test.go`:** remove the contradictory visible-overflow declaration, retaining the default clipped nested viewport. The fixture now tests the intended sequence: include out-of-viewport source pixels in SourceGraphic, run the blur, then apply the nested viewport clip to the filter result separately for each use instance. Validate a nonzero, non-opaque red tail using premultiplied-channel invariants rather than an arbitrary `R >= 180` threshold. Preserve the assertions for no outside-viewport leakage, no cross-instance gap leakage, and no state leakage into the unfiltered sibling.
- **Production renderer:** unchanged; the reported pixel alone does not justify a renderer patch. `applySVGFilter` already defers the nested SVG viewport clip while rendering SourceGraphic and applies the original nested viewport clipping to the filter output.
- **Test organization:** update the existing `filter_test.go`; no new test file.
- **Validation:** remote GitHub editing environment cannot execute Go tests. The corrected regression is committed but unrun; no pass is claimed. CI ignored.
- **Next acceptance:** run `go test -run '^TestUseReferencedFilteredNestedSVGDefersViewportClipPerInstance$' -count=1 -timeout=60s -v .` on current `main`. If a failure remains, use the next pixel assertion to distinguish filter-source clipping, output viewport clipping, and per-instance state leakage.
- **Progress:** fixture/spec consistency audit 100%; premultiplied-alpha assertion correction 100%; production code change 0% (not indicated by current evidence); focused runtime validation 0%; clause acceptance pending.

## DEV-770 — Referenced SVG root viewport and painted-geometry bounds (2026-12-24)

- **User failure:** `TestUseReferencedSVGOverflowInitialAndUnsetRemainVisible` exposes two classes of bounds mismatch. Several clipped cases return the full referenced viewport `(10,0)-(20,10)` instead of clipped painted geometry `(18,0)-(20,10)`; other cases return unclipped descendant geometry `(18,0)-(24,10)` where computed overflow should clip at x=20.
- **Production fix:** `svgSubtreeHasClippedNestedViewport` now treats the referenced root `<svg>` as a clipped viewport too. `nodeGeometryBoundsWithViewport` has already mapped descendant geometry and intersected it with that root viewport. Previously excluding the root caused `nodeGeometryBoundsForUseInstance` to union the viewport rectangle back into painted geometry bounds, incorrectly expanding the result to x=10.
- **Focused diagnostics:** the existing `engine_viewport_test.go` assertion now reports the authored/computed overflow value, var() substitution error, root clipping decision, and subtree clipping decision when a case fails. This separates cascade/custom-property resolution from the geometry-bound union regression.
- **Test organization:** all changes remain in `engine.go` and the existing `engine_viewport_test.go`; no new test file.
- **Remaining cases:** inherited/var()/revert-layer hidden cases that still produce x=24 need runtime diagnostics before modifying the overflow cascade. Do not change CSS inheritance semantics speculatively; overflow and custom properties have different inheritance rules.
- **Validation:** Go tests have not been run in the remote GitHub editing workflow. The source fix and diagnostics are committed but unverified; no pass is claimed. CI ignored.
- **Next acceptance:** run `go test -run '^TestUseReferencedSVGOverflowInitialAndUnsetRemainVisible$' -count=1 -timeout=60s -v .`; inspect the new overflow diagnostics for any remaining x=24 cases, then run adjacent referenced-SVG overflow and `<use>` geometry-bound tests.
- **Progress:** root viewport/geometry union fix 100% code-complete; cascade diagnosis instrumentation 100%; runtime verification 0%; full SVG overflow conformance pending.

## DEV-771 — Referenced SVG preserveAspectRatio cascade (2026-12-24)

- **User failure:** `TestUseReferencedSVGPreserveAspectRatioCascade` showed that stylesheet, inline style, and `!important` declarations were ignored; viewport mapping always used the raw XML `preserveAspectRatio` attribute.
- **Root cause:** `computedPreserveAspectRatio` explicitly bypassed `styleProperty`, despite the renderer's CSS cascade tests requiring the normalized `preserveaspectratio` property to participate. The property was also absent from the supported CSS-property whitelist.
- **Fix:** route computed preserveAspectRatio through `styleProperty`; add it to the CSS property whitelist; preserve XML attribute lookup through the existing camel-case mapping; resolve `var()` values; treat `initial`, `unset`, `inherit`, and `revert` as the initial mapping for this non-inherited property (author/user/UA origin limitations remain as documented in the cascade engine).
- **Scope:** `engine.go` only; no new test file. Existing `engine_viewport_test.go` cases already cover presentation-attribute vs stylesheet, inline vs normal stylesheet, and important stylesheet vs normal inline.
- **Commits:** `438fe264` (cascade integration), `15fe6886` (CSS-wide values and variables).
- **Validation:** Go tests have not been executed in the remote editing workflow. The change is committed but unverified; no pass is claimed. CI ignored.
- **Next acceptance:** `go test -run '^TestUseReferencedSVGPreserveAspectRatioCascade$' -count=1 -timeout=60s -v .`, followed by `TestUseReferencedSVGPreserveAspectRatioEdgeAlignment`, `TestUseReferencedSVGPreserveAspectRatioNoneIgnoresMeetOrSlice`, and referenced nested-SVG viewport mapping regressions.
- **Progress:** cascade implementation 100% code-complete; focused runtime verification 0%; SVG viewport alignment coverage remains pending.

## DEV-772 — `<use>` instance ClipPath coordinate frame vs x/y placement (2026-12-24)

- **User failure:** `TestUseReferencedSVGSliceOverflowIntersectsInstanceClipPath` failed both hidden and visible overflow variants at an interior pixel; the visible variant also lost the expected slice-overflow pixel. Both failures were consistent with the host `userSpaceOnUse` ClipPath being translated a second time by the `<use>` x/y placement.
- **Root cause:** the `renderNode` ClipPath branch composed `usePlacement` into `clipBase` after the host transform. The referenced shadow-tree geometry already receives `<use>` x/y during its own instance rendering, while the independently authored host ClipPath coordinates are already expressed in the referencing element's current user coordinate system. Adding x/y to the clip matrix shifted the clip away from the instance.
- **Fix:** remove the extra `usePlacement` multiplication from the `userSpaceOnUse` ClipPath base. Keep the host transform in `clipBase`; leave `<use>` x/y placement on the shadow-tree geometry path. This restores the intended intersection of referenced SVG viewport overflow and the host instance clip.
- **Regression:** existing `engine_viewport_test.go` test covers both `overflow=hidden` (slice overflow clipped) and `overflow=visible` (slice overflow admitted only within the host ClipPath), plus an interior pixel and an exterior pixel. No new test file.
- **Commit:** `3bf8b2896d1c76645312c32084d018d2cb747445`.
- **Validation:** Go tests have not been run in the remote GitHub editing workflow; code is committed but unverified. No pass claimed. CI ignored.
- **Next acceptance:** `go test -run '^TestUseReferencedSVGSliceOverflowIntersectsInstanceClipPath$' -count=1 -timeout=60s -v .`; then run `TestUseReferencedSVGYMaxSliceVisibleOverflowIntersectsInstanceClip`, `TestTransformedReferencedSVGSliceOverflowIntersectsUseClipPath`, and adjacent `userSpaceOnUse` ClipPath-on-use tests to check transform and nested viewport interactions.
- **Progress:** clip coordinate-frame correction 100% code-complete; focused runtime verification 0%; broader use/ClipPath coordinate conformance pending.

## DEV-773 — Restore the host viewport for `<use>` ClipPath rasterization (2026-12-24)

- **User failure:** `TestUseReferencedSVGYMaxSliceVisibleOverflowIntersectsInstanceClip` reported that the visible-overflow pixels `(26,1)` and `(26,3)` were absent, although the test's unclipped control confirms that the referenced `xMidYMax slice` SVG paints those pixels.
- **Failure localization:** the target content paints correctly without the host ClipPath, so this case is in the host ClipPath intersection path rather than the referenced SVG's yMax slice mapping itself. The host clip rectangle is authored in the outer viewport (`x=24..44`, `y=0..4`); the referenced SVG's yMax slice mapping must not change that coordinate frame.
- **Change:** capture the host viewport dimensions and origin before rendering the clipped target layer. Before resolving the ClipPath transform and rasterizing its geometry, explicitly push that captured host viewport back onto the render budget. This keeps percentage lengths, transform-box/view-box context, and nested resource traversal for the clip resource anchored to the referencing element's viewport even when the target render traverses a nested SVG viewport.
- **Previous invariant retained:** DEV-772's removal of the second `<use>` x/y translation from the host `userSpaceOnUse` ClipPath matrix remains in place. The clip resource is not translated by the referenced target's yMax slice mapping or by the use placement.
- **Regression:** existing `engine_viewport_test.go` test already covers the clipped yMax-slice case and an unclipped control. No new test file.
- **Commits:** `2eb1a5b6369d94e22a4270f53a0fa13c0ec91036` (host viewport restoration); `2ec2c90fde190ce62bbca00e5dc215390f4e89d2` (capture the viewport origin before target rendering).
- **Validation:** Go tests have not been run in the remote GitHub editing workflow; code is committed but unverified. No pass claimed. CI ignored.
- **Next acceptance:** `go test -run '^TestUseReferencedSVGYMaxSliceVisibleOverflowIntersectsInstanceClip$' -count=1 -timeout=60s -v .`; then rerun `TestUseReferencedSVGSliceOverflowIntersectsInstanceClipPath`, `TestUseReferencedSVGSliceOverflowIntersectsInstanceClip`, and transformed-ancestor ClipPath cases to ensure the host viewport snapshot does not alter clip transform composition.
- **Progress:** host viewport snapshot implementation 100% code-complete; focused runtime verification 0%; broader ClipPath/viewport conformance pending.

## DEV-774 — `<use>` of `<symbol>` objectBoundingBox reference frame (2026-12-24)

- **User failure:** `TestUseSymbolObjectBoundingBoxClipPathWithVisibleOverflow` painted teal at `(17,10)`, outside the expected half-width objectBoundingBox clip.
- **Root cause:** the `objectBoundingBox` ClipPath branch measured the `<use>` host using descendant geometry bounds. For a `<use>` instance of a `<symbol>`, those bounds included an `overflow="visible"` child extending beyond the symbol's 10×10 instance viewport. The resulting objectBoundingBox was widened to the overflow extent, incorrectly widening the half-width clip.
- **Fix:** when a `<use>` directly references a `<symbol>`, derive the ClipPath objectBoundingBox from the concrete symbol instance viewport (including the `<use>` width/height overrides and x/y placement), not from overflow-visible descendant paint. Other `<use>` targets retain the existing geometry-bounds path. Host transform remains composed by `clipBase`; the viewport rectangle is expressed in host user space and is not pre-transformed a second time.
- **Regression:** existing `engine_viewport_test.go` test asserts an inside pixel at `(12,10)` and transparent pixels at `(17,10)` and `(22,10)`. No new test file.
- **Commit:** `b0bbb2ea79b22fb94977804cdd394854b3f5a3d2`.
- **Validation:** Go tests have not been run in the remote GitHub editing workflow; code is committed but unverified. No pass claimed. CI ignored.
- **Next acceptance:** `go test -run '^TestUseSymbolObjectBoundingBoxClipPathWithVisibleOverflow$' -count=1 -timeout=60s -v .`; then rerun `TestUseReferencedSVGSliceOverflowIntersectsInstanceClipPath`, `TestUseReferencedSVGYMaxSliceVisibleOverflowIntersectsInstanceClip`, and transformed/nested objectBoundingBox ClipPath tests.
- **Progress:** symbol viewport reference-box implementation 100% code-complete; focused runtime verification 0%; broader objectBoundingBox/use conformance pending.

## DEV-775 — Diagnose `<use>` referenced-SVG bounds mismatch (2026-12-24)

- **User failure:** `TestUseViewportOverflowAndRootPercentageSibling/meet_default_overflow` reports Use bounds min `(44.5367,31.2206)` versus explicit nested-SVG bounds min `(46.1510,35.9088)`; the other three meet/slice overflow variants pass, as do rendered-image comparisons in the reported failing subtest up to the earlier bounds assertion.
- **Current assessment:** this is an analytical geometry-bounds mismatch isolated to the default-overflow + meet case. The visible-overflow and slice controls passing argue against changing shared viewport mapping or root percentage basis without more evidence. No renderer behavior change is made in this step.
- **Diagnostic change:** on this assertion failure, the existing test now logs each top-level child's independently measured bounds for both the `<use>` source and explicit nested-`<svg>` reference. This identifies whether the extra extent comes from `<defs>`, the transformed instance group, or the root percentage sibling. No new test file.
- **Commit:** `9a905bf83dc028f309eef65aee7552a282d11a2d`.
- **Validation:** not run by the remote editing workflow; diagnostic output is pending. No pass claimed. CI ignored.
- **Next acceptance:** rerun `go test -run '^TestUseViewportOverflowAndRootPercentageSibling$' -count=1 -timeout=60s -v .` and provide the new top-level bounds logs. Use those component bounds to fix only the incorrect contribution, then rerun the complete test and the three passing subtests as regressions.
- **Progress:** failure localization instrumentation 100% code-complete; root-cause confirmation and production fix pending.


## DEV-776 — `preserveAspectRatio` XML 属性大小写边界回归（2026-12-24）

- **覆盖目标：** 明确区分 SVG XML 属性名 `preserveAspectRatio` 与非规范的小写拼写 `preserveaspectratio`。XML 属性名区分大小写；只有规范拼写参与 SVG viewport 对齐计算。
- **变更：** 在既有 `viewbox_parser_test.go` 的 `TestPreserveAspectRatioIsAnAttributeNotACSSProperty` 表格中增加小写属性负向场景。小写属性必须被忽略并回退到初始值 `xMidYMid meet`；保留已有的“有效 XML 属性优先于 style 声明”“CSS 声明不能单独设置该属性”“无效 XML 属性回退初始值”场景。
- **生产代码：** 本项不改生产代码。当前 `computedPreserveAspectRatio` 只读取精确的 `preserveAspectRatio` 键，符合 XML 大小写规则；本回归用于锁定该协议边界，避免未来 CSS 属性归一化逻辑误改 XML 属性名。
- **测试组织：** 复用 `viewbox_parser_test.go`，不新增测试文件。
- **验证：** 远程 GitHub 编辑环境未执行 Go 测试；不宣称通过。CI 结果忽略。
- **下一步验收：** `go test -run '^TestPreserveAspectRatioIsAnAttributeNotACSSProperty$' -count=1 -timeout=60s -v .`，随后运行 `go test -run '^(TestPreserveAspectRatioIsAnAttributeNotACSSProperty|TestNestedSVGViewportMatrixPreserveAspectRatioMeetAlignment|TestNestedSVGViewportMatrixPreserveAspectRatioSliceAlignment|TestNestedSVGViewportMatrixPreserveAspectRatioNoneIgnoresMeetOrSlice)$' -count=1 -timeout=60s -v .`。
- **进度：** 规范边界核对 100%；回归用例 100%；生产实现复核 100%；本地运行验证 0%；整体 75%（待执行验收）。


## DEV-777 — 修复 renderNode objectBoundingBox 分支编译错误（2026-12-24）

- **用户反馈：** `go test ./...` 在编译阶段失败，`engine.go:13037/13040/13053` 报告 `undefined: err`。
- **根因：** `renderNode` 的 `clipPathUnits="objectBoundingBox"` 分支对 `nodeGeometryBoundsWithViewport` 与 `multiplyFiniteMatrices` 使用赋值形式 `..., err = ...`，但该分支作用域没有声明 `err`。之前的 `transformErr` 是独立变量，不能替代该错误变量。
- **修复：** 在 `var bounds floatBounds` 后声明 `var err error`，让 bounds 计算和有限矩阵乘法共用该局部错误变量；不改变分支算法、矩阵组合顺序或错误处理策略。
- **提交：** `36a6dd8f8dd64ddc04a7f2676b205990b064db06`，直接提交 `main`。
- **验证：** 远程 GitHub 编辑环境未执行 Go 编译或测试；尚不能宣称构建通过。按用户要求忽略 CI 结果。
- **验收命令：** `go test ./... -json -timeout=300s`；若编译通过，再针对 `TestUseSymbolObjectBoundingBoxClipPathWithVisibleOverflow` 及相关 objectBoundingBox/use/clipPath 用例做定向回归。
- **进度：** 根因定位 100%；代码修复 100%；本地编译验证 0%；整体 75%。


## DEV-778 — 修复 objectBoundingBox 分支错误变量作用域与 pattern 未使用变量（2026-12-24）

- **用户反馈：** 全量测试在编译阶段失败：`engine.go` 三处 `undefined: err`，以及 `pattern.go` 中 `viewportOriginX/Y` 声明未使用。
- **处理：** `engine.go` 不再依赖跨分支复用的 `err`。几何 bounds 计算改用局部 `geometryBounds, boundsErr := ...`，矩阵组合改用 `composedClipBase, matrixErr := ...`，成功后分别赋回原变量；随后删除此前临时增加但已不再需要的 `var err error`。这样错误变量与产生它的操作处于同一词法作用域，避免再次出现 undefined/unused。
- **pattern.go：** 删除 `sampleWithContext` 中未被后续逻辑使用的 `viewportOriginX/Y` 初始声明。context paint 分支仍保留从 `contextStyle` 读取 origin 的逻辑；百分比 pattern 坐标仍按当前用户坐标系零点解析，不改变坐标语义。
- **提交：** engine 作用域修复 `c22fcd2bd06f4c9302a0d9488c5824574850de44`；engine 清理 `74826e6449353dcfb5337bfd45333be4ee5c7c34`；pattern 清理 `4516ee60bcb5d3c0331b911ca14091400dad6e20`。均直接进入 `main`。
- **验证：** 未在远程编辑环境执行 Go 编译或测试，尚无通过结论。用户下一次运行 `go test ./... -json -timeout=300s` 可确认这三个编译错误是否消失。
- **进度：** 三处编译错误的代码修复 100%；本地编译验证 0%；DEV-778 暂按 75% 记录。


## DEV-779 — 清理 Pattern context viewport 残留引用并核验 main 当前源码（2026-12-24）

- **用户反馈：** 编译仍报告 `engine.go` 中 `err` 未定义，以及 `pattern.go` 中 `viewportOriginX/Y` 声明未使用。
- **核验发现：** 当前 `main` 的 `engine.go` 已不是报错日志对应的旧代码：几何边界调用使用 `geometryBounds, boundsErr := ...`，矩阵组合使用 `composedClipBase, matrixErr := ...`，源码中不再有这三处 `err` 赋值。当前 `pattern.go` 已删除 origin 的初始声明，但遗留了 contextStyle 分支的两条 origin 赋值，且后续不读取它们。
- **本轮修复：** 删除 `pattern.go` 中两条无效 origin 赋值，并修正过时注释。viewport width/height 仍从 context paint host 取得；transform-origin 的参考框仍从共享 budget 计算，不改变现有坐标解析路径。
- **提交：** `de897072b8f505d76dceefe52ccea3da4794a51f`，直接进入 `main`。
- **源码复核：** 本轮再次读取 `main` 的两个文件，确认 `engine.go` 采用局部短声明，`pattern.go` 不再声明或引用未使用的 viewport origin 局部变量。
- **验证限制：** 远程文件编辑环境不能运行 `go test`；没有声称构建通过。用户日志中的 engine 代码与当前 `main` 已不同，若再次出现同样行号，需核对测试执行的 commit/工作区是否已同步到最新 `main`。
- **验收：** `go test ./... -json -timeout=300s`。若错误仍出现，请同时提供 `git rev-parse HEAD` 与 `git status --short`，用于确认测试快照。
- **进度：** 源码修复 100%；源码复核 100%；Go 编译验证 0%。


## DEV-785 — 交错 SVG 引用链在 Filter 光栅分配前优先报告共享深度溢出（2026-12-24）

- **失败用例：** `TestAlternatingSVGReferenceChainUsesSharedDepthLimit`。52 层交错引用链实际返回 `allocate SVG filter intermediate raster: temporary rendering surfaces exceed pixel budget`，但预期为 `ErrDocumentTooComplex`。
- **根因定位：** Filter 在进入自身引用作用域后，会先为 Filter invocation 分配中间光栅，再渲染 `SourceGraphic`。当当前共享引用深度已经到达上限、而 SourceGraphic 的 fill/stroke 仍会继续进入 contextual Pattern 时，Filter 光栅分配可能先耗尽临时像素预算，从而遮蔽后续 Pattern 边应报告的结构复杂度错误。
- **修复：** 在 Filter 引用作用域建立后、后续 Filter 光栅分配之前，检查当前共享引用深度；若已到上限且当前图形的 fill 或 stroke 指向有效 Pattern，则立即返回 `ErrDocumentTooComplex`。不改变一般 Filter 光栅预算、不放宽深度上限，也不把普通像素预算错误统一转换成结构复杂度错误。
- **测试组织：** 复用 `engine_viewport_test.go` 中已有的跨类型引用链集成测试，不新增测试文件。
- **提交：** `592a4c5d586b664b1dbae3a7a0d0df6532c1023b`，直接提交 `main`。
- **验证：** 远程 GitHub 编辑环境无法执行 Go 测试；本项尚未运行验收，不宣称通过。CI 结果忽略。
- **验收命令：** `go test -count=1 -run='^TestAlternatingSVGReferenceChainUsesSharedDepthLimit$' -v -parallel=1 -timeout=1m .`；随后运行 `go test -count=1 -run='^(TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestSVGReferenceScopesUnwindAtEveryFailureDepth)$' -v -parallel=1 -timeout=1m .`。
- **进度：** 根因定位 100%；代码修复 100%；现有集成回归复用 100%；本地 Go 测试验证 0%；整体 75%（待用户运行验收）。
- **下一步：** 若该用例通过，继续检查其他 Filter primitive / feImage 引用路径是否也存在“中间资源分配先于嵌套引用深度检查”的错误优先级问题；保持共享深度计数统一，并为每类资源建立边界测试。


## DEV-786 — 修正非直径共线椭圆弧的切线退化捷径（2026-12-24）

- **失败用例：** `TestArcEndpointTangentsAreRotationCovariant`。基础水平弦的切线错误地退化为单位垂直向量；旋转 90° 后，因浮点舍入使局部次轴分量不再精确为零，未走相同捷径，得到非协变的切线向量。
- **根因：** `arcEndpointTangents` 的“次轴弦分量为零”分支把所有共线弦都当作椭圆直径。该假设不成立：只有沿椭圆主轴且弦半长等于修正后的主轴半径时，端点才是该分支所描述的直径端点。对于本用例，半弦长为 5、主轴半径为 8，弦并非直径，必须继续走一般椭圆中心与导数计算。
- **修复：** 收紧 `ypn == 0` 快捷分支，增加 `math.Abs(xpn) == rxn` 条件；仅在归一化主轴弦确实达到修正半径时使用直径特例。一般共线但非直径的弧保留原有通用计算路径。另一个“次轴半径下溢且弦为次轴直径”的特例未改动。
- **测试组织：** 复用 `path_parser_test.go` 中已有旋转协变测试，不新增测试文件。
- **提交：** `5bca0f6b5e5ea8b5fe1d250f5421f8fdc7c306c1`，直接提交 `main`。
- **验证：** 远程 GitHub 编辑环境不能执行 Go 测试；本项尚未运行验收，不宣称通过。CI 结果忽略。
- **验收命令：** `go test -count=1 -run='^(TestArcEndpointTangentsAreRotationCovariant|TestArcEndpointTangentsDistinguishLargeArcSelection)$' -v -parallel=1 -timeout=1m .`。
- **进度：** 根因定位 100%；修复 100%；现有回归复用 100%；本地 Go 测试验证 0%；整体 75%（待用户运行验收）。
- **后续：** 扩展旋转协变覆盖到非零起点、非圆弧半径、不同 sweep/large-arc 组合，并检查其他弧端点退化捷径是否使用了同样过宽的几何前提。


## DEV-787 — 修复极端椭圆弧 Marker 切线的端点方向反转（2026-12-24）

- **失败用例：** `TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds`。在最小正规数、次正规数、深次正规数、最小正次正规数及归一化比值舍入为零的场景中，四组 largeArc/sweep 组合的端点切线均出现方向点积 -1，表现为方向完全反转。
- **根因：** `arcEndpointTangents` 的极端半径比专用分支在椭圆空间中直接使用 start-minus-end 的半弦分量构造端点参数向量；该分支的导数方向约定与端点前进方向相反。普通归一化路径没有进入该分支，因此只在次正规比值阈值附近暴露。
- **修复：** 仅在 `arcEndpointTangents` 的极端半径比专用分支中，将椭圆空间半弦比值改为 `-xp/rxCorrected`、`-yp/ryCorrected`，使起点/终点参数向量与 start→end 的端点方向约定一致。保留 sweep 的导数符号处理、largeArc 中心选择、尺度归一化及普通半径路径。
- **回归覆盖：** 复用 `marker_test.go` 已有阈值表格，覆盖正规数、次正规数、深次正规数、最小正次正规数和比值下溢为零，并遍历全部 largeArc/sweep 组合；不新增测试文件。
- **提交：** `36ca78fbe91d853cbcc5cf942b475a7f96caad6d`，直接提交 `main`。
- **验证：** 远程 GitHub 编辑环境不能执行 Go 测试；本项尚未运行验收，不宣称通过。CI 结果忽略。
- **验收命令：** `go test -count=1 -run='^(TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsAfterLogDomainRadiusCorrection|TestArcMarkerTangentsAreInvariantUnderCommonScale)$' -v -parallel=1 -timeout=1m .`。
- **进度：** 根因定位 100%；代码修复 100%；既有阈值回归覆盖复用 100%；本地 Go 测试验证 0%；整体 75%（待用户运行验收）。
- **下一步：** 将阈值测试与正常比例路径、弧段离散结果的端点方向进行交叉核对，重点防止仅 Marker 切线与 Path 实际弧段参数化不一致；检查所有归一化下溢分支的一致性。
