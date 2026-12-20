# SVG clip geometry bounds — active conformance work

## Scope

Continue the SVG 1.1 static conformance inventory on `main`, with clipPath reference-box resolution as the active workstream. Keep related clip regressions consolidated in `image_element_bezier_bounds_test.go`; do not create one file per case.

## L1156 — asymmetric cubic Bézier extrema

- Regression covers interior extrema on both axes, with a closed cubic path.
- Reference-box parity compares `objectBoundingBox` against equivalent `userSpaceOnUse` coordinates derived from analytic cubic derivative roots.
- Retains sibling paint-isolation coverage and antialias coverage.
- The parity fixture intentionally avoids applying the same numeric transform to normalized and user-space coordinates, since those transforms operate in different coordinate spaces.
- Evidence status: test authored; not executed locally in this workflow.

## L1157 — mixed cubic and quadratic path extrema

- Added a compound path containing one cubic and one quadratic segment.
- Computes each segment's analytic extrema and unions them to form the path reference box.
- Fixture verifies that the quadratic segment extends the combined box on distinct axes.
- Compares normalized object-bounding-box clipping with equivalent user-space clipping and checks sibling isolation.
- Evidence status: test authored; not executed locally in this workflow.

## L1158 — nested transforms and non-zero viewBox origin

- Added an equivalent-geometry parity case for `objectBoundingBox` and `userSpaceOnUse` clipping.
- The clipped Bézier element is nested under translation, rotation, and non-uniform scale groups.
- The root SVG uses a non-zero, negative viewBox origin so viewport mapping is exercised in addition to the nested current transformation matrix.
- The user-space clip is mapped from the element's local geometric bounds before the common ancestor transforms; the test does not incorrectly apply the same numeric transform to both coordinate-space definitions.
- A following sibling rectangle checks that clipping remains scoped to the clipped element.
- Evidence status: test authored and committed; not executed locally in this workflow.

## L1159 — negative and near-degenerate curve bounds

- Added a compound cubic/quadratic fixture entirely in negative user coordinates; its reference box includes the cubic's interior minimum and the quadratic's interior maximum.
- Added a non-zero but extremely small quadratic height to exercise finite, narrow object-bounding-box mapping without making the geometry exactly degenerate.
- Both cases derive equivalent `userSpaceOnUse` clip coordinates from the local reference box and compare rendered pixels against `objectBoundingBox`.
- The test checks that computed reference-box dimensions are positive and finite before rendering.
- Evidence status: test authored and committed; not executed locally in this workflow. The cases do not yet establish a general parser complexity-limit guarantee.

## L1160 — singular and near-singular affine transforms

- Added consolidated affine-inverse tests in `transform_test.go`.
- Singular zero-axis scales, collinear basis columns, the zero matrix, non-finite translation, and a scale whose reciprocal cannot be represented must be rejected by `newAffineInverse`.
- A near-singular shear with a small but non-zero determinant must remain invertible and round-trip a representative point.
- A highly anisotropic transform checks the independently normalized matrix columns, guarding against a single global normalization scale erasing the smaller axis.
- Evidence status: tests authored and committed; not executed locally in this workflow. This validates the inverse-mapping primitive used by transformed clipping/compositing paths; it is not a full cross-renderer clipPath conformance result.

## L1161 — non-finite and extreme-magnitude path inputs

- Added consolidated parser regressions in `path_parser_test.go` for relative-coordinate overflow across line, horizontal/vertical line, quadratic, cubic, arc, and post-close relative moveto commands.
- These cases use finite numeric operands whose addition to the current point overflows; parsing must fail before invalid derived geometry can reach bounds calculation or rasterization.
- Added rejection checks for textual NaN/Inf/Infinity forms, hexadecimal floating-point syntax, and decimal exponents outside the finite float64 range.
- Existing path and geometry suites already cover token/point budgets, smooth-control reflection overflow, finite extreme Bézier bounds, and unrepresentable spans; the new cases extend command-family coverage rather than claiming those protections are newly implemented here.
- Evidence status: tests authored and committed; not executed locally in this workflow.

## L1162 — singular and near-singular ClipPath rendering

- Added consolidated render-level regressions in `clip_test.go`.
- A singular `scale(0 1)` on ClipPath descendant geometry must collapse the clip to an empty region; the target contributes no pixels, while a following sibling remains fully painted.
- A highly anisotropic but invertible `scale(0.000001 1)` maps a large finite clip rectangle to a visible narrow-axis region; the test checks its interior, excluded exterior, and following sibling paint.
- These cases exercise actual ClipPath mask construction and compositing, not only the affine inverse primitive. They do not yet establish cross-renderer parity for every singular-transform edge case.
- Evidence status: tests authored and committed; not executed locally in this workflow.

## L1163 — unrepresentable objectBoundingBox geometry spans

- Added a render-level regression in `clip_test.go` with a path whose x endpoints are individually finite (`-1e308` and `1e308`) but whose difference overflows float64.
- The target uses `clipPathUnits="objectBoundingBox"`, forcing the derived geometric span into the clip reference-box transform. Rendering must reject the resulting unrepresentable transform with `ErrUnsupportedTransform`, rather than allowing non-finite matrix values into mask rasterization.
- This is a fail-closed boundary test for an unrepresentable reference-box span; it does not claim all large-but-representable geometry is fully conformant.
- Evidence status: test authored and committed; not executed locally in this workflow.

## L1164 — large but representable objectBoundingBox geometry spans

- Added a complementary render-level regression in `clip_test.go` using a geometry x-span around `1e140` at a coordinate origin around `1e150`; both endpoints and the derived span remain finite and representable.
- The root `viewBox` maps this large user-space geometry into a small 20×12 device viewport. An `objectBoundingBox` half-width clip must paint the left interior and leave the right half transparent.
- This verifies that large coordinate magnitude alone is not treated as an unrepresentable span, while keeping the raster target bounded by the requested viewport. It is a focused regression, not a proof of every transform or allocation path.
- Evidence status: test authored and committed; not executed locally in this workflow.



## L1165 — normative clause and robustness-scope reconciliation

- Reconciled the L1163–L1164 tests with SVG 1.1 Second Edition §14.3.2 (`clipPath` / `clipPathUnits`) and §7.7 (`viewBox`).
- Separated normative coordinate semantics from implementation-specific float64 overflow handling, error sentinels, integer conversion, and temporary allocation limits.
- Added explicit open boundaries: degenerate object bounds; transformed/stroked/reference geometry; nested resources; `preserveAspectRatio` variants; integer-coordinate conversion.
- Updated the static clause ledger, feature inventory, and protocol inventory. Evidence remains authored/unverified; no local execution or independent renderer parity is claimed.

## L1166 — degenerate objectBoundingBox target geometry

- Added `TestClipPathObjectBoundingBoxDegenerateTargetBoundsFailClosed` to the existing `clip_test.go` clip group.
- The consolidated table covers zero-width vertical lines, zero-height horizontal lines, and zero-width/zero-height rectangles with visible stroke widths. Each uses an `objectBoundingBox` clip and checks that the degenerate reference box contributes no clipped pixels, while a following sibling remains painted.
- The test requires graceful fail-closed rendering without non-finite transforms or unrelated sibling-state leakage. This is an implementation safety contract for undefined/degenerate reference-box mapping, not a claim that SVG 1.1 mandates a particular diagnostic.
- Evidence status: authored and committed; not executed locally. No renderer parity is claimed.

## L1167 — transformed stroked targets and geometric object bounds

- Added `TestClipPathObjectBoundingBoxStrokeDoesNotExpandReferenceBounds` to the existing `clip_test.go` clip group.
- The fixture applies nested translate/non-uniform-scale transforms to a filled and stroked rectangle, then clips it to the first half of its `objectBoundingBox`.
- It probes the stroke-only region beyond the geometric left edge, the visible clipped interior, the excluded geometric right half, and an independent following sibling.
- The intended invariant is that stroke expansion affects painted pixels but does not expand the geometric reference box used for objectBoundingBox clip mapping.
- Evidence status: authored and committed; not executed locally. The exact sample coordinates and expected antialiasing behavior still require runtime verification.

## L1168 — nested group and use instance reference geometry

- Added `TestClipPathObjectBoundingBoxNestedGroupAndUseBounds` to the existing `clip_test.go` clip group.
- The group case clips a translated group whose object bounds are the union of its painted children; a second child outside the normalized first-half region must be excluded.
- The use case applies the same objectBoundingBox clip to a referenced rectangle instance positioned with `x`/`y`, checking that the visible half follows the instance placement.
- A separate document sibling verifies that clip state does not leak beyond either target.
- Evidence status: authored and committed; not executed locally. Runtime behavior and exact pixel probes remain unverified.

## L1169 — temporary clip surface budget lifecycle

- Added `TestClipTemporarySurfaceBudgetReservationLifecycle` to the existing `clip_test.go` clip group.
- The test covers successful pixel reservation, idempotent release, bounded RGBA allocation with non-zero origin, release after allocation, rejection of an over-budget rectangle, and rejection of negative reservations.
- This is a direct resource-accounting unit test for the shared temporary-surface budget used by clip masks; it does not yet inject allocation failure into a complete render traversal.
- Evidence status: authored and committed; not executed locally.

## L1170 — extreme translated device-coordinate inversion

- Added `TestClipAffineInverseExtremeTranslatedDeviceCoordinates` to the existing `clip_test.go` clip group.
- The cases invert finite nonsingular affine transforms with very large positive and negative translation origins, including rotated/anisotropic and sheared linear components.
- Probes are constructed from known local coordinates and verify finite inverse results within a tolerance that accounts for float64 spacing at the chosen coordinate magnitudes.
- This directly exercises the inverse mapping used by clip compositing; it does not allocate large raster surfaces or claim full renderer conformance at extreme document coordinates.
- Evidence status: authored and committed; not executed locally.

## L1171 — nested clip allocation failure cleanup

- Added `TestNestedClipTemporarySurfaceBudgetFailureRestoresState` to the existing `clip_test.go` clip group.
- The test deliberately leaves exactly two pixels of temporary-surface budget: the outer and nested clip layers reserve those pixels, then the nested mask allocation must fail with `ErrTemporaryPixelLimit`.
- It verifies both deferred layer releases restore the pre-existing budget baseline, both clip-reference markers are unwound, and a retry with the same SVG node tree succeeds after synthetic budget pressure is cleared.
- This complements the existing descendant-render-error test by forcing the error specifically between nested layer and mask allocations.
- Evidence status: authored and committed; not executed locally.

## L1172 — extreme user coordinates in a bounded viewport

- Added `TestClipExtremeViewBoxCoordinatesStayWithinViewportSurface` to the existing `clip_test.go` clip group.
- The fixture renders a full SVG document with a very large positive viewBox origin and finite extents into an ordinary 8×4 destination.
- It verifies the left half of a clipped target remains painted, the excluded half stays transparent, and an unclipped sibling remains visible within the same viewport.
- It also checks that all temporary clip surfaces are released after the complete render.
- This exercises the root viewport mapping, clip geometry mapping, and final compositing together without allocating a surface proportional to the user-space coordinate magnitude.
- Evidence status: authored and committed; not executed locally.

