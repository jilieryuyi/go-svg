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

## Next sequence

1. L1158: verify clipPath objectBoundingBox reference-box parity when the clipped element is under nested affine transforms and a non-zero viewport/viewBox origin. Construct the equivalent user-space clip after composing transforms; do not compare untransformed coordinate values across spaces.
2. L1159: add negative-coordinate and near-degenerate cubic/quadratic bounds, including finite-value and complexity-limit behavior.
3. Reconcile each case with the applicable SVG 1.1 clipping and coordinate-system clauses; update the static clause ledger and protocol coverage inventory with evidence and explicit unsupported areas.
4. Run the focused clip tests, `go test ./...`, and `go vet ./...`; compare supported behavior with an independent SVG renderer before marking acceptance complete.

GitHub Actions runner allocation remains temporarily non-blocking as requested. This waiver is not a passing CI result. No protocol-coverage percentage is claimed from these focused regressions alone.
