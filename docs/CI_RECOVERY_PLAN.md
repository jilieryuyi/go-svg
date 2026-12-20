# CI Recovery Plan

Updated: 2026-12-20

This is the active validation gate for the SVG conformance work. It supplements
`SVG_CONFORMANCE_PLAN.md` and `SVG_PROTOCOL_COVERAGE.md`; it does not change
the conformance denominator or mark any feature accepted.

## Current baseline

- Branch: `main` only.
- Inspected HEAD: `7907e90e642ce5db867c2b076fc63c97e1c9b20b`.
- GitHub Actions run #18373 (`50616672785`): failed; `go vet ./...` succeeded.
- Run #18373 recorded 694 `--- FAIL` records (including nested subtests, not
  694 independently counted top-level tests).
- The run still panicked in `TestNestedSVGViewportIsRestoredWhenDescendantRenderingFails`;
  the earlier non-nil render-surface fixture change did not yet eliminate it.
- The same run exposed `unsupported SVG element: style` failures in stylesheet
  geometry rendering and a nil-map assignment panic in
  `TestSVGGeometryMinMaxConstraintsIgnoreUnsupportedCSSHosts`.
- Commits `b5b060bfef9724f2c5b19f7b1c58aa18aacd8091` (skip rendering `style`)
  and `7907e90e642ce5db867c2b076fc63c97e1c9b20b` (initialize test fixture map)
  are on `main`. Run #18374 is still in progress; #18375 is queued for the latest HEAD.
- No exact-head successful full test run, race run, or independent-renderer
  acceptance is available. Protocol coverage remains unaccepted; no percentage
  is advanced.

## Ordered recovery plan

| ID | Work item | Status | Progress |
|---|---|---|---:|
| CI-0 | Confirm main HEAD, branch inventory, latest Actions run and job logs | Complete | 100% |
| CI-1 | Restore a green `go test ./...` baseline; fix root causes before adding more features | In progress | 0% |
| CI-2 | Repair nested SVG viewport panic and add a safe failure/retry regression in the existing viewport test group | In progress | 0% |
| CI-3 | Repair enable-background scope, snapshot, compositing and allocation regressions in existing background test groups | Blocked by CI-1 | 0% |
| CI-4 | Repair geometry/stroke bounds and embedded SVG data-URI validation regressions in their existing module test files | Blocked by CI-1 | 0% |
| CI-5 | Run `go test ./...`, `go vet ./...`, and relevant race/budget tests on the exact main HEAD | Pending | 0% |
| CI-6 | Resume SVG 1.1 clause-by-clause coverage and independent-renderer comparisons | Pending | 0% |

## Failure clusters observed

1. Background filter inputs and background-scope lifecycle: snapshot publication,
   nested `new`/accumulate scopes, cache ownership, masks/clips and cleanup.
2. `enable-background`: presentation/style parsing, inheritance, region validation,
   child traversal and composited pixel results.
3. Viewport and geometry: nested SVG failure rollback, geometry bounds, transformed
   stroke bounds and unsupported paint handling.
4. Stylesheet geometry rendering: `style` nodes must be parsed for CSS but must
   not be sent through drawable-element dispatch. A first dispatch fix is on
   `main`, awaiting CI confirmation.
5. Embedded SVG resources: data-URI format rejection and oversized-input error
   precedence.
6. Context paint: expected alpha/compositing behavior.

These are observed failure clusters, not a claim that each cluster has one root
cause. Diagnose each against the exact source and failing assertion before editing.

## Working rules

- Continue directly on `main`; do not create feature branches.
- Keep tests for the same module together in existing test files.
- Fix implementation defects rather than weakening valid conformance assertions.
- Do not rerun a known-failing workflow as a substitute for a source fix.
- Mark a row complete only after the exact commit has successful evidence.
- Do not claim 100% SVG protocol coverage until the normative inventory,
  implementation, positive/negative tests, resource boundaries, execution and
  independent-renderer evidence all satisfy the documented acceptance policy.