## L1173 — nested clip cycle termination and sibling reuse

- Added `TestNestedClipReferenceCycleDoesNotLeakIntoSiblingReuse` to the existing `clip_test.go` clip group.
- The first traversal creates an outer → inner → outer clip reference cycle and verifies fail-closed output, no leaked active-reference markers, and complete temporary-surface release.
- The test then replaces only the inner definition with a valid clip and renders the same target with the same outer reference state, verifying that a later sibling/reuse is not poisoned by the rejected cycle.
- Source audit confirms `renderNode` checks active clip references before descending, checks the combined use/clip depth before entering a new reference, and defers the clip marker and temporary-layer releases across all error exits.
- Evidence status: authored and committed; not executed locally. This is a cycle/unwind case, not yet an exact maximum-depth boundary test.

## L1174 — negative extreme origins and mixed-sign transforms

- Added `TestClipNegativeExtremeViewBoxWithMixedSignTransforms` to the existing `clip_test.go` clip group.
- The fixture maps a large negative viewBox origin into an ordinary 8×4 destination and applies opposite-sign translations to the target and clipPath.
- It checks a pixel inside the transformed intersection, a pixel outside the clip, an unclipped sibling, and complete temporary-surface release.
- Evidence status: authored and committed; not executed locally.

## L1175 — exact combined use/clip reference-depth boundary

- Added `TestClipCombinedReferenceDepthExactBoundary` to `clip_test.go`.
- It seeds 128 active use references and 127 active clip references, then confirms one additional clip reference is accepted at the configured maximum depth.
- Adding one more active clip scope must reject the next reference with `ErrDocumentTooComplex`; the test checks the combined depth, marker cleanup, and temporary-surface accounting.
- This tests the shared cross-kind depth guard rather than separate per-kind limits.
- Evidence status: authored and committed; not executed locally.

## L1176 — actual nested use expansion plus descendant clip depth

- Added `TestNestedUseExpansionReachesCombinedClipReferenceBoundary` to `clip_test.go`.
- The fixture generates a chain of real `<use href="#…">` references ending in a painted rectangle with a descendant `clip-path`.
- A chain with `maxSVGReferenceDepth-1` use scopes must allow the final clip reference at the combined maximum; a chain with `maxSVGReferenceDepth` use scopes must reject that clip reference with `ErrDocumentTooComplex`.
- Both paths verify temporary surface accounting returns to zero; the accepted path also verifies visible output.
- Evidence status: authored and committed; not executed locally.

## L1177 — mixed-sign affine shear pixel intersection

- Added `TestClipMixedSignShearTransformPixelIntersection` to `clip_test.go`.
- The fixture applies a non-axis-aligned affine matrix with positive and negative off-diagonal terms to a target and its clip geometry, then checks a known interior pixel, an excluded pixel, and an unclipped sibling on an 8×8 destination.
- It also verifies temporary clip-surface accounting returns to zero.
- Evidence status: authored and committed; not executed locally.

## L1178 — reuse of clipped definitions across independent use instances

- Added `TestUseInstancesReuseClippedDefinitionWithoutCrossContamination` to `clip_test.go`.
- Two separate `<use>` instances reference one shared clipped definition at different x offsets.
- The test checks the expected blue interior pixels, transparent excluded pixels between and outside instances, and complete temporary-surface release.
- This checks sibling instance isolation at the render output level; deeper cases involving nested use inside the referenced subtree remain open.
- Evidence status: authored and committed; not executed locally.

## L1179 — nested use inside independently clipped instance groups

- Added `TestNestedUseInsideClippedInstancesKeepsIndependentTransforms` to `clip_test.go`.
- Two separately referenced groups each contain a nested `<use>` of the same shape and carry their own clip-path; the outer use instances are placed at different x offsets.
- The test checks both clipped blue pixels, transparent exterior pixels, and temporary-surface release.
- Evidence status: authored and committed; not executed locally.

## L1180 — rotated clip geometry and fractional translation

- Added `TestRotatedClipWithFractionalTranslationPixelEdges` to `clip_test.go`.
- The clipPath combines a 45-degree rotation and fractional translation on an 8×8 viewport.
- It checks a known interior pixel, a distant exterior pixel, an unclipped sibling, and temporary-surface cleanup.
- Evidence status: authored and committed; not executed locally.

## L1181 — distinct affine transforms including reflection

- Added `TestNestedClippedUseInstancesWithDistinctAffineTransforms` to `clip_test.go`.
- Two nested-use instance groups share one shape but have independent local clip paths and transforms; the second group includes a horizontal reflection.
- The test checks expected purple pixels, transparent exterior pixels, and temporary-surface cleanup.
- Evidence status: authored and committed; not executed locally.

## L1182 — fractional clip bounds at pixel-center edges

- Added `TestFractionalClipBoundsAtPixelCenterEdges` to `clip_test.go`.
- The fixture uses a fractional viewBox origin and a user-space clip rectangle whose lower and upper bounds coincide with destination pixel centers.
- It checks inclusive lower-edge and exclusive upper-edge sampling, an unclipped sibling, and temporary-surface cleanup.
- Evidence status: authored and committed; not executed locally.

## L1183 — subpixel clip-edge movement across pixel centers

- Added `TestClipEdgesStraddlingPixelCentersBySubpixelOffsets` to `clip_test.go`.
- Four cases move the lower or upper x edge to 0.01 user units on either side of the sampled pixel center.
- The assertions target geometric inclusion only; they do not claim antialiased edge coverage.
- Evidence status: authored and committed; not executed locally.

## L1184 — nested fractional viewport and transformed clip intersection

- Added `TestNestedFractionalViewportIntersectsTransformedClip` to `clip_test.go`.
- A nested SVG viewport starts at fractional x/y coordinates, maps a 2×2 viewBox into a 4×4 viewport, and clips a translated rectangle with a user-space clip path.
- The test checks an intersection interior, a pixel beyond the nested viewport, an outer sibling, and temporary-surface cleanup.
- Evidence status: authored and committed; not executed locally.

## L1185 — nested viewport clipping on all four sides

- Added `TestNestedViewportFractionalOriginClipsAllFourEdges` to `clip_test.go`.
- The nested viewport has a fractional origin; both child geometry and its user-space clip extend beyond the viewport.
- Four interior edge samples, four exterior samples, an outer sibling, and temporary-surface cleanup are asserted.
- Evidence status: authored and committed; not executed locally.

## L1186 — nested viewport clip allocation failure and retry

- Added `TestNestedViewportClipAllocationFailureRestoresBudgetContext` to `clip_test.go`.
- The fixture enters nested SVG viewport rendering with an active user-space clip while the shared temporary-pixel budget has only one pixel available.
- It asserts allocation rejection, unchanged pixel accounting, restoration of the caller's viewport dimensions/origin, and a successful retry after releasing synthetic pressure.
- Evidence status: authored and committed; not executed locally.

## Next sequence

1. L1187: exercise overflow-hidden and overflow-visible nested viewport behavior with transformed clip geometry, including negative and oversized viewport dimensions as rejected inputs where applicable.
2. L1188: verify malformed nested viewport lengths and non-finite transform inputs fail closed without leaving clip references, viewport context, or temporary surfaces active.
3. Execute focused clip tests and full Go verification when a suitable runner is available; compare normative visual cases against an independent SVG renderer. Keep infrastructure/CI issues non-blocking as requested, but do not record unexecuted tests as passing.


## L1194 — percentage nested viewport geometry under transformed clip reuse

- Added `TestNestedClipSubtreePercentageViewportGeometryAndReuse` and `TestNestedClipSubtreeOmittedAndZeroViewportDimensions` to the existing `clip_test.go`; no new test file was created.
- Covers percentage x/y origins and width/height dimensions, an affine transform on the outer ClipPath, reuse across disjoint red/blue targets, viewport edge exclusions, and an unclipped sibling.
- Omitted dimensions exercise the containing-viewport auto fallback; zero width and zero height each exercise non-rendering.
- Evidence status: **Authored — unverified**; the tests are committed but have not been executed locally.

## Next sequence

1. L1201: combine inherited presentation properties and nested clip references across multiple viewport levels, including explicit overflow overrides.
2. L1202: probe percentage geometry and fractional transforms at nested viewport boundaries with inherited custom properties and transformed descendant clips.
3. Run focused clip tests and full Go verification when a suitable local Go environment is available; retain the explicit infrastructure waiver for GitHub Actions without recording unexecuted tests as passing.

## L1200 — custom-property percentages under fractional viewport transforms

- Added `TestNestedClipSubtreeCustomPropertyPercentagesWithFractionalTransform` to the existing `clip_test.go`.
- Resolves nested SVG x/y/width/height percentages through inherited CSS custom properties, then composes the viewport with a fractional ClipPath translation.
- Reuses the definition on red/blue targets and checks matching alpha masks, color isolation, an outside point, and temporary-surface release.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## L1199 — nested viewport overflow with transformed clip references

- Added `TestNestedClipSubtreeOverflowOverrideAndTransformedReuse` to the existing `clip_test.go`.
- Compares `overflow="hidden"` and `overflow="visible"` on nested SVG viewports under an affine transform on their referenced ClipPaths.
- Verifies transformed placement, clipped versus overflow-painted edges, target-row isolation, and temporary-surface release.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## L1198 — nested viewport custom properties and invalid computed values

- Added `TestNestedClipSubtreeViewportCustomPropertiesAndInvalidComputedValues` to the existing `clip_test.go`.
- Covers inherited/local custom properties for nested viewport x/width/height and missing/cyclic variable fallback.
- Verifies resolved bounds, viewport initial-value fallback, sibling isolation, and temporary-surface release.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## L1197 — nested clip reuse restores caller state

- Added `TestNestedClipSubtreeReuseRestoresCallerReferenceAndViewportState` to the existing `clip_test.go`.
- Reuses a nested-viewport outer ClipPath and descendant ClipPath across separate red/blue targets.
- Verifies caller-owned clip-stack entries, viewport dimensions/origin, temporary pixel reservations, and target isolation after each use.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## L1196 — invalid and negative nested viewport dimensions

- Added `TestNestedClipSubtreeInvalidAndNegativeViewportDimensions` to the existing `clip_test.go`.
- Cases include negative numeric width/height, negative `calc()`, invalid length tokens, and `NaN`/`Infinity` tokens.
- Each case checks fallback viewport rendering through the ClipPath, sibling isolation, and temporary-surface release.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## L1195 — mapped parent viewBox percentage resolution

- Added `TestNestedClipSubtreePercentageViewportWithMappedParentViewBox` to the existing `clip_test.go`.
- Covers a non-zero containing viewBox origin, non-uniform viewBox-to-viewport mapping, percentage nested viewport x/y/width/height, and a second non-zero nested viewBox origin for descendant geometry.
- Composes the nested viewport mapping with an outer ClipPath transform; probes all four viewport edges, an unclipped sibling, and temporary-surface release.
- Evidence status: **Authored — unverified**; committed but not executed locally.


