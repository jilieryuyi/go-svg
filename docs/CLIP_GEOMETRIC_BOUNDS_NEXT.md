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

## Next sequence

1. L1160: cover singular and near-singular affine transforms, ensuring clip mapping is deterministic and invalid geometry is rejected or handled according to the implementation's documented contract.
2. L1161: add explicit non-finite and extreme-magnitude geometry inputs, checking safe rejection and resource bounds.
3. Reconcile each case with the applicable SVG 1.1 clipping and coordinate-system clauses; update the static clause ledger and protocol coverage inventory with evidence and explicit unsupported areas.
4. Run the focused clip tests, `go test ./...`, and `go vet ./...`; compare supported behavior with an independent SVG renderer before marking acceptance complete.

GitHub Actions runner allocation remains temporarily non-blocking as requested. This waiver is not a passing CI result. No protocol-coverage percentage is claimed from these focused regressions alone.
