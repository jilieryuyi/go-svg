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


## L2514 — Current-main CI evidence and Filter Background Inputs triage (2026-12-21)

- Active branch: `main`; exact inspected HEAD: `69a17291aa8180506429bf9ac6d472d79fa9ced5`. No branch change.
- Exact-HEAD push Run #18689 (ID `50704419026`) is pending; its Test job `156460562655` remains queued with no steps. Current-head Test/Vet evidence is unavailable.
- Retrieved completed Run #18686 job diagnostics (HEAD `9e7a90faad63f4870d92e8baf9cc48883b4aeac2`): Test failed and Vet passed. The Go test log contains 3,537 failure markers. The leading cluster includes BackgroundAlpha materialization/budget/retry failures, nested feImage/Pattern backdrop isolation, transformed nested-SVG background regions, and a separate ClipPath geometry failure. These historical results must not be attributed to current HEAD without a current-head run.
- Static source trace confirms BackgroundAlpha has two paths: alpha copied from an already materialized BackgroundImage raster, or a direct alpha-only raster resample. No source-only root cause is established yet; do not change expected pixels or budget assertions speculatively.
- Plan status: P0 exact-head validation/CI failure triage — in progress (0% resolved; current run queued); P1 BackgroundAlpha snapshot + raster-coordinate + composite-input isolation — in progress (source traced, runtime root cause 0%); P2 SVG 1.1 Filter Effects primitive/region conformance audit — ongoing; overall protocol acceptance remains open and no coverage percentage is claimed.
- Next: (1) inspect exact-head Run #18689 when it starts; (2) isolate the first deterministic BackgroundAlpha alpha-output failure with a focused fixture in existing `background_test.go`; (3) separately account for early SourceGraphic release when interpreting historical pixel-budget failures; (4) fix only demonstrated production defects and preserve strict pixel/budget assertions; (5) continue normative Filter Effects clause audit and independent-renderer comparisons. CI queue/failure does not pause independent development.