## L1201 — inherited clip geometry across nested viewport levels

- Added `TestNestedClipSubtreeInheritedFillAndOverflowAcrossViewportLevels` to the existing `clip_test.go`; no new test file was created.
- Exercises a ClipPath containing two nested SVG viewports and a second ClipPath referenced by descendant geometry.
- The descendant inherits `fill` from its ClipPath ancestor group. A four-case matrix independently varies outer and inner `overflow` between `hidden` and `visible`.
- Pixel probes distinguish the outer viewport boundary, the inner viewport boundary, fully excluded content, and a following unclipped sibling. Temporary clip-surface accounting must return to zero.
- Evidence status: **Authored — unverified**; the test is committed but has not been executed locally or compared against an independent SVG renderer.

## Next sequence

1. L1202: combine nested viewport percentage geometry with inherited clip properties, nested clip references, and transformed descendants; include non-zero viewBox origins and fractional viewport placement.
2. L1203: cover invalid nested viewport dimensions and failed descendant clip construction at multiple nesting levels, asserting reference-stack, viewport-context, and temporary-surface rollback.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when a suitable local Go environment is available. Keep GitHub Actions infrastructure failures non-blocking as requested, and never describe unexecuted tests as passing.


## L1202 — percentage geometry and non-zero viewBox composition

- Added `TestNestedClipSubtreePercentagesInheritedClipAndNonZeroViewBox` to the existing `clip_test.go`; no new test file was created.
- Combines percentage x/y/width/height on a nested SVG viewport with a non-zero parent viewBox origin and a second non-zero child viewBox origin.
- Exercises inherited `fill`, a descendant `userSpaceOnUse` ClipPath, and a fractional transform on the containing ClipPath.
- Pixel probes cover the transformed intersection, the excluded half of the inner clip, the nested viewport exterior, and an independently painted sibling. Temporary clip surfaces must be fully released.
- Evidence status: **Authored — unverified**; committed but not executed locally or compared against an independent SVG renderer.

## Next sequence

1. L1203: inject nested descendant ClipPath construction failures at multiple viewport depths and verify clip-reference stack, viewport dimensions/origins, and temporary-pixel reservations are restored before retry.
2. L1204: cover nested percentage viewport geometry with preserveAspectRatio variants and transformed clip descendants, checking letterbox/pillarbox regions and edge inclusion.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when a suitable local Go environment is available. GitHub Actions infrastructure failures remain non-blocking per instruction; unexecuted tests remain unverified.


## L1204 — preserveAspectRatio mapping inside nested ClipPath viewports

- Added `TestNestedClipViewportPreserveAspectRatioMapping` to the existing `clip_test.go`; no additional test file.
- Exercises `xMidYMid meet`, `none`, and `xMidYMid slice` for a nested SVG viewport whose viewBox and viewport have different aspect ratios.
- Pixel probes distinguish centered letterboxing, non-uniform scaling, slice cropping, viewport overflow clipping, and an unaffected following sibling.
- Checks temporary-surface accounting after every variant.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## Next sequence

1. L1205: extend alignment coverage to `xMin/xMax` and `YMin/YMax`, plus `defer` parsing where applicable; verify the full nine alignment positions with meet/slice.
2. L1206: test nested preserveAspectRatio combined with percentage viewport lengths, non-zero viewBox origins, and descendant transforms.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. Keep CI infrastructure errors non-blocking without marking unexecuted tests as passing.


## L1205 — all nine nested viewport meet alignments

- Added `TestNestedClipViewportPreserveAspectRatioAllMeetAlignments` to the existing `clip_test.go`; no new test file.
- Exercises all nine SVG alignment positions from `xMinYMin` through `xMaxYMax`.
- Uses separate horizontal and vertical letterbox fixtures so x-axis and y-axis alignment offsets are each observable rather than accidentally passing because one axis has no spare space.
- Pixel probes require the clipped geometry to appear at the selected alignment and remain transparent at the other candidate positions; temporary-surface accounting is checked for every subtest.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## Next sequence

1. L1206: add all-nine alignment coverage for `slice`, including clipping at the viewport edges, then probe `defer` handling against the parser's actual supported grammar.
2. L1207: combine nested preserveAspectRatio alignment with percentage viewport dimensions, non-zero viewBox origins, and transformed descendant clips.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. CI infrastructure failures remain non-blocking; do not mark unexecuted tests as passing.


## L1206 — all nine nested viewport slice alignments

- Added `TestNestedClipViewportPreserveAspectRatioAllSliceAlignments` to the consolidated `clip_test.go`.
- Covers all nine alignment values with `slice`, exercising vertical and horizontal crop axes independently.
- Pixel probes distinguish the leading, centered, and trailing crop positions; every subtest also checks temporary-surface accounting.
- The planned `defer` parser check is intentionally not claimed in this step: source-level parser support has not yet been inspected or verified.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## Next sequence

1. L1207: inspect the actual preserveAspectRatio parser and add focused accepted/rejected `defer` grammar tests only for behavior supported by the implementation/spec.
2. L1208: combine nested alignment with percentage viewport dimensions, non-zero viewBox origins, and transformed descendant clips.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. Do not mark unexecuted tests as passing.


## L1207 — preserveAspectRatio parser grammar inspection

- Inspected the actual `parsePreserveAspectRatio` implementation in `engine.go`: it accepts zero/one alignment token plus optional `meet` or `slice`; `none` with either mode is accepted and the mode is ignored by the mapping path.
- The current parser rejects a leading `defer` token because it is not part of the implemented grammar. This step records that limitation explicitly; it does not claim SVG `defer` support.
- Added `TestNestedClipPreserveAspectRatioParserGrammar` to the existing `clip_test.go`, covering valid defaults, all relevant token shapes, whitespace, and rejected extra/unsupported/case-mismatched tokens including `defer`.
- Evidence status: **Authored — unverified**; committed but not executed locally.

## Next sequence

1. L1208: implement and test SVG `defer` parsing only after confirming the target element-specific semantics; otherwise keep the limitation documented and prioritize nested mapping combinations.
2. L1209: combine percentage viewport dimensions, non-zero viewBox origins, preserveAspectRatio alignment, and transformed descendant ClipPaths in one regression matrix.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. Do not mark unexecuted tests as passing.


## L1208 — composed percentage viewport and transformed descendant clips

- Added `TestNestedClipViewportPercentagesViewBoxPreserveAspectRatioAndTransformedDescendant` to the existing `clip_test.go`.
- Combines percentage x/y/width/height on a nested SVG viewport, a non-zero root viewBox origin, a non-zero nested viewBox origin, `preserveAspectRatio="none"`, a fractional descendant transform, and a referenced `userSpaceOnUse` ClipPath.
- Pixel probes check the retained half-clip, the excluded half, viewport exterior, and an independently painted following sibling. Temporary-surface accounting must return to zero.
- Evidence status: **Authored — unverified**; committed but not executed locally. Expected pixel boundaries still require confirmation by focused execution or an independent renderer.

## Next sequence

1. L1209: repeat the composed fixture with uniform `meet` and `slice` mappings, including an off-center alignment and explicit overflow behavior; verify edge inclusion and clipping.
2. L1210: add nested percentage viewport geometry with CSS-resolved preserveAspectRatio values and invalid computed-value fallback, while checking sibling and temporary-surface isolation.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when a suitable local Go environment is available. Do not mark unexecuted tests as passing.


## L1209 — meet/slice composition with percentage nested viewports

- Added `TestNestedClipViewportPercentagesMeetSliceAndTransformedDescendant` to the existing `clip_test.go`.
- Exercises two composed cases: `xMaxYMin meet` and `xMinYMax slice`, each with percentage nested viewport dimensions, non-zero root and nested viewBox origins, a fractional descendant transform, and a referenced user-space child ClipPath.
- Pixel probes check retained content, the mapped right/bottom exterior, an independently painted sibling, and temporary-surface release.
- Evidence status: **Authored — unverified**; committed but not executed locally. The probes intentionally avoid relying on exact antialiased boundary pixels.

## Next sequence

1. L1210: cover CSS declaration and presentation-attribute cascade for computed preserveAspectRatio values, including invalid winning values falling back to the initial mapping.
2. L1211: exercise nested viewport overflow visible/hidden under meet and slice, checking that viewport clipping and descendant ClipPath clipping remain independent.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Do not mark unexecuted tests as passing.


## L1210 — computed preserveAspectRatio cascade

- Added `TestNestedClipPreserveAspectRatioComputedCSSCascadeAndFallback` to `clip_test.go`.
- Covers presentation-attribute fallback, stylesheet override, inline style override, stylesheet `!important` precedence, CSS custom-property substitution, explicit `inherit`, and `unset`.
- Critically checks that an invalid winning author declaration falls back to the property's initial value rather than exposing a valid lower-priority presentation attribute.
- These are direct computed-value assertions against parsed SVG nodes; rendering/pixel-level cascade integration remains a follow-up.
- Evidence status: **Authored — unverified**; not executed locally.

## Next sequence

1. L1211: add rendered viewport/clip regression cases proving computed CSS mapping affects pixels for nested SVG viewports, including invalid-value fallback.
2. L1212: test `overflow: visible` versus `hidden` independently of child ClipPath clipping under meet/slice.
3. Run focused and full Go test suites when execution is available.


## L1211 — computed CSS mapping in rendered clip pixels

- Added `TestNestedClipPreserveAspectRatioComputedCSSChangesRenderedViewportMask` to `clip_test.go`.
- Renders nested SVG viewports inside ClipPaths and probes the resulting alpha mask for stylesheet-driven alignment, CSS custom-property alignment, and invalid winning CSS falling back to the initial centered mapping.
- Checks that pixels outside the computed viewport mask remain transparent and that temporary surfaces are released.
- Evidence status: **Authored — unverified**; the Go test has not been run. Overflow visible/hidden independence remains a separate follow-up.

## Next sequence

1. L1212: compare nested SVG `overflow: visible` and `hidden` under meet/slice while keeping an inner child ClipPath, proving viewport clipping and child clipping are independent.
2. L1213: extend rendered CSS mapping checks to inline and important cascade winners and verify sibling isolation.
3. Run focused and full Go tests when local execution is available.


## L1212 — nested viewport overflow versus descendant ClipPath

- Added `TestNestedClipViewportOverflowIndependentOfDescendantClip` to the existing `clip_test.go`; no new test file.
- Compares `overflow="hidden"` and `overflow="visible"` under both `xMidYMid meet` and `xMidYMid slice` mappings.
- The nested SVG paints geometry extending beyond its viewport while a descendant user-space ClipPath independently limits the same geometry. Pixel probes distinguish viewport overflow from child-clip exclusion, check following-sibling isolation, and require temporary-surface accounting to return to zero.
- Evidence status: **Authored — unverified**; no local Go execution or independent renderer comparison is claimed.

