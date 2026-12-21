## L2509 — CI cancellation correction and BackgroundAlpha investigation (2026-12-21)

- Active branch: `main`; current exact HEAD `c0a93bf35dec6a984b3a66ace4ecedd721168be7`.
- Correct status: #18676 and #18677 are cancelled; #18678 is queued and has not started its test job. Do not describe any as running or passing.
- Run #18672 logs provide reproducible evidence: multiple integration tests expected `ErrTemporaryPixelLimit` but received nil; other BackgroundAlpha graph cases output alpha 0. Direct alpha-surface helper tests are not sufficient to validate the public Filter execution path.
- Next: trace `applySVGFilter` invocation setup, budget reservation, BackgroundAlpha lookup and cleanup against the failing grouped tests. Fix the root cause; keep regressions in `background_test.go`; run exact-HEAD Actions and report test/vet independently. No coverage credit until verified.


## L2510 — Filter SourceGraphic lifetime reduction (2026-12-21)

- Implementation landed on `main`: `b59a468ffd2f64b9e77ab76bba4a4ea6b27842bd`.
- SourceGraphic now has an explicit release callback and is released immediately after its final direct consumer in the primary filter dependency graph. Both SourceGraphic and SourceAlpha dependencies are included in the last-use calculation; the initial CURRENT fallback is accounted for.
- A SourceAlpha raster that has already been materialized is separately owned, so releasing SourceGraphic does not invalidate later alpha reads.
- Existing grouped BackgroundAlpha budget/retry tests provide regression coverage; no new test file was introduced.
- Validation: exact-source-head Run #18681 (`50703244374`) is pending / Test queued. No passing status or coverage increase is claimed.
- Next: inspect exact-head CI; then address remaining BackgroundAlpha alpha-output behavior and nested feImage snapshot isolation.
