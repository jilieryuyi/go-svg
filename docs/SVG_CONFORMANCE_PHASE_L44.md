# SVG Conformance Phase L44 — Radial gradient focal radius and invalid-value matrix

Date: 2026-12-16

## Development constraints

- Work directly on `main`; do not create branches or pull requests.
- Keep the renderer dependency-free beyond the Go standard library and preserve the public API.
- Keep radial-gradient parser, inheritance, and raster regressions in the existing `gradient_test.go`; do not create one-file-per-case tests.
- Treat unexecuted tests and unavailable GitHub Actions runs as unverified, never as passing.
- Keep SVG 1.1 and SVG 2 differences explicit; do not publish a global conformance percentage without a fixed clause-level denominator and declared exclusions.

## Scope

Close a concrete SVG 2 paint-server gap around `radialGradient` focal-circle semantics, then build a reliable invalid-value/inheritance matrix.

The current renderer parses `cx/cy/r/fx/fy`, but has no `fr` field or focal-circle interpolation. SVG 2 defines `fr` as the radius of the start/focal circle, defaults it to zero, and includes it in the attributes inherited through gradient templates. The SVG Working Group's October 2026 resolution specifically called for more detailed WPT coverage of negative `r`/`fr` values and radial-gradient references rather than applying the generic negative-value fallback rule. The later December 10 editor's-draft change clarifies invalid values on a gradient with a template; preserve that distinction in tests.

## Work order

1. Add `fr` to the resolved radial-gradient model with the SVG 2 initial value of zero.
2. Resolve `fr` through local `href` / `xlink:href` inheritance; an explicitly specified value on the referencing gradient overrides the template value.
3. Implement the SVG 2 focal-circle interpolation for `fr > 0`, retaining the existing `fr = 0` path as a numerical compatibility baseline.
4. Add grouped pixel-level and direct resolver tests to `gradient_test.go` for:
   - zero and positive `fr`;
   - objectBoundingBox and userSpaceOnUse coordinate modes where the renderer has sufficient viewport context;
   - href inheritance, explicit override, missing value, and multi-level template chains;
   - concentric and offset focal/end circles, samples inside the focal circle, between circles, and outside the end circle;
   - negative, malformed, non-finite, and out-of-range `r/fr` values, with expectations tied to the current SVG 2 error-processing text and the radial-gradient-specific WG resolution.
5. Audit the resolver so an invalid template does not poison unrelated definitions and a derived gradient's own valid override is handled consistently with the applicable template error rules.
6. Run gofmt, focused gradient tests, `go test ./...`, and `go vet ./...` when a compatible local Go environment is available. Compare canonical fixtures with an independent renderer and record disagreements separately.

## Acceptance criteria

- `fr` changes actual radial-gradient pixels and is not merely parsed/stored.
- `fr` defaults to zero and inherits/overrides through the same-document gradient-template chain.
- The `fr=0` output remains pixel-identical to the pre-change implementation for existing fixtures.
- Numerical solving is finite and bounded for extreme coordinates and does not allocate unbounded resources.
- Invalid-value expectations distinguish direct attributes from values inherited through templates; do not silently generalize the October 2026 Working Group resolution.
- All new cases remain in `gradient_test.go`; no per-case test files are added.
- Documentation reports authored, executed, and reference-compared evidence separately.

## Follow-on work

After L44, continue the remaining paint-server reference matrix (Gradient/Pattern/Marker/ClipPath/Mask), then resume the Filter primitive families (merge, tile, and Gaussian blur). Keep the S0 clause inventory and static-rendering exclusions current before reporting any coverage percentage.


## Implementation progress — 2026-12-16

L44 implementation has started on `main`:
- `gradient.go`: add `fr` to the resolved gradient model, default it to zero, inherit it through gradient templates, and use focal-circle interpolation for radial-gradient sampling.
- Focal-circle sampling uses relative-coordinate normalization and stable quadratic roots; no-intersection regions are left unpainted, and a start circle that fully contains the end circle produces no gradient.
- `gradient_test.go`: add grouped direct and pixel-level cases for concentric/offset circles, interpolation, template inheritance/override, malformed inherited values, negative `fr`, cone clipping, containment, and non-finite inputs. No new test file was added.

