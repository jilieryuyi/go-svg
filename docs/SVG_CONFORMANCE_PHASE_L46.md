# SVG Conformance Phase L46 — ClipPath traversal failure atomicity

Date: 2026-12-18  
Target branch: `main`  
Primary objective: continue SVG 1.1 protocol coverage, with focused ClipPath reference/traversal behavior.

## Context

L1238 covered equivalent and non-equivalent target transform-list ordering around cyclic ClipPath references. L1239 added ClipPath-level `matrix()`, `skewX()`, `skewY()`, centered rotation, malformed transform arity, non-finite values, and invalid transform-list separators.

Those regressions are authored but remain unverified. This phase does not promote them to accepted coverage.

## L1240 — partial traversal failure after a painted sibling

### Scope

Add one focused regression to the existing `clip_test.go`; do not create a separate test file for this module.

The fixture must contain, in document order:

1. A valid first sibling that paints a known pixel.
2. A target whose referenced ClipPath has an invalid transform, causing traversal to fail.
3. A later valid sibling that must not be visited after the failure.

### Required assertions

- The failure occurs after the first sibling has visibly painted; this proves the error is not a parse-time or pre-traversal rejection.
- The renderer returns an error for the invalid ClipPath.
- Temporary surface accounting and active reference-scope accounting return to their entry values.
- Caller-owned viewport dimensions and origins are restored after the failed traversal.
- The later sibling remains unpainted because traversal stopped at the failing node.
- The public `Render` API returns a nil image together with the error, so callers cannot mistake a partially rendered destination for a successful result.
- Repair the invalid transform in the already parsed tree and retry with the same resource budget. The retry must render all three siblings correctly, with no stale ClipPath reference state.

### Acceptance boundary

This is renderer-level failure/lifecycle coverage around SVG 1.1 §14.3 ClipPath references. The exact error type for malformed transform syntax is an implementation contract, not an SVG-mandated error value. It does not claim that every ClipPath traversal failure is transactionally rolled back in an internal caller-provided destination; the public API's nil-image-on-error behavior is the externally observable atomicity contract.

### Validation

- Run the focused L1240 test and the existing ClipPath test group.
- Run `gofmt`, `go test ./...`, `go vet ./...`, and race checks when the local environment is available.
- Compare the relevant successful/failed fixtures with a pinned independent SVG renderer where the same malformed-transform behavior is defined.
- Keep GitHub CI failures non-blocking for development as requested, but record them separately from local test results.

## Next after L1240

L1241 should audit cleanup when a failure occurs inside a nested `<use>` instance whose referenced subtree contains a ClipPath, including a successful later reuse of the same referenced definition. Keep those cases in `clip_test.go` unless the test module becomes genuinely unwieldy.


## L1240 implementation record (2026-12-18)

Added `TestClipPathTraversalFailureAfterPaintedSiblingCanRetry` to the existing `clip_test.go`.

The fixture places a valid blue sibling before a ClipPath consumer with a non-finite transform and a green sibling after it. The regression checks that traversal reaches and paints the blue sibling before returning an error, that the failing target and later sibling remain unpainted, and that temporary-surface/reference-scope counters plus caller viewport state are restored. It also checks that public `Render` returns a nil image on error, then repairs the already-parsed ClipPath and retries with the same resource budget, requiring all expected colors and clean resource state.

Status: **Authored — unverified**. No local Go execution, gofmt, vet, race run, or independent renderer comparison is claimed. GitHub CI failures remain intentionally non-blocking for this development pass.

### L1241 next slice

Audit cleanup when a failure occurs inside a nested `<use>` instance whose referenced subtree contains a ClipPath. The regression should include a second valid use of the same definition after the failed instance, proving reference state and per-instance transforms do not leak. Keep it in `clip_test.go`.


## L1241 implementation record (2026-12-18)

Added `TestNestedUseClipFailureAllowsLaterDefinitionReuse` to `clip_test.go`. A referenced group paints a leading sibling and then enters a nested `<use>` whose target consumes a ClipPath with a non-finite transform. A second outer use instance follows the failing one. The test checks that the first sibling is painted before failure, later nested/outer content is not visited, reference and temporary-surface accounting is restored, and caller viewport state is unchanged. It then repairs the same ClipPath definition and retries the same parsed tree and budget, requiring both outer instances and both nested targets to render independently.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.

### L1242 next slice

Extend the nested-use/ClipPath reuse matrix with distinct affine transforms on the outer and inner use instances, and verify pixel placement plus paint-order independence after a failed cyclic or invalid reference. Continue using `clip_test.go`.


## L1242 implementation record (2026-12-18)

