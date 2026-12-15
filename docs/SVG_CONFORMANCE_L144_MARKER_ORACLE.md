# SVG conformance — L144 marker Pattern transform oracle

Date: 2026-12-15

## Increment

Added `pattern_marker_context_noncommuting_transform_oracle_test.go`.

The fixture samples pixel `(0,0)`, outside the host rectangle and inside its auto-oriented marker, so the sample is marker-only. A narrow `userSpaceOnUse` Pattern stripe distinguishes the non-commuting transform orders:

- `scale(2 1) translate(.5 0)`: the sample maps to Pattern x=1.75 (modulo the 2-unit tile), so it must be transparent.
- `translate(.5 0) scale(2 1)`: the sample maps to Pattern x=0, so it must be opaque red.

This is an absolute spatial oracle; it does not rely only on equality between two potentially equally misplaced renders.

## Status and remaining acceptance work

**Regression-authored — unverified.** The test has been committed but has not been executed in this environment. Do not treat it as passing or as closing L144.

1. Run the focused marker oracle and the related Pattern/Marker tests.
2. Run `go test ./...` and `go vet ./...` locally when available.
3. Compare the exact pixel `(0,0)` with a named independent SVG renderer and record its version.
4. Add equivalent absolute marker-region samples for both disjoint host instances under `objectBoundingBox`, using geometric (stroke-excluded) host bounds.
5. Add the `context-stroke` counterpart and verify Pattern href inheritance, transform override/reset, mixed coordinate units, and per-instance isolation.

GitHub Actions/CI failures remain intentionally outside this acceptance gate for the current development pass. L144 stays **OPEN** until runtime execution and independent-renderer agreement are recorded.


## Context-stroke counterpart

Added `pattern_marker_context_stroke_noncommuting_transform_oracle_test.go`. It uses a marker whose triangle is filled by `context-stroke`, while the host path's stroke is painted by the href-derived Pattern. The same non-commuting transform pair is sampled at marker-only pixel `(0,0)`; the test expects transparent for scale-then-translate and opaque red for translate-then-scale.

This counterpart is also **regression-authored — unverified**. It must be run and compared with an independent renderer. Both marker tests currently use userSpaceOnUse; objectBoundingBox host-instance absolute samples remain a separate acceptance task.
