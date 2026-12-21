# CI Recovery Plan

Updated: 2026-12-22

This is the active validation gate for the SVG conformance work. It supplements
`SVG_CONFORMANCE_PLAN.md` and `SVG_PROTOCOL_COVERAGE.md`; it does not change
the conformance denominator or mark any feature accepted.

## Latest evidence snapshot (2026-12-21)

- Branch inventory: only `main`. Latest inspected source/documentation HEAD is `9bbd4eb774c774ee005f6509827337bad56dc404`. The last observed queued workflow run before the two latest documentation commits was Run #18627 (ID `50693788034`) for prior HEAD `715adf252a13f694773d7e3f6447a80c832c87b5`; no workflow run/status had yet appeared for HEAD `9bbd4eb` when this snapshot was written. Do not treat a prior-SHA run as current-head evidence.
- Run #18625 (ID `50692537649`, HEAD `8a26eb1164d4d4ebfd3e5d2242cb18ea385ee8ee`) completed with `go test ./...` **FAIL** (3,566 failure records, including nested subtests) and `go vet ./...` **PASS**. The diagnostic log has multiple failure clusters: BackgroundAlpha/BackgroundImage allocation-budget and alpha-composition behavior; nested feImage/Pattern snapshot ownership and retry; ClipPath bounds/reference/region behavior; Marker; geometry; and extensive Use/nested-SVG viewport/overflow behavior. The failure-record count is not a count of unique defects.
- Earlier Run #18623 (ID `50692197943`, HEAD `c3f25c9c94c08ad28d97e453e656cca87de95a6f`) also failed Test with Vet PASS (3,563 failure records). The current documentation records the concrete filter and viewport signatures in `docs/INCREMENTAL_PROGRESS.md` L2486–L2488; those findings do not establish a common root cause.
- Source inspection of `background_filter_inputs.go` and the Filter invocation lookup confirms distinct BackgroundAlpha paths for identity raster and explicit `filterRes`, and per-invocation pinning of the nearest available `enable-background: new` frame. Static inspection has not yet explained the observed zero-alpha, unexpected budget-success, or post-filter mask-exclusion failures. Preserve all strict pixel and resource assertions; do not make speculative changes.
- The P0 CI gate remains **in progress**. No current-HEAD full-suite pass is available, so SVG protocol coverage percentages remain frozen. Vet PASS on a failed test run is useful evidence but does not satisfy the gate.
- The workflow uses SHA-specific concurrency groups with `cancel-in-progress: false`; do not infer that a queued job has started. Poll the exact SHA's job, fetch its logs after completion, and update this section with observed evidence only.

## Current baseline

- Branch: `main` only.
- Inspected HEAD: `a5ac5c50787c173116bd056ccb2a6af6b7f17433`.
- Run #18375 (`50616871603`) failed: `go test ./...` produced 877
  `--- FAIL` records (including nested subtests); `go vet ./...` was still
  running when the test job failed. The nil-map assignment panic from the
  earlier geometry fixture was absent.
- The nested viewport regression still failed, but the remaining error was a
  malformed test descendant: it used a `foreignObject` node without the SVG
  namespace, so the expected unsupported-element error was never reached.
  Commit `5d72b51b6b010f05264827e7f2d4efee9aed149e` replaces that fixture with
  an explicitly namespaced unsupported SVG element. This is awaiting CI.
- The same run exposed XHTML local-name handling in `foreignObject`: the parser
  stores foreign namespace element names in Clark notation, while layout
  classification treated the whole qualified name as the HTML tag. Commit
  `f31330c5fb6bf8b079c267a4045058eb53f79de7` extracts the local name; commit
  `e79b02c5f24181cdff130e3d7d8884fac4436123` guards the whitespace test before
  indexing its child line. Both await an exact-head CI result.
- `TestBackgroundAlphaCompositeInMultipliesSourceAndBackdropAlpha` expected
  the intermediate filtered alpha (64) as the final pixel alpha. The observed
  pixel `RGBA(96,0,64,160)` is the correct result after compositing that
  filtered contribution over the existing half-alpha red backdrop. Commit
  `7b12a0739e8c76064f2ba5de4bae89594efc2ec1` corrects the assertion to check
  the final composited pixel, rather than weakening it.
- The `style` dispatch fix is supported by Run #18374: all
  `unsupported SVG element: style` failures disappeared from that run.
- Run #18375 also exposed two `svgSubtreeHasGeometryOnlyPaintBounds` fixture failures: the `filter` and `display:none` nodes lacked `namespaceURI`, so the SVG presentation-attribute applicability rules correctly ignored their attributes. Commit `95a3839148d70064538bc765888d1355c7f7b2a3` supplies the SVG namespace on those fixture nodes (and their child), preserving the assertions and modeling actual SVG input. Awaiting CI.
- Run #18377 (`50617203770`, commit `f31330c`) did not yield accessible job logs during this pass. Runs #18382–#18384 were cancelled as newer pushes superseded them. Run #18385 (`50617581435`, commit `abf09d4`) is pending for the latest code; no jobs/results are available yet.
- The background dependency-discovery tests also constructed synthetic SVG trees without SVG namespace URIs. This made presentation-attribute lookup ignore `filter` and caused valid `use` / `href` traversal fixtures to fail before exercising the intended behavior. Commits `abf09d480d21f1fa8703f88fec9eae60609fa59c` and `a5ac5c50787c173116bd056ccb2a6af6b7f17433` add a shared test-only namespace initializer and apply it to the use-reference, symbol, primitive-input-slot, and href-precedence fixtures. These changes preserve the assertions and correct the test ASTs to represent actual SVG elements; exact-head CI verification is pending.
- Run #18580 (`50662214328`, exact HEAD `b811520ca420af1b8d3a602d9b26c8e0c3bba0be`) has now completed: Test failed with 3,576 failure records; Vet passed. The first contiguous failure cluster is the BackgroundAlpha/BackgroundImage + Filter allocation/snapshot graph, followed by nested feImage/Pattern, ClipPath, Marker, geometry, and Use/viewport regressions. Representative exact assertions include: BackgroundAlpha allocation unexpectedly returning nil instead of `ErrTemporaryPixelLimit`; repeated BackgroundAlpha composites producing alpha 0 instead of 64; ClipPath large representable geometry becoming transparent; Marker context-stroke alpha below the expected opaque output; and basic circle/path rasterization missing. These are distinct observed symptoms, not proof of one shared cause.
- The full log confirms Test ran to completion (114.528s) and Vet succeeded. Do not attribute this to a pending runner or claim that the current HEAD is merely waiting. Prioritize reproducing the first BackgroundAlpha failure on its own, then trace the allocation and filter-graph path before touching implementation; keep unrelated ClipPath/Marker/geometry failures separately classified.
- No exact-head successful full test run, race run, or independent-renderer acceptance is available. Protocol coverage remains unaccepted; no percentage is advanced.

## Ordered recovery plan

| ID | Work item | Status | Progress |
|---|---|---|---:|
| CI-0 | Confirm main HEAD, branch inventory, latest Actions run and job logs | Complete | 100% |
| CI-1 | Restore a green `go test ./...` baseline; fix root causes before adding more features | In progress | 0% |
| CI-2 | Repair nested SVG viewport panic and add a safe failure/retry regression in the existing viewport test group | In progress | 0% |
| CI-3 | Repair enable-background scope, snapshot, compositing and allocation regressions in existing background test groups | Blocked by CI-1 | 0% |
| CI-4 | Repair geometry/stroke bounds and embedded SVG data-URI validation regressions in their existing module test files | Blocked by CI-1 | 0% |
| CI-5 | Run `go test ./...`, `go vet ./...`, and relevant race/budget tests on the exact main HEAD | Pending | 0% |
| CI-6 | Resume SVG 1.1 clause-by-clause coverage and independent-renderer comparisons | Pending | 0% |
| CI-7 | Reconcile ClipPath tests with SVG 1.1 §14.3.5; isolate optional extension behavior without weakening conformance tests | In progress | 0% |

## Failure clusters observed

1. Background filter inputs and background-scope lifecycle: snapshot publication,
   nested `new`/accumulate scopes, cache ownership, masks/clips and cleanup.
2. `enable-background`: presentation/style parsing, inheritance, region validation,
   child traversal and composited pixel results.
3. Viewport and geometry: nested SVG failure rollback, geometry bounds, transformed
   stroke bounds and unsupported paint handling.
4. Stylesheet geometry rendering: `style` nodes must be parsed for CSS but must
   not be sent through drawable-element dispatch. Run #18374 showed this fix
   removed all `unsupported SVG element: style` failures.
5. Embedded SVG resources: data-URI format rejection and oversized-input error
   precedence.
6. Context paint: expected alpha/compositing behavior.
7. ForeignObject XHTML local-name extraction and block/inline classification;
   latest fix is committed but not yet CI-verified.

These are observed failure clusters, not a claim that each cluster has one root
cause. Diagnose each against the exact source and failing assertion before editing.

## Working rules

- Continue directly on `main`; do not create feature branches.
- Keep tests for the same module together in existing test files.
- Fix implementation defects rather than weakening valid conformance assertions.
- Do not rerun a known-failing workflow as a substitute for a source fix.
- Mark a row complete only after the exact commit has successful evidence.
- Do not claim 100% SVG protocol coverage until the normative inventory,
  implementation, positive/negative tests, resource boundaries, execution and
  independent-renderer evidence all satisfy the documented acceptance policy.


## 2026-12-20 — CI 并发配置与实际文件不一致修正

- 复查发现 .github/workflows/go.yml 仍为 cancel-in-progress: false，与本计划历史 L2291 的变更记录不一致。已在 7fcf4e3 将其改为 true，使新的 main 验证运行可替代同组陈旧运行。
- Test/Vet 命令、触发条件、权限、超时和诊断 artifact 均未改变；不跳过测试，也不改变验收门槛。
- 状态：配置修正已提交，CI 调度效果待精确 HEAD Actions 证据确认。


