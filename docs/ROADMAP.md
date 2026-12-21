## L2510 — Filter SourceGraphic lifetime reduction (2026-12-21)

- Implementation landed on `main`: `b59a468ffd2f64b9e77ab76bba4a4ea6b27842bd`.
- SourceGraphic now has an explicit release callback and is released immediately after its final direct consumer in the primary filter dependency graph. Both SourceGraphic and SourceAlpha dependencies are included in the last-use calculation; the initial CURRENT fallback is accounted for.
- A SourceAlpha raster that has already been materialized is separately owned, so releasing SourceGraphic does not invalidate later alpha reads.
- Existing grouped BackgroundAlpha budget/retry tests provide regression coverage; no new test file was introduced.
- Validation: exact-source-head Run #18681 (`50703244374`) is pending / Test queued. No passing status or coverage increase is claimed.
- Next: inspect exact-head CI; then address remaining BackgroundAlpha alpha-output behavior and nested feImage snapshot isolation.


## L2511 — SourceGraphic last-use regression coverage (2026-12-21)

- Added table-driven tests in existing `filter_test.go`; no new test file.
- Covered direct SourceGraphic and SourceAlpha dependencies, omitted first-input CURRENT fallback, secondary-input reads, disconnected non-primary trees, and multiple direct uses.
- Test commit: `86b6a2e0daf705b5a0ef8e02680ef400e8626446`.
- Validation: source-head run #18681 was cancelled before starting; test-head run #18683 (`50703498824`) was queued. No green validation or protocol coverage credit is claimed.
- Next: validate the combined source + test changes on the next exact HEAD, then return to BackgroundAlpha output and allocation failures.
