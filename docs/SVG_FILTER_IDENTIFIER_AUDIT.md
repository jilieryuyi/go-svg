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

## L1329 — runtime SourceAlpha collision regression

Added `TestSVGFilterSourceAlphaResultCannotShadowBuiltinInput` to the existing `filter_test.go`. The public `Render` path first registers a green flood under the result name `SourceAlpha`, then consumes `SourceAlpha` as the next primitive input. The expected output is the original source's alpha-only surface (approximately half alpha, with zero RGB), not the green named result.

This complements L1326's rendered `SourceGraphic` collision case and L1328's six-keyword dependency/region matrix. Source review confirms runtime lookup resolves built-in names before consulting the named-result map. No production change was indicated.

Status: committed at `fb7711493b1d223496919e712723ba4eef3eb296`; Go execution and independent-renderer comparison remain unverified.

## Next slice — L1330

Complete the remaining runtime collision matrix for `BackgroundImage`, `BackgroundAlpha`, `FillPaint`, and `StrokePaint`. Use compact rendered or direct filter-scope fixtures to prove each reserved input reads its proper backdrop/paint source even when a prior primitive registers a result with the same spelling. Keep tests in `filter_test.go` and avoid duplicate coverage already present for ordinary (non-collision) rendering.