## Next sequence

1. L1213: extend rendered preserveAspectRatio cascade coverage to inline-style and `!important` winners, and verify that computed mapping remains isolated from following siblings.
2. L1214: combine invalid winning CSS values with nested overflow and descendant ClipPath references; assert initial-value fallback and cleanup.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. Keep GitHub Actions infrastructure failures non-blocking as requested; do not mark unexecuted tests as passing.


## L1213 — rendered inline and important preserveAspectRatio cascade

- Added `TestNestedClipPreserveAspectRatioRenderedInlineAndImportantCascade` to the existing `clip_test.go`.
- Verifies that an inline style winner changes the nested viewport's rendered clip mask, while a stylesheet `!important` declaration correctly outranks a normal inline declaration.
- Pixel probes check the selected alignment, the excluded alignment, following-sibling isolation, and temporary-surface release.
- Evidence status: **Authored — unverified**; local execution and independent renderer comparison remain pending.

## Next sequence

1. L1214: combine invalid winning preserveAspectRatio declarations with nested overflow and descendant ClipPath references; verify initial-value fallback in rendered pixels.
2. L1215: add malformed/duplicate preserveAspectRatio attribute and CSS-token boundary cases only where parser behavior is normative and observable.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Do not mark unexecuted tests as passing.


## L1214 — invalid computed mapping with nested overflow and child clipping

- Added `TestNestedClipInvalidPreserveAspectRatioFallbackWithOverflowAndChildClip` to the existing `clip_test.go`.
- Exercises a malformed winning stylesheet declaration alongside a lower-priority presentation attribute, nested SVG overflow modes, and a descendant user-space ClipPath.
- Pixel assertions require the initial `xMidYMid meet` mapping, ensure the presentation-attribute mapping does not leak through, preserve child clipping, isolate a following sibling, and release temporary surfaces.
- Evidence status: **Authored — unverified**; local Go execution and independent renderer comparison remain pending.

## Next sequence

1. L1215: add parser/computed-value boundary coverage for duplicate or malformed preserveAspectRatio tokens, distinguishing XML attribute parsing from CSS invalid-at-computed-value-time fallback.
2. L1216: verify inherited and explicitly reset overflow values across two nested viewport levels while reusing a referenced ClipPath.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. Keep tests grouped in `clip_test.go`.


## L1215 — preserveAspectRatio malformed token boundaries

- Added `TestNestedClipPreserveAspectRatioMalformedTokenBoundaries` to the existing `clip_test.go`.
- Covers duplicate alignment/mode tokens, extra mode tokens, comma/slash separators, invalid mode names, misplaced `defer`, and whitespace-separated valid forms.
- This locks down the currently implemented strict token grammar without changing parser behavior or claiming unsupported grammar.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1216: inspect nested SVG overflow inheritance/reset behavior and add a two-level referenced-ClipPath regression for inherited versus explicit `visible`/`hidden` values.
2. L1217: verify the computed overflow behavior remains isolated when the same clip reference is reused by separate targets.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. Keep related cases in `clip_test.go`.


## L1216 — nested SVG overflow inheritance and explicit reset

- Inspected `nestedSVGViewportClipsOverflow`: overflow is non-inherited; the explicit CSS-wide `inherit` keyword is the only path that adopts the ancestor's computed value. An unset nested SVG retains its viewport default clipping behavior.
- Added `TestNestedSVGViewportOverflowInheritanceAndReset` to the existing `clip_test.go`.
- Covers explicit inherit from hidden and visible ancestors, child visible/hidden overrides, and an unset child viewport default. The test also verifies the parsed parent relationship.
- Evidence status: **Authored — unverified**; no local Go test execution is claimed.

## Next sequence

1. L1218: vary the first consumer's transform and opacity while retaining the shared ClipPath reference; verify the second consumer remains geometrically and visually independent.
2. L1219: add a reverse-order target case to expose order-dependent mutation of cached clip geometry or masks.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. Keep all cases in `clip_test.go`.


## L1217 — shared nested-viewport ClipPath reuse

- Added `TestNestedViewportClipPathReuseAcrossTargets` to the existing `clip_test.go`.
- Two separate graphics targets reference the same user-space ClipPath containing a nested SVG viewport with overflow clipping. The test checks that the second consumer paints the expected topmost color inside the shared mask, no pixels leak outside it, and temporary-surface accounting returns to zero.
- Evidence status: **Authored — unverified**; local Go execution and independent renderer comparison remain pending.

## Next sequence

1. L1218: vary the first consumer's transform and opacity while retaining the shared clip reference; assert the second consumer remains independent.
2. L1219: add a reverse-order target case to expose order-dependent mutation of cached clip geometry or masks.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local execution is available. Keep all cases in `clip_test.go`.


## L1218 — transform and opacity isolation for shared ClipPath

- Added `TestNestedViewportClipPathReuseTransformOpacityIsolation` to `clip_test.go`.
- The first target applies a translation and 25% opacity while the second target reuses the same nested-viewport ClipPath without either modification.
- Pixel checks distinguish the translucent transformed first target from the fully opaque blue second target, verify the shared mask boundary, and check temporary-surface cleanup.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## L1219 — reverse paint order for shared ClipPath

- Added `TestNestedViewportClipPathReuseReversePaintOrder` to `clip_test.go`.
- Renders both target orders against the same nested-viewport ClipPath and asserts that only topmost paint color changes; the interior mask and outside transparency remain stable.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1220: exercise shared ClipPath references across targets with distinct transforms and objectBoundingBox/userSpaceOnUse units; verify unit-space resolution is target-local.
2. L1221: combine nested viewport overflow with nested ClipPath intersections and verify the intersection remains stable across repeated references.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1220 — shared ClipPath target-local unit resolution

- Added `TestSharedObjectBoundingBoxClipPathResolvesPerTarget`: the same normalized half-width clip is reused on differently sized targets, including a translated target, to ensure object-bounding-box mapping is recomputed per consumer.
- Added `TestSharedUserSpaceClipPathResolvesInTargetUserSpace`: the same user-space clip geometry is reused in two translated groups; pixel assertions verify that the clip follows the referencing user coordinate system.
- Both cases remain in `clip_test.go`.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1221: combine nested viewport overflow with nested ClipPath intersections and repeated references; verify the intersection remains stable for every consumer.
2. L1222: vary target transforms (translation, scale, and rotation) while sharing the same nested ClipPath and check target-local mapping.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1221 — shared nested viewport and ClipPath intersection

- Added `TestSharedClipPathNestedViewportOverflowIntersection` to `clip_test.go`.
- The shared ClipPath contains a nested SVG viewport with `overflow="hidden"`; its child geometry also references a second ClipPath. Two targets reuse the composed clip.
- Pixel assertions check the intersection interior, each viewport/descendant-clip boundary, and a distant outside point.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1222: vary target transforms (translation, scale, and rotation) while sharing the same nested ClipPath; assert target-local clipping and no mask mutation.
2. L1223: test nested SVG viewport overflow at two levels with mixed visible/hidden settings and repeated references.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1222 — shared nested ClipPath across target transforms

- Added `TestSharedNestedViewportClipPathAcrossTargetTransforms` to `clip_test.go`.
- Reuses one user-space ClipPath containing a nested SVG viewport under three consumers: translation, translation plus nonuniform scale, and translation plus 90-degree rotation.
- Pixel assertions check each transformed interior and an exterior point; temporary-surface accounting must return to zero.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1223: test nested SVG viewport overflow at two levels with mixed visible/hidden settings and repeated shared references.
2. L1224: exercise nested viewport plus ClipPath intersection under transformed consumers, including paint-order reversal.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1223 — two-level nested viewport overflow

- Added `TestSharedClipPathTwoLevelViewportOverflowAndReuse` to `clip_test.go`.
- The shared clip nests an inner SVG viewport with explicit `overflow="visible"` inside an outer viewport with `overflow="hidden"`; the child geometry extends beyond both viewport rectangles.
- Two targets reuse the composed clip. Pixel checks verify the outer boundary remains authoritative and temporary surfaces are released.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1224: exercise nested viewport plus descendant ClipPath intersection under transformed consumers, including reversed paint order.
2. L1225: cover nested viewport overflow with mixed inherited, explicit, and unset overflow declarations.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1224 — transformed nested viewport and descendant ClipPath intersection

- Added `TestSharedNestedViewportClipIntersectionAcrossTransformsAndPaintOrder` to `clip_test.go`.
- Reuses one composed nested-viewport/descendant-ClipPath reference across translated and scaled consumers.
- Compares every output alpha byte before and after reversing paint order. The mask must remain identical even though stacking order changes.
- Confirms both transformed consumer regions contribute pixels and temporary-surface accounting returns to zero.
- Evidence status: **Authored — unverified**; local Go execution and independent-renderer comparison remain pending.

## Next sequence

1. L1225: cover nested viewport overflow with mixed inherited, explicit, and unset overflow declarations across two levels, including shared-reference reuse.
2. L1226: add failure-path coverage for nested viewport clip construction when the temporary-surface budget is exhausted; verify output atomicity, cache rollback, and reservation release.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related cases in `clip_test.go`; do not create per-case files.


## L1225 — nested viewport overflow inheritance matrix

- Added `TestSharedClipPathNestedViewportOverflowInheritanceMatrix` to `clip_test.go`.
- Exercises seven combinations of outer and inner overflow: inherited, explicit visible/hidden, and unset declarations.
- Each fixture reuses one nested-viewport ClipPath for two paint consumers and checks every horizontal output pixel against the expected intersection.
- Confirms temporary-surface accounting returns to zero.
- Evidence status: **Authored — unverified**; local execution remains pending.

## Next sequence

1. L1226: nested viewport clip allocation failure at temporary-surface budget exhaustion; verify destination atomicity, cache rollback, and reservation release.
2. L1227: nested ClipPath composition with three viewport levels, mixed preserveAspectRatio mappings, and shared consumers.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related cases in `clip_test.go`; do not create per-case files.


## L1226 — shared nested ClipPath allocation failure and retry

- Added `TestSharedNestedClipPathSecondConsumerAllocationFailuresAndRetry` to `clip_test.go`.
- Exercises ten allocation failure boundaries across two sibling consumers of the same outer ClipPath, including a nested SVG viewport and descendant ClipPath.
- For failures in the second consumer, confirms the first consumer's already committed pixel remains unchanged.
- Confirms failed-target destination atomicity, clip reference stack cleanup, active reference-scope restoration, viewport-context restoration, and temporary-surface reservation rollback.
- Retries the same target tree after removing synthetic budget pressure and verifies the second consumer paints successfully.
- Implementation note: there is no separate ClipPath result cache in the current renderer; coverage targets the actual reference-scope and allocation state.
- Evidence status: **Authored — unverified**; local execution remains pending.

## Next sequence

1. L1227: three-level nested ClipPath composition with mixed `preserveAspectRatio` mappings, shared consumers, and per-level overflow clipping.
2. L1228: invalid/degenerate viewport dimensions at inner and middle levels, including sibling isolation and no leaked temporary surfaces.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related cases in `clip_test.go`; do not create per-case files.


