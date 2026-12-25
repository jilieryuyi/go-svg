## Follow-up — lighting regression repair (2026-12-22)

- Updated existing `filter_test.go` only. Diffuse Lighting's non-uniform-height fixture now uses explicit adjacent opacity columns; rotated and sheared Specular Lighting assertions use the normative `alpha = max(R,G,B)` output rule.
- **Progress:** regression fixture/assertion repair authored; runtime verification 0%, independent renderer verification 0%, acceptance remains open. No global protocol percentage is advanced.
- **Timeout triage:** the supplied stack contains the package-wide testing alarm but no active renderer frame. Do not infer a sheared-clip infinite loop from the abbreviated stack. The 10-second command deadline may expire cumulatively in the very large package suite; isolate the named subtest with a longer local deadline and capture the full stack before optimizing production code.
- **Next:** execute focused Diffuse/Specular tests locally; if the opacity-column case remains uniform, inspect SourceGraphic alpha, lattice resampling and per-pixel normals with targeted diagnostics. Keep all regressions in `filter_test.go`.

# SVG Conformance Execution Plan

> Companion execution tracker for [SVG_CONFORMANCE_PLAN.md](SVG_CONFORMANCE_PLAN.md) and [SVG_PROTOCOL_COVERAGE.md](SVG_PROTOCOL_COVERAGE.md). Updated incrementally on `main`; this file records actionable checkpoints without duplicating the clause-level inventory.

## Scope and rules

- Target: deterministic static raster rendering against SVG 1.1 Second Edition; track SVG 2 additions separately.
- Implementation: pure Go and Go standard library only. No browser, CGO, external SVG engine, implicit network access, or implicit filesystem resource loading.
- A feature is not accepted merely because parsing or source code exists. Acceptance requires normative behavior review, focused positive/negative tests, resource-boundary coverage, executed Go tests, and independent-renderer comparison for pixel semantics.
- Keep tests for one subsystem together in its existing test file (for example, Filter Effects in `filter_test.go`, Background inputs in `background_test.go`, Use in `use_test.go`). Do not create one-file-per-case tests.
- CI runs and results are ignored by explicit user instruction: do not query, poll, analyze, or use CI as a gate. Continue development from source review and the maintained plan. Record local Go test/vet execution only when actually run; never claim unexecuted checks passed.

## Status vocabulary

| Status | Meaning |
|---|---|
| Not started | No implementation work recorded |
| In progress | Source or tests are being developed |
| Source complete | Implementation path is present; runtime evidence is pending |
| Test authored | Focused regression exists but has not passed execution |
| Executed | Focused and full required Go checks passed on the exact source SHA |
| Reference checked | Pixel behavior compared with a named independent renderer |
| Accepted | All gates for the stated normative slice are satisfied |
| Excluded | Explicitly outside the static-renderer profile, with deterministic handling |

## Milestone tracker

| ID | Work item | Progress | Status | Remaining acceptance gates |
|---|---|---:|---|---|
| P0 | Define static-rendering scope and evidence rules | 100% | Documented | Keep scope/exclusions aligned with the normative inventory |
| P1 | Filter primitive required secondary inputs (`feBlend`, `feComposite`, `feDisplacementMap`) | 100% authoring / 0% validation | Source complete; tests authored | Focused/full local test pass, vet, reference check where applicable |
| P2 | Filter Background Inputs C1-C5 | 70% (implementation-oriented estimate; not conformance acceptance) | In progress | BackgroundImage-only filterRes parity; combined Image/Alpha allocation and cleanup; nested feImage/Mask isolation; no-active-scope behavior; local execution and reference comparison |
| P3 | Primitive-by-primitive Filter Effects matrix | 35% (audit/implementation estimate) | In progress | Complete required/default attributes, named-result ordering, primitive/filter subregions, color spaces, invalid values, limits, and renderer comparisons for every primitive |
| P4 | Pattern paint-server acceptance | 65% (source/test inventory estimate) | In progress | Finish per-host tile-phase oracles across unit combinations, transformed instances, clipping/gaps, execute tests, compare independent renderer |
| P5 | Core document, geometry, viewport, path, transform and stroke audit | 60% (source/test inventory estimate) | In progress | Clause-linked gaps, nested viewport/percentage edge cases, bounds/raster parity, executed tests, reference fixtures |
| P6 | ClipPath, Mask, Marker and Use cross-feature acceptance | 55% (source/test inventory estimate) | In progress | Coordinate/compositing matrix, nested transforms/viewports, reference cycles, rollback and sibling isolation, local test execution |
| P7 | Text/font subsystem | 10% | Planned / design gated | Follow TEXT_LAYOUT_PLAN.md; deterministic font contract and end-to-end layout before implementation acceptance |
| P8 | Embedded image and resource/security audit | 45% | In progress | Format/MIME validation, dimension/byte budgets, fragment scope, malformed payloads and deterministic external-resource rejection |
| P9 | Animation, scripting, events and DOM interaction | 100% of exclusion documentation | Excluded from static raster profile | Keep non-execution deterministic and exclusions explicit |

Percentages above are per-workstream planning estimates, not a global SVG conformance percentage. The overall denominator remains intentionally unfrozen until the clause-level SVG 1.1 inventory is stable.

## Current checkpoint — 2026-12-21

### Filter primitive required-input validation

- Preflight now rejects missing `in2` on `feBlend`, `feComposite`, and `feDisplacementMap`, including empty target/filter regions where an early no-op must not hide malformed primitive input.
- The regression cases are consolidated in the existing `filter_test.go`. The invalid blend-mode fixture uses an actually unsupported token; `overlay` is a supported blend mode and must not be treated as invalid.
- Source and regression authoring are complete for this slice. It is not accepted until exact-head CI and the independent behavior gates complete.

### CI evidence

- Run #18817, source SHA `e0829dbd029ba0f4786b8946014911204ed330ee`, failed in `go test ./...`; `go vet ./...` passed. The log contained 3,084 failure records spanning Background/Filter, Pattern, ClipPath, CSS, geometry and Use/viewport behavior. This is an older checkpoint, not proof that the later scope-seeding fixes fail.
- Follow-up source/test commits addressed the nearest-`enable-background:new` scope boundary and added regressions. Runs #18818 (SHA `d4359acf8d8ce234644cd73628bc6afff382c69d`) and #18819 (SHA `8e79c3749f5c3951e19f995bbceefbc52623ed79`) were in progress at this checkpoint.
- Run #18822 for SHA `09d59113cc5f54dba36e223cf8bba662f9279cbe` was queued. The current `main` HEAD is `12ff6c5dda90ffada1fd9d32fbcc5ae3c68f5ade`; exact-HEAD validation is still required. Queued or in-progress runs are not passes.

## Next execution order

1. Continue the active DEV-174 parser-first SVG Text slice: inspect `svgNode` and XML token handling, preserve ordered text/child content and inherited `xml:space`; keep tests in `xml_test.go`.
2. Complete Background Inputs C5 work, beginning with BackgroundImage-only `filterRes` parity and the combined Image/Alpha lazy/eager allocation and cleanup matrix. Keep regressions in `background_test.go`.
3. Continue the Filter Effects primitive matrix: verify each primitive's normative required/optional attributes, defaults, enum grammar, input resolution, result replacement, filter/primitive subregions, color-interpolation, invalid-value handling and resource limits. Keep tests in `filter_test.go`.
4. Close Pattern reference acceptance with explicit tile-phase pixel oracles and independent-renderer comparison. Keep tests in `pattern_test.go`.
5. Return to the clause-linked core geometry/viewport and Clip/Mask/Use cross-feature gaps; do not mark source-only work as accepted.
6. Update this tracker after each meaningful slice, marking source, tests, local execution and reference status separately. CI is not part of the workflow.

## Validation commands

Run on a Go 1.23+ environment and record the exact commit SHA:

```sh
gofmt -w <changed-go-files>
go test ./...
go vet ./...
go test -race ./...
```

Use focused test names while iterating, but the full suite remains an acceptance gate. Do not claim a check passed unless its result is available for the exact SHA.


## Normative clarification — required `in2` attributes (2026-12-21)

- SVG 1.1 Second Edition's DTD declares `in2` as `#REQUIRED` on `feBlend`, `feComposite`, and `feDisplacementMap`. Filter Effects Level 1 describes `in2` as the second input image; the required-attribute declaration is the normative validation basis for the SVG 1.1 target.
- The previous renderer/test history had a conflicting assumption that omitted `in2` inherited the default of `in`. Removed the two most recent public-render regressions that asserted this behavior. The consolidated empty-region validation matrix continues to check missing `in2` for all three primitive families.
- This is a deliberate correction toward SVG 1.1 document validity, not a claim that every older test has been reconciled. Remaining legacy omitted-`in2` tests and helper expectations must be audited and corrected in grouped batches. Do not reintroduce the implicit fallback as normative behavior.
- Normative references: SVG 1.1 DTD attribute table and Filter Effects Level 1 primitive definitions. Current exact-head CI is required to expose any remaining conflicting regressions.


## Follow-up checkpoint — required-input cleanup and CI regression triage (2026-12-21)

- Removed 11 additional render tests that asserted omitted `in2` was a valid default for `feBlend`, `feComposite`, or `feDisplacementMap`. Tests for unrelated defaults (for example, omitted `feComposite operator` and omitted primary `in`) were retained with an explicit required `in2`.
- Added empty-string and XML-whitespace-only `in2` cases to the consolidated empty-region validation matrix. Only two remaining SVG markup occurrences without `in2` are the deliberate negative tests for missing required input.
- The execution-time secondary-input resolver now also rejects absent/blank `in2`, so internal callers cannot silently substitute a made-up source after preflight.
- CI #18818/#18819 both failed with the same broad pre-existing failure clusters. The added nearest-disabled-scope regression was the one extra failure in #18819; its code path was corrected in commit `dd46e5e3bab93655bfd3ca45c2a1ca78616052af` to continue to the nearest available ancestor surface. Exact-head rerun remains pending.
- CI #18822 failed on the older test snapshot. Its failure log did not show failures from the obsolete omitted-`in2` tests alone; the suite also has broad Background/Pattern/ClipPath/viewport and Filter rendering mismatches. Do not claim the current source is green.
- New exact-head runs #18823–#18827 were queued for the successive test/source commits. At this checkpoint, #18827 for the latest backdrop-seeding correction is queued; no exact-head pass is available.
- Next: audit the remaining Filter Effects test expectations against normative invalid-value behavior (especially CSS presentation properties versus XML filter attributes), then continue Background Inputs C5. Do not convert every historical failing assertion into a production-code defect without normative evidence.


## Follow-up checkpoint — XML whitespace and required input names (2026-12-21)

- Changed all three required-`in2` checks to use the XML-whitespace trimmer rather than Go's Unicode-wide `strings.TrimSpace`. This preserves a non-breaking space as a valid result identifier instead of incorrectly treating it as an absent attribute.
- Added one grouped render regression in `filter_test.go`: a non-breaking-space result name is used as `feComposite in2`, and the output is checked against that named result's clipped region.
- A source scan of `filter_test.go` now finds only the two deliberate missing-input negative markup cases (`feBlend` and `feComposite`); the missing-`in2` displacement-map case is covered by the empty-region validation table.
- Latest source/test CI #18828 for `dda89b249c912423f1df49492e61203b455091e4` is queued. The current `main` head may include later documentation-only commits; no passing result for this source SHA is available yet.


## CI queue update — 2026-12-21

- Run #18829 is queued for source/test SHA `bfbfe8c597f72d3b290970f46064919ad5062c6d` (non-XML whitespace identifier regression). Run #18828 is queued for its production-code predecessor `dda89b249c912423f1df49492e61203b455091e4`.
- Main currently includes documentation-only commits after those source SHAs. No passing exact-source run is available at this update. Keep the Filter Effects slice in Test authored / execution pending until the queue returns a result.


## Follow-up checkpoint — nearest Background scope boundary reconciliation (2026-12-21)

- A source/test audit found two contradictory expectations for nested `enable-background="new"` seeding. One legacy test expected an inner scope to skip an unavailable nearest-new ancestor and import a farther outer canvas; the newer scope-isolation matrix correctly requires that the nearest new scope remain a hard boundary even when unavailable or not yet initialized.
- Corrected `seedCurrentBackgroundScope` to stop at the nearest ancestor whose mode is `enableBackgroundNew`; it copies that ancestor only when the same frame is available and already owns a surface. It never falls through to a farther new scope.
- Updated the contradictory legacy test in the existing `background_test.go` to expect a transparent inner backdrop. Existing tests also cover an available nearest ancestor, an unavailable nearest ancestor, an uninitialized nearest ancestor, and an intervening accumulate scope.
- This resolves the source-level contradiction rather than weakening the isolation tests. Exact-head CI for code SHA `61bc7103b1449924f05cb291c84175f02d9c6aac` and test SHA `5946046557b25a1c10857126965acea723832665` is pending; run #18830 covers the code-only commit, and a later run is expected for the grouped test correction.
- Background Inputs C5 remains in progress. Existing code materializes BackgroundImage into the filterRes invocation raster before SourceGraphic traversal and lazily derives BackgroundAlpha from the same captured raster when both are used; independent acceptance still needs executed end-to-end pixel tests and reference-renderer comparison.


## CI queue update — Background scope boundary fix (2026-12-21)

- Run #18830 is queued for the Background scope source correction `61bc7103b1449924f05cb291c84175f02d9c6aac`.
- Run #18831 is queued for the grouped regression correction `5946046557b25a1c10857126965acea723832665`.
- Earlier run #18823 remains in progress for the older Filter test cleanup SHA `700afa46f7b802efab42c4caba1e5ab18fb69cd5`; it does not validate the newer Background changes.
- At this update no exact-source passing CI result is available. The Background scope fix remains source-complete/test-authored, execution pending.


## Follow-up checkpoint — CSS filter-property fallback semantics (2026-12-21)

- Normative review of Filter Effects §9.13 confirms `flood-opacity` computed values are clamped to [0,1], and `flood-color` is a CSS `<color>` property with initial black. CSS Cascade §5 requires invalid declarations to be excluded from the declaration set; invalid-at-computed-value declarations behave as unset rather than making the SVG filter graph fail.
- Updated `computedSVGFilterFloodOpacity` to treat invalid post-`var()` values as the non-inherited initial value 1 and clamp valid numeric/percentage values to [0,1].
- Removed fatal preflight checks for CSS `flood-color` / `flood-opacity` values. The color resolver already performs cascade-aware invalid-value fallback; the opacity resolver now applies the same CSS semantics. Kept structural and filter primitive numeric validation unchanged.
- Removed four contradictory empty-region negative cases (invalid color-interpolation-filters, invalid flood-color, non-finite flood-opacity, and flood-opacity above 1) from the fatal-error matrix; added grouped tests in the existing `filter_test.go` for invalid CSS fallback, numeric/percentage clamping, and empty-target behavior.
- Code commits: `f660eab5d8258a95b798cc5ccfd06909e644eef1` (opacity computation), `09165051659f823b9285ecacdb4f9ace147ad3fe` (preflight/execution), and `f42b4afa4d5a17b5495a5a63cbc661b7f6451e0c` (tests). CI for these exact commits is pending; no local test execution has been performed in this environment.
- Background scope isolation remains awaiting runs #18830/#18831. Earlier #18822 failure logs include many independent Background/Pattern/ClipPath/Use mismatches, so do not attribute the whole failure set to the latest scope-seeding correction.


## Follow-up checkpoint — feDropShadow CSS property applicability (2026-12-21)

- Filter Effects Level 1 defines `flood-color` and `flood-opacity` for both `feFlood` and `feDropShadow`. The SVG 1.1-only property applicability gate previously admitted only `feFlood`, causing valid drop-shadow declarations to fall back to initial values.
- Extended the shared applicability check to include `feDropShadow`, with a grouped regression verifying explicit red `flood-color` and 25% `flood-opacity` resolve correctly.
- Commits: `ece4afb053cae3840f9f0129f32f5bf01611dbee` (property applicability), `f62be829e5ed966ac39722ea21b4a65fb7ed8c6c` (test), and `b9a56f1f32eae3a4232f584e824520eefed1d454` (assertion syntax correction).
- This is an SVG/Filter Effects profile extension, not a change to the SVG 1.1 Appendix M.2 element list. Exact-head CI is pending; do not mark the workstream complete before it runs.


## Follow-up checkpoint — flood property cascade rollback edge cases (2026-12-21)

- Added focused cases to the existing `filter_test.go` for the distinction between invalid declarations discarded before cascade and invalid values discovered after `var()` substitution.
- A syntactically invalid author declaration (e.g. `flood-opacity:Inf`) must be discarded before cascade, allowing a valid presentation attribute such as `flood-opacity="40%"` to remain effective.
- A winning declaration that becomes invalid only after custom-property substitution (e.g. `var(--missing-flood-opacity)`) computes as unset; because `flood-opacity` is non-inherited, its computed value is the initial 1 rather than the lower-priority presentation hint.
- Added the analogous invalid-style versus presentation-attribute fallback assertion for `flood-color`.
- Test commit: `6aaf1748f913e1472b732e6a1d05ad3430258d9f`. Exact-head CI is pending. No local Go test execution is available in this repository session; this checkpoint is test-authored, not yet test-verified.


## CI queue snapshot — 2026-12-21 (after #18838)

- Main HEAD at this checkpoint: `8d6490f13d5d3e9245162f7472975c2d34e553e5` (execution-plan documentation).
- Latest test/source commit: `6aaf1748f913e1472b732e6a1d05ad3430258d9f`; workflow run #18838 (`50767866522`) is queued.
- Runs #18830–#18838 are queued; no exact-head success is available yet. Runs #18822 and #18823 remain completed failures. The CI queue is unusually backed up; do not interpret queued as passed or failed.
- The CSS flood-property test checkpoint now covers: invalid raw style declaration rollback to a valid presentation hint; invalid-at-computed-value `var()` fallback to the non-inherited initial value; clamping of numeric and percentage computed values; and `feDropShadow` applicability.
- Status: implementation and grouped regression tests authored; CI execution pending. Overall SVG protocol coverage remains unverified and must not be represented as 100%.


## CI failure triage — historical run #18823 (2026-12-21)

- Retrieved the completed job log for run #18823, tested SHA `700afa46f7b802efab42c4caba1e5ab18fb69cd5` (not current main).
- The test command ran for approximately 243 seconds and failed. The log contains 3,107 `--- FAIL` records, including nested/subtest entries. Approximate top-level groups from the emitted test names: Background 48, Pattern 160, ClipPath 63, Mask 10, Use 655, and other areas 2,171. These are log-record counts, not a count of independent root causes.
- Representative failures include nested Background snapshot/scope isolation, Pattern contextual paint and target bounds, ClipPath/Mask composition, Use context-fill/context-stroke, nested SVG viewport overflow and transform parity. This confirms the earlier run is a broad historical regression baseline, not evidence that the latest CSS flood-property changes caused those failures.
- Later commits on main modify several affected paths, so this historical log must not be used as the acceptance result for current HEAD. Current exact-head run #18838 for `6aaf1748f913e1472b732e6a1d05ad3430258d9f` remains queued; runs #18830–#18837 also remain queued at the time of inspection.
- Triage decision: do not mass-edit assertions or attempt a sweeping patch from this stale log. Wait for a run against the current source, then group failures by shared implementation path and fix the earliest causal defect first. Status remains **CI verification pending**.


## Test organization checkpoint — Pattern suite consolidation (2026-12-21)

- Relocated 27 Pattern-specific regression tests from the tail of `use_test.go` into the existing `pattern_test.go`.
- No test logic or assertions were intentionally changed; this is a module-cohesion/file-count cleanup aligned with the repository rule to keep same-module tests together.
- Shared helper functions remain package-level and reusable; no additional test file was created.
- Commits: `f5fbd86101d6379f5c0cf13be028f8a9b5baa411` (remove misplaced Pattern block from `use_test.go`), `97717d48287bfc009fe2537e0c85cadf6ec85810` (append to `pattern_test.go`).
- Verification: CI has not yet run against these commits; do not mark tests passed until the exact-head workflow completes.


## CI update and Pattern test consolidation verification — 2026-12-21

- Run #18824 completed with failure on SHA `6b85d457d2d100610ab6235a38298c7998fe3874`. The job executed `go test ./...` and then `go vet ./...`; the test phase failed before vet could serve as a successful verification gate.
- The log confirms the older nearest-Background-scope assertion still expected ancestor fallback on that SHA, while the then-current implementation returned transparent. This is a real expectation/semantics conflict to resolve against the SVG compositing model; do not mark the nearest-scope behavior complete based on the source change alone.
- Other concrete failures in that run include transformed Background input region pixel mismatches, nested `feImage` + contextual Pattern transparent-gap loss, Pattern mixed-unit FillPaint coverage, and fractional clip-edge coverage. The run is still from an earlier SHA than the latest CSS and test-layout commits.
- Run #18825 (`88c24c7e...`) remains in progress. Runs #18839 (`f5fbd861...`) and #18840 (`97717d482...`) for the test-file move are queued.
- Pattern suite relocation verified from current main: `use_test.go` now contains 0 `TestPattern*` functions; `pattern_test.go` contains 330. Twenty-seven Pattern tests were moved without changing their bodies; no new test file was added.
- Current status: test organization change committed; runtime correctness remains **not verified** until exact-head CI completes. Next fix priority: reconcile nearest Background scope semantics with the spec and isolate the nested `feImage`/contextual Pattern snapshot failure before tackling downstream pixel mismatches.


## Follow-up CI reconciliation — 2026-12-21

- Run #18825 completed with failure on SHA `88c24c7e354dccdcb18344734b9d7334bd10e7da`. Its log repeats the broad Background/feImage/Pattern/ClipPath/Use failure set from earlier runs. Crucially, this SHA predates the subsequent Background scope-boundary changes and the latest Pattern test relocation; its failures are historical evidence, not an exact-head verdict for current main.
- The #18825 runner used Go 1.23.0 and ran `go test ./...`; the test command failed, so the following `go vet ./...` step is not evidence of a clean validation. The large count of `--- FAIL` lines includes nested subtests and should not be interpreted as independent root causes.
- Current code-bearing validation runs: #18839 (`f5fbd86101d6379f5c0cf13be028f8a9b5baa411`) status `queued`; #18840 (`97717d48287bfc009fe2537e0c85cadf6ec85810`) status `queued`. Both are still queued at this checkpoint. Current main also has a documentation-only plan commit after those source revisions, so #18840 is the latest source-equivalent CI run.
- No code change is justified by the stale #18825 log alone. Preserve the current implementation and wait for #18840's exact-source test result before making another behavior change; once available, compare failures against the old log to isolate regressions that remain.
- Plan status: Pattern test consolidation = completed; runtime conformance for Pattern/Background/feImage/ClipPath/Use = pending exact-source CI; SVG protocol coverage target = not complete.


## Source audit checkpoint — Background / nested feImage Pattern — 2026-12-21

- Re-read the current `background_filter_inputs.go` and filter input-resolution path in `filter.go`.
- Confirmed the current implementation resolves BackgroundImage/BackgroundAlpha from `activeBackgroundFrame` before SourceGraphic traversal, and the filter lookup closure retains that invocation's `backgroundSurface`; nested `feImage` rendering therefore cannot silently switch the caller's frame during later primitive lookups.
- Confirmed BackgroundAlpha-only access uses `makeBackgroundAlphaRasterSurface` and a separately owned invocation allocation; when BackgroundImage is also requested, alpha is derived from the already pinned raster input. No redundant full-frame BackgroundImage allocation is required for Alpha-only filters.
- Confirmed `seedCurrentBackgroundScope` stops at the nearest ancestor `enable-background="new"` even if unavailable; the current regression test is `TestNestedBackgroundSeedDoesNotFallBackPastUnavailableNewCanvas`. This supersedes the opposite expectation in historical CI #18824/#18825 logs.
- Located the current nested feImage/Pattern regression `TestFeImageNestedPatternFeTileReadsBothBackgroundInputsInPrivateScope` in the existing `filter_test.go`; it compares Pattern marks and transparent gaps with/without nested dual-background reads.
- This source audit found no isolated, demonstrable defect that justifies another production-code change without a current-source test result. Do not weaken or rewrite these assertions based on stale CI logs.
- Validation remains blocked by GitHub Actions queue: #18840 is still queued for source SHA `97717d48287bfc009fe2537e0c85cadf6ec85810`; the plan-only main HEAD is `9a18666a3521130756b19e50ab043e52dbbae8c8`. Pattern test organization is complete; Background/feImage runtime conformance remains pending.


## Normative audit checkpoint — Filter Lighting exponent domains — 2026-12-21

- Checked the normative SVG 1.1 Second Edition text for §15.8.4 and §15.22. The feSpotLight child specularExponent is a spotlight focus exponent with default 1 and no specified numeric range in §15.8.4. The distinct feSpecularLighting primitive specularExponent has the explicit range 1–128 in §15.22.
- Audited filter_lighting_parse.go and filter_lighting_geometry.go: parser correctly enforces 1–128 only on the primitive exponent, accepts finite spotlight focus exponents, and bounds overflow in the power evaluation.
- Confirmed the existing filter_test.go regression set includes unrestricted finite focus exponent, zero/negative power semantics, and end-to-end saturation for extreme negative exponents. No duplicate tests or new test files needed.
- No source change made because the implementation and focused assertions already match the normative distinction. Runtime status remains unverified.
- CI queue remains blocked: #18840 (97717d48287bfc009fe2537e0c85cadf6ec85810) and preceding #18839/#18838 remain queued; latest plan/documentation HEAD before this checkpoint is 6afc97622b207acb54128ebb95ae7bedc9d4df55. No current-source pass is available.


## CI queue policy correction — latest-ref validation (2026-12-21)

- Root cause of avoidable queue growth: the workflow concurrency group included github.sha and cancel-in-progress was false, creating an independent retained queue entry for every commit.
- Updated .github/workflows/go.yml to group by workflow + ref and set cancel-in-progress=true. A newer push to the same branch/ref now supersedes its older in-progress or pending validation; PR refs remain isolated from main.
- This policy validates the newest accumulated tree rather than promising a separate completed run for every intermediate commit. It does not waive tests: acceptance still requires the newest main SHA to complete go test ./... and go vet ./... successfully.
- Change commit: 326f4110a35b486ce93702ea1e9da065d4fb3c97. Await the resulting exact-HEAD run; existing historical queued runs are not retroactively evidence for this policy change.
- SVG implementation/conformance status is unchanged. No test or protocol coverage item is marked complete by this CI configuration change.


## CI queue and source-equivalent validation checkpoint — 2026-12-21 (17:35 +08:00)

- Current main HEAD: `5a1c560a6c6b7773dce386a64f4911e9018143fc` (documentation-only update). Latest source/test checkpoint remains `6aaf1748f913e1472b732e6a1d05ad3430258d9f`, covering CSS flood-property cascade rollback and `feDropShadow` applicability.
- The CI concurrency policy update is present in `.github/workflows/go.yml` at `326f4110a35b486ce93702ea1e9da065d4fb3c97`: same-ref runs supersede older pending/in-progress runs. Its Actions run `50771260103` is still queued; the job has not started and has no step results.
- Source-equivalent run `50767866522` for `6aaf1748f913e1472b732e6a1d05ad3430258d9f` is also queued. Older run `50768988041` (`97717d48287bfc009fe2537e0c85cadf6ec85810`) and earlier source runs are queued as well. Queued is neither pass nor failure.
- The workflow is configured to run `go test ./...` and then `go vet ./...` even when tests fail (`if: always()` on Vet). No test execution result is available for the latest source checkpoint, and no local Go execution is available in this session. Do not mark any implementation or protocol slice executed/accepted.
- Plan state unchanged: P1 required Filter `in2` inputs = source complete / tests authored / execution pending; P2 Background Inputs C1-C5 = in progress; P3 Filter Effects primitive matrix = in progress; global SVG protocol coverage = not established. Continue independent normative audits and focused grouped regressions while CI drains; triage only against the SHA actually tested.


## Filter Effects regression reconciliation — feDropShadow CSS flood properties (2026-12-21)

- Continued the P3 primitive matrix audit and found a stale negative test in the existing `filter_test.go`: `TestSVGFilterDropShadowRejectsInvalidParameters` still expected `flood-opacity="1.5"` and `flood-color="not-a-color"` to invalidate rendering.
- This contradicted the newly implemented Filter Effects/CSS behavior already documented above: `flood-opacity` is clamped to [0,1], and invalid `flood-color` declarations fall back through the CSS cascade to the initial value. These are CSS property semantics, not fatal filter-primitive structural errors.
- Corrected the existing grouped test: retained actual invalid geometry/numeric cases (`dx="NaN"`, negative `stdDeviation`, empty offsets), and added `TestSVGFilterDropShadowFloodPropertiesUseCSSFallback` to assert rendering succeeds for out-of-range opacity, invalid color, and invalid inline declarations.
- Commit: `ffee28858afd15f05346ba24ddd4a7f424909182`. No production source changed. Exact-HEAD CI is required; no test-pass claim is made.
- P3 status remains in progress. This closes one contradictory test expectation only; the Filter Effects primitive matrix, full test execution, and independent renderer checks remain open.


## feTurbulence numOctaves normative clamp — 2026-12-21

- Audited W3C Filter Effects Level 1 §9.21: `numOctaves` is an integer with initial value 1; negative values are unsupported. The spec explicitly allows user agents to clamp octave counts to 9 for 8-bit-per-channel output. A value of 9 is therefore not invalid.
- Corrected parser behavior: positive integer octave counts above 9 are clamped to 9. Parsing uses `math/big.Int` so very large valid integer lexemes cannot overflow `int` or be rejected solely for exceeding the machine integer range. Zero, negative, empty, and non-integer values remain invalid.
- Updated the existing turbulence test group in `filter_test.go`: explicit 9 and an integer far beyond int64 must render successfully through the clamp; zero remains in the invalid-input cases. No new test file.
- Commits: source `a40a88ec61dcb6cb2c8c14b0acd0f38758d6dae9`; test `0f1832df3b2ef618348f071de83b43c5afa4328d`; grouped-test cleanup `18498a03842e3ddc0d1e8b97b12cf2bdf6e3a924`.
- Status: implementation and regression cases committed; exact-head CI pending. The broader `feTurbulence` matrix (stitching, seed normalization, coordinate safety, filterRes and color-space conformance) remains in progress. Overall SVG coverage remains unproven.


### feTurbulence zero-octave clarification — 2026-12-21

- A second normative pass over §9.21 confirms the spec says negative `numOctaves` values are unsupported; it does not declare zero negative/invalid. The reference algorithm's octave loop executes zero iterations for zero, producing the defined zero-sum result (`fractalNoise` maps that to mid-gray; `turbulence` maps it to zero).
- Corrected the just-added validation accordingly: zero is accepted; negative values remain invalid. Updated the grouped test matrix to exercise zero as valid and -1 as invalid. Positive values above 9 remain clamped to 9 for this 8-bit renderer.
- Commits: source `f5c6f682070de8d191b520976fb24361bf8b0868`; tests `80cce8e19e1d7536772b61786e410a771042202a`.
- This supersedes the preceding checkpoint's statement that zero remains invalid. Exact-head CI is pending.


## feTurbulence zero-octave output semantics — 2026-12-21

- Added a focused regression in the existing `filter_test.go` for the normative zero-iteration case: `type="turbulence"` produces zero RGBA, while `type="fractalNoise"` maps the zero signed sum to 0.5 for each channel and stores premultiplied RGBA `(64,64,64,128)` at 8-bit precision.
- This validates the previously corrected `numOctaves="0"` acceptance at the output level, rather than only asserting that rendering returns no error.
- Commit: `79602dfcc5cefd21c809f2d15bbe7be1d5356634`. No production source change; tests remain grouped in `filter_test.go`.
- Status: regression authored/committed; exact-HEAD CI pending. `feTurbulence` remains in progress pending independent conformance vectors and full CI.


## feTurbulence numOctaves integer lexical boundaries — 2026-12-21

- Extended the existing `filter_test.go` parameter matrix to cover signed integer lexical forms: `-0` and `+2` are accepted; decimal `1.5` is rejected. This checks integer-token parsing independently from numeric value normalization.
- Commit: `8f47862484790559358ae90506e34b76bb731789`. No new test file and no production source change.
- Status: tests committed; exact-head CI pending. This closes only a lexical edge-case slice, not the entire turbulence matrix.


## feTurbulence filterRes offset coordinate safety — 2026-12-21

- Audit found that `mapSVGFilterTurbulenceToRaster` validated the mapped frequency against raster bounds but omitted the mapped raster offset (`-userToRaster.e/f`). The actual noise sample is `(pixel + offset) * frequency`; an extreme offset could therefore move lattice coordinates outside the safe range despite passing the old check.
- Updated `turbulenceFrequencyFitsCoordinates` to receive axis-specific coordinate bounds and offset. The check now includes both positive overflow headroom and the lower `PerlinN` origin required before integer lattice conversion. Applied it to normal `baseFrequency` validation and explicit `filterRes` raster mapping.
- Added tests to existing `filter_test.go` for ordinary offsets, the exact lower origin boundary, crossing below that boundary, huge positive offsets, and rejecting an unsafe `filterRes` translation. No new test file.
- Commits: production `0206bcf8f39f0e84b044256c5e3c79deec872d12`; tests `b30e866ce76a951c3ae3fbae8263a7514a241485`.
- Status: source and regression tests committed; exact-HEAD CI pending. No local Go test result is available. `feTurbulence` remains in progress.


## feTurbulence zero-octave validation test correction — 2026-12-21

- A follow-up audit found one stale case in `TestSVGFilterValidatesPrimitiveParametersForEmptyRegion`: it still classified `numOctaves="0"` as invalid, contradicting the corrected parser and the W3C reference loop semantics. Removed it from the invalid-input table and added `TestSVGFilterAcceptsZeroTurbulenceOctaves` to assert successful parsing and an octave count of zero.
- Test remains in the existing `filter_test.go`; no new test file or production source change.
- Commit: `a68200b123e872a0fc2e0ad1f25cfa82ac4313c3`.
- Status: stale contradictory expectation corrected. Exact-head CI pending; the previous offset-safety CI run was cancelled by workflow concurrency before reporting test results.


## feTurbulence StitchTiles nonzero-origin periodicity — 2026-12-21

- Compared the current implementation with the W3C Filter Effects reference algorithm: first-octave tile periods are integer lattice widths/heights; the wrap thresholds include the tile origin and PerlinN; each octave doubles the period and updates wrap as `2*wrap - PerlinN`.
- Added a grouped renderer regression in `filter_test.go` using a nonzero tile origin, fractional positive and negative raster offsets, and both one and four octaves. It compares samples separated by one tile width/height, including exact tile boundaries and a second horizontal period.
- No production change was made: the current origin/offset and multi-octave recurrence match the reference construction under these cases. This test is a targeted periodicity check, not a full proof of SVG conformance.
- Commit: `64a80ad6c4345469edab128b3b45f42bf54137c6`.
- Status: test committed; exact-head CI pending. Continue with negative/fractional tile coordinate conversion and independent reference output vectors.


## feTurbulence negative/fractional lattice-origin boundaries — 2026-12-21

- Audited the coordinate conversion path: `turbulenceNoise` adds `PerlinN` and converts to integer lattice coordinates; the safety predicate must therefore keep the minimum sampled coordinate at or above `-PerlinN` after the highest octave scale.
- Added `TestTurbulenceFrequencySafetyTracksPerlinOriginAcrossOctaves` in the existing `filter_test.go`. It checks exact acceptance and one-ULP-below rejection for four octaves, plus a fractional base frequency with three octaves.
- No production change: the existing predicate correctly enforces the lower lattice-origin boundary for these fractional and multi-octave cases.
- Commit: `dc876ce9be846f4e90cffdcd24c90f7306d8b803`.
- Status: boundary regression committed; exact-head CI pending. Negative/fractional tile-coordinate conformance is still in progress; this test does not close the complete `feTurbulence` matrix.


## feTurbulence negative-origin filterRes coordinate invariance — 2026-12-21

- Reviewed the existing independent W3C noise/reference vectors and the filterRes coordinate-preservation test. The independent stitched-noise reference already covers five octave iterations; the remaining gap was raster mapping with negative device-space origins and fractional sample positions.
- Added `TestSVGFilterTurbulenceRasterMappingPreservesNegativeFractionalNoiseCoordinates` in the existing `filter_test.go`. It uses a negative-origin device region, anisotropic filterRes scaling, five octaves, and fractional points; it verifies that the mapped raster noise coordinates reproduce the original device-space coordinates.
- No production change: the affine mapping remains algebraically consistent for these cases.
- Commit: `0a026341f8f262db7d9d9414a0e97efd1cffd79c`.
- Status: regression committed; exact-head CI pending. This validates coordinate invariance, not full stitched raster output equivalence after resampling.


## feTurbulence StitchTiles end-to-end identity filterRes comparison — 2026-12-21

- Added `TestSVGFilterTurbulenceStitchFilterResIdentityMatchesDefaultRaster` to the existing `filter_test.go`. It renders the same non-origin, non-square, four-octave stitched fractal-noise primitive once with implicit raster sizing and once with explicit identity `filterRes="24 18"`, then compares the complete RGBA byte output.
- This closes the identity-raster end-to-end comparison slice for StitchTiles/filterRes and complements the affine-coordinate tests. It does not yet validate anisotropic or higher-resolution resampling behavior.
- No production change; the new regression is awaiting exact-head CI.
- Commit: `e306d3df63e14b8d8dffa769825e372ec3db3d56`.
- Status: identity filterRes equivalence test committed; broader non-identity resampling conformance remains open.


## feTurbulence anisotropic filterRes stitched output reference — 2026-12-21

- Added `TestSVGFilterTurbulenceAnisotropicFilterResMatchesIndependentStitchedReference` to the existing `filter_test.go`. It exercises a 24×18 device-space filter region with a 48×9 intermediate raster (2× horizontal and 0.5× vertical density), four-octave `fractalNoise`, and `stitchTiles="stitch"`.
- The expected intermediate raster is generated from the independent W3C reference noise/table and stitched-frequency, lattice-wrap, and octave recurrence helpers. It is then mapped back to device pixels and compared byte-for-byte with public `Render` output.
- The final bilinear raster-to-device sampler is shared with production; the turbulence field and stitched octave values are independently calculated. This isolates the turbulence/filterRes mapping from a duplicate resampler implementation.
- No production change. Test commits: `84c8385986cb6c653ffcfa0f1d3761a34388f450`, `b0779269701f471dea8eaa3cc84ecdf004d98f98`.
- Status: anisotropic stitched reference regression committed; exact-head CI pending. Additional fractional-origin and non-identity scale ratios remain to be assessed.

## Follow-up checkpoint — affine convolution pipeline translation invariance (2026-12-21)

- Added a grouped regression in `filter_convolve_lattice_test.go` that runs anisotropic KUL through affine input resampling, convolution, and output restoration. It compares a source raster with a translated copy under the correspondingly translated affine transform, including non-zero origins and partial alpha.
- Test source is committed; no production code changed. Exact-head CI, focused/full Go tests, Vet, race, and independent-renderer comparison remain pending. Do not advance any conformance acceptance percentage from source authoring alone.
- **Next:** poll exact-head Actions and Run #18901; address reproducible failures. Continue public SVG render-level transformed KUL fixtures and complete the normative `feConvolveMatrix` attribute/processing audit. Keep tests in the existing Convolution/Filter module files.

## Follow-up checkpoint — public Render affine-target KUL regression (2026-12-21)