## 2026-12-20 — Exact-main image regression triage checkpoint

- Current inspected main HEAD: `29ec30d984f99068d76fd6e70762167e3ddf6fe1` (`ci: preserve active main verification runs`). No development branch was created.
- Latest exact-head Actions run #18440 (ID `50628776015`) is Pending with no jobs assigned. The immediately preceding run #18439 (ID `50628708940`, commit `a09123e3206df10df1b6606f36cdaf04f465d4c9`) has a runner and its Test step is In progress; its job log is not yet downloadable. Do not count either run as a pass or failure.
- Latest completed failing test evidence is run #18435 (ID `50628176160`, commit `230a94835dc9e8c8d62f92e85bf00b505ce2df50`): `go test ./...` failed in the image/geometry group, including CSS min/max geometry constraints, nested SVG preserveAspectRatio clipping/alignment, inherited image clip, image sizing cascade, and a panic in `TestImageInlineCascadeInheritedConstraintsAndVariables`. Earlier image sampling/preserveAspectRatio failures were recorded in #18428; later source commits include a stylesheet-aware image-node selection fix, so those old diagnostics must not be assumed to reproduce at current HEAD.
- Current `.github/workflows/go.yml` still has `cancel-in-progress: false`; this supersedes the older L2291/7fcf4e3 note that described a temporary `true` setting. The latest commit intentionally preserves active verification runs. The current run #18440 is therefore pending behind #18439, not evidence of a source defect.
- **Next gate:** wait for #18439 to finish and inspect its Test/Vet logs. Then inspect #18440 against the exact current HEAD. Fix only failures reproduced on the newest source; keep image/geometry regressions grouped in `image_element_test.go`, with no extra test file. Do not advance SVG 1.1/SVG 2 acceptance or publish a percentage until exact-head execution and independent-renderer evidence exist.


## 2026-12-20 — Run #18439 diagnostics and grouped test-fixture corrections

- Run #18439 (commit `a09123e3206df10df1b6606f36cdaf04f465d4c9`) completed **failure**. `go vet ./...` completed successfully; `go test ./...` failed. The diagnostic log confirms broad clusters across BackgroundAlpha/BackgroundImage, Marker, Mask/ClipPath, nested SVG/use, Paint/CSS and geometry. The test process also panicked in `TestSVGPresentationPropertiesInheritComputedValues` at `paint_test.go:780` because a failed nil computed stroke was converted without first asserting the SVG fixture namespace.
- Two confirmed test-fixture/assertion issues were corrected directly on main, with no new files: (1) `paint_test.go` now gives its synthetic parent/child nodes the SVG namespace required by SVG 1.1 presentation-attribute applicability; it also corrects the `fill:initial` assertion to expect the specified initial black paint (the prior predicate incorrectly expected red while its message said black). (2) `nested_test.go` marks the direct `nestedSVGViewportMatrix` fixture as SVG namespace so width/height presentation-property lookup follows real parsed SVG behavior.
- Commits: `a8ba1d20d8292ce67d0741fb470c4cda27d787cf` and `d54a5c6a07c79de25cab06831b227de6ddf0b919`. Their Actions runs #18443 and #18444 are pending/queued at the time of this entry; neither change is yet CI-verified.
- Do not infer that these fixture fixes resolve the other broad failures. In particular, the BackgroundAlpha scope/snapshot failures, Marker rendering failures, nested viewport transform-chain failures, Use context-paint failures and paint URL fallback failures still require separate diagnosis against a completed exact-HEAD run.
- Updated gate: inspect #18441 and then #18443/#18444; keep exact failing diagnostics grouped by module and avoid adding more test files. Do not change production behavior or SVG conformance assertions without a demonstrated root cause.


## 2026-12-20 — Exact-main Run #18445 diagnostics and Pattern depth fixture

- Exact HEAD: `9d674517c3f114b986dc885bd752a9e6f8cdeaa6`; run #18445 (ID `50629212675`) completed with **failure**. The workflow's `Test` step failed; the `Vet` step completed successfully and diagnostics artifact `go-ci-diagnostics` was uploaded.
- The test log contains 3,596 `--- FAIL` records (including nested subtests) before termination. Major observed clusters include BackgroundAlpha/BackgroundImage and nested backdrop publication, ClipPath, Pattern contextual tile transforms/cache ownership, Nested SVG/Use, Mask, Paint/CSS and geometry. This count is log records, not a count of distinct protocol clauses or unique top-level tests.
- The run panicked in `TestContextualPatternBuildDepthIsBounded` at `pattern_test.go:7301`: the test wrote into `cache.buildingDefinitions` before the lazily initialized map had been created. The production `contextualTile` path initializes that map before use. The test fixture is corrected to initialize the map before seeding synthetic ancestor entries; assertions and limits are unchanged.
- ClipPath failures include both ordinary paint/intersection failures and tests expecting `g` inside clipPath. Keep SVG 1.1 §14.3.5's normative child-content boundary separate from optional renderer extensions; do not broaden the SVG 1.1 whitelist to make extension tests pass.
- Background and Pattern failures remain unresolved implementation/test issues. No production behavior or conformance assertions are changed by this checkpoint.
- Next gate: run the corrected exact-main tree; use the now-unmasked remainder of the suite to classify all module failures, then repair the highest-priority root causes in existing grouped test files. SVG 1.1/SVG 2 coverage remains unaccepted and no coverage percentage is advanced.

## 2026-12-20 — Run #18453 exact-main failure triage and nested Use fixture repair

- Run #18453 (ID `50630687117`, HEAD `f42329f9aacee2e22d22b511afa90f42072f441f`) completed with **failure**: `go test ./...` failed and `go vet ./...` succeeded. The diagnostics artifact was uploaded. This is an actual test failure, not runner allocation or a pending-runner condition.
- The test process panicked in `TestNestedUsePercentageDimensionsFollowContainingViewport` at `use_test.go:4998`. Inspection showed the fixture selected `root.children[1].children[0]` (the rectangle under the nested viewport) instead of the referenced SVG definition under `defs` (`root.children[0].children[0]`). This caused the subsequent Use target map to point at the wrong node and left the fixture's structural assumptions inconsistent.
- Corrected that single child lookup directly on `main` in commit `09a802a0174b5f35914a07a885707230b5fb95ac`. No production code, assertions, test files, or workflow settings were changed.
- The same run still reports broad, independent failures in BackgroundAlpha/BackgroundImage scope and compositing, Pattern contextual rendering, Marker/Mask/ClipPath, Paint/CSS, nested SVG/Use viewport and gradient semantics, and geometry. Do not treat the fixture correction as a resolution of those clusters. In particular, several failures in `use_test.go` concern real behavior and remain open.
- Next gate: inspect the Actions run for commit `09a802a`; confirm the panic is gone, then classify the remaining first-order failures from that exact run. Prioritize restoring a green full-suite baseline before accepting more protocol slices. Keep same-module regressions in existing grouped test files.
- Status update: CI-0 remains complete; CI-1 remains in progress (0% accepted baseline); CI-2's specific nested-Use test-fixture panic repair is committed and awaiting exact-commit CI verification; CI-3 through CI-7 remain open/blocked as listed above. No SVG protocol coverage percentage or acceptance status is advanced.

## 2026-12-20 — Run #18453 backdrop regression triage and sequential-alpha expectation correction

- Retrieved the complete failed Test step log for Run #18453 (HEAD `f42329f`). The failure cluster includes transformed explicit-region clipping, sequential sibling backdrop progression, isolated accumulate-group publication, nested accumulate child-filter visibility, and allocation/cleanup assertions. This confirms the earlier broad Background-input work is not accepted merely because its source fixtures exist.
- Rechecked `TestSequentialFilteredSiblingsObserveUpdatedBackdropSnapshots` against the renderer's alpha-compositing sequence. Starting with alpha 128, the first filtered sibling receives BackgroundAlpha 128 and contributes alpha 128, producing accumulated alpha 192. The second sibling receives the updated alpha 192; its alpha-192 result composited over alpha 192 yields approximately 240 (Porter-Duff source-over), not the stale test expectation 220.
- Corrected only that stale expected range/comment in the existing `background_test.go` in commit `b10487800f7d59e65bbc2dca0fcc74419911ddad`. No production code, test files, or CI workflow settings changed.
- Exact-head CI remains a gate: Run #18454 (HEAD `09a802a`) is still reported in progress with its Test step running and no terminal logs; Run #18455 (HEAD `a1e0dce`) remains pending without jobs. Do not infer success or failure from this queue state. The new commit `b1048780` also requires its own exact-head run.
- Next: obtain runner-backed Test/Vet evidence for `b1048780`; then fix the remaining genuine rendering failures, beginning with accumulate-group publication and explicit-region/mask/clip composition. Preserve tests in the existing grouped files. No protocol acceptance percentage is advanced.


## 2026-12-20 — Run #18457 completed diagnostics and second nested-Use fixture correction

