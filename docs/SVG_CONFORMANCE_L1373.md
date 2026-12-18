# SVG conformance L1373 — paint substitution and inherited-state preservation

Date: 2026-12-18  
Branch: `main`

## Scope and findings

Audited `color`, `fill`, and `stroke` handling after custom-property substitution. These properties already resolve `var()` before parsing, but successful substitution does not guarantee a valid property value.

A concrete state-integrity defect existed for `fill` and `stroke`: when substitution produced an invalid paint token, the parser left the inherited color/reference mostly intact but cleared the paint-context flag. This could detach inherited context-paint metadata from the inherited paint value.

## Implementation

Updated `engine.go` so invalid substituted `fill` and `stroke` values compute as unset and restore the complete inherited state:
- paint color and resource reference;
- context-paint flag;
- context bounds;
- context transform and user transform.

The `color` path already preserves the inherited `currentColor` when a substituted token is not a valid color. This behavior is now included in regression coverage.

## Regression

Added to the existing `clip_test.go`:
- `TestSVGInvalidSubstitutedPaintPreservesInheritedState`: verifies invalid substituted paint tokens preserve inherited colors, references, currentColor, and all paint-context metadata.
- `TestSVGPaintCustomPropertyFallbackAndCurrentColor`: verifies consumer fallback to `currentColor` for both fill and stroke.

## Validation

**Implementation and regression authored — runtime unverified.** Go formatting, focused/full tests, vet, and browser comparisons have not been run. This change addresses invalid-at-computed-value fallback state; it does not claim complete SVG paint grammar or external paint-server conformance.

## Remaining work / L1374

Review paint grammar and paint-server fallback behavior (including malformed URL plus fallback, valid unresolved references, and context paint). Separately design cascade-aware handling for `revert` and `revert-layer` produced by custom-property substitution; do not treat them as generic invalid values or blindly map them to initial values.
