## L2511 — SourceGraphic last-use regression coverage (2026-12-21)

- Added table-driven tests in existing `filter_test.go`; no new test file.
- Covered direct SourceGraphic and SourceAlpha dependencies, omitted first-input CURRENT fallback, secondary-input reads, disconnected non-primary trees, and multiple direct uses.
- Test commit: `86b6a2e0daf705b5a0ef8e02680ef400e8626446`.
- Validation: source-head run #18681 was cancelled before starting; test-head run #18683 (`50703498824`) was queued. No green validation or protocol coverage credit is claimed.
- Next: validate the combined source + test changes on the next exact HEAD, then return to BackgroundAlpha output and allocation failures.


## L2512 — SourceGraphic / SourceAlpha ownership regression (2026-12-21)

- Added `TestSVGFilterInvocationReleasesSourceGraphicAfterLastUse` in existing `filter_test.go`; no new test file.
- Verifies early SourceGraphic release frees only its own pixel reservation, cached SourceAlpha remains readable and reusable, SourceGraphic lookup is no longer available, and repeated release plus Close does not double-release budget.
- Test commit: `0b7e9a9cbcae30d68b726a0da0dc11350295e9ed`.
- Validation: prior exact-head run #18684 was queued before this test commit; the new commit triggers its own validation. No local test run or passing CI is claimed.
- Next: validate the exact test head; investigate BackgroundAlpha integration and nested feImage/Pattern snapshot isolation.
