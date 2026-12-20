# SVG conformance L1371 — inherited presentation-property substitution

Date: 2026-12-18  
Branch: `main`

## Finding

The inherited presentation-property paths for `fill-rule`, `clip-rule`, `stroke-linecap`, `stroke-linejoin`, `stroke-miterlimit`, `stroke-dasharray`, `stroke-dashoffset`, and `visibility` interpreted raw `styleProperty` values. Custom-property references were not consistently substituted before keyword handling or validation.

## Implementation

Updated `styleFor` in `engine.go` to resolve custom properties and consumer fallbacks before parsing these values. Invalid computed values use unset behavior, which means inheriting the parent for these inherited properties. Added validation for the supported keyword/value sets, positive stroke miter limits, and numeric dash offsets. Dash-offset continues to use the existing SVG/CSS length parser rather than a narrower float-only parser.

## Regression

Added `TestSVGInheritedPresentationPropertiesResolveCustomProperties` to `clip_test.go`. Table-driven cases cover:
- direct custom-property values across all eight properties;
- consumer-provided `var()` fallback values;
- invalid-at-computed-value behavior inheriting the parent's computed values.

## Validation

**Implementation and regression authored — runtime unverified.** No `gofmt`, focused/full Go tests, vet, or independent browser comparison has been run. Review the supported `stroke-linejoin` keyword set and SVG length-unit coverage during runtime/browser validation.

## Next L1372

Audit remaining SVG style fields and property-specific parsers for unresolved `var()`, invalid-value fallback, and CSS-wide keywords. In particular review `font-size`, `stroke-width`, `vector-effect`, `color-interpolation-filters`, and paint properties. Separate actual cascade rollback semantics for substituted `revert`/ `revert-layer` from invalid-at-computed-value behavior.