Status: source and regression fixtures committed, but gofmt, focused/full Go tests, go vet, and independent-renderer comparison are still outstanding. The next L44 increment must cover negative `r/fr` across multi-level templates and focal-point-on-edge `spreadMethod="repeat"` weighted-average behavior. Do not mark this phase accepted until all validation gates are actually run.


L44 follow-up: the radial solver now also uses the SVG 2 two-circle model when the focal point lies outside the end circle, including the cone's transparent no-intersection region. Added an outer-boundary regression for the outside-focal-point case to the existing `gradient_test.go`. The focal-point-on-circle-edge `spreadMethod="repeat"` weighted-average rule is now implemented in the L44 follow-up; runtime and reference-renderer validation remain open.


L44 follow-up — focal point on the end-circle edge with repeat (2026-12-16):
- Implemented the SVG 2 / SVG Working Group resolution for the degenerate case where fr=0, the focal point lies on the end-circle perimeter, and spreadMethod=repeat.
- Samples in the outward half-plane now use the offset-weighted average of the piecewise-linear gradient stop ramp; inward samples continue through the ordinary radial solver.
- Added one grouped regression to gradient_test.go covering multiple outward samples and the inward control sample.
- Added multi-level href inheritance tests for negative r and fr, including valid derived overrides. These preserve the radial-gradient-specific invalid-value behavior instead of applying a generic fallback.
- This remains implementation evidence only. gofmt, focused/full Go tests, go vet, and independent-renderer comparison are still outstanding.

L350 follow-up — weighted-average channels and edge tolerance (2026-12-16):
- Added a non-uniform stop-offset regression with differing alpha values to the existing `gradient_test.go`; the test checks the offset-weighted integral for all RGBA channels and multiple outward samples.
- Added a focused ULP-boundary regression: exact and four-ULP inward/outward perturbations are treated as the circle edge, while a sixteen-ULP displacement is not.
- No test file was added.
- Status remains Implemented — unverified. Formatting, Go tests, vet, and independent-renderer comparison have not been run.
- Next: coordinate/template parity for objectBoundingBox and userSpaceOnUse, including gradientTransform and href/xlink:href inheritance/override; retain all radial-gradient cases in `gradient_test.go`.

L351 coordinate-system follow-up (2026-12-16):
- Added grouped tests in the existing `gradient_test.go` for non-square objectBoundingBox radial geometry, userSpaceOnUse sampling, gradientTransform translation, and href/xlink:href inherited units/transforms with explicit overrides.
- The tests include direct sampler controls for the focal center and intermediate interpolation. No separate test file was created.
- Status: committed source/test evidence, not runtime-verified. Run gofmt, focused gradient tests, full tests, vet, and independent browser/reference rendering before acceptance.
- Next: add end-to-end SVG rendering cases with non-zero target bounds and viewport-relative user-space coordinates; then finish remaining href template/error matrix.

L351 end-to-end follow-up (2026-12-16):
- Added public `Render` cases to `gradient_test.go`: objectBoundingBox on a non-square target with non-zero x/y origin, and userSpaceOnUse with a translated gradientTransform.
- The non-square bbox comparison accounts for pixel-center rounding with a small per-channel tolerance.
- Tests remain grouped in the existing gradient module file; no new file.
- Status remains Implemented — unverified. Runtime execution, formatting, vet, and browser/reference comparison remain outstanding.

L352 follow-up — radial objectBoundingBox percentage coordinates (2026-12-16):
- Added percentage-versus-unitless equivalence tests for cx, cy, fx, fy, r, and fr in the default objectBoundingBox mode.
- Pixel samples are compared on a non-square target with a non-zero origin.
- Added href inheritance and explicit percentage override cases.
- All tests remain in `gradient_test.go`; no new test file.
- Scope limitation: userSpaceOnUse percentage coordinates are not covered; they need viewport dimensions at paint-server resolution. This remains an explicit next implementation item.
- Status: committed, not executed or renderer-validated.

