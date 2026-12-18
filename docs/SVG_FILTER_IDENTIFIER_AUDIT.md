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

## L1328 — built-in input keyword precedence and case sensitivity

Added two grouped regressions to the existing `filter_test.go`:

- `TestSVGFilterBuiltInInputKeywordsTakePrecedenceOverResultNames` checks all six built-in input keywords against colliding custom result names in dependency planning and named input-region inference.
- `TestSVGFilterBuiltInInputKeywordMatchingIsCaseSensitive` checks differently-cased spellings resolve as ordinary custom result identifiers.

The source audit compared the dependency planner, runtime lookup, and primitive-region resolver. All three check the six exact built-in spellings before consulting custom result maps. This preserves built-in precedence and exact-case custom-name identity; no production change was indicated.

Status: tests committed in `filter_test.go` at commit `d27fe195aaab435769c705f33edf8844aa74e54c`. Go execution and independent-renderer comparison remain unverified. No test pass or complete protocol coverage is claimed.

## Next slice — L1329

Audit built-in input rendering and scope semantics end-to-end, especially the distinction between an absent backdrop and a present backdrop, alpha extraction, and paint-server snapshots. Add compact rendered cases for `BackgroundImage`/`BackgroundAlpha`, verify `SourceAlpha` retains source alpha without source color, and ensure `FillPaint`/`StrokePaint` are isolated from each other and from the opposite paint channel. Keep related cases consolidated in `filter_test.go`; do not create a file per primitive.
