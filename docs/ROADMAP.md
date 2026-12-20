

## L2307 — Mixed Pattern coordinate-system regression (2026-12-20)

- Added grouped `filter_test.go` coverage for objectBoundingBox tile placement combined with userSpaceOnUse pattern content, verifying alternating tile colors repeat across the spatial FillPaint field outside the target geometry.
- Commit: `8e45281e9e9c7b6b9788050bd27a8cdaa121568c`. The push workflow lookup returned no run; tests remain unexecuted/unverified. Next: exercise Pattern transform with mixed units, then contextual paint/opacity and exact-head CI.

## L2308 — Pattern CSS transform cascade in filter paint (2026-12-20)

- Added a spatial FillPaint regression where stylesheet CSS `transform` overrides the Pattern's `patternTransform` presentation hint, and verifies the translated repeating tile phase outside target geometry.
- Test commit `9de4a19af36415fea0e57511b067ac47d9380cfa` returned no push Actions run. Test execution remains unverified. Next: contextual paint/opacity, mixed-unit transform combinations and exact-head CI.


## L2309 — Pattern computed CSS transform cascade matrix (2026-12-20)

- Added one grouped regression to existing `pattern_test.go` covering stylesheet-over-presentation precedence, important stylesheet-over-inline precedence, inline-over-normal-stylesheet precedence, CSS `initial`, invalid custom-property substitution, and valid custom-property transforms.
- The assertions sample the tile origin and translated position, so the test exercises the public `Render` path rather than only the transform resolver.
- No new test file. This commit is intentionally a single checkpoint across test and progress documents to avoid producing several competing Actions runs.
- **Status:** authored and committed; exact-HEAD execution is pending. No SVG protocol acceptance percentage is advanced.
- **Next:** obtain exact-HEAD Go Test/Vet results; then cover explicit `inherit` and href-derived Pattern transform behavior, followed by transform-origin/transform-box applicability and mixed-unit filter paint combinations.


## L2310 — Preserve Pattern parent context through href resolution (2026-12-20)

- Updated the resolved Pattern template node to retain the referencing element's original parent pointer. This keeps CSS computed-value inheritance (notably `transform: inherit`) anchored to the real parent chain instead of an artificial detached clone.
- Added two grouped public-render tests in the existing `pattern_test.go`: inherited CSS transform from the original parent, and a derived Pattern's own CSS transform while inheriting tile content/geometry from its href template.
- **Status:** implementation and regressions committed; exact-HEAD CI execution pending. This is not yet counted as verified protocol coverage.
- **Next:** inspect exact-HEAD CI. If green, continue CSS transform-origin/transform-box applicability and mixed-unit transform combinations; if red, fix the failing path before adding scope.


## L2311 — Pattern transform-origin reference box (2026-12-20)

- CSS Transforms Level 1 explicitly includes SVG paint servers among transformable elements and specifies that a Pattern has no own bounding box; percentage `transform-origin` resolves against the referencing graphics element's reference box.
- Updated Pattern sampling to resolve the origin against the target bounds already passed through the shared paint pipeline, then compose the pivot around the implicit Pattern-units conversion and Pattern transform.
- Added a public-render regression to existing `pattern_test.go` comparing `0 0` with `50% 50%` on a rotated Pattern; no new test file.
- **Status:** implementation and regression committed; exact-HEAD CI pending. `transform-box` keyword-specific reference-box selection remains a separate follow-up and is not claimed complete.


## L2312 — Pattern transform coordinate-space ordering (2026-12-20)

- Corrected Pattern sampling composition: `patternTransform` is applied in the referencing user coordinate system; the `objectBoundingBox` tile-coordinate mapping is composed afterward.
- This prevents a translation in user units from being multiplied by the referencing object's width/height when `patternUnits="objectBoundingBox"`.
- Added `TestPatternTransformObjectBoundingBoxUsesReferencingUserSpace` to existing `pattern_test.go`; no new test file.
- **Status:** code and regression committed; exact-HEAD CI pending. This does not close the broader `transform-box` coverage item.


## L2313 — Correct Pattern transform post-multiplication (2026-12-20)

- Reconciled affine order with SVG 2 Paint Servers: `patternTransform` is post-multiplied to the implicit `objectBoundingBox`-to-user-space conversion. With this renderer's column-vector convention the composition is `objectBox * patternTransform`.
- Corrected the L2312 regression input from a unit translation to 0.125 normalized units for an 8-unit-wide target, which yields the intended one-user-unit displacement.
- Reused the existing Pattern test file. This corrects the prior L2312 implementation/order statement; no coverage percentage is claimed.
- **Status:** committed; exact-HEAD CI pending.


## L2314 — Align objectBoundingBox transform fixture with SVG units (2026-12-20)

- Corrected the L2312 pixel fixture: a normalized Pattern translation of 0.125 on an 8-unit-wide objectBoundingBox maps to one user unit after the implicit bounding-box conversion.
- The implementation's affine order remains `objectBox * patternTransform`, matching SVG 2's post-multiplication wording.
- Test remains grouped in `pattern_test.go`; exact-HEAD CI pending.


## L2315 — Verify normalized Pattern transform regression input (2026-12-20)

- Tightened the L2312 fixture edit to the named test function so its objectBoundingBox translation is explicitly `translate(0.125 0)` (8-unit target width → one user unit).
- This supersedes the earlier L2314 bookkeeping entry, whose broad replacement did not modify the intended test fixture.
- Exact-HEAD CI remains pending.