Added `TestNestedUseClipFailurePreservesInstanceAffineTransforms` to the existing `clip_test.go`. The outer `<use>` instances apply translations, while each nested `<use>` applies a distinct scale matrix and x offset. An invalid ClipPath first forces a traversal failure after the leading sibling paints. The test checks that the later instance remains untouched, resource/reference counters and caller viewport state are restored, then repairs the ClipPath and retries the same parsed tree and budget. The successful retry asserts both instance origins, scaled target pixel positions, and pixels immediately outside the expected target bounds.

Status: **Authored — unverified**. Expected pixel coordinates have not been confirmed by a local Go test run; no gofmt, full suite, vet, race, or independent renderer comparison is claimed.

### L1243 next slice

Add a paired transform-order comparison for nested `<use>` instances around ClipPath references: mathematically equivalent outer/inner affine compositions must render identically, while a deliberately non-equivalent order must move the clipped target. Keep all cases in `clip_test.go`.


## L1243 implementation record (2026-12-18)

Added `TestNestedUseClipEquivalentTransformCompositionOrders` to `clip_test.go`. The fixture composes two equivalent outer-use transform lists with a distinct affine transform on a nested use instance, where the nested referenced shape consumes a user-space ClipPath. It compares every output pixel for the equivalent forms, requires a visible clipped red region, and verifies that a non-equivalent outer transform order changes the rendered result. Resource/reference accounting and caller viewport restoration are checked for every render.

Status: **Authored — unverified**. Pixel-level behavior has not been confirmed by local execution or an independent renderer.

### L1244 next slice

Extend nested-use transform-order coverage to compare equivalent compositions split across the outer and inner use elements (rather than changing only the outer list), and include a later independent clipped sibling to detect transform/context leakage.


## L1244 implementation record (2026-12-18)

Added `TestNestedUseClipAffineCompositionCanBeSplitAcrossInstances` to `clip_test.go`. It compares the same affine composition placed wholly on the outer use, wholly on the inner use, and split across both instances. It requires pixel-identical results for all three equivalent arrangements, visible nested ClipPath paint, and a stable later independent clipped sibling. A deliberately non-equivalent inner transform order must produce different output. Each rendering also checks temporary-resource/reference cleanup and restoration of caller viewport state.

Status: **Authored — unverified**. The renderer's actual transform composition and pixel expectations have not been validated by local Go execution or an independent SVG implementation.

### L1245 next slice

Add nested-use instances with distinct transform compositions and ClipPath objectBoundingBox geometry. Verify that the clip's object bounding box is based on the correct referenced instance geometry, and that a later sibling using a separate objectBoundingBox ClipPath remains independent.


## L1245 implementation record (2026-12-18)

Added `TestNestedUseObjectBoundingBoxClipUsesEachInstanceBounds` to `clip_test.go`. The fixture references the same clipped geometry through a nested `<use>` and renders two instances with different affine scale/translation compositions. It checks that the normalized half-width ClipPath is mapped to each instance's own bounds, rather than reusing another instance's dimensions or placement. A later independent target with its own objectBoundingBox ClipPath is checked for correct interior/exterior pixels.

Status: **Authored — unverified**. The pixel expectations have not been confirmed by local Go execution or an independent SVG renderer.

### L1246 next slice

Extend nested-use objectBoundingBox coverage to non-uniform scale and translated inner-use geometry, including a target whose local bounding box has a non-zero origin. Check normalized clip mapping at both edges and retain a later independent sibling as a state-isolation sentinel.


## L1246 implementation record (2026-12-18)

Added `TestNestedUseObjectBoundingBoxClipMapsNonZeroLocalBounds` to `clip_test.go`. The referenced rectangle has a non-zero local origin and is instantiated through an inner `<use>` with non-uniform scale plus translation, then through an outer translated `<use>`. Pixel checks cover the normalized clip's left/right and top/bottom boundaries, including transparent samples outside the transformed clip. A later independent objectBoundingBox-clipped sibling remains as a state-isolation sentinel.

Status: **Authored — unverified**. Expected transformed pixel positions are derived from the fixture's affine composition but have not been confirmed by local Go execution or an independent SVG renderer.

### L1247 next slice

Cover nested-use objectBoundingBox clips on compound referenced geometry (multiple painted descendants with distinct local bounds), ensuring the instance bounding box is computed from the complete referenced subtree and the normalized clip is shared consistently across its descendants. Add a second instance with a different transform and retain an independent later sibling.


## L1247 implementation record (2026-12-18)

Added `TestNestedUseObjectBoundingBoxClipUsesCompoundSubtreeBounds` to `clip_test.go`. A nested `<use>` references a compound group with two painted descendants whose local bounds jointly define the instance bounding box. The same half-width objectBoundingBox ClipPath is applied to two instances with different transforms. Assertions verify that the first descendant is visible, the second descendant is clipped at the shared subtree boundary, and the transformed second instance follows its own bounds. A later independent clipped sibling checks state isolation.