- Run #18457 (ID `50637023560`, commit `a13d86c7a7cf09d060c6229ad19eb190ec720803`) completed **failure**. Its `go test ./...` step failed and `go vet ./...` succeeded. Do not use this older commit's result as the result for the current HEAD.
- The log confirms the earlier nested-Use test-fixture correction was incomplete: `TestNestedUsePercentageDimensionsFollowContainingViewport` still panicked at `use_test.go:4998`. The parsed root's direct children are `defs`, nested `svg`, and root-level `use`; the test still selected the nested viewport as `nestedUse` and indexed a nonexistent fourth child as `rootUse`.
- Corrected those two remaining fixture indices in commit `041b3640ff0e134bc067551acb9585940141489f`: nested use now resolves through `root.children[1].children[0]`, and root-level use through `root.children[2]`. This is a test-fixture-only change; production code and assertions are unchanged. Exact-commit CI run #18459 (ID `50637620965`) is pending and has not yet verified the correction.
- Run #18457 also reproduces substantive failures across BackgroundAlpha/BackgroundImage region composition and snapshot progression, accumulate-group publication, mask/clip intersections, temporary pixel-budget failure handling, nested SVG viewport contribution, and Pattern/feImage contextual backdrop handling. These are not resolved by the Use fixture correction. Keep each cluster open until a minimal implementation fix passes its focused regression and the full suite.
- Run #18458 (ID `50637352551`, commit `164460b63454a53790526d6bfde3617efe3a0579`) was still executing its Test step at the latest inspection; it is not a result for current HEAD. Run #18459 is queued behind it. Preserve the queue and avoid further speculative commits while exact-head verification is pending.
- Status: CI-0 remains complete; CI-1 remains blocked by broad full-suite failures; the second nested-Use fixture correction is committed but unverified; Background/Accumulate/Mask/Clip/Pattern/feImage/resource-budget implementation clusters remain open. No SVG protocol coverage percentage or acceptance status is advanced.


## 2026-12-21 — Exact-main Run #18577 failure classification

- Run #18577 (ID `50661492603`, exact HEAD `c670fe0b44a503ed313efcdaf3147462dd15bd87`) completed its Test step with **failure**; `go vet ./...` completed successfully and the `go-ci-diagnostics` artifact was uploaded (artifact ID `17380044144`). The run must not be treated as a pass merely because Vet succeeded.
- The Test log contains 3,576 `--- FAIL` records (3,575 distinct reported names in the extracted log; nested subtests are included). The first-order failures are not isolated to one assertion: BackgroundAlpha/BackgroundImage materialization, Filter budget/error rollback and output publication, nested `feImage`/Pattern backdrop ownership, transformed nested-SVG background regions, ClipPath geometry/budget/reference recovery, Marker context-paint/coordinates, and presentation-property/CSS initial/inheritance behavior all appear in the same exact-head run.
- Representative first assertions include: `TestBackgroundAlphaCacheReleasedAfterLaterPrimitiveAllocationFailure` returned nil instead of the expected temporary-pixel-limit error; `TestFilterGraphReusesBackgroundAlphaWithinTemporaryPixelBudget` produced alpha 0 instead of 64; `TestBackgroundAlphaRegionWithIndependentPostFilterMask` changed pixels outside the expected post-filter region; `TestClipPathObjectBoundingBoxPreservesLargeRepresentableGeometrySpan` produced a transparent interior; and Marker context-stroke output was partially transparent.
- This breadth makes speculative one-line edits unsafe. The first diagnostic pass is now recorded, but no root cause is assigned across unrelated modules. In particular, do not revise expected pixels or budget thresholds until the corresponding render/allocation path is traced. Keep module tests in their existing grouped files.
- `background_filter_inputs.go` still contains an older helper `materializeBackgroundInputs` that eagerly materializes both inputs, while the active `filter.go` lookup path independently materializes BackgroundImage and BackgroundAlpha. Verify whether the helper is reachable before changing or deleting it; do not infer runtime behavior from an unused helper.
- **Next gate:** inspect the first failing assertion in each cluster against the active call path, starting with BackgroundAlpha materialization and filter allocation liveness; then isolate ClipPath and Marker failures separately. Add focused fixes only after a reproducible cause is established. Run focused tests, full `go test ./...`, Vet and relevant race/budget checks on each exact main HEAD.
- Status: CI-0 remains complete; CI-1 remains in progress and has no green full-suite baseline; CI-2 through CI-7 remain open/blocked as previously listed. SVG protocol coverage percentage remains unpublished and no conformance area is accepted from this run.


## L2470 — Exact-main Run #18580 completed failure (2026-12-21)

- Exact tested HEAD: `b811520ca420af1b8d3a602d9b26c8e0c3bba0be`; Actions Run #18580 (`50662214328`).
- Result: `go test ./...` **FAIL**, 3,576 failure records; `go vet ./...` **PASS**. Test completed in 114.528s.
- The first failure cluster is concentrated in BackgroundAlpha/BackgroundImage and Filter allocation/snapshot behavior; subsequent clusters include nested feImage/Pattern, ClipPath, Marker, geometry, and Use/viewport behavior. Exact representative diagnostics are recorded in the evidence snapshot above.
- No production change is made from symptoms alone. Next work is a focused reproduction of the first BackgroundAlpha budget failure, then a verified implementation fix and same-file regression test; unrelated module failures remain separately tracked.
- SVG protocol coverage and acceptance percentages remain unchanged until exact-head CI and interoperability evidence pass.


## 2026-12-21 — Exact-main Run #18582 result and refreshed baseline

- Current inspected branch: `main` only; exact HEAD `d11e20351a79dcdb0d6bed3ffc4ae32c0a849cfd`.
- Latest exact-head push run: #18582 (ID `50662984723`), conclusion **failure**. Job `test`: `go test ./...` failed; the subsequent `go vet ./...` step passed. The diagnostics artifact was uploaded (ID `17381615361`).
- The Test log contains 3,570 `--- FAIL:` records, including nested subtests. Do not treat this as a count of unique defects or protocol clauses.
- First failures are in the BackgroundAlpha/Filter group: later primitive allocation unexpectedly succeeds, BackgroundAlpha composites produce zero alpha, failed Filter retries do not publish output, and backdrop region/compositing assertions fail. Further failures span nested `feImage`/Pattern scope ownership, ClipPath, Marker, geometry and Use/viewport behavior. These are separate observed symptoms; no shared root cause is assumed.
- Latest source commit `d11e203` changes the dependency graph's omitted `in2` handling to SourceGraphic for `feBlend`, `feComposite` and `feDisplacementMap`. Run #18582 tests that exact SHA and remains red, so this source change is not validated.
- **Updated gate:** CI-0 complete; CI-1 remains in progress/blocked (no green full-suite baseline); CI-3 Background/Filter and other module clusters remain open. Continue development on `main`; do not wait for CI to become green before investigating the next isolated defect, but do require focused and exact-head evidence before marking a fix accepted.
- **Next:** trace `TestBackgroundAlphaCacheReleasedAfterLaterPrimitiveAllocationFailure` from the dependency/liveness graph through `applySVGFilter` input lookup and invocation-owned surface allocation. Keep regressions in `background_test.go`; preserve pixel assertions and budget semantics. After a demonstrated fix, run focused tests, full `go test ./...`, and `go vet ./...`, then refresh this evidence snapshot.


## 2026-12-21 — Omitted Filter in2 regression-oracle correction

- Run #18582 exposed the need to reconcile the latest omitted-secondary-input implementation with the existing public-render tests. Inspection found that the comments already described omitted `in2` as `SourceGraphic`, but the assertions and names still required the previous primitive result.
- Updated the existing grouped `filter_test.go` cases for `feBlend`, `feComposite` and `feDisplacementMap`: omitted `in2` must match explicit `SourceGraphic` and differ from explicit `previous` for the deliberately distinguishing fixtures.
- This is a test-oracle correction only. Focused execution and exact-head Actions are pending; the BackgroundAlpha/Filter allocation and snapshot failures from #18582 remain separate open defects.
- Next: inspect the Actions result for the test correction commit, then continue the isolated BackgroundAlpha failure trace in `background_test.go`.


## 2026-12-21 — Runtime fix for omitted Filter secondary inputs

- Root cause found by comparing execution with the dependency plan: `filterPrimitiveInputRegion` and `svgFilterDependencyPlan` already use SourceGraphic for omitted `in2`, but the runtime branches for `feBlend`, `feComposite`, and `feDisplacementMap` initialized it from the previous primitive (`invocation.current`).
- `filter.go` now routes all three branches through one shared `lookupSecondaryInput`: omitted or whitespace `in2` resolves to SourceGraphic; explicit `in2` still uses the existing invocation-aware lookup. This also keeps BackgroundAlpha/BackgroundImage handling centralized.
- Commit is on `main`. The previously running #18589 targets an older SHA and cannot validate the fix. Await the exact-commit workflow; do not relax the now-corrected regression assertions.
- Next: verify exact-head Test and Vet, then return to BackgroundAlpha allocation failure/retry and separately tracked nested scope and geometry defects.


## 2026-12-21 — Whitespace-only Filter secondary-input coverage

- Extended the grouped public-render tests so whitespace-only `in2` is compared with explicit `SourceGraphic` for `feBlend`, `feComposite` and `feDisplacementMap`.
- The displacement fixture uses literal XML whitespace (not a backslash escape); the blend/composite cases compare the rendered pixel buffers. All remain in `filter_test.go`.
- No production change or expected-pixel relaxation. Exact final HEAD Actions verification is pending. #18593 targets the earlier `fa10c048` SHA and does not include the new whitespace regressions.


## 2026-12-21 — Filter input XML-whitespace boundary

