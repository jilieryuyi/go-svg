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


## L2513 — exact-head CI review and test coordinate correction (2026-12-21)

- Run #18686 (`50703711268`, HEAD `9e7a90f`) completed with Test **failure** and Vet **success**; 3,537 failure markers were recorded in the package log. This is not a passing baseline.
- The new SourceGraphic/SourceAlpha ownership test initially addressed an invocation raster with device-space coordinates. Corrected its sample to the raster bounds origin and its bounds assertion to `context.rasterBounds()` in commit `2291e0554eeeda688803b926547cc2d08a3c0e14`.
- Added a table case proving descriptive and `display:none` children do not shift filter execution indices (`1d677aa`).
- BackgroundAlpha zero-alpha and budget-error signatures are also present in earlier #18672 logs, predating the SourceGraphic lifetime optimization; root cause remains open.
- **Next:** validate the corrected exact HEAD, then trace BackgroundAlpha's captured surface, raster sample, and feComposite inputs with a focused regression.