L353 implementation update — userSpaceOnUse gradient percentages:
- LinearGradient x1/x2 use viewport width; y1/y2 use viewport height.
- RadialGradient cx/fx use viewport width; cy/fy use viewport height; r/fr use normalized diagonal `sqrt(W²+H²)/sqrt(2)`.
- Passed viewBox dimensions from `renderTreeWithBudget` into gradient parsing.
- Preserved raw percentage values through href inheritance and resolve them in the final gradientUnits context.
- Added explicit-value and default-value tests for both gradient types, plus radial end-to-end rendering with a non-zero viewBox origin. All remain in existing `gradient_test.go`; no new test file.
- Still outstanding: nested viewport coverage, formatting, Go tests, and browser-reference comparison.

L354 nested viewport update:
- On entry to a nested `svg`, parse gradients declared in that subtree using its local viewBox dimensions (or nested viewport dimensions without viewBox).
- Overlay local gradient definitions on the inherited map for descendants; preserve outer gradients when there are no local definitions.
- Added two end-to-end regressions to existing `gradient_test.go`: nested radial percentage values with a non-zero viewBox origin, and outer gradient reuse inside a nested SVG.
- No new test file.
- Known gap: href template parents declared outside the nested subtree are not yet included in the local parse. Nested cross-viewport inheritance, browser comparison, gofmt, and Go tests remain pending.

L355 nested href inheritance:
- Nested viewport gradient parsing now receives document-wide gradient definitions as fallback templates.
- A local gradient can inherit stops and coordinate attributes from an outer gradient via href. Multi-level chains are resolved by the existing bounded resolver.
- Only definitions local to the nested subtree are returned for overlay; fallback templates do not replace outer scoped entries.
- Added one end-to-end regression in existing `gradient_test.go`; no new test file.
- Remaining: multi-level chain/cycle/error regressions, browser comparison, gofmt and Go tests.

L356 multi-level href coverage:
- Added grouped cases to existing `gradient_test.go`: outer-to-middle-to-local multi-level inheritance, local coordinate override, and cyclic href rejection.
- Verified in the parser test that inherited raw percentages are resolved against the nested viewport and stop content is inherited.
- No new test file.
- SVG 2 permits indirect paint-server template chains; bounded recursion remains in place.
- Remaining: render-level chain comparison, cross-type/invalid URL cases, browser checks, gofmt and Go tests.

L357 cross-type gradient href:
- SVG 2 permits linearGradient and radialGradient to reference either gradient type.
- Attribute inheritance is restricted to the referencing type's specified list: linear coordinates for linearGradient; radial coordinates for radialGradient. Both inherit gradientUnits, gradientTransform, spreadMethod and stops.
- Fixed the resolver so cross-type templates no longer leak incompatible coordinate values.
- Added two tests to existing `gradient_test.go` (radial-to-linear and linear-to-radial); no new test file.
- External URL resolution, browser comparison, gofmt and Go tests remain pending.

L357 follow-up: only same-type templates can contribute type-specific coordinate values. Unsupported coordinate attributes placed on a template of the opposite type are ignored; cross-type references still inherit the shared attributes and stops.

L358 gradientTransform:
- Added multi-level template-chain coverage (base → middle → derived).
- Verified omitted local transform inherits the template transform; a specified local transform replaces the inherited value rather than multiplying it.
- Added a nested-SVG render comparison to verify scoped template resolution preserves the transform.
- Tests remain grouped in `gradient_test.go`; no new test file.
- External-document href resolution, browser comparison, gofmt and Go tests remain pending.

L359 descriptive children and gradient stops:
- SVG 2 treats title, desc and metadata as descriptive content; they do not suppress template child-content cloning.
- Fixed stop inheritance so descriptive-only gradients inherit template stops, while a non-descriptive child suppresses inherited child content unless local stops are supplied.
- Local stop elements continue to replace template stops.
- Added parser cases and a render-equivalence regression to existing `gradient_test.go`; no new test file.
- Full SVG2 shadow-tree style behavior, browser comparison, gofmt and Go tests remain pending.
