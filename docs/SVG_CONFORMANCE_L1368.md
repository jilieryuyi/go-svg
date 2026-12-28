# SVG conformance L1368 — custom-property CSS-wide keyword semantics

Date: 2026-12-18  
Branch: `main`

## Finding

Static review of `cssCustomPropertyValue` found that `revert` was treated like `inherit`/ `unset`. That is incorrect for custom properties when no lower origin is modeled: custom properties have a guaranteed-invalid initial value, and `revert` rolls back the author origin rather than inheriting the parent value. `unset`, by contrast, inherits because custom properties are inherited properties.

## Change

Updated `engine.go`: custom-property `revert` now returns the guaranteed-invalid initial value (`"", false`) in this renderer's modeled origins. `inherit` and `unset` continue to use the parent computed value; `initial` remains guaranteed-invalid.

Added `TestSVGCustomPropertyCSSWideKeywordInheritanceSemantics` to the existing `clip_test.go`. It covers `revert`, `initial`, `inherit`, and `unset` against a parent that supplies distinct values.

## L511 semantic correction

Author-origin `revert` on an inherited custom property now exposes the parent's computed custom-property value when no lower-origin declaration is represented (commit `47bb4304f`). It is not unconditionally the guaranteed-invalid value; `var()` fallback applies only when the inherited value is guaranteed-invalid or absent. `initial` remains guaranteed-invalid. The `paint_test.go` and `svg2image_test.go` revert expectations now assert this inherited semantics.

## Validation

**Authored — runtime unverified.** The GitHub repository connector can read and update source files but has not executed `gofmt`, `go test`, or `go vet`. The test must be run in a Go environment before this behavior is counted as verified.

## Next

L1369: cover custom-property CSS-wide keywords when declarations are inline, include nested custom-property references that inherit from ancestors, and ensure invalid computed values trigger the consuming property's fallback rather than a lower cascade declaration. Then broaden the same computed-value checks to SVG presentation properties beyond `clip`.
