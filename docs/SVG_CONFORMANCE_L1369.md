# SVG conformance L1369 — inline custom properties and inherited var() references

Date: 2026-12-18  
Branch: `main`

## Scope and regression

Extended the existing `clip_test.go` coverage with `TestSVGInlineCustomPropertyKeywordsAndInheritedVarReferences`. It checks inline `revert` and `initial` as guaranteed-invalid, inline `inherit` and `unset` using the parent's computed custom-property values, preservation of the child's raw custom-property token stream, and nested `var()` resolution through an inherited parent token.

The test also confirms resolving the child's nested reference does not mutate or replace the parent's computed custom-property value.

## Implementation status

No production change was made in L1369. The existing inline declaration path in `cssCustomPropertyValue` is used, and the regression is intended to validate its interaction with inheritance and substitution.

## Evidence

**Authored — runtime unverified.** Go formatting, focused tests, full test suite, vet, and browser comparison remain outstanding. Do not count this as verified conformance until executed.

## Next phase — L1370

1. Audit CSS-wide keyword behavior and computed-value invalidity through SVG presentation properties other than `clip`.
2. Check whether `styleFor` and property-specific parsers consistently apply `var()` fallback and invalid-at-computed-value behavior.
3. Add a compact table-driven regression in the existing module test file.
4. Fix only demonstrated implementation defects, then update the protocol ledger with authored versus executed evidence.
