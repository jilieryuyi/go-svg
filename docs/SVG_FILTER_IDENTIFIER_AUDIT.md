# SVG Filter Identifier Audit — L1327

Date: 2026-12-18

Scope: Filter Effects Level 1 common primitive attributes, CSS `<custom-ident>` result names, XML attribute normalization, dependency planning, runtime lookup, and named input-region propagation.

## L1327 — Unicode and escaped-whitespace identity

Added `filter_identifier_unicode_test.go` as one consolidated Filter-module regression file. It covers:

- Rendered lookup for non-ASCII Latin and Greek result identifiers.
- CSS escape-equivalent spellings where the result contains escaped whitespace and the input uses a hexadecimal escape.
- Exact code-point identity for composed and decomposed accented identifiers; Unicode normalization must not silently merge distinct identifiers.
- Named input-region propagation using the same normalized storage key as runtime input lookup.
- Separation between ordinary Unicode keys and protected whitespace-bearing keys.

No production behavior change was made because the source-level audit found the existing XML normalization and identifier storage path intended to preserve these distinctions.

Status: source-level regression committed; Go execution and independent-renderer comparison remain unverified. Do not count this slice as accepted conformance.

## Next slice — L1328

Audit the full set of built-in filter input keywords (`SourceGraphic`, `SourceAlpha`, `BackgroundImage`, `BackgroundAlpha`, `FillPaint`, and `StrokePaint`) against custom result-name collisions. Verify exact spelling, case sensitivity, parser normalization, dependency planning, runtime lookup, and input-region handling. Keep the cases grouped in the existing Filter test inventory and avoid creating multiple narrow test files.