## L1227 — three-level nested viewport mapping and shared ClipPath

- Added `TestThreeLevelNestedClipPathPreserveAspectRatioSharedConsumers` to `clip_test.go`.
- Covers four mixed `preserveAspectRatio` combinations across three nested SVG viewports: meet, slice, and none with distinct alignment choices.
- Reuses one ClipPath from two transformed paint consumers and compares the complete alpha mask with reversed paint order.
- Verifies the nested overflow chain constrains the mask and temporary surface reservations are released.
- Evidence status: **Authored — unverified**; local execution remains pending.

## Next sequence

1. L1228: zero, negative, and non-finite viewport dimensions at the middle and innermost levels; verify sibling isolation, destination stability, and resource cleanup.
2. L1229: nested viewport overflow plus percentage-based geometry under preserveAspectRatio mapping, including viewport-origin restoration.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1228 — three-level degenerate viewport isolation

- Added `TestThreeLevelNestedClipPathDegenerateViewportIsolation` to `clip_test.go`.
- Covers zero width and zero height at both middle and innermost viewport levels; these valid-but-empty viewports must suppress only the clipped subtree.
- Covers negative and non-finite dimensions at both levels and preserves the renderer's established invalid-dimension fallback behavior.
- Each fixture reuses one ClipPath from two paint consumers, then paints an unclipped sibling to detect state leakage.
- Checks temporary-pixel and active-reference-scope cleanup.
- Evidence status: **Authored — unverified**; local execution remains pending.

## Next sequence

1. L1229: percentage-based geometry and viewport x/y offsets through three nested viewports, including non-zero parent viewBox origins and mixed preserveAspectRatio.
2. L1230: nested viewport overflow combinations at each level with shared ClipPath consumers and full two-dimensional boundary assertions.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1229 — three-level percentage viewport mapping

- Added `TestThreeLevelNestedClipPathPercentageGeometryAndViewportOrigins` to `clip_test.go`.
- Exercises percentage x/y/width/height at three nested SVG viewport levels, using non-zero parent viewBox origins and three mixed preserveAspectRatio combinations.
- Reverses shared ClipPath consumer paint order and compares the complete alpha mask; also checks non-empty bounded output and resource/reference-scope cleanup.
- Evidence status: **Authored — unverified**.

## Next sequence

1. L1230: per-level nested viewport overflow combinations with shared ClipPath consumers and explicit two-dimensional edge assertions.
2. L1231: nested viewport transform composition with percentage geometry, transformed clipPath, and caller viewport-origin restoration.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1230 — three-level viewport overflow matrix

- Added `TestThreeLevelNestedClipPathOverflowPerLevelMatrix` to `clip_test.go`.
- Covers all-visible, each individual level hidden, each pair hidden, and all three levels hidden.
- Compares every hidden combination against the all-visible reference mask: output must be a non-empty subset with strictly smaller area and contained two-dimensional bounds.
- Two sibling targets reuse the same ClipPath; the later blue consumer must remain intact.
- Checks temporary-pixel and active-reference-scope cleanup.
- Evidence status: **Authored — unverified**.

## Next sequence

1. L1231: compose nested viewport transforms with percentage geometry and transformed ClipPath; verify caller viewport-origin restoration on success and allocation failure.
2. L1232: combine overflow inheritance/reset with nested percentage viewports and shared consumers, using explicit pixel-edge expectations.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.


## L1231 — nested transform composition and viewport restoration

- Added `TestThreeLevelNestedClipPathTransformCompositionRestoresViewportContext` to `clip_test.go`.
- Combines three nested SVG viewport transforms, percentage x/y/width/height, non-zero parent viewBox origins, mixed preserveAspectRatio, and a transformed shared ClipPath.
- Repeated successful renders must produce identical pixels and restore caller viewport dimensions/origins and resource counters.
- A forced temporary-pixel allocation failure must leave destination bytes unchanged and restore the caller's pixel baseline, viewport context, and reference scopes.
- Evidence status: **Authored — unverified**.

## Next sequence

1. L1232: combine overflow inheritance/reset with nested percentage viewports and transformed shared consumers, with explicit pixel-edge expectations.
2. L1233: cover viewport-origin restoration across nested ClipPath recursion and descendant render errors, followed by successful reuse.
3. Run focused clip tests, `go test ./...`, and `go vet ./...` when local Go execution is available. Keep related tests grouped in `clip_test.go`.

## L1253 — group opacity compositing versus descendant opacity

- Added `TestNestedUseObjectBoundingBoxGroupOpacityCompositesOverlappingSiblingsOnce` to the existing `clip_test.go`.
- Overlapping opaque siblings inside a 50%-opacity group must produce one half-alpha composite; applying 50% opacity independently to each child intentionally produces a higher overlap alpha.
- A later non-painting descendant extends the compound geometry and fixes the objectBoundingBox half-clip boundary independently of opacity.
- A later independent clipped sibling checks state isolation.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1254: exercise group opacity and objectBoundingBox clipping through differently transformed nested `<use>` instances; verify per-instance bounds and compositing-surface isolation.
2. L1255: cover nested group opacity combined with clipPath-on-target versus clipPath-inside-referenced-content ordering, with pixel-level overlap assertions.
3. Run the focused clip tests and broader Go validation when a local Go execution environment is available. Keep related tests grouped in `clip_test.go`.

## L1254 — transformed nested-use instance-local bounds and opacity

- Added `TestNestedUseGroupOpacityObjectBoundsAreInstanceLocal` to `clip_test.go`.
- Exercises one referenced subtree through unscaled and translated/scaled nested-`<use>` instances.
- Verifies each instance receives its own objectBoundingBox half-clip mapping with inside/outside pixel probes.
- Checks overlapping descendants under 50% group opacity at both instance positions, plus a later independent clipped sibling.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1255: compare clipPath on the outer use target with clipPath inside referenced content beneath nested group opacity; verify operation ordering and overlap/boundary pixels.
2. L1256: cover nested target/content clips with different objectBoundingBox frames and transformed instances, including non-zero geometry origins.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available. Keep related cases consolidated in `clip_test.go`.

## L1255 — nested-use target/content clip intersection

- Added `TestNestedUseGroupOpacityIntersectsTargetAndReferencedContentClips` to `clip_test.go`.
- Compares target-level clip, referenced-content clip, and their combined intersection.
- Pixel probes verify that content outside either clip is excluded and that the surviving overlap receives one group-opacity composite.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1256: exercise distinct objectBoundingBox frames for target-level and referenced-content clips under transformed nested-use instances, including non-zero geometry origins.
2. L1257: cover multiple nested consumers sharing the same referenced content while maintaining independent target/content clip bounds and compositing surfaces.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available. Keep related cases consolidated in `clip_test.go`.

## L1256 — distinct target/content objectBoundingBox frames

- Added `TestNestedUseTargetAndContentObjectBoundsUseDistinctFrames` to `clip_test.go`.
- The inner group has non-zero-origin bounds [10,20]; an outer sibling expands the target subtree to [10,40], yielding distinct objectBoundingBox mappings.
- Compares target-only, content-only, and combined clipping through unscaled and translated/scaled nested-use instances.
- Pixel probes cover the common region and the target-only remainder; group opacity is checked in the surviving overlap.
- Corrected the L1255 dynamic fixture tag assembly so the optional clip-path attribute is inside the opening group tag.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1257: reuse the same referenced subtree through multiple nested consumers with distinct transforms and clip combinations; verify per-consumer bounds and compositing-surface isolation.
2. L1258: add empty/degenerate and non-finite descendant geometry controls to the distinct-frame cases, ensuring they do not corrupt valid consumer bounds.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available. Keep related cases consolidated in `clip_test.go`.

## L1257 — shared nested-use consumer isolation

- Added `TestSharedNestedUseConsumersKeepClipAndOpacityStateInstanceLocal` to `clip_test.go`.
- Two transformed nested-use consumers reuse the same referenced subtree and independently apply objectBoundingBox target and content clips.
- Pixel probes check per-instance overlap alpha, clipping outside the content/target frames, and isolation of a later independent sibling.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1258: test empty and degenerate descendant geometry alongside valid objectBoundingBox consumers; establish explicit behavior for non-finite input according to parser/render contracts.
2. L1259: test nested consumers where one instance has empty geometry and another has valid geometry, ensuring bounds are not shared or contaminated.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available. Keep related cases consolidated in `clip_test.go`.

## L1258 — empty and contained degenerate geometry

- Added `TestNestedUseObjectBoundsIgnoreEmptyAndContainedDegenerateDescendants` to `clip_test.go`.
- Compares baseline output with an equivalent nested-use tree containing an empty group, empty path, zero-area rectangle, and zero-length path, all inside the established geometric frame.
- Performs a full pixel comparison and explicit checks for the valid half-clip and group-opacity result.
- The test avoids assuming outlying zero-area geometry is ignored by bounding-box calculation.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1259: place an empty/degenerate nested-use consumer beside a valid consumer of the same referenced content; ensure no cross-instance bounds or compositing contamination.
2. L1260: test objectBoundingBox clipping when a referenced instance's complete geometry is empty, recording the renderer's defined behavior without imposing a guessed fallback mapping.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available. Keep related cases consolidated in `clip_test.go`.

## L1259 — empty shared consumer isolation

- Added `TestNestedUseEmptyConsumerDoesNotContaminateValidSharedConsumer` to `clip_test.go`.
- Compares the valid consumer alone with the same scene plus a zero-scale consumer of the same referenced subtree and objectBoundingBox clip.
- Performs a full pixel comparison and explicit checks for the valid consumer's clip and opacity output.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1260: characterize objectBoundingBox clipping when the referenced instance's complete geometry is empty. Establish observed/documented behavior before asserting a fallback or error.
2. L1261: add a contrasting valid-geometry consumer beside the wholly empty instance and verify the valid instance remains unaffected.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available. Keep related cases consolidated in `clip_test.go`.

## L1260 — objectBoundingBox clipping for empty references

- Added `TestObjectBoundsClipOnCompletelyEmptyReferencedInstances` to `clip_test.go`.
- Covers empty group/path content, zero-area rectangle and zero-length path content, and a nested reference to empty content.
- Each referenced instance receives an `objectBoundingBox` clip. The test asserts successful rendering and zero painted pixels, without inventing a fallback bbox mapping.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1261: put wholly empty and valid-geometry consumers of shared referenced content side by side; ensure empty geometry does not alter valid instance clipping or compositing.
2. L1262: add complementary ordering/transform coverage if L1261 reveals any untested instance-local bounds interaction.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available. Keep related cases consolidated in `clip_test.go`.


## L1261 — empty and valid shared-reference consumers