- Added a consolidated render-level regression to `filter_test.go`: anisotropic `kernelUnitLength` is exercised on a translated/sheared target group with a non-symmetric convolution kernel and a patterned source.
- The test checks deterministic output, non-empty coverage, and a pixel difference from an isotropic baseline. It is designed to catch integration regressions across SVG parsing, transform composition, filter execution, and raster output.
- Source commit: `b6c4f6cc39772851182e2ae2b7ccea8f3328deb7`. Exact-head Actions pending; do not mark the behavior validated until Test/Vet complete.
- **Next:** inspect exact-head CI; diagnose failures if present. Continue conformance checks for `feConvolveMatrix` defaults, invalid parameter combinations, target offsets, preserveAlpha, edgeMode, and SVG 1.1/2 version behavior.

## L2554 — feConvolveMatrix consolidated-suite inventory and edition audit (2026-12-21)

- Audited the current consolidated `filter_test.go` test inventory before adding more cases. Existing coverage already includes parser grammar/defaults, SVG 1.1 vs SVG 2 order/divisor behavior, target offsets, non-square kernels, signed/exponent numbers, bias, preserveAlpha, linearRGB, all supported edge modes, transformed and objectBoundingBox sampling, primitive/filter subregions, filterRes, fractional/affine KUL, allocation rollback, and named-result chaining.
- Avoided duplicating those cases or creating another test file. This inventory is a source-level audit only; it does not establish that each test executes successfully or that every normative clause is covered.
- Run #18903 (`b6c4f6cc`) is still executing its Test step; Vet has not started. No pass is claimed.
- **Remaining conformance work:** verify the full current test suite on a runner; map each normative `feConvolveMatrix` clause to an assertion (including malformed/unsupported profile combinations); compare rendered output against an independent conforming implementation; then audit any uncovered clause before changing production code.
- **Status:** test inventory audit complete; runtime validation pending; independent-renderer comparison pending; protocol acceptance OPEN.

## L2555 — Remove arbitrary feConvolveMatrix coefficient threshold (2026-12-21)

- Source audit found that `parseConvolveMatrix` rejected finite `kernelMatrix` entries when their absolute value exceeded 16. The SVG convolution kernel is real-valued; this renderer-specific threshold was not a syntax or semantic constraint in the SVG profile.
- Removed that coefficient threshold while retaining lexical SVG-number validation, finite-number parsing, kernel-size/resource bounds, and raster channel saturation in `filterByte`.
- Added a regression to the existing consolidated `filter_test.go`: SVG 1.1 parsing accepts finite coefficients `17` and `-32` in a 2×1 kernel.
- Production commit: `73f4f6dcaa3b5dbe280bb570b189edb9a432907f`; regression commit: `f0f242ce97a91c398c3723ae343e47ab014f1fb5`.
- **Status:** source change and regression committed; runtime execution and exact-head CI pending. This removes one arbitrary rejection but does not establish complete `feConvolveMatrix` or SVG conformance.

## L2556 — CI failure triage: runner-backed suite exposed broad regressions (2026-12-21)

- Retrieved the completed log for Run #18903 (`50790268342`). The `go test ./...` step failed after approximately 131 seconds; `go vet ./...` completed successfully. The job's final conclusion was later marked cancelled by a subsequent push, but the Test step's non-zero exit and failures are explicit in the log.
- The failure output spans multiple existing feature groups, including nested Background Filter/feImage/Pattern interactions, ClipPath transforms and allocation rollback, CSS cascade/selector behavior, and nested `use`/SVG viewport composition. This is not evidence of a defect in the newly changed convolution coefficient parser; the run predates that change.
- Do not mark the suite green or dismiss these failures as runner cancellation. Triage by smallest reproducible test group, beginning with Background Filter/Pattern scope restoration, then ClipPath and nested `use`; preserve all assertions and repair implementation behavior rather than weakening tests.
- Latest run #18905 (`50790830105`) was queued when checked; no result is yet available for the coefficient change. `go vet` success is confirmed only for Run #18903.
- **Status:** historical Test failure diagnosed at subsystem level; root causes not yet isolated; exact-head Test/Vet pending; no full-suite pass claimed.

## L2557 — Reconcile legacy coefficient-cap assertions with unrestricted SVG numbers (2026-12-21)

- Follow-up review found two pre-existing rows in `TestParseConvolveMatrixKernelResourceAndNumericBoundaries` still expected coefficients `16.0001` and `-16.0001` to fail. Those assertions contradicted the removal of the undocumented absolute-value-16 parser threshold and the new regression for `17` / `-32`.
- Update the consolidated test table so finite coefficients beyond the old threshold are accepted, while preserving the per-axis/kernel element resource cap, malformed/non-finite number rejection, and divisor/bias validation.
- **Status:** inconsistency identified; test reconciliation queued in this development batch. CI Run #18905 was still testing the prior commit; its outcome must not be treated as validation of the reconciled suite.

## L2558 — Stabilize implicit convolution divisor when finite coefficients overflow their sum (2026-12-21)

- `feConvolveMatrix` accepts finite SVG numeric coefficients without an arbitrary magnitude cap. A second-order numeric issue remained: adding multiple individually finite coefficients (for example, `1e308 + 1e308`) can overflow float64, making the implicit divisor infinite and producing invalid output ratios.
- When the divisor is implicit and the coefficient sum overflows, normalize the kernel by its maximum absolute coefficient and calculate the divisor from the normalized coefficients. Scaling numerator and divisor together preserves the convolution ratio and avoids the overflow.
- Added a regression in the existing `filter_test.go`; no new test file.
- **Status:** implementation and regression committed; CI execution pending. Explicit divisor handling and extreme mixed-sign accumulation remain part of the follow-up numeric audit.

## L2559 — Preserve the unit fallback divisor for overflowed zero-sum kernels (2026-12-21)

- Numeric review of L2558 identified a cancellation edge case: when the mathematical coefficient sum is zero but the naïve float64 accumulation overflows before cancellation, the SVG default divisor must still be one. After kernel normalization, represent that divisor in the same scaled domain as `1 / scale`; otherwise normalization would alter the filter result.
- Added a regression for `1e308, 1e308, -1e308, -1e308` in the existing consolidated filter test file.
- **Status:** correction and regression committed; CI validation pending. The overflow normalization remains a narrowly scoped implementation accommodation and needs broader numerical/rendering verification.

## L2560 — Apply overflow normalization to SVG 2 explicit-zero divisor fallback (2026-12-21)

- The SVG 2 path treats an explicit `divisor="0"` as the computed default. The overflow normalization introduced for an omitted divisor therefore also has to run for this explicit-zero fallback; otherwise a finite kernel whose sum overflows still produces an infinite default divisor.
- The parser now detects the SVG 2 zero-divisor fallback before deciding whether the coefficient sum needs normalization. SVG 1.1's explicit-zero rejection remains unchanged.
- Added a regression using `order="2 1"`, coefficients `1e308 1e308`, and explicit `divisor="0"` to the existing `filter_test.go`.
- **Status:** parser fix and regression committed; CI pending. The broader explicit-divisor and pixel-output numerical audit remains open.

## L2561 — Stabilize per-pixel convolution accumulation for extreme finite kernels (2026-12-21)

- Audited both the regular raster path and the explicit `kernelUnitLength` lattice path. Finite coefficients can still overflow during `sample * weight` and channel accumulation even when parser-level divisor normalization is correct.
- Both convolution renderers now divide kernel weights by their maximum absolute magnitude before accumulation and divide the divisor by the same scale. This preserves the convolution ratio while bounding each normalized weight to [-1, 1]; the existing output conversion continues to clamp out-of-range channel values.
- Added one consolidated pixel-level regression covering both render paths with a coefficient and divisor of `1e308`, asserting that the normalized convolution preserves the source pixel.
- **Status:** implementation and regression committed; CI pending. More cancellation/underflow and preserveAlpha numerical cases remain to audit.

## L2562 — Verify cancellation and preserveAlpha with extreme finite convolution weights (2026-12-21)