Status: **Authored — unverified**. Pixel expectations are fixture-derived and have not been checked by local Go execution or an independent SVG renderer.

### L1248 next slice

Exercise compound subtree bounds when descendants have disjoint geometry and one descendant is unpainted or has display disabled. Verify that non-rendering descendants do not expand the painted object bounding box, and that the ClipPath boundary remains consistent across instances.


## L1248 implementation record (2026-12-18)

Added `TestNestedUseObjectBoundingBoxClipExcludesDisplayNoneDescendant` to `clip_test.go`. The referenced subtree contains two spatially disjoint painted rectangles plus a much larger rectangle marked `display="none"`. The two painted descendants jointly define the expected object bounding box; the hidden rectangle must not expand it. The same half-width ClipPath is checked on a translated instance and a differently scaled instance, with a later independent clipped sibling retained as a state-isolation sentinel.

This slice deliberately tests `display:none`, not merely `fill="none"`: geometry with no paint can still participate in SVG bounding-box calculations, so treating all visually unpainted geometry as excluded would assert an unsupported rule.

Status: **Authored — unverified**. Expected pixel positions are derived from the fixture; local Go execution, formatting, static analysis, race testing, and independent renderer comparison have not been performed.

### L1249 next slice

Cover nested-use objectBoundingBox behavior for referenced compound subtrees with inherited visibility/opacity and verify which descendants contribute to bounds independently of whether their paint is visually suppressed. Ground each assertion in the applicable SVG bounding-box rules before adding expected pixels.


## L1249 implementation record (2026-12-18)

Added `TestNestedUseObjectBoundingBoxClipRetainsInvisibleDescendantBounds` to `clip_test.go`. The referenced compound subtree includes ordinary painted geometry, a descendant hidden by inherited `visibility="hidden"`, and a larger descendant under `opacity="0"`. A later painted descendant straddles the normalized half-width boundary. The assertions check that the hidden/transparent geometry still contributes to the geometric object bounding box, while its own paint remains suppressed. A second transformed instance and an independent clipped sibling check per-instance mapping and state isolation.

This test distinguishes geometric bounding-box participation from paint visibility: `visibility:hidden` and `opacity:0` do not erase the underlying geometry. The previous L1248 case separately covers `display:none`, which removes the descendant from rendering and from the relevant rendered subtree bounds.

Status: **Authored — unverified**. Pixel expectations are derived from the fixture and SVG bounding-box semantics; no local Go execution, gofmt, vet, race, or independent renderer comparison has been performed.

### L1250 next slice

Add a focused contrast case for inherited `visibility:hidden` overridden by a descendant's `visibility:visible`, ensuring the visible descendant paints while the hidden ancestor's geometry continues to contribute to the compound object bounding box. Keep `opacity` inheritance separate because group opacity is composited rather than overridden by a child.


## L1250 implementation record (2026-12-18)

Added `TestNestedUseObjectBoundingBoxClipVisibilityOverrideKeepsAncestorBounds` to `clip_test.go`. The compound referenced subtree has an ordinary painted descendant, a `visibility="hidden"` group containing both hidden geometry and a child that explicitly restores `visibility="visible"`, plus a later painted descendant. The restored child is asserted visible where it intersects the normalized first half, while geometry beneath the hidden group still contributes to the overall object bounding box and determines the clip midpoint. A second scaled instance and a later independent clipped sibling cover instance mapping and state isolation.

Status: **Authored — unverified**. Pixel samples were adjusted to lie clearly on either side of the derived clip boundary; local Go execution, gofmt, vet, race, and independent renderer comparison have not been performed.

### L1251 next slice

Separate inherited visibility behavior from opacity compositing: cover a compound referenced subtree with a zero-opacity group and an overlapping/later painted descendant, verifying that group opacity suppresses the group's composited paint without changing the geometric object bounding box used by objectBoundingBox clipping.


## L1251 implementation record (2026-12-18)

Added `TestNestedUseObjectBoundingBoxClipIncludesZeroOpacityGroupGeometry` to `clip_test.go`. The referenced compound subtree contains ordinary painted geometry, a larger child rectangle inside a group with `opacity="0"`, and later painted descendants on both sides of the expected normalized half-width boundary. Assertions distinguish the zero-opacity group's suppressed paint from its continued geometric contribution to the subtree bounding box. A second scaled instance and a later independent clipped sibling exercise per-instance mapping and state isolation.

Status: **Authored — unverified**. Pixel positions follow the fixture's local bounds and affine transforms; local Go execution, gofmt, vet, race, and independent renderer comparison have not been performed.

### L1252 next slice

Add a contrast for opacity applied to an individual descendant versus opacity applied to its ancestor group. Verify that neither paint suppression nor opacity inheritance changes the geometric objectBoundingBox, and keep compositing expectations distinct from clip-boundary expectations.
