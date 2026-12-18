# SVG conformance L1372 — remaining style-field custom-property substitution

Date: 2026-12-18  
Branch: `main`

## Scope

Audited four remaining fields in `styleFor`: `font-size`, `stroke-width`, `vector-effect`, and `color-interpolation-filters`.

## Implementation

Updated `engine.go` to resolve custom properties and consumer `var()` fallbacks before property-specific parsing.

- `font-size`: invalid computed values and `unset` inherit; `initial` is 16 CSS px.
- `stroke-width`: invalid computed values and `unset` inherit; `initial` is 1; negative values are rejected as invalid.
- `vector-effect`: substitution is applied; it remains non-inherited, so invalid values and `unset` use the initial `none`; explicit `inherit` inherits.
- `color-interpolation-filters`: substitution is applied; accepted values are `auto`, `sRGB`, and `linearRGB`; invalid computed values and `unset` inherit; `initial` is `linearRGB`.

## Regression

Added `TestSVGRemainingStylePropertiesResolveCustomProperties` to the existing `clip_test.go`. Table-driven cases cover custom-property values, consumer fallbacks, invalid computed values, and CSS-wide inheritance behavior.

## Validation

**Implementation and regression authored — runtime unverified.** No Go formatter, focused/full test suite, vet, or browser comparison has been run. Confirm property value grammar and unit edge cases in runtime validation.

## Next L1373

Audit paint properties (`color`, `fill`, `stroke`) and their CSS-wide keywords after `var()` substitution. In particular distinguish invalid computed values from valid-but-unsupported paint syntax, ensure inherited values are restored correctly, and test `currentColor` dependencies. Then review rollback keywords produced by substitution against actual cascade-layer state rather than mapping them indiscriminately to initial values.