- Added `TestEmptyAndValidSharedReferenceConsumersRemainIsolated` to `clip_test.go`.
- Uses the same referenced subtree for a valid nested consumer and a zero-scale empty consumer, both carrying an `objectBoundingBox` clip.
- Compares the valid-only baseline against scenes with the empty consumer before and after the valid consumer; every pixel must remain identical.
- Anchors the valid consumer's half-clip boundary and one-time group-opacity result.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1262: vary the empty instance's transform composition (zero scale before/after translation and nested-use placement) while preserving a valid sibling; only add cases that distinguish a new state/bounds path.
2. L1263: cover shared referenced content with an empty consumer and a valid consumer using different ClipPath definitions, ensuring per-consumer clip state is isolated.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available. Keep related cases consolidated in `clip_test.go`.


## L1262 — reordered and nested empty-consumer transforms

- Added `TestEmptySharedConsumersWithNestedAndReorderedTransformsRemainIsolated` to `clip_test.go`.
- Covers a zero-scale transform after translation, the reversed transform-list order, zero-scale on an outer nested-use instance, and zero-scale inherited from a transformed wrapper around the nested use.
- Each case is compared pixel-for-pixel with the same valid clipped consumer rendered alone.
- Keeps the cases in the existing ClipPath test file; no new test file was created.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1263: share referenced content between an empty consumer and a valid consumer using distinct ClipPath definitions; verify that clip-resource selection and per-consumer objectBoundingBox mapping remain isolated.
2. L1264: add a reverse-order and nested-reference control for the distinct-ClipPath case only if it exercises a separate resource-resolution path.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1263 — distinct ClipPath resources across empty and valid consumers

- Added `TestEmptyAndValidSharedConsumersKeepDistinctClipPathsIsolated` to `clip_test.go`.
- Reuses one referenced subtree through a valid consumer with a half-width objectBoundingBox clip and an empty zero-scale consumer with a separate quarter-width clip.
- Compares the valid-only baseline with empty-first and empty-last traversal orders, checking every output pixel.
- Explicitly anchors the valid consumer's half-clip interior, exterior, and group-opacity result.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1264: cover the distinct-ClipPath case through nested referenced content, keeping the valid and empty consumers on separate resource paths.
2. L1265: review whether further tests exercise genuinely new SVG protocol semantics or merely duplicate instance-order permutations; consolidate redundant cases rather than expanding files.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1264 — nested referenced content with distinct ClipPaths

- Added `TestNestedSharedConsumersKeepDistinctClipPathsIsolated` to `clip_test.go`.
- Both consumers reach the same painted subtree through an additional referenced group containing a nested `<use>`.
- The valid consumer uses a half-width objectBoundingBox ClipPath; the zero-scale empty consumer uses a separate quarter-width ClipPath.
- Empty-first and empty-last scenes are compared pixel-for-pixel with the valid-only baseline, with explicit valid clip boundary and opacity checks.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1265: review the accumulated L1258–L1264 cases for duplicated assertions and genuine SVG semantic gaps; avoid adding another permutation unless it exercises a distinct spec-defined behavior.
2. Identify the next uncovered ClipPath/objectBoundingBox behavior from the protocol checklist and add focused cases to `clip_test.go`.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1265 — recent-case redundancy and semantic-gap review

- Reviewed the L1258–L1264 additions against their fixture dimensions and assertions.
- L1258 covers empty/degenerate descendants contained within a pre-existing geometric frame; L1260 covers wholly empty referenced frames. These are distinct bbox states and are retained.
- L1261 covers shared empty/valid consumers using the same ClipPath; L1262 adds transform-list order and nested-use placement; L1263 adds separate ClipPath definitions; L1264 moves that resource-selection case through a nested referenced subtree. These overlap in their full-raster isolation assertion but exercise different state-entry paths, so they remain grouped in `clip_test.go` pending execution evidence.
- Identified a genuine uncovered axis in this recent sequence: distinct `clipPathUnits` coordinate systems across consumers (`objectBoundingBox` versus `userSpaceOnUse`), rather than another transform permutation.
- Review status: source/test inventory reviewed; no local Go execution or normative renderer comparison performed.

## L1266 — distinct clipPathUnits across shared consumers

- Added `TestSharedConsumersWithDifferentClipPathUnitsRemainIsolated` to `clip_test.go`.
- The valid consumer uses an `objectBoundingBox` half-width ClipPath; the zero-scale empty consumer uses a separate `userSpaceOnUse` ClipPath.
- Checks empty-first and empty-last traversal orders against the valid-only full-raster baseline and anchors the valid clip interior/exterior and opacity output.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1267: test a non-empty consumer using `userSpaceOnUse` alongside a non-empty `objectBoundingBox` consumer of the same referenced content, proving both coordinate systems map independently rather than only proving an empty consumer is inert.
2. L1268: cover `clipPath` element transforms together with each units mode, after checking parser and renderer support for the SVG version targeted by this package.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available; keep all related cases in `clip_test.go`.


## L1267 — non-empty consumers with independent clipPathUnits mappings

- Added `TestNonEmptySharedConsumersMapDifferentClipPathUnitsIndependently` to `clip_test.go`.
- Two non-empty instances reuse the same painted subtree at separate translations; one uses an `objectBoundingBox` half-width clip and the other a `userSpaceOnUse` rectangle covering the corresponding half in user coordinates.
- Checks interior and excluded-half pixels for both instances, so both coordinate-system mappings must actively produce the expected geometry.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1268: audit and test the SVG `clipPath` element transform attribute only if it is part of the package's declared target specification and is actually parsed/supported; do not assume SVG 1.1 support for later-version syntax.
2. L1269: verify interactions between the supported ClipPath transform mechanism and both units modes, including nested references where applicable.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1268 — SVG 2 userSpaceOnUse ClipPath transform composition

- Confirmed from the renderer path in `engine.go` that the target transform is composed into the clip base and the ClipPath node's own transform is then applied to its geometry.
- The existing L719 regression covers a ClipPath transform with `objectBoundingBox`; the new `TestClipPathUserSpaceTransformComposesWithTargetTransform` in `clip_test.go` adds the complementary `userSpaceOnUse` case.
- The fixture applies separate translations to the target and ClipPath, then checks the translated clip interior, all four exterior edges, and that the target itself is not mistaken for the clip geometry.
- Scope note: the `clipPath` element's `transform` attribute is treated as SVG 2 coverage, not silently counted as an SVG 1.1 requirement.
- Evidence status: **Authored — unverified**; local Go execution and independent SVG 2 renderer comparison remain pending.

## Next sequence

1. L1269: test a non-commuting ClipPath/target transform combination (rotation plus translation) in `userSpaceOnUse`, using asymmetric geometry and absolute pixel probes to expose multiplication-order errors.
2. L1270: test the SVG 2 ClipPath transform with `objectBoundingBox` on a non-square target and a non-uniform transform, compared with an explicitly mapped user-space control.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1269 — non-commuting ClipPath and target transforms

- Added `TestClipPathRotationComposesWithTranslatedTargetInUserSpace` to `clip_test.go`.
- A 90-degree ClipPath rotation around an asymmetric rectangle is composed with a separate target translation.
- The rendered output is compared pixel-for-pixel against an explicitly rotated user-space rectangle under the same target transform; absolute interior/exterior probes anchor the expected placement.
- This is an SVG 2 ClipPath transform regression and remains separate from the SVG 1.1 conformance denominator.
- Evidence status: **Authored — unverified**; local Go execution and independent SVG 2 renderer comparison remain pending.

## Next sequence

1. L1270: compare a non-square objectBoundingBox target with a non-uniform ClipPath transform against an equivalent explicit userSpaceOnUse geometry.
2. L1271: audit transform grammar/error behavior on the ClipPath resource node (malformed, non-finite, and unsupported transform values) and verify failure is deterministic and does not leak temporary surfaces.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1270 — non-uniform objectBoundingBox ClipPath transform

- Added `TestClipPathObjectBoundingBoxNonUniformTransformMatchesUserSpace` to `clip_test.go`.
- Applies `scale(0.5 0.75)` to clip geometry in normalized objectBoundingBox coordinates on a non-square target.
- Compares the complete raster with an equivalent explicit userSpaceOnUse rectangle, then anchors interior and exterior points.
- This covers the coordinate-mode counterpart to the L1268–L1269 user-space transform cases.
- Evidence status: **Authored — unverified**; local Go execution and independent SVG 2 renderer comparison remain pending.

## Next sequence

1. L1271: test malformed, non-finite, and unsupported ClipPath transform values at the public Render boundary; verify deterministic errors and no partial destination mutation where the API exposes it.
2. L1272: review SVG 1.1 §14.3.2 ClipPath child geometry semantics (including nested clip-path and clip-rule) against the current inventory; choose a clause-specific gap.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1271 — ClipPath transform validation failures

- Added `TestClipPathTransformRejectsMalformedAndUnsupportedValues` to `clip_test.go`.
- Exercises malformed numeric arguments, wrong transform-function arity, a non-finite matrix component, and an unsupported transform function.
- Each case invokes the public `Render` API and requires `ErrUnsupportedTransform`, preventing invalid resource transforms from silently becoming identity transforms.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1272: review SVG 1.1 §14.3.2 ClipPath child geometry behavior, especially nested clip-path references and clip-rule inheritance, against the existing clause ledger and tests.
2. Add only a clause-specific missing regression; avoid another transform permutation.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1272 — clip-rule inheritance through nested ClipPath containers

- Audited the current test inventory and renderer path: nested clip-path intersection, self-reference fail-closed behavior, direct evenodd geometry, and inheritance from an ancestor `defs` are already represented.
- Identified a narrower SVG 1.1 §14.3.2 inheritance gap: `clip-rule` declared directly on the `clipPath` resource and inherited through multiple nested `g` containers to the actual path geometry.
- Added `TestClipPathClipRuleInheritsThroughNestedGroups` to `clip_test.go`; the evenodd compound path must preserve its hole, paint its ring, and remain transparent outside.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1273: verify a descendant graphics element can override the inherited `clip-rule` from its ClipPath/group ancestors without changing a sibling's inherited rule.
2. L1274: cover nested clip-path intersection when the inner clip is attached to a nested group rather than directly to a leaf geometry node, if current fixtures do not already exercise that route.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1273 — descendant clip-rule override and sibling isolation

- Added `TestClipPathDescendantClipRuleOverrideIsIsolatedFromSibling` to `clip_test.go`.
- The ClipPath resource declares inherited `evenodd`; one compound path retains that rule while a translated sibling explicitly overrides it to `nonzero`.
- Probes verify the inherited sibling keeps its hole, the overridden path fills its center, and pixels outside both paths remain transparent.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1274: apply a nested `clip-path` to a group inside a ClipPath subtree and verify intersection across all descendants, not only a directly clipped leaf.
2. L1275: audit `<use>` inside ClipPath with inherited and overridden clip-rule, if the clause inventory shows this path is not already adequately covered.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1274 — nested group clip-path inside a ClipPath subtree

