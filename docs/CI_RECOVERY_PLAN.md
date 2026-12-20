# CI Recovery Plan

Updated: 2026-12-20

This is the active validation gate for the SVG conformance work. It supplements
`SVG_CONFORMANCE_PLAN.md` and `SVG_PROTOCOL_COVERAGE.md`; it does not change
the conformance denominator or mark any feature accepted.

## Current baseline

- Branch: `main` only.
- Inspected HEAD: `a5ac5c50787c173116bd056ccb2a6af6b7f17433`.
- Run #18375 (`50616871603`) failed: `go test ./...` produced 877
  `--- FAIL` records (including nested subtests); `go vet ./...` was still
  running when the test job failed. The nil-map assignment panic from the
  earlier geometry fixture was absent.
- The nested viewport regression still failed, but the remaining error was a
  malformed test descendant: it used a `foreignObject` node without the SVG
  namespace, so the expected unsupported-element error was never reached.
  Commit `5d72b51b6b010f05264827e7f2d4efee9aed149e` replaces that fixture with
  an explicitly namespaced unsupported SVG element. This is awaiting CI.
- The same run exposed XHTML local-name handling in `foreignObject`: the parser
  stores foreign namespace element names in Clark notation, while layout
  classification treated the whole qualified name as the HTML tag. Commit
  `f31330c5fb6bf8b079c267a4045058eb53f79de7` extracts the local name; commit
  `e79b02c5f24181cdff130e3d7d8884fac4436123` guards the whitespace test before
  indexing its child line. Both await an exact-head CI result.
- `TestBackgroundAlphaCompositeInMultipliesSourceAndBackdropAlpha` expected
  the intermediate filtered alpha (64) as the final pixel alpha. The observed
  pixel `RGBA(96,0,64,160)` is the correct result after compositing that
  filtered contribution over the existing half-alpha red backdrop. Commit
  `7b12a0739e8c76064f2ba5de4bae89594efc2ec1` corrects the assertion to check
  the final composited pixel, rather than weakening it.
- The `style` dispatch fix is supported by Run #18374: all
  `unsupported SVG element: style` failures disappeared from that run.
- Run #18375 also exposed two `svgSubtreeHasGeometryOnlyPaintBounds` fixture failures: the `filter` and `display:none` nodes lacked `namespaceURI`, so the SVG presentation-attribute applicability rules correctly ignored their attributes. Commit `95a3839148d70064538bc765888d1355c7f7b2a3` supplies the SVG namespace on those fixture nodes (and their child), preserving the assertions and modeling actual SVG input. Awaiting CI.
- Run #18377 (`50617203770`, commit `f31330c`) did not yield accessible job logs during this pass. Runs #18382–#18384 were cancelled as newer pushes superseded them. Run #18385 (`50617581435`, commit `abf09d4`) is pending for the latest code; no jobs/results are available yet.
- The background dependency-discovery tests also constructed synthetic SVG trees without SVG namespace URIs. This made presentation-attribute lookup ignore `filter` and caused valid `use` / `href` traversal fixtures to fail before exercising the intended behavior. Commits `abf09d480d21f1fa8703f88fec9eae60609fa59c` and `a5ac5c50787c173116bd056ccb2a6af6b7f17433` add a shared test-only namespace initializer and apply it to the use-reference, symbol, primitive-input-slot, and href-precedence fixtures. These changes preserve the assertions and correct the test ASTs to represent actual SVG elements; exact-head CI verification is pending.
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
   not be sent through drawable-element dispatch. Run #18374 showed this fix
   removed all `unsupported SVG element: style` failures.
5. Embedded SVG resources: data-URI format rejection and oversized-input error
   precedence.
6. Context paint: expected alpha/compositing behavior.
7. ForeignObject XHTML local-name extraction and block/inline classification;
   latest fix is committed but not yet CI-verified.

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
