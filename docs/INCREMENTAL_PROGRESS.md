# Incremental Development Progress

Last updated: 2026-12-19

## Working rules

- Work directly on `main`; do not create development branches or pull requests.
- Prioritize SVG 1.1 / SVG 2 protocol semantics and observable rendering behavior.
- Keep tests grouped by module in existing test files; avoid one-feature-per-file proliferation.
- Track implementation, regression authoring, runtime execution, independent-renderer comparison, and acceptance separately.
- GitHub Actions failures are temporarily waived as a development blocker by user request. Do not weaken workflows or describe skipped checks as passing.

## Current plan status

| Workstream | Status | Progress / acceptance |
|---|---|---|
| Pattern paint servers | Implementation and regression inventory substantially complete | Formal acceptance pending local tests, specification review, and reference-renderer comparison; see `PATTERN_ACCEPTANCE.md`. |
| SVG 1.1 static clause audit | In progress | Continue clause-by-clause reconciliation against source and grouped tests; historical gaps must be marked superseded when later implementation exists. |
| CSS selector parsing and matching | In progress through L1778 | Shared selector budget covers structural pseudo-class sibling scans and sibling candidate collection; parser/scanner byte work and some ancestor-boundary scans remain unmetered. |
| foreignObject bounded XHTML | Partial implementation | Not browser-equivalent HTML/CSS. Continue only with explicit, bounded semantics and fail-closed unsupported cases. |
| Text layout and font abstraction | Planned major workstream | See `TEXT_LAYOUT_PLAN.md`; do not claim complete SVG text support. |
| SVG protocol coverage goal | Ongoing; 100% remains the target, not a measured current result | Maintain clause-level evidence and explicit unsupported/partial status. |
| Local Go validation | Not verified in this remote editing pass | Run focused tests, `go test ./...`, and `go vet ./...` when a working Go environment is available. |
| GitHub Actions | Temporarily waived | Infrastructure/package-loading failures are not treated as successful validation. |

## Latest increments

### L1779 — CSS selector parser and ancestor traversal budget audit (planned)

**Starting point:** L1778 added shared budget debits to structural pseudo-class sibling scans, adjacent/general-sibling matching, and `:has()` sibling candidate collection. The L1778 record explicitly leaves parser/scanner byte work and some ancestor-boundary checks unmetered.

**Plan:**
1. Trace selector tokenization, escape decoding, compound-selector parsing, nested selector lists, and malformed-input recovery. Identify every loop whose work scales with selector bytes, tokens, nesting depth, or selector-list size.
2. Trace ancestor traversal for descendant and child combinators and relative `:has()` matching. Ensure the same mutable evaluation budget reaches every nested selector operation and that failed/exhausted evaluations terminate deterministically.
3. Add grouped adversarial tests to the existing `gradient_test.go`: long escaped identifiers, deeply nested functional pseudo-classes, large selector lists, long ancestor chains, malformed closing delimiters, and budget exhaustion at each boundary.
4. Avoid charging the same work twice accidentally; document what each debit represents and distinguish byte/token/node costs.
5. Make a production change only where the audit demonstrates an unmetered path or inconsistent budget propagation. Keep normal selectors within the established budget and preserve existing match semantics.
6. Update `SVG_CONFORMANCE_PLAN.md`, `SVG_PROTOCOL_COVERAGE.md`, and this progress log with exact scope and evidence. Do not mark the selector module accepted based on source inspection or authored tests alone.

**Acceptance gates:**
- Source audit: pending.
- Implementation: pending; no production change claimed yet.
- Regression authoring: pending.
- Runtime execution: 0% (not run in this remote editing pass).
- Independent browser comparison: 0% (not run).
- Acceptance: 0%.

**Status:** planned next increment on `main`; L1778 remains the latest implemented selector-budget checkpoint. This entry is a plan, not a claim that L1779 implementation has begun or passed tests.

## Earlier progress history

Earlier L1712–L1770 increment details remain in the Git history. Their implementation and regression-authoring claims are not equivalent to runtime execution or formal conformance acceptance; preserve that distinction during subsequent audits.