- Added `TestNestedGroupClipPathIntersectsOuterClipPathSubtree` to `clip_test.go`.
- The outer ClipPath contains a `g` with its own nested `clip-path`; that group contains the outer clip's rectangle geometry.
- The referencing target must show only the intersection of the outer rectangle and inner group clip, with probes on left, right, top, and bottom exterior regions.
- This complements the existing leaf-level nested clip-path test by exercising a container-level clip inside the ClipPath resource subtree.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1275: review `<use>` inside ClipPath geometry for inherited and overridden `clip-rule`, and verify instance-local nested clipping only where current tests do not already cover the same path.
2. L1276: consolidate the clause ledger's clip-rule and nested-clip entries, then choose the next uncovered SVG 1.1 ClipPath child category.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1275 — clip-rule inheritance and override through use instances

- Audited the ClipPath fixture inventory: existing `<use>` tests primarily cover use instances as clipped targets and objectBoundingBox bounds; no fixture directly exercised `<use>` as child geometry of a ClipPath.
- Added `TestClipPathUseInheritsAndOverridesClipRulePerInstance` to `clip_test.go`.
- Two uses reference the same compound path: the first inherits `evenodd` from the ClipPath, while the second explicitly overrides to `nonzero`.
- Checks the inherited hole, the overridden filled center, and the exterior to ensure style context survives use expansion and remains instance-local.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1276: inspect the clause ledger for remaining SVG 1.1 ClipPath child categories and identify whether text, images, or nested SVG elements are intentionally unsupported versus missing coverage.
2. Add focused tests only for categories the renderer claims to support; keep unsupported behavior explicit and deterministic.
3. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1276 — ClipPath child-category audit: text remains unsupported

- Audited the renderer's ClipPath dispatch and child traversal. Shape geometry, groups, nested SVG containers, `use`, images, and foreignObject have explicit rendering paths; text currently reaches the `ErrUnsupportedElement` branch in `renderNode`.
- SVG 1.1 §14.3.2 permits graphics elements as ClipPath children, including text. This is therefore a real conformance gap, not a test-only omission.
- Added `TestClipPathTextChildReportsUnsupportedElement` to `clip_test.go` to ensure text clipping fails explicitly and deterministically instead of silently producing an empty clip.
- This test records unsupported behavior; it does **not** count as implemented SVG 1.1 coverage.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1277: audit image and foreignObject as ClipPath child geometry. Verify whether their existing render paths produce usable alpha geometry in the clip mask; add positive tests where supported and explicit unsupported tests otherwise.
2. L1278: inspect nested `svg` viewport and `switch` conditional-processing children inside ClipPath, distinguishing actual support from traversal-only behavior.
3. Prioritize implementing SVG text clipping if text layout is already on the roadmap; otherwise mark the exact limitation in the conformance matrix rather than claiming full §14.3.2 coverage.
4. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1277 — image child content-model correction

- Replaced the earlier positive embedded-image ClipPath test because SVG 1.1 §14.3.5 does not list `image` among permitted ClipPath children.
- Added `TestClipPathImageChildIsRejectedBySVG11ContentModel` to `clip_test.go`.
- Embedded image rendering elsewhere in SVG remains supported; that does not make image a valid SVG 1.1 ClipPath child.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Next sequence

1. L1282: audit SVG 1.1 `use` direct-reference error handling, including missing fragments, external IRIs, text targets, and namespace boundaries.
2. L1283: audit allowed descriptive and animation child elements; descriptions must not contribute geometry, and unsupported animation must not be mistaken for static geometry.
3. Implement text clipping only as a separate rendering capability task; keep it outside implemented coverage until glyph geometry and clipping alpha are real.
4. Run focused clip tests, `go test ./...`, `go vet ./...`, and race validation when local Go execution is available.


## L1278 — foreignObject child category remains unsupported

- Audited the foreign-content pipeline: bounded XHTML parsing and layout-tree construction exist, but positive-size `foreignObject` painting is explicitly rejected with `ErrUnsupportedElement`.
- Added `TestClipPathForeignObjectChildReportsUnsupportedElement` to `clip_test.go` so ClipPath use cannot silently accept an unpainted foreign subtree as clipping geometry.
- This is an explicit capability-gap record, not positive SVG 1.1 conformance evidence.
- Evidence status: **Authored — unverified**; local Go execution remains pending.

## Historical sequence correction

The original L1279/L1280 proposal to implement nested `svg` and `switch` as ClipPath children was superseded after checking SVG 1.1 §14.3.5. Neither is in the permitted ClipPath child content model. The corresponding negative regressions are retained; they are not positive coverage. Text and foreignObject remain separate renderer capability gaps.


## L1279 — nested SVG child content-model correction

- Replaced the earlier positive nested-SVG-in-ClipPath test: nested `svg` is not an allowed SVG 1.1 ClipPath child.
- Added `TestClipPathNestedSVGChildIsRejectedBySVG11ContentModel` in the existing `clip_test.go`.
- The prior positive fixture is not SVG 1.1 conformance evidence and must not contribute to the SVG 1.1 coverage denominator.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## L1281 — conditional-processing attributes on ClipPath are inert

- SVG 1.1 §5.8.6 explicitly says `requiredFeatures`, `requiredExtensions`, and `systemLanguage` have no effect on `clipPath` resources.
- The existing `TestClipPathConditionalAttributesDoNotDisableReference` verifies that mismatching resource-root test attributes do not suppress the referenced clip geometry.
- Removed the earlier invalid assumption that a `switch` child is permitted inside an SVG 1.1 `clipPath`; the content model does not include `switch`.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1284: extend direct `use` reference tests to missing targets, external IRIs, xlink:href, and namespace mismatches; first confirm normative error handling.
2. Keep text clipping outside implemented coverage until glyph geometry and clipping alpha are actually produced.
3. Audit SVG 1.1 ClipPath transforms, external resource flags, and clipping-resource recursion for remaining untested normative clauses.
4. Run focused `go test`, `gofmt`, `go vet ./...`, and race validation when local Go execution is available; do not mark authored tests as verified before execution.


## L1284 — ClipPath use reference URI matrix

- Added `TestClipPathUseReferenceHrefVariants` to the existing `clip_test.go`; no new test file was created.
- Positive cases cover SVG `href`, XLink `xlink:href` fallback, and percent-encoded local fragment identifiers.
- Negative/unsupported cases cover an empty SVG2 `href` taking precedence over XLink, a missing target, an external document IRI (not implemented by this renderer), a foreign-namespace target, and an indirect group target.
- Positive cases verify both an interior painted pixel and an exterior transparent pixel. Invalid/unsupported cases assert the renderer's explicit `ErrUnsupportedElement` result.
- Normative note: SVG 1.1 §14.3.5 explicitly calls indirect use references an error. Appendix F.2 requires rendering up to but not including the first element with an error; this renderer currently returns an error rather than exposing partial output, so error-presentation equivalence remains an open limitation.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1285: test ClipPath child visibility/display behavior and multi-child logical OR, including the rule that invisible children do not contribute.
2. L1286: test clip-path on the ClipPath resource and on an individual child; confirm intersections occur before sibling silhouettes are OR-combined.
3. Keep external document references and partial-document error presentation explicitly classified as renderer limitations until implemented.
4. Run focused `go test`, `gofmt`, `go vet ./...`, and race validation when local Go execution is available; do not mark authored tests as verified before execution.


## L1285 — child visibility and silhouette union

- Added `TestClipPathVisibleChildrenAreUnionedAndInvisibleChildrenSkipped` to the existing `clip_test.go`.
- Two separated visible rectangles must both contribute to the clip, while a `display="none"` child and a `visibility="hidden"` child must contribute no pixels.
- A full-image comparison against the two visible rectangles alone verifies that invisible children do not alter the union.
- Source audit confirms the shared renderer computes `drawVisible` from the inherited visibility style and checks it in shape drawing; `display:none` is short-circuited before rendering.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1286: implement and test clip-path intersection on the ClipPath resource itself and on an individual child before sibling OR composition.
2. L1287: audit clipPath transform, clipPathUnits defaults, and inherited properties against the full SVG 1.1 property table.
3. Keep text clipping and external use references as explicit gaps; do not count unsupported error tests as positive coverage.
4. Run focused `go test`, `gofmt`, `go vet ./...`, and race validation when local Go execution is available.


## L1286 — child-level nested clipping

- Added `TestClipPathChildClipPathIntersectsBeforeSiblingUnion` to `clip_test.go`.
- The fixture applies a secondary clip-path to one child of an outer ClipPath and compares the result with the equivalent explicit geometry.
- This confirms the intended order: child intersection first, then logical OR with sibling child silhouettes.
- Source path: the existing per-child `renderNode` call routes each cloned child through normal clip-path processing before compositing it into the shared mask.
- The separate rule allowing `clip-path` on the ClipPath resource itself is not implemented by this change and remains an explicit gap.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1287: implement resource-level `clip-path` intersection for a ClipPath resource; preserve its coordinate system and reference-stack/budget restoration.
2. Add resource-level intersection tests for both `userSpaceOnUse` and `objectBoundingBox` where applicable.
3. Audit ClipPath transform and inherited presentation properties after nested clipping is complete.
4. Run focused tests and full Go validation when execution is available.


## L1287 — resource-level ClipPath intersection

- SVG 1.1 §14.3.5 explicitly permits `clip-path` on the `clipPath` resource; the resulting clipping region is the intersection of the resource's aggregate child silhouette and the referenced clipping path.
- Implemented this by rendering the resource's child list through a synthetic group carrying the resource-level `clip-path`. This reuses the existing clipping pipeline rather than duplicating reference resolution, coordinate mapping, and reference-depth accounting.
- The synthetic group is evaluated in the already-established ClipPath transform and coordinate context. For an inner `objectBoundingBox` reference, the group bounds are computed from the aggregate child geometry.
- Added `TestClipPathResourceClipPathIntersectsAggregateSilhouette` to `clip_test.go`, with equivalent userSpaceOnUse and objectBoundingBox fixtures compared pixel-for-pixel against explicit geometry.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1288: cover resource-level intersection with multiple child silhouettes, resource transforms, CSS style declarations, and cyclic nested references.
2. L1289: audit clipPathUnits defaulting, invalid unit values, and objectBoundingBox zero/degenerate geometry.
3. Revisit the full ClipPath feature matrix for text, use shadow-tree inheritance, and external resource behavior; keep unsupported features out of positive coverage.
4. Run focused `go test`, `gofmt`, `go vet ./...`, and race validation when local Go execution is available.


## L1288 — multi-child resource intersection and CSS style

- Added `TestClipPathResourceClipPathIntersectsMultiChildUnion` in the existing `clip_test.go`.
- The resource contains two disjoint rectangles; its CSS `style="clip-path:url(...)"` clips their already-OR-combined silhouette.
- The expected output contains the first rectangle unchanged and only the intersecting portion of the second rectangle.
- The implementation uses `styleProperty`, so the presentation attribute and CSS declaration follow the same property resolution path.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1289: audit and test ClipPath transform ordering relative to resource-level nested clipping; include translation and non-uniform scale.
2. L1290: audit recursive ClipPath reference handling, resource cycles, and combined reference-depth accounting.
3. L1291: audit clipPathUnits default and invalid values, plus zero-area objectBoundingBox behavior.
4. Run focused tests and full Go validation when local execution is available.


