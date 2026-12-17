# SVG clip geometry bounds — next focused work

## Scope

Continue the SVG 1.1 static conformance inventory on `main`, with clipPath reference-box resolution as the active workstream. Keep related clip regressions consolidated; avoid splitting individual cases into separate files.

## L1156 — asymmetric Bézier extrema

- Add one regression using a cubic curve whose true x and y extrema occur at different interior parameters, neither at the midpoint.
- Compute the reference box from derivative roots, not the control-point hull.
- Compare an `objectBoundingBox` clip against equivalent `userSpaceOnUse` geometry mapped through the exact curve bounds.
- Retain antialiased-edge and following-sibling isolation assertions.
- Evidence status: authored; local Go execution and independent renderer comparison are not claimed.

## Follow-up sequence

1. L1157: combine asymmetric cubic extrema with a quadratic segment whose interior extremum changes one side of the reference box.
2. L1158: repeat the reference-box parity case under nested affine transforms and a non-zero viewport origin.
3. L1159: add negative-coordinate and near-degenerate curve-bound cases, including finite-value and complexity-limit behavior.
4. Reconcile the results with the SVG 1.1 clipping clauses and update the static clause ledger and protocol coverage inventory.
5. Run focused tests, `go test ./...`, and `go vet ./...` when a local Go environment is available; compare supported behavior with an independent SVG renderer before marking acceptance complete.

GitHub Actions runner allocation remains temporarily non-blocking as requested. This waiver is not a passing CI result.
