# SVG conformance L1366 — custom-property rollback boundaries

Date: 2026-12-18  
Branch: `main`  
Starting commit: `5cdc5c1f71ad0690a54ff8f4b81d19c412a90fee`

## Objective

Close the computed-value boundary between CSS custom-property cascade keywords and CSS-wide keywords produced by `var()` substitution for SVG 1.1 `clip`.

These cases are not interchangeable:

1. A custom property whose entire specified value is `revert-layer` performs rollback in the custom-property cascade. The consuming `clip: var(--x)` must receive the resulting lower-layer/inherited custom-property value, or become invalid if no value remains.
2. A `var()` fallback that produces `revert-layer` after substitution is a CSS-wide keyword on the consuming `clip` declaration and must roll back the `clip` cascade.
3. If the winning inline `clip` declaration becomes invalid at computed-value time, it computes as `unset` (the initial value `auto` for this non-inherited property). It must not reveal a lower-priority stylesheet declaration or presentation hint.

## Scope and implementation approach

- Keep all regression cases in the existing `clip_test.go`; do not add another test file.
- Exercise stylesheet and inline custom-property declarations, lower named-layer fallback, no remaining custom-property value, `var()` fallback-produced rollback, and invalid inline substitution.
- Use direct computed-style assertions to isolate cascade semantics from viewport geometry and rasterization.
- Inspect the existing custom-property resolver and `styleFor` rollback path before changing production code. Only make a production change if a failing focused test demonstrates a defect.
- Preserve the current limited-origin model: user-origin stylesheets are not implemented, so `revert` returns the modeled initial value.

## Evidence status

- Added `TestSVGClipDistinguishesCustomPropertyRollbackFromVarFallback` to `clip_test.go`.
- Added a named lower-layer `clip` declaration as the oracle for fallback-produced `revert-layer`.
- **Authored — runtime unverified.** No claim is made that the new cases compile or pass. Focused Go tests, full `go test ./...`, `gofmt`, `go vet ./...`, race validation, and independent browser comparison remain pending.
- Existing GitHub Actions module/import failure remains non-blocking per the active development instruction.

## Next sequence

1. Run the focused clip regression group when a local Go environment is available; fix only demonstrated failures.
2. Audit whether the custom-property resolver correctly applies `revert`, `revert-layer`, `initial`, `inherit`, and `unset` to the custom property's own declaration before substitution, including inherited values and multiple rollback layers.
3. Verify invalid-at-computed-value behavior for stylesheet and inline consuming declarations, including presentation-hint fallback suppression.
4. Update the SVG protocol ledger with separate evidence for custom-property cascade rollback and consuming-property rollback; do not count unexecuted tests as verified coverage.
5. Select the next uncovered SVG 1.1 clause from the protocol ledger only after this boundary is validated.
