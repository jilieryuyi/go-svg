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

## L1330 — backdrop and paint built-in runtime collision matrix

Added `TestSVGFilterBackdropAndPaintBuiltinsCannotBeShadowedByResults` to the existing `filter_test.go`. Four public-render cases register a lime flood under the reserved name, then consume that name as the next primitive's input:

- `BackgroundImage` must sample the active red backdrop.
- `BackgroundAlpha` must produce the backdrop's alpha-only surface (approximately 128 alpha), not the opaque lime result.
- `FillPaint` must sample the target's red fill, excluding the blue stroke.
- `StrokePaint` must sample the target's red stroke, excluding the blue fill.

Together with L1326's `SourceGraphic` collision and L1329's `SourceAlpha` collision, this completes the six-name rendered collision matrix. L1328 separately covers all six names in dependency planning and named-region inference, plus case sensitivity.

Status: test committed to `filter_test.go`; Go execution and independent-renderer comparison remain unverified. No passing test or complete SVG protocol coverage is claimed.

## L1331 — unavailable backdrop and none-valued paint inputs

Added `TestSVGFilterBackdropAndNonePaintInputsAreTransparentWhenUnavailable` to the consolidated `filter_test.go`. Four rendered cases assert a fully transparent result when:

- `BackgroundImage` is requested without an enabled backdrop.
- `BackgroundAlpha` is requested without an enabled backdrop.
- `FillPaint` is requested for an element with `fill="none"`.
- `StrokePaint` is requested for an element with `stroke="none"`.

Existing tests already cover explicit `enable-background` regions, transformed and nested scope composition, inherited/currentColor paint, nested `feImage` backdrop pinning, and restoration after nested failures. This slice adds only the missing no-backdrop and none-paint render cases; no production change was made.

Status: test committed at `3ad3e04b7d99f252e5e955b17d35d0bf5a819b73`. Go execution and independent-renderer comparison remain unverified.


## L1332 — nested enable-background scope snapshots

Source review in `engine.go` confirms the SVG 1.1 distinction: an omitted declaration computes to the initial `accumulate` value, while only the explicit `inherit` keyword copies the parent's computed value. A child `new` scope is a separate backdrop owner; `seedCurrentBackgroundScope` seeds nested scopes from the ancestor's accumulated surface plus the current destination.

Added `TestSVGFilterNestedEnableBackgroundScopesPreserveBackdropInputs` to the consolidated `filter_test.go`. It renders the same nested backdrop fixture with the child declaration omitted, `inherit`, and `new`, and compares the resulting pixels. The fixture consumes both `BackgroundImage` and `BackgroundAlpha`, checking that all three paths begin with the same already-published ancestor backdrop.

Status: test committed at `e9c06db9a4792fb8a01f47c69fc592608520dce3`. The Go test has not been executed; the pixel-equivalence assertion remains unverified. No production change was made.

## Next slice — L1333

Audit background snapshot publication timing around nested containers with filters: distinguish pixels painted before entering the child, earlier siblings inside the child, and the child's own filtered output. Verify both backdrop channels and confirm that a nested `new` scope is published to its parent only after successful completion. Add failure/retry coverage only where existing nested `feImage` cleanup tests do not already cover the same resource-restoration invariant.