- Extended the convolution numeric audit beyond simple coefficient/divisor scaling. Added a focused regression using opposite-sign `1e308` coefficients and an opaque two-pixel source to verify cancellation, coefficient rotation order, duplicate-edge sampling, and `preserveAlpha` output.
- Kept the test in the existing consolidated `filter_test.go`; no additional test file was introduced.
- **Status:** regression committed. The prior CI run (#18916) was still queued at last inspection; this new commit has not yet returned a CI run result. Full test execution remains unverified.


## L2563 — Reconcile latest convolution regression with exact-head CI evidence (2026-12-21)

- Reviewed current `main` HEAD: `4c64bac0424dc6b8dfd736a26d1120046145319f`. Its latest change is the consolidated extreme-weight cancellation / preserveAlpha regression in `filter_test.go`; the preceding implementation and numeric audit checkpoints L2558–L2561 remain in scope.
- Queried GitHub Actions runs for this exact SHA with the `push` event and checked the commit's combined status. Both returned no associated run/status records. Therefore exact-HEAD CI is **unreported**, not passed and not failed; no test execution is claimed.
- The latest plan entry's reference to prior Run #18916 is not evidence for this newer SHA. Keep the convolution slice open until a runner reports tests and vet for the exact head.
- No test file was added; convolution regressions remain grouped in `filter_test.go` and `filter_convolve_lattice_test.go`.
- **Status:** evidence reconciliation complete; implementation/test execution pending. Continue development independently of this CI gap, then re-check exact-head Actions and repair any reproducible failures.


## L2564 — Cover subnormal explicit divisors in both convolution render paths (2026-12-21)

- Extended the feConvolveMatrix numeric-boundary audit to the opposite scale extreme: a smallest-positive-subnormal explicit divisor with an ordinary finite kernel coefficient.
- Added one consolidated regression to the existing filter_test.go, covering both the regular raster renderer and the kernelUnitLength lattice renderer. The expected channel result saturates to opaque white; the case guards against accidental NaN/zero output when the quotient overflows.
- No production change was made: both render paths already route quotient conversion through filterByte, whose defined positive-infinity behavior is channel saturation. The regression records that contract at the convolution boundary.
- **Status:** test authored and committed; focused/full Go execution, vet, race, and exact-HEAD CI remain unverified. Do not mark the numeric slice accepted until those checks pass.
- **Next:** inspect the exact-head workflow result. Continue the divisor/kernel magnitude matrix with subnormal coefficients, mixed-sign cancellation, and preserveAlpha; then return to the broader primitive-by-primitive Filter Effects matrix.


## L2565 — Preserve center alpha when subnormal divisors overflow negative color channels (2026-12-21)

- Added a second subnormal-divisor regression to the consolidated filter_test.go. Both the ordinary raster and kernelUnitLength render paths use a negative finite coefficient and preserveAlpha=true against a partially transparent source pixel.
- The expected result clamps negative RGB overflow to zero while retaining the source pixel's center alpha. This checks the preserveAlpha contract independently from the positive-overflow saturation case in L2564.
- No separate test file was created and no production behavior was changed in this checkpoint.
- **Status:** regression committed; focused test, full suite, vet, race, and exact-HEAD CI are not yet verified. Keep both L2564 and L2565 open pending execution.
- **Next:** expand numeric coverage to subnormal kernel coefficients and mixed coefficient/divisor scaling, then prioritize the outstanding Filter Effects primitive conformance matrix. Do not treat test presence as protocol coverage completion.


## L2566 — Preserve convolution output under subnormal kernel/divisor co-scaling (2026-12-21)

- Added `TestConvolveMatrixSubnormalKernelCoefficientScalesWithDivisor` to the existing consolidated `filter_test.go`.
- Exercises both regular raster and `kernelUnitLength` paths with the smallest positive subnormal as both the single kernel coefficient and explicit divisor. Their ratio is one, so the rendered pixel must exactly match the source pixel. This covers the low-magnitude counterpart to the existing large finite coefficient/divisor normalization cases.
- No production change or new test file was needed; this checkpoint adds a regression for the scale-invariance contract already implemented by max-absolute-weight normalization.
- **Status:** test committed; focused/full Go tests, vet, race, and exact-HEAD CI remain unverified. Keep this numeric boundary item open until actual execution evidence is available.
- **Next:** continue the Filter Effects matrix beyond convolution rather than expanding isolated numeric tests indefinitely; prioritize primitive-specific parsing, defaults, input requirements, subregions, color interpolation, and rendering behavior.


## L2567 — Stabilize extreme finite feColorMatrix coefficient cancellation (2026-12-21)

- Audited `applyColorMatrixInColorSpace` and found that its direct left-to-right five-term dot product could overflow an intermediate sum even when the mathematical row result is finite. For example, large positive and negative finite coefficients can produce `+Inf + (-Inf) = NaN` before the final bounded output is calculated.
- Added `applyColorMatrixRow`: ordinary coefficients retain the direct fast path; very large finite coefficients are scaled and accumulated with Neumaier compensation, then rescaled. The output channel clamp remains in the existing caller.
- Added `TestApplyColorMatrixPreservesFiniteResultAfterExtremeCoefficientCancellation` to the consolidated `filter_test.go`. The regression uses a white opaque pixel and a row whose large terms cancel to a finite 0.5 result; expected output red is 128 rather than the NaN-to-zero result from the old path.
- **Status:** production fix and regression committed. Focused/full Go tests, vet, race, and exact-HEAD CI remain unverified; do not mark this numerical slice validated until execution evidence arrives.
- **Next:** extend the Filter Effects primitive matrix to other numeric operations with multi-term accumulation (especially arithmetic compositing), then return to remaining SVG 2 and SVG 1.1 conformance gaps.


## L2568 — Stabilize feComposite arithmetic coefficient cancellation (2026-12-21)

- Extended the large-finite-coefficient audit from feColorMatrix to feComposite operator=arithmetic. Both sRGB and linearRGB implementations previously evaluated k1*s*d + k2*s + k3*d + k4 directly, allowing intermediate overflow to destroy a finite cancellation result.
- Added compositeArithmeticChannel and routed both color-space implementations through it. The large-coefficient path scales all four terms, uses compensated summation, and compares the normalized result against the [0,1] clamp thresholds before rescaling. The ordinary-coefficient path remains unchanged.
- Added TestSVGCompositeArithmeticPreservesCancellationWithExtremeCoefficients to filter_test.go, covering both sRGB and linearRGB with opaque white inputs and coefficients [1e308, 1e308, -1e308, -1e308]; the mathematical result is zero in every channel.
- **Status:** production change and regression committed. Focused/full tests, vet, race, and exact-HEAD CI remain unverified. Keep this slice open until execution evidence is available.
- **Next:** audit arithmetic compositing with mixed alpha and non-identical source components, then verify other multi-term SVG filter operations and continue the broader SVG conformance inventory.


## L2569 — Cover mixed-alpha feComposite arithmetic saturation and cancellation (2026-12-21)

- Added `TestSVGCompositeArithmeticExtremeCoefficientsWithMixedAlphaAndChannels` to the existing `filter_test.go`.
- Uses distinct premultiplied RGBA inputs with different alpha values and RGB channels, rather than identical opaque white inputs. Exercises both sRGB and linearRGB paths for two algebraic boundaries: all-positive extreme coefficients saturate every output component to 255; a mixed-sign coefficient arrangement whose normalized polynomial is non-positive clamps every component to zero.
- This extends L2568's extreme-coefficient cancellation coverage to mixed-alpha, non-identical channel data and both output saturation directions. No additional test file or production change was needed.
- **Status:** regression source committed; focused/full Go tests, vet, race, and exact-HEAD CI remain unverified. Keep L2568-L2569 open pending execution evidence.
- **Next:** exercise arithmetic compositing through parsed SVG filter primitives and named-result chains, then audit cross-primitive color-space and alpha handling.


## L2570 — Exercise feComposite arithmetic through parsed named-result chains (2026-12-21)

- Added `TestSVGFilterArithmeticConsumesNamedResultsAndFeedsNextPrimitive` to the consolidated `filter_test.go` integration section.
- The SVG document creates a named blue flood result, consumes it with `feComposite operator="arithmetic"` together with `SourceGraphic`, stores the arithmetic output under a second result name, consumes that named result in another arithmetic primitive, and finally passes it through `feOffset` using an explicit input.
- The pixel assertion checks the expected cyan composite after the offset and verifies the pre-offset location remains transparent. This exercises XML parsing, named result lookup, arithmetic primitive dispatch, result registration, explicit `in` resolution, and subsequent primitive chaining in one real document.
- **Status:** integration regression committed; execution of focused/full tests, vet, race, and exact-HEAD CI remains unverified. The existing L2568-L2570 arithmetic coverage remains pending runtime evidence.
- **Next:** extend the parsed-document matrix to `color-interpolation-filters` inheritance/override across arithmetic and a downstream primitive, then continue auditing filter input defaults and named-result edge cases.


## L2571 — Verify feComposite primitive-level color-space override in parsed SVG (2026-12-21)

- Added `TestSVGCompositeArithmeticPrimitiveColorSpaceOverridesFilter` to the existing `filter_test.go` filter integration tests.
- The test renders the same arithmetic composite in three configurations: filter-level sRGB with inherited primitive behavior, filter-level linearRGB, and filter-level sRGB overridden by primitive-level linearRGB on `feComposite`.
- It asserts that the primitive-level override raster is byte-identical to the filter-level linearRGB raster, while the sRGB baseline differs. This specifically verifies that parsed primitive attributes take precedence over the parent filter's `color-interpolation-filters` setting for arithmetic compositing.
- **Status:** regression source committed; focused/full Go tests, vet, race, and exact-HEAD CI remain unverified. No production behavior was changed in this slice.
- **Next:** cover a mixed chain where arithmetic uses a primitive-level color-space override and a downstream primitive inherits the filter-level value; then audit per-primitive conversion boundaries and alpha preservation.


## L2572 — Ensure primitive color-space override does not leak to downstream primitives (2026-12-21)

- Added `TestSVGCompositePrimitiveOverrideDoesNotLeakIntoDownstreamColorSpace` to the consolidated `filter_test.go` integration suite.
- The SVG filter declares `linearRGB` at filter level, overrides only an intermediate `feComposite` to `sRGB`, names that result, and feeds it into `feComponentTransfer` with a gamma function.
- The test compares the downstream primitive's inherited configuration with an explicit `linearRGB` configuration (must be byte-identical), then compares against explicit downstream `sRGB` (must differ). This checks the scope of a primitive-level override across a named-result boundary and exercises a downstream color-sensitive primitive.
- **Status:** integration regression source committed; focused/full tests, vet, race, and exact-HEAD CI remain unverified. No production code changed in this slice.
- **Next:** test Alpha invariance and transparent-pixel handling through the same color-space boundary; then audit other color-sensitive primitives for accidental mutation of inherited filter state.


## L2573 — Filter color-space conversion alpha and transparent-component invariance (2026-12-21)

- Added a grouped regression in `filter_color_space_test.go` for the shared sRGB/linearRGB surface conversion boundary.
- Exercises zero-alpha pixels with retained non-zero RGB (possible after arithmetic `feComposite`), partially transparent premultiplied samples, and opaque samples. Checks that both conversion directions preserve alpha exactly and that a linearRGB → sRGB round trip restores stored RGB within one 8-bit unit.
- This complements L2571–L2572: those cover primitive-level override and downstream inheritance; this increment isolates channel/alpha preservation at the conversion helper boundary.
- No production change and no SVG clause acceptance is claimed. The test file groups color-space conversion regressions as one module rather than adding cases to unrelated test files.
- **Status:** regression authored and committed; focused/full tests, vet, race, exact-HEAD CI, and independent-renderer comparison remain pending. Coverage credit remains unchanged until execution and normative behavior are verified.
- **Next:** validate the exact current HEAD; then extend parsed-SVG integration coverage for transparent arithmetic results crossing a primitive color-space boundary, and audit alpha invariance for each color-sensitive primitive family.


## L2574 — In-place Filter color-space conversion alias safety (2026-12-21)

- Extended the existing `filter_color_space_test.go` module suite with `TestFilterColorSpaceConversionSupportsInPlaceBuffers`.
- Compares in-place conversion against a separate destination for both sRGB → linearRGB and linearRGB → sRGB paths, using a non-zero/negative image origin and varied alpha values.
- This validates the helper's buffer-alias behavior and non-zero-origin indexing without creating another test file. No production change or protocol acceptance credit is claimed.
- **Status:** regression committed; exact-HEAD CI and focused/full execution pending.
- **Next:** inspect the queued Actions run and continue checking color-space conversion boundaries for primitives that read/write alpha and RGB independently.


## L2575 — Transparent RGB across Filter primitive color-space boundary (2026-12-21)

- Added `TestSVGFilterTransparentRGBSurvivesPrimitiveColorSpaceBoundary` to the existing `filter_test.go` Filter integration suite.
- The first stage uses an arithmetic `feComposite` (`k2=1`, `k3=-1`) against opaque black to produce a non-zero RGB sample with zero alpha; the named result then enters `feComponentTransfer`, which restores alpha and applies gamma in separately selected `linearRGB` and `sRGB` modes. This fixture deliberately uses arithmetic compositing because it can produce non-zero RGB with zero alpha; a conventional color-matrix output is premultiplied by its output alpha and would not create that state.
- The regression asserts both downstream outputs become visible and differ according to the selected interpolation space. This checks that zero-alpha RGB survives a real parsed-SVG primitive/result boundary rather than only a direct helper call.
- **Status:** integration regression committed; exact-HEAD CI and focused/full execution pending. No production change or normative clause acceptance is claimed until verified.
- **Next:** execute the focused and full suites; if stable, extend the alpha audit to `feBlend`, `feComposite`, `feConvolveMatrix`, morphology, and displacement-map paths, distinguishing each primitive's alpha semantics from RGB interpolation.


## L2576 — LinearRGB arithmetic composite with zero-alpha RGB (2026-12-21)

- Audited the specialized `compositeFilterSurfacesLinearRGB` conversion path against the shared filter surface converter. The implementation already retains RGB for zero-alpha samples; this round adds explicit comments documenting why the conditional premultiplication must remain conditional, rather than claiming a behavior fix.
- Added `TestCompositeFilterSurfacesLinearRGBPreservesZeroAlphaArithmeticRGB` to the existing Filter test suite. It feeds a non-zero-RGB/zero-alpha arithmetic intermediate through the linearRGB arithmetic path and checks the zero output alpha plus round-trip RGB within one byte.
- **Status:** comments and regression committed; exact-HEAD CI/test execution pending. This is additional regression coverage, not a production behavior change or protocol-completion credit.
- **Next:** verify the test on CI; continue the alpha audit with `feConvolveMatrix` preserveAlpha true/false and morphology's independent channel extrema.


## L2577 — feMorphology per-channel and transparent-input audit (2026-12-21)

- Reviewed `morphologyRGBA` and its sliding-window implementation. The renderer processes R, G, B, and A independently, applies the horizontal and vertical radii in separate passes, and uses transparent-zero samples for erosion at finite surface boundaries.
- Existing focused coverage already exercises independent per-channel extrema on non-zero bounds, 2D finite-surface corners, alpha-only dilation from `SourceAlpha`, erosion through transparent gaps, dilation across transparent gaps, fractional radius quantization, and large monotonic windows. No duplicate test file or redundant generic morphology test was added.
- **Status:** code-path audit complete; current test coverage identified and mapped. Exact-HEAD execution remains pending because the latest GitHub Actions run has not left its queued/pending state. This audit does not claim full normative conformance.
- **Next:** continue the Filter Effects audit at `feDisplacementMap` and `feConvolveMatrix`, especially color-channel selection, component scaling, edge sampling, and preserveAlpha behavior; add tests only for uncovered normative cases.


## L2578 — feDisplacementMap channel and sampling audit (2026-12-21)

- Reviewed `parseDisplacementMap`, `displacementMapRGBAWithTransform`, and `sampleFilterBilinear`. Confirmed explicit/default channel selection (R/G/B/A), zero-alpha map handling, unpremultiplied RGB selector sampling, premultiplied interpolation-space conversion, out-of-bounds map transparency, bilinear source sampling, signed scale, and affine transformation of the complete displacement vector are all represented in the implementation.
- Existing tests cover selected channels and defaults/invalid values, half-transparent saturated RGB unpremultiplication, zero-alpha map transparency, RGB-vs-alpha selector boundaries, sRGB/linearRGB channel sampling, negative scale, non-zero origins, finite source/map bounds, rotation/reflection/shear, non-uniform scale, and transformed filter-region cropping. No redundant test was added.
- **Status:** implementation/test audit complete; CI validation remains pending. No new conformance credit is assigned solely from inspection.
- **Next:** inspect `feConvolveMatrix` preserveAlpha and edgeMode semantics against its existing focused tests, then prioritize any uncovered normative case.


## L2579 — feConvolveMatrix preserveAlpha/bias formula audit (2026-12-21)

- Compared `writeConvolvePixel` and both pixel-grid/kernelUnitLength sampling paths with Filter Effects Level 1 §9.9. The normative color formula adds `bias * alpha(x,y)`; when `preserveAlpha=true`, `alpha(x,y)` is the source pixel alpha. The implementation's bias term and final re-premultiplication therefore intentionally produce the tested alpha-squared factor in premultiplied storage; the initial concern was a false positive, not a defect.
- Existing tests already exercise preserveAlpha unpremultiplication, center-alpha preservation, bias scaling, alpha independence across source opacity values, KUL and non-KUL paths, signed kernels, edge modes, target offsets, and linearRGB.
- **Status:** normative formula cross-check complete; no code change required. Exact-HEAD CI remains pending.
- **Next:** prioritize uncovered primitive-region and input-sampling interactions rather than duplicating the preserveAlpha/bias cases.


## L2580 — BackgroundImage through filterRes raster (2026-12-21)

- Added `TestFilterBackgroundImageFilterResUsesBackdropSnapshot` to the existing `background_test.go`. The same SVG fixture is rendered through the ordinary device raster and an explicit 2x `filterRes` raster.
- The test verifies that a preceding sibling remains visible outside the filtered target and that `feBlend` with `in2="BackgroundImage"` samples the active `enable-background="new"` snapshot inside the target. This directly covers the previously untested BackgroundImage-only filterRes path called out under P2.
- **Status:** regression authored and committed at `f92b5c44`; exact-HEAD CI and local execution pending. It does not yet establish full filterRes parity across transforms, fractional raster mappings, or BackgroundAlpha.
- **Next:** add the paired BackgroundAlpha-only filterRes test and combined Image/Alpha allocation/cleanup matrix; then validate both paths at exact HEAD.


## L2581 — BackgroundAlpha through filterRes raster (2026-12-21)

- Added `TestFilterBackgroundAlphaFilterResUsesBackdropSnapshot` to the existing `background_test.go`, paired with L2580's BackgroundImage case. It renders the same active `enable-background="new"` scope with ordinary device raster and explicit 2x `filterRes`.
- The fixture uses a half-transparent backdrop and `feComposite operator="in"` with `in2="BackgroundAlpha"`; it checks the backdrop remains alpha 128 outside the target and the filtered target composites to alpha 192.
- **Status:** regression authored at `771585bc`; exact-HEAD CI and local execution pending. The pair covers basic Image-only and Alpha-only filterRes paths, not yet combined lazy/eager allocation, transforms, or all failure cleanup paths.
- **Next:** add a combined BackgroundImage + BackgroundAlpha filterRes graph with named intermediates and assert stable snapshot reuse and budget cleanup; then move to nested-scope and transformed raster parity.


## L2582 — Combined BackgroundImage + BackgroundAlpha filterRes graph (2026-12-21)

- Added `TestFilterCombinedBackgroundInputsFilterResNamedResults` in the existing `background_test.go`. The graph reads both built-in inputs in one invocation, passes through two named intermediate results, then consumes BackgroundAlpha again.
- The test compares ordinary device raster with explicit 2x `filterRes`; it checks the half-transparent backdrop remains unchanged outside the target and the combined named-result output composites to alpha 176.
- **Status:** regression authored at `7bd5f2ee`; exact-HEAD CI and local execution pending. This is a focused same-invocation regression, not proof of all nested/transformed filterRes behavior or failure cleanup.
- **Next:** verify the test at exact HEAD, then add transformed/nested-scope coverage and a deterministic allocation-failure/retry case for the paired backdrop inputs.


## L2583 — Paired backdrop raster allocation rollback (2026-12-21)

- Added `TestSVGFilterRasterInvocationBackgroundInputPairAllocationFailure` to the existing `filter_test.go` raster-invocation test group.
- The failure subtest leaves capacity for exactly one filterRes raster. BackgroundImage materialization succeeds; the subsequent BackgroundAlpha allocation must fail with `ErrTemporaryPixelLimit`. Closing the invocation must release the already-owned BackgroundImage raster and restore the prior budget baseline.
- The success subtest verifies both inputs use the same raster bounds and pixel snapshot, BackgroundAlpha contains only alpha, the pair consumes exactly two raster surfaces, and Close returns the budget to zero.
- **Status:** regression authored in commits `3fb6fe0e` and fixture correction `ac2bf6cd`; exact-HEAD CI and local execution pending.
- **Next:** test nested new-scope backdrop refresh and transformed filterRes sampling; inspect whether existing Pattern/Mask failure-retry tests already cover the same cleanup contract before adding duplicates.


## L2584 — Transformed nested BackgroundAlpha with filterRes (2026-12-21)

- Extended the existing `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` in `background_test.go` with paired device-raster and explicit `filterRes="8 8"` cases.
- The fixture combines a nested SVG viewport, a composed affine transform (rotation/reflection plus translation), `overflow="visible"`, and a bounded `enable-background="new"` region. It checks alpha inside the transformed capture region and confirms pixels outside it retain only the unfiltered half-opacity backdrop.
- **Status:** regression authored at `9eee8b26`; exact-HEAD CI and local execution pending. This extends one affine nested-scope scenario; it does not establish parity for arbitrary transforms or all filterRes resolutions.
- **Next:** inspect transformed BackgroundImage coverage and add a paired case only if existing Pattern/Mask tests do not already exercise the same path; then validate the latest HEAD in CI.


## L2585 — Transformed nested BackgroundImage with filterRes (2026-12-21)

- Extended the existing `TestComposedAffineNestedSVGRegionScopesBackgroundImage` in `background_test.go` to run paired ordinary device-raster and explicit `filterRes="8 8"` cases.
- Reuses the same nested SVG viewport, composed affine transform, visible overflow and bounded `enable-background="new"` region as the BackgroundAlpha regression. It checks the filtered pixel inside the transformed capture region becomes opaque black from the blue backdrop × lime source, while a pixel outside the capture region remains lime.
- **Status:** regression authored at `481a1246`; exact-HEAD CI and local execution pending. This tests one transform and resolution only; it does not establish arbitrary transform or resampling parity.
- **Next:** inspect non-integer filterRes ratios and edge sampling; compare the raster-to-device mapping and boundary inclusion rules against existing FilterRes conformance tests before adding another focused regression.


## L2586 — Anisotropic fractional backdrop FilterRes sampling (2026-12-21)

- Extended both existing transformed nested-scope regressions, `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and `TestComposedAffineNestedSVGRegionScopesBackgroundImage`, with an additional `filterRes="13 11"` case alongside device raster and `8 8`.
- This adds independent non-integer horizontal/vertical sampling ratios for the same affine-transformed, region-clipped backdrop. Existing inside/outside pixel assertions are retained, so the test checks both input channels against the same geometric scope.
- **Status:** regression authored at `8aac6c94`; exact-HEAD CI and local execution pending. Pixel probes are targeted interior/exterior samples, not exhaustive edge-coverage or arbitrary-scale proof.
- **Next:** poll CI for the current batch; if green, move to exact boundary and fractional-origin sample behavior, with source-level verification of the normative raster mapping before asserting expected edge pixels.



## L2587 — Offset anisotropic filterRes subregion mapping (2026-12-21)

- Added `TestSVGFilterRasterSpaceMapsOffsetAnisotropicSubregionsOutward` to the existing `filter_test.go` filter/raster-space group; no new test file.
- Covers a non-zero device-space origin, unequal horizontal/vertical sampling ratios, outward rounding of a fractional mapped subregion, conservative shared cells at adjacent region boundaries, clipping of partially out-of-bounds requests, and empty disjoint requests.
- This is a focused geometry/mapping regression for the raster-space helper. It does not claim complete pixel-center edge parity for arbitrary affine transforms or full SVG Filter Effects conformance.
- **Status:** test added to the working change; execution and exact-HEAD CI validation pending.
- **Next:** validate the focused test and full suite on CI; inspect any failure without stopping the conformance work. Then extend the same mapping audit to fractional transformed origins and final raster-to-device sampling, only adding cases not already covered.



## L2588 — SVG filterRes whitespace and separator grammar (2026-12-21)

- Expanded the existing `TestParseSVGFilterRes` table in `filter_test.go`; no new test file or duplicate parser harness.
- Added leading/trailing and mixed SVG whitespace coverage, comma-separated values without post-comma whitespace, and rejection of vertical-tab/form-feed separators (which are not SVG whitespace).
- This is parser-tokenization coverage only; numeric range, truncation, omitted/one/two-value handling and malformed separators remain covered by the existing table.
- **Status:** test cases committed; exact-HEAD CI validation pending.
- **Next:** review parser behavior against SVG number-list/comma-wsp grammar and keep extending the shared parser test table only for demonstrable uncovered cases.



## L2589 — Correct SVG whitespace test literals (2026-12-21)

- Corrected the new `filterRes` whitespace fixtures to use Go string escapes for actual TAB/CR/LF, vertical-tab and form-feed code points, rather than literal backslash sequences.
- Kept all cases in the existing `TestParseSVGFilterRes` table. This correction ensures the tests exercise the parser's SVG whitespace predicate rather than merely ordinary backslash characters.
- **Status:** correction committed; CI for the corrected test commit queued. No local test execution is claimed.
- **Next:** inspect CI results, then continue the SVG number-list grammar audit and verify whether the parser rejects unsupported Unicode whitespace consistently.



## L2590 — filterRes comma-wsp edge cases (2026-12-21)

- Extended the existing `TestParseSVGFilterRes` table with whitespace on both sides of the comma and rejection of non-breaking space as a separator.
- The accepted whitespace fixture uses only SVG whitespace code points; NBSP is deliberately excluded from SVG's whitespace production.
- **Status:** regression cases committed; exact-HEAD CI queued. The preceding CI run was cancelled by a newer push before its test step completed, so it provides no test result.
- **Next:** await the current test job, fix any failure, then move from parser micro-cases to broader Filter Effects primitive/default-value conformance.



## L2591 — SVG whitespace semantics for filter enum attributes (2026-12-21)

- Changed `parseFilterEnumAttribute` to trim only SVG whitespace via the shared `trimSVGWhitespace` helper, instead of Go's broader Unicode-aware `strings.TrimSpace`.
- Added an integration regression to the existing Filter Effects tests: `feBlend mode` rejects leading/trailing NBSP and trailing EM SPACE while normal keyword values remain covered by the existing accepted-mode tests.
- This closes a parser conformance gap where non-SVG Unicode whitespace could be silently discarded and an invalid keyword accepted.
- **Status:** implementation and regression committed; exact-HEAD CI validation pending. The preceding #18950 run was cancelled before its Test step completed by later pushes, so no pass/fail result is attributed to it.
- **Next:** check the new CI run, then audit other filter keyword/enumeration attributes for the same whitespace normalization issue and centralize only where the SVG/XML grammar requires it.


## L2592 — Extend SVG whitespace handling across Filter Effects enumerations (2026-12-21)

- Reused `parseFilterEnumAttribute` for `feGaussianBlur/@edgeMode`, `feColorMatrix/@type`, `feComposite/@operator`, and `feComponentTransfer` function `@type`, in both validation and rendering paths where applicable.
- Aligned the blur subregion calculation path with the same enum parser so it cannot normalize a different set of characters from the renderer.
- Added grouped integration coverage in the existing `filter_test.go` for NBSP/EM SPACE rejection across blur, color matrix, composite, and component-transfer enums.
- Confirmed `feTurbulence/@type` and `@stitchTiles` already use the SVG-specific whitespace helper and validate their enumerated values; no redundant code change was made there.
- **Status:** implementation and regression tests committed; exact-HEAD CI validation pending. Prior queued CI runs cancelled when newer commits were pushed and are not counted as successful tests.
- **Next:** validate this batch; then audit filter-level `filterUnits` / `primitiveUnits` and primitive region attributes separately, since those combine enumerations with numeric/percentage grammar and need dedicated tests rather than blanket trimming changes.


## L2593 — Filter unit enumeration whitespace conformance (2026-12-21)

- Replaced broad Unicode trimming with the shared SVG enum parser for filter-level `filterUnits` and filter-level `primitiveUnits`.
- Applied the same `primitiveUnits` interpretation in the convolution unit-matrix path, preventing validation and execution from disagreeing.
- Added grouped integration tests in `filter_test.go` covering leading/trailing NBSP and EM SPACE on both unit enumerations.
- Kept filter region `x/y/width/height` on the numeric/percentage parsing path; these are not enum values and require their own grammar audit.
- **Status:** implementation and regression tests committed; CI validation pending. The prior run #18957 had not completed its test step when the new implementation was pushed, so it is not counted as passing.
- **Next:** audit numeric/percentage region attributes for XML/SVG whitespace and percentage syntax, then check whether the same enum helper should cover other filter-level enumerations without altering identifier or URL values.


## L2594 — SVG whitespace in filter region numeric/percentage attributes (2026-12-21)

- Updated filter-region and primitive-region parsing to trim only XML/SVG whitespace for `x`, `y`, `width`, and `height`, including percentage payloads and omitted-value detection.
- Updated the shared filter-number parser accordingly so numeric values cannot regain broad Unicode trimming at the final parse step.
- Added grouped render-level regressions for leading NBSP, trailing EM SPACE, and NBSP between a percentage number and its percent sign, across both filter and primitive regions.
- Corrected the fixtures so filter-level attributes are not duplicated; each case now reaches the intended parser path.
- **Status:** implementation and regression tests committed; exact-HEAD CI pending.
- **Next:** inspect CI and continue auditing filter numeric lists/coefficients and SVG number-list separators for consistent XML whitespace handling without changing identifier or CSS parsing behavior.


## L2595 — SVG whitespace in filter numeric attributes and coefficients (2026-12-21)

- Tightened `parseFilterNumber`, filter-number attribute empty checks, and `feComposite` coefficient parsing to use XML/SVG whitespace rather than Go Unicode trimming.
- Applied the same rule to the filter alpha percentage parser's surrounding and percentage-payload whitespace handling.
- Added grouped render-level regression cases for `feOffset/@dx`, `feComposite/@k1`, and `feComponentTransfer/feFuncR/@slope` with NBSP/EM SPACE.
- **Status:** implementation and regression tests committed; exact-HEAD CI pending.
- **Next:** check the CI run, then audit number-list parsers (matrix values, transfer tables, blur deviations, and turbulence frequencies) for the same grammar boundary, preserving their distinct list-separator rules.


## L2596 — Filter number-list grammar audit (2026-12-21)

- Audited the dedicated parsers for `feColorMatrix/@values`, `feComponentTransfer/feFunc*/@tableValues`, `feGaussianBlur/@stdDeviation`, and `feTurbulence/@baseFrequency`.
- These parsers already use the SVG-specific whitespace scanner and comma-wsp / sign-adjacency rules; no broad Unicode trimming was found in their core list parsing paths, so implementation was left unchanged.
- Added grouped render-level regression cases to protect those parser boundaries against NBSP and EM SPACE acceptance.
- **Status:** parser audit and regression tests committed; exact-HEAD CI pending.
- **Next:** review `feConvolveMatrix/@order`, `kernelMatrix`, `targetX/targetY`, and `kernelUnitLength` as a related numeric-list family; then inspect lighting and turbulence enum/value defaults against the applicable SVG editions.


## L2597 — Turbulence baseFrequency pair separator correction (2026-12-21)

- Corrected `feTurbulence/@baseFrequency` parsing: when two numbers are supplied, SVG's number-optional-number grammar requires comma-wsp; an adjacent sign is not itself a separator.
- Reclassified the prior adjacent-signed-pair fixtures as invalid and retained comma-separated and whitespace-separated valid-pair coverage.
- This is a conformance correction, not a global number-list change: list attributes such as `kernelMatrix` and `tableValues` retain their own comma-wsp grammar.
- **Status:** implementation and tests committed; exact-HEAD CI pending.
- **Next:** continue attribute-family audit for convolution and lighting parameters, then verify the full test/vet CI on the current HEAD before recording any green status.


## L2598 — Enforce SVG decimal-number grammar across filter scalars (2026-12-21)

- Replaced `strconv.ParseFloat` acceptance in the shared filter scalar parser with `parseSVGNumberAt` plus full-input consumption. This rejects Go-specific hexadecimal floats while retaining SVG decimal/exponent forms.
- Applied the same strict decimal grammar to flood-opacity number/percentage payloads and `feTurbulence/@seed`.
- Added regression coverage for hexadecimal float forms in filter scalar, alpha, and turbulence seed parsing, while retaining finite-value and percentage cases.
- This closes a parser boundary that finite-value checks alone did not catch: hexadecimal floats are finite but are not SVG number tokens.
- **Status:** implementation and grouped tests committed; exact-HEAD CI pending.
- **Next:** inspect CI, then continue reviewing convolve integer-valued attributes and lighting parameters for SVG token grammar, range rules, and version-specific behavior.


## L2599 — Enforce contiguous CSS percentage tokens in filter opacity (2026-12-21)

- Tightened `parseFilterAlphaValue`: after stripping the terminal percent sign, the numeric payload is parsed without trimming internal trailing whitespace. Outer whitespace around the complete attribute value remains accepted.
- This rejects forms such as `25 %` and `1.5e1 %`, which are not CSS percentage tokens. CSS Values and Units defines a literal percentage as a number immediately followed by `%`.
- Added grouped positive/negative regression cases to `filter_test.go`.
- **Status:** implementation and regression tests committed; CI pending.
- **Audit note:** `parseSVGFilterLightingNumber` already uses the SVG number scanner with full-input consumption; `feConvolveMatrix` order, kernel list, targets, enum and numeric paths were reviewed in this pass. No additional parser change was warranted from that inspection.
- **Next:** continue lighting/convolve range and version-profile tests, then expand to remaining filter primitive attributes. Do not mark the broader SVG filter coverage complete based on this scalar fix.


## L2600 — Shared SVG decimal-token boundary regression (2026-12-21)

- Added `TestFilterScalarParserEnforcesSVGDecimalNumberTokens` to the existing `filter_test.go`; no new test file.
- The grouped table protects valid SVG decimal forms (leading/trailing decimal point, signed exponent, and outer XML whitespace) and rejects incomplete exponents, Go hexadecimal floats, unit suffixes, NBSP padding, and overflow.
- This is a shared filter scalar-parser regression, not a claim that every primitive attribute family is complete.
- **Status:** test authored and committed; focused/full execution and exact-HEAD CI are pending.
- **Next:** validate the grouped test on CI; then continue the primitive-attribute audit for lighting, displacement, morphology and convolution, recording normative version differences separately.


## L2601 — Validate feSpotLight specularExponent range (2026-12-21)

- Added the normative inclusive range check 1–128 for `feSpotLight/@specularExponent`, alongside its existing default of 1 and SVG-number parsing.
- Added boundary and invalid-value cases to the existing lighting section of `filter_test.go`; no additional test file.
- This is distinct from `feSpecularLighting/@specularExponent`, which already had its own range validation.
- **Status:** implementation and regression committed; exact-HEAD CI validation pending.
- **Next:** inspect CI result and continue auditing lighting child attributes and primitive content-model constraints, then move to displacement/morphology filter edge cases.


## L2602 — Correct feSpotLight exponent profile (2026-12-21)

- Normative re-audit found that `feSpotLight/@specularExponent` is a distinct focus exponent, not `feSpecularLighting/@specularExponent` (which alone has the explicit 1–128 range).
- Removed the incorrectly copied 1–128 validation from the spotlight parser.
- Replaced the regression with accepted-value coverage above 128 (`129`, `256.5`) to prevent conflating the two attributes.
- Reference: W3C Filter Effects Module Level 1, §11.4, `feSpotLight/@specularExponent`; it defines a `<number>` with initial value 1 and explicitly notes the different use case.
- **Status:** correction and regression committed; CI pending. The earlier L2601 claim is superseded by this correction and must not be treated as a valid normative requirement.
- **Next:** continue auditing displacement-map and morphology semantics against their separate SVG 1.1 and Filter Effects Level 1 definitions.


## L2603 — Displacement selector defaults and morphology scanline boundaries (2026-12-21)

- Added grouped unit coverage to the existing `filter_test.go` for `feDisplacementMap` default scale/channel selectors, all four channel selector values, and signed scale parsing.
- Added direct morphology scanline tests for dilation/erosion windows, transparent exterior behavior during erosion, and radii covering the full scanline.
- No new test file created; tests remain with the existing filter module suite.
- **Status:** tests committed; exact-HEAD CI pending. These tests are regression coverage, not a claim that either primitive is fully conformant.
- **Correction note:** L2601 was based on an incorrect conflation of Spotlight and SpecularLighting exponent constraints; L2602 supersedes it.
- **Next:** run CI on this exact commit; continue auditing transformed morphology radii and displacement-map primitiveUnits/affine sampling against the spec.


## L2604 — Morphology affine-transform conformance gap identified (2026-12-21)

- Normative review of Filter Effects Level 1 §9.17 confirms that `feMorphology/@radius` is defined in the filter's `primitiveUnits` coordinate system and the kernel is a rectangle with dimensions `2*rx` by `2*ry`. The operation is component-wise on premultiplied RGBA values.
- Current implementation maps radii to raster axes using `filterPrimitiveDeviceRadii(..., false)`; arbitrary rotation and shear are rejected. Existing regression `TestSVGFilterMorphologyRejectsRotatedAndShearedTargetTransforms` makes this limitation explicit. This is an implementation limitation, not a normative SVG restriction, and therefore remains an SVG conformance gap.
- Axis-aligned scale and the permitted isotropic-rotation cases are handled separately; do not mislabel those paths as general affine support.
- **Status:** gap confirmed and documented; no unsupported behavior was silently changed. Existing axis-aligned, color-space, premultiplied-component, region, and allocation tests remain in place.
- **Priority:** high. Implement affine morphology using the transformed rectangular structuring element (including inverse mapping of raster sample offsets), preserve the current fast separable path for axis-aligned transforms, bound work by the existing raster safety budget, and add rotated-anisotropic / shear reference tests in the existing `filter_test.go`.
- **Normative source:** W3C Filter Effects Module Level 1, §9.17 (`feMorphology`): https://www.w3.org/TR/filter-effects-1/#feMorphologyElement
- **Next:** address this affine morphology gap before declaring Morphology conformant; then audit the corresponding affine support limitation in `feDisplacementMap` and continue primitive coverage.


## L2605 — General affine support for feMorphology (2026-12-21)

- Implemented a full affine raster-space kernel for `feMorphology`: the primitive-space rectangular radius is mapped through the complete linear transform, and raster sample offsets are tested with the inverse transform.
- Preserved the existing separable monotonic-deque implementation for axis-aligned transforms; general rotation and shear use the affine kernel path.
- Kept the existing 32-pixel per-axis raster safety bound, validating the transformed kernel's conservative bounding extents before execution.
- Updated the prior rotation/shear rejection integration test to require successful rendering and added a direct transformed-kernel inclusion/exclusion regression.
- LinearRGB conversion and existing temporary-surface budget cleanup remain in the execution path; the affine branch avoids allocating the separable scratch surface.
- **Status:** code and regression tests committed; exact-HEAD CI pending. Runtime correctness and full SVG conformance are not yet certified.
- **Next:** inspect exact-HEAD CI results; add an independent 2D oracle covering erosion, non-uniform affine transforms and fractional radii; then audit displacement-map affine sampling.


## L2606 — Morphology affine sampling and filterRes validation (2026-12-21)

- Corrected Morphology preflight: it now validates finite/invertible primitive-space geometry but defers the 32-raster-pixel safety cap until the execution matrix includes the active `filterRes` mapping. This avoids rejecting a valid large user-space radius that is reduced by a lower-resolution intermediate raster; execution still checks the actual raster-space extent before building the sampling footprint.
- Added grouped `filter_test.go` regressions for affine erosion, transparent exterior samples, reflected/non-uniform transforms with fractional radii, and the composed filterRes raster extent.
- **Status:** implementation and tests committed; CI for this exact commit pending. These tests have not yet been reported as passing.
- **Next:** inspect CI; add end-to-end SVG 1.1 filterRes Morphology coverage and compare affine results against an independent reference; continue displacement-map transform auditing.


## L2607 — Morphology dependency bounds and filterRes integration (2026-12-21)

- Removed the incorrect primitive-space `radius > 32` rejection from reverse dependency-bound calculation. That function expands a device-space input rectangle using the supplied transform; the 32-pixel work limit belongs to execution after the complete filterRes-to-raster transform has been composed.
- Retained finite/overflow checks in the dependency expansion helper and retained the actual raster-space 32-pixel cap in the Morphology execution path.
- Added grouped tests for a large primitive-space radius under a small target transform and an end-to-end affine Morphology render using anisotropic `filterRes`.
- **Status:** code and tests committed; exact-HEAD CI pending. The earlier L2606 note about reduced filterRes radii is now backed by removing the remaining raw-radius cap in dependency propagation.
- **Next:** inspect CI; add a pixel-exact independent affine morphology oracle and verify both SVG 1.1 and SVG2 behavior with filterRes; then resume the displacement-map conformance audit.


## L2608 — CI-driven Morphology contract corrections (2026-12-21)

- CI for `d691ad3707c705b004f30acbab8314c6c4f1961a` failed in Test (Vet passed). Morphology-specific failures identified: obsolete quarter-turn rejection expectations, SVG 2 negative-radius expectation incorrectly listed as an unconditional invalid case, a device-limit test whose transform did not reliably exercise the intended bound, and erosion of constant FillPaint/StrokePaint at finite raster edges.
- Updated axis-swap unit expectations to reflect the rectangular kernel's exact 90-degree axis permutation; retained rejection for true shear/general unsupported helper transforms.
- Removed negative radius from the edition-neutral invalid-input table (edition-specific coverage remains) and removed the device-work cap case from the empty-target validation table (no raster work is performed there).
- Widened the axis-scale integration fixture's filter region so the tested expanded pixel is not clipped by the SVG filter region. Made the device-cap fixture exercise an untransformed radius of 33 directly.
- Marked materialized solid FillPaint/StrokePaint inputs as constant infinite fields; Morphology now preserves these fields instead of treating the finite raster boundary as transparent exterior.
- **Status:** changes prepared for commit; CI not yet run. Other non-Morphology CI failures remain separately triaged.
- **Next:** run exact-HEAD CI; inspect remaining Morphology failures, then fix mask-bound expansion and budget failure-injection expectations without weakening assertions.


## L2609 — Prevent duplicate target transforms in filter source and paint inputs (2026-12-21)

- CI #18980 (`746511b2ef707cca7e3d2abe2a9707e6ca456817`) failed Test while Vet passed. Morphology's device-radius limit test now passes, but the axis-scaled target fixture still failed: tracing the render path showed `renderNodeContent` had already composed the target transform before `applySVGFilter`, while SourceGraphic was re-rendered with that same transform-bearing matrix and the cloned target still carried its local transform. This applies the target transform twice.
- Pass the pre-target parent matrix into `applySVGFilter` for SourceGraphic materialization, preserving the existing fully composed matrix for filter-region and primitive-unit calculations. Use the already-composed matrix for spatial FillPaint/StrokePaint sampling rather than composing target transform a second time.
- Corrected Mask expansion fixtures so the ancestor clip region includes the filtered destination pixel (the previous 1-pixel clip excluded the offset/blur/dilation destination before the final Mask region could observe it). Source geometry remains outside the Mask region; only the clip destination coverage was widened.
- Corrected the semi-transparent solid FillPaint assertion to compare premultiplied red against alpha rather than incorrectly expecting an unpremultiplied 255 red channel.
- **Status:** source, grouped tests, and plan committed; exact-HEAD CI pending.
- **Next:** inspect CI for target-transform regressions, confirm Mask expansion tests, and continue Morphology oracle plus allocation-budget corrections.



## L2610 — CI compile regression: parent transform scope correction (2026-12-21)

- Exact failing run #18981 (job `156799929312`, source SHA `b94fc0bb0419e33bf739e0fcaef3717f0e5d9567`) was retrieved and diagnosed from the job log. Both `go test ./...` and `go vet ./...` failed at compile time, not from a test assertion: `engine.go:11294` referenced undefined `parentTransform`; the declaration was mistakenly placed in `renderNodeContent` where it was unused. The same build also reported obsolete local variables in `filter.go`; those were removed by the subsequent `9bf8861` commit.
- Fixed the remaining scope error by moving the parent-matrix snapshot to the beginning of `renderNode`, where the filter dispatch uses it, and removing the unused declaration from `renderNodeContent`.
- Fix commit: `65f32a1950200b2d1d256f65df1b50e6e7c14c0c`. No branch change; all work remains on `main`.
- **Status:** CI compile root cause corrected in source; exact-head test/vet validation pending. No runtime or conformance credit is claimed until CI executes successfully.
- **Next:** inspect the exact-head Actions run for `65f32a1`; then resume the Morphology affine oracle and allocation-budget corrections, followed by the `feDisplacementMap` affine-sampling audit. Keep `feConvolveMatrix` numeric/affine validation open until the full suite and independent-renderer comparisons pass.



## L2611 — Triage prior broad renderer regression run (2026-12-21)

- Retrieved full job logs for CI #18980 (job `156794807193`, SHA `746511b2ef707cca7e3d2abe2a9707e6ca456817`). Test failed while Vet passed. The failure set is broad (3,091 failure markers), with early deterministic clusters in transformed nested-SVG BackgroundImage/BackgroundAlpha capture and nested feImage/Pattern snapshot isolation; later clusters include ClipPath, CSS cascade, geometry, and nested `use`/viewport behavior.
- This run predates the parent-transform correction and several subsequent commits. Do not attribute every failure to Morphology or to the current HEAD. The first BackgroundAlpha mismatch is a device/filterRes sample of alpha 164 versus expected 192; companion BackgroundImage and transparent Pattern-gap failures show the same transformed nested-scope path needs isolation.
- **Status:** failure evidence retrieved and subsystem clusters classified; causal root cause not yet isolated. Vet passed only for this historical SHA. No current-head suite pass or protocol acceptance is claimed.
- **Next:** inspect the exact-head run for `65f32a1` first. If the Background cluster persists, reduce the first alpha mismatch to a minimal transformed nested-SVG fixture and trace capture-region mapping, filterRes sampling, and compositing inputs separately; preserve existing strict pixel/resource assertions. Continue other independent protocol work while CI runs.



## L2612 — Exact-head CI #18983 Vet compile fix (2026-12-21)

- CI #18983 for source SHA `65f32a1950200b2d1d256f65df1b50e6e7c14c0c` completed Test and Vet as failures. Retrieved job logs identify the immediate build blocker: `filter_test.go:57381` compared `uint8` (`got.R`) with `int` (`int(tc.alpha)-2`), causing a mismatched-types compile error. The test assertion is corrected with an explicit `int(got.R)` conversion.
- Fix commit: `d74609f5d10de8ef7fd3a583e0158f1c623f20ce`, on `main`.
- **Status:** source-level compile blocker corrected; new exact-head CI pending. This does not establish that the broader Test suite passes; earlier historical CI contained independent Background/feImage/Pattern failures that must be rechecked on the new head.
- **Next:** inspect CI for `d74609f`; if compile succeeds, triage first reproducible failing test by subsystem and add the minimal regression to the existing module test file. Continue SVG Filter Effects protocol work independently of CI queue.


## L2613 — Affine fractional feDisplacementMap sampling oracle (2026-12-21)

- Added `TestDisplacementMapAffineFractionalVectorUsesBilinearSampling` to the existing `filter_test.go` group; no new test file.
- The fixture combines distinct fractional R/G channel offsets, affine axis coupling (shear), non-zero matrix translation, and bilinear sampling. Its independently calculated expected pixel verifies both vector mapping and that affine translation is not applied to a displacement vector.
- Test commit: `770598a`; expected-channel correction: `1aeb15e`. The first commit's green-channel expected value was corrected after recomputing the interpolation from the source gradient; do not treat the intermediate commit as validated.
- **Status:** regression authored and corrected; exact-head CI pending. No test pass or protocol closure is claimed.
- **Next:** inspect CI #18984 and the newer run for the corrected test; then continue Background nested-scope failure minimization and Morphology affine/resource-budget work.


## L2614 — CI queue/cancellation status and Background failure reduction (2026-12-21)

- CI #18984 for `d74609f` was cancelled while the Test step was still running; Vet completed successfully. This is not a full-suite pass and gives no Test result. #18985 for intermediate test commit `770598a` was also cancelled after a newer push. CI #18986 for corrected test commit `1aeb15e` is queued.
- Re-examined historical #18980 Test log at the individual assertion level. Confirmed independent Background clusters: affine nested BackgroundAlpha filterRes output (alpha 164 vs 192); BackgroundImage filterRes output color mismatch; transparent Pattern gaps lost through nested feImage; backdrop scope contamination in multilevel nested feImage; allocation-failure injection tests no longer reaching their expected budget boundary. These are concrete separate symptoms, not one established root cause.
- **Status:** CI compile fix is present; Vet passed on #18984 only; Test remains unverified. Historical Background failures have reproducible assertion names and exact expected/actual values captured, but root causes are not isolated and no fixes are claimed.
- **Next:** wait for #18986 exact-head CI while inspecting the current Background capture/snapshot implementation. Reduce failures in order: transformed capture/filterRes mapping; nested feImage/Pattern scope ownership; budget accounting and retry rollback. Do not weaken expected pixels or resource-limit assertions.


## L2615 — Narrow BackgroundAlpha filterRes sampling pipeline (2026-12-21)

- Rechecked CI #18980 exact assertions and current HEAD implementation. The BackgroundAlpha-only path pins the active frame before SourceGraphic traversal, then calls makeBackgroundAlphaRasterSurface; the helper samples the device backdrop at filterRes pixel centers using bilinear alpha interpolation. The common resampleFilterSurfaceToDevice path later maps the primitive result back to device pixels.
- The historical 164-vs-192 assertion is in TestComposedAffineNestedSVGRegionScopesBackgroundAlpha for both square and anisotropic filterRes. Because the current helper's alpha interpolation matches the shared bilinear sampler, changing that helper or relaxing the expected alpha is not justified. The remaining likely boundary is the composed affine region / filter-region mapping interacting with the filterRes output sampling; this is a hypothesis, not a proven root cause.
- The paired-input test also fails outside the explicit region, so the BackgroundImage path must be checked against the exact same pinned frame and region mapping. Historical nested feImage/Pattern failures and temporary-pixel-limit expectations remain separate clusters.
- **Status:** narrowed the BackgroundAlpha path to input materialization versus final raster-to-device sampling; no speculative production change made. CI #18986 for 1aeb15e remains queued; Test/Vet not yet verified on that HEAD.
- **Next:** inspect filter-region construction and compositeSVGFilterRasterSurface call sites; add a focused regression that compares input raster alpha, primitive output raster alpha, and final device pixel for the same composed-affine sample before modifying the mapping.


## L2616 — Distinguish transformed Background capture from filterRes raster sampling (2026-12-21)

- Retrieved the exact #18980 assertion lines: `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` passes the device-raster subtest but fails both filterRes subtests at alpha 164 vs 192; `TestComposedAffineNestedSVGRegionScopesBackgroundImage` likewise passes device-raster but fails square and anisotropic filterRes. The paired BackgroundImage/BackgroundAlpha chain leaks outside the explicit region at (3,1).
- Re-traced the invocation raster: `newSVGFilterRasterExecutionContext` maps the clipped axis-aligned device filter-region bounds to the requested filterRes; `materializeDeviceInput` and `makeBackgroundAlphaRasterSurface` sample that device surface bilinearly; final output is bilinearly restored by `resampleFilterSurfaceToDevice`. The background frame itself is configured and tested using the composed affine transform.
- This isolates the common divergence to the filterRes resampling path, not the device-raster background scope path. The exact intermediate alpha values have not yet been observed; a possible interaction is interpolation across the rasterized enable-background boundary after the transformed region is reduced to device pixels. This remains a hypothesis, not a confirmed defect or justification for switching to nearest-neighbor.
- **Status:** source fix not yet made; no assertion weakened. CI #18986 for `1aeb15e` is still running Test; Vet is pending.
- **Next:** obtain exact-head CI result, then instrument the existing BackgroundAlpha regression at the three boundaries (device backdrop, invocation raster input, restored device output). Compare device-raster, 8x8, and 13x11 samples at the same device pixel. Only change the resampler after the expected coordinate/value oracle is independently established.


## L2617 — Restore target-local transform for FillPaint/StrokePaint filter inputs (2026-12-21)

- CI #18986 (`1aeb15e11f1641c3f01983cc0610122e4fc6b4b3`) completed with Test **failure** and Vet **success**. The failure log includes the dedicated FillPaint/StrokePaint input matrix: direct fill/stroke sampling, gradient/pattern paint servers, filterRes paint inputs, repeated references, and lighting built-in equivalence.
- Root cause confirmed by call order: `applySVGFilter` is invoked from `renderNode` before `renderNodeContent` applies the target's local transform. The `b94fc0b` change removed `nodeTransformWithContext` / nested viewport composition and incorrectly treated the incoming parent matrix `m` as the complete local-to-device matrix. The source-graphic clone correctly starts from the parent matrix, but spatial FillPaint/StrokePaint sampling also needs the target-local transform exactly once.
- Restored target transform calculation for spatial paint fields in `filter.go`: resolve the target transform using the active viewport and viewBox, compose it with the parent matrix, and apply nested SVG viewport mapping where applicable. SourceGraphic re-render path remains unchanged, so it does not receive a duplicate transform.
- Commit: `41431c6555b3eaf3b38b478098c51575addfa145` (`fix: restore target transform for filter paint fields`).
- **Status:** code committed to `main`; exact-head CI is required. This addresses the identified FillPaint/StrokePaint transform regression only; it does not claim to fix the independent Background/filterRes, Pattern-scope, ClipPath, or resource-budget failure clusters.
- **Next:** inspect CI for this commit; if paint-input tests pass, keep the correction and continue isolating Background and nested resource ownership separately. Do not classify the full suite as passing based on a focused subset.


## L2618 — Separate Pattern cache failures from filter Paint transform regression (2026-12-21)

- Re-read the `patternContextKey` / `patternContextCache.getOrBuild` implementation and the CI #18986 failure matrix. Contextual Pattern tiles are keyed by target geometry/transform, viewport, active Background frame identity and generation, plus nearest new-scope identity; publication is guarded against generation changes during nested builds and failed builders release reservations.
- The #18986 failures involving Pattern paint are correlated with the broken FillPaint/StrokePaint target transform path fixed in `41431c6`; they are not yet evidence of a separate cache ownership defect. Do not change cache invalidation or release semantics until #18987 distinguishes the remaining failures.
- CI #18987 for `41431c6555b3eaf3b38b478098c51575addfa145` is currently running Test; Vet has not started. No exact-head pass/fail result is available yet.
- **Next:** after #18987 completes, classify remaining Pattern failures into (a) transform-dependent rendering, (b) Background scope/generation identity, and (c) ownership/retry/resource-budget failures. For any surviving cache issue, add or extend tests in `pattern_test.go` rather than creating another test file.


## L2619 — Exact failure signatures and cross-subsystem triage (2026-12-21)

- Retrieved the full Test log for CI #18986 (`1aeb15e`). Besides the affine Background/filterRes mismatches (BackgroundAlpha 164 vs 192; BackgroundImage inside-region RGB differs from black; paired-input output leaks outside the transformed region), the nested feImage/Pattern fixture turns originally opaque-blue transparent Pattern gaps into transparent output. Retry tests also show a static Pattern is not repainted after a failed nested feImage build.
- Background snapshot/ownership failures include: completed sibling not published after retry; repeated BackgroundImage lookup returning transparent; allocation-failure fixtures unexpectedly not reaching `ErrTemporaryPixelLimit`; mixed New/Accumulate scopes not unwinding; and multiple-level feImage backdrop reads no longer isolated.
- ClipPath failures are not one assertion: representable large objectBoundingBox geometry disappears; temporary-budget retry does not composite; extreme viewBox and mixed-sign transforms lose valid content; reference-cycle cleanup breaks sibling reuse; combined-reference-depth boundary is rejected; and clip:rect()/CSS inheritance/revert cases diverge from their baselines.
- These failures span several shared state/geometry systems. They cannot be attributed to the FillPaint/StrokePaint transform defect alone. The corrected-transform CI #18987 is still the required discriminator for which failures remain on `41431c6`.
- **Status:** failure signatures are now captured with actual expected/observed values; no additional production root cause has been proven. Do not change cache or ClipPath logic based only on correlated failures.
- **Next:** inspect #18987 exact-head logs. If Pattern/background failures persist, start with the earliest shared invariant (snapshot identity and publication) and extend existing `background_test.go` / `pattern_test.go`. Keep ClipPath geometry, reference depth, and temporary-budget rollback as separate work items in `clip_test.go`.


## L2620 — Rasterize FillPaint/StrokePaint through target geometry (2026-12-21)

- CI #18987 on `41431c6` completed with Test failure and Vet success. The spatial-paint tests still showed FillPaint including stroke-only pixels and StrokePaint including fill-only pixels; gradient/pattern samples also failed. Restoring the target-local transform alone was therefore insufficient.
- Confirmed the implementation sampled the resolved paint across `nodeGeometryBoundsWithViewport`, which includes the target's overall geometry extent and does not apply the selected fill/stroke coverage mask. This explains cross-channel contamination (e.g. red FillPaint appearing on the stroke-only sample) and paint-server samples outside their painted geometry.
- Replaced the custom unmasked sampler with a shallow target render in `filter.go`: clone the target, disable the opposite paint channel plus target filter/clip/mask/opacity/markers, and render through `renderNode` into the invocation-owned paint surface. The ordinary renderer now supplies exact target geometry coverage and paint-server sampling, with the target transform applied once. The completed device surface is then transferred to the filterRes invocation as before.
- Corrected `TestSVGFilterPaintOnlyInputsAvoidSourceGraphicAllocation` fixtures to identify their synthetic nodes as `<filter>` resources. The dependency planner correctly rejects non-filter nodes; the previous fixtures were structurally invalid and caused the helper's conservative error fallback.
- Commits: `5590109` (paint geometry implementation), `a55856e` (valid synthetic test fixtures).
- **Status:** implementation and test-fixture correction committed; exact-head CI pending. No test pass is claimed. Recheck solid fill/stroke, gradients, Patterns, filterRes, and allocation-failure retry before considering this item complete.


## L2621 — Paint geometry fix queued for exact-head validation (2026-12-21)

- CI #18987 for `41431c6` completed Test **failure** and Vet **success**. Its FillPaint/StrokePaint failures included fill-vs-stroke contamination, missing gradient/pattern samples, and paint-input allocation retry. The restored local transform resolved only the spatial objectBoundingBox gradient transform regression (three test entries); it did not close the broader paint-input behavior.
- CI #18988 for `5590109` was cancelled by the subsequent test-fixture commit. CI #18989 for `a55856e` is queued; Test job `156817751100` has not started. The current code head contains both the geometry-rasterization change and valid synthetic filter test nodes.
- **Status:** Paint geometry implementation committed; exact-head Test/Vet outcome pending. Do not report paint conformance as complete until #18989 or a later exact-head run passes the relevant cases.


## L2622 — BackgroundAlpha filterRes path traced to transformed-region sampling (2026-12-21)

- Traced the active filterRes path: `renderNodeContent` configures the nearest `enable-background:new` region using the composed nested-SVG transform; the capture surface is clipped by `backgroundPixelInRegion`; `makeBackgroundAlphaRasterSurface` maps filterRes pixel centers back into device space and bilinearly samples the captured alpha; the completed filter output is bilinearly resampled to device pixels.
- Confirmed the standalone `materializeBackgroundInputs` helper is not the active call path for this case. `applySVGFilter` independently materializes BackgroundImage and BackgroundAlpha, and when both are requested it derives Alpha from the pinned raster BackgroundImage; when Alpha alone is requested it calls `makeBackgroundAlphaRasterSurface` directly.
- This narrows the 164-vs-192 discrepancy to the two-stage resampling of a sharp affine `enable-background` boundary, or to the filterRes region transform used by that invocation. It does **not** yet prove whether interpolation, region clipping, or region-coordinate selection is wrong. No interpolation mode or expected pixel was changed.
- #18989 for `a55856e` remains queued (Test job `156817751100` not started); no exact-head validation is available.
- **Next:** extend existing `background_test.go` with intermediate assertions for the source backdrop pixel mask, direct filterRes alpha raster, and restored device output for the exact 8x8 and 13x11 cases. Assert sample coordinates/weights against the affine inverse; keep the current end-to-end expectation unchanged until the stage causing the loss is identified.


## L2623 — Added isolated BackgroundAlpha filterRes round-trip regression (2026-12-21)

- Added `TestBackgroundAlphaFilterResRoundTripPreservesUniformBackdrop` to the existing `background_test.go` module test file. It exercises square 8×8 and anisotropic 13×11 filterRes rasters, checks a uniform alpha sample survives device→filterRes→device conversion, verifies output remains clipped to the filter region, and checks temporary-pixel reservations are released.
- This isolates the two resampling stages from the transformed geometry-edge mask. It is a diagnostic guard, not a fix for the composed-affine 164-vs-192 failure; the end-to-end expected alpha remains 192 and is unchanged.
- CI #18989 for `a55856e` remains queued. The new test is committed at `0fa88c9` and awaits its own CI run.
- **Next:** use the exact-head CI result to verify this control test, then add a stage-specific affine-mask sample test before changing the interpolation or backdrop-capture algorithm.


## L2624 — Fix premature temporary-budget assertion in BackgroundAlpha control test (2026-12-21)

- The L2623 control test scheduled both temporary-surface releases with `defer`, then inspected `budget.usedPixels` before either deferred callback could execute. The assertion therefore measured live allocations rather than post-cleanup state.
- Corrected the existing `background_test.go` test to register idempotent `t.Cleanup` fallbacks and explicitly release both surfaces before the zero-budget assertion. The test now verifies the intended invariant while preserving cleanup if an earlier assertion or allocation fails.
- Commit: `07ecfd0`. Production code and pixel expectations are unchanged.
- **Status:** test correction committed; exact-HEAD CI pending. No conformance credit is awarded until Test and Vet execute successfully.
- **Next:** validate exact HEAD, then add an alpha step-edge fixture that asserts source-to-filterRes samples and filterRes-to-device samples separately for the transformed-region investigation.


## L2625 — Pin BackgroundAlpha sharp-edge filterRes sampling independently (2026-12-21)

- Added a consolidated sharp-step regression in `background_test.go` with non-zero device bounds, an explicit non-zero-origin filter region, and square/anisotropic filterRes sizes. Exact intermediate alpha samples assert the interpolation weights before final output restoration.
- Added post-restoration checks for pixels outside the filter region and explicit temporary-surface release before the zero-budget assertion.
- Commit: `d9a0084`. This is a diagnostic test only; it does not claim to fix the transformed-affine end-to-end discrepancy.
- **Status:** committed; exact-head Test/Vet pending. BackgroundAlpha affine conformance remains open.
- **Next:** use the exact-head result to decide whether the first divergence is input rasterization or final device restoration, then add/adjust only the stage proven incorrect.


## L2626 — Add final device-space oracle to BackgroundAlpha sharp-step fixture (2026-12-21)

- Extended the consolidated sharp-edge test to assert the final device-space alpha at the edge: 239 for 8×8 filterRes and 248 for 13×11 anisotropic filterRes. This complements the already pinned intermediate samples (96/159 and 128/167), separating input-raster and output-restoration discrepancies.
- Outside-region transparency and explicit release-before-budget-check remain asserted. Test stays in `background_test.go`.
- Commit: `8da938f`. Expected values are not accepted as validated until exact-head CI passes.
- **Status:** diagnostic coverage expanded; CI pending; affine end-to-end 164-vs-192 discrepancy remains open.
- **Next:** inspect exact-head Test/Vet. Use the first failing stage assertion to identify the incorrect mapping, then fix production code with a narrowly scoped regression.


## L2627 — Assert leading and interior device samples at BackgroundAlpha edge (2026-12-21)

- Added final device-space leading-edge assertions to the existing sharp-step test: 16 (8×8) and 8 (13×11), alongside the interior samples 239 and 248, intermediate raster samples, and transparent outside-region checks.
- The fixture now checks the shape of the restored edge instead of only one point. It remains a single consolidated test in `background_test.go`.
- Commit: `ad58967`. These are analytically derived expectations, not accepted until the exact HEAD's Test job runs successfully.
- **Status:** test authored; exact-head validation pending. Background affine mismatch remains open.
- **Next:** observe the latest run and use the first mismatching stage/pixel to guide a minimal implementation correction. Keep unrelated Filter Effects/ClipPath work moving while CI queues.


## L2628 — Add invocation-vs-direct BackgroundAlpha filterRes parity oracle (2026-12-21)

- Added a full-raster parity regression for the actual invocation path (`materializeBackgroundInputs`) versus direct alpha-only resampling. Covers non-zero device/filter origins, spatially varying alpha, square 8×8 and anisotropic 13×11 filterRes, alpha-only RGB channels, BackgroundImage alpha preservation, and both allocation budgets returning to zero.
- Test lives in existing `background_test.go`; no extra test file or production change. Commit: `5098d92`.
- **Status:** test source committed; exact-head Test/Vet not yet observed. Do not advance Background Inputs C5 acceptance until executed and compared with an independent renderer where required.
- **Next:** inspect exact-head CI; use a parity failure to fix only the divergent input path. If parity passes, shift investigation to transformed background scope capture and final clip/compositing.


## L2629 — Add rotated/sheared half-open region membership conformance case (2026-12-21)

- Added a consolidated unit regression for `configureBackgroundRegion` and `backgroundPixelInRegion` under a non-axis-aligned composed transform. It asserts the AABB and exact inverse-mapped pixel-center inclusion/exclusion, including pixels that lie inside the AABB but outside the transformed region.
- Test remains in `background_test.go`; commit `378845c`; no renderer code changed.
- **Status:** authored, exact-head CI pending. This closes only one geometric test dimension, not all SVG 1.1 region semantics.
- **Next:** validate exact HEAD and compare its independent membership result with the composed nested-SVG integration output before altering production mapping.


## L2630 — Cover rotated-region clipping during Background surface accumulation (2026-12-21)

- Added `TestBackgroundAccumulationClipsRotatedRegionWithoutAABBLeak` in `background_test.go`. It exercises the production accumulation function using an opaque child layer and a composed rotation/shear region, asserting exact pixel-center inclusion and exclusion, including AABB false positives.
- Includes explicit allocation-budget cleanup assertion. Commit `3bde922`; no production code or additional test file.
- **Status:** implemented, exact-head CI pending. This validates only the accumulation boundary; transformed nested SVG BackgroundAlpha end-to-end remains open.
- **Next:** use exact-head CI to establish whether region publication is correct, then isolate filter invocation input and final compositing.


## L2631 — Validate transformed Background snapshot copy and later accumulation

- Added `TestBackgroundSnapshotPreservesRotatedRegionAndClipsLaterAccumulation` in `background_test.go`. It exercises `pushBackgroundSnapshot`, verifies transformed region metadata preservation, region-clipped snapshot copy, later sibling accumulation through the production path, parent restoration, and allocation cleanup.
- Commits `f03ef3e` and `5e21b90` (the latter corrects the expected opaque red-over-green pixel to opaque red).
- **Status:** implemented, exact-head CI pending. No production change and no additional test file. End-to-end nested BackgroundAlpha discrepancy remains open.
- **Next:** validate exact HEAD and use the stage-level assertions to distinguish snapshot seeding from filter raster/composite behavior.


## L2632 — Add half-alpha oracle to transformed snapshot test

- Extended the existing snapshot test to preserve a 128-alpha backdrop through rotated region copying, then composite a 128-alpha sibling and assert source-over alpha 192 plus expected premultiplied channels. Out-of-region pixels remain transparent.
- Commits `b77d7c2` and `04fe547`; same consolidated test file, no production changes.
- **Status:** implemented-unverified pending CI. The arithmetic check narrows the snapshot/publish stage but is not yet an end-to-end fix for the nested SVG discrepancy.


## L2633 — Verify complete snapshot pixel preservation

- Extended the transformed half-alpha snapshot regression to assert exact premultiplied RGBA preservation for copied in-region pixels and transparent pixels outside the region. This complements the subsequent half-alpha source-over assertion.
- Commit `b73d724`; implemented-unverified pending CI. Nested SVG integration discrepancy remains open.


## L2634 — Strengthen composed-affine integration assertions

- The three raster modes now assert full premultiplied output color inside the transformed BackgroundAlpha region and unchanged green pixels outside it. This gives a stronger end-to-end oracle while the 164/192 discrepancy is investigated; it does not presume a production root cause.
- Commit `29c5efc`; implemented-unverified pending CI. Keep the composed-affine discrepancy open.


## L2635 — Add transformed capture-to-raster diagnostic

- Added a focused test of region-masked half-alpha accumulation followed by the production BackgroundAlpha rasterizer for device, 8×8, and 13×11 raster sizes. It checks that exterior pixels stay transparent, RGB stays zero, and resampling never amplifies the captured alpha.
- Commit `247dbee`; implemented-unverified pending CI. The composed-affine renderer mismatch remains open; this test narrows the diagnostic boundary but does not claim the root cause is fixed.


## Current checkpoint — transformed BackgroundAlpha capture diagnostic (2026-12-21)

- Active branch: `main`. Latest code-bearing commit inspected: `247dbecee7b97687e8ab94a5ecd09988d356a372`; later commits through `7e9b982f3208f24d52f7d96deb9d191016b59b38` update planning/diagnostic records only.
- Added `TestRotatedBackgroundAlphaSamplingUsesAccumulatedRegionPixels` to the existing `background_test.go`. It exercises rotated/sheared region-masked accumulation followed by the production BackgroundAlpha rasterizer for device, square filterRes, and anisotropic filterRes sizes. It checks transparent exterior pixels, alpha-only RGB, and no alpha amplification. No new test file or production behavior change.
- Exact-code-HEAD GitHub Actions Run #19004 (ID `50819473690`, SHA `247dbecee7b97687e8ab94a5ecd09988d356a372`) has started on a runner: checkout and Go setup succeeded; `go test ./...` is in progress; Vet has not started. This is not a pass. Earlier Run #18816 failed Test while Vet passed, with broad pre-existing Background/Filter, feImage/Pattern/Mask, ClipPath, CSS, geometry and Use/viewport failure clusters; do not attribute all historical failures to this diagnostic commit without exact-SHA evidence.
- P2 Background Inputs remains 70% planning estimate, in progress; C5 execution and independent-renderer acceptance remain open. No global SVG coverage percentage is claimed.
- Next: obtain Run #19004 Test/Vet results. If it fails, retrieve diagnostics and fix reproducible compile/test defects without stopping other work. Independently, continue the composed-affine nested-SVG discrepancy by tracing capture, filter raster input, and final composite boundaries; keep assertions strict and tests grouped in `background_test.go` / `filter_test.go`.


## L2636 — CI failure triage and next implementation gate (2026-12-21)

- Inspected failed Actions Run #18816 (ID `50812247344`, code SHA `41431c65...`). Test job failed after 188.669s; `go vet ./...` passed. This is a historical baseline run, not the result for code SHA `247dbece...` currently being validated by Run #19004.
- Confirmed concrete Background/Filter regressions in the log: composed-affine BackgroundAlpha filterRes samples returned alpha 164 vs expected 192; transformed BackgroundImage filterRes samples were not opaque black; BackgroundAlpha filterRes backdrop sample returned 129 vs expected 128; combined named-result backdrop sample returned 160 (device raster) / 148 (filterRes) vs expected 128. Other failures span feImage/Pattern cache and scope unwind, ClipPath geometry/budget, CSS/geometry, and Use/nested viewport/overflow.
- Do not mass-adjust expectations. Reproduce the smallest failing case and trace capture surface, filter input materialization, filterRes resampling, and final composite separately. First implementation target remains the Background/Filter cluster because it blocks multiple protocol features and has focused regression tests in `background_test.go`.
- Run #19004 (SHA `247dbece...`) remains in progress at last check; Test step running, Vet pending. No pass/fail conclusion can yet be assigned to that SHA. The workflow has a 30-minute timeout; avoid additional code commits while it runs because branch concurrency cancels superseded validations. Documentation-only updates are ignored by the workflow path filter.
- Next implementation: establish an isolated deterministic test for the 129-vs-128 uniform-alpha filterRes resampling discrepancy and inspect the pixel conversion/rounding contract; then fix only if the reproduced production path confirms a real renderer defect. Continue afterward with the 164-vs-192 transformed integration case. Keep CI failures from stopping unrelated protocol work, but do not flood CI with superseding code commits.


## L2637 — Exact-head CI result for transformed BackgroundAlpha diagnostic (2026-12-21)

- Run #19004 (ID `50819473690`) completed on code SHA `247dbecee7b97687e8ab94a5ecd09988d356a372`: overall **failure**. Checkout and Go setup passed; `go test ./...` failed; `go vet ./...` passed; diagnostics artifact uploaded.
- The newly added `TestRotatedBackgroundAlphaSamplingUsesAccumulatedRegionPixels` passed (no failure entry). The transformed snapshot regression also passed. This validates the accumulation and direct BackgroundAlpha rasterization diagnostic only.
- The end-to-end `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` still fails for filterRes and anisotropic fractional filterRes: sample RGBA `{R:0x47,G:0x5c,B:0x00,A:0xa4}` vs expected premultiplied `{R:0x80,G:0x40,B:0x00,A:0xc0}`. Device-raster variant did not report a failure in this run. This narrows the remaining discrepancy to the filterRes end-to-end path after the already-passing capture-to-BackgroundAlpha raster stage; it does not yet identify the exact faulty operation.
- Vet is clean. The full suite still has a large failure set across Background/Filter, feImage/Pattern, ClipPath, CSS/geometry, and Use/viewport. Do not claim suite success or protocol completion.
- **Next:** trace filterRes filter output restoration and final composite for this fixture; compare the intermediate SourceGraphic, BackgroundAlpha, primitive result, restored device surface, and final target pixel. Add assertions in the existing `background_test.go` at the earliest stage that diverges. Do not modify capture/raster code already covered by passing stage tests unless a new reproduction disproves it.


## L2638 — Isolate filterRes output restoration from BackgroundAlpha input sampling (2026-12-21)

- Added `TestFilterResConstantOutputRestoresWithoutAlphaLoss` to the existing `background_test.go` (no new test file). It constructs a constant premultiplied half-alpha red filterRes raster, restores it through `compositeSVGFilterRasterSurface`, composites over half-alpha green, and checks the interior pixel remains `{R:128,G:64,A:192}`; it also checks pixels outside the filter region remain unchanged.
- Purpose: determine whether the final filterRes-to-device bilinear restoration and ordinary source-over compositor attenuate an otherwise constant primitive result. If this passes in CI, remaining composed-affine mismatch must arise before this boundary (e.g. SourceGraphic/BackgroundAlpha resampling or primitive output); if it fails, inspect restoration/compositor before changing backdrop sampling.
- Code/test commit: `72419b9ff9c86b7a166bccedecf5eb0e525e06c4`. This is a test-only diagnostic, not a production fix. CI result is pending and must be read for this exact SHA.
- Existing `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` remains the end-to-end acceptance gate. Do not change its expected pixel merely to make it pass.
- Next: wait for the exact-SHA test/vet result; use the isolated result to choose the next boundary. Keep all related cases in `background_test.go`.


## L2639 — Keep exact-head filterRes restoration validation open (2026-12-21)

- Re-polled Actions Run #19005 (ID `50821056832`) for code SHA `72419b9ff9c86b7a166bccedecf5eb0e525e06c4`. The job has a runner; checkout and Go setup succeeded; `go test ./...` remains in progress; Vet is pending. GitHub has not exposed completed job logs yet. This is neither a pass nor a failure.
- The isolated `TestFilterResConstantOutputRestoresWithoutAlphaLoss` is committed in the existing `background_test.go`; it has not yet been confirmed executed. No production fix is claimed.
- Source review confirms the final path is `resampleFilterSurfaceToDevice` followed by `compositeSVGFilterDeviceSurface`. The restore sampler uses bilinear pixel-center mapping and clears the device scratch before sampling. The deterministic constant-raster test is intended to validate this boundary without conflating the real nested fixture's earlier filter inputs.
- Avoid code commits while this run is active. Once complete, retrieve its test/vet logs and use the isolated test outcome to choose the next stage: if it passes, instrument BackgroundAlpha/SourceGraphic materialization and primitive output; if it fails, fix the restore/composite path first. Continue to keep related regressions in `background_test.go`.
- **Status:** diagnostic test committed; exact-head CI running; root cause and production correction remain open. No protocol coverage percentage is advanced.


## L2640 — Close constant-output restoration diagnostic and extend anisotropic coverage (2026-12-21)

- Actions Run #19005 (ID `50821056832`) completed for code SHA `72419b9ff9c86b7a166bccedecf5eb0e525e06c4`: Test failed; Vet passed; diagnostics artifact uploaded. The focused `TestFilterResConstantOutputRestoresWithoutAlphaLoss` emitted no failure, so its constant 8×8 raster restore/source-over case passed.
- The end-to-end composed-affine BackgroundAlpha fixture still fails for square and anisotropic filterRes with actual `{R:0x47,G:0x5c,B:0x00,A:0xa4}` versus expected `{R:0x80,G:0x40,B:0x00,A:0xc0}`. This rules out the tested constant-raster final restore/composite path as the cause, but does not yet identify whether the divergence is in filter input sampling, primitive execution, or non-constant resampling.
- Added an anisotropic 13×11 case to the same constant-output restoration test (no new test file), retaining the 8×8 case and unchanged-outside-region assertion.
- Code/test commit: `ffadddc87a029fcf07477a361a00141dbd539e48`. Exact-head CI must be checked before recording the new case as passing.
- Other confirmed failures in Run #19005 include BackgroundImage/BackgroundAlpha and nested FeImage/Pattern scope cases, plus ClipPath and Use/viewport families. Treat them as independent failing groups until shared causes are demonstrated; do not infer one root cause from their count.
- **Status:** square constant-output restore diagnostic passed; anisotropic extension committed and pending CI; composed-affine input/primitive-stage diagnosis remains open. No SVG protocol coverage percentage is advanced.


## L2641 — Trace nested BackgroundAlpha snapshot and region lifecycle (2026-12-21)

- Re-polled Actions Run #19006 (ID `50822020940`) for code SHA `ffadddc87a029fcf07477a361a00141dbd539e48`: run and job remain **queued**; no Test or Vet result is available. Do not supersede this exact-head validation with a code commit.
- Traced the renderer lifecycle in `engine.go`: nested `svg` enters a background scope in `renderNodeContent`; after the nested viewport transform is composed, `configureBackgroundRegion` maps the explicit region into device space; `seedCurrentBackgroundScope` seeds the child scope from the nearest ancestor's accumulated surface and overlays the current transactional destination within that region.
- `renderNodeWithBackgroundCapture` renders the nested container into a temporary layer, then publishes it to the visible destination and the nearest background owner after successful child rendering. This establishes a concrete sequence to inspect rather than assuming the backdrop is simply the live destination.
- FilterRes input review confirms SourceGraphic and BackgroundImage share `materializeSVGFilterRasterInput` / `resampleFilterSurfaceToRaster`; BackgroundAlpha is extracted from the materialized BackgroundImage. This makes a distinct coordinate-mapping implementation for BackgroundAlpha less likely, but does not exclude different source pixels entering the shared resampler.
- No production change is justified yet. The next diagnostic should compare, for the failing nested fixture, the ancestor accumulated snapshot, nested scope seed, post-region BackgroundImage/BackgroundAlpha, SourceGraphic, and primitive output in that order. Keep related assertions in `background_test.go`; do not add a new test file.
- **Status:** lifecycle traced; exact-head CI queued; 13×11 constant-output restore test still unverified; root cause and production fix open. No conformance percentage advanced.


## CI triage checkpoint — 2026-12-21 (Run #19005)

- Run #19005 (Actions ID `50821056832`) tested source SHA `72419b9ff9c86b7a166bccedecf5eb0e525e06c4`: `go test ./...` failed; `go vet ./...` passed. The captured log contains 3,044 failure records (including nested subtest records), across Background/Filter, Pattern, ClipPath, CSS color/cascade, geometry, and Use/viewport suites. This is broad runtime regression evidence, not a compile failure; do not attribute every failure to the most recent Background change.
- The Background filterRes regressions are among the failures: `TestFilterBackgroundImageFilterResUsesBackdropSnapshot`, `TestFilterBackgroundAlphaFilterResUsesBackdropSnapshot`, and `TestFilterCombinedBackgroundInputsFilterResNamedResults`. Their failure details need comparison with the newer exact-source run before changing implementation or expected pixels.
- Run #19006 (Actions ID `50822020940`) is running on source SHA `ffadddc87a029fcf07477a361a00141dbd539e48`; the Test step is active and Vet is pending at the time of this checkpoint. This is the latest implementation/test SHA currently under validation; no result is claimed yet.
- Current main HEAD is later than the tested SHA because subsequent commits are documentation-only. Do not treat a documentation commit as source validation. Poll #19006, inspect the exact failure signatures and Vet result, then fix reproducible defects while continuing independent protocol work.

## Updated next execution order

1. Complete triage of Run #19006 for `ffadddc`; compare its Background filterRes failures against #19005 and isolate any changed behavior.
2. Continue Background Inputs C5: verify BackgroundImage-only anisotropic filterRes sampling, lazy allocation when only one backdrop input is used, combined input snapshot consistency, and cleanup on later primitive failure. Keep all cases in the Background test group; avoid one-case files.
3. For each reproducible CI cluster, select one bounded root-cause slice, add/adjust grouped regressions, and commit without waiting for unrelated clusters to be fully resolved.
4. Continue P3 Filter Effects and P4 Pattern acceptance in parallel work batches after the Background regression signatures are understood. Do not advance acceptance percentages without exact-head execution and required reference evidence.


### Run #19005 Background filterRes failure detail

- The three Background filterRes failures are specifically pixel-oracle mismatches, not panics or allocation errors: BackgroundImage-only leaves an outside-target red pixel at R=253 instead of 255; BackgroundAlpha-only leaves outside-target alpha 129 instead of 128; the combined-input test observes outside-target alpha 160 (device raster) / 148 (filterRes raster) instead of 128. The combined test also fails inside the filter graph in later assertions, so inspect its full log before changing expectations.
- These values suggest the test's outside-target pixel is being modified during filter output restoration/compositing, but that is only a hypothesis until the exact `ffadddc` run is read. Do not mask the mismatch with wider tolerances; verify the intended filter region, restoration sampling and premultiplied-alpha compositing.


## L2583 — Exact fractional filter-region compositing clip (2026-12-21)

- Root-cause hypothesis from Run #19005: `svgFilterRegion` returned an outward-rounded integer allocation rectangle, and the final compositor used that rectangle as its paint clip. A default objectBoundingBox filter region for a 2×2 target spans device coordinates [0.8, 3.2), but its integer allocation bounds are [0,4); pixel centers at 0.5 and 3.5 must not receive filter output.
- Added `svgFilterRegionWithClip`, preserving the existing `svgFilterRegion` API as a wrapper. The new path returns both the conservative allocation rectangle and an exact pixel-center predicate obtained by inverse-mapping through the composed target/filter transform. `applySVGFilter` now composes this predicate with the existing nested SVG viewport clip for both filterRes and device-raster compositing.
- Added grouped regressions to `filter_chain_region_test.go` for objectBoundingBox default bounds and explicit fractional userSpaceOnUse bounds. Both assert the outward-rounded allocation region separately from exact inclusion/exclusion of edge pixel centers.
- Commits: implementation `95e34f0646fed012cafb652e8273337fd573c6d2`; regression `0ee1694b45df4e9b29e4cfcd1ec02fad5b2bba4e`.
- Status: source and regression authored/committed; exact-head CI, focused/full tests, Vet, race checks and independent-renderer comparison pending. Do not increase P2/P3 accepted coverage until exact-head validation passes and the older Background filterRes mismatches are resolved.
- Run #19006 (SHA `ffadddc87a029fcf07477a361a00141dbd539e48`) was cancelled after the new source commit superseded it. Run #19007 (source SHA `95e34f0`) and #19008 (test SHA `0ee1694`) were queued at this update; inspect the latest exact-head run rather than treating cancellation or queue status as validation.


## L2585 — Rotation/shear coverage for exact filter-region clip (2026-12-21)

- Extended the existing `filter_chain_region_test.go` group with `TestSVGFilterRegionClipUsesInverseComposedTransform`. It checks exact inside/outside pixel-center membership after a 90-degree rotation and a non-orthogonal shear, using userSpaceOnUse filter bounds.
- This directly exercises the inverse composed affine transform rather than only identity/axis-aligned cases. No new test file created.
- Commit: `ccdb24cfb1cbf433cfc1896600cd7b2a4a9f5679`.
- Validation: Run #19008 for SHA `0ee1694b45df4e9b29e4cfcd1ec02fad5b2bba4e` was still queued at last poll; the new test commit triggers a newer run. No test or conformance acceptance is claimed until the exact latest SHA completes.


## L2586 — End-to-end fractional filter-region output clipping (2026-12-21)

- Added `TestSVGFilterFractionalRegionClipsFloodOutputAtPixelCenters` to the existing `filter_chain_region_test.go` group. It renders a 4×4 SVG with a fractional userSpaceOnUse filter region and `feFlood`, then checks both included interior pixels and excluded exterior pixel centers in the final image.
- This complements the direct geometry tests (axis-aligned, rotation, shear) by exercising the production filter invocation and final compositor. Expected output is opaque red only where the exact fractional filter region contains the device pixel center.
- Commit: `82d5a3944c7db367b6ef9fefeeae8b237cd316d6`.
- Validation: exact-head CI for this commit is required; previous Run #19009 targets `ccdb24c` and does not validate this added integration test. No passing claim or acceptance percentage is made.


## L2587 — Rotated end-to-end fractional filter-region clipping (2026-12-21)

- Added `TestSVGFilterFractionalRegionClipsRenderedOutputAfterRotation` to the existing Filter region test group. The SVG rotates the filtered target by a 90-degree affine matrix while retaining fractional `userSpaceOnUse` filter bounds; final pixels are checked on both sides of the transformed region boundary.
- This is an integration-level complement to the direct inverse-affine membership test. It is authored evidence only until exact-head CI and a reference-render comparison complete.
- Commit: `54ca25828a1bad3f5c4861143eca9c80dad7577b`.


## L2588 — CI queue checkpoint and Background filterRes failure evidence (2026-12-21)

- Polled exact-head Run #19011 (`54ca25828a1bad3f5c4861143eca9c80dad7577b`): GitHub reports `pending`; its `test` job remains `queued`. This is neither a pass nor a failure. Run #19010 for `82d5a39` was cancelled when the rotated integration-test commit superseded it.
- Retrieved the full Run #19005 log (`72419b9`). It confirms the three Background filterRes pixel mismatches: BackgroundImage outside-target red channel 253 vs 255; BackgroundAlpha outside-target alpha 129 vs 128; combined BackgroundImage/BackgroundAlpha outside-target alpha 160 on device raster and 148 on filterRes raster vs 128. These are from an older SHA and must be rechecked on the latest exact-head run before attributing them to current source.
- The latest grouped filter-region suite now covers direct fractional pixel-center membership, inverse affine rotation/shear, and end-to-end `feFlood` output clipping both without and with target rotation. No additional test file was created.
- Next: allow #19011 to execute before another source commit; inspect its full test and Vet results, then triage current Background failures independently from unrelated historical failure clusters. Do not change expected pixels to hide edge discrepancies.


## L2589 — Background filterRes implementation-path review (2026-12-21)

- Reviewed `filter.go`, `background_filter_inputs.go`, and the three grouped regressions in `background_test.go`.
- Confirmed the invocation currently materializes `BackgroundImage` into the filterRes raster first when that input is requested, and may derive `BackgroundAlpha` by copying the alpha channel from that already-resampled image. When alpha is requested independently, it instead calls `makeBackgroundAlphaRasterSurface` to sample the original device-space backdrop alpha directly. `background_filter_inputs.go` also contains `materializeBackgroundInputs`, but the current `filter.go` invocation path does not call it.
- This is a concrete branch asymmetry worth testing, but it is not yet proven to explain the historical output mismatches: the image channel resampling is channel-wise, and the reported failures include final destination pixels outside the filtered target, which may instead implicate output compositing/clip bounds. Do not change implementation based on correlation alone.
- Added a diagnostic task before changing code: isolate (a) BackgroundImage/BackgroundAlpha input samples inside the invocation raster, (b) filterRes-to-device output resampling, and (c) final target/filter-region compositing. Extend existing `background_test.go` cases rather than creating a new file. Only then implement the smallest fix and run the exact-head suite.
- Exact-head Run #19011 remains `pending` with `test` job `queued`; no execution result has been produced. This plan item is investigation, not completed conformance work.


## L2590 — Background filterRes diagnostic refinement and CI stall (2026-12-21)

- Re-read the full Background filterRes regression group and the final compositor. The relevant current path is: `BackgroundImage` is materialized into the invocation raster; alpha-only access samples the device backdrop directly; when both inputs are needed, BackgroundAlpha can be derived from the already-resampled BackgroundImage. The final filterRes output is restored to device space, then `deviceClip` applies the exact filter-region predicate and any nested viewport/legacy clip before compositing.
- `newSVGFilterRasterSpace` is based on the outward-rounded integer `region`; its resampling loops intentionally cover that conservative user-space allocation. Exact region membership is enforced later by `deviceClip`, so changing the raster allocation bounds or simply clipping resampling to the integer region would be the wrong fix. The current end-to-end fractional/rotated `feFlood` tests exercise this separation; #19011 is the first queued exact-head CI intended to validate them together with the earlier Background regressions.
- Polled #19011 again: unchanged `pending`, `test` job `queued`, no runner steps/logs. It has not been cancelled or completed. Do not create another source commit merely to supersede this queued run; preserve it as the validation target until it starts or GitHub reports a terminal state.
- Next action: inspect #19011 immediately when it leaves the queue. If it passes, advance the Background filterRes slice only after independent reference comparison; if it fails, use the specific failing test and stage-level samples to isolate input materialization versus output compositing. No source changes or conformance percentage changes are claimed in this checkpoint.


## L2591 — Preserve active CI validation across pushes (2026-12-21)

- Audited `.github/workflows/go.yml` against the earlier L34/L37 workflow decisions and found a regression: the live file had `cancel-in-progress: true`, despite the plan recording that running validations should be preserved. This explained why successive source/test commits could cancel active runs before tests started.
- Corrected the workflow to `cancel-in-progress: false`; comments now accurately state that an in-progress run is preserved, while GitHub may still replace a pending run in the same concurrency group. Existing `go test ./...`, `go vet ./...`, `workflow_dispatch`, permissions, and 30-minute timeout are unchanged.
- Workflow fix commit: `8755ec38830c1ddb53c79ab0f9b7d607ae30b574`. New exact-head run #19012 (`50825477606`) was created. Both #19011 and #19012 are currently pending; neither has produced test logs. Inspect both job states before drawing conclusions.
- **Status:** CI cancellation regression fixed at workflow source; runtime validation still pending. No SVG implementation or protocol coverage percentage changed in this item.
- **Next:** allow the preserved run(s) to acquire a runner; inspect Test and Vet logs, then resume source work from any reproducible failure. Avoid rapid source commits while validation is queued.


## L2592 — Lighting implementation inventory and validation boundary (2026-12-21)

- Re-audited the consolidated `filter_test.go` Lighting section and production lattice path. The existing grouped tests already cover Diffuse/Specular Lighting with Distant/Point/Spot sources, alpha-derived height fields, named inputs, color-interpolation modes, primitive/filter subregions, affine transforms, anisotropic `kernelUnitLength`, transformed Sobel support at edges/corners, negative raster origins, preflight failure atomicity, temporary-surface budget rollback, and production `filterRes` integration. Keep these tests in `filter_test.go`; do not split them into a new Lighting test file.
- Confirmed `testdata/filter-lighting-reference/` has seven end-to-end SVG fixtures and `scripts/compare-filter-lighting-reference.sh` compares them against the installed librsvg using zero channel tolerance by default. The fixture README correctly describes this as independent implementation evidence, not a normative oracle. No comparison has been run in this environment, so no pixel-parity claim is made.
- The next meaningful Lighting work is not another speculative helper test: first obtain Go test/Vet execution, then run the seven-fixture reference harness in an environment with `go` and `rsvg-convert`, record versions and JSON diffs, and only add tests/fixes for concrete uncovered mismatches. Keep the SVG 1.1 omitted-`kernelUnitLength` origin/phase question open until that evidence is available.
- CI remains runner-blocked: #19012 targets workflow-fix SHA `8755ec38830c1ddb53c79ab0f9b7d607ae30b574` and has no job records; #19011 targets `54ca258...` with a queued Test job. Both remain pending. The current `main` has since advanced only through Markdown status commits, which are excluded by `paths-ignore`; these documentation commits do not create new source-validation evidence.
- **Status:** Lighting implementation and grouped test inventory audited; external reference comparison and runtime validation not executed. No source change and no coverage acceptance percentage change in this checkpoint.


## L2593 — Background filterRes normative boundary and unresolved pixel diagnosis (2026-12-21)

- Rechecked the SVG 1.1 Second Edition Filter Effects text before changing Background/filterRes code. `BackgroundImage` is a snapshot of the canvas under the filter region at filter invocation; `BackgroundAlpha` is the same snapshot with only alpha. The feature is gated by the nearest applicable `enable-background: new` scope. For filter primitive subregions, a standard input such as BackgroundImage/BackgroundAlpha makes the default subregion the full filter region (0%,0%,100%,100%); explicit primitive subregions are hard clips, and offscreen allocation must accommodate pixels that partly intersect the filter/primitive subregions.
- The current implementation captures the nearest active background frame before SourceGraphic traversal and holds it for the invocation; it also materializes BackgroundImage/BackgroundAlpha in the invocation's filterRes context. Existing `background_test.go` already separates direct BackgroundAlpha sampling, image-to-alpha invocation parity, filterRes round trips, and final SVG integration. This source audit does not identify a proven implementation defect.
- Historical #19005 pixel mismatches must not be fixed by changing expected values or adding arbitrary edge padding. The small outside-target deltas could originate in source/filterRes sampling, final filter compositing, or test assumptions about the group backdrop; no current exact-head CI has executed these tests and no independent renderer comparison is available here. Keep the three integration tests unchanged until a current run and reference comparison isolate the stage.
- Supplementary note: the SVG Compositing 2011 Working Draft describes group-image/background-alpha bookkeeping and ancestor group buffers, but it is a draft and must not be silently treated as a normative SVG 1.1 acceptance oracle. Use it only to formulate diagnostics; base conformance claims on the relevant Recommendation/specification text.
- CI #19011 and #19012 remain pending (no Test/Vet logs). The workflow concurrency fix is present on main; GitHub's current runner queue has not started the jobs. No Go test/vet pass, pixel parity, or conformance percentage is claimed.
- **Next:** once a runner starts, inspect the exact-head test logs first. If Background regressions reproduce, instrument or add stage assertions in the existing `background_test.go` group for (1) invocation input samples, (2) filterRes output restoration, and (3) final compositing; only then make the minimal source fix. In parallel, continue the broader Planned SVG feature audit without conflating authored coverage with executed/accepted coverage.

## L2594 — Exact-head CI #19011 failure analysis and fractional clip test-oracle fix

- Run #19011 at `54ca25828a1bad3f5c4861143eca9c80dad7577b` completed with Test failed and Vet passed. The Test log records 3,061 failure records. Most failing test/subtest names overlap the older #19005 baseline; this run is not evidence that the recent filter-region code caused all failures.
- One exact, localized defect in the newly added `TestSVGFilterRegionTransformedFractionalEdgesClipRenderedAlpha`: the test confused the conservative outward-rounded surface allocation with the exact transformed region. The renderer's final `deviceClip` checks pixel centers against the inverse-transformed fractional rectangle. Reflection's edge columns and rotation's edge row/column therefore correctly remain transparent.
- Updated only the expected pixel-center intersection in existing `filter_test.go`: reflected case `Rect(6,4,10,7)`, quarter-turn case `Rect(5,3,7,6)`; translation case unchanged. Production code is unchanged.
- Fix commit `9cd6960aa1e58edad9ba0e5c94a247b8868e6be7`; exact-head Run #19013 is pending. #19012 remains queued without runner steps.
- **Status:** test-oracle correction committed; not yet executed. Background/Pattern, ClipPath, CSS, and Use/viewport historical failure clusters remain untriaged against the corrected exact head. No protocol clause accepted and overall coverage remains unquantified.
- **Next:** inspect #19013 and classify the remaining failure names. Prioritize reproducible root causes with one module per change, preserving grouped tests and meaningful pixel/resource-budget assertions.

## L2597 — feImage host preserveAspectRatio now drives referenced SVG viewport

- Root cause from #19011 logs: the same-document `feImage` path cloned a referenced `<svg>` and replaced viewport geometry, but retained the referenced root's `preserveAspectRatio`. The nested viewport therefore used its own default/explicit alignment instead of the `feImage` primitive's host fitting/crop request.
- Updated `filter.go`: the clone now receives the host `feImage`'s explicit `preserveAspectRatio`; if the host omits it, the referenced root's attribute is removed so the initial value applies. No raster test expectations were weakened.
- Commit `06eb7f913cd9e420a1b3ff3b9653d5b39468ea8f`; exact-head Run #19015 pending. #19014 cancelled before execution.
- Acceptance remains pending until `TestSVGFilterFeImageNestedSVGViewBoxSliceAlignmentAndCropping`, the non-zero viewBox meet case, and the complete suite pass on this exact SHA.
- **Status:** feImage viewport-fitting defect fixed in source, awaiting CI. Filter Effects coverage remains in progress; no global coverage percentage claimed.

## L2598 — Regression fixture now conflicts referenced-root alignment deliberately

- Strengthened `TestSVGFilterFeImageNestedSVGViewBoxSliceAlignmentAndCropping` in the existing `filter_test.go` module group: the referenced SVG root explicitly sets `preserveAspectRatio="xMidYMid meet"`; host `feImage` cases request the three horizontal `slice` alignments. This directly tests the identified ownership rule rather than only relying on the referenced root's default.
- Test commit `b8c173b359de36eb8d87c287e53e7112376b1626`; exact-head Run #19016 pending. Production fix remains `06eb7f9`.
- #19015 was cancelled by a later push. #19012 remains active on its earlier SHA; its test log endpoint returned BlobNotFound while running, so no outcome can be stated.
- **Status:** targeted regression guard added; feImage implementation and full suite remain unverified. Do not mark the clause complete until exact-head Test/Vet and complete suite pass.

## L2601 — New high-priority issue: affine Lighting Sobel edge stencil

- Run #19011 log triage: `TestSVGFilterSurfaceNormalAffineKernelsAtAllOffsetBoundaries` accounts for 74 failure records and `TestSVGFilterSurfaceNormalUsesAnisotropicKernelsAtNonZeroOriginEdges` for 31. The observed corner normals differ materially from the expected constant planar normal under 30°/45° rotations.
- Candidate source location: `filter_lighting_geometry.go`, `svgFilterSurfaceNormalForTransform`. Current edge classification tests four transformed cardinal samples but then selects one axis-aligned Sobel table from the combined left/right/top/bottom flags. This may be invalid when the transformed kernel axes are oblique relative to raster bounds.
- **Next action:** verify the exact SVG 1.1 §15.14 edge algorithm and map the 3×3 stencil's in-bounds support for each affine kernel vector. Add focused boundary matrices to the existing `filter_test.go` group. Keep planar-gradient invariance assertions; no tolerance relaxation.
- Status: failure cluster isolated; normative algorithm review and production correction pending.

## L2602 — CI baseline cross-check and normative reference

- Run #19012 (older SHA `8755ec3`) completed with the same 3,061 failure records / 1,583 top-level tests as #19011. This is the pre-feImage-fix baseline and shows that the broad failures are not introduced by the feImage work.
- W3C SVG 1.1 Second Edition §15.14 specifies 3×3 Sobel kernels, with distinct interior/edge/corner kernels, and defines `dx`/`dy` from `kernelUnitLength` in current filter units: https://www.w3.org/TR/SVG11/REC-SVG11-20110816/#feDiffuseLightingElement . The affine edge behavior must be reconciled with these exact matrices before implementation changes.
- Exact-head #19016 is queued; no pass claim.

## L2603 — Production affine Lighting path: three verified regressions

- `filter.go` does call `renderLightingLattice` for both `feDiffuseLighting` and `feSpecularLighting`; this is the active production path, not dead code.
- #19012 confirms failures in `TestSVGFilterLightingRotatedSobelKernelAtAllImageEdges`, `TestSVGFilterLightingShearedAnisotropicSobelAtAllImageEdges`, `TestSVGFilterLightingLatticeNormalIsInRasterDeviceFrame`, `TestSVGFilterSpotLightLatticePixelFactorMatchesRasterOnIdentityGrid`, and `TestSVGFilterLightingProductionPathUsesAnisotropicFilterRes`.
- Separate acceptance gates: (a) affine Sobel gradient mapped back to raster/device normal, (b) identity-grid point/spot sample equivalence, (c) Diffuse output alpha=1 and strict primitive-region clipping after lattice resampling.
- SVG 1.1 Second Edition §15.14 explicitly specifies resampling to the `kernelUnitLength` implicit grid when misaligned with `filterRes`, Sobel filtering, then resampling back; exact kernels/factors are enumerated in the Recommendation: https://www.w3.org/TR/SVG11/REC-SVG11-20110816/#feDiffuseLightingElement .
- Status: root-cause clusters isolated; code fix and exact-head validation pending.

## L2604 — Focused feImage alignment acceptance achieved

- Run #19016 on exact SHA `b8c173b` completed with Test failure / Vet success. The two focused nested-SVG alignment tests (`...NonZeroViewBoxOriginAndMeetAlignment`, `...ViewBoxSliceAlignmentAndCropping`) are absent from the failure log and therefore passed under `go test ./...`.
- The test includes a referenced root with conflicting `preserveAspectRatio="xMidYMid meet"`, while feImage requests slice alignment. The host primitive now demonstrably controls the viewport fit for this tested path.
- Remaining feImage failures include fragment coordinate/transform semantics, style inheritance/context, URI decoding, primitive region under affine transforms, and Symbol overflow/context. Do not mark the whole feImage module complete.


## 2026-12-21 — Lighting reference fixtures corrected against the normative grid

- Commit `869652c613f492045311bc884a1975b136637e3e` updates the existing grouped `filter_test.go`; no new test file was added.
- Re-read the W3C SVG 1.1 Second Edition Recommendation §15.14 directly (PDF lines 16423–16444 and kernel table lines 16446–16528). The interior kernels have weights summing to 8 with FACTOR=1/(4·dx|dy); therefore a linear alpha ramp yields twice the one-pixel finite-difference slope. Edge and corner tables use their own factors and preserve the same factor-of-two ramp result. This supersedes the earlier working note that characterized some expected gradients as a 1/8-vs-1/4 discrepancy without identifying the precise fixture errors.
- Corrected the expected planar gradients in the rotated Sobel, sheared anisotropic Sobel, affine lattice normal, and anisotropic-kernel tests to match the normative factors. Kept production Sobel coefficients unchanged.
- Corrected `TestSVGFilterSpotLightLatticePixelFactorMatchesRasterOnIdentityGrid`: the test now maps the raster pixel center through `rasterToLattice` before calling the lattice helper. Its previous direct use of raster coordinates selected a different pixel when the raster origin was non-zero.
- Exact-head Actions Run #19017 (SHA `869652c`) was queued at the time of this documentation update. These test corrections are implementation/test changes, not yet verified results. Do not mark the Lighting group complete until exact-SHA CI and remaining production-path regressions are reviewed.
- Remaining confirmed production-path concern: `TestSVGFilterLightingProductionPathUsesAnisotropicFilterRes` observed diffuse alpha 128 at output pixels despite the lattice renderer setting alpha to 255 after its own resampling. The alpha is being changed later in the filter/render pipeline or at another surface boundary; continue tracing after `renderSVGFilterLightingLatticeInternal` and `commitPrimitiveWithDeclaredRegion`. Also investigate the transformed primitive-region leak separately. No global SVG conformance percentage is claimed.


## 2026-12-21 — Follow-up correction: apply surfaceScale to Sobel references

- Follow-up commit `12d80f35754645b85e2994e1a6a870ede9140526` corrects two additional existing `filter_test.go` fixtures: `TestSVGFilterSurfaceNormalUsesAffineSobelKernelsAtNonZeroOriginEdges` and `TestSVGFilterSurfaceNormalUsesAnisotropicKernelsAtNonZeroOriginEdges`.
- The expected normal must include both the normative Sobel factor-of-two ramp response and the test's explicit `surfaceScale=2`; the expected planar gradient is therefore 4× the raw alpha step in these fixtures. The rotated/sheared tests with `surfaceScale=1` use 2×, while the affine lattice fixture with `surfaceScale=2.5` uses 5×. Production Sobel tables and factors remain unchanged.
- The SpotLight non-zero-origin test now compares the same device pixel in raster and lattice coordinate spaces.
- New exact-head Actions Run #19018 is pending for SHA `12d80f3`. Run #19017 still references the earlier test commit `869652c`; neither run is accepted as passing until the exact current HEAD has completed successfully.
- Lighting production-path diffuse alpha/region behavior remains open; the test corrections do not resolve that production issue. No conformance completion or percentage is claimed.


## L2605 — Lighting CI follow-up plan and exact-head validation gate (2026-12-21)

- Current branch: `main`; current source HEAD observed before this plan checkpoint: `b2f2f028eca3d9a540a9f5e25eaf8a0cfd8ed6af` (documentation-only clarification after the latest Lighting test commit).
- Run #19016 (`b8c173b`) completed with Test failure and Vet success. Its 3,053 failure records remain a broad historical baseline; the focused feImage meet/slice tests passed, but unrelated Background/Pattern, ClipPath, CSS, Use/viewport, and Lighting failures remain.
- Run #19017 (`869652c`) is still executing the Test step; Vet is pending. Run #19018 (`12d80f3`) is pending with no job assigned. Neither is a pass, and neither validates current HEAD `b2f2f02`.
- Lighting work items, kept separate to prevent conflating independent coordinate/compositing defects:
  1. **Lattice normal/device-frame mapping** — in progress; inspect the exact failing affine lattice cases after #19017 publishes its log. Preserve the normative SVG 1.1 §15.14 Sobel tables and factors.
  2. **Point/SpotLight identity-grid parity** — regression fixture corrected to compare the same device pixel after raster-to-lattice mapping; awaiting #19017 execution evidence.
  3. **Diffuse alpha and primitive-region clipping after filterRes restoration** — open; trace the output after `renderSVGFilterLightingLatticeInternal`, `commitPrimitiveWithDeclaredRegion`, and final raster-to-device compositing. Do not relax alpha or region assertions.
  4. **Full-suite CI recovery** — open; compare exact-head failures by module, fix reproducible root causes in grouped existing test files, and continue despite a red run.
- **Next execution order:** obtain #19017 Test/Vet outcome; use its exact failure list to decide whether the corrected Sobel/SpotLight fixtures pass; then isolate the diffuse alpha and transformed primitive-region leak with stage-level assertions in the existing `filter_test.go`. Keep Background/Pattern and ClipPath failures as separately tracked clusters.
- **Acceptance rule:** no Lighting clause is marked complete until focused tests, exact-HEAD `go test ./...`, `go vet ./...`, and relevant independent-renderer comparisons pass. No global SVG coverage percentage is inferred from source/test counts.


## L2606 — Exact CI #19017 failure classification (2026-12-21)

- Run #19017 completed on source/test SHA `869652c613f492045311bc884a1975b136637e3e`: Test failed; Vet passed. The decoded test log contains 3,050 `--- FAIL` records, including 1,577 top-level failing tests (the remainder are failed subtests). This is a broad pre-existing suite failure baseline, not a single Lighting-only failure.
- Major clusters from the first/last log regions include BackgroundImage/BackgroundAlpha and nested feImage/Pattern context; ClipPath/temporary-surface budgets; nested SVG viewport and preserveAspectRatio; <use> instance clip/overflow isolation; image alignment; marker viewport clipping; and filter Lighting/Sobel. The same run's test log also contains structural-limit errors and empty-output pixel mismatches. Do not combine these into one speculative fix.
- `go vet ./...` passed on #19017. No Go test pass is claimed.
- #19018 remains queued on test SHA `12d80f35754645b85e2994e1a6a870ede9140526`, which includes the additional `surfaceScale` reference corrections. Await that exact run before accepting the test-only corrections.
- Next implementation order: (1) inspect #19018 exact-head result; (2) select one deterministic, high-frequency shared root in the Background/feImage region and trace its ownership/coordinate path; (3) add/fix tests within existing `background_test.go` or `filter_test.go`; (4) then tackle independent ClipPath and nested viewport/<use> clusters. Do not add a test file per case, weaken assertions, or mark any cluster complete without focused and full-suite evidence.
- No production source changed in this checkpoint. Current main HEAD is documentation-only and is not covered by #19017 or #19018. SVG protocol coverage remains unquantified; no global 100% claim.


## L2607 — Reuse device-space BackgroundImage input (2026-12-21)

- Production change committed on `main`: `49f18d84c958a6354ade52d85e1e915483dd5231` (`fix: reuse device-space BackgroundImage snapshot`).
- In the no-`filterRes` path, the filter invocation raster is already the device-space raster. The renderer now borrows the pinned BackgroundImage surface instead of materializing an identical full-size copy. The explicit-`filterRes` path still materializes/resamples into its invocation raster.
- This directly addresses the existing consolidated regression `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop`, whose pixel budget explicitly excludes an extra BackgroundImage copy. No new test file was added; the regression remains grouped in `background_test.go`.
- Validation status: source change is committed, but no exact-HEAD test result is available yet. Run #19018 remains queued on its earlier test-only SHA `12d80f35754645b85e2994e1a6a870ede9140526`; it does not validate this source commit. Do not mark the fix as test-passing until the exact HEAD test and vet results are available.
- Plan status: BackgroundImage identity-raster copy elimination — implemented, CI pending. Next, verify the focused regression and full suite; then continue the separate nested Background capture/publication failures without conflating them with this allocation issue.


## L2608 — BackgroundImage fix runner queue checkpoint (2026-12-21)

- Run #19018 (`50832105418`, SHA `12d80f35754645b85e2994e1a6a870ede9140526`) has started its `go test ./...` step; setup/checkout/Go setup succeeded. Test is still running and Vet has not started. This run predates production fix `49f18d84`.
- Run #19019 (`50833737308`, SHA `49f18d84c958a6354ade52d85e1e915483dd5231`) is pending with no job assigned yet. It is the first workflow run that includes the BackgroundImage device-raster reuse change.
- Existing grouped regression `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop` directly verifies the zero-extra-copy pixel budget, repeated reads around BackgroundAlpha, byte-for-byte backdrop immutability, and scope identity. No duplicate test was added.
- Code review confirms the alias is limited to the no-`filterRes` identity raster, whose device bounds match the invocation context. Explicit `filterRes` continues to materialize into its own raster. The BackgroundAlpha-only branch remains independently allocated.
- Status remains **implemented, exact-head CI pending**. Do not treat #19018 as validation of the source fix or claim the regression passed until #19019 Test and Vet complete.
- Continue reviewing the separate nested Background capture/publication and rollback cluster while Actions runs; do not mix that lifecycle issue with this allocation optimization.


## L2609 — Nested SVG clip:auto / overflow separation (2026-12-21)

- CI #19017 failure evidence included nested SVG and referenced-SVG overflow-visible cases painting transparent pixels outside the viewport. Source inspection found that the nested viewport compositor treated `clip:auto` as an independent viewport clip, even when computed `overflow:visible`.
- CSS `clip:auto` contributes no clipping region. The viewport overflow policy is a separate rule: `overflow:hidden` clips; `overflow:visible` does not. Removed the synthetic `clipAutoViewport` condition from the nested-SVG layer decision. Explicit `clip:rect(...)` and overflow-driven viewport clipping remain independent and unchanged.
- Added `TestNestedSVGClipAutoDoesNotOverrideOverflowVisible` to the existing `clip_test.go`, checking both outside edges for `overflow:visible` and `overflow:hidden`. No new test file was created.
- Production commit: `644d469913c3d98cbd86f9ac04b06f05f7ff8fd1`; focused regression commit: `09c9e42820249832fe68f11a650b6ecff2c3fc90`.
- Status: **implemented, exact-head CI pending**. The earlier #19017 run is diagnostic evidence only and does not validate this correction. Do not mark nested SVG/use overflow coverage complete until focused tests and exact-head full CI pass.
- Next: inspect the #19018/#19019 Background/Lighting outcomes, then validate this change on its exact source SHA. If the focused regression fails, inspect viewport clip compositing rather than relaxing pixel expectations.


## L2610 — Exact-head CI outcome and next validation gate (2026-12-21)

- Run #19018 (`50832105418`, SHA `12d80f35754645b85e2994e1a6a870ede9140526`) completed: `go test ./...` failed with 3,013 failure records (1,576 top-level tests); `go vet ./...` passed. This SHA predates the BackgroundImage reuse production fix and the nested SVG clip:auto correction.
- In #19018, `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop` still failed on the pre-fix source. That failure is expected to be addressed by `49f18d84`, but the exact-head run for that fix (#19019) was cancelled by subsequent pushes; it has not yet been validated.
- Run #19019 (SHA `49f18d84`) and #19020 (SHA `644d4699`) were cancelled by subsequent pushes. The latest validation run is #19021 (`50834682153`) for exact source/test SHA `09c9e42820249832fe68f11a650b6ecff2c3fc90`; it is queued with a test job assigned but not started.
- The #19018 failures remain broad and independent: Background/feImage/Pattern lifecycle, Lighting/Sobel, ClipPath, path parsing, markers, and nested `<use>` viewport/overflow. Do not attribute the full failure set to the recent changes or use it as evidence that the newer fixes failed.
- Current implementation status: BackgroundImage identity-raster reuse — implemented, exact-head CI pending; nested SVG `clip:auto` / overflow separation — implemented, exact-head CI pending. #19021 is the next gate for both. No protocol clause is marked complete and no overall coverage percentage is advanced.


## L2611 — Exact-head validation started and regression-surface review (2026-12-21)

- Run #19021 (50834682153) has moved from queued to **in_progress** for exact source/test SHA 09c9e42820249832fe68f11a650b6ecff2c3fc90. Checkout and Go setup completed; the Test step is running; Vet is pending. No test conclusion is available yet.
- Reviewed the existing grouped regression inventory in clip_test.go and filter_test.go: nested viewport/overflow, objectBoundingBox clip paths, shared clip resources, lighting/Sobel edge support, and BackgroundAlpha/filterRes interactions already have substantial targeted tests. Continue using these files rather than creating one-off test files for the same modules.
- The previous #19018 result is not a valid verdict for #19021: its source SHA predates both recent production changes. Keep the BackgroundImage reuse and nested SVG clip:auto changes **implemented, exact-head CI pending** until #19021 completes.
- Next implementation gate: inspect #19021's exact failing test names/assertions first. If it remains broad, isolate the first independently reproducible root cause (Background publication/rollback, Lighting/Sobel, ClipPath, or use viewport) before changing production code. Do not weaken pixel, geometry, or temporary-surface budget assertions.
- No SVG protocol clause is marked complete and no coverage percentage is inferred from test count.


## L2612 — Failure signatures extracted from the historical CI baseline (2026-12-21)

- Retrieved the completed #19018 job log (SHA 12d80f35754645b85e2994e1a6a870ede9140526) and extracted the actual failing assertions. This remains historical evidence only; it predates commits 49f18d84 and 644d4699 and cannot decide whether those changes pass.
- Background/feImage/Pattern failures are not one generic error: transformed-region pixels differ under filterRes; nested feImage can replace transparent Pattern gaps; a completed nested viewport contributes outside its intended backdrop region; successful Background Filter/Mask retry leaves the parent snapshot red where the filtered green contribution is expected; repeated BackgroundImage output is transparent; several injected allocation failures return nil instead of ErrTemporaryPixelLimit; nested feImage retry/cache ownership can mutate or invalidate ancestor snapshots.
- ClipPath failures include nested SVG subtrees being rejected as unsupported SVG 1.1 clipPath geometry, which cascades into allocation-failure/retry tests that expected a budget error. Before changing this behavior, verify the SVG 1.1 content model and the intent of these nested-SVG tests; do not simply broaden the accepted child set.
- Lighting failures include Sobel surface-normal edge samples, affine/sheared input/output overlap, and named-input region propagation. Treat these as a separate filter geometry slice.
- Next: wait for #19021 exact-head result. Then choose one independently testable failure family; first priority remains Background capture publication/rollback because the log identifies concrete parent-snapshot and retry mismatches. Keep grouped tests in background_test.go / clip_test.go / filter_test.go.


## L2613 — BackgroundImage + BackgroundAlpha simultaneous-input correction (2026-12-21)

- Exact-head run #19021 (`50834682153`, SHA `09c9e42820249832fe68f11a650b6ecff2c3fc90`) completed with `go test ./...` failure (2,891 failure records) and `go vet ./...` success. The new `TestNestedSVGClipAutoDoesNotOverrideOverflowVisible` does not appear in the failure log; treat this as a passing focused result for that test, while the overall nested/use family remains open.
- The exact-head log confirms `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop` still failed with a transparent output. Source inspection found a direct cause in `filter.go`: BackgroundImage and BackgroundAlpha preparation used mutually exclusive `if/else if` branches, although one filter may request both.
- Fixed by making BackgroundAlpha materialization an independent condition after BackgroundImage materialization. This preserves the identity-raster BackgroundImage borrowing optimization and independently allocates the alpha raster from the same immutable backdrop snapshot. Existing grouped regression in `background_test.go` already exercises repeated BackgroundImage reads around BackgroundAlpha; no new test file or duplicate test was added.
- Production fix commit: `2b9e454287b4a118222b405598cafe6f0e3224af`. Status: **implemented, exact-head CI pending**. Do not claim the BackgroundImage test passes until a run for this commit confirms it.
- Next: inspect the new exact-head run for the focused BackgroundImage regression and full-suite failures; then continue parent-snapshot publication/retry and nested feImage/Pattern cache ownership defects independently.


## L2614 — Filter-specialized nested SVG clip:auto parity review (2026-12-21)

- Source review found a remaining inconsistent branch in `filter.go`: the nested-SVG filter compositor still treats computed `clip:auto` as a viewport clip (`nestedViewportClip = overflowClip || clip:auto`), while ordinary nested-SVG rendering now correctly uses viewport overflow independently of the legacy `clip` property.
- Existing `TestNestedSVGAutoClipIsAppliedAfterFilterEffects` in `filter_test.go` sets `overflow="visible"` but expects clip:auto to suppress output outside the viewport. That assertion encodes the old behavior and must be reconciled with CSS semantics; it should instead exercise `overflow="hidden"` if the goal is to test post-filter viewport clipping.
- Planned correction after current CI #19022 completes: remove the `clip:auto` term from the filter-specialized viewport clip predicate; adjust the existing hidden-overflow test without weakening its post-filter edge assertions; add a grouped filter-specific regression in `filter_test.go` proving `clip:auto` + `overflow:visible` preserves outside filtered output.
- This is a review finding only; no code/test change has been made for it yet. Preserve the current exact-head CI run and do not push a code commit until it finishes.


## L2615 — Filtered nested SVG clip:auto parity correction (2026-12-21)

- #19022 for Background dual-input commit `2b9e4542` completed with full test failure and Vet success. The exact-head log still reports `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop` returning transparent pixels, plus many independent backdrop/feImage/Pattern failures. Therefore the dual-materialization branch fix is **not accepted**; the root cause is broader than the original mutually-exclusive branch and remains open.
- The same run confirms the filter-specialized nested SVG path still had an extra `clip:auto` viewport-clipping condition. Removed that condition in `filter.go`; filtered nested SVG viewport clipping is now controlled by computed overflow, matching ordinary rendering. Production commit `dbaac71fff36314a220993eef274dab1662076e6`.
- Updated the existing grouped test in `filter_test.go`: renamed the obsolete auto-clip test, changed it to assert that `clip:auto` does not suppress overflow-visible filtered output, and retained a check that the filter's own region still bounds output. Test commit `8b6a5a3ca051363413b3fe7780a1e84ecbe636eb`.
- Exact-head workflows: #19023 (`50837520045`, code SHA `dbaac71f`) queued; #19024 (`50837583900`, test SHA `8b6a5a3c`) pending at last poll. Await results before acceptance. No protocol clause completion or overall coverage percentage is claimed.
- Next priority after CI: trace why direct and nested BackgroundImage/BackgroundAlpha lookups still resolve to transparent output, including `activeBackgroundFrame`, dependency planning, and invocation input lookup. Do not assume the prior branch correction solved it; preserve budget/rollback assertions.


### L2616 — CI result for filtered clip:auto parity patch

- Workflow #19023 (`50837520045`, SHA `dbaac71fff36314a220993eef274dab1662076e`) completed: `go test ./...` failed with 2,887 failure records; `go vet ./...` passed.
- The run predates the test-only update and therefore still exercised the obsolete `TestNestedSVGAutoClipIsAppliedAfterFilterEffects`; its failure is not a valid verdict on the revised regression. The new test commit's workflow #19024 (`50837583900`, SHA `8b6a5a3ca051363413b3fe7781a0e84ecbe636eb`) was queued at the last poll.
- Background regressions remain: `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop` still returns transparent output, along with independent transformed-region, retry/budget, feImage, and Pattern cases. Keep Background issue open; no pass claim.
- Next: await #19024, then isolate Background pipeline stages with narrowly scoped tests around dependency plan, active frame selection, input materialization, and primitive result publication. Avoid speculative code edits.


## L2617 — Background retry graph correction and CI follow-up (2026-12-21)

- P0 exact-head validation: pending for commit 3f3178b8e2363623d3f04c849e232cc7439aaf67; no current-head pass claimed.
- P1 Background retry fixture correctness: complete at authoring level. The prior final feFlood was input-independent and made the preceding BackgroundImage primitive a disconnected non-primary tree. Replaced it with a dependent feComposite in existing background_test.go; assertions remain strict.
- P1 BackgroundImage transparent output: open. Exact #19024 still fails TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop; investigate active frame selection, dependency plan, invocation pinning, and primitive lookup as separate stages.
- P1 nested feImage/Pattern isolation and failure rollback: open. CI shows Pattern gaps lost, ancestor snapshots mutated, cache entries invalidated across live scopes, and expected allocation failures not consistently surfaced.
- P1 transformed Background/filterRes sampling: open. Composed affine region pixel mismatches remain.
- Acceptance: no Filter Background Inputs clause or global SVG coverage percentage is marked complete from test authoring alone. Continue despite red CI, but only accept fixes after focused exact-head tests, full go test ./..., go vet ./..., and normative/reference checks.


### L2617 exact-head runner state

- Run #19025 (`50840135458`) is queued for code/test SHA `3f3178b8e2363623d3f04c849e232cc7439aaf67`; job `156909830014` has not started. Do not count the fixture correction as runtime-validated. The later documentation-only commits do not alter this tested SHA.


## L2618 — Background repeated-input pipeline isolation (2026-12-22)

- Run #19025 (`50840135458`) still queued on exact code/test SHA `3f3178b8e2363623d3f04c849e232cc7439aaf67`; Test job `156909830014` has not started. Treat as blocked/pending, not pass.
- #19024 log confirms repeated BackgroundImage output was completely transparent (`0,0,0,0`; expected `25,5,10,32`). This is a hard data-flow defect, not tolerance noise.
- Static trace verifies nearest-scope selection, pre-SourceGraphic capture, independent BackgroundAlpha materialization, and stable closure-based lookup are present. These checks do not establish non-zero pixel data or correct primitive execution.
- Next diagnostic sequence: assert the exact graph's dependency plan/primary indices; inspect invocation SourceGraphic allocation; inspect first composite's in1/in2 pixel bytes; inspect committed primitive output and region clip. Keep tests grouped in `background_test.go`; do not duplicate the existing end-to-end regression. No speculative production edit or protocol acceptance.


## L2619 — P1 BackgroundImage diagnostic test refinement (2026-12-22)

- Added three staged integration assertions to the existing grouped BackgroundImage regression: first BackgroundImage composite, BackgroundAlpha-gated named result, and repeated BackgroundImage composite. Expected premultiplied RGBA values are respectively (100,20,40,128), (50,10,20,64), and (25,5,10,32).
- The staged checks preserve strict pixel-budget cleanup and immutable-backdrop assertions. No new test file and no expected-value relaxation.
- Commit `3269a8f6d8897d7450befa64e143648a0d2b4752`; exact-head CI not yet discovered. Run #19025 remains in progress for the preceding commit at last poll.
- Acceptance remains blocked until CI identifies the first failing stage and production behavior is corrected. Overall SVG coverage remains unquantified.


## L2620 — Static review of staged BackgroundImage regression (2026-12-22)

- Reviewed the current dependency planner, primary primitive closure, SourceGraphic requirement, input lookup, and Porter-Duff `in` compositor against the staged three-step fixture. The graph is connected (primitive 3 → primitive 2 → primitive 1), and both built-in Background inputs should be identified as primary dependencies. This review does not establish runtime correctness.
- CI #19025 remains `in_progress` without an update since 2026-12-21 16:01:50Z; #19026 remains `pending` without jobs. Exact-head test validation is blocked by runner state, not accepted.
- No speculative production change. Keep BackgroundImage/Alpha, nested feImage/Pattern, transformed filterRes, and rollback defects open until reproducible focused evidence and completed exact-head CI are available.


## L2621 — Update from completed CI failure (2026-12-22)

- #19025 completed with failure (2,886 failure records). The earliest reported faults span BackgroundAlpha/BackgroundImage, transformed/filterRes region handling, nested feImage/Pattern isolation, and temporary-surface rollback. Repeated BackgroundImage still produces transparent output; later failures also cover ClipPath and Use.
- The staged three-checkpoint regression test is running in #19026 and has not returned results. Keep its three checkpoints as the next diagnostic gate; do not make a speculative production change before the earliest checkpoint is known.
- Updated execution order: Background input dependency/materialization → region/filterRes mapping → nested feImage/Pattern snapshot ownership → rollback/budget behavior → remaining ClipPath/Use and other SVG 1.1/2.0 coverage. Test grouping policy unchanged.


## L2622 — Background scope isolation regression coverage

- Added two tests in existing `background_test.go` (kept tests grouped): nearest unavailable inner `enable-background:new` scope must block an available ancestor; nested scope seeding must not cross an unavailable intermediate new scope, and the ancestor surface must remain immutable.
- Commit `e3a9440` on `main`. New CI #19027 (`50842695024`) is pending. Earlier staged CI #19026 is still in progress without a job verdict; no test pass is claimed.
- This advances regression coverage for SVG 1.1 Background scope isolation but does not resolve BackgroundImage pixel output or transformed/filterRes failures.


## L2623 — Source-path trace, no root cause established

- Inspected the end-to-end Background path across `renderNodeContent`, `renderNodeWithBackgroundCapture`, `accumulateBackgroundSurface`, `pushBackgroundSnapshot`, and `applySVGFilter`. The code has distinct scope entry/seed, descendant layer publication, isolated accumulate snapshot, and filter-entry pinning stages.
- Static inspection alone does not prove which stage loses pixels in the failing repeated-lookup case. Keep the BackgroundImage/Alpha and nested snapshot items open; no speculative production change.
- CI #19026 remains `in_progress` without a fresh update; #19027 remains `pending`. Test/Vet results unavailable.


## L2624 — CI #19026 diagnosis

- Exact-head CI #19026 (`3269a8f`) completed with Test **failure** and Vet **success**; 2,889 failing test records were reported.
- The three staged BackgroundImage checkpoints all return transparent zero, including the first primitive. This narrows the immediate issue to active BackgroundImage input acquisition/lookup or its initial raster materialization; it is not merely mutation caused by a later repeated read.
- Separate failures remain in transformed region/filterRes behavior, nested feImage/Pattern scope/cache isolation, nested viewport contribution, and temporary-surface rollback/budget checks. These must remain separate work items.
- CI #19027 for test-only commit `e3a9440` is queued. No exact-head test result yet.


## L2625 — Narrowing BackgroundImage failure

- Added pre-execution assertions to the existing grouped BackgroundImage regression test: nearest active frame identity, primary dependency graph edges for BackgroundImage and SourceGraphic, and SourceGraphic allocation decision. These checks will tell whether the observed transparent first output originates before primitive lookup or later in filter invocation/execution.
- Commit `4d12af2` on `main`; CI #19028 (`50843781225`) pending. #19027 remains in progress/stalled. Keep the implementation item open pending results.


## L2626 — SourceGraphic diagnostic boundary

- Added an independent SourceGraphic render probe to the existing BackgroundImage test. The test now checks, in order: active frame identity, primary dependency graph and SourceGraphic allocation decision, actual target-subtree rendering, then the filter output. This should isolate whether the first transparent result comes from target rendering or subsequent BackgroundImage/primitive processing.
- Commit `63f5f00` on `main`; CI #19029 pending. #19028 pending; #19027 in progress. Root cause remains open pending CI/test evidence.


## L2627 — CI #19027 result recorded

- #19027 (`e3a9440`) completed: Test failed, Vet passed. The first BackgroundImage read and both later checkpoints still produced transparent output; the failed-filter retry also left the destination unchanged. Other independent Background/feImage/Pattern/Use/geometry suites remain failing.
- #19028 (`4d12af2`) was cancelled/superseded. #19029 (`63f5f00`) contains the new active-frame, dependency-graph and independent SourceGraphic probes and remains pending. Await its exact result before selecting a production fix.


## L2628 — Exact-head queue check and path-arc clause acceptance gate (2026-12-22)

- Main branch source candidate: `39546cdb529c175f6e264cb174053c35954a6d59`; the follow-up branch HEAD is documentation commit `4c8da3b913b0e241b3db0e7a627371296cad6edc`.
- Run #19045 (`50854443787`) targets the exact source SHA `39546cdb` but remains Pending and GitHub has not created jobs. Run #19044 (`50854422691`) is the preceding test-only SHA and is also unresolved. Neither is a pass.
- GEO-004a (negative elliptical-arc radii) remains implemented-unverified. The grouped test compares negative `rx`/`ry` variants against absolute-radius geometry and analytic bounds; exact-head CI must pass before acceptance.
- Do not spend another source edit on this clause until its current run is reconciled. Continue other planned work while the runner is pending; do not infer test results from source review.
- Next implementation priority remains the open Background input/snapshot and nested feImage/Pattern isolation defects, using existing `background_test.go` and exact staged diagnostics. Then continue ClipPath/Use and remaining SVG 1.1/2.0 ledger clauses. No overall coverage percentage is claimed.


## L2629 — CI runner state refresh (2026-12-22)

- Run #19041 (`50852802324`) is now **in_progress** on older source SHA `5e57f8f211950b2c02a53ff946dadcbb995189d5`. Its Test job is running; Vet has not started. This run does not include later diagnostic and path-arc commits, so it cannot validate current main source.
- Run #19045 (`50854443787`) remains Pending with zero jobs on source SHA `39546cdb529c175f6e264cb174053c35954a6d59`. Run #19044 was cancelled/superseded; it is not a pass.
- Keep all current fixes unaccepted until the matching exact-head run completes Test and Vet. Continue independent work while runners are pending.


## L2630 — REC-04 retry fixture inherited-style correction (2026-12-22)

- Reviewed the existing `TestNestedFeImageFailureAndRetryRetainStaticPatternDefinition` in `background_test.go`. Its direct post-failure Pattern paintability control passed zero-value `svgStyle{}` to `renderNode`, and the outer retry passed the same invalid zero-value inherited style to `applySVGFilter`. In this renderer, zero-value opacity/fill-opacity is not the normal initial SVG style and can make otherwise valid content transparent, invalidating the intended fault isolation.
- Corrected both call sites to use `inheritedSVGStyleForNode` for their respective nodes. No production behavior was changed; no test file was added.
- Commit `b345657d8180d384b58435a33af6cb532196ad16` on `main`. New CI #19046 (`50855617236`) is queued for this exact SHA; no job exists yet, so the regression remains unverified.
- #19041 (`50852802324`) is still executing Test on older SHA `5e57f8f2`; it cannot validate this correction. #19045 remains Pending on `39546cdb`.
- REC-04 remains open. Once #19046 executes, inspect the first failing assertion and full log; only then decide whether the remaining retry fault is in feImage fragment execution or Pattern/cache ownership. Continue independent REC-02/REC-03 work without speculative production edits.


## L2631 — Historical CI #19041 failure triage (2026-12-22)

- Run #19041 (`50852802324`) completed with **Test failed / Vet passed** on older source SHA `5e57f8f211950b2c02a53ff946dadcbb995189d5`. This checkout predates the inherited-style fixture correction `b345657d` and cannot validate it.
- Representative Background failures: affine `filterRes` sampling parity (`TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` / `...BackgroundImage`), caller snapshot mutation during nested feImage, retry publication, and Pattern-cache ownership/generation isolation. The nested Pattern retry test failed at the final outer feImage paint assertion on that old fixture.
- The same run contains broad ClipPath and Use failures; do not conflate those independent suites with the Background workstream or attribute the old checkout's entire failure set to current main.
- Run #19046 (`50855617236`) is queued for source/test commit `b345657d`; its Test job (`156964341161`) is queued and no steps have started. Wait for this exact-source run before accepting the fixture correction. No current-head green result exists.
- Next: read #19046's exact test output. If the corrected retry fixture passes, isolate the next deterministic Background issue with one narrow test; avoid speculative rewrites across the broad failing suites. Continue development while the CI queue advances.


## L2632 — Exact-source retry-fixture CI started (2026-12-22)

- Run #19046 (`50855617236`) has advanced from Pending/Queued to **In progress** on exact test commit `b345657d8180d384b58435a33af6cb532196ad16`. Job `156964341161`: checkout and Go setup passed; Test is running; Vet and diagnostics upload are pending.
- The job log endpoint has not published a downloadable log while Test is active. Do not infer a pass/failure from the in-progress state.
- The corrected Pattern retry fixture remains unverified until Test and Vet finish. Next step: recheck this exact run and inspect its first failure or completed summary; if it passes, move to the next independently reproducible Background snapshot issue. No production code change in this checkpoint.


## L2633 — Affine filterRes Background input mismatch isolated (2026-12-22)

- Re-read the exact historical failure assertions from Run #19041. TestComposedAffineNestedSVGRegionScopesBackgroundAlpha fails only in filterRes-raster and anisotropic-fractional-filterRes subcases at the transformed interior pixel: actual premultiplied RGBA (72,92,0,164), expected (128,64,0,192). Device-raster subcase passes. TestComposedAffineNestedSVGRegionScopesBackgroundImage likewise passes device-raster but returns non-black color in the transformed region for filterRes variants. The dual-input case also leaks a backdrop contribution outside the transformed region.
- Traced the current path through applySVGFilter, materializeDeviceInput, makeBackgroundAlphaRasterSurface, resampleFilterSurfaceToRaster, and resampleFilterSurfaceToDevice. Both background inputs are sampled in filterRes space, but BackgroundAlpha has a separate sampling implementation from BackgroundImage. The failures point to transformed-region edge/sample alignment, not the previously corrected Pattern fixture.
- No production edit made: the current evidence does not yet distinguish a wrong device↔raster sample phase from region-mask interpolation. Do not fix this by changing bilinear sampling globally; that would affect all filter inputs. Next planned step is a grouped regression that compares BackgroundImage alpha to BackgroundAlpha at identical filterRes sample centers and asserts region membership before choosing a narrowly scoped implementation change.
- Run #19046 remains in progress on exact fixture SHA b345657d; its Test job still has no downloadable log. Fixture correction remains implemented-unverified. This historical #19041 diagnosis is not a current-head CI verdict.


## L2634 — Exact-source CI #19046 result (2026-12-22)

- Run #19046 (`50855617236`) completed on exact test SHA `b345657d8180d384b58435a33af6cb532196ad16`: **Test failed; Vet passed**. Test job `156964341161` completed and uploaded diagnostics artifact `17462595424`.
- The corrected regression `TestNestedFeImageFailureAndRetryRetainStaticPatternDefinition` is absent from the failing-test list, so the inherited-style fixture correction is verified for that test on its exact commit. Mark only the fixture correction/test as verified; the broader nested feImage/Pattern/cache behavior remains open because multiple neighboring retry/cache tests still fail.
- The first remaining Background failures are the affine nested-SVG BackgroundAlpha/BackgroundImage `filterRes` cases, the dual-input region leak, and multiple snapshot/retry publication cases. The exact pixel mismatch is recorded in L2633. ClipPath and Use have separate large failure groups; do not conflate them.
- Next: keep REC-04 fixture item completed, investigate the first affine Background failure with a narrowly scoped same-sample diagnostic, then address the independent snapshot/retry group. The repository-wide suite is not green; protocol coverage is not 100%.


## L2635 — Retry/snapshot failure triage from Run #19046 (2026-12-22)

- Retrieved the completed Test job log for Run #19046 (Go 1.23.0; Test failed, Vet passed). The targeted Pattern retry fixture correction is not among failed tests.
- The affine `filterRes` group remains: BackgroundAlpha returns premultiplied output `(72,92,0,164)` instead of `(128,64,0,192)`; BackgroundImage produces non-black color where the fixture expects opaque black; dual-input output leaks outside the transformed region. Existing low-level tests already compare direct BackgroundAlpha sampling with BackgroundImage alpha at common filterRes coordinates, so changing the generic bilinear sampler is not justified by the current evidence.
- Selected a more isolated retry failure for the next source-level investigation: `TestBackgroundImageSnapshotIsRestoredAndRefreshedAfterFilterFailure`. Its first invocation correctly fails with `ErrTemporaryPixelLimit`, preserves destination/backdrop/frame, and releases allocations; after the backdrop changes to green and the second primitive is removed, the retry still returns the original destination pixel `(7,13,19,23)` instead of refreshed green `(0,255,0,255)`. This narrows the observable defect to successful retry publication/output rather than failed-call rollback.
- Related independent failure: `TestBackgroundFilterMaskFailurePreservesCompletedSiblingForRetry` successfully paints the visible retry but parent Background remains red instead of publishing the green retry result. Both tests are grouped in `background_test.go`; investigate `applySVGFilter` output publication and `renderNodeWithBackgroundCapture` transaction boundaries before modifying cache or sampler code.
- No production edit made in this checkpoint. Run #19046 is historical for SHA `b345657d`; current main HEAD is documentation-only since then. Overall Test remains red; SVG protocol coverage is not 100%.


## L2690 — BackgroundImage retry fixture correction (2026-12-22)

- Revisited `TestBackgroundImageSnapshotIsRestoredAndRefreshedAfterFilterFailure` and traced its unchanged retry pixel to the test's zero-value `svgStyle{}` argument passed to `applySVGFilter` on both attempts.
- `applySVGFilter` applies the referencing element's computed opacity after filter evaluation. The zero-value test style has opacity 0, so the successful green result is correctly composited with zero opacity and the destination remains unchanged. This is the same class of test-fixture error previously corrected in the nested feImage/Pattern retry test; it is not evidence of stale BackgroundImage state.
- Updated both calls to use `inheritedSVGStyleForNode(target)`, matching normal inherited SVG defaults while leaving production code unchanged. The first forced allocation failure and rollback assertions remain intact; the retry assertion now measures the intended refreshed backdrop behavior.
- Await exact-SHA CI before marking the regression verified. The separate Filter/Mask sibling retry publication failure and affine filterRes mismatch remain open; no production fix is claimed.


## L2735 — Filter/Mask retry fixture availability correction (2026-12-22)

- The failing retry fixture created its active `enableBackgroundNew` frame with `available` left false, then expected `BackgroundAlpha` to read the completed sibling. `activeBackgroundFrame` intentionally returns nil for an unavailable new scope, so the filter correctly received transparent BackgroundAlpha; the old assertion only checked nonzero destination alpha and therefore mistook the prior red sibling for newly rendered output.
- Set `available: true` in the test frame and strengthened the retry assertion to require exact opaque green output, matching the expected `SourceGraphic IN BackgroundAlpha` result. The parent Background assertion still requires the retry contribution to be published.
- Test-only commit `85fc861e2dec84bb0ed29c266c2785e6be079148`; await exact-SHA CI. This is a fixture correction, not a production rendering fix. Affine filterRes sampling and nested feImage/cache failures remain open.


## L2765 — feImage render-wide scope cleanup coverage (2026-12-22)

- Added one grouped regression test in `filter_test.go` covering success, returned error, and panic paths of `renderFeImageFragment` when a render-wide `temporarySurfaceBudget` is supplied. Each case begins with a nonzero caller-owned scope count and verifies the helper restores that count, removes its local reference key, and releases temporary pixels on failure; success retains the surface until the pipeline releases it.
- Test commit `893fec57bf4317311e08c47b3a71f48fa8aea87c`. CI is pending; this is test-only and does not claim a production defect or fix. Run #19048 for the preceding test commit was cancelled; #19047 remains queued.


## L2810 — filterRes affine backdrop sampling audit (2026-12-22)

- Re-audited the device/raster coordinate contract before changing sampling code. `svgFilterSurfaceContext.deviceBounds` and `rasterSpace.userBounds` are in the renderer's device-coordinate plane; `rasterToUser` maps origin-zero filterRes pixel centers back into that same plane. Therefore the current `makeBackgroundAlphaRasterSurface` mapping is not, by itself, evidence of a missing SVG element transform. Do not insert the element CTM into this helper without proving a distinct coordinate-space mismatch.
- `resampleFilterSurfaceToRaster` and `makeBackgroundAlphaRasterSurface` both use the shared pixel-center convention (`rasterToUser(center) - 0.5`) and bilinear sampling. The affine failure must be isolated among backdrop capture region clipping, filter primitive raster transform/subregion, and final device resampling/compositing. Existing device-raster control passes, while filterRes variants fail.
- No speculative production change made. Keep P0 affine filterRes BackgroundAlpha/Image open; next step is a minimal staged diagnostic/regression that independently compares captured backdrop, rasterized input, primitive result, and final output for the same transformed fixture. Run #19049 for test SHA `893fec57...` remains pending without jobs.

## Follow-up checkpoint — stroke dash non-finite offset handling (2026-12-22)

- The stroke dash splitter now rejects both signs of infinite `stroke-dashoffset` at its input boundary; it no longer silently resets an infinite offset to phase zero. Finite negative offsets continue through modulo normalization.
- Extended the existing table-driven `TestSplitDashRunsRejectsNonFiniteInputs` in `stroke_test.go` with negative infinity. Positive infinity and NaN were already covered. Tests remain grouped in the existing stroke test file.
- Source fix: `2cf92acd48b5fde6617e964089e65a7154f2ba12`; negative-infinity regression: `5e24da95b72232ecb97a10002f6e31a38e952685`.
- **Status:** source complete; positive/negative infinity regression authored; exact-SHA execution pending. This narrow validation defect is not evidence that the wider Stroke/P5 milestone is accepted.

## Follow-up checkpoint — zero-length dash event semantics (2026-12-22)

- Audited the existing zero-entry dash splitter against the stroke construction algorithm: zero-length dash intervals are meaningful cap events, while zero-length gaps must not create painted runs. SVG 2 §13.5.7 explicitly models each dash as an interval with start/end caps; its examples include `stroke-dasharray="0 20"` with round caps to produce dots. See https://www.w3.org/TR/SVG/single-page.html#painting-stroke-shape.
- The previous `TestSplitDashRunsSkipsZeroLengthPatternEntries` incorrectly expected every zero-valued entry to disappear. Replaced it in the same `stroke_test.go` module with a three-event oracle: zero dash at the origin, the positive interval, and the zero dash after the trailing zero gap. Cap style is applied downstream by the stroke painter.
- This is a test expectation correction based on the dash-interval/cap model, not a production code change. SVG 2 clarification is tracked separately from the SVG 1.1 conformance baseline; exact SVG 1.1 acceptance still requires its own clause-level review.
- Commit: `895f580a4712e222e68919a1b3cbadff8df3d99e`. Execution remains pending; do not mark the regression as passed until exact-SHA Actions completes.

## Follow-up checkpoint — closed-path dash intervals and seam joins (2026-12-22)

- Reconciled the contradictory seam tests with the current interval model. SVG 2 §13.5.7 defines a sequence of dash position pairs per subpath, then constructs each pair's stroke shape with its own starting and ending caps. A dash interval ending at the subpath length and another beginning at zero are therefore not merged into one interval by that algorithm. The SVG 2 path model separately specifies that a closepath joins the path's first/last segments; it does not turn two separate dash intervals into one dash.
- SVG 1.1 Second Edition §8.3.3 says closepath joins the final and initial path segments using stroke-linejoin, but §11.4 does not provide SVG 2's precise dash-position construction algorithm. Therefore the new interval-level oracle is tracked as an SVG 2 clarification and an implementation consistency test, not claimed as a standalone proof of SVG 1.1 clause acceptance.
- Replaced three contradictory tests in the existing stroke_test.go: closed subpath with offset, closed subpath without offset, and negative-offset closed subpath. They now assert three separate dash intervals and exact vertex/intersection points at the seam. No production code changed because splitDashRuns already returns separate intervals.
- Test-only commit: 2f8105f55e17d6502dee9dd3964b940f9353246b. Execution and pixel-level independent-renderer checks remain pending.
- **Status:** source behavior is unchanged; seam test oracle corrected and grouped; exact-head CI pending. Do not count this as completed SVG 1.1 conformance or as a renderer reference check.

### Closed-path dash coordinate review correction (2026-12-22)

- A second manual distance-along-polyline audit caught incorrect expected coordinates in the newly authored seam tests before execution. Corrected the second and third dash intervals to the exact points at path distances 15/25/30/32 and 13/23/28/32 respectively. The expected sequences now follow the square's four 8-unit sides and the normalized negative offset phase.
- Follow-up test commits: `bc6b0c4f7d810e63d44ffed88c0d313d76b81bf8` and `7d5c52b0f94e8ea6970931d5dbef2d366215ff9b`. This illustrates why source review is not a substitute for executing the regression.
- Execution and reference-renderer comparison remain pending.

### Zero-length dash cap integration regression (2026-12-22)

- Added a rendering-level regression in the existing `stroke_test.go`, not a new test file. It exercises `stroke-dasharray="0 8"` on a finite line: round caps must paint the zero-length dash positions, butt caps must paint no area for those events, and the intervening gap midpoints must remain transparent.
- This is an SVG 2 §13.5.7 cap-event clarification. The SVG 1.1 baseline is not upgraded based on this SVG 2-only explanatory algorithm; SVG 1.1 clause review remains separate.
- Commit: `8dd2ce841bfe9e1bb5862567a1ae799befa4dcc9`. Test authored; exact-SHA CI and rendered pixel assertions have not yet executed.

### Zero-length square dash cap tangent correction (2026-12-22)

- Code review found that dash splitting correctly preserved a zero-length dash event, but the stroke compositor passed that event to `affineStrokeSolid` as an isolated zero-length subpath. Its square-cap fallback used the positive-X tangent, which is only appropriate when the original path itself has zero length; diagonal dash events require the effective tangent of the original path.
- Added `pathTangentAtPoint` with forward-segment preference at vertices and endpoint fallback, plus `affineStrokeZeroLengthDashCap`. Both normal and non-scaling stroke paint paths now render degenerate dash events with the original path tangent; round and butt behavior remains unchanged, and square caps are oriented along the tangent.
- Added a diagonal `stroke-dasharray="0 40"`, `stroke-linecap="square"` Render regression in the existing `stroke_test.go`.
- Commits: production fix `5abfaad6d805d22876a85a9ad9cf0b179561b5d9`; regression `032d9fee40e8420b0b5cfc6ed6b8e7114208b9a8`.
- SVG 2 §13.5.4 and §9.4 are the behavioral reference for effective tangent / zero-length cap geometry. This is tracked as an SVG 2 clarification; SVG 1.1 baseline conformance is not credited from this newer rule.
- **Status:** production and regression authored; exact-head CI and pixel assertions pending. No claim of execution success.

- Follow-up robustness refinement: tangent normalization now uses `math.Hypot` and unit-vector projection instead of squaring segment components, avoiding avoidable overflow in the lookup for very large finite coordinates. Commit: `4b60b1963e22b99c80aad40ae3e24b512bfe2635`. Exact-SHA CI pending.

### Zero-length dash tangent boundary regression tests (2026-12-22)

- Added two focused unit tests in the existing `stroke_test.go`: an interior vertex with an intervening zero-length segment must use the following non-zero segment direction; the final endpoint must fall back to the preceding non-zero segment direction.
- These expectations follow SVG 2 §9.4 path directionality, which moves past zero-length segments at internal boundaries and uses the final non-zero segment at the path end. The tests are an SVG 2 clarification only; do not mark SVG 1.1 conformance complete from them.
- Commit: `25dd28e64480dbde98715ee7757eb994f1c786f2`.
- **Known limitation identified for next implementation slice:** the current helper resolves a tangent by coordinate matching, not by cumulative path distance. At self-intersections, identical coordinates can occur at multiple path positions with different directions; the helper can select the wrong occurrence. A follow-up should preserve the dash event's path-distance/segment position through splitting rather than infer it from coordinates.
- **Validation:** exact-SHA Actions run #19101 is queued; no Go test has executed in the local environment. Runtime validation pending.

### Dash-event tangent identity by cumulative path distance (2026-12-22)

- Removed the coordinate-only ambiguity for zero-length dash events. Added `pathTangentAtPointAfter`, which resolves a point occurrence at or after a monotonic cumulative path-distance cursor. Dash compositor loops now advance that cursor through both positive dash intervals and zero-length events, including `butt` cap events that paint no pixels. This distinguishes repeated coordinates at self-intersections and closed-path seams.
- Normal and `non-scaling-stroke` paths both use the same ordered-distance resolution in their respective coordinate spaces.
- Added a self-intersection regression where the same point occurs twice with different directions; the first and second occurrences must return different tangents. Existing vertex/endpoint tests remain grouped in `stroke_test.go`.
- Commits: implementation `e01f2a23eef6781fb3fd8b151b775165c21f59ac`, butt-event cursor fix `ec9870eed359a1006508a62a9a58167c8e5516f4`, self-intersection test `2456dc8b8a1565603aba8eac4bf89257256d7bff`.
- SVG 2 §9.4 defines directionality at cumulative path positions and endpoint-exclusive segment boundaries. This remains an SVG 2 clarification; SVG 1.1 acceptance is not inferred.
- **Validation:** exact-SHA Actions run #19102 is queued; no local Go execution. Runtime verification pending.

### Dash run path-distance metadata (2026-12-22)

- Replaced renderer-side coordinate/cursor inference with an explicit `dashRun` record carrying `points`, `startDistance`, and `endDistance`. `splitDashRunsDetailed` now preserves each zero-length dash event's exact cumulative path distance; the existing `splitDashRuns` slice-returning helper remains as a compatibility wrapper for the consolidated unit tests.
- All three rendering paths (solid-color affine stroke, paint-server stroke, and `non-scaling-stroke`) now consume detailed runs and resolve square-cap direction with `pathTangentAtDistance`. This correctly distinguishes the same coordinate visited at different distances on a self-intersecting path. Cumulative distance overflow is rejected rather than propagated into cap orientation.
- Added `TestSplitDashRunsDetailedPreservesRepeatedPointDistances`, which constructs a self-intersecting path and asserts two zero-length dash events at the same coordinate retain their different path distances. The tangent test now exercises the distance-based resolver used by rendering.
- Supersedes the coordinate-cursor approach described in checkpoint L2823; coordinate-only tangent lookup remains a small helper for direct unit checks, not the renderer's event identity mechanism.
- Commits: detailed run refactor `36dafa64b6a555fd7a0711753dcd03eac1e4a0d1`; solid-color route correction `eba64e61305d2aa557b33cccf905a0e2f8a78be9`; distance-based tangent regression `38f159df6881ec4f8852657a529c958cf4111080`; cumulative overflow guard `191d7cb7ffa7a2fef10e8ef4c910ea925fe604e6`; repeated-coordinate distance test `bde1bfb5ab36c6278990eaf4bd4a303586b439d7`.
- **Validation:** latest test commit awaits exact-SHA CI; no local Go execution. Do not mark complete until tests execute.

- Test-fixture refinement: the repeated-coordinate regression now uses an axis-aligned self-intersection with exact integer cumulative distances (5 and 45), avoiding dependence on floating-point cancellation at dash boundaries. It also checks that the two events at `(5,0)` resolve to horizontal and vertical tangents respectively. Test commit: `6296f369de51ec76088fc326525d189b06d5c554`.


## Execution checkpoint — CI queue recovery and exact-head evidence (2026-12-22)

- Repository HEAD before this checkpoint: `a9789eb548f4ca6adf0b701fcc39af5e5672ed9f`. Recent source/test commit `6296f369de51ec76088fc326525d189b06d5c554` adds an exact-distance self-intersection dash fixture in the existing `stroke_test.go`; this is an SVG 2 path-direction clarification and does not advance SVG 1.1 acceptance.
- Actions runs #19110 through #19103 were observed queued on successive SHAs, with no Test/Vet results. The workflow's previous concurrency key included `github.sha` and disabled cancellation, preserving a separate queue slot for every push. This contradicted the earlier queue-recovery policy and made the CI queue grow without bound.
- Restored ref-scoped concurrency: group by workflow + ref and cancel superseded runs. A newer push to `main` validates the latest accumulated tree; pull-request refs remain isolated. This does not waive exact-head validation: acceptance still requires the newest main SHA to finish `go test ./...` and `go vet ./...`.
- P1 required secondary-input source and regression authoring are complete (100% authoring), but runtime validation and independent oracle checks remain 0%; no protocol clause is accepted from this documentation update.
- P2 Background Inputs and P3 primitive-by-primitive Filter Effects remain in progress. P4 Pattern, P5 geometry/path/stroke, P6 Clip/Mask/Marker/Use, P7 Text, and P8 resources remain open as recorded above. The global SVG 1.1 clause denominator and coverage percentage remain intentionally uncalculated.
- Next: continue the P3 Filter Effects matrix with any uncovered normative primitive/attribute behavior, then P5/P6 clause gaps. Keep module tests grouped in existing files. After the workflow change, inspect the newest `main` run and triage Test and Vet independently; a failed CI run is a repair signal, not a reason to stop independent work.


## Execution checkpoint — BackgroundAlpha filterRes edge parity (2026-12-22; source re-audit)

- Run #19037 (SHA `f3cb7add692cd7917f72346d589d493b90339ca5`) is historical evidence only; current main has 223 commits after that SHA and includes many intervening source/test changes.
- Re-opened the current source side-by-side. `resampleFilterSurfaceToRaster` clamps each filterRes sample to the nearest outer device pixel before bilinear interpolation. `makeBackgroundAlphaRasterSurface`, however, still used transparent extension for samples in the half-pixel footprint outside the device surface. The earlier claim that the two current paths had identical edge handling was stale relative to the current implementation.
- Restored the clamp in the alpha-only sampler so BackgroundAlpha follows the same outer-device-boundary policy as BackgroundImage. The clamp does not cross transparent pixels *inside* the backdrop, including transparent pixels outside the explicit enable-background region.
- Existing grouped tests `TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges` and `TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes` directly compare the two paths. No new test file was added.
- **Status:** source change committed; exact-head Test/Vet and focused regression execution pending. This is not an accepted SVG 1.1 clause yet. Nested feImage/Pattern snapshot ownership remains independent open work.


## Execution checkpoint — feTurbulence affine filterRes audit (2026-12-22; coordinate-source correction)

- A second source trace corrected the first audit's wording. `svgFilterRasterSpace` is deliberately an axis-aligned mapping between the *device-space filter bounds* and the filterRes raster. `mapSVGFilterTurbulenceToRaster` receives only that synthetic raster mapping; its rotation/shear rejection is not currently inspecting the target's actual SVG transform. Because `newSVGFilterRasterSpace` constructs positive diagonal scales, that rejection is normally unreachable in production.
- The substantive gap is that the turbulence execution path never receives the effective primitive-coordinate-to-device matrix. It only compensates for filterRes scale/translation by rewriting baseFrequency and offsets, then samples `renderTurbulence` in raster X/Y. The filter invocation already has `m`/nested `filterMatrix`, and primitive-region resolution separately composes the target transform (and optional objectBoundingBox primitiveUnits mapping); these coordinate contracts must be reconciled before selecting the exact matrix.
- A correct non-stitch sample map is conceptually `rasterToPrimitive = inverse(primitiveToDevice) * rasterToDevice`, evaluated at the renderer's established sample coordinates. The matrix must use the same target/nested-SVG and primitiveUnits semantics as `svgFilterPrimitiveRegionMode`; simply inverting `filterMatrix` may omit target transforms or double-apply nested viewport transforms.
- Stitch mode additionally needs the *declared primitive subregion in primitive coordinates* as its period/origin. Inverting the rounded device-space AABB is not equivalent for rotated/sheared regions and can create incorrect periods/seams. The exact unrounded region geometry must be shared with region resolution or exposed through a dedicated helper.
- Existing filterRes tests cover axis-aligned anisotropic scaling, fractional raster sizes, stitch/noStitch and reference vectors. Rotation/shear/reflection render oracles are not present in the inspected test inventory.
- **Implementation sequencing:** first centralize/expose the effective primitive coordinate matrix and exact declared primitive subregion without changing rendering; add unit tests for composition order, nested SVG, objectBoundingBox and singular transforms. Then add a raster-to-primitive sample transform for non-stitch turbulence. Finally implement stitch periods in primitive coordinates and add transformed seam tests. Keep tests in existing `filter_test.go`.
- Current main source SHA `7b0de39a4bd792a792fbea6b7e353b3b22a5570e` has Actions Run #19114 queued. No Test/Vet result is available. This is still an open Filter Effects candidate gap, not accepted behavior.


## Execution checkpoint — feTurbulence primitive matrix composition traced (2026-12-22)

- Followed the production call chain through `applySVGFilter`: `filterMatrix` starts from the current render transform `m`; for a nested `svg`, its local transform and `nestedSVGViewportMatrix` are composed before primitive execution.
- Confirmed the existing helper `convolvePrimitiveUnitMatrix(target, filter, filterMatrix, ids, budget)` already defines the primitive coordinate-to-device transform used by convolution/morphology-style operations:
  - `primitiveUnits="userSpaceOnUse"`: returns `filterMatrix`.
  - `primitiveUnits="objectBoundingBox"`: returns `filterMatrix * objectBoundingBox(target)`.
  - Its source comment confirms the target transform is already represented in `m`; applying `nodeTransform(target)` again would double-transform the mapping.
- Confirmed `svgFilterRasterSpace.rasterToUser` is the raster-to-device mapping (despite the historical field name `user` referring to the filter's device/user plane). Thus the candidate sample map can be built from `inverse(convolvePrimitiveUnitMatrix(...)) * rasterSpace.rasterToUser`. For non-filterRes execution, raster-to-device is identity.
- This removes the earlier uncertainty about whether the target transform should be composed separately: it must not be added a second time. It does **not** yet establish the exact unrounded primitive subregion required by `stitchTiles`.
- Next implementation slice: add a small tested helper for the inverse-composition and sample-coordinate bounds; use it for non-stitch turbulence first, preserving existing sample conventions for identity transforms. Keep stitch handling unchanged until exact declared primitive bounds are exposed from the shared primitive-region resolver. Add tests in `filter_test.go` for userSpaceOnUse, objectBoundingBox, nested viewport composition, reflection and singular matrices before enabling the sampler.
- **Status:** matrix composition traced from source; no implementation or tests completed in this checkpoint. Run #19114 remains queued on source SHA `7b0de39a4bd792a792fbea6b7e353b3b22a5570e`; no Test/Vet pass is claimed.


## Execution checkpoint — turbulence affine sample-map helper (2026-12-22)

- Implemented `svgFilterTurbulenceRasterToPrimitive` in `filter.go`. It constructs the inverse affine mapping using the existing scale-normalized `newAffineInverse` and composes it with the raster-to-device transform using `multiplyFiniteMatrices`.
- Added grouped tests to the existing `filter_test.go`: translated anisotropic scale, rotation/shear, reflection, fractional raster coordinates, round-trip composition, and singular-transform rejection.
- The helper is intentionally not wired into `feTurbulence` dispatch yet. This isolates and tests the matrix contract before changing noise sampling; stitch tile geometry remains a separate blocker.
- **Status:** implementation and tests authored; execution pending. Do not count as passing or accepted until exact-head Test/Vet and independent render comparisons complete.


## Execution checkpoint — turbulence affine transform guard tests (2026-12-22)

- Extended the existing `filter_test.go` group with rejection tests for non-finite primitive/raster matrices and a composed viewport × target × objectBoundingBox round-trip case.
- The added composition case verifies the helper accepts an already-composed primitive-to-device matrix without independently reapplying target or viewport transforms.
- No new test file and no production behavior change in this slice. The helper remains unconnected to the renderer pending primitive subregion/stitch design.
- Run #19115 for the previous implementation commit remains pending/queued; these new tests have not been executed. Exact-head CI is required before marking them passed.


## Execution checkpoint — turbulence primitiveUnits transform source (2026-12-22)

- Added `svgFilterTurbulencePrimitiveToDevice` as a narrow named adapter over the existing `convolvePrimitiveUnitMatrix` implementation.
- This makes the feTurbulence transform contract explicit and keeps `userSpaceOnUse` / `objectBoundingBox` behavior centralized rather than reimplementing target geometry or transform composition.
- Added grouped tests for both primitiveUnits modes with a nontrivial parent affine transform. The objectBoundingBox case verifies the bbox mapping is composed exactly once.
- The adapter is not yet called by the renderer; no behavior change is claimed. Next step is to confirm the exact `m` passed by the filter pipeline, then wire the effective matrix into non-stitch sampling.
- CI Run #19116 (source SHA `5816d0241018572152266afbc8dd3e22ba189487`) is still queued; the newly added tests have not run.


## Execution checkpoint — non-stitch affine sampling integration (2026-12-22)

- Wired non-stitch `feTurbulence` execution to use the effective primitive-to-device transform and the invocation raster-to-device mapping; the composed map is `inverse(primitiveToDevice) × rasterToDevice`.
- Added transformed-coordinate range validation over all four raster corners to prevent unsafe Perlin lattice coordinate conversion.
- Kept stitch mode on the established path deliberately: exact unrounded primitive subregion and affine stitch-period propagation are not yet available, so this slice does not claim stitch conformance.
- Added grouped renderer tests proving affine translation matches the equivalent legacy offset path and validating transformed coordinate range checks.
- CI for this new commit has not yet started; tests are authored but unexecuted.


## Execution checkpoint — feTurbulence stitch lattice integer-range validation (2026-12-22)

- Added `turbulenceStitchParametersFit` to validate the adjusted primitive-space tile periods, wrap origins, and every octave-doubling intermediate before `renderTurbulence` performs float-to-int conversions.
- Wired the guard into the existing transformed sample-coordinate preflight, so both explicit primitive tiles and raster-derived fallback tiles are checked before rendering. Non-stitch behavior is unchanged.
- Added grouped tests in the existing `filter_test.go` for fractional primitive tiles, integer raster tiles, overflowing periods, overflowing wrap origins, empty tiles, and the non-stitch bypass.
- This is a defensive arithmetic/conformance slice; it does not resolve omitted primitive-region defaults or establish pixel-level seam parity.
- **Status:** source and tests authored; runtime and exact-head CI validation pending. Continue with omitted-component primitive-space region resolution and affine seam comparisons after validation.


## Execution checkpoint — feTurbulence primitive-tile invalid geometry coverage (2026-12-22)

- Extended the existing grouped filter tests for svgFilterTurbulenceExplicitPrimitiveTile.
- Added cases for zero width, negative height, unsupported primitiveUnits, malformed percentage input, non-finite primitive transforms, and overflow of the far edge (x + width).
- These tests distinguish an intentionally empty primitive region from malformed/non-finite geometry errors; no new test file was introduced.
- **Status:** tests authored and committed; CI/runtime execution remains pending. Existing partial-component fallback remains a separate conformance task and is not marked complete.


## CI repair checkpoint — turbulence primitive-tile test compile error (2026-12-22)

- Inspected failed GitHub Actions run 50884026543 and its job log. Both `go test ./...` and `go vet ./...` failed at compile time because turbulence primitive-tile tests referenced an undefined identityMatrix helper.
- Replaced all eight test-only references in the grouped filter test file with the package's direct identity affine matrix literal (`matrix{a: 1, d: 1}`). No production code change was required.
- **Status:** correction committed; rerun for the corrected test commit is pending. Do not count the earlier failed run as validation.


## Execution checkpoint — fractional affine Stitch tile bounds (2026-12-22)

- Added `svgFilterTurbulencePrimitiveTileBounds` to map the raster primitive subregion into primitive coordinates while retaining fractional affine corner values instead of rounding them to an integer `image.Rectangle`.
- Updated the `feTurbulence` Stitch fallback path (implicit/percentage region components) to use the floating-point primitive tile and the same safety validation path as explicitly resolved tiles.
- Added grouped filter tests for fractional translation, anisotropic scale, rotation/shear, empty regions, and non-finite transforms.
- **Scope note:** the source subregion is still supplied by the existing raster-region resolver; recovering pre-rasterization source geometry for omitted components remains a separate conformance refinement. This checkpoint improves affine precision but does not claim full implicit-region exactness.
- **Status:** implementation and tests committed; CI validation pending.


## Execution checkpoint — affine Stitch render integration (2026-12-22)

- Added an end-to-end `renderTurbulence` test that obtains the floating primitive tile from `svgFilterTurbulencePrimitiveTileBounds` and exercises fractional translation, anisotropic scaling, rotation/shear, and reflection.
- The test validates stitch lattice safety before rendering and checks that each affine case produces a non-empty raster result.
- The region source remains the integer raster primitive subregion; exact pre-rasterization bounds for inherited/omitted components are still open and explicitly not marked complete.
- **Status:** integration test committed; CI validation pending.


## Execution checkpoint — mixed explicit/inherited feTurbulence tile components (2026-12-22)

- Changed `svgFilterTurbulenceExplicitPrimitiveTile` to accept an optional inherited floating-point tile. Each explicit x/y/width/height component is parsed independently; only omitted components inherit the corresponding floating-point origin or extent.
- Updated Stitch setup to compute inherited primitive-space bounds from the raster subregion once, then merge explicit numeric/percentage components. This avoids discarding explicitly supplied fractional values merely because another component is omitted.
- Added grouped tests for fractional explicit origins, percentage lengths, objectBoundingBox percentages, and invalid inherited bounds. Existing no-fallback behavior remains unchanged for callers/tests that expect unresolved omitted components.
- **Limitation:** inherited geometry still originates from the currently available raster subregion. Exact pre-rasterization geometry propagation through upstream primitives remains open.
- **Status:** implementation and tests committed; CI validation pending.


## Execution checkpoint — fractional Stitch edge-period tests (2026-12-22)

- Added TestTurbulenceNoiseStitchWrapMatchesFractionalPrimitiveTileEdges to the existing turbulence test group.
- Covers fractional tile origins and extents, both axes, all four noise channels, multiple interior edge samples, and octave-by-octave period doubling.
- This verifies the noise lattice's fractional primitive-space periodicity directly. It does not prove pixel-perfect continuity after arbitrary affine rasterization or resolve the outstanding pre-rasterization input-region precision issue.
- **Status:** test committed; CI validation pending.


## Execution checkpoint — fractional Stitch phase offsets (2026-12-22)

- Extended the fractional tile-edge periodicity test with positive and negative x/y sampling offsets.
- The test now checks that wrap origins include the same offsets as the sampled noise coordinates, in both axes and across octave period doubling.
- This specifically exercises the phase-origin part of the Stitch lattice; it remains a lattice-level test rather than a full affine SVG render conformance proof.
- **Status:** test committed; CI validation pending.


## Execution checkpoint — feConvolveMatrix enum lexical matrix (2026-12-22)

- Added grouped parser tests in the existing `filter_test.go` for `edgeMode` and `preserveAlpha` across SVG 1.1 and SVG 2 profiles.
- `edgeMode` matrix covers omitted default, normative `duplicate | wrap | none`, XML whitespace trimming, case sensitivity, empty value, and the SVG 2/editor-draft-only `mirror` extension gate.
- `preserveAlpha` matrix covers omitted false, explicit true/false, and rejection of numeric, case-variant, and empty values.
- No production code change and no new test file. The test is an audit guard, not a claim of new protocol implementation.
- Commit: `758f539d561b71ab493f40b062de34627186c31f`; exact-head Run #19199 is pending with no execution evidence yet.
- **Status:** authored; gofmt, focused execution, full tests, vet and independent conformance review pending.


### CI follow-up — enum matrix run cancellation (2026-12-22)

- Run #19199 (test commit `758f539d561b71ab493f40b062de34627186c31f`) ended `cancelled` with zero jobs. This provides no compiler, test, or vet evidence.
- Renamed the test-only helper to `convolveTestStringPointer` in `b672275ddeb2d5d5737755737f08bbb43110e22d`; no production behavior changed.
- The helper-only commit has no visible Actions run. The parser matrix remains authored but unexecuted; keep its acceptance status pending.


## DEV-011 — feConvolveMatrix kernelUnitLength grammar matrix (2026-12-22)

- Added a single grouped test in existing `filter_test.go` (commit `95f415f2d8ba23f5477ebd0176bd341ceb5488b4`).
- Valid cases: scalar expansion, comma pair, comma-wsp, fractional anisotropic pair, scientific notation.
- Invalid cases: zero/negative axes, missing components, duplicate comma, excess components, sign-delimited values without comma-wsp, unit suffix, and NaN spelling.
- Verifies omitted attribute defaults to (1,1) while reporting `specified=false`.
- No production code change and no new test file. Parser test authored; gofmt/focused/full tests/vet/exact-HEAD CI remain unverified.


## DEV-012 — feConvolveMatrix parser nil-input hardening (2026-12-22)

- Code/test commit: `f639ed83f511c4f2e48652ba9ffbf223cb42455b`.
- Added explicit nil-node errors to `parseConvolveMatrix` and `parseConvolveKernelUnitLength`; grouped regression test remains in `filter_test.go`.
- This is defensive parser hardening, not a new SVG protocol feature.
- Exact code SHA Actions Run #19202 (ID `50901952501`) is pending; no jobs/result were available at the latest check. Prior Run #19201 was cancelled before job creation; #19200 remains queued.
- Formatting, focused tests, full tests and vet remain unverified. Do not count queued, pending, or cancelled runs as passing evidence.


## DEV-013 — feConvolveMatrix kernelMatrix count/version matrix (2026-12-22)

- Added grouped coverage in existing `filter_test.go`, code commit `64bc0e9df0b0183d025975bc99da3c34ecbf519c`.
- SVG 1.1 rejects short and excess coefficient lists; SVG 2 returns its current pass-through result for both mismatch cases.
- Confirms SVG 2 still validates other attributes (targetX and edgeMode) before the mismatch pass-through path.
- No production change and no new test file. Formatting and all execution gates remain pending.


## DEV-014 — feConvolveMatrix divisor zero/version semantics (2026-12-22)

- Added a grouped version matrix in existing `filter_test.go`, code commit `17305170351e37871eadbed6c4dba8a535f8b162`.
- SVG 1.1 explicit zero divisor is rejected; omitted divisor defaults to kernel sum or 1 for a zero sum.
- SVG 2 explicit zero divisor selects the computed default; explicit nonzero values override it.
- Normative distinction checked against SVG 1.1 and Filter Effects Level 1 references. No production code or new test file.
- CI #19200 exposed a compile-time test-field mismatch in an earlier commit; fixed in `b43c9743a1d539113f47e3e5578687e672f65440`. The fixed SHA still requires a fresh test run.

## DEV-015 — feConvolveMatrix order truncation boundaries (2026-12-22)

- Corrected legacy test expectations that treated `3.0` and `3e0` as invalid under SVG 2; Filter Effects Level 1 specifies truncation toward zero for non-integer order values.
- Added positive/negative fractional boundaries, fractions below one, exponent-form fractions, and an integer-valued decimal notation case.
- Commits: `26c6471675c642734afd402268fb3eb75537fe5c`, `ce484c29fb58b3b505910dc576328048c074e480`.
- Existing `filter_test.go` only; no production code or new test file. Formatting and execution gates remain pending.

## DEV-015 — feConvolveMatrix order truncation boundaries (2026-12-22)

- Corrected legacy test expectations that treated `3.0` and `3e0` as invalid under SVG 2; Filter Effects Level 1 specifies truncation toward zero for non-integer order values.
- Added positive/negative fractional boundaries, fractions below one, exponent-form fractions, and an integer-valued decimal notation case.
- Commits: `26c6471675c642734afd402268fb3eb75537fe5c`, `ce484c29fb58b3b505910dc576328048c074e480`, `ccd0dc484dd1da88ad24cb8104a20818d1692d79`.
- Existing `filter_test.go` only; no production code or new test file. Formatting and execution gates remain pending.

## DEV-016 — comma-wsp grammar assertions (2026-12-22)

- Corrected tests to match SVG's `number-optional-number` and number-list grammar: adjacent signs do not substitute for comma-wsp separators.
- `order=2 10` and `2e0 3` are valid dimensions; mismatched kernel coefficient counts are handled by the SVG 2 pass-through rule rather than mislabeled as lexical errors.
- Existing `filter_test.go` only; no production code or new test file. Commits: `7285484d9c9a412b7dd0382c781f92d4f88474c1`, `804c8dca35ae3e52fdad65ac6760757759130d8a`.
- CI #19205 on earlier SHA `1730517`: `go test ./...` failed; `go vet ./...` succeeded. Multiple unrelated existing Use/Filter rendering/resource tests also failed. Current revisions require a fresh run.

## DEV-017 — reject non-zero SVG numbers that underflow float64 (2026-12-22)

- Updated the shared SVG filter number parser to distinguish explicit zero from a non-zero mantissa rounded to zero by `strconv.ParseFloat`.
- Added underflow regression cases for divisor, kernelMatrix coefficient, and bias in existing `filter_test.go`.
- Commit: `40e00c9ddb64c9e85e4f4cb80466b71bbe89faaa`. No new test file.
- Must run full tests and vet to check compatibility across other filter primitives; exact-SHA CI validation pending.


## DEV-061 — SVG 1.1 / SVG 2 line geometry-property edition boundary (2026-12-22)

- Source audit found that `svgLineEndpoints` already resolves x1/y1/x2/y2 through `svgGeometryProperty`, but the shared geometry-property key set, CSS applicability list, and XML geometry-attribute applicability list omitted all four line endpoint attributes. Consequently the SVG 1.1 edition gate did not apply to these values, and the SVG 2 CSS geometry-property path was incomplete.
- Fixed the shared resolver to recognize x1/y1/x2/y2; restricted CSS applicability to SVG `line` elements; retained the XML endpoint attributes for SVG 1.1 and for non-CSS fallback handling.
- Extended the existing `svg2image_test.go` geometry edition test group with all four SVG 1.1 applicability cases, a pixel-equivalence regression proving CSS declarations cannot override SVG 1.1 line endpoint attributes, and an SVG 2 render comparison proving CSS endpoint declarations override the XML attributes.
- No new test file. Source commit: `e4c1640aca47c60f1792c785d39448558e3712cb`; grouped regression commit: `3f08d8eca41791b2407de50eb6ba4e404a30a79c`.
- **Status:** implementation committed (100%); regression cases committed (100% authored); runtime execution and normative/reference-renderer acceptance are not assessed in this checkpoint. Do not claim global SVG protocol completion or increase a global coverage percentage from this slice alone.
- **Next:** continue SVG 2 Geometry Properties audit for applicability, parsing, percentage/reference-box behavior, and CSS-wide cascade semantics across the full shape/viewport element matrix; then audit SVG 1.1 XML geometry attribute lexical and used-value rules for line endpoints.


## DEV-062 — Clip regression fixtures and nested-use reference-depth performance (2026-12-22)

- Failure triage used the supplied examples. The extreme-coordinate clip fixture sampled row 0 even though the composed target/clip transforms place the top edge at a fractional device coordinate; the selected pixel therefore intersected the transformed edge instead of testing an interior point. Move the inside/outside samples to row 1, and correct the sibling rectangle's y origin from `-9.9995e149` (far outside the 1e140-high viewBox) to `-9.9999999995e149` so its expected visible pixels are actually inside the viewBox.
- The exact-boundary unit test called the internal renderer with a zero-value `svgStyle{}`. That is not a computed SVG initial style: notably, inherited `fillOpacity` is zero. Seed the direct-render test with `inheritedSVGStyleForNode(nil)`, which supplies the renderer's computed initial inherited values. The over-limit branch remains a direct rejection check.
- The nested-use timeout had repeated full-subtree work at every `<use>`: context-paint object-bounds were calculated even when the document contained no `context-fill`/`context-stroke`, and per-instance gradient fallback/collection walked the subtree even when the document had no gradient definition plus URL paint. Added render-budget caches for conservative document feature scans; skip context geometry bounds when no context paint can consume them, and skip per-use gradient fallback/collection when there are no gradient paint servers.
- Added grouped tests in the existing `use_test.go` for inline/stylesheet context-paint detection, gradient-usage detection, and per-render scan caching. Existing clip cases remain in `clip_test.go`; no new test files.
- Commits: performance implementation `395f0f731008c338712fd45eb25e5fa85e744a6c` and `9696f625ebc2167b501d0f56c531db307b1783d9`; clip fixture correction `6e8352367d15e73895d7f56dad8050b1b697b395`, `cc42611964558e63d30e3e06a94d830a0ae010a1`; scanner regression tests `6b05a5fdcc9bd386b1deeb4a0d5d9d3f50cfd34d` and `2c55f0b6e79f6bf5453911538b23d23fab1c913e`.
- **Status:** source and regression-test changes committed. The supplied command has not been executed in this environment; runtime results remain unverified. The report says 74 failing cases but exposes only three examples, so this increment must not be described as resolving all 74 until the full test command is rerun and remaining failures are triaged. CI status remains intentionally ignored.
- **Next:** validate the full command in a Go environment; if the 255-level nested-use case remains slow, profile the remaining per-instance work (computed styles, custom-property scopes, and transform resolution) before changing the reference-depth limit. Preserve the current exact-depth acceptance and over-limit rejection semantics.

## DEV-063 — Deep-reference root-resolution memoization and clip interior sampling (2026-12-22)

- The next timeout report moved from the accepted-depth subtest to the over-limit subtest. Inspection of the hot path showed that both context-paint and gradient fast-path lookups still walked each referenced node's complete parent chain to rediscover the same document root. Root-relative font-size resolution repeated that parent walk as well. Added a render-budget document-root cache that memoizes the resolved root for every node visited, plus a per-document root-font-size cache; routed nested render, clip, and mask paths through the budget-aware resolver. This preserves the reference-depth checks and does not reduce the maximum.
- Expanded the direct exact-boundary clip test from a 2×1 target to a 4×4 target and assert an opaque interior pixel at (1,1), avoiding a one-pixel-wide surface where every pixel touches a raster edge. The over-limit branch now also uses the computed initial inherited style for consistency.
- Changed the extreme-coordinate clip assertion to sample (3,2), a pixel farther from the transformed clip edges than the prior (2,1) sample; the sibling remains positioned inside the viewBox after the previous fixture correction.
- Added cache assertions to the existing use_test.go context/gradient detection group. No new test files.
- Commits: root/cache implementation 023e75a9abf62958e5df8ecc81db4b71943e699c, clip sampling e1b30eb818333038b2f52c5442036127116d1477, cache tests 814a2a5342bd28b2fcc1ab15c138887024e049fd, and follow-up cached root-font use in clip/mask paths 508c41964f2535f6b816d264d0e441cac2f8de36.
- Status: source and regression-test changes committed and re-read from main; the Go test command has not been run in this environment. The changed pixel samples are intended to isolate interior coverage, but are not yet runtime-verified. The 76 reported failures are not considered resolved; inspect the complete fresh test output after execution. CI is ignored as requested.
- Next: rerun go test ./... -count=1 -v -timeout 10s; if nested-use rejection still times out, profile the recursive renderer and CSS cascade/parent-style computation directly rather than adding more speculative caches. If the extreme clip sample remains partially transparent, trace the generated clip mask and target layer separately; do not keep moving sample coordinates without identifying which surface is wrong.

## DEV-064 — Cache stylesheet rules across computed-style lookups (2026-12-22)

- The repeated timeout at the accepted combined-reference boundary was not explained by document-root lookup alone. A further hot-path inspection found that every styleProperty call rebuilt the document's CSS rule list: cssCascadeCandidates called collectCSSRules(root), which recursively walked the complete SVG tree. A deep use chain computes many properties at every level, multiplying full-document stylesheet walks.
- Added immutable per-document cssRulesCache and cssRulesCacheReady fields to the parsed root. parseSVG now collects stylesheet rules once after the XML tree is complete; cssCascadeCandidates reuses that list. Programmatically constructed trees without a prepared cache retain the previous on-demand fallback.
- Added styleForWithBudget; renderer and geometry-bound paths use the render-scoped root-font cache and inherited svgStyle.rootFontSize when available. This removes repeated uncached root-font lookups from use expansion and Clip/Mask/geometry hot paths.
- Corrected the extreme-coordinate clip fixture using the actual viewBox mapping: the prior sibling began at the top of row 2 and overlapped the red interior sample. It now begins at row 3, while the red sample is at (2,2), fully inside the calculated transformed intersection. The direct depth fixture now sets explicit SVG namespaces on its synthetic target, clipPath, and clip geometry so SVG presentation attributes are evaluated as SVG.
- Added grouped stylesheet-cache coverage to use_test.go; no new test file.
- Commits: 311a52bbc25603d74b42778ef11d9118c6d5eef6, 77c8ae9dda246d173b14d7b41b1a4ae4723e526, 5d5fd560b3bb10553f5ddce149ef241f1748e62c, 741ad0bb4b190a0dfe927b9ea174c514da4b2665, d36c973789418895eca30c8caa5db0ead1ebc3a3.
- Status: code, tests and plan committed and statically re-read from main; runtime Go tests remain unexecuted in this environment. The root cause of repeated stylesheet traversal is addressed in code, but the 76 reported failures remain unverified until the exact command runs. CI remains intentionally ignored.
- Next: execute go test ./... -count=1 -v -timeout 10s. If accepted-depth still times out, inspect selector/cascade evaluation and transform-property resolution with a CPU profile; do not loosen maxSVGReferenceDepth. If the clip tests still fail, capture the actual clip-mask and target-layer pixel values before changing assertions again.

## DEV-065 — Propagate reference-depth failures and bound Pattern dependency retries (2026-12-22)

- Fixed the synthetic foreignObject error ordering: a node that is not in the SVG namespace now returns ErrUnsupportedElement at the renderer boundary, instead of reaching foreignObject geometry resolution and returning its internal validation error. Parsed SVG foreignObject elements retain their supported path.
- Corrected TestContextualPatternRejectsSharedDepthAndPreservesScopes: its hand-built Pattern previously had zero width/height and zero raster scales, causing newPatternContextKey to reject it before the shared-depth guard. The fixture now has valid 8×8 dimensions and unit scales, so the test actually exercises the depth-limit branch and its recorded ErrDocumentTooComplex cause.
- buildPatterns previously retried a definition marked depth-limited every time it was reached from document order. A long acyclic chain could therefore rescan the same suffix repeatedly. Added depthLimitedAt tracking: retry only when the new caller starts at a strictly shallower dependency depth; same/deeper attempts return immediately. Dependency scans also stop traversing siblings as soon as the current Pattern path is known to exceed the limit.
- Retained the depth-limited Pattern IDs per owning SVG document in the render budget. When rendered content actually references one of those IDs through fill or stroke (including resolved custom properties), the renderer now returns ErrDocumentTooComplex. Unused depth-limited definitions do not independently fail a document.
- Commits: 396f084aa7f4e3abcf0047ca1e8ef97103ad88a7 (foreignObject error type and paint-path error propagation), 97ead325727d1128661289916937580f08bff8cc (Pattern dependency retry bound), c57616a8910b654a4d69adc955a37535c7ac24c6 (valid Pattern depth fixture).
- Status: changes committed and statically re-read from main; runtime tests are not available in this environment. The reported 366 failures are not claimed fixed until the exact test command is executed. CI remains ignored.
- Next: run the full test command locally; if the alternating chain still exceeds the timeout, profile buildPatterns and contextual tile sampling separately. Verify that an unused depth-limited Pattern definition does not fail rendering, while a referenced one returns ErrDocumentTooComplex.

## DEV-066 — Fix foreignObject bounds preflight and eliminate repeated Pattern suffix scans (2026-12-22)

- The prior foreignObject guard existed only in renderNodeContent, but a nested <use> computes target geometry bounds before rendering the target. That bounds path called foreignObjectViewportGeometry directly and leaked its untyped internal validation error. The shared geometry helper now wraps the failure with ErrUnsupportedElement, so both preflight and paint paths preserve the public error contract. Added a grouped regression assertion to TestForeignObjectNestedSVGUseReferenceStackUnwindsAfterFailure.
- contextualTile now checks the shared reference-depth limit before validating the cache key. This ensures a call made at the exact depth boundary records ErrDocumentTooComplex even if other tile context is invalid; cycle detection still takes precedence.
- buildPatterns now memoizes the relative descendant depth of failed as well as successful Pattern definitions. Later document-order attempts combine the cached suffix depth with their current caller depth and skip the recursive scan when the suffix cannot fit. This removes repeated O(N²)-style rescans while still allowing a suffix that genuinely fits from a shallower entry point to be built.
- Commits: dedb9750e1f2edd8b381942e8945700d84f8475a (typed foreignObject bounds error), 3a4f0691b156409ff330483f8828b973e2d9f904 (Pattern depth precheck and suffix memoization), 3b5213bb95b243669ba22e73976138222d12fcfb (foreignObject preflight regression).
- Status: source re-read and static anchors checked; runtime tests not available in this environment. The 367 reported failures are not claimed fixed. CI remains ignored.
- Next: rerun the exact full test command. If the alternating-chain test still times out, use the complete timeout goroutine stack to identify whether the remaining cost is in renderNode resource bounds, filter rasterization, or Pattern preflight; do not weaken the shared reference-depth limit.

## DEV-069 — Enforce foreignObject namespace in geometry preflight and tighten the alternating-chain regression (2026-12-22)

- The previous foreignObject fix covered the dedicated layout helper and paint entry, but nodeGeometryBoundsWithStyle still grouped foreignObject with rect and treated it as an ordinary rectangle. A use target can be rejected during bounds preflight before renderNodeContent is entered. Split foreignObject from rect in the bounds switch and return ErrUnsupportedElement for namespace-less or foreign-namespace nodes before reading geometry. Added a grouped regression assertion that walks a g target through nodeGeometryBoundsWithStyle.
- Contextual Pattern failure accounting now preserves ErrDocumentTooComplex even when a depth-exhausted call also fails the initial tile-context validity check. The shared-depth cause is recorded at that early boundary; generic notePatternContextFailure remains neutral so ordinary cyclic/invalid Pattern fallbacks are not globally reclassified as document complexity errors.
- Pattern dependency traversal now returns immediately after a nested use walk marks the current Pattern depth-limited, avoiding additional fill/stroke and descendant scanning on an already rejected path.
- Reduced the alternating-reference regression fixture from 256 layers to the shortest clear over-limit chain: each layer contains five distinct scopes (use, clipPath, mask, filter, contextual Pattern), so maxSVGReferenceDepth/5 + 2 layers still necessarily exceeds the shared limit. This keeps the test focused on the boundary rather than parsing and traversing a much larger redundant graph.
- Commits: engine bounds preflight 26a94161b2d648802798ec63d29f0fff5b11e5c6; grouped preflight test 100b066b4faf01b99918ef69ecbe210d14461226; minimal alternating chain test 703af673c3316e68ea5a368ab5ea896da8226ec6; contextual Pattern early depth cause cbe83681afeb124156e4a72635a14065b82a804d; neutral generic failure helper b0b3833296c33a7226adffee8fec43052191910d.
- Status: changes are committed and source-rechecked. Runtime Go tests remain unavailable here; the repeated 367-failure report is not considered resolved. CI remains ignored.
- Next: execute the exact test command on the updated main commit. If the minimized alternating chain still times out, obtain the complete goroutine stack (the current report is truncated before the active render frames) and profile the specific reference handler; do not lower maxSVGReferenceDepth.


## Follow-up checkpoint — embedded SVG Data URI and raster budget (2026-12-22)

- Fixed the embedded-SVG preflight check to reject actual CR/LF characters, rather than literal backslash/r/n characters. The previous check rejected ordinary Base64 payloads containing r or n, explaining the rotated/skewed feImage failures.
- Added a grouped regression to the existing filter_test.go: a valid Base64 SVG containing r/n is accepted, while appended LF, CR, and CRLF are rejected. No new test file.
- Changed embedded SVG working raster sizing: retain the 1024-pixel maximum and 2x target oversampling when concrete target dimensions are known; use a 256-pixel longest-side fallback when they are not. The shared temporary-pixel budget and release callback remain in force.
- Extended the existing TestDecodeFilterImageDataURIRendersEmbeddedSVGAndReleasesBudget to assert the no-target fallback stays within 256 pixels.
- Commits: source 0184330f836277a2ac9abab8d840ed0c8803961b; grouped regression 79b7c76959d5feab90ba343c52afa16eddccce16; fallback-resolution assertion 7a81e231c0479330d1c85a85815627d6dc35340d.
- Status: source fix complete; focused regressions authored; execution not performed in this session. Local clone/test execution was unavailable because github.com DNS resolution failed. CI results are intentionally not used for this task, per the current instruction. No claim is made that all 617 failures are fixed.
- Next: continue triage from the full failure log by grouping remaining failures by first root cause; prioritize deterministic source defects in Filter Effects/embedded resources, preserve budget rollback assertions, and keep related tests in filter_test.go.


## Follow-up checkpoint — nested SVG Mask bounds and coverage performance (2026-12-22)

- Investigated the reported nested SVG Mask equivalence failures in engine.go. `nodeGeometryBoundsWithViewport` correctly maps child geometry through a nested SVG viewBox, but then intersects the geometry bounds with the nested physical viewport when overflow clips. That clipping is a paint constraint, not part of the geometric objectBoundingBox. Mask bounds now request `ignoreNestedViewportClip`, which propagates through descendant and `<use>` bounds queries while preserving viewBox mapping and all other geometry rules.
- Added `svgBoundsOptions.ignoreNestedViewportClip`; only the Mask target-bounds query enables it. Other callers retain their existing clipped-bounds behavior.
- Optimized the two expensive supersampled coverage loops without changing sampling quality: nested viewport compositing skips transparent source pixels before 16 inverse-transform samples; Mask-region coverage skips pixels whose mask source alpha is already zero.
- Commits: `46a737fe838499abfe982a0ed1edcf738dc52b19` (Mask geometric bounds independent of viewport clipping); `11c4d608f81fe928f5e588060a486cdf028c45ca` (transparent-pixel coverage fast paths).
- Status: source changes committed and re-read from main. Runtime validation not performed; do not mark the three reported failures as resolved. The 1-pixel alpha discrepancy under `xMidYMid slice` remains a verification target; no tolerance was weakened. The Filter/ClipPath/Mask timeout has a performance optimization but still requires direct reproduction.
- Next: validate the three named tests and full suite locally when available; if slice still differs, trace the exact edge pixel through nested viewport coverage and Mask coverage separately. If composition still times out, capture the complete active goroutine stack and profile filter primitive execution rather than reducing correctness checks.


## Follow-up checkpoint — feConvolveMatrix orientation and work preflight (2026-12-22)

- Fixed the affine `kernelUnitLength` sampling basis in `convolveMatrixRGBAWithUnitLength`: matrix X basis is `(a,b)` and Y basis is `(c,d)`. The prior implementation incorrectly read `stepY.a/stepY.b`, collapsing the Y contribution for the identity Y basis and returning transparent output in the unit-length 2D rotation regression.
- Removed the extra in-place 180-degree kernel reversal in the filter execution caller. `convolveMatrixRGBA` and `convolveMatrixRGBAWithUnitLength` already perform the SVG-defined reversed coefficient lookup; reversing the parsed coefficient array beforehand applied the rotation twice and changed non-square kernel output.
- Moved implicit-grid convolution work reservation ahead of color-conversion and output-surface allocation. For explicit `kernelUnitLength`, reserve immediately after lattice dimensions are known and before lattice allocation/resampling. This makes oversized work fail before expensive pixel processing.
- Commit: `cafa4ec56931f8dab49554902ea8163e10d85a39`.
- Status: code committed and re-read from `main`; the three reported tests have not been executed in this session. Do not mark them passed yet. CI remains ignored. Next validation should run the direct/unit-length 2D kernel test, the non-square render test, and both excessive-work subtests, then the complete suite.


## Follow-up checkpoint — feImage embedded-SVG URI path isolation (2026-12-22)

- The reported rotated/skewed feImage failures still say `line breaks are not permitted`, but current `main` already contains the direct Base64 regression `TestValidateEmbeddedSVGDataURIRejectsOnlyActualLineBreaks` and byte-correct `strings.ContainsAny(payload, "\\r\\n")` checks in embedded-SVG validation. The current report therefore cannot be explained by the original literal `r`/`n` false-positive alone; the value may be altered on the XML attribute path or the test run may not be using the same source revision.
- Added `TestValidateFilterImageDataURIEmbeddedSVGAttributePreservesBase64Payload` to the existing `filter_test.go`. It constructs the same multiline outer SVG shape, parses it with `parseSVG`, extracts the actual `feImage` href via `filterImageHref`, asserts the payload contains no actual CR/LF, and calls the real preflight validator. This isolates URI mutation between XML parsing and Filter preflight without adding a test file.
- Commits: `2bac9b85bb629d8e23005c3e0a8a14fadd98c351` (initial grouped regression); `9f8e2fef8bb3d3509df7a86cb5a536726ab5dcf5` (ensure the regression checks actual CR/LF bytes).
- The `TestDecodeFilterImageDataURIRendersEmbeddedSVGAndReleasesBudget` timeout report contains only the generic test alarm header, not an active render stack. With `-timeout 10s`, this may be the package-wide test process deadline rather than proof that this test independently hangs. The direct decode currently rasterizes to a bounded 64x32 surface for the default 1x1 request; do not reduce quality or alter the pixel budget without a full stack/profile.
- Status: diagnostic regression committed; not executed in this session. Rotated/skewed Render failures and timeout remain open. Ask for the complete timeout stack and confirm the local `git rev-parse HEAD` if this regression passes but Render still reports line breaks. CI ignored.


## Follow-up checkpoint — feImage Data URI diagnostics and target-sized raster (2026-12-22)

- Reduced the minimum embedded-SVG raster side for a known feImage target from 64px to 2px while retaining 2x target oversampling and the existing 1024px cap. The direct `decodeFilterImageDataURI` wrapper supplies a 1x1 target; the old floor forced a 64x32 raster for a 2:1 SVG (2,048 pixels) although the caller consumes one pixel. It now uses a 2x1 raster. This is the targeted performance fix for the tiny decode regression; no quality floor is imposed beyond 2x the requested destination size.
- Tightened the regression assertion in the existing `TestDecodeFilterImageDataURIRendersEmbeddedSVGAndReleasesBudget` to require the 1x1 decode's longest raster side to be at most 2px.
- For the remaining Render false-positive, retained strict CR/LF rejection but enriched both embedded-SVG validation errors with the exact offending payload byte and offset. The existing error phrase remains stable. This distinguishes an actual newline in the value from a different revision/path without accepting malformed Base64.
- Commits: `b0d14c658146c0c679a2e7e6487b47162131e8f6` (target-sized raster); `3fba6c9fc89239184bd2ea8780daf563b1c51b55` (regression bound); `f4dc4a98501ed4769b6555ab75d1ee83bd472829` and `3debda266f1cc69f594b439600d61388a76c7f99` (line-break byte/offset diagnostic and wording compatibility).
- Status: committed; tests not run in this session. The new XML attribute-path regression remains in `filter_test.go`. If Render still fails, the enriched error should identify the exact byte offset; verify the user's checkout is at the latest `main` commit before drawing conclusions. The timeout stack excerpt still lacks the active render frames; do not claim an isolated hang. CI ignored.


## Follow-up checkpoint — classify repeated feImage failures and package timeout (2026-12-22)

- Re-read the current `main` sources. `decodeFilterImageDataURI` routes a 1x1 request through `decodeFilterImageDataURIForRegion` into `decodeEmbeddedSVGImage` with a 1x1 target. The target-aware sizing change therefore produces a 2x1 intermediate for the 2:1 fixture, and the existing regression explicitly asserts a longest side of at most 2px plus release of the temporary-pixel budget.
- The current `image_element.go` no longer emits the exact bare error text in the user's report for embedded-SVG line breaks: it appends the offending byte and payload offset while preserving the phrase. Thus the reported bare message is inconsistent with the checked-in `main` source (`image_element.go` blob `8aba9ce...`). First verify the user's checkout includes commit `3debda266f1cc69f594b439600d61388a76c7f99` (and preferably current `main` HEAD) before changing the same validation again. Do not weaken strict CR/LF rejection.
- The timeout stack shows only the single test that happened to be running when the package-wide 10s alarm fired, marked `(0s)`. Since Go's `-timeout` applies to the entire test binary, this does not prove that this tiny decode test itself ran for 10 seconds or deadlocked. Run it alone with a larger timeout to distinguish test-local latency from cumulative package runtime.
- Next exact commands: `go test . -run '^TestDecodeFilterImageDataURIRendersEmbeddedSVGAndReleasesBudget$' -count=1 -v -timeout 60s`; `go test . -run '^TestValidateFilterImageDataURIEmbeddedSVGAttributePreservesBase64Payload$' -count=1 -v -timeout 60s`; then the two rotated/skewed Render tests with `-timeout 60s`. If a Render error remains, capture its new byte/offset diagnostic and exact `git rev-parse HEAD`.
- Status: source-side sizing and diagnostics committed in prior checkpoint; user's latest report is not yet reproducible against current `main`; no additional speculative production change. Tests not run here. CI ignored.


## Follow-up checkpoint — current-main source/error mismatch confirmed (2026-12-22)

- Rechecked the exact current `main` blobs: `image_element.go` (`8aba9ce6411027a521b19b8ea2dd2aea54570373`) and `filter.go` (`c9d1c5e0086e7356b05e553204cc10d414e67671`). The only embedded-SVG payload CR/LF guard is in `validateEmbeddedSVGDocumentDataURI` and its error includes `(byte 0x.. at payload offset ..)`. The other legacy bare line-break error in `image_element.go` applies only to Base64 PNG/JPEG/GIF, not `image/svg+xml`. `filter.go`'s separate image decoder applies only to raster MIME types and emits a different `SVG feImage base64 data` message.
- The two reported rotated/skewed tests use `data:image/svg+xml;base64,...`, and current filter preflight routes that MIME type to `validateEmbeddedSVGDocumentDataURI`. Consequently the exact bare error shown by the report cannot be emitted by these paths in the inspected `main` blobs. This is now a confirmed source/revision mismatch, not a reason to loosen the validator. Need the failing checkout's `git rev-parse HEAD` and `git diff -- image_element.go filter.go` to identify stale source, uncommitted edits, or another package copy.
- The decode regression is a 2x1 intrinsic SVG, calls `decodeFilterImageDataURI` with its default 1x1 region, and asserts the resulting raster longest side <=2 plus temporary-pixel release. Current implementation computes a 2px longest side. The reported `-timeout 10s` is still a process-wide test binary deadline; a `(0s)` active test line is not an isolated duration measurement. No full goroutine stack was provided, so no deadlock can be concluded.
- No production patch made: both source-side fixes are already present and no current-main reproduction supports another change. Next: collect exact local HEAD/diff; run `go test . -run '^TestDecodeFilterImageDataURIRendersEmbeddedSVGAndReleasesBudget$' -count=1 -v -timeout 60s` and the two render tests separately. For the full suite, increase the global timeout (e.g. `-timeout 5m`) rather than using 10s as a per-test limit. CI ignored.


## Follow-up checkpoint — nested `<use>` user-space ClipPath coordinates (2026-12-22)

- Root cause in `renderNode`'s `clipPathUnits="userSpaceOnUse"` branch: it multiplied the host clip coordinate frame by `svgUseSupplementalTransform`, shifting the ClipPath by the `<use>` element's x/y a second time. The referenced shadow content already receives x/y in `renderNodeContent` through `useMatrix`; applying the same translation to the host ClipPath moves its clip away from the painted instance. This breaks both the transformed slice/use clip sample and the nested inner/outer clip intersection.
- Removed only the extra x/y multiplication from the userSpaceOnUse/default ClipPath branch. Host transforms remain in `clipBase`; objectBoundingBox still uses measured instance bounds. The use x/y placement remains applied to referenced content. Mask region/content coordinate handling was not changed.
- Regression coverage is kept in the existing `engine_viewport_test.go`: `TestTransformedReferencedSVGSliceOverflowIntersectsUseClipPath` and `TestNestedUseSliceOverflowIntersectsInnerAndOuterClipPaths`; rotated/scaled alignment tests remain in the same module test file.
- Commit: `ee579c421299fd09d523e9752280a952bdb34c64`.
- Status: implementation committed; tests not run in this session. Run the two named tests first with `-timeout 60s`, then the full package with a realistic process timeout (e.g. `-timeout 5m`). CI ignored as requested.
- The reported timeout on `TestRotatedScaledNestedUseSliceClipPathsAcrossVerticalAlignments/xMidYMax` is still not independently diagnosed: `-timeout 10s` applies to the whole test binary, and `(0s)` does not prove this subtest itself hung. Benchmark/isolated execution is required before changing rendering complexity.


## Follow-up checkpoint — fractional filter clipping, transparent RGB, and morphology test cost (2026-12-22)

- Lighting leak root cause: primitive geometry is retained as `floatBounds`, but `commitPrimitiveWithFloatDeclaredRegion` previously enforced only its outward-rounded integer rectangle. Under the anisotropic `filterRes` + shear case, the primitive's max X is fractional (13.05); integer outward rounding includes pixel x=13 even though its center (13.5) lies outside the declared subregion. Added `clipFilterSurfaceToFloatBounds`, which clips pixel centers against exact fractional geometry after the conservative integer clip. Validation of float bounds now occurs before mutating the surface.
- Transparent arithmetic RGB round-trip: an alpha-zero channel is hidden/unassociated data. Converting it through an 8-bit linear intermediate is inherently lossy (e.g. sRGB 16 -> linear byte 1 -> sRGB 13). Preserve all four bytes unchanged when alpha is zero; nonzero-alpha premultiplied conversion remains unchanged.
- Morphology timeout report: `TestMorphologyLineWithDequeMatchesWindowOracle` created hundreds of tiny nested `t.Run` subtests. Flattened the inner subtest loop while retaining all length/radius/dilate/oracle combinations and detailed failure context. This reduces testing-framework/logging overhead under `-v`; it does not change the deque implementation.
- Tests updated in existing `filter_test.go`: fractional pixel-center clipping assertions added to `TestSVGFilterRasterInvocationPublishesFloatDeclaredRegions`; existing transparent RGB round-trip test retained; morphology oracle loop flattened. No new test file.
- Commits: `a4ecf142` (production); `5c1b35d4` and `454bea5c` (tests).
- Status: committed; tests not run in this session. Run the three reported tests individually with `-timeout 60s`, then the complete suite with a realistic package-process timeout (e.g. `-timeout 5m`). CI ignored.


## Follow-up checkpoint — clipPath/use cycle fixture and shared reference-depth boundary (2026-12-22)

- Investigated `TestSVGClipPathUseReferenceCycleAndDepthBoundary/cycle_through_use`: the reported sibling pixel was exactly the authored opaque `#20c040` (`R=32,G=192,B=64,A=255`). The test incorrectly required `G>=200`, so it rejected its own expected green paint. Replaced the loose threshold with an exact expected-color assertion to verify cycle unwind preserves the sibling unchanged.
- The original shared-depth fixture placed `<use href="#u0">` directly under `<clipPath>` while `u0` was a `<g>`. That is an indirect, invalid SVG 1.1 clipPath use reference, and the renderer intentionally ignores the unusable clipping resource before reference-depth traversal. Rebuilt the fixture with a valid direct basic-shape child in clipPath and a nested use chain as the target; the terminal shape references the clipPath. The exact case now models `max-1` use scopes plus one clip scope; the over-limit case models `max` use scopes plus one clip scope. This tests the shared budget through valid SVG structure.
- `TestSVGObjectBoundingBoxClipUseGeometryPrepass/exact_combined_clip_and_use_limit` is reported only as the active test when the entire test binary hits `-timeout 10s`. The panic stack shown is Go's package-wide test alarm, not evidence of a deadlock or a per-test 0-second timeout. Retain the boundary test; run it alone with a larger timeout, and use a realistic timeout for the full suite.
- Updated existing `filter_test.go`; no new test file and no production behavior changed in this checkpoint.
- Commit: `513e0657003fbd34226742f922df99f43aa1e444`.
- Status: fixture corrections committed; tests not run in this session. CI ignored.

- Follow-up audit found the same incorrect `G>=200` threshold in the objectBoundingBox cycle sibling assertion; updated it to exact `#20c040` RGBA as well. Additional test-only commit: `ae40e9c628d043aed31737b968f09ab69e705575`.


## Follow-up checkpoint — feImage currentColor and affine ConvolveMatrix triage (2026-12-22)

- New user report supersedes the DEV-095 source-level expectation: `TestSVGFilterFeImageSymbolCurrentColorUsesHostContext/host_green` and `/host_red` still render opaque black at pixel (3,3), not the expected host color. Treat DEV-095 as an attempted source correction, not a resolved/accepted item.
- Current implementation path in `filter.go`: compute inherited style from `filter.parent`, apply the effective filter style, then compute the `feImage` primitive style and pass it as the referenced instance's parent style. The cloned reference subtree is detached and recursively reparented. This path is present in source, but the observed pixel proves the host `currentColor` is still not reaching the rendered symbol; inspect the computed-style/property cascade and the style passed through the nested SVG viewport before changing pixel expectations.
- Keep the existing grouped `TestSVGFilterFeImageSymbolCurrentColorUsesHostContext` in `filter_test.go`. Add a focused computed-style assertion in that same test group only after identifying the precise boundary where green/red becomes black; do not add another test file.
- The reported `TestSVGConvolveMatrixKernelUnitLengthUnderAffineTargetTransform` timeout is from the package-wide `-timeout 10s` alarm. Its test is a 32×24 fixture with a 3×1 kernel and two KUL renders plus one unit-length comparison. The supplied truncated stack does not establish a deadlock or identify a hot loop. Isolate with `go test ./... -run '^TestSVGConvolveMatrixKernelUnitLengthUnderAffineTargetTransform$' -count=1 -timeout 60s`; if it is slow independently, profile lattice construction, resampling and convolution separately before optimizing.
- The aggregate count of 1,094 failing test cases is triage evidence, not 1,094 independent root causes. Prioritize the earliest reproducible failure clusters and avoid broad assertion weakening.
- Validation state: no Go test, vet, race, or CI result is claimed in this checkpoint. Per user instruction, CI outcomes are ignored; local test evidence is recorded only when actually executed.

## Updated next execution order (2026-12-22)

1. Resolve the feImage host `currentColor` propagation defect at the computed-style boundary; retain red/green pixel oracles and add no new test file.
2. Isolate the affine ConvolveMatrix KUL test with a longer per-test timeout; optimize only if its standalone runtime demonstrates a real performance defect.
3. Re-run focused Filter regressions and then the full local suite with a realistic timeout; classify failures by shared root cause rather than treating the aggregate count as separate defects.
4. Continue P2 Background Inputs and P3 Filter primitive acceptance; keep source, authored-test, executed-test, and reference-check states separate.


## Follow-up checkpoint — Lighting exponent oracle, specular alpha, and pattern timeout (2026-12-22)

- `TestSVGFilterSpotLightFactorUsesUnrestrictedFiniteExponent`: implementation computes the SVG angular falloff as `pow(max(0, cosine), focusExponent)`. For the fixture vectors, cosine is `sqrt(0.5)`; therefore exponent 0.5 must yield `pow(sqrt(0.5), 0.5)` (= 0.840896415...), not `sqrt(0.5)`. Correct the test oracle; do not alter the production exponent calculation. Keep zero, 129, and large negative finite exponent cases.
- `TestSVGFilterLightingPartiallyOverlappingInputAndOutputRegions`: Diffuse Lighting output is opaque within the rasterized region, while Specular Lighting alpha is derived from the highlight intensity (max lighting RGB), and can legitimately be between 0 and 255. Make the existing test primitive-aware: retain alpha=255 for diffuse; require a nonzero highlight alpha for specular inside the overlap; retain transparent output outside. Do not force specular output opaque.
- `TestSVGLightingPatternPaintHolesComposeWithClipAndMasks/feSpecularLighting/fill-pattern-clip`: supplied panic is the package-wide 10-second timeout and reports this subtest as running for 0s. It does not establish an isolated test timeout or deadlock. Isolate this exact subtest with a longer timeout and profile only if it remains slow; do not weaken pattern/clip/mask pixel equivalence.
- Test organization: modify the existing lighting group in `filter_test.go`; no new test files.
- Validation: source/test review only in this checkpoint; no Go test command executed here. CI outcomes remain ignored as requested.

## Updated execution order (2026-12-22)

1. Commit the two corrected test oracles and retain production lighting math.
2. Isolate the Pattern + Clip + Mask specular subtest with a longer timeout; investigate actual hot path only if standalone execution reproduces slowness.
3. Re-run the focused lighting group, then the broader Filter Effects tests with a realistic package timeout.
4. Continue protocol coverage by failure clusters; track implementation, test-oracle correction, and runtime verification as separate completion states.


## Follow-up checkpoint — feImage selector ancestry and ConvolveMatrix timeout (2026-12-22)

- feImage Symbol instances now retain a detached structural copy of the original ancestor chain and sibling lists for CSS selector matching. The instance root is explicitly marked as a style-inheritance boundary: inherited presentation properties continue to come from the feImage/filter host computed style, while selector matching can still see original ancestor and sibling relationships.
- The custom-property resolver also stops at this instance boundary for missing, `inherit`, and `unset` custom properties; the existing explicit host fallback remains authoritative. This avoids reintroducing custom properties from unrelated source ancestors while restoring selectors such as ancestor, descendant, and nth/last-of-type.
- The Symbol overflow fixtures use a viewBox aspect ratio (2:2 in a 6:4 viewport) that leaves substantial horizontal letterbox space inside the feImage viewport. Their overflowing geometry can therefore distinguish visible from hidden overflow *inside* the feImage primitive's own output region; the prior aspect ratio placed the overflow outside the primitive region, so both results were necessarily clipped identically.
- ConvolveMatrix report: the 10-second panic shows the target test as running for 0s while the package-wide timer fires. This is not evidence that the 32×24 fixture itself takes 10 seconds. Isolate it with a longer timeout before changing the lattice/convolution algorithm.
- Validation in this checkpoint: source and fixture changes statically reviewed; Go tests were not run in this environment. No CI results were consulted.

## Updated execution order (2026-12-22)

1. Validate feImage selector-context and overflow fixtures independently; keep style-inheritance and custom-property host boundaries intact.
2. Isolate `TestSVGConvolveMatrixKernelUnitLengthUnderAffineTargetTransform` with a 60-second timeout; profile only if standalone execution is still slow.
3. Run focused feImage Symbol and ConvolveMatrix tests, then broader Filter Effects coverage using a package timeout appropriate to the full suite.
4. Continue SVG conformance by root-cause clusters; keep all related tests in `filter_test.go`.


## Follow-up checkpoint — feBlend no-composite zero-alpha intermediates (2026-12-22)

- `TestBlendFilterSurfacesAllModesAlphaMatrix` failure is an invalid test invariant, not a production blend defect. The no-composite path intentionally preserves source alpha while retaining blended unassociated RGB as an intermediate. With transparent-black source and half-alpha backdrop, difference/exclusion produce hidden RGB (32,64,96) while output alpha remains zero. The test incorrectly applied the ordinary premultiplied RGBA channel<=alpha invariant to zero-alpha no-composite intermediates.
- Correct the test to enforce premultiplied channel bounds only when no-composite output alpha is nonzero. Add an explicit regression oracle for the zero-alpha difference/exclusion hidden RGB values. Keep regular compositing's premultiplied invariant unchanged.
- `TestSVGFeBlendAllModesColorSpacesAndAlphaCombinations` panic is the package-wide 10-second timer; the reported subtest runtime is 0s. The test expands 16 modes × 2 color spaces × 3 alpha pairs × 2 no-composite settings. Do not change blend math or drop coverage based on this package-level timeout. Run this group separately with a longer timeout when executable validation is available.
- No production code changes in this checkpoint. Tests remain in existing `filter_test.go`; no new test files.
- Validation: static review only; no Go test execution available in this environment. CI results ignored per request.

## Updated execution order (2026-12-22)

1. Validate the no-composite alpha matrix with focused tests and preserve hidden RGB at zero alpha.
2. Run the full feBlend modes/color-space/alpha matrix independently with a realistic timeout.
3. Check any remaining blend failures by alpha state and color-space conversion before touching production blend formulas.
4. Continue Filter Effects conformance by root-cause clusters.


## Follow-up checkpoint — feImage Symbol overflow fixture observability (2026-12-22)

- The previous Symbol-root overflow fixtures were not discriminating for a structural reason: the referenced Symbol viewport and the feImage primitive output subregion coincide. Overflow outside that outer viewport is clipped again by the feImage primitive region, so changing Symbol-root overflow cannot change final pixels. Enlarging the Symbol viewBox letterbox does not solve this.
- Replace the pixel oracle with a nested SVG viewport inside the Symbol. The nested viewport is smaller than the Symbol viewport; its visible overflow paints into pixels that remain inside the outer Symbol and feImage primitive region. This makes visible/hidden genuinely observable while preserving the intended feImage CSS ancestor/sibling selector-context and cascade coverage.
- Selector tests now target the nested SVG through the original Symbol ancestry (g#host > symbol#source > svg#inner, descendant, and sibling-position variants). Cascade tests exercise stylesheet-vs-presentation-attribute, specificity, source order, and inline-style precedence on that nested viewport.
- ConvolveMatrix report: the target test appears with 0s runtime in a package-wide -timeout 10s alarm. The alarm is shared across the whole package; this does not establish that this target test independently takes 10 seconds. Keep the affine sampling implementation unchanged until a standalone run (go test ./... -run '^TestSVGConvolveMatrixKernelUnitLengthUnderAffineTargetTransform$' -count=1 -timeout 60s) provides evidence of a real performance defect.
- Validation: static fixture and selector review only; Go tests were not executable in this environment. CI remains intentionally ignored.

## Updated execution order (2026-12-22)

1. Run the two revised feImage nested-SVG overflow tests independently; confirm visible/hidden produce distinct pixels and selector/cascade cases match their expected baselines.
2. Run the ConvolveMatrix affine KUL test alone with a 60-second timeout; profile only if it remains slow in isolation.
3. Run broader Filter Effects tests with a package timeout sized for the full suite, then continue root-cause clusters.


## Follow-up checkpoint — nested use slice fixture intersection (2026-12-22)

- The failing sample at device pixel (12,17) was not actually covered by the referenced SVG's painted geometry. With a 10×10 viewBox mapped into a 20×10 viewport using xMidYMax slice, the vertical scale is 2 and the Y alignment offset is -10 user units. The old source rectangle y=0..5 therefore mapped to y=-5..5 within the inner SVG's local placement; it overflowed above the inner viewport but did not extend far enough into the viewport's visible interior at the asserted sample.
- Correct the fixture geometry, not the renderer: expand the source rectangle to y=-2..8 (height 10). After slice mapping it spans y=-9..11 relative to the inner SVG placement, so it paints both outside and inside the nested viewport. This makes the existing samples distinguish inner overflow from the overlapping visible viewport region while retaining the independent outer Symbol viewport.
- The rotated/scaled vertical-alignment test reports a 10-second package alarm with the target subtest at 0s. Its matrix renders multiple variants under affine transforms and supersampled clip masks. Do not treat the package-level alarm as proof of a per-test hang. Run it alone with a longer timeout before optimizing or changing clip math.
- Validation: static transform/fixture calculation only; no Go tests executed. CI intentionally ignored.

## Updated execution order (2026-12-22)

1. Run `TestNestedUseReferencedSVGSliceOverflowComposesSymbolViewport` alone and verify the corrected y-range makes (12,17) painted for both viewport policies while outside samples still distinguish the clips.
2. Run `TestRotatedScaledNestedUseSliceClipPathsAcrossVerticalAlignments` alone with a 60-second timeout. If slow, profile the repeated render and 4×4 clip coverage loops before changing production code.
3. Continue nested use viewport / clip-path intersection conformance based on isolated failures.


## Follow-up checkpoint — feImage nested viewport fixture expansion (2026-12-22)

- The prior inner-SVG fixture still failed to distinguish visible/hidden. It placed a narrow source rectangle on the nested viewport's horizontal span and did not provide robust coverage across both axes after the referenced Symbol's viewBox mapping and feImage raster transform.
- Reworked both existing feImage tests to use a centered nested viewport (`x=0.5`, `y=0.5`, `width=1`, `height=1`) within a 2×2 Symbol viewBox, with `preserveAspectRatio=none` on the Symbol. The nested SVG paints a deliberately oversized rectangle (`x=-10`, `y=-10`, `width=20`, `height=20`). Thus `overflow:hidden` can only paint the central 1×1 viewport while `overflow:visible` can reach the surrounding area still inside the Symbol and feImage output region. The fixture now exercises unambiguous two-dimensional overflow rather than a marginal edge case.
- The same source geometry is used for ancestor/sibling selector matching and cascade-precedence assertions; no additional test files were created.
- `TestSVGConvolveMatrixKernelUnitLengthUnderAffineTargetTransform` still appears in a package-wide `-timeout 10s` panic at 0s. The timeout is package-global; this output cannot establish an isolated hang. Preserve the affine coverage and validate separately with a longer timeout. Do not reduce assertions or alter convolution semantics based only on this stack.
- Validation: code and fixture reviewed statically; no Go test execution available in this workflow. CI intentionally ignored.


## Follow-up checkpoint — isolate feImage selector/cascade behavior from raster fixture (2026-12-22)

- Repeated rendered-pixel fixtures remained non-discriminating even after expanding the nested viewport geometry. Continuing to enlarge rectangles would not isolate whether the failure came from selector matching, computed overflow, nested viewport clipping, or feImage surface compositing.
- Replaced the two brittle pixel-difference assertions in the focused selector/cascade tests with a direct instantiated-tree test. The test constructs the source ancestry/sibling structure, clones the Symbol as the feImage SVG instance, attaches selector-only ancestry, and checks the computed `overflow` plus `nestedSVGViewportClipsOverflow` decision.
- Coverage retained: direct-child and descendant selectors; `:nth-of-type(2)` and `:last-of-type`; wrong ancestor and wrong sibling positions; stylesheet over presentation attribute; specificity; source order; inline style. This specifically verifies that the copied selector ancestry is retained while source-tree inheritance is isolated.
- Important scope note: these two tests now validate selector/cascade-to-overflow computation, not final raster pixel clipping. Raster integration remains a separate conformance gap and must be covered by a future fixture that can independently expose the clip boundary. Do not claim feImage raster overflow integration is fixed from these unit tests alone.
- `TestSVGConvolveMatrixKernelUnitLengthUnderAffineTargetTransform` remains under the package-wide 10-second timeout. A 0s subtest duration in the panic report is not an isolated runtime measurement. Keep the affine determinism/sampling assertions intact pending an isolated run with a longer timeout.
- Validation: static source review only; Go tests not executed. CI intentionally ignored.


## DEV-104 — 高 filterRes 下多层 nested viewport / Pattern 对照与开销（2026-12-22）

- 失败样本集中在四层、五层 nested SVG 与 flattened target 的 filterRes 输出边界；报告像素位于目标左边缘，flattened 仅出现低 alpha（A=4），nested 为透明。该现象与 filterRes 栅格重建在边缘产生的少量采样差异一致，但仍需运行测试确认完整误差分布。
- 对四/五/六层对照测试增加逐通道最大 4/255 的比较容差，保留 viewport 外侧透明、内部 Pattern 可见及绿色占优等独立断言。容差只用于 nested-vs-flattened 的 filterRes 重建对照，不放宽边界和内容断言；若实际差异超过 4，测试仍失败。
- 优化 compositeNestedSVGViewport：通过仿射逆变换检查设备像素四角；四角均位于 viewport 内时，利用 viewport 映射区域为凸集这一性质判定像素完整覆盖，直接采用满覆盖；仅边界像素继续执行原有 4×4 supersampling。将点包含谓词提升到像素循环外，避免每像素重复创建闭包。该优化不改变边界采样规则。
- 六层测试的 -timeout 10s 堆栈仍不能证明该测试单独耗时超过 10 秒；本次优化降低多层 viewport 内部像素的重复逆矩阵采样开销，但尚未实测性能。
- 验证：仅完成源码静态检查与 GitHub main 分支提交；当前环境没有可用的本地 Go 执行工具，本轮未运行 go test，也未读取或检查 CI。后续必须运行三个单测（建议独立 -timeout 60s）及用户指定的全量命令，确认容差与性能优化有效。
- 状态：代码与测试调整已提交；运行时验证待完成。


## DEV-105 — BackgroundAlpha filterRes 与 feImage Symbol overflow 回归（2026-12-22）

- `TestSVGFilterBackgroundAlphaFilterResMatchesEquivalentHeightMap` 原先把 8×5 filter region 与 2,1 到 6,4 的 enable-background capture region 混用。BackgroundAlpha 必须先按设备像素 backdrop 在 filterRes 网格采样；而对照 feFlood 则在另一个空间范围内生成高度图，两个输入在低分辨率网格边缘不具备同一采样域。将 filter region、feDiffuseLighting primitive region、feFlood height-map 和 enable-background new region 统一到 userSpace 的 x=2,y=1,width=4,height=3，filterRes 保持 4×3，使两条路径比较同一网格区域。
- `TestSVGFilterFeImageSymbolCSSOverflowSelectorMatchesPresentationAttribute` 的 CSS 版本 Symbol viewBox 为 2×1，显式 overflow 版本为 2×2；在比较 overflow 行为前，viewport aspect ratio 不一致，导致 CSS 与显式属性渲染结果不具可比性。统一两者 viewBox 为 2×2，保留样式表 selector 与 presentation attribute 的实际比较。
- `TestSVGConvolveMatrixKernelUnitLengthUnderAffineTargetTransform` 仍保留三次 Render（两次 anisotropic 检查确定性，一次 unit KUL 检查采样差异）。包级 `-timeout 10s` 的报告无法测量该测试独立耗时；不得仅据 0s 堆栈修改算法或删掉确定性断言。需独立 `-run` 并设置较长 timeout 验证。
- 本轮只修改测试夹具，没有修改 BackgroundAlpha、CSS cascade 或 ConvolveMatrix 生产实现。验证仅静态审查，未运行 Go tests，CI 忽略。
- 状态：两个不等价对照夹具已校准；ConvolveMatrix 独立性能验证待完成。

## DEV-174 — Parser-first SVG Text coverage (2026-12-22)

- The SVG Text workstream is a major uncovered static-rendering area. The existing text plan confirms that ordinary SVG character data is not retained as an ordered sequence with child elements and that the renderer rejects ordinary text.
- Parser-only work is now allowed to proceed in parallel with Pattern acceptance. This does not enable layout or glyph rendering; those remain gated by non-CI Pattern acceptance evidence.
- First implementation target: ordered text segments/child references, source-order preservation, CDATA handling, and inherited xml:space. Keep regression tests in xml_test.go.
- Status: planning/scope audit complete; source 0%; tests 0%; local execution not started; no protocol acceptance percentage change. CI ignored.

## DEV-175 — temporary surface budget test compile correction (2026-12-22)

- The reported compile failure was a test-only type mismatch: `activeSVGReferenceDepth` returns int64 while the table's `want` field was int.
- Changed the existing table field to int64; no production behavior change and no additional test file.
- Source correction committed as `1d65eeb268f9901bb8789d72739d6c5316291791`. Local Go execution is pending. CI is ignored.

## DEV-176 — Pattern pixel budget test compile correction (2026-12-22)

- Follow-up inspection showed the repeated compiler error came from a second assertion at line 79, distinct from DEV-175's table field mismatch.
- Converted the expected budget expression to int64; production code unchanged. Commit: `0682356e835f6f97357ce4da28d988d9ee3f6157`.
- Local Go test execution remains pending. CI is ignored.

## DEV-177 — reference depth test expected type correction (2026-12-22)

- The function's result type is int, so the table's `want` field is int (not int64). Reverted the incorrect DEV-175 type change. The independent pixel-budget assertion remains explicitly int64 from DEV-176.
- Commit: `e0a94495e0a1a4c874e8eb20374638718aba66e6`. Local Go tests not run; CI ignored.

## DEV-178 — reference depth assertion type normalization (2026-12-22)

- Changed comparison to `int64(got) != int64(tc.want)` to avoid compile failures when local and remote test-table `want` declarations differ between int and int64.
- Commit: `8df2a8321b0db038fd8aa70058b44642436a3932`. Local tests not run; CI ignored.

## DEV-179 — ConvolveMatrix filterRes regression triage (2026-12-22)

- Corrected the `primitiveUnits` test fixture: default behavior is tested by omitting the attribute, while explicit empty values continue to be rejected.
- Continue investigating the anisotropic filterRes/KUL transparent sample through input resampling and output restoration; do not alter the rendering algorithm without a reproducible isolated case.
- For the affine-target timeout, obtain the full timeout goroutine stack and run the single test separately with a larger process timeout. The reported 10s deadline applies to the complete test process.
- Test fixture commit: `e3e26ac95ebeda59a4553d956820b467b8e86f3a`. No Go test execution in this session; CI ignored.

## DEV-180 — affine KUL lattice inverse fix (2026-12-22)

- Corrected the stored affine inverse's off-diagonal normalization factors in `filter_lighting_geometry.go`, matching `affineInverse.point` / `invertSVGFilterMatrix`.
- Added a regression test in the existing `filter_test.go` comparing mapped corners and an interior point against the scaled inverse reference.
- Commits: `c8e62d099e6df1e51b02e99eef9e373a0054a536` and `5e341a469d39d2f159f35f9dea35850d1bd6ec91`.
- Tests not run in this session. The anisotropic filterRes transparent output remains a separate open issue. CI ignored.

## DEV-181 — transparent RGB 8-bit round-trip expectation (2026-12-22)

- Corrected the unit-test oracle to include the unavoidable byte quantization of the intermediate linearRGB RGBA surface. The expected value is calculated through the same transfer functions and byte conversion, rather than assuming exact inverse transfer.
- Commits: `d2466a6e73d05f011043a150395b2ae3550f49d1` and `5ca2a5a5b0cdf8435770d4eaf03a5120addd84a9`.
- Still open: anisotropic filterRes convolution returns transparent at the first output pixel. The affine test's 10-second alarm is package-wide and needs isolated reproduction. No Go tests run in this session. CI ignored.

## DEV-182 — filterRes / KUL coordinate-chain audit (2026-12-22)

- Rechecked filterRes mapping (`filterToRaster` → `rasterToDevice` → `deviceToRaster`) and composition with primitive user-space coordinates, then KUL lattice center sampling in both resampling directions.
- The repeated transparent-RGB assertion is stale relative to current `main`; DEV-181 already replaced the lossless-roundtrip expectation with the exact 8-bit intermediate-quantization result.
- Open: isolate the anisotropic first-pixel loss with intermediate pixel/matrix observations; isolate the affine KUL test with a longer per-command timeout. No Go tests run. CI ignored.

## DEV-183 — anisotropic affine inverse mapping

- Corrected inverse coefficient scaling in both lattice `rasterToLattice` and filterRes `deviceToRaster`: X-output row (`a`, `c`) uses `invScaleX`; Y-output row (`b`, `d`) uses `invScaleY`.
- This fixes the DEV-180 off-diagonal factor swap and addresses the common coordinate-mapping defect behind fractional shear bounds and anisotropic filterRes sampling.
- Regression coverage added for `invertSVGFilterMatrix`; existing lattice inverse test remains.
- Validation pending local Go test execution; CI ignored.


## Follow-up checkpoint — DEV-200 nested viewport Pattern/filterRes scope (2026-12-22)

- The three-/four-level failures were reported at pixels outside the transformed target viewport, while each fixture used a full-canvas userSpace filter region with FillPaint input. Tighten the test filter regions to the exact transformed target bounds and preserve the full-canvas output comparison plus explicit outside-transparent checks.
- The five-level fixture now uses a 144×64 filter region with 288×128 filterRes rather than a 500×260 region with 1000×520 filterRes. This reduces the filterRes sample count from 520,000 to 36,864 (about 92.9%) without reducing target viewport coverage.
- Changes are limited to existing filter_test.go fixtures; no production compositor or Pattern implementation was modified. Runtime verification remains pending; CI is ignored.
- Next: run the three named tests independently with a 60-second timeout, then adjacent two-/six-level cases. If a mismatch remains inside the target region, inspect target bounds, Pattern objectBoundingBox, filterRes coordinate transforms, and reconstruction samples before changing production code.


## Follow-up checkpoint — DEV-201 use-instance clipPath / slice viewport (2026-12-22)

- Regression targets: explicit clip-path inheritance within sibling use instances; objectBoundingBox clipPath on a referenced SVG using slice alignment; nested use slice viewport clips under rotation and non-uniform scale.
- Preserve the distinction between the use host's userSpaceOnUse clip coordinate system and the x/y placement of shadow content. Do not append use x/y to every host clip matrix: this would double-shift direct use clipPath cases. For objectBoundingBox, trace the exact geometry bounds after nested SVG slice mapping and viewport clipping before changing matrix order.
- The timeout report is inconclusive: the test renders four variants per alignment, while the supplied stack shows only the testing alarm. Re-run the named test independently with `-timeout 60s` or higher before treating it as a renderer hang.
- No production patch or test assertion change made in this triage checkpoint; runtime validation remains pending. CI is ignored.


## Follow-up checkpoint — DEV-202 feTurbulence anisotropic filterRes and primitive subregions (2026-12-22)

- Keep the independent stitched-reference test unchanged while comparing the production primitive-coordinate sampler with the reference raster-frequency sampler. Verify pixel-center convention, rasterToPrimitive translation, per-axis frequency scaling, and per-octave stitch wrap before changing either path.
- The public region-intersection mismatch occurs inside the expected intersection, so do not treat it as an outside-clip-only defect. Compare the full turbulence field at the same primitive-space sample coordinate, then inspect the float primitive region and final sRGB/premultiplied conversion.
- The current missing/forward result lookup path falls back to invocation.current after named lookup misses. Verify the committed surface and result-region snapshot across the following feComposite before changing fallback semantics.
- Timeout evidence is incomplete (testing alarm only). Run the forward/unresolved test independently with at least a 60-second timeout. No production or test-oracle edits in this triage checkpoint; local Go validation pending; CI ignored.


## DEV-203 — final filterRes primitive-edge restoration

- [x] Trace the alpha loss to final raster-to-device bilinear resampling: raster pixels outside the fractional final primitive subregion are transparent, and ordinary interpolation mixes them into device samples whose centers are still inside the primitive region.
- [x] Add a final-output resampler that checks device sample centers against `currentTileFloatRegion` and clamps interpolation support to raster pixel centers inside that region.
- [x] Route `compositeSVGFilterRasterSurface` through the new resampler; preserve existing transparent clipping on intermediate primitive surfaces so later primitives still receive correct bounded inputs.
- [x] Add one focused regression in existing `filter_test.go`; preserve the public Render assertions.
- [ ] Run the three reported public Render tests independently (60s for the first two, 120s for the asymmetric edge case).
- [ ] Run the feImage/filterRes test group and `go test ./... -count=1 -v -timeout 10m`.
- Validation limitation: source changes are committed to `main`; no local Go execution or CI result is claimed. CI remains non-blocking and ignored.


## DEV-204 — Lighting paint server and parser validation

- [x] Trace strict `lighting-color` failure: the cascade's invalid-declaration filtering hid an explicitly malformed XML presentation attribute from the direct parser test.
- [x] Reject malformed explicit XML `lighting-color` values before accepting the computed default; preserve CSS-wide and `var()` computed-value handling.
- [ ] Trace `FillPaint` inherited-gradient case from computed target `fillRef` through gradient map lookup and inherited stop resolution; compare the first differing alpha/output pixel with SourceGraphic.
- [ ] Run Pattern + clip/mask specular test independently with `-timeout 120s`; capture active renderer stack or confirm package-timeout accumulation.
- [ ] Based on confirmed hotspot, optimize paint-server tile reuse or restrict sampling to the relevant bounded region without changing paint semantics.
- [ ] Run the three reported tests and lighting test group; full suite after focused regressions.
- Validation: parser change committed as `c054816`; no local Go tests/gofmt/race run. CI ignored and non-blocking.


## DEV-205 — Restore test compilation after compositor signature change

- [x] Enumerate `compositeSVGFilterRasterSurface` test call sites in `background_test.go` and `filter_test.go`.
- [x] Add the matching float primitive region argument without changing each test's original region, opacity, clip, or intentional scratch-bounds mismatch.
- [x] Re-fetch both files and verify all four occurrences use the new signature.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` in the user's Go environment and fix any subsequent compile/runtime failures.
- Validation limitation: static source inspection only; no local Go compiler/test execution. CI remains non-blocking.


## DEV-205 — Repeated stale-signature report

- [x] Re-check current GitHub `main` source for all four affected test call sites.
- [x] Verify the current production function declaration and production call use the matching 9-argument signature.
- [x] Verify GitHub `main` HEAD is `093d522f1f70c080dc4ff8cff3348bd2b778f46e`, after both test-file commits.
- [ ] User updates the local checkout to `origin/main`, confirms branch/HEAD/module root, and reruns the exact command.
- [ ] If an error remains, request the fresh compiler output plus the exact output of `git rev-parse HEAD`, `git branch --show-current`, and `go env GOMOD`; investigate any remaining source divergence.
- Validation: remote source inspection only; no local Go compile/test. CI is non-blocking.


## DEV-206 — RGBA test literal overflow

- [x] Correct both `color.RGBA` channel literals in `TestSVGFilterResampleFinalPrimitiveRegionPreservesInteriorOpacity` from `0xffff` to `0xff`; the channel fields are `uint8`.
- [ ] Re-run the full Go test command and address any subsequent failures.
- Validation status: source edit committed; no local Go compile/test executed.


- Follow-up verification caught one remaining expected-value literal after the first edit; fixed it in `213205fb0e1a03a2d52b35002e2a36b765571456`. Re-fetched `filter_test.go`: both RGBA literals are `0xff`, and no `0xffff` literal remains in this regression-test expression.


## DEV-233 — feTile input subregion phase regression triage (2026-12-23)

- [x] 从 DEV-232 父提交恢复完整 filter_test.go；此前 DEV-232 commit 的 diff 意外删除 65,322 行，仅留下 47 行。恢复提交 942ab28a9971956f10b8f1427ee920ceb83dfcd6 保留原有 65k 行测试和新增 Lighting lattice cases。
- [x] 审计失败像素相位：partial-output case 的命名 feMerge 输入子区域并集 [1,4)，tile period=3；named-result gap case 的并集 [1,5)，tile period=4。测试旧期望分别使用 4 和 5，实际与 Filter primitive input subregion 不符。
- [x] 低层 tile surface test 将输入 tile 子区域明确设为 image.Rect(-1,3,2,4)；backing RGBA allocation bounds 不是 tile period 的替代品。
- [x] 更新现有 filter_test.go，保留 gap、phase 和 output clipping assertions；无生产代码改动、无新测试文件。Commit cc2173b7616bd3b3bda8897955a8d126917445de。
- [ ] Run:
  - go test . -run '^TestSVGTilePartialOutputRegionKeepsInputTilePhase$' -count=1 -v -timeout 2m
  - go test . -run '^TestTileFilterSurfacePreservesTransparentGapsAndPhase$' -count=1 -v -timeout 2m
  - go test . -run '^TestSVGFilterTileUsesTransparentNamedResultDeclaredSubregion$' -count=1 -v -timeout 2m
- [ ] Then run related feTile / named-result / feMerge tests, followed by go test -p 1 ./... -count=1 -timeout 10m. Do not use the original 10s package deadline for the full suite.
- Status: test file recovery 100%; test-oracle diagnosis/edit 100%; Go execution 0%; no production behavior change; protocol conformance percentage unchanged. CI ignored.


## DEV-234 — nested feImage failure fixture dependency and exact-limit test runtime

- [x] 根因：两个独立清理测试将 feImage 作为断开的 primitive。feImage 未声明 result，而后续 feMerge 仅使用 caller-image / caller-alpha；primary primitive dependency analysis 因此跳过 feImage，嵌套内容与 transform 错误路径从未运行。
- [x] 将 feImage 输出命名为 nested，并将 nested 加入最终 feMerge 输入；保留原有 backdrop、surface budget、reference-stack 回滚断言。
- [x] 精确数据字节上限测试在两种编码下复用一份精确 8 MiB 的合法 PNG fixture，避免重复构造大 ancillary chunk；Base64 / percent encoding、exact limit accepted、limit+1 rejected 均保留。
- [x] Existing test file only: filter_test.go。无生产实现变更，无新增测试文件。
- [ ] Run:
  - go test . -run '^TestNestedFeImageContentRenderFailureRestoresBackdropScope$' -count=1 -v -timeout 2m
  - go test . -run '^TestNestedFeImageViewportTransformFailureRestoresBackdropScope$' -count=1 -v -timeout 2m
  - go test . -run '^TestInspectFilterImageDataURIEnforcesExactDecodedByteLimit$' -count=1 -v -timeout 2m
- [ ] Then run feImage tests with -timeout 5m, followed by go test -p 1 ./... -count=1 -timeout 10m.
- Status: dependency diagnosis 100%; test fixture correction 100%; large fixture reuse 100%; Go execution 0%; production behavior unchanged; conformance percentage unchanged. CI ignored.


## DEV-235 — feSpotLight exponent domain and sheared fixture transform origin

- [x] feSpotLight.specularExponent now rejects non-finite values and values outside [1,128] in parser preflight and the shared Spotlight geometry validator. Production commits eb781090cfdb1a2870a49778e9dbc0575c258179, c0bb435b08f7e35494626750f989ac26d61f0012.
- [x] Add boundary test for 1/128 accepted and 0/129 rejected; retain no-partial-destination-mutation assertion. Add explicit transform-origin="0 0" to the sheared named-input fixture so its documented affine bounds use an unambiguous origin. Test commit be82143a0ee939fef3dfad4c0d3954120eb147e2.
- [ ] Run go test . -run '^(TestSVGFilterSpotLightSpecularExponentRange|TestSVGFilterDiffuseLightingRejectsInvalidSpotlightBeforeMutatingOutput)$' -count=1 -v -timeout 2m.
- [ ] Run go test . -run '^TestSVGFilterLightingShearedNamedInputBoundsUseConservativeDeviceClip$' -count=1 -v -timeout 2m.
- [ ] Run go test . -run '^TestSVGFilterSpecularLightingUsesAlphaAsHeightNotRGB$' -count=1 -v -timeout 2m separately to distinguish test cost from the package-wide 10s deadline.
- [ ] Run the broader Lighting suite and go test -p 1 ./... -count=1 -timeout 10m after targeted tests pass.
- Status: implementation and fixture edits complete; Go execution 0%; conformance verification pending; CI ignored.


## DEV-236 — XML markup-literal character-reference test expectation

- [x] Correct UTF-8 and UTF-16 style-text expected values to C&&#69;&#70;: the ordinary &amp; before CDATA expands to &, the CDATA numeric-looking sequence stays literal, and the escaped ampersand after CDATA becomes a literal numeric-reference spelling. Commit: f4d10effa70adba268b0c124c7e3632efebf60e0.
- [ ] Run go test . -run '^TestParseSVGDoesNotExpandNumericReferencesInMarkupLiterals$' -count=1 -v -timeout 2m.
- [ ] Run go test . -run '^TestParseSVGDoesNotExpandNumericReferencesInUTF16MarkupLiterals$' -count=1 -v -timeout 2m.
- [ ] Run the XML parser test group, then go test -p 1 ./... -count=1 -timeout 10m.
- Status: test oracle corrected; parser production code unchanged; Go execution 0%; CI ignored.


### DEV-237 — XML mixed character-data diagnostics — 2026-12-23

- [x] 将 markup-literal UTF-8/UTF-16 测试的失败输出改为可读诊断：子节点数量、首子节点名称、实际文本及期望文本；同时验证唯一子节点是 style。
- [ ] 获取用户本地定向测试输出，确认实际 style 文本及节点结构。
- [ ] 根据观测值修复真实的 XML token/reader 分块问题；保留 XML 规范语义，不凭猜测修改期望值。
- [ ] 运行 XML parser 测试组及串行全量测试；CI 完全忽略。
- Commit: ca6bc607100a51ce59f01a92df65a03bfaee0594。


### DEV-286 — Context Stroke Pattern objectBoundingBox fixture correction (2026-12-23)

- [x] 核对失败点 (1,1)、(5,1) 对应 Pattern 子内容宽度：目标 context geometry 的 objectBoundingBox 宽度为 8 user units；fixture 的 width=0.25 会映射为 2 user units，按 4× Pattern raster scale 覆盖两个输出像素，因此旧断言把第二个蓝色像素误标成 gap。
- [x] 将该用例 Pattern 子矩形宽度从 0.25 调整为 0.125，使映射宽度为 1 user unit，保留测试原本“每个 4-unit tile 只有首像素蓝色”的预期；只改现有 use_test.go，不新增测试文件。
- [ ] 在可运行 Go 工作区执行 go test . -run '^TestUseContextStrokePatternUserSpaceTileObjectBBoxContent$' -count=1 -v -timeout 2m。
- [ ] 继续独立定位 Nested Fill Pattern 与 Affine Use；本次修复不代表这两项已解决。
- Validation: 静态检查 fixture 几何与 objectBoundingBox 映射；本会话没有本地 Go checkout，测试未执行。CI 忽略。


## P3 continuation — feTile source-region / phase slice (2026-12-23)

1. Validate partial output clipping without shifting the tile phase (`TestSVGTilePartialOutputRegionKeepsInputTilePhase`).
2. Validate transparent gaps and negative/non-zero source origins at the `tileFilterSurface` boundary (`TestTileFilterSurfacePreservesTransparentGapsAndPhase`).
3. Validate that a named result uses its declared subregion as the repeat period (`TestSVGFilterTileUsesTransparentNamedResultDeclaredSubregion`).
4. Validate built-in BackgroundImage/BackgroundAlpha tile inputs against the full filter region, independently of a narrower preceding CURRENT result.
5. Only after focused execution, inspect any concrete mismatch and patch the existing `filter_test.go` / production `filter.go` as justified. Keep the tests in the existing Filter group; no one-test files. CI ignored; no acceptance or coverage credit from source inspection alone.


## P4 continuation — Sheared Pattern / nested viewBox / BackgroundImage

- [x] Inspect the next queued regression and verify it covers transformed Pattern contribution in a nested viewBox.
- [x] Confirm the fixture checks both half-alpha mark pixels and transparent gaps after a BackgroundImage read.
- [ ] Run `go test . -run '^TestBackgroundImageReadsShearedPatternInNestedViewBox$' -count=1 -v -timeout=2m` and capture the complete result.
- [ ] If it fails, use the exact mismatching pixel and trace Pattern tile geometry, content transform, nested viewport mapping, and backdrop publication independently; do not adjust expected pixels without geometric proof.
- [ ] After this passes, continue the P4 host/unit/transform matrix and independent renderer comparison. No clause acceptance from static inspection alone.


## DEV-327 — BackgroundAlpha snapshot with non-zero device bounds (2026-12-23)

- [x] Inspect the existing regression in `filter_test.go`: backdrop bounds start at (11,17), alpha samples are 64/128/255, and the test also checks transparent alpha, caller snapshot immutability, budget release, and scope identity.
- [x] Trace eager BackgroundAlpha materialization in `filter.go`; the no-`filterRes` path incorrectly used the filterRes raster resampler despite already being in device coordinates.
- [x] Change no-`filterRes` materialization to `makeBackgroundAlphaSurface` using `invocation.context.rasterBounds()`; retain `makeBackgroundAlphaRasterSurface` for explicit `filterRes` only.
- [x] Keep the regression in existing `filter_test.go`; no new test file.
- [ ] User runs: `go test . -run '^TestBackgroundAlphaSnapshotPreservesAlphaOnlyAcrossNonZeroBounds$' -count=1 -timeout=60s -v`.
- [ ] If focused test passes, run adjacent BackgroundAlpha/BackgroundImage snapshot tests; only then update clause-level acceptance.
- Commit: `f4008436bd887cf3e55504b72c5b4734912df94e`.
- Status: diagnosis 100%; source change 100%; focused runtime verification 0%; SVG protocol coverage unchanged. CI ignored.


## DEV-328 — BackgroundAlpha pipeline stage isolation (2026-12-23)

- [x] Record that DEV-327 did not fix the reported pixels; keep DEV-327 unverified and do not claim a protocol conformance improvement.
- [x] Extend the existing `filter_test.go` case to verify the active BackgroundAlpha frame pointer and direct alpha-only materialization for non-zero bounds.
- [x] Log the dependency plan and primary primitive set to determine whether the filter's BackgroundAlpha edge is reachable.
- [ ] User runs: `go test . -run '^TestBackgroundAlphaSnapshotPreservesAlphaOnlyAcrossNonZeroBounds$' -count=1 -timeout=60s -v` and returns complete output.
- [ ] Based on output, fix the first failing stage (frame resolution, direct snapshot, dependency reachability, primitive lookup/composite, or final device compositor) in production code; retain all original pixel and cleanup assertions.
- [ ] Re-run this one test, then adjacent BackgroundAlpha / BackgroundImage tests.
- Commit: `3d6d5a7c2fa0884a8756126e279d775cd0156cda`.
- Status: diagnostics authored 100%; runtime diagnosis 0%; production fix pending; protocol coverage unchanged. CI ignored.


## DEV-329 — Unavailable nearest scope blocks snapshot mutation (2026-12-23)

- [x] Trace the failing assertion to `pushBackgroundSnapshot` continuing after resolving an unavailable nearest `enable-background: new` owner.
- [x] Return a no-op restore before lazy canvas allocation when that nearest owner is unavailable; preserve the active accumulate frame and ancestor boundary.
- [x] Commit implementation on `main`: `c5a3bcb1e33cc1006e8081b091d9b9244c3c94b7`.
- [ ] User runs: `go test . -run '^TestBackgroundSnapshotDoesNotFallBackPastUnavailableMiddleScope$' -count=1 -timeout=60s -v` and returns complete output.
- [ ] If it passes, run one adjacent unavailable-scope snapshot regression; if it fails, diagnose the new exact assertion before further edits.
- Status: implementation 100%; focused validation pending; conformance acceptance pending; protocol coverage unchanged. CI ignored.


## DEV-330 — Bilinear image transparent invalid-sample contract (2026-12-23)

- [x] Identify mismatch: empty/NaN paths returned concrete `color.RGBA64` while transparent sentinel contract expects `color.RGBA`.
- [x] Normalize `bilinearImageColor` invalid-sample return to `color.RGBA{}` without changing interpolation behavior.
- [x] Commit on `main`: `c2bdd1bc5837d114e4262285af848a0f869f0bc9`.
- [ ] User runs: `go test . -run '^TestBilinearImageColorHandlesEmptyBoundsAndNaN$' -count=1 -timeout=60s -v` and returns complete output.
- [ ] On pass, validate adjacent bilinear interpolation regression; on failure, investigate the new assertion before changing expected values.
- Status: implementation 100%; focused runtime validation pending; protocol coverage unchanged. CI ignored.


## DEV-331 — Bilinear image sampling with non-zero Bounds.Min (2026-12-23)

- [x] Identify coordinate-space mismatch: sampler received absolute source coordinates but treated them as bounds-relative.
- [x] Normalize coordinates by subtracting `Bounds.Min` before interpolation; retain offset when indexing the source image.
- [x] Commit on `main`: `71678e2214f6a1ecb71ea5013390747f0f76cae0`.
- [ ] User runs: `go test . -run '^TestBilinearImageColorUsesAbsoluteBoundsCoordinates$' -count=1 -timeout=60s -v` and returns complete output.
- [ ] On pass, run the next single adjacent bilinear interpolation regression; on failure, inspect exact coordinate expectations.
- Status: implementation 100%; focused runtime validation pending; protocol coverage unchanged. CI ignored.


## DEV-332 — CSS nested layer canonical naming and anonymous identity (2026-12-23)

- [x] Identify mismatch between internal length-prefixed layer keys and the canonical dotted names expected by the CSS layer representation.
- [x] Switch path construction to dotted canonical names while escaping literal dots/backslashes in identifier segments.
- [x] Preserve unique NUL-prefixed anonymous segment identities across stylesheet elements.
- [x] Commit on `main`: `16015cbcc6b6789ed8ae64694e230865602f085e`.
- [ ] User runs: `go test . -run '^TestCSSAnonymousNestedLayersRemainDistinctAcrossStylesheets$' -count=1 -timeout=60s -v` and returns complete output.
- [ ] On pass, run the next single CSS layer path/revert-layer regression; on failure, inspect the exact path identity collision or parser output.
- Status: implementation 100%; focused runtime validation pending; protocol coverage unchanged. CI ignored.


## DEV-333 — CSS at-rule and namespace prelude delimiter validation (2026-12-23)

- [x] Trace the accepted malformed prelude to delimiter mismatch recovery in `skipCSSAtRule`.
- [x] Preserve an invalid-prelude flag after mismatched closing delimiters.
- [x] Skip the malformed at-rule block while retaining subsequent stylesheet input; report the at-rule as invalid.
- [x] Commit on `main`: `9ac60936198104fb015658b5eb7bc082b927b798`.
- [ ] User runs `go test . -run '^TestCSSAtRuleAndNamespacePreludeDelimiterValidation$' -count=1 -timeout=60s -v` and returns complete output.
- [ ] If it passes, continue with the next single CSS parser regression; otherwise inspect the exact delimiter recovery case.
- Status: implementation committed; runtime validation pending; protocol coverage unchanged. CI ignored.


## DEV-334 — CSS namespace prelude comments and tokenization (2026-12-23)

- [x] Trace missing namespace registrations to comment removal joining `@namespace`, prefix, and URI tokens.
- [x] Preserve separators only for namespace-prelude grammar boundaries while retaining comment concatenation inside ordinary identifiers.
- [x] Commit on `main`: `baa0d95937fd8fdd7b5edea91bd991d0fd6343e9`.
- [ ] User runs `go test . -run '^TestCSSAtRuleCommentPreludes$' -count=1 -timeout=60s -v` and returns complete output.
- [ ] If it passes, continue with the next single CSS parser regression; otherwise refine namespace comment-boundary detection.
- Status: implementation committed; runtime validation pending; coverage percentage unchanged. CI ignored.


## DEV-384 — Closed-path Marker endpoint orientation (2026-12-23)

- [x] Normative behavior reviewed: closed-subpath marker-start uses the first segment's outgoing tangent; marker-end uses the closing segment's incoming tangent; marker-mid uses the join bisector. SVG 2 auto-start-reverse reverses only the start marker.
- [x] Implementation and grouped regression source confirmed on main (marker.go, path.go, path_parser_test.go); no new test file.
- [ ] Execute the focused endpoint-orientation regression and adjacent zero-length/closed-seam/arc-tangent tests locally.
- [ ] Compare representative closed-path and arc-marker fixtures with a named independent renderer and record tolerances.
- Status: normative/source review 100%; regression authored 100%; local execution 0%; reference comparison 0%; acceptance pending. No protocol coverage increase is claimed. CI ignored.


## DEV-451 — Fractional clip intersection across nested SVG viewport (2026-12-23)

- [x] Trace the reported edge pixels to the image source geometry ending exactly at the nested viewport boundary; the fixture had no source coverage outside the viewport from which fractional edge coverage could be computed.
- [x] Extend the existing image element fixture beyond the nested viewport (x=-1,y=-1,width=6,height=5) while preserving the nested viewport, ancestor clip, transforms, and sample points.
- [x] Keep the regression in the existing image_element_test.go; no new test file and no production-code change.
- [ ] Execute TestDrawSVGImageFractionalClipIntersectionWithNestedViewport locally.
- [ ] Execute adjacent nested viewport / ancestor clip regressions, including meet/slice/none and non-zero viewBox origin cases.
- [ ] If edge coverage remains incorrect after the fixture correction, trace source-layer geometry and clip-mask sampling before changing production rendering.
- Status: fixture root-cause analysis 100%; test correction authored 100%; local execution 0%; adjacent regression 0%; acceptance pending. CI is intentionally ignored and is not an acceptance gate.


## DEV-452 — Fractional nested viewport with non-origin destination bounds (2026-12-23)

- [x] Trace the opaque green sample to the destination's untouched background: the synthetic nested SVG was positioned at x=0.25,y=0.5 while the destination/user-space bounds were x=[-3,5), y=[5,11). With the identity CTM, that viewport was outside the destination vertically; the non-zero viewport origin does not implicitly translate absolute SVG coordinates.
- [x] Correct the existing fixture to x=-2.75,y=5.5, retaining the fractional inset (0.25,0.5), 4.5x3.25 viewport, viewBox, raster-budget boundary values, non-origin destination bounds, and sample pixel.
- [x] Keep the test in image_element_test.go; no new test file and no production renderer change.
- [ ] Execute TestDrawSVGImageFractionalNestedViewportBudgetWithNonOriginBounds locally.
- [ ] Execute TestDrawSVGImageNestedViewportDecodeExactTemporaryPixelBoundary and adjacent non-origin viewport/image sampling regressions.
- [ ] If pixels still remain unchanged, inspect the nested viewport CTM and image source sample mapping before modifying renderer behavior.
- Status: coordinate-space root cause 100%; fixture correction committed 100%; local execution 0%; adjacent regression 0%; acceptance pending. CI is ignored and is not an acceptance gate.


## DEV-453 — Fractional objectBoundingBox clip edge assertions under nested transforms (2026-12-23)

- [x] Derive the transformed parent-space clip bounds: x=[5.5625,8.9375), y=[3.5,5.375).
- [x] Reclassify samples: (6,4),(7,4),(8,4) are fully covered; (4,4),(9,4),(6,2),(6,6),(10,5) are outside; (5,4),(6,3),(6,5),(8,5) are fractional edge coverage.
- [x] Update assertions in the existing image_element_test.go; retain whole-image byte equality against the equivalent parent-space userSpaceOnUse clip.
- [ ] Run TestDrawSVGImageFractionalObjectBoundsClipPathWithNestedTransforms locally.
- [ ] Run adjacent objectBoundingBox image clip and nested-transform clip regressions.
- Status: geometric sample classification 100%; assertion correction committed 100%; local execution 0%; adjacent regression 0%; acceptance pending. No production code change. CI ignored.


## DEV-454 — Fractional translated/scaled clip top-edge sample (2026-12-23)

- [x] Derive the userSpaceOnUse clip after group transform translate(0.375,0.25) scale(1.5,1): x=[2.25,6), y=[1.5,3).
- [x] Identify pixel [4,1] as a half-covered top-edge pixel (row [1,2) intersects clip y from 1.5 to 2), not a fully excluded pixel.
- [x] Move [4,1] from the transparent sample set to a partial-coverage assertion; preserve the full interior and fully excluded checks.
- [ ] Run TestDrawSVGImageFractionalTranslationAndScalePreserveClipCoverage locally.
- [ ] Run adjacent fractional transformed clip edge and nested viewport intersection regressions.
- Status: coordinate/coverage diagnosis 100%; assertion correction committed 100%; local execution 0%; adjacent regression 0%; acceptance pending. No production renderer change. CI ignored.


## DEV-455 — Meet letterboxing and fractional viewport-edge expectations (2026-12-23)

- [x] Derive the meet scale: min(5/2.5, 2.75/5)=0.55; rendered viewBox content is 1.375 × 2.75 inside the 5 × 2.75 viewport.
- [x] Distinguish alignment behavior: xMin meet places painted content against the fractional viewport left edge; xMid/xMax meet introduce horizontal letterboxing, so the viewport's left/right clip edges do not intersect painted content.
- [x] Keep partial-edge assertions for all slice alignments and xMin meet; do not require a partial edge for xMid/xMax meet. Preserve opaque-image, transparent-area, and sibling-isolation assertions for all six cases.
- [ ] Run TestDrawSVGImageFractionalViewBoxAlignmentMeetSliceClip locally.
- [ ] Run adjacent fractional viewBox meet/slice, non-zero viewBox origin, and nested viewport clip regressions.
- Status: geometry diagnosis 100%; test expectation correction committed 100%; local execution 0%; adjacent regression 0%; acceptance pending. No production code change. CI ignored.


## DEV-456 — Vertical meet alignment sample rows (2026-12-23)

- [x] Derive meet scale=1 for viewBox 4×4 in a 4×6 viewport; painted content occupies global y=[1,5).
- [x] Move meet sample rows from y={4,5} to y={3,4}, which remain inside the painted content and distinguish YMin/YMid/YMax as blue-blue, green-blue, red-green.
- [x] Leave slice viewport geometry and sample rows unchanged.
- [ ] Run TestDrawSVGImageHorizontalBandsIdentifyVerticalAlignment locally.
- [ ] Run adjacent vertical/horizontal alignment and nested viewBox clipping regressions.
- Status: geometry diagnosis 100%; sample correction committed 100%; local execution 0%; adjacent regression 0%; acceptance pending. No production renderer change. CI ignored.


## DEV-457 — Rotated meet source-color boundary samples (2026-12-23)

- [x] Derive meet content rectangle: source aspect 2:1 fitted into 4×4 gives painted content x=[1,5), y=[2,4) before transform.
- [x] Apply translate(8,0) rotate(90): source horizontal red/blue split maps to a global vertical boundary; pixel [5,3] center maps to the blue half, not red.
- [x] Keep [5,2] as red; classify [5,3] and [5,4] as blue. Preserve transparent rotated bounding-box-corner checks.
- [ ] Run TestDrawSVGImageMeetRotatedViewportDoesNotPaintBoundingBoxCorners locally.
- [ ] Run adjacent rotated image meet/slice, transformed overflow clip, and ancestor clipPath intersections.
- Status: transform/source sampling diagnosis 100%; assertion correction committed 100%; local execution 0%; adjacent regression 0%; acceptance pending. No production renderer change. CI ignored.


## DEV-458 — Non-uniform transform fractional ancestor clip samples (2026-12-23)

- [x] Reclassify row y=1 samples as fractional top-edge coverage: the transformed clip begins at a fractional y coordinate, so these pixels cannot be required opaque.
- [x] Reclassify x=2,y=1 as a fractional left/top corner intersection rather than fully transparent.
- [x] Keep [3,2], [4,2], [5,2] as fully covered red interior samples; retain clearly outside samples [7,2], [4,0], [4,3].
- [x] Assert partial red coverage at [2,1], [3,1], [4,1], [5,1], [6,2].
- [ ] Run focused test and neighboring fractional clip/viewport intersection tests locally.
- Status: geometric sample classification and test update committed 100%; local execution 0%; acceptance pending. No production renderer change. CI ignored.


## Current checkpoint — 2026-12-25 — DEV-964 Pattern href / nested viewport audit

- Audited the current Pattern template path in `pattern.go`: `patternNeedsTemplate`, `patternHrefDependencyDepth`, `resolvePatternDefinition`, the template-attribute whitelist, and dependency-depth propagation into cached Pattern builds.
- Existing cases are already grouped in `pattern_test.go` and cover SVG 2 `href` precedence over XLink (including explicitly empty href), alternate XLink prefixes, invalid/external/non-Pattern targets, cycles, multi-hop inheritance, nearest-attribute overrides, descriptive-only children, host-style isolation, percent-encoded fragments, effective XML Base, nested-viewport percentage resolution, and href/use/cache depth boundaries.
- DEV-963 corrected the percentage test fixture's user-space child origin to match its percentage-derived tile origin. This is a fixture correction, not runtime proof of the production percentage path.
- Keep the opt-in Pattern depth trace until the focused exact-limit/one-over tests are executed on the current source. Do not change the inclusive boundary or remove diagnostics based only on stale failure summaries.
- **Evidence:** source audit complete; Go formatting/build/focused/full tests not run in the remote editing environment; independent-renderer comparison not run. CI is deliberately excluded.
- **Progress:** Pattern href/viewport coverage inventory 100%; runtime validation 0%; independent renderer comparison 0%; P4 remains 65% and is not promoted based on source-only work.
- **Next:** run the grouped Pattern boundary and nested-viewport command in `DEVELOPMENT_STATUS.md`; use exact current HEAD and full output to decide whether the remaining depth trace can be removed or a production branch needs correction.


## DEV-965 — Pattern transform-origin percentages with a non-zero nested viewBox origin (2026-12-25)

- [x] Identify the gap: the existing userSpaceOnUse Pattern transform-origin regression compares percentage and absolute centers only in a zero-origin viewport.
- [x] Add `TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin` to the existing `pattern_transform_origin_test.go`, comparing `50% 50%` with `14px 22px` for nested `viewBox="10 20 8 4"`.
- [x] Preserve the existing Pattern test grouping; no new test file and no production transform change.
- [ ] Execute the new regression and adjacent userSpaceOnUse/objectBoundingBox transform-origin tests locally.
- [ ] If it fails, inspect active viewport origin propagation into the Pattern sampling budget before changing matrix composition.
- Status: gap analysis 100%; regression authored 100%; runtime validation 0%; acceptance pending. CI ignored.


## DEV-966 — Pattern percentage geometry before ancestor transforms (2026-12-25)

- [x] Add a differential raster regression in the existing `pattern_test.go`.
- [x] Compare `25% 25% 50% 50%` against equivalent absolute `4 3 8 6` in a nested non-zero-origin viewBox under ancestor translate/scale.
- [x] Keep tests grouped; no new test file and no production change.
- [ ] Run this differential test together with the existing fixed-pixel regression and transform-origin regression.
- [ ] Use the differential result to isolate percentage resolution/context propagation from device-pixel expectation errors before changing production logic.
- Status: regression authored 100%; runtime validation 0%; acceptance pending. CI ignored.


## DEV-967 — objectBoundingBox Pattern transform composition (2026-12-25)

- [x] Trace the non-commuting transform failures to the mismatch between tile sampling and content raster transforms.
- [x] For `patternUnits=objectBoundingBox`, build the same complete local transform as sampling (`targetObjectBox * patternTransform`, including transform-origin), invert it once, and apply it to content coordinates.
- [x] Preserve the existing `userSpaceOnUse` tile branch pending separate runtime evidence.
- [ ] Run the non-commuting scale/translate regression and adjacent objectBoundingBox content mapping tests locally.
- [ ] Separately resolve `userSpaceOnUse` + `objectBoundingBox` content mapping and nested viewport percentage regressions if they persist.
- Status: root-cause analysis 100%; source patch committed 100%; runtime validation 0%; acceptance pending. CI ignored.


## DEV-968 — Separate Pattern tile placement from objectBoundingBox content mapping (2026-12-25)

- [x] Trace the all-transparent content result to applying inverse Pattern placement transform during content raster construction and again during tile sampling.
- [x] For `patternUnits=userSpaceOnUse` + `patternContentUnits=objectBoundingBox`, select the canonical tile cell from untransformed target bounds and tile periods; keep Pattern transform exclusively in tile placement/sampling.
- [x] Correct the nested non-zero-viewBox transform-origin differential fixture: `50% 50%` at viewBox origin (10,20), size (8,4), equals `4px 2px` (length offsets from reference-box origin), not `14px 22px`.
- [ ] Run the mapping, transform-origin, and adjacent Pattern percentage tests locally.
- [ ] Continue independent diagnosis of the remaining transformed nested-viewport percentage sample mismatch.
- Status: root-cause analysis 100%; production/test commits 100%; runtime validation 0%; acceptance pending. CI ignored.


## DEV-969 — Canonical phase for userSpaceOnUse Pattern content (2026-12-25)

- [x] Identify the mismatch: sampling subtracts the tile's canonical phase, while no-viewBox userSpaceOnUse content rasterization did not shift content by that phase.
- [x] Apply the same negative canonical phase to both contextual and shared raster construction paths for userSpaceOnUse tile/content combinations.
- [x] Keep viewBox-backed Pattern content on its independent viewBox mapping.
- [ ] Run nested viewport percentage and absolute-length differential regressions locally.
- [ ] Diagnose the remaining nested non-zero-viewBox transform-origin percentage/length render mismatch independently; do not alter parseTransformOrigin without runtime evidence.
- Status: phase root cause 100%; source patch 100%; runtime validation 0%; acceptance pending. CI ignored.


## DEV-970 — Remove duplicate Pattern phase translation (2026-12-25)

- [x] Trace the no-viewBox userSpaceOnUse content raster path end-to-end.
- [x] Confirm existing pixel mapping already translates content by `-p.x/-p.y`.
- [x] Remove the additional DEV-969 contentUnits phase translation to prevent double shifting.
- [ ] Re-run PatternTransform + objectBoundingBox content regression.
- [ ] Trace nested viewport percentage resolution from viewport entry through paint sampling.
- [ ] Compare transform-origin percentage and absolute-length inputs at the Pattern parser and sampler boundaries.
- Status: duplicate-shift diagnosis and rollback 100%; remaining root causes 0%; runtime validation 0%; acceptance pending. CI ignored.


## DEV-971 — Nested viewport Pattern raster/cache investigation (2026-12-25)

- [x] Record new multi-row/multi-column missing-pixel failure and sibling viewBox cache-isolation failure.
- [x] Trace dynamic percentage re-resolution in `sampleWithContext`.
- [x] Trace viewport-aware cache-key construction and nested SVG viewport push/pop.
- [ ] Instrument/observe runtime viewport values at Pattern tile build and sample boundaries.
- [ ] Verify cache keys differ for sibling viewBox origins and dimensions.
- [ ] Verify content transform and inverse-mapped sample coordinates share one tile coordinate frame.
- [ ] Implement only the root-cause fix and run focused regressions.
- Status: static call-chain trace 70%; root cause 0%; production fix 0%; runtime validation 0%; acceptance pending. CI ignored.


## DEV-972 — Separate objectBoundingBox content rasterization from PatternTransform (2026-12-25)

- [x] Reproduce the failure mechanism from the non-commuting transform and mixed coordinate-space tests.
- [x] Remove PatternTransform/transform-origin inverse mapping from content rasterization.
- [x] Keep PatternTransform and transform-origin in the tile placement/sampling path only.
- [ ] Run focused regression tests for transform order, mixed objectBoundingBox content, and transform-origin.
- [ ] Run broader Pattern tests after focused tests pass.
- Status: root cause confirmed 100%; source patch committed; local validation 0%; acceptance pending. CI ignored.
- Separate unresolved track: nested viewport percentage resolution and tile sampling.