## L1289 — ClipPath transform ordering

- Added `TestClipPathResourceClipPathTransformOrdering` to `clip_test.go`.
- Translation and non-uniform scaling are exercised with resource-level nested clipping. The assertions check the exact horizontal span of opaque and transparent pixels.
- Source review: the target transform and clipPath transform are composed into `clipMatrix` before the resource's child geometry is rendered. The resource-level nested clip is then evaluated through a synthetic group using that same matrix.
- SVG 1.1 specifies that `clipPath` is transformable and that its `transform` applies to its contents. See the transformable element definition and clipPath content coordinate system.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## L1290 — recursive resource references

- Added `TestClipPathResourceClipPathCyclesTerminate` for self-reference and mutual reference.
- The test verifies deterministic termination and a fully transparent result for the current renderer's cycle handling.
- Source review: `clipStack` is entered before resource children are processed; the resource-level nested reference re-enters the same stack and terminates at the existing cycle guard.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1291: audit `clipPathUnits` default, accepted values, invalid values, and objectBoundingBox zero/degenerate target bounds.
2. L1292: cover rotation/skew transform composition and resource-level clip references with objectBoundingBox.
3. L1293: audit mixed child-level/resource-level cycles and exact reference-depth budget boundaries.
4. Run focused tests and full Go validation when local Go execution is available.


## L1291 — clipPathUnits defaults and invalid values

- Added `TestClipPathUnitsDefaultAndInvalidValue` to the existing `clip_test.go`.
- Pixel-for-pixel comparison confirms omitted `clipPathUnits` behaves like explicit `userSpaceOnUse`.
- An unknown enumeration value is rejected by the current renderer rather than silently mapped to another coordinate system.
- SVG 1.1 defines `userSpaceOnUse` as the default when `clipPathUnits` is omitted. The `objectBoundingBox` mode establishes the content coordinate system from the clipped element's geometric bounding box.
- Existing L1166 coverage already checks degenerate objectBoundingBox target bounds and verifies that a following sibling still renders.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1292: test resource-level clip-path intersections under rotation/skew and objectBoundingBox, including target transform combinations.
2. L1293: test mixed child-level/resource-level cycles and reference-depth budget boundaries.
3. L1294: compare invalid clipPathUnits error recovery and invalid nested clip references with SVG 1.1 error-processing requirements.
4. Run focused tests and full Go validation when local Go execution is available.


## L1292 — transformed resource-level objectBoundingBox intersection

- Added `TestClipPathResourceObjectBoundingBoxIntersectionFollowsRotationAndSkew` to the existing `clip_test.go`.
- Cases combine a resource-level nested clip using `clipPathUnits="objectBoundingBox"` with a rotated or skewed outer ClipPath and a translated target.
- The test checks one interior and one exterior pixel for each transform combination.
- Normative basis: SVG 1.1 §14.3.5 states that `clip-path` on a ClipPath intersects its contents with the referenced clipping path. §7.4 says nested coordinate transformations accumulate; §7.11 defines objectBoundingBox as an inserted supplemental transformation based on the applicable element's geometric bounds. §7.6 defines transform application to an element and its descendants.
- Source review of the current pipeline: `clipMatrix` composes the target context and outer ClipPath transform; the synthetic resource group is rendered with that matrix, while the nested clip computes its objectBoundingBox from the resource group's child geometry.
- Evidence status: **Authored / source-reviewed / runtime-unverified**. Pixel assertions have not been executed.
- Normative source: W3C SVG 1.1 Second Edition, §§7.4, 7.6, 7.11 and 14.3.5.

## Next sequence

1. L1293: mixed child-level/resource-level cycles, including a child clip referencing its containing resource and a resource clip referencing a child-defined resource.
2. L1294: reference-depth budget boundaries and allocation cleanup when nested clipping fails.
3. L1295: invalid clipPathUnits and invalid nested clip IRI error-processing behavior.
4. Execute focused and full Go tests when a local Go runtime is available.


## L1293 — mixed child-level and resource-level cycles

- Added `TestClipPathMixedChildAndResourceCyclesTerminate` to `clip_test.go`.
- Cases: a child directly references its containing ClipPath; a child references a second ClipPath whose resource-level clip references the containing resource.
- Each case asserts that no unclipped target pixels escape and that rendering terminates.
- Source review: `clipStack` is shared by child-level and resource-level nested rendering, so the same active-resource guard is used across both paths.
- Important qualification: the transparent result is the renderer's fail-closed cycle policy, not a claim that SVG 1.1 mandates this exact recovery output. Normative error handling remains a separate audit item.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1294: test reference-depth budget boundaries for nested ClipPath chains and verify temporary surface accounting is released on failure.
2. L1295: audit invalid nested clip IRI and clipPathUnits error recovery against SVG 1.1.
3. L1296: add skewY and compound transform coverage; compare against an independent SVG renderer.
4. Execute focused and full Go tests when local Go execution is available.


## L1294 — ClipPath reference-depth boundary

- Added `TestClipPathResourceReferenceDepthBoundary` to the existing `clip_test.go`.
- Generates a linear resource-level ClipPath chain at exactly `maxSVGReferenceDepth` and one entry beyond it.
- Exact limit is expected to render; the additional active reference must return `ErrDocumentTooComplex`.
- Source review: `renderNode` checks `activeSVGReferenceDepth(useStack, clipStack, budget)` before entering a new clip reference. The combined depth includes use, clip, mask, filter and pattern definition scopes, so nested resource-level ClipPaths cannot bypass the global structural limit.
- Allocation cleanup is implemented with deferred release callbacks for each intermediate layer/mask. The over-limit test exercises unwinding but does not directly inspect the private pixel counter.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1295: test reference-depth interaction with mixed `use` + ClipPath chains and ensure all reference kinds share the limit.
2. L1296: inspect temporary surface budget accounting and release after nested ClipPath errors; add direct package-level budget assertions if a stable test seam exists.
3. L1297: audit invalid nested clip IRI and invalid clipPathUnits recovery.
4. L1298: add skewY and compound transform coverage, then compare output against an independent SVG renderer.


## L1295 — mixed use and ClipPath reference-depth budget

- Added `TestClipPathMixedUseReferenceDepthBoundary` to `clip_test.go`.
- Builds alternating chains: a ClipPath directly references a basic shape through `use`; the referenced shape applies the next ClipPath.
- At each level, one ClipPath and one use instance remain active. The test checks the exact combined reference limit and one pair beyond it.
- Source review: `activeSVGReferenceDepth` counts use and clip stacks together and additionally includes active mask, filter and pattern-definition scopes. The check occurs before entering the next reference.
- This is an implementation safety limit, not an SVG 1.1 rendering feature requirement.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1296: inspect temporary surface budget accounting and release after nested ClipPath errors; add direct package-level budget assertions if a stable test seam exists.
2. L1297: audit invalid nested clip IRI and invalid clipPathUnits recovery.
3. L1298: add skewY and compound transform coverage, then compare output against an independent SVG renderer.
4. L1299: run focused tests and full Go validation when a local Go runtime is available.


## L1296 — resource-level intersection allocation unwind

- Added `TestClipPathResourceIntersectionBudgetFailureRestoresState` to the existing `clip_test.go`.
- The fixture nests a resource-level ClipPath intersection. A controlled pixel reservation leaves capacity for four one-pixel surfaces, forcing the fifth nested allocation to fail.
- The test asserts `ErrTemporaryPixelLimit`, an empty ClipPath stack, preservation of only the caller's reservation, and successful retry after releasing that reservation.
- Source review: target layer, ClipPath mask and resource intersection surfaces all use `budget.allocate`; each successful allocation has a deferred release callback. The ClipPath recursion entry also has a deferred leave callback. The new test targets the previously untested resource-intersection unwind path specifically.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1297: audit invalid nested clip IRI and invalid clipPathUnits recovery, distinguishing explicit renderer errors from SVG fallback requirements.
2. L1298: add skewY and compound transform coverage and compare with an independent SVG renderer.
3. L1299: execute focused tests and full Go validation when a local Go runtime is available.


## L1297 — invalid nested ClipPath IRI and units recovery

- Added `TestClipPathResourceInvalidIRILeavesResourceGeometryUnclipped`: malformed URL syntax, unresolved local fragment, and external IRI values are tested on the ClipPath resource itself. The test expects the invalid/unresolved nested property not to synthesize an empty mask that erases otherwise valid resource geometry.
- Added `TestClipPathNestedInvalidUnitsRestoresBudgetAndStack`: invalid nested `clipPathUnits` must surface the existing explicit unsupported-value error; all temporary pixels and ClipPath recursion markers must unwind; correcting the value must permit retry.
- Source review: `parseGradientReference` accepts only a complete CSS URL function targeting a decoded local fragment. Unsupported `clipPathUnits` returns an explicit error before entering the nested ClipPath render path.
- Important distinction: the explicit error for unsupported units is current renderer policy. It is not asserted to be the sole SVG 1.1-mandated recovery behavior. The malformed/external/unresolved IRI expectations require specification cross-check before marking normative.
- Evidence status: **Authored / source-reviewed / runtime-unverified**.

## Next sequence

1. L1298: add skewY and compound resource/target transform cases with pixel probes.
2. L1299: cross-check invalid IRI handling against SVG 1.1 and CSS value processing; run focused tests.
3. L1300: inspect transform parsing and invalid transform recovery at nested ClipPath boundaries.


## L1298 — skewY resource transform

- Extended the existing grouped objectBoundingBox/resource-transform regression test with a `skewY(45)` case.
- The case retains the translated target and resource-level objectBoundingBox half-clip; probes check a point inside the skewed intersection and a point outside it.
- This is intentionally grouped with rotation and skewX cases in `clip_test.go`, avoiding another test file.
- Evidence status: **Authored / runtime-unverified**.

## Next sequence

1. L1298b: add a compound transform case combining translation, rotation and skewY with independently derived pixel probes.
2. L1299: compare transform outputs with an independent SVG renderer and run focused tests.
3. L1300: continue auditing invalid IRI and unsupported units against normative SVG/CSS processing.


## L1298b — compound resource transform

- Added a compound case to the existing transform table: `translate(2 1) skewY(45)`.
- The resource still intersects a half-width objectBoundingBox ClipPath, while the target carries its own translation. The selected inside/outside probes are intended to detect composition-order regressions rather than only isolated skew behavior.
- The case remains grouped with rotation, skewX, and skewY in `clip_test.go`.
- Evidence status: **Authored / runtime-unverified**. The probe coordinates and SVG transform-list composition still require execution and independent-renderer comparison.

## Next sequence

1. L1299: verify compound transform probes against a second SVG implementation and run focused Go tests.
2. L1300: audit transform-list order, transform-origin/transform-box interactions, and nested viewport context.
3. Continue invalid IRI and clipPathUnits normative classification separately from renderer-specific error policy.
