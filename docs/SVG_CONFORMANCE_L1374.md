# SVG conformance L1374 — paint-server fallback through custom properties

Date: 2026-12-18  
Branch: `main`

## Audit

Reviewed the existing SVG paint-server path and context-paint integration. The renderer already retains a parsed `url()` reference and optional fallback paint, then uses the fallback when a local paint server is missing, has the wrong element type, or cannot produce a usable paint (including cyclic gradient references). The remaining L1374 gap was regression evidence that custom-property substitution preserves this grammar end-to-end.

## Regression additions

Added two integration tests to the existing `context_paint_test.go` module:
- `TestContextFillCustomPropertyPreservesMissingPaintServerFallback`: a custom property expands to a missing gradient URL plus a color fallback; `context-fill` in a referenced `use` subtree receives the fallback.
- `TestContextStrokeCustomPropertyPreservesWrongTypePaintServerFallback`: a custom property expands to a URL targeting a non-gradient element plus a color fallback; `context-stroke` receives the fallback.

These tests extend the existing missing-resource, wrong-type, and cyclic-gradient context-paint cases without creating another test file.

## Implementation decision

No production code change was justified by this audit: the existing paint parser and resource-resolution path already preserve the URL fallback token sequence after substitution. This stage adds targeted integration coverage rather than duplicating or destabilizing the paint-server resolver.

## Validation

**Regression authored — runtime unverified.** No Go formatting, focused/full tests, vet, or browser comparison has been run. These tests must be executed before treating the behavior as verified.

## Next L1375

Address CSS-wide rollback keywords after `var()` substitution. The current style resolver needs a shared cascade-aware rollback mechanism that can identify the winning declaration source, origin, importance, and layer, then continue the cascade below the appropriate origin/layer. Avoid adding more per-property special cases or silently treating `revert` / `revert-layer` as generic invalid paint values.