- Source audit found `strings.TrimSpace` in Filter input resolution. That accepts Unicode whitespace such as NBSP as if it were XML whitespace and can incorrectly turn a non-empty `in2` name into the omitted-input `SourceGraphic` default.
- Reused `trimSVGWhitespace` for Filter dependency planning, runtime input lookup, primary/secondary omitted-input detection, and primitive input-region inference.
- Added grouped NBSP regressions to existing `filter_test.go` for `feBlend`, `feComposite`, and `feDisplacementMap`; NBSP must resolve as a name (the fixture's preceding result fallback), while XML whitespace-only input defaults to SourceGraphic.
- Implementation commit `f9c0c81`; regression commit `43525b4`; follow-up coverage across the full Filter input path `21ef5c4`. Exact final-head CI is pending; no runtime pass is claimed.


## 2026-12-21 — End-to-end Filter input/result whitespace semantics

- Follow-up review of L2475 found the runtime invocation lookup still used `strings.TrimSpace`; `feMergeNode` and tile-region input handling also retained Unicode-wide trimming. Updated those input consumers and Filter result-name registration/publication to use `trimSVGWhitespace` consistently.
- Regression fixtures now make the NBSP-named result different from CURRENT/`previous`, proving that runtime lookup preserves the NBSP token rather than merely producing the same fallback pixels.
- Changes are committed on `main`; exact final-head Test/Vet remain pending. No SVG protocol coverage increase is claimed.


## 2026-12-21 — NBSP regression fixture oracle tightened

- Review found the NBSP-named result and `first` fixture result used identical blue output. Although the test excluded fallback to lime CURRENT, it did not distinguish the two named results.
- Updated blend/composite and displacement fixtures: NBSP and `expected` are blue, `first` is red, and `previous` is lime. Assertions compare against `expected` and reject both `first` and CURRENT.
- Exact-head Test/Vet pending. This is test-oracle strengthening, not a coverage acceptance.


## 2026-12-21 — UTF-16 no-declaration signature fix

- Fixed parser autodetection for UTF-16 big-/little-endian documents beginning directly with `<svg`, without an XML declaration or BOM.
- Added paired BE/LE tests with non-ASCII and supplementary-plane attribute content in `xml_test.go`.
- Exact-head CI pending; do not mark XML protocol acceptance complete until Test/Vet and broader XML conformance checks pass.


## 2026-12-21 — Filter NBSP test-oracle correction and CI baseline comparison

- Corrected test design: blend uses white SourceGraphic so multiply exposes the secondary color; composite uses arithmetic `k3=1` so output exposes the second input; displacement compares complete buffers rather than requiring every pixel to differ.
- Compared failing Actions logs: baseline run #18582 on earlier SHA `d11e203...` reported 3,569 failing test/subtest entries; #18611 on `fac3d10...` reported 3,566, with 3,560 common failure names. Thus the broad suite failure is largely pre-existing, while the new NBSP tests had oracle defects that are now corrected. Do not mark the suite green; exact-head run is still required.


## 2026-12-21 — Fix test compile error from displacement oracle rewrite

- Run #18615 stopped at compile time because the rewritten displacement test retained a later `differsFromPrevious` assertion but lost its variable declaration. Restored the declaration.
- This was introduced by the test-oracle edit, not a production-code failure. Await exact-head CI to continue diagnosing test behavior.


## 2026-12-21 — Current-main checkpoint: exact-head CI queue and next protocol work

- Active branch: `main`; inspected repository HEAD: `302a8972a12559cfe3889c509c11da276d483e77`. The latest implementation/test commit in the current filter-region slice is `54ca25828a1bad3f5c4861143eca9c80dad7577b`; commits after it are documentation and CI workflow changes.
- CI run #19012 (ID `50825477606`) targets workflow fix `8755ec38830c1ddb53c79ab0f9b7d607ae30b574`: status **pending**, no job assigned. Run #19011 (ID `50824412301`) targets `54ca25828a1bad3f5c4861143eca9c80dad7577b`: status **pending**, Test job **queued**, no steps/logs. Neither run is a pass or a failure. Run #19006 was cancelled before Test completed; #19005 failed Test / passed Vet on the older SHA `72419b9ff9c86b7a166bccedecf5eb0e525e06c4`.
- Workflow source now sets `cancel-in-progress: false` (commit `8755ec3`). The pending runner queue is external scheduling, not a reason to stop source review or protocol inventory work. Documentation-only commits do not trigger CI because the workflow ignores documentation paths.
- The current fractional filter-region slice has production inverse-transform pixel-center clipping in `filter.go` and grouped direct/affine/final-render tests in `filter_chain_region_test.go`. It remains **implemented-unverified** until exact-SHA Test/Vet evidence and independent renderer comparison are available.
- The Background/filterRes investigation remains open. Preserve the existing pixel oracles; do not modify expected values or sampling behavior speculatively. If reproduced on a current run, isolate invocation input materialization, filterRes restoration, and final compositing in `background_test.go`.
- **Next execution order:** (1) poll #19011/#19012 and capture Test/Vet evidence; (2) if a run completes, classify only failures from its exact SHA and repair demonstrated defects in the existing module test files; (3) while queued, continue the normative SVG 1.1/SVG 2 inventory by mapping each uncovered clause to parser/runtime/rendering behavior and positive/negative tests; (4) prioritize remaining independent Filter Effects, Pattern, ClipPath/Mask, and nested viewport gaps based on the ledger, not speculative test additions.
- **Status:** CI-0 complete; CI-1 full-suite green baseline still open (0% accepted); CI-3 Background/filterRes remains open; CI-5 exact-head Test/Vet pending; CI-6 normative clause audit ongoing. Overall SVG protocol coverage remains **unquantified** until the normative denominator is fixed and acceptance evidence exists. Do not claim 100%.
- Keep same-module tests consolidated in `background_test.go`, `filter_test.go`, `filter_chain_region_test.go`, `pattern_test.go`, `clip_test.go`, and the existing viewport/Use groups. Do not create one-test files.

## 2026-12-21 — Follow-up poll: Run #19011 actively executing

- Re-polled exact filter-region test commit `54ca25828a1bad3f5c4861143eca9c80dad7577b`: Run #19011 (ID `50824412301`) has acquired a runner. Checkout and Go setup completed successfully; the `Test` step is actively running; `Vet` and diagnostics upload have not started. This is **in progress**, not a pass or failure.
- Run #19012 (ID `50825477606`) for workflow change `8755ec38830c1ddb53c79ab0f9b7d607ae30b574` remains pending with no jobs.
- Attempted to retrieve the live job log, but GitHub has not published a downloadable log artifact while the job is running. Do not infer test status from the unavailable log.
- Continue development without altering test expectations. Next source-review queue remains the Filter Effects gap matrix, then Pattern/ClipPath and nested viewport gaps. Any new code slice must have grouped focused tests, exact-head Actions evidence, and normative edition-specific review before acceptance.
- Status: Test step executing; Vet not started; no new clause accepted; total SVG protocol coverage remains unquantified.

## 2026-12-21 — Historical failure taxonomy captured from Run #19005

- Retrieved the completed Test job log for Run #19005 (SHA `72419b9ff9c86b7a166bccedecf5eb0e525e06c4`). Test failed after the full package run; Vet completed successfully. This SHA predates the currently executing #19011 and is not a substitute for its result.
- The log exposes independent failure clusters: Background/feImage/Pattern snapshot and filterRes mapping; ClipPath geometry, allocation rollback and reference depth; CSS cascade/custom-property resolution; SVG Color 4 conversion; nested `<use>` and viewport/overflow behavior. The failures are not a single compile error and must not be "fixed" by weakening expected pixels.
- The exact #19005 job log is available, but #19011's in-progress log endpoint still returns no downloadable log artifact. #19011 Test is running; Vet is pending. #19012 remains pending without a job.
- Triage order: first extract compact failure groups from #19011 when it completes; compare against #19005 to identify regressions already addressed by later commits. Then isolate one root-cause cluster per change, keep tests in existing module files, and run focused tests before full-suite CI.
- Status: #19005 Test failed / Vet passed; #19011 Test in progress / Vet pending; #19012 pending. No full-suite pass or SVG protocol coverage percentage claimed.

## 2026-12-21 — Run #19011 completed; transformed-region oracle corrected

- Run #19011 (ID `50824412301`, source SHA `54ca25828a1bad3f5c4861143eca9c80dad7577b`) completed: `go test ./...` failed; `go vet ./...` passed. The test log contains 3,061 `--- FAIL` records. Comparison with historical #19005 shows the large majority of failing test/subtest names are shared; do not treat the entire failure set as regressions from the fractional filter-region slice.
- Isolated one concrete newly introduced test-oracle defect: `TestSVGFilterRegionTransformedFractionalEdgesClipRenderedAlpha` used the outward-rounded allocation AABB as if every pixel in it must be painted. For reflected and quarter-turn cases, the AABB includes pixel centers outside the exact transformed fractional rectangle. Production `deviceClip` intentionally applies the inverse-transformed pixel-center predicate.
- Corrected only the grouped test's expected painted-pixel rectangles: horizontal reflection now expects `image.Rect(6, 4, 10, 7)`; quarter-turn rotation expects `image.Rect(5, 3, 7, 6)`. The translated nonuniform-scale case remains unchanged. No production clipping code was weakened.
- Correction commit: `9cd6960aa1e58edad9ba0e5c94a247b8868e6be7`; exact-head Run #19013 (ID `50827610221`) is pending. Run #19012 (ID `50825477606`) is queued with a job but no runner steps yet.
- Next: validate #19013's corrected pixel-center oracle; independently triage persistent Background/Pattern, ClipPath, CSS, and Use/viewport clusters. Keep module tests grouped and fix root causes rather than deleting assertions or changing unrelated pixel expectations.
- Status: #19011 Test failed / Vet passed; #19013 pending; no full-suite green baseline and no global SVG coverage percentage claimed.

## 2026-12-21 — Follow-up test-oracle correction for nested feImage meet alignment

- Run #19011 also exposed an incorrect sample selection in `TestSVGFilterFeImageNestedSVGNonZeroViewBoxOriginAndMeetAlignment`. The source viewBox is 2:1 and the feImage viewport is 4×4; `xMaxYMax meet` scales content to 4×2 and bottom-aligns it inside y=[4,8), so painted sample rows are y=6..7, not y=9. The old test incorrectly expected paint outside the feImage viewport and transparent pixels over the actual fitted content.
- Corrected only the grouped `filter_test.go` sample points: red at (6,6)/(7,6), transparent at y=4/5 and outside x positions. No production feImage behavior changed.
- Commit: `9f23196b1fe1058ada4255d278a00a06cffff733`. New exact-head Run #19014 (ID `50827825621`) is pending. Run #19013 for the preceding test-oracle correction was cancelled when the newer pending run superseded it; #19012 remains queued.
- Separate unresolved issue: `TestSVGFilterFeImageNestedSVGViewBoxSliceAlignmentAndCropping` still reports source/target color and edge mismatches. Do not adjust its expectations until viewBox slice mapping and rasterization are traced against the SVG preserveAspectRatio algorithm.
- Status: two test-oracle corrections authored; no exact-head execution yet; Vet/Test evidence for #19014 pending; production feImage slice behavior remains under investigation.

## 2026-12-21 — feImage SVG-fragment viewport fitting fixed

- Failure-log diagnosis for `TestSVGFilterFeImageNestedSVGViewBoxSliceAlignmentAndCropping` and `TestSVGFilterFeImageNestedSVGNonZeroViewBoxOriginAndMeetAlignment`: when a same-document `feImage` references an `<svg>` fragment, the renderer cloned the referenced root and overrode x/y/width/height, but left the referenced root's own `preserveAspectRatio` in place. Consequently the nested SVG's default `xMidYMid meet` controlled viewport fitting and silently ignored the host `feImage`'s requested alignment/slice mode.
- Production fix in `filter.go`: copy the `feImage` primitive's explicit `preserveAspectRatio` onto the referenced SVG viewport clone; when absent, remove the target's attribute so the nested viewport uses its initial value. This makes the host primitive own the fitting/cropping behavior while retaining the referenced SVG's viewBox/content.
- Commit: `06eb7f913cd9e420a1b3ff3b9653d5b39468ea8f`. Exact-head Run #19015 (ID `50828317547`) is pending. #19014 was cancelled by the newer push before executing; #19012 remains queued.
- The prior test-only meet sample correction remains consistent with the feImage host alignment: the xMaxYMax fit places the 4×2 content at the bottom of the 4×4 primitive region.
- Status: production fix committed; not yet executed. Await exact-head Test/Vet; do not mark feImage slice complete until the grouped alignment/cropping test passes on the exact commit.

## 2026-12-21 — feImage override regression strengthened; CI queue tracked

- Added a regression guard to the existing grouped `TestSVGFilterFeImageNestedSVGViewBoxSliceAlignmentAndCropping`: the referenced nested `<svg>` now explicitly declares conflicting `preserveAspectRatio="xMidYMid meet"`, while each `feImage` case requests `xMinYMin/xMidYMid/xMaxYMax slice`. This ensures the test fails if the referenced root's own alignment leaks through and proves the host primitive wins.
- Test-only commit: `b8c173b359de36eb8d87c287e53e7112376b1626`. Exact-head Run #19016 (ID `50828669827`) pending.
- Run #19015 for production fix `06eb7f9` was cancelled after the subsequent push. Run #19012 (old SHA `8755ec3`) remains in progress; Test step is still running and its live log endpoint currently returns BlobNotFound, not a test result. Do not infer success/failure from that endpoint.
- Status: source fix committed, regression fixture strengthened, both awaiting exact-head validation. No full-suite green result and no overall SVG percentage claimed.
- Next: inspect #19012 completion and #19016 exact-head Test/Vet. If the regression test passes, continue with SVG Filter Effects clause coverage and next independent failure cluster.

## 2026-12-21 — Run #19011 full failure-log triage: affine Lighting edge sampling is a major cluster

- Retrieved completed job log for Run #19011 (SHA `54ca25828a1bad3f5c4861143eca9c80dad7577b`). It contains 3,061 `--- FAIL` records across 1,583 distinct top-level test names; this is a broad failure baseline, not evidence that the recent feImage patch caused them.
- The largest repeated cluster is `TestSVGFilterSurfaceNormalAffineKernelsAtAllOffsetBoundaries` (74 failure records), followed by `TestSVGFilterSurfaceNormalUsesAnisotropicKernelsAtNonZeroOriginEdges` (31). Other large clusters include marker/viewBox, nested `<use>` overflow, affine Background inputs, and ClipPath.
- Lighting root-cause candidate located in `filter_lighting_geometry.go`: `svgFilterSurfaceNormalForTransform` chooses one of the eight axis-aligned Sobel edge/corner tables by testing only the four transformed cardinal sample centers (`left/right/top/bottom`). Under rotation/shear, user-X and user-Y sampling vectors can cross different raster boundaries; selecting a combined axis-aligned corner table may therefore apply an edge stencil inconsistent with the actual affine sampling footprint. The failing 30°/45° corner samples show large gradient direction errors, not mere floating-point tolerance noise.
- This is an evidence-backed diagnosis candidate, not yet a confirmed normative fix. Before changing production code, cross-check SVG 1.1 §15.14 Sobel edge handling and establish the correct stencil for transformed kernel vectors. Do not weaken the current planar-gradient assertions.
- Run #19011 uses Go 1.23.0 as specified by `go.mod`; no toolchain mismatch established. Run #19012 remains in progress on old SHA `8755ec3`; Run #19016 is pending for feImage regression commit `b8c173b`.

## 2026-12-21 — Run #19012 confirms the same failure baseline

- Run #19012 (SHA `8755ec38830c1ddb53c79ab0f9b7d607ae30b574`) has now completed with Test failure. Its log is effectively identical to #19011: 3,061 failure records across 1,583 top-level tests, including the same leading Background/Pattern failures and affine Lighting edge-sampling clusters.
- Because #19012 predates the `feImage` production fix (`06eb7f9`) and the strengthened regression fixture (`b8c173b`), this run confirms those commits did not create the broad failure baseline; it does not validate them either.
- Exact-head #19016 for `b8c173b` is queued. Its job has not started yet.
- SVG 1.1 Second Edition §15.14 review: the Recommendation explicitly defines the surface normal via a 3×3 Sobel filter and gives distinct kernels for interior, edge, and corner pixel positions; it also states `dx`/`dy` are determined by `kernelUnitLength` in current filter units. Source: https://www.w3.org/TR/SVG11/REC-SVG11-20110816/#feDiffuseLightingElement . Keep the affine boundary implementation under review; do not replace the normative Sobel calculation with an unverified finite-difference approximation.

## 2026-12-21 — Lighting failure triage refined with production-lattice evidence

- Rechecked the completed #19012 log against the renderer call graph. The production Filter dispatcher in `filter.go` does invoke `renderLightingLattice`, which allocates budgeted lattice surfaces and calls `renderSVGFilterLightingLatticeInternal`; therefore the earlier assumption that the affine lattice renderer was dormant was incorrect. Keep this correction explicit.
- Additional exact failures from #19012:
  - `TestSVGFilterLightingRotatedSobelKernelAtAllImageEdges`: rotated planar normal mismatch at `(-3,4)`.
  - `TestSVGFilterLightingShearedAnisotropicSobelAtAllImageEdges`: sheared anisotropic planar normal mismatch at `(6,-2)`.
  - `TestSVGFilterLightingLatticeNormalIsInRasterDeviceFrame`: device-frame normal differs from reference (observed x/y magnitude about 2×).
  - `TestSVGFilterSpotLightLatticePixelFactorMatchesRasterOnIdentityGrid`: identity-grid spotlight factor mismatch (`0.708986...` vs `0.918376...`, no limiting cone).
  - `TestSVGFilterLightingProductionPathUsesAnisotropicFilterRes`: diffuse output contains non-opaque alpha and pixels outside the expected transformed primitive region.
- Normative review of SVG 1.1 Second Edition §15.14 confirms that `kernelUnitLength` defines an implicit pixel grid in primitive coordinate space; if it does not align with `filterRes`, the input is resampled to that grid, the 3×3 Sobel filters are applied, and the result is resampled back (lines 16402–16405 of the Recommendation). The Sobel factors/tables are explicit at lines 16446–16527. Source: https://www.w3.org/TR/SVG11/REC-SVG11-20110816/#feDiffuseLightingElement .
- Correct next debugging split: (1) lattice normal/device-frame mapping, (2) identity-grid point/spot surface sampling parity, (3) final diffuse alpha + primitive-region clipping. Do not globally halve Sobel factors based on a test alone; compare the exact W3C tables and derive the affine basis transform first. No production change in this entry.

## 2026-12-21 — Run #19016 validates the focused feImage alignment regression

- Exact-head Run #19016 (SHA `b8c173b359de36eb8d87c287e53e7112376b1626`) completed: Test **failed**, Vet **passed**.
- Its full test log contains 3,053 failure records (versus 3,061 in #19011/#19012). The focused `TestSVGFilterFeImageNestedSVGNonZeroViewBoxOriginAndMeetAlignment` and `TestSVGFilterFeImageNestedSVGViewBoxSliceAlignmentAndCropping` names do not appear among failed tests; because the workflow runs `go test ./...` and emits only failed test names, these targeted tests passed on the exact code SHA, including the conflicting referenced-root preserveAspectRatio fixture.
- This validates the focused feImage alignment behavior, not the entire feImage module and not the full suite. Numerous other feImage failures remain (fragment semantics, style/context inheritance, URI parsing, primitive region under transforms, etc.).
- #19016 remains red overall due to the broad pre-existing suite. Vet green. No global conformance percentage claimed.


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


## L2606 — Exact CI #19017 failure classification (2026-12-21)

- Run #19017 completed on source/test SHA `869652c613f492045311bc884a1975b136637e3e`: Test failed; Vet passed. The decoded test log contains 3,050 `--- FAIL` records, including 1,577 top-level failing tests (the remainder are failed subtests). This is a broad pre-existing suite failure baseline, not a single Lighting-only failure.
- Major clusters from the first/last log regions include BackgroundImage/BackgroundAlpha and nested feImage/Pattern context; ClipPath/temporary-surface budgets; nested SVG viewport and preserveAspectRatio; <use> instance clip/overflow isolation; image alignment; marker viewport clipping; and filter Lighting/Sobel. The same run's test log also contains structural-limit errors and empty-output pixel mismatches. Do not combine these into one speculative fix.
- `go vet ./...` passed on #19017. No Go test pass is claimed.
- #19018 remains queued on test SHA `12d80f35754645b85e2994e1a6a870ede9140526`, which includes the additional `surfaceScale` reference corrections. Await that exact run before accepting the test-only corrections.
- Next implementation order: (1) inspect #19018 exact-head result; (2) select one deterministic, high-frequency shared root in the Background/feImage region and trace its ownership/coordinate path; (3) add/fix tests within existing `background_test.go` or `filter_test.go`; (4) then tackle independent ClipPath and nested viewport/<use> clusters. Do not add a test file per case, weaken assertions, or mark any cluster complete without focused and full-suite evidence.
- No production source changed in this checkpoint. Current main HEAD is documentation-only and is not covered by #19017 or #19018. SVG protocol coverage remains unquantified; no global 100% claim.


## L2616 — Workflow #19023 follow-up (2026-12-21)

- #19023 (`dbaac71f`) finished with `go test ./...` failure (2,887 failure records) and `go vet ./...` success.
- Its source SHA includes the clip:auto implementation but predates the test-only assertion rewrite. Await #19024 (`8b6a5a3c`) before judging the updated regression.
- Recurrent BackgroundImage transparent-output and broader Background/feImage/Pattern failures remain. Next investigation should add focused observability/tests at the dependency graph, active background frame, invocation snapshot, and per-primitive result boundaries; do not suppress failures or relax budget assertions.


## L2617 — Exact-head CI and Background retry test correction (2026-12-21)

- Run #19024 (50837583900) checked out 8b6a5a3ca051363413b3fe7781a0e84ecbe636eb; Test failed, Vet passed. Its log confirms BackgroundImage transparent output and independent transformed-region, nested feImage/Pattern cache, snapshot mutation, and failure-injection issues.
- Corrected a test-graph defect in existing background_test.go: the retry fixture's terminal feFlood had no inputs, so its earlier BackgroundImage composite was not part of the primary dependency tree. Replaced the terminal primitive with a dependent feComposite, preserving the expected budget-exhaustion scenario and all strict rollback assertions.
- Commit 3f3178b8e2363623d3f04c849e232cc7439aaf67; exact-head workflow run not yet returned. No passing result claimed.
- Next: inspect current-head Test/Vet, then isolate the repeated BackgroundImage transparent output at active-frame selection → dependency graph → invocation snapshot → primitive lookup. Do not conflate it with the separate transformed filterRes and nested Pattern cache defects.


### L2617 current runner queue

- Run #19025 (`50840135458`) is queued for exact code/test SHA `3f3178b8e2363623d3f04c849e232cc7439aaf67`; job `156909830014` has not started. The documentation-only updates after the code commit are path-ignored by CI. No current-head test or Vet pass is claimed.


## L2618 — CI queue and Background repeated-read diagnostic (2026-12-22)

- Exact Run #19025 remains queued with no Test job steps started; head code/test SHA `3f3178b8e2363623d3f04c849e232cc7439aaf67`. Documentation-only follow-up commits are path-ignored by Go CI.
- Prior #19024 failure log gives exact transparent output for repeated BackgroundImage reads (actual all-zero RGBA vs non-zero expected). Source inspection confirms active-scope selection and invocation-entry capture are present; therefore do not retry the same speculative dual-input initialization patch.
- Next: instrument/cover the dependency plan, SourceGraphic allocation, first composite input bytes, and primitive commit boundary; fix only the first proven divergence. Continue other independent SVG protocol work while CI is queued. No passing result claimed.


## L2619 — CI validation of staged BackgroundImage regression (2026-12-22)

- New grouped staged-output regression committed as `3269a8f6d8897d7450befa64e143648a0d2b4752`. It checks output after each of three primitives and retains budget/backdrop invariants.
- Commit-to-workflow lookup has not yet returned a run. Previous Run #19025 is still in progress (Test job active, Vet pending) at last poll; do not infer its result for the newer SHA.
- Next: poll exact SHA workflow discovery, wait for both jobs, then use the first failing stage to guide the narrowest fix. Continue without marking this coverage item complete prematurely.


## L2620 — Actions runner stalled (2026-12-22)

- #19025 remains `in_progress` with Test step active but no run update since 2026-12-21 16:01:50Z. #19026 remains `pending` and has no job records. Neither provides a verdict for the staged test.
- Static source review finds the staged dependency graph and expected `operator=in` pixel math internally consistent; this is not a test result. No source patch is justified solely from this review.
- Continue development while treating exact-head validation as blocked. Do not mark any Background clause complete until the runner executes and both Test/Vet results are available.


## L2621 — CI #19025 failure classification (2026-12-22)

- Run #19025 (`50840135458`, SHA `3f3178b8`) completed `failure`; 2,886 test failure records were present. Earliest failures are BackgroundAlpha/BackgroundImage with composed affine regions and filterRes, combined input budget rollback, nested feImage/Pattern snapshots, and BackgroundImage repeated lookup (transparent output instead of `{25,5,10,32}`). Later failures include ClipPath and Use/nested SVG viewport behavior.
- The breadth of failures must not be collapsed into a single guessed cause. Maintain separate workstreams: (1) Background input snapshot and primitive input plumbing, (2) transformed region/filterRes raster mapping, (3) nested feImage/Pattern cache and scope lifetime, (4) allocation failure/rollback, (5) ClipPath and Use conformance.
- Run #19026 (`50841363605`, staged checkpoint test SHA `3269a8f6`) is still `in_progress`; Test job `156916034523` has not reported a result. Do not claim validation success. Background conformance remains incomplete.


## L2622 — Added focused Background scope boundary tests

- Added two same-module tests in `background_test.go` for unavailable nested `enable-background:new` scope shadowing and for `seedCurrentBackgroundScope` refusing to cross an unavailable intermediate new scope. The tests also assert ancestor snapshot immutability and allocation/generation accounting.
- Commit `e3a9440`; exact-head CI #19027 (`50842695024`) is pending. #19026 remains in progress/stalled. Do not infer success until the runner reports Test and Vet.


## L2623 — Background capture investigation and CI blockage

- Static trace confirms the intended stages: enter/seed scope, capture descendant into a temporary layer, publish layer into the new-scope surface, optionally snapshot isolated accumulate content, then pin Background inputs at filter invocation entry.
- Root cause for the repeated BackgroundImage transparency failure remains unconfirmed. CI #19026 has no fresh update since `16:07:12Z`; #19027 is pending. Preserve exact-head validation requirement and do not claim success.


## L2624 — CI result and next isolation target

- #19026 (`3269a8f`) is complete: Test failed (2,889 failure records), Vet succeeded. The staged first-read, BackgroundAlpha-gated, and repeated-read checkpoints all produce fully transparent output; the first checkpoint already fails, so focus next on whether the dependency plan selects BackgroundImage and whether `activeBackgroundFrame` / `backgroundRasterInput` is actually populated before primitive execution.
- Keep transformed/filterRes sampling, nested feImage/Pattern snapshot/cache ownership, nested viewport publication, and budget/rollback as independent failure groups.
- #19027 (`e3a9440`) remains queued; its test result is pending. Do not mark the regression tests or conformance item complete.


## L2625 — Added diagnostic preconditions to grouped regression test

- The BackgroundImage repeated-read test now validates frame selection, primary graph reachability of BackgroundImage and SourceGraphic, and `filterNeedsSourceGraphic` before invoking the renderer. This is intended to localize the first transparent result without speculative production changes.
- Commit `4d12af2`; CI #19028 pending. #19027 still has no final result. Test/Vet not yet confirmed on this head.


## L2626 — CI queue and diagnostic isolation update

- Added a SourceGraphic target-render probe to the existing grouped BackgroundImage test (commit `63f5f00`). It tests target rasterization independently before running the filter.
- CI #19029 is pending, #19028 pending, and #19027 remains in progress. No new exact-head Test/Vet result is available; do not treat queued/running workflows as validation.


## L2627 — CI #19027 diagnosis and queue update

- #19027 completed with Test failure and Vet success. The repeated BackgroundImage regression remains transparent from the first primitive; the snapshot refresh retry also fails. Many unrelated conformance families remain failing.
- #19028 was cancelled after a newer diagnostic commit. #19029 (`63f5f00`) is pending; its test adds a direct SourceGraphic rendering probe. Do not treat the current branch as validated.


## 2026-12-22 — Exact-main BackgroundImage diagnostic gate (#19027–#19029)

- Branch remains `main`; no feature branch created. Latest source/test SHA under validation is `63f5f0066d2f828e568abc29d21fbc3e1622c1b8` (Run #19029, ID `50844217064`). Later documentation-only commits do not trigger Go CI because the workflow ignores Markdown paths.
- Run #19027 (ID `50842695024`, tested SHA `e3a9440cd68e9da200e69223432b0a60b3800943`) completed **Test FAIL / Vet PASS**. The new unavailable-inner-`enable-background:new` scope tests are in that tested SHA; the run still has broad independent failures. In particular, the existing repeated BackgroundImage regression remains transparent at its three staged checkpoints, and retry still retains the previous destination pixel.
- Run #19028 (ID `50843781225`, SHA `4d12af2911c75063566ea4e222293862bb1b4b51`) was cancelled/superseded before a verdict.
- Run #19029 (ID `50844217064`, SHA `63f5f0066d2f828e568abc29d21fbc3e1622c1b8`) is **in progress** at the latest poll; Test is running and Vet has not started. It includes the additional independent SourceGraphic render probe in the same `filter_test.go` group. Do not treat it as a pass or failure until the exact job completes.
- The probe sequence now distinguishes (1) nearest available Background frame, (2) dependency-plan inclusion of BackgroundImage and SourceGraphic, (3) independent target subtree SourceGraphic rendering, and (4) filter primitive output. The first three assertions are diagnostic gates; only the exact CI result can show which boundary fails.
- No production patch is justified yet: current completed CI evidence predates the SourceGraphic probe, and source inspection alone has not established whether the first divergence is capture publication, filter invocation materialization, or primitive execution. Preserve strict pixel and resource-budget assertions.
- Ordered next actions:
  1. Poll #19029 and inspect the exact Test/Vet job logs.
  2. If the independent SourceGraphic probe fails, trace target subtree rendering and its transform/clip context; if it passes, inspect pinned BackgroundImage bytes immediately before the first primitive lookup.
  3. Make the smallest production correction at the first proven divergence and add/retain its regression in `filter_test.go` or `background_test.go`; do not add another test file.
  4. Update this plan and `INCREMENTAL_PROGRESS.md`, then validate the new exact main SHA. Continue to classify ClipPath, Pattern/feImage, Use/nested SVG, and geometry failures separately.
- Status: CI-0 **Complete (100%)**; CI-1 **In progress (0% accepted green baseline)**; CI-3 Background/Filter recovery **In progress (diagnostic stage isolation; no conformance clause closed)**; CI-5 exact-head validation **In progress**; SVG protocol overall coverage remains **unquantified / not accepted**.


## 2026-12-22 — Run #19029 probe fixture correction

- Run #19029 (ID `50844217064`, tested SHA `63f5f0066d2f828e568abc29d21fbc3e1622c1b8`) reached Test failure and Vet success. Its log confirms the independent SourceGraphic probe failed before filter execution: the hand-built target `rect` had no `namespaceURI`, so it did not model a parsed SVG element and produced transparent output.
- Corrected the fixture directly on `main`: `background_test.go` now sets `namespaceURI: svgNamespaceURI` on that synthetic target. Commit `08dd7d65dddf1e3e2806792614d6c7858e55309c`.
- This is a test-fixture correction only; it does not establish a production BackgroundImage fix. The same Run #19029 log still reports independent failures in transformed Background regions/filterRes, combined-input budget rollback, nested feImage/Pattern snapshot isolation, nested viewport contribution, and cache-generation lifecycle.
- Next: inspect exact-head CI for `08dd7d6`; if the SourceGraphic probe passes, use the staged BackgroundImage pixel assertions to locate the first remaining failing boundary. Do not weaken assertions or mark protocol coverage accepted.
- CI-1 remains in progress (0% accepted green baseline); CI-3 remains in progress; overall SVG protocol coverage remains unquantified.


### Exact-head queue state — Run #19030

- Run #19030 (ID `50845248263`) targets the fixture correction commit `08dd7d65dddf1e3e2806792614d6c7858e55309c`; Actions reports **queued**, with no job steps executed yet.
- The earlier Run #19029 result is **Test FAIL / Vet PASS**; its independent SourceGraphic probe failure is explained by the missing SVG namespace on the synthetic test node and is corrected in `08dd7d6`.
- Do not mark the fixture correction verified until #19030 completes. Continue source-level diagnosis separately; no SVG protocol percentage is advanced.


## 2026-12-22 — CI #19029 failure-family triage and #19030 queue stall

- Exact-head Run #19030 (`50845248263`, commit `08dd7d65dddf1e3e2806792614d6c7858e55309c`) remains **queued**; its job has not started. Repeated polling shows no updated timestamp or job steps. The namespace fixture correction is committed but not CI-verified.
- Re-read #19029 logs and separated the observed failures into independent groups:
  1. Background scope publication / SourceGraphic test-fixture namespace (the latter is corrected in #19030).
  2. Composed affine and fractional `filterRes` sampling for BackgroundImage/BackgroundAlpha.
  3. Transactional budget/failure-retry expectations where several tests report success instead of the expected allocation/error boundary.
  4. Nested `feImage` / contextual Pattern isolation and caller-surface mutation.
  5. Nested SVG viewport clipping/publication and transformed region mapping.
  6. Pattern cache generation / invalidation ownership.
  7. Independent ClipPath geometry, reference-depth, and temporary-surface rollback failures.
- Do not apply a broad Background/Filter rewrite: the failures do not share one demonstrated cause. Preserve the namespace fixture fix and keep each family independently testable.
- Next implementation order: (a) get exact #19030 Test/Vet result; (b) isolate one minimal affine `filterRes` mismatch and correct the raster pixel-center mapping with direct helper tests; (c) address nested viewport publication; (d) then nested feImage/Pattern snapshot ownership; (e) return to ClipPath failures. Re-run the exact main SHA after each source batch.
- Status: fixture correction committed / CI pending; Background/Filter C5 acceptance open; ClipPath acceptance open; SVG protocol coverage percentage remains deliberately unreported.


## 2026-12-22 — preserveAspectRatio conformance-test correction

- Inspected the SVG 2 implementation contract in `engine.go`: `computedPreserveAspectRatio` reads the XML attribute only; the adjacent normative comment correctly states this is not a CSS property and does not participate in cascade.
- The old `TestNestedClipPreserveAspectRatioComputedCSSCascadeAndFallback` asserted stylesheet, inline, `!important`, custom-property substitution, inheritance, and CSS-wide keyword behavior for a non-CSS attribute. These expectations contradicted the SVG 2 contract and produced deterministic failures.
- Replaced that test in the existing `clip_test.go` with `TestNestedClipPreserveAspectRatioAttributeAndCSSIsolation`: valid XML attribute honored; stylesheet/inline/CSS-only declarations ignored; invalid or absent XML attributes use the initial value.
- Source commit: `45531ac7d7b6866608794a0451ff1c4247f5711e`. Exact-head CI #19031 (`50846006023`) is pending; no test pass is claimed yet.
- Remaining ClipPath failures are kept separate: several nested-`svg`-as-direct-clipPath-child fixtures conflict with the current SVG 1.1/CSS Masking direct-child content restriction and need spec-by-spec fixture review rather than weakening production validation. Other geometry, clipping, budget, and CSS clip-property failures remain open.


## 2026-12-22 — ClipPath conformance fixture cleanup

- Run #19029 logs exposed that several recently added tests attempted to put `g` and nested `svg` container elements directly inside `clipPath`. CSS Masking Level 1 §6.1 permits descriptive/animation/shape/text/use children, not these container children; the renderer's explicit rejection is intentional.
- Replaced the invalid nested-container raster expectations in `engine_viewport_test.go` with a table-driven rejection test for `g`, `svg`, `symbol`, and `switch` direct children.
- Reworked synthetic ClipPath allocation/reuse tests in `clip_test.go` to use valid direct shape children with a nested child `clip-path`; removed impossible "nested SVG viewport allocation" stages from those ClipPath-specific tests.
- Corrected a separate fractional viewport/clip edge assertion: the quarter-pixel translation legitimately yields up to 64/255 antialias coverage in the boundary pixel. The test now rejects substantial leakage rather than requiring mathematically impossible zero coverage.
- Commits: `9f8cce90` (ClipPath fixture trees), `e0d0a60f` (content-model conformance), `87a9ec7f` (fractional edge coverage).
- Exact latest source CI Run #19034 (`50846706813`, SHA `87a9ec7f64db70d175629ba4b98024df4ae0bc92`) is pending. Earlier #19031–#19033 were superseded/cancelled by subsequent commits. No test pass is claimed.
- Next: inspect #19034; fix allocation stage accounting or real cleanup failures if they remain. Then address the independent skew/centered-rotation ClipPath pixel failures, followed by Background/filterRes and Pattern/feImage.


## 2026-12-22 — transformed ClipPath fixture coordinate correction

- Reviewed the remaining #19029 skewX/skewY/centered-rotation pixel failures. The test placed each ClipPath's local 0..6 geometry at the origin but searched for pixels in target bands beginning at x=10, 19, and 28. Unlike the matrix case, the skew/rotation transforms contained no translation, so those target bands could not intersect the clip geometry.
- Corrected the test transforms to include the corresponding target translations before skew/rotation: `translate(10 1) skewX(12)`, `translate(19 1) skewY(-8)`, and `translate(28 1) rotate(18 3 3)`.
- Source commit: `49bb04194667113558f15f1e74b2188c3c7c004a`.
- Exact-head Run #19035 (`50846892409`) is pending. #19034 and earlier runs were cancelled by newer commits; no green result is claimed.
- Next: inspect #19035; if transformed pixel tests pass, move on to genuine remaining failures rather than adjusting implementation to satisfy mispositioned test expectations.


## 2026-12-22 — Background filter retry budget and SourceGraphic fixture

- Revisited two Background-family failures in the #19029 log.
- `TestCombinedBackgroundInputsRefreshAfterFilterFailure` assumed an extra four-pixel allocation for BackgroundImage. The current no-`filterRes` path intentionally borrows the immutable device-space backdrop; only BackgroundAlpha and primitive outputs consume additional reservations. Updated the failure injection baseline from `maxTemporarySurfacePixels - 12` to `- 8`, preserving the intended failure at the second primitive output.
- `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop` independently rendered a synthetic `rect` SourceGraphic probe without `namespaceURI`. The renderer correctly ignores nodes outside the SVG namespace; added `svgNamespaceURI` to this test fixture, consistent with the earlier SourceGraphic fixture correction.
- Source commits: `015032617676f7c388fa08125d3cdeb75b47d75a`, `f3cb7add692cd7917f72346d589d493b90339ca5`.
- Exact-head Run #19037 (`50847654416`, SHA `f3cb7add692cd7917f72346d589d493b90339ca5`) is pending with no jobs yet. No test pass is claimed.
- Remaining real failures include affine nested-SVG BackgroundImage/BackgroundAlpha sampling, transformed backdrop region capture, nested feImage/Pattern snapshot isolation, and Pattern cache ownership. Continue by isolating the affine region transform path rather than weakening pixel expectations.


## 2026-12-22 — CI #19030 diagnostic artifact review

- Downloaded and inspected the `go-ci-diagnostics` artifact for Run #19030 (`50845248263`, exact source SHA `08dd7d65dddf1e3e2806792614d6c7858e55309c`). The test log ends with `FAIL`; `go vet` log is empty and the Actions job reports Vet success.
- The log contains 1,533 top-level `--- FAIL:` records. This is a broad suite failure, not a single isolated regression; it spans Background/filter/feImage/Pattern, ClipPath, marker/pattern, path/stroke, viewport/use, CSS and parsing tests. Do not attribute all failures to the last two fixture edits.
- Direct Background evidence includes: composed affine `filterRes` BackgroundAlpha samples are blended incorrectly; BackgroundImage `filterRes` samples are tinted instead of the expected backdrop; the nested SVG viewport capture test changes pixels outside the viewport; and nested feImage/Pattern gap pixels and caller backdrop snapshots are not isolated. The retry-budget and SourceGraphic-probe failures in this older SHA are specifically addressed by commits `01503261` and `f3cb7add`; they must be re-evaluated on the exact latest run rather than treated as still failing.
- Run #19037 (`50847654416`, SHA `f3cb7add692cd7917f72346d589d493b90339ca5`) has now started: Test is in progress, Vet is pending. No pass/fail result is available yet.
- Next implementation work must be based on #19037's exact-head log. First isolate the affine `filterRes` sample coordinate path with a minimal regression and inspect its raster/device mapping; then separately address viewport publication and nested feImage/Pattern snapshot ownership. Avoid broad rewrites and do not mark protocol coverage complete from source inspection.


## 2026-12-22 — exact-head Run #19037 completed: Test FAIL / Vet PASS

- Run #19037 (`50847654416`) completed against source SHA `f3cb7add692cd7917f72346d589d493b90339ca5`: Test **FAIL**, Vet **PASS**. Retrieved the exact run's `go-ci-diagnostics` artifact; its log contains 1,521 top-level `--- FAIL:` records (12 fewer than #19030).
- The budget fixture correction in `TestCombinedBackgroundInputsRefreshAfterFilterFailure` is no longer in the failing test list. The SourceGraphic probe correction is not sufficient: `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop` still reports a transparent independent probe pixel at `background_test.go:5445` despite the synthetic rect now carrying `svgNamespaceURI`. Revisit the test's direct `renderNode` setup and the node's rendering preconditions; do not claim this fix validated.
- Persistent Background failures are now exact-head confirmed: composed affine nested-SVG `filterRes` sampling for BackgroundAlpha and BackgroundImage; BackgroundImage/Alpha sampling from a common transformed region; nested SVG viewport contribution leaking outside its viewport; nested feImage Pattern transparent-gap and caller-backdrop mutation; nested cache owner/generation and retry isolation; several temporary-budget rollback expectations. These remain distinct implementation/test-contract items.
- #19037's Test log also retains independent ClipPath, Pattern, marker, stroke/path, CSS, viewport/use, and parsing failures. Avoid a broad one-shot patch. The total top-level failure count is a diagnostic count, not a coverage percentage.
- Next: (1) diagnose the direct SourceGraphic probe independently; (2) isolate the affine filterRes path by tracing the exact mapping from nested SVG user coordinates through device coordinates into filter raster coordinates; (3) fix nested viewport publication; (4) then tackle feImage/Pattern snapshot ownership and ClipPath budget/reference cases. Every source batch must have its own exact-head CI run.
- Current status: #19037 Test failed / Vet passed; no overall SVG protocol coverage percentage is reported.


## 2026-12-22 — SourceGraphic probe inherited-style correction

- Root cause found in `TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop`: the test called `renderNode` and `applySVGFilter` with zero-value `svgStyle{}. That is not the renderer's normal initial SVG style: zero opacity and fill-opacity make the explicit white target transparent. The SVG namespace correction alone could not fix this.
- Updated the test to compute `targetStyle := inheritedSVGStyleForNode(target)` once and pass the same initialized inherited style to both the independent SourceGraphic probe and filter execution. This keeps the test's direct render context aligned with normal renderer defaults; production behavior is unchanged.
- Code commit: `ba286ef86ac025c027ffb867e78af42fba38a56d`. Await exact-head CI before marking the test fixed.
- Next priority remains affine `filterRes` BackgroundAlpha/BackgroundImage coordinate mapping, followed by nested SVG viewport capture and nested feImage/Pattern snapshot ownership.


## 2026-12-22 — filterRes affine sampling investigation checkpoint

- Inspected `newSVGFilterRasterExecutionContext`, `newSVGFilterRasterSpace`, `resampleFilterSurfaceToRaster`, `resampleFilterSurfaceToDevice`, `makeBackgroundAlphaRasterSurface`, and `sampleFilterBilinear`.
- The standalone BackgroundAlpha loop and generic BackgroundImage/source raster resampler use the same pixel-center mapping (`rasterToUser(x+0.5,y+0.5)` followed by `-0.5`), same bilinear weights, out-of-bounds transparent contribution, and `filterByte` quantization. The separate alpha loop is not, by itself, evidence of the affine/filterRes mismatch; do not unify it as a speculative fix.
- Confirmed filterRes currently maps the integer device-space AABB returned by `svgFilterRegionWithClip` to the origin-zero intermediate raster. Its exact interaction with the affine filter transform and the region's inverse-mapped clip remains the key area to trace.
- CI #19038 (run `50849856995`, code SHA `ba286ef86ac025c027ffb867e78af42fba38a56d`) remains queued at this checkpoint; no result is available.
- Next: instrument/reason through one minimal nested-SVG affine fixture from `svgFilterRegionWithClip`'s `base` matrix and inverse clip, through `filterRes` context construction, both backdrop inputs, and final device restoration. Add a narrow regression only after the coordinate contract is established.


## 2026-12-22 — filterRes backdrop edge reconstruction trace

- Traced `materializeDeviceInput` -> `materializeSVGFilterRasterInput` -> `resampleFilterSurfaceToRaster` for BackgroundImage and `makeBackgroundAlphaRasterSurface` for BackgroundAlpha. Both sample the device-space backdrop at each intermediate-raster pixel center using bilinear weights.
- The nested SVG `enable-background` region is stored as a device-space snapshot. Its membership predicate (`backgroundPixelInRegion`) is evaluated at device pixel centers when the backdrop is captured. `filterRes` then upsamples that already-clipped device raster. Near an affine region edge, bilinear interpolation mixes a captured pixel with transparent pixels outside the region; downsampling the filter result can therefore attenuate both backdrop color and alpha compared with the no-filterRes device path.
- This is now the leading, testable hypothesis for the shared BackgroundImage/BackgroundAlpha affine failure (rather than a mismatch between their interpolation kernels). It is not yet proven: establish the expected SVG clipping/sampling semantics and add a focused edge fixture before implementation. Candidate approaches include carrying the original background region predicate into the filterRes input sampler or using a reconstruction policy that preserves the captured device-pixel coverage; do not apply a blanket nearest-neighbor change.
- Run #19038 (`50849856995`) remains queued for SHA `ba286ef86ac025c027ffb867e78af42fba38a56d`; the latest `main` head is docs-only `c399e1c7`. No new source-code test result exists.


## 2026-12-22 — 最新卷积测试整理提交与 CI 追踪

- Run #19187（SHA `9e3b18fa5b81c3916cdb43fc0d59633459af9c9e`）日志已直接读取：Test 失败、Vet 通过。首批失败聚集在组合仿射嵌套 SVG 的 BackgroundAlpha/BackgroundImage filterRes 采样，以及多层 feImage/Pattern 背景快照、缓存 owner/generation、失败回滚；随后还有 ClipPath、Use/viewport、几何等独立簇。不得将这些跨模块失败简单归因于单个 feConvolveMatrix 改动。
- 按测试组织要求，提交 `ccecca591a2ea425f7c79603a8afcbed66866226` 将 24 个卷积回归函数合并进 `filter_test.go`，删除三个仅含卷积测试的独立文件；生产代码和断言不变。
- 精确 HEAD Actions Run #19198（ID `50900451211`）已创建，状态 pending；尚未获取 job 日志。等待其运行 Test/Vet；若失败，先确认是否为编译/格式问题，再按模块聚类复现。
- CI-1 的全量测试基线仍未恢复；本次测试组织提交不代表任何 SVG 条款验收。继续开发不因 CI 排队或失败而停止。


## 2026-12-22 — Run #19284 失败日志复核

- Run #19284（ID 50924341544，SHA 651890792cc8a7ebd1f17bf4cebf44442cbb3cfc）已结束：Go Test failed，Go Vet passed。日志不是单点失败，首批集中在 BackgroundAlpha/BackgroundImage 的 filterRes + 嵌套仿射区域，以及嵌套 feImage 的背景快照、缓存所有权和临时 surface 预算回滚；随后覆盖 ClipPath、Mask、Marker、Gradient、Use/viewport 和 XML 测试。
- 可直接复核的首个像素差异：TestComposedAffineNestedSVGRegionScopesBackgroundAlpha 的 filterRes 两个子场景实际 RGBA(72,92,0,164)，期望 RGBA(128,64,0,192)；device-raster 子场景通过。对应 BackgroundImage filterRes 子场景亦失败。当前将其作为优先调查线索，不预设根因，不修改规范断言。
- Run #19286（ID 50925656595，SHA 748ed6421e960d4a9f9970e6d78d5dc04f15f12e）为最新代码测试，但当前仍 queued、没有 job steps。该 run 完成前不能判断最近 use 测试的结果。
- 下一步：先读取 #19286 最新 job/log；若出现测试失败，按精确 SHA 提取第一个可复现失败簇；若继续排队，仍推进源代码静态审查和可验证的小步修复。CI 失败不停止开发，但不得弱化测试、关闭检查或虚报通过。
