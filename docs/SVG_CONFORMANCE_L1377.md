# SVG conformance L1377 — shared clip resolver retains presentation hints

Date: 2026-12-19  
Branch: `main`

## Changes

Completed the clip migration follow-up on the shared `cssCascadeCandidates` / `resolveCSSCascadeCandidates` path. The legacy XML `clip` attribute is now represented as a synthetic lowest-priority presentation-hint candidate. Normal author declarations continue to outrank it; `revert-layer` can expose it after removing the winning author layer.

The resolver continues to treat author-origin `revert` as the initial value (`auto`) because user and UA origins are not modeled. This change does not claim general CSS origin support.

## Regression coverage

Extended the existing `TestNestedSVGClipInlineRevertLayerAndImportantLayerOrder` table in `clip_test.go` with:
- stylesheet `revert-layer` exposing the legacy `clip` presentation attribute;
- `var(--missing, revert-layer)` exposing the same hint after computed-value substitution.

No new test file was created.

## Validation

**Implemented — source only; runtime unverified.** No Go formatter, focused/full Go tests, vet, race checks, or independent renderer comparison were run during this remote edit. GitHub CI runner failures remain waived per the project instruction and are not treated as passing evidence.

## Next L1378

Extend the shared candidate/resolver pattern to inherited paint and presentation properties without duplicating per-property cascade loops. Preserve property applicability, grammar validation, invalid-at-computed-value behavior, inherited/initial values, and context-dependent resolution. Add tests to existing module files.
