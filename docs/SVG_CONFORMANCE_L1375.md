# SVG conformance L1375 — cascade rollback audit and substituted-keyword regression

Date: 2026-12-18  
Branch: `main`

## Audit findings

The current cascade implementation has two levels:
- `stylesheetPropertyExcludingLayers` selects stylesheet declarations while excluding rolled-back layers.
- `styleProperty` merges presentation hints, stylesheet declarations, and inline declarations.
- `styleFor` contains a dedicated, substantially more complete rollback loop for the legacy `clip` property. That loop resolves custom properties before interpreting `revert` / `revert-layer`, tracks the winning layer, and can continue when a lower declaration also produces a rollback keyword.

This behavior is not yet a shared cascade facility. Other presentation properties generally resolve `var()` after `styleProperty` has already selected the winner; therefore a substituted rollback keyword may currently be treated as an ordinary invalid value or property-specific default. Copying the `clip` block into every property would increase divergence and is not an acceptable solution.

## Regression additions

Extended the existing `TestNestedSVGClipRevertAndRevertLayerCascade` table in `clip_test.go` with:
- custom property expansion to `revert-layer`;
- consumer `var()` fallback expansion to `revert-layer`.

Both cases compare rendered output against the lower-layer baseline, exercising rollback after substitution rather than only literal CSS-wide keywords.

## Implementation decision

No production refactor was made in this stage. The audit establishes that the `clip` implementation is a useful behavioral reference but cannot safely be generalized by a text-level extraction: rollback requires retaining declaration source, importance, layer identity, and the exact cascade candidate sequence, including inline declarations. The next change should introduce a shared candidate model and resolver, then migrate `clip` first and other style consumers incrementally.

## Validation

**Regression authored — runtime unverified.** No Go formatter, focused/full test suite, vet, or browser comparison has been run.

## Next L1376

Implement a shared cascade candidate representation for presentation hints, stylesheet rules, and inline declarations. It must preserve origin, importance, layer, specificity, source order, and source kind. Implement post-substitution rollback on that candidate stream, including repeated `revert-layer` results and `revert` origin rollback. Migrate `clip` to the shared resolver before applying it to inherited paint and presentation properties. Keep unsupported user/UA origins explicit rather than pretending they are modeled.
