# SVG conformance L1367 — custom-property rollback chains

Date: 2026-12-18  
Branch: `main`  
Starting commit: `5da1bfc28b1948d3f76382314a3e6dd40caebee8`

## Objective

Validate that CSS-wide rollback keywords on custom-property declarations are resolved in the custom property's own cascade, before the consuming SVG property parses the substituted token stream.

## Scope

Keep all related regression coverage in the existing `clip_test.go`. This phase covers:

1. Multiple consecutive `revert-layer` declarations across normal cascade layers.
2. The reversed layer order for important declarations.
3. Inheritance after all local declarations have been removed by layer rollback.
4. Invalid-at-computed-value custom-property substitution: a winning custom property containing an unresolved `var()` must not expose a lower-priority declaration; the consuming `var()` fallback is used instead.
5. The distinction between raw custom-property cascade selection and later `var()` substitution.

## Implementation review

The current `cssCustomPropertyValue` implementation collects matching stylesheet and inline candidates, ranks importance/layers/specificity/source order, and removes every candidate in the winning layer when the winner is `revert-layer`. It recursively checks the parent when no local candidate remains. A winning ordinary custom-property token stream is returned without attempting to reveal lower declarations when later `var()` substitution fails.

This phase adds focused tests around those boundaries. No production change is justified unless an executed test demonstrates a mismatch.

## Regression additions

Added `TestSVGCustomPropertyRollbackAcrossLayersAndComputedInvalidity` to `clip_test.go`. It checks normal multi-layer rollback, important-layer rollback under reversed ordering, invalid winning custom-property values, consumer fallback behavior, and inherited values after local rollback.

## Evidence status

**Authored — runtime unverified.** The GitHub connector can update repository files but does not provide a local Go execution environment in this session. The new test has not been compiled or run. Do not count it as verified protocol coverage.

Required validation when a Go environment is available:

- `gofmt -w clip_test.go`
- `go test ./... -run 'TestSVG(Clip|CustomProperty)'`
- `go test ./...`
- `go vet ./...`
- Independent browser/reference comparison for computed custom-property values.

The pre-existing GitHub Actions module/import failure remains non-blocking per the active development instruction.

## Next sequence

1. Execute L1366 and L1367 focused regressions and correct only demonstrated failures.
2. Audit `revert`, `initial`, `inherit`, and `unset` on custom properties, including inherited custom-property values and nested `var()` dependencies.
3. Audit invalid-at-computed-value behavior for custom properties used by SVG presentation properties, not only `clip`.
4. Update the protocol ledger with separate authored and executed evidence.
5. Select the next uncovered SVG 1.1 clause only after this cascade boundary is validated.
