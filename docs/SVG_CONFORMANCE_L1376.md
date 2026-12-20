# SVG conformance L1376 — shared CSS cascade candidate foundation

Date: 2026-12-18  
Branch: `main`

## Changes

Introduced `cssCascadeCandidate` and `cssCascadeCandidates` in `engine.go`. The candidate record preserves:
- declaration value and importance;
- author layer identity and effective layer rank (including reversed important-layer ordering);
- stylesheet versus inline source;
- selector specificity;
- rule and declaration source order.

Extracted `cssCascadeCandidateWins` as the common ordering comparator. Migrated both `cssCustomPropertyValue` and `stylesheetPropertyExcludingLayers` to consume the same candidate stream and comparator. The stylesheet-only selector explicitly filters inline candidates because inline-vs-stylesheet arbitration remains the responsibility of `styleProperty` and the existing clip rollback path.

## Scope and known gaps

This is an architectural foundation, not completion of the generic post-substitution rollback feature. `clip` still owns its property-specific rollback loop; other style consumers still need a shared resolver that retains the winning candidate while resolving `var()`. The model currently represents author stylesheet and inline declarations only. User and UA origins are not modeled, so `revert` cannot yet roll back to those origins.

Presentation hints are still handled separately as the lower-priority fallback in `styleProperty`; they are not yet represented as candidates in the shared stream. The next migration must preserve the current SVG presentation-attribute applicability and invalid-value behavior.

## Regression coverage and validation

Existing custom-property cascade and clip layer rollback tests exercise the migrated selection paths. L1375 added cases for custom-property and fallback substitution to `revert-layer`. No new tests were added in this refactor because the intended behavior is unchanged.

**Validation status: runtime unverified.** No Go formatting, test suite, vet, or browser comparison has been run in this environment.

## Next L1377

Add a resolver that consumes the shared candidate stream, resolves custom properties on each winning candidate, and performs repeated `revert-layer` / `revert` rollback while retaining source metadata. Migrate `clip` onto that resolver first, including inline declarations and presentation-hint fallback, then expand to paint and inherited presentation properties. Do not claim general support until the other consumers are migrated and tested.
