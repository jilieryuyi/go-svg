# Go-SVG testing guide

## Scope and baseline

- Repository: https://github.com/jilieryuyi/go-svg
- Required branch: `main`
- Go module baseline: `go 1.26.0` (use the project's supported Go 1.26 toolchain)
- Standards: SVG 2 primary; SVG 1.1 Second Edition tracked separately.
- This guide records test commands and evidence status. A source file or test existing is not a passing test.

## User command and in-test diagnostics preference (mandatory)

- Every `go test` instruction must be a single, complete physical line. Never wrap a Go test command across multiple lines, use shell continuations, or split its flags and package arguments.
- Give only the `go test ...` command as the test instruction. Do not combine it with `git pull`, setup commands, environment assignments, pipelines, redirection, `tee`, or log-file capture.
- Never ask the user to set diagnostic environment variables in the shell with `export`, `set`, or similar commands. Diagnostic switches belong in Go test code. Use `t.Setenv` inside the focused diagnostic test (or a shared test helper) to enable switches such as `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage`, and let the test emit the diagnostic output itself.
- Keep diagnostic setup reproducible and self-contained in the test. Do not require a separate shell setup step or rely on inherited user environment state.
- Apply these rules to all future Go-SVG development, regression tests, build checks, and verification follow-ups.

## Test output size policy (mandatory)

- Keep each test command's combined output below 32 KB whenever practical; concise output is the default.
- Prefer focused tests and omit `-v` for ordinary verification. Use `-v` only when a specific diagnostic requires event ordering or allocation details.
- Test diagnostics must be bounded and selective: report the first relevant failure/rejection, concise ownership or counter context, and a short final summary. Do not dump every successful pixel/sample or every allocation in routine runs.
- If a diagnostic trace is needed, add a bounded test-local capture/filter or a concise failure summary in Go test code; do not rely on shell pipes, redirection, environment assignments, or external log truncation.
- Never hide a failing assertion or discard the first causal error merely to meet the output limit. The 32 KB target is an output budget, not a reason to weaken tests.

## Mandatory next-test instruction in every development response

- Every Go-SVG development response to the user must include a concrete next-step test instruction, including responses that report a diagnosis, a code/documentation change, an environment limitation, or an incomplete investigation.
- The instruction must identify exactly what the user should test next and provide the complete command as one physical line. For test execution, provide a single-line `go test ...` command; never wrap or split it.
- Choose the narrowest test that validates the latest change or resolves the current blocking failure. Do not repeat a broader suite when a focused regression is the correct next step.
- If no code change was made because execution or editing is unavailable, still provide the most useful next test command based on the current evidence, and state honestly what it can and cannot validate.
- Put the next-test instruction at the end of the response so the user can copy it directly. Do not omit it.

## Required preflight (Bash)

Run from the repository root and preserve the complete output:

```bash
git rev-parse --show-toplevel
git branch --show-current
git status --short
git rev-parse HEAD
git log -5 --oneline
go version
go env GOVERSION
go env GOMOD
gofmt -l .
```

Do not reset, clean, stash, or overwrite pre-existing user modifications. Stop before writing if the branch is not `main` or if the worktree contains changes that have not been identified and protected.

## Focused P0 regression group: Background / feImage lifecycle

The current high-priority verification target is nested snapshot restoration, deferred cleanup ordering, owner-surface rollback, and temporary pixel-budget balance. Run the exact new callback regression first:

```bash
go test -run '^TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks$' -count=1 -parallel=1 -v -timeout=180s .
```

Then run the related lifecycle regressions:

```bash
go test -run '^(TestBackgroundAfterRestoreCallbacksPreserveRegistrationOrder|TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks|TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds|TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure)$' -count=1 -parallel=1 -v -timeout=180s .
```

After focused tests pass, continue with:

```bash
go build ./...
go vet ./...
go test ./... -count=1 -timeout=300s
go test -race ./... -count=1 -timeout=300s
```

Race testing should be interpreted against documented API concurrency guarantees; do not assume arbitrary mutable renderer objects are safe for concurrent use.

## Coverage

```bash
go test ./... -coverprofile=coverage.out -count=1
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Review uncovered core and error-handling paths; do not treat a percentage alone as acceptance.

## Fuzzing

Discover actual fuzz targets before running them:

```bash
go test ./... -list '^Fuzz'
```

For each implemented target, run a bounded campaign, for example:

```bash
go test . -run '^$' -fuzz '^FuzzParseSVG$' -fuzztime=30s
```

Replace the example target only with an existing target name. Preserve every crashing input as a regression corpus entry.

## Benchmarks

Discover and run actual benchmarks rather than assuming names:

```bash
go test ./... -run '^$' -bench=. -benchmem
```

Keep setup outside the measured loop where appropriate and compare results against a recorded baseline.

## Result recording rules

For each run record: timestamp, exact HEAD, Go version, exact command, exit code, complete log path, and status (`PASS`, `FAIL`, or `NOT RUN`). Timeouts, environment failures, interrupted runs, and unavailable tools are `NOT RUN` or `FAIL` as appropriate, never `PASS`. A targeted pass does not imply package-wide or full-suite success.

## Current execution checkpoint (2026-12-28)

- Remote source inspection confirmed the `main` branch ref and HEAD `00efab111ecb16fa514cf4e443ca8d7009679a3f` at inspection time.
- `go.mod` declares Go 1.26.0.
- Source/test audit found `appendBackgroundAfterRestore` in `engine.go`, plus `TestBackgroundAfterRestoreCallbacksPreserveRegistrationOrder` and `TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks` in `background_test.go`.
- **No Go command was executed in this remote GitHub editing environment.** Focused tests, build, vet, full suite, race, coverage, fuzz, and benchmarks remain unverified. The user's reported local Go 1.26.5 availability is not evidence that these current HEAD tests passed.
- The latest commits do not establish runtime acceptance. Do not increase SVG 2 or SVG 1.1 conformance status from this checkpoint.


## User-reported build checkpoint (2026-12-28)

- **Command:** `go build ./...`
- **Reported result:** PASS, exit code 0 (user-provided local result).
- **Interpretation:** all packages compiled in the user's environment for the checked-out worktree. This is compile evidence only; it does not execute rendering or lifecycle tests.
- **Evidence limitation:** the report did not include the exact local HEAD, Go version stdout, or full build log. Do not attribute this result to a specific commit SHA beyond the user's current worktree.
- **Next required run:** execute the focused P0 Background/feImage lifecycle group above with `-count=1 -parallel=1 -v -timeout=180s`; preserve the complete output. Only after that passes should the broader Background/Pattern tests and full suite be considered.


## User-reported test-binary compilation checkpoint (2026-12-28)

- **Command:** `go test -run '^$' -count=1 -timeout=120s .`
- **Reported result:** PASS, exit code 0 (user-provided local result).
- **Classification:** package test compilation / test-binary startup only. The regular expression `^$` selects no test functions, so this run does not exercise assertions, rendering, Background/feImage cleanup, or resource rollback.
- **Combined evidence:** the user has also reported `go build ./...` PASS. Both are compile-level checks; neither establishes runtime regression success.
- **Next required run:** execute the P0 lifecycle group below. Keep `-count=1 -parallel=1` and the full verbose log so cleanup ordering and any first failing assertion are visible.


## User-reported retry failure checkpoint (2026-12-28)

- **Test:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`
- **Reported result:** FAIL, exit code 1 at `background_test.go:6359`. First-attempt rollback assertions completed, including `budget.usedPixels == baseline`, but the retry failed while allocating an SVG filter intermediate raster with `ErrTemporaryPixelLimit`.
- **Interpretation:** The observed failure is in retry-time peak allocation or resource lifetime, not a demonstrated residual pixel count at the post-failure assertion. The exact rejected allocation is not yet known.
- **Diagnostic setup:** The focused regression test enables `GO_SVG_TEMP_PIXEL_TRACE=1` internally with `t.Setenv`; no shell setup is required.
- **Test command:**

```bash
go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=180s .
```

- Inspect the test's diagnostic output directly. Compare primitive-enter/exit/skip events and the `used` reservation values across the first attempt and retry. Do not increase the fixture budget or weaken its expected failure until the peak allocation sequence is understood.
- **Evidence boundary:** This is a user-reported FAIL. The in-test trace rerun is pending; no Go command was executed by the remote GitHub editing environment.


## User-reported nested feImage retry and backdrop-isolation failures (2026-12-28)

- **Command scope:** five focused regressions covering mixed New/Accumulate retry, contextual Pattern cache retention, multi-level BackgroundAlpha retry, nested backdrop isolation, and dual BackgroundImage/BackgroundAlpha reads.
- **Reported FAIL details:**
  - `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`: retry allocation rejected by `ErrTemporaryPixelLimit` at `background_test.go:6359`.
  - `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`: retry rejected by `ErrTemporaryPixelLimit` at `background_test.go:6808`.
  - `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`: four pixels changed from the expected half-alpha red caller backdrop; actual pixel reported as `RGBA{0xac,0x60,0x68,0xb4}`.
  - No failure was printed for the contextual Pattern cache test or the single BackgroundImage/BackgroundAlpha isolation test in this user-provided output; this is not an independent PASS record.
- **Diagnostic setup:** The focused regression test enables `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` internally with `t.Setenv`; no shell setup is required.

- **Test command:**

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' -count=1 -parallel=1 -v -timeout=300s .
```

- **Trace interpretation:** correlate `primitive-enter/exit/skip` and live pixel reservations with `background-stack` snapshot/scope transitions, `snapshot-publication-discarded`, `snapshot-published`, and `background-surface` allocation/rollback events. Identify the first unexpected transition or rejected allocation. Do not relax backdrop pixel assertions or raise the budget to mask the failure.
- **Evidence boundary:** This is a user-reported FAIL. Correlated in-test trace rerun pending; no Go command was executed by the remote editing environment.


## User-reported static analysis checkpoint (2026-12-28)

- **Command:** `go vet ./...`
- **Result:** PASS, exit code 0, as reported by the user in the Go 1.26.5 environment.
- **Scope:** Static analysis only. This result does not establish test execution success, build success, rendering correctness, or SVG conformance.
- **Outstanding regression:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` previously failed during retry with `ErrTemporaryPixelLimit`. Background rollback/callback lifecycle tests and nested feImage retry behavior still require functional test execution. The focused regression enables `GO_SVG_TEMP_PIXEL_TRACE=1` internally; inspect its output if retry fails. Do not raise the pixel budget or weaken assertions.


## User-reported nested feImage regression rerun (2026-12-28, DEV-1059)

The five-test run failed again:

- Mixed-scope outer-failure retry: `ErrTemporaryPixelLimit` at `background_test.go:6359`.
- Multi-level BackgroundAlpha retry: `ErrTemporaryPixelLimit` at `background_test.go:6808`.
- Nested backdrop isolation: actual `RGBA(0x83,0x46,0x86,0xc3)` instead of the original half-alpha red backdrop.
- Dual-backdrop isolation: actual `RGBA(0xac,0x60,0x68,0xb4)` instead of the original half-alpha red backdrop.
- The Pattern-cache test was not reported as failing in this combined output; this is not an independent PASS.

The earlier run did not include the in-test diagnostic setup, so it provides no allocation rejection stack or correlated Background/cache lifecycle events. The focused regression now enables both trace variables internally; run that test directly before changing production semantics. Do not increase the temporary pixel limit or weaken assertions. No production fix or new functional PASS is claimed.


## Full-suite regression report (2026-12-28, DEV-1060)

User-reported command `go test ./... -count=1 -timeout=300s` failed. Visible failures include composed-affine nested SVG BackgroundAlpha/BackgroundImage filterRes pixel mismatches; a nested New-group BackgroundImage publication alpha mismatch (192 vs approximately 239); nested feImage retry budget failures; caller-backdrop contamination in multi-level nested feImage reads; and a composed rotation/shear BackgroundAlpha publication alpha mismatch (210 vs approximately 220). The report was truncated during `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry`, so no claim is made about the unseen tail.

These symptoms span affine/filterRes sampling, nested New-scope publication, feImage read isolation, and retry surface lifetime. A shared lifecycle cause is possible but unproven. The full-suite command did not enable diagnostic tracing. The focused regression now enables both trace variables internally; run the focused test and inspect its output directly. Do not change the pixel budget or weaken assertions. No production fix or new functional PASS is claimed.


## Background rollback lifecycle group (2026-12-28, DEV-1061)

The user-reported seven-test command exited 1. Only `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` was reported failing, at the retry after the expected first failure: allocating an SVG Filter intermediate raster returned `ErrTemporaryPixelLimit`. The other six tests were not listed as failures in this combined run; they have not been independently rerun.

The failing fixture checks that temporary pixel reservations return to baseline and that Background/filter/feImage stacks are restored before retry. Therefore the remaining failure cannot be labeled a simple counter leak from this output alone. The exact retry allocation peak and live surfaces remain unknown because the earlier run did not enable tracing. The focused regression now sets `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` internally. The next run uses its single-line test command recorded above.


## Test command format correction (2026-12-29)

Earlier diagnostic examples in this guide used compound shell commands with `git pull`, `set -o pipefail`, redirection, and `tee`. Those examples are superseded by the mandatory user command-format preference at the top of this guide. Do not copy or reuse those forms. Set diagnostic environment variables inside the Go test with `t.Setenv`; provide only a single-line plain `go test ...` command. Do not add output redirection, pipelines, or log capture.


## User-reported mixed-scope retry failure (2026-12-29, DEV-1062)

- **Exact command:** `go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=240s .`
- **Reported result:** FAIL, exit code 1; retry fails at `background_test.go:6359` while allocating an SVG Filter intermediate raster: `ErrTemporaryPixelLimit`.
- **Fixture history:** Recent main commits narrowed the inner Filter region and inner target to 1×1, removed an unnecessary SourceGraphic dependency, constrained the nested feImage raster, and retained a 27-pixel budget headroom to isolate the intended outer-stage failure. The latest reported retry still fails.
- **What is established:** The test's first-attempt cleanup assertion checks `budget.usedPixels == baseline` before retry. This rules out a simple residual counter delta at that assertion, but does not establish the retry's simultaneous live-surface peak.
- **What remains unknown:** The user's report does not include the `[temporary-pixel-trace] reject` line or its Go stack, so the rejected request size, used count, and exact allocation caller are unavailable. Do not infer a production lifecycle defect or change the budget from this abbreviated output.
- **Static inspection:** `reservePixels` enforces the render-scoped 16 Mi-pixel limit; `allocate` reserves before constructing an RGBA surface and returns an idempotent release wrapper. Filter invocation outputs may remain reserved until invocation close. This supports inspecting the actual retry peak rather than assuming last-read release.
- **Decision:** No production code or assertion was changed. No Go command was run by the remote GitHub editing environment. No PASS is claimed. CI is ignored per project policy.
- **Next evidence required:** Rerun the focused test and provide the complete diagnostic output around the first `[temporary-pixel-trace] reject` record, including the printed stack and preceding allocation/release records. The test already enables both diagnostic switches internally; do not set shell environment variables.

**Next test:**

```bash
go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=240s .
```


## User-reported multi-level feImage retry and backdrop contamination (2026-12-29, DEV-1063)

The user's five-test run reported:
- Mixed New/Accumulate retry still fails with `ErrTemporaryPixelLimit` at `background_test.go:6359`.
- Multi-level BackgroundAlpha failure cleanup restores the recorded stacks/counters, but its retry fails with `ErrTemporaryPixelLimit` at `background_test.go:6808`.
- Multi-level nested BackgroundAlpha rendering changes the caller's expected half-alpha red backdrop to `RGBA{0x83,0x46,0x86,0xc3}`.
- Multi-level nested dual BackgroundImage/BackgroundAlpha rendering changes it to `RGBA{0xac,0x60,0x68,0xb4}`.
- The output does not report the contextual Pattern-cache test or the simpler nested backdrop-scope test as failures; this is not an independent PASS record.

**Diagnostic improvement:** the two failing multi-level tests now set `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` internally with `t.Setenv`. This makes the retry allocation reject stack and the Background snapshot/scope transitions available without shell environment setup.

**Current diagnosis:** the retry failures and visible backdrop contamination are separate observable symptoms. The exact first rejected allocation and the first incorrect Background frame transition are not present in the abbreviated user output. No production semantics or pixel assertions were changed; no Go command was run by the remote editing environment.

**Next step:** run the focused tests with `-v` and provide the complete trace from the first `[temporary-pixel-trace] reject` through the matching Background snapshot unwind. Correlate `feimage-enter`, `snapshot-push`, `snapshot-publication-discarded`, `snapshot-published`, `snapshot-restored`, and `scope-restored` events.

**Next test:**

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' -count=1 -parallel=1 -v -timeout=300s .
```


## User-reported Background rollback lifecycle verification (2026-12-29)

- **Command:** `go test -run '^(TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds)$' -count=1 -parallel=1 -v -timeout=180s .`
- **Reported result:** PASS, exit code 0, as supplied by the user.
- **Scope:** five tests directly exercise deferred rollback ordering, nested snapshot unwind, owner-surface rollback, skipped snapshot restore isolation, and deferred Background scope restoration. This is a focused runtime regression pass only; it does not establish the nested feImage retry, multi-level backdrop isolation, full package, full suite, race, or SVG conformance status.
- **Execution evidence boundary:** the command output was summarized by the user; no local Go command was executed by the remote GitHub editing environment, and no exact HEAD/Go-version stdout accompanied the report.
- **Next test:** exercise the callback-chain regression introduced by DEV-1057: `go test -run '^TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks$' -count=1 -parallel=1 -v -timeout=180s .`

## User-reported feImage cleanup callback verification (2026-12-29, DEV-1064)

- **Callback regression:** `go test -run '^TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks$' -count=1 -parallel=1 -v -timeout=180s .` — PASS, exit code 0, as reported by the user.
- **Related lifecycle group:** `go test -run '^(TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds)$' -count=1 -parallel=1 -v -timeout=180s .` — PASS, exit code 0, as reported by the user.
- The callback test checks preservation and exactly-once execution of an additional snapshot cleanup callback, caller-frame restoration, owner surface/release rollback, and temporary pixel budget restoration. The five-test group checks deferred scope/snapshot unwind and owner rollback paths.
- These are focused user-reported runtime passes only. They do not establish the nested feImage retry allocation, multi-level backdrop isolation, full package/full suite, race, fuzz, benchmark, or SVG conformance status. No local Go command was executed by the remote GitHub editing environment; exact local HEAD and Go version stdout were not included in the report.
- Next: run the combined callback/rollback lifecycle group, then resume the previously failing nested feImage retry and backdrop-isolation diagnostics. Do not raise the pixel budget or weaken pixel assertions.

**Next test:**

```bash
go test -run '^(TestBackgroundAfterRestoreCallbacksPreserveRegistrationOrder|TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks|TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds)$' -count=1 -parallel=1 -v -timeout=240s .
```

## User-reported build, vet, and callback/rollback lifecycle verification (2026-12-29)

- `go build` — PASS, all packages/build targets reported successful by the user.
- `go vet` — PASS, reported successful by the user.
- Seven-test callback/rollback lifecycle command — PASS, exit code 0:

```bash
go test -run '^(TestBackgroundAfterRestoreCallbacksPreserveRegistrationOrder|TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks|TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds)$' -count=1 -parallel=1 -v -timeout=240s .
```

- The reported output confirms all seven named tests passed; `TestBackgroundCaptureFailureRollsBackNewOwnerSurface` also passed both allocation-failure and child-render-failure subtests.
- These are user-reported local results. The remote GitHub editing environment did not execute build, vet, or tests; exact local HEAD and Go version stdout were not supplied. No full-suite, race, fuzz, benchmark, coverage, or SVG conformance pass is inferred.
- The nested feImage retry allocation and multi-level caller-backdrop contamination failures remain open. The affected tests already enable temporary-pixel and Background/Pattern diagnostics internally. Next run the focused retry/isolation group and inspect the first reject plus the first unexpected snapshot/scope transition before changing production behavior.

**Next test:**

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' -count=1 -parallel=1 -v -timeout=300s .
```


## User-reported retry regression PASS (2026-12-29)

- **Test:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`
- **Command:** `go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=180s .`
- **Result:** PASS, exit code 0, as reported by the user.
- **Trace interpretation:** The first apply intentionally reaches the injected outer `feBlend` allocation failure: a 4-pixel request is rejected with 3 pixels remaining. The test then verifies destination and root-backdrop preservation, restoration to the caller's innermost Accumulate frame, baseline pixel reservation, and empty filter/use recursion stacks. It removes the injected outer failure and retries under the same mixed New/Accumulate scope chain; retry succeeds, leaves no temporary reservation, and each caller-owned scope unwinds to its exact parent.
- **Conclusion:** This closes the previously reported retry failure for this one regression. The reject in the first attempt is expected fixture behavior, not a failing test result. No budget increase or weakened assertion was made.
- **Evidence boundary:** The result is user-reported; exact local HEAD and Go version stdout were not included. This is not evidence that the remaining multi-level BackgroundAlpha retry or dual-backdrop isolation tests pass, and it does not establish full-suite or conformance status.


## User-reported BackgroundImage publication regression PASS (2026-12-29)

- **Command:** `go test -run '^(TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackgroundImageFilter|TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackdropFilter)$' -count=1 -parallel=1 -v -timeout=300s .`
- **Result:** PASS, exit code 0, as reported by the user; both named tests passed.
- **Interpretation:** The nested-group BackgroundImage filter result is now composited as a foreground contribution when its final primary primitive is `feComposite`, instead of incorrectly replacing the existing backdrop. The companion BackgroundAlpha/backdrop case also remains passing.
- **Implementation:** commits `c1f5631ebcdf9cee56b7d9b2a951b748f0594df0` and `931e746867fd8f6416b743c557ae9da690d6a4c5` update the filter-level and capture-wrapper classification consistently.
- **Evidence boundary:** This is a user-reported focused regression pass. The remote editing environment did not execute Go commands; it is not a full-suite, race, fuzz, benchmark, or SVG conformance result. The multi-level feImage retry and dual-backdrop isolation failures remain separate open work.

**Next test:**

```bash
go test -run '^(TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackgroundImageFilter|TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackdropFilter|TestFirstFeMergeImplicitSourceGraphicAndBackgroundImageRespectSubregion|TestFeMergePreservesBackgroundImageAndAlphaInputOrder|TestFeCompositeArithmeticCanCopyBackgroundImageWithBackgroundAlphaInput)$' -count=1 -parallel=1 -v -timeout=300s .
```


## User-reported feMerge BackgroundImage/BackgroundAlpha order failure (2026-12-29)

- **Command:** `go test -run '^(TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackgroundImageFilter|TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackdropFilter|TestFirstFeMergeImplicitSourceGraphicAndBackgroundImageRespectSubregion|TestFeMergePreservesBackgroundImageAndAlphaInputOrder|TestFeCompositeArithmeticCanCopyBackgroundImageWithBackgroundAlphaInput)$' -count=1 -parallel=1 -v -timeout=300s .`
- **User-reported result:** four tests passed; `TestFeMergePreservesBackgroundImageAndAlphaInputOrder` failed because the BackgroundImage-over-BackgroundAlpha output red channel was 191, expected near 255.
- The two nested-group publication tests, the feMerge subregion test, and the feComposite arithmetic test all passed in the same run.
- **Investigation status:** the dependency planner records each feMergeNode input as a separate `merge` edge, and both filter-level and capture-wrapper replacement classifiers scan the dependency plan for BackgroundAlpha. The observed value therefore must not be attributed to the already-fixed feComposite classification without further evidence.
- **Diagnostic instrumentation committed:** the failing test now enables its trace internally with `t.Setenv`, records complete output RGBA for both input orders, and emits BackgroundAlpha input and per-node feMerge accumulation pixels through the existing diagnostic channel. Final compositor traces also expose the replacement flag. Assertions are unchanged.
- **Follow-up diagnostic correction:** the first trace sampled `Bounds().Min` (`(-1,-1)`), which is outside the captured device backdrop `(0,0)-(2,2)` and therefore misleadingly reported transparent input pixels. The trace now samples device pixel `(0,0)` for BackgroundAlpha and each merge node, matching the pixel asserted by the test. The generic BackgroundImage trace had already shown a half-alpha red pixel at `(0,0)`.
- **No production rendering behavior changed in this diagnostic step.** Do not weaken the expected pixel checks. Re-run the focused test and use the corrected samples to distinguish captured input alpha/color, linearRGB merge accumulation, and final backdrop compositing before making a behavioral fix.

**Next test:**

```bash
go test -run '^TestFeMergePreservesBackgroundImageAndAlphaInputOrder$' -count=1 -parallel=1 -v -timeout=300s .
```


## feMerge BackgroundImage/BackgroundAlpha order regression — resolution (2026-12-29)

The corrected device-pixel trace established that both inputs are populated: BackgroundAlpha is transparent black with alpha 128, and BackgroundImage is premultiplied half-alpha red `RGBA{128,0,0,128}`. Each feMergeNode receives the corresponding input in document order. The primitive uses the SVG initial `color-interpolation-filters: linearRGB` behavior; its source-over accumulation is converted back to premultiplied sRGB before the filter output is composited over the original backdrop.

The user's rerun reported final `RGBAAt(0,0)` values of `RGBA{191,0,0,224}` for BackgroundAlpha then BackgroundImage, and `RGBA{148,0,0,224}` for the reverse order. These values preserve the expected painter-order difference. The previous test expected red channels near 255 and 109, incorrectly treating premultiplied output channels as though they were unassociated colors and not accounting for linearRGB blending.

The regression now checks the complete premultiplied RGBA pixels with a ±2 channel tolerance and retains an order-difference assertion. The temporary feMerge-specific trace and test-only environment toggle have been removed. No production rendering behavior was changed. The result is user-reported; the remote editing environment did not run Go tests, build, or vet.


## 2026-12-29 verification checkpoint — feMerge and nested BackgroundImage group

- **Command:** `go test -run '^(TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackgroundImageFilter|TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackdropFilter|TestFirstFeMergeImplicitSourceGraphicAndBackgroundImageRespectSubregion|TestFeMergePreservesBackgroundImageAndAlphaInputOrder|TestFeCompositeArithmeticCanCopyBackgroundImageWithBackgroundAlphaInput)$' -count=1 -parallel=1 -v -timeout=300s .`
- **Reported result:** PASS, all five tests, as supplied by the user.
- The feMerge order test reports premultiplied RGBA `{191,0,0,224}` for BackgroundAlpha then BackgroundImage and `{148,0,0,224}` for the reverse order. This confirms the corrected linearRGB/premultiplied assertions; no production renderer behavior changed in this slice.
- **Closed:** DEV-1065's focused assertion regression and the paired nested BackgroundImage publication regressions.
- **Still open:** multi-level nested feImage BackgroundAlpha retry allocation and caller-backdrop isolation, including the dual BackgroundImage/BackgroundAlpha read chain. Keep the existing internal diagnostic switches and pixel assertions; do not raise the budget.
- **Evidence boundary:** this is a user-reported focused test PASS. The remote GitHub editing environment did not execute gofmt, build, vet, or tests. No full-suite, race, fuzz, benchmark, or SVG conformance result is inferred.

**Next test:**

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' -count=1 -parallel=1 -v -timeout=300s .
```


## User-reported nested feImage retry failure (2026-12-29, latest rerun)

- **Exact command:** `go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface)$' -count=1 -parallel=1 -v -timeout=240s .`
- **User-reported result:** FAIL, exit code 1. Two failures were printed:
  - `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`, retry assertion at `background_test.go:6359`.
  - `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`, retry assertion at `background_test.go:6808`.
- Both retry errors are `svg2image: temporary rendering surfaces exceed pixel budget`. The user output did not include the in-test `[temporary-pixel-trace] reject` record, its stack, or the preceding allocation/release events.
- The other four named tests were not printed as failures in this run. They are not recorded as independent PASS results from this evidence.
- **What this establishes:** the expected first-attempt failure/cleanup path is followed by a retry that still cannot reserve its peak temporary raster working set. The error alone does not prove a leaked reservation: the test's baseline counter assertion occurs before retry, and the rejected allocation's requested pixels plus simultaneous live reservations are not present in the report.
- **Do not:** increase `maxTemporarySurfacePixels`, alter the fixture headroom, weaken rollback assertions, or infer a specific leaked surface without the reject trace.
- **Next diagnostic:** rerun the two failing tests alone with `-v` and provide the complete output from the first `[temporary-pixel-trace] reject` through the retry failure, including stack and allocation/release records. Both tests already configure diagnostics internally; no shell environment setup is needed.
- **Execution boundary:** this is a user-reported FAIL. The remote GitHub editing environment did not execute Go commands. No production fix or new PASS is claimed.

**Next test:**

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry)$' -count=1 -parallel=1 -v -timeout=240s .
```


## DEV-1041 — multi-level BackgroundAlpha retry fixture correction (2026-12-29)

- **User-reported latest result:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` passed. Its first outer feBlend budget rejection is expected; the subsequent retry under the same mixed Background scope chain succeeded.
- **Remaining test:** `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry` failed at `makeBackgroundAlphaSurface` before the inner filter's first primitive. The trace showed `used=maxTemporarySurfacePixels-3` with a 4-pixel request. Cleanup restored the original baseline, so this trace does not show a leaked reservation.
- **Root cause:** the old fixture baseline (`maxTemporarySurfacePixels-19`) caused the first attempt to fail while eagerly materializing BackgroundAlpha. Truncating the inner filter to its first child leaves that child's BackgroundAlpha dependency intact, so retry repeats the same failing setup and cannot succeed.
- **Test-only correction (supersedes the initial max-31 edit):** the first inner primitive is now a `feFlood` producing named result `alpha-read`; the second `feComposite` is the only consumer of `BackgroundAlpha`. The baseline is restored to `maxTemporarySurfacePixels-19`. The first attempt should reserve the eager Alpha surface and then fail allocating the feFlood output; after removing the sole BackgroundAlpha consumer, retry should skip Alpha materialization and allow feFlood to complete under the same budget. Production budget limits, resource ownership, and assertions are unchanged.
- **Verification boundary:** this revised fixture is based on static dependency/lifetime analysis; the remote GitHub editing environment did not run gofmt, build, vet, or tests. Do not record a PASS until the user confirms the first rejection's allocation stack and successful retry.

**Next test:**

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry)$' -count=1 -parallel=1 -v -timeout=240s .
```


## 2026-12-29 — DEV-1041 mixed-scope retry failure reproduced

- **User-reported command:** `go test -run '^(TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds|TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure)$' -count=1 -parallel=1 -v -timeout=180s .`
- **Result:** FAIL, exit code 1. The reported failing assertion is `background_test.go:6359` in `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`: retry failed to allocate an SVG filter intermediate raster because the temporary surface pixel budget was exceeded.
- **Evidence boundary:** the supplied output contains the retry error but not the preceding `[temporary-pixel-trace] reject` stack/allocation sequence. It therefore establishes a retry allocation failure, but does not establish a leaked reservation or identify which still-live surface caused the peak.
- **Historical correction:** this result supersedes the earlier user-reported PASS entry for this test. The earlier PASS remains a valid report for that earlier run only; the current state is failing and must not be treated as closed.
- **Source review:** the current fixture sets `baseline = maxTemporarySurfacePixels - 27`, performs the first intentionally failing outer filter invocation, verifies the budget returns to baseline, truncates the outer filter to its first `feImage`, and retries under the same mixed New/Accumulate scope chain. Filter invocation-owned surfaces are released by `Close()`; Background snapshots and capture-owner rollback may be deferred until descendants unwind. No production change is justified from the final error alone.
- **Next diagnostic:** run the failing test alone. Its test body enables `GO_SVG_TEMP_PIXEL_TRACE` and Pattern tracing with `t.Setenv`; no shell environment setup is required. Preserve the first reject stack and all surrounding reserve/release and Background-frame trace lines. Do not change the pixel budget, fixture headroom, or assertions before identifying the retry allocation's live owners.
- **Remote execution boundary:** GitHub source inspection was performed against `main`; this environment did not execute Go commands. No local test/build/vet PASS is claimed for this round.

**Next test:**

```bash
go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 — DEV-1041 mixed-scope retry failure reconfirmed

- **User-reported command:** `go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=240s .`
- **Result:** FAIL, exit code 1. The first-attempt rollback checks reached the retry; retry failed at `background_test.go:6359` with `allocate SVG filter intermediate raster: svg2image: temporary rendering surfaces exceed pixel budget`.
- **Current test instrumentation:** the test itself sets `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage`; no shell environment setup is needed. The pasted failure summary does not include the first `[temporary-pixel-trace] reject` record, requested/used/remaining pixel counts, stack, or surrounding allocate/release events.
- **Source review:** `allocateSVGFilterRasterSurface` wraps the budget allocation error; `temporarySurfaceBudget.reservePixels` rejects only when the requested surface exceeds the remaining render-wide pixel allowance. The pre-retry assertion at line 6350 checks `usedPixels == baseline`, so a simple persistent counter leak at that checkpoint is not demonstrated. A retry-time peak working set or an ownership/lifetime issue remains possible.
- **Do not:** increase `maxTemporarySurfacePixels`, change the fixture's `baseline`, weaken cleanup assertions, or infer a production defect without the rejected allocation's stack and preceding reservation sequence.
- **Next diagnostic:** rerun the same focused command and retain the complete verbose output, beginning at the first `[temporary-pixel-trace] reject` and including all allocation/release records through the retry error. The test already enables both traces internally.
- **Execution boundary:** this is user-reported FAIL. GitHub source inspection confirms the diagnostic code and test setup, but the remote editing environment has no local Bash worktree/Go toolchain and did not execute tests. No fix or PASS is claimed.

**Next test:**

```bash
go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=240s .
```


## 2026-12-29 — DEV-1068 nested-viewport Pattern content raster failure

- **User-reported full-suite result:** `go test ./... -json -timeout=300s` failed with 1,049 failing tests in the user's summarized run. The retained failure is `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes`. User also reports `go vet ./...` PASS. The full JSON stream was truncated; this entry does not infer the other failures from the count.
- **Trace evidence:** the first nested SVG activates a `12×12` viewport with origin `(10,20)`. Pattern percentages resolve to `x=3`, `width=6`, `height=12`; its tile raster is `(0,0)-(24,48)`. The content builder reports `paintedPixels=0` and an empty alpha bound. The subsequent samples are transparent. The test expects marks in both nested viewports and then the restored root viewport.
- **Cache review:** `newPatternContextKey` already records viewport origin, width, height, target bounds, target matrix, and raster scale as exact float bit patterns. The available trace therefore does not establish a missing viewport field or prove a cache-key collision. The immediate observed failure is that the generated tile content is empty.
- **Next source focus:** reconcile `contentTransformForTile`, `contentUserTransformForTile`, nested-SVG viewBox transforms, and the Pattern content coordinate basis. In particular, the trace's non-zero viewport origin and the content raster transform must be checked against the expected device-space positions; do not assume the test name proves cache-key failure.
- **Do not:** clear or bypass the cache, alter expected pixels, change pixel budgets, or relax the root-viewport restoration checks. Keep this as an open P0 until the transform is proven and the focused test passes.
- **Execution boundary:** full-suite failure and vet PASS are user-reported. GitHub source inspection only; no local Go test/build/vet was executed by the remote editing environment.

**Next test:**

```bash
go test -run '^TestPatternViewportCacheSeparatesMultipleNestedViewBoxes$' -count=1 -parallel=1 -v -timeout=180s .
```


## User-reported mixed-scope retry trace (2026-12-29, latest)

- **Exact command:** `go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=180s .`
- **Result:** PASS, as reported by the user. The same run also reports `go build` and `go vet` PASS.
- **Trace finding:** On the first attempt, the outer linearRGB `feBlend` requests a 4-pixel surface with only 3 pixels remaining; the budget correctly rejects it. The nested snapshots/scopes unwind, the lazily-created owner Background surface is rolled back, and the temporary reservation returns to the recorded baseline `16777189`.
- **Retry finding:** The same mixed New/Accumulate scope chain is re-entered and completes. Snapshot and scope frames restore in LIFO order; the final reservation returns to the same baseline. No evidence of a residual pixel reservation is present in this trace.
- **Interpretation:** The initial budget rejection is the intentional failure stimulus, not a test failure. This PASS supersedes the earlier retry-FAIL report for this execution, but does not by itself rule out intermittent behavior or verify the other nested backdrop isolation cases.
- **Evidence boundary:** User-reported local execution; exact local HEAD and Go version were not included. The remote GitHub editing environment did not execute Go commands. No coverage or conformance percentage is inferred.
- **Next focused regression:** `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`, to verify that multi-level Background scopes do not alter the caller's backdrop.


## 2026-12-29 — multi-level nested feImage Background scope isolation PASS

- **User-reported result:** `TestMultilevelNestedFeImageBackdropScopesRemainIsolated` PASS; `gofmt -w engine.go background_test.go` completed successfully (exit 0).
- **Coverage meaning:** the nested middle/leaf feImage path reads BackgroundAlpha in independently-created Background scopes while reusing a shared static Pattern. The test's pixel assertions confirm the caller's half-alpha red backdrop remains unchanged after the nested render chain.
- **Change boundary:** this report confirms formatting completed for the two named files; it does not establish which source lines changed. No production behavior change, build, vet, full-suite, race, or coverage result is claimed in this checkpoint.
- **Next focused regression:** dual BackgroundAlpha + BackgroundImage reads through the same multi-level nested feImage chain.

**Next test:**

```bash
go test -run '^TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 full-suite log review — `debug.log`

- `git checkout .` and `git pull`: exit 0; repository reported already up to date.
- `go test -timeout=60s`: FAIL, exit 1. The log contains 598 top-level test failure entries and 472 nested subtest failure entries, followed by a package-wide timeout at 60 seconds while `TestUseReferenceDepthLimitReturnsDocumentTooComplex` was running. The stack is deeply recursive through SVG reference rendering. A 60-second timeout is insufficient to establish the final result of that long-running test; it does not explain away the other assertion failures.
- The reported failures span Filter, viewport, Background/feImage, Marker, Image, ClipPath, Gradient, and Mask. First failures include the composed-affine nested SVG BackgroundAlpha and BackgroundImage cases with explicit filterRes; these need targeted diagnosis rather than a blanket root-cause assumption.
- `go build`: exit 0. `go vet`: exit 0.
- `go test -run '^TestFeMergePreservesBackgroundImageAndAlphaInputOrder$' -count=1 -parallel=1 -v -timeout=300s .`: PASS. Final premultiplied pixels: BackgroundAlpha then BackgroundImage = `RGBA{191,0,0,224}`; reverse order = `RGBA{148,0,0,224}`. The assertion correction accounts for linearRGB accumulation and premultiplied output; no production rendering code changed.
- Do not infer that tests absent from the failure list passed: the full-suite command was not verbose and was terminated by the package timeout.

**Next focused test:**

```bash
go test -run '^TestPatternViewportCacheSeparatesMultipleNestedViewBoxes$' -count=1 -parallel=1 -v -timeout=180s .
```


## Package-timeout isolation follow-up

The 60-second full-suite timeout occurred while `TestUseReferenceDepthLimitReturnsDocumentTooComplex` was active. The captured stack contains deep nested SVG reference-rendering frames and repeated `collectCSSRules` calls reached through `nodeProperty`. This suggests expensive recursive work but does not by itself prove a missing depth guard or an infinite loop. Isolate the test before modifying reference-depth behavior or CSS traversal.

**Next test:**

```bash
go test -run '^TestUseReferenceDepthLimitReturnsDocumentTooComplex$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 corrected full-suite timeout interpretation and affine filterRes failures

- Current root `debug.log` records `go test -timeout=60s` FAIL with 598 top-level test failures before the package-wide timeout. The timeout interrupted `TestUseReferenceDepthLimitReturnsDocumentTooComplex` after that test had been running for about 1 second; the package had already consumed the 60-second global budget.
- The isolated command `go test -run '^TestUseReferenceDepthLimitReturnsDocumentTooComplex$' -count=1 -parallel=1 -v -timeout=180s .` passes in about 1.39 seconds. Therefore the evidence does not support treating this test as the source of the full-suite delay. Do not change reference-depth behavior or CSS traversal based on that stack.
- `go build` and `go vet` both exit 0 in this log.
- First targeted failures are `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and `TestComposedAffineNestedSVGRegionScopesBackgroundImage`: device-raster subtests pass, while filterRes and anisotropic fractional filterRes subtests fail. The observed pixel values indicate that the transformed Background input is sampled differently in the intermediate raster path. The exact defect (region predicate, raster mapping, or bilinear tap filtering) is not yet established.
- Other failures include transformed BackgroundAlpha edge coverage and nested feImage temporary-surface retry behavior. Keep them separate pending targeted reproduction.

**Next test:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 — DEV-1068 focused nested-viewport Pattern recheck

- **User-reported command:** `go test -run '^TestPatternViewportCacheSeparatesMultipleNestedViewBoxes$' -count=1 -parallel=1 -v -timeout=180s .` — PASS; `ok github.com/jilieryuyi/go-svg 0.501s`.
- The same root `debug.log` records `go build` and `go vet` exit 0, plus successful `git checkout .` / `git pull` (`Already up to date.`).
- The test verifies Pattern percentage resolution in two nested SVG viewBoxes with distinct non-zero origins and dimensions, checks painted marks and transparent gaps in each nested scope, and verifies restoration of the root viewport Pattern period after both nested scopes exit.
- This PASS supersedes the earlier retained failure for this exact test on the current reported run. It does not resolve the remaining full-suite failures or establish overall Pattern conformance. No coverage percentage is changed; the remote environment did not execute Go commands.

**Next focused group:**

```bash
go test -run '^(TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 — DEV-1068 sibling viewport/cache isolation

- **User-reported command:** `go test -run '^(TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins)$' -count=1 -parallel=1 -v -timeout=180s .` — PASS; package result `ok github.com/jilieryuyi/go-svg 0.257s`.
- Both named tests ran and passed. The render-level test verifies same-size sibling SVG viewports with different origins do not reuse percentage Pattern phase/tiles and that the root viewport mapping is restored. The cache-level test verifies viewport dimensions/origins differentiate cache keys and allocated tiles, and `close()` releases the reserved pixels.
- The same root `debug.log` records `go build` and `go vet` exit 0. This is not a full-suite run and does not close DEV-1068 or change SVG coverage percentages.

**Next focused group:**

```bash
go test -run '^(TestPatternViewBoxPreserveAspectRatioAlignmentMatrix|TestPatternViewBoxSliceHonorsAlignment|TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternContentIsClippedToTileBounds)$' -count=1 -parallel=1 -v -timeout=180s .
```

## 2026-12-29 — Pattern tile-origin regression and pending fix (DEV-1068)

- User-run focused group: TestPatternViewBoxPreserveAspectRatioAlignmentMatrix PASS (all 18 meet/slice alignments); TestPatternViewBoxSliceHonorsAlignment PASS; TestPatternContentIsClippedToTileBounds PASS; TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins FAIL. The failure reports missing Pattern marks in both siblings and red leakage across the non-zero-origin sibling's expected transparent cells.
- go build and go vet passed in the same user log. The focused test command exited 1.
- Source diagnosis: contextual tile rasterization omitted the translation from absolute user-space Pattern content coordinates into the tile-local raster for the userSpaceOnUse/userSpaceOnUse path. pattern.go was changed to subtract the tile origin before pixel scaling; the inverse mapping on tile sampling remains responsible for restoring user-space placement.
- Code commit: 789009602ed2179949bf53ab56e6995bbab9b955. The correction is runtime-pending; do not record the failing regression as passing until a fresh Go 1.26.5 run confirms it.
- No SVG coverage percentage or conformance-ledger row is changed. This is implementation-level regression work only.

**Next focused verification:**

```bash
go test -run '^(TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins|TestPatternViewBoxPreserveAspectRatioAlignmentMatrix|TestPatternViewBoxSliceHonorsAlignment|TestPatternContentIsClippedToTileBounds)$' -count=1 -parallel=1 -timeout=180s .
```
## 2026-12-29 — Pattern tile-origin follow-up (DEV-1068)

- Latest user `debug.log` for the six-test group: `go build` PASS; `go vet` PASS. `TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins`, `TestPatternContextCacheSeparatesViewportDimensionsAndOrigins`, the 18-case ViewBox alignment matrix, slice alignment, and tile clipping PASS. `TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins` FAIL; package exit code 1.
- Root cause of this new regression: the preceding change translated all userSpaceOnUse/userSpaceOnUse Pattern content by `-p.x/-p.y`. In the failing test, the active viewport origin is zero, p.x resolves to 3, and the child rect starts at zero; translating it by -3 moves its coverage outside the canonical tile.
- Follow-up change commit 376220a2d7002e183e36d5c5e0ff7f12d103284e applies the translation only when the active viewport origin is non-zero. This narrowing is not runtime-verified yet.
- Removed the test's GO_SVG_PATTERN_TRACE_ID override in commit 0747d7cc39eee6e3a1949943c6f98173551805cc. The old diagnostic override caused very large per-pixel stderr output; the test's rendering assertions are unchanged.
- No SVG conformance or coverage percentage changes. Both commits require a fresh local Go 1.26.5 build/test run.

**Next focused verification:**

```bash
go test -run '^(TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins|TestPatternViewBoxPreserveAspectRatioAlignmentMatrix|TestPatternViewBoxSliceHonorsAlignment|TestPatternContentIsClippedToTileBounds)$' -count=1 -parallel=1 -timeout=180s .
```
## 2026-12-29 — latest Pattern sibling ViewBox rerun (DEV-1068)

- `git pull`, `go build`, and `go vet` PASS. The six-test Pattern verification group fails only `TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins`; expected first-sibling marks at (7,3) and (13,3) are transparent. The test process exits 1.
- The conditional `-p.x/-p.y` shift based on non-zero viewport origin is insufficient: it avoids the all-zero-origin sibling regression but fails the first sibling in the mixed-origin ViewBox test. The fixtures also differ in Pattern child x (`rect x=3` versus omitted x=0), so do not infer a correct general rule from viewport origin alone.
- Next diagnostic should record one/few selected samples only: resolved Pattern tile origin/period, active viewport dimensions and viewBox origin, target CTM, content raster transform, sample phase/tile pixel, and resulting pixel. Avoid enabling unrestricted per-pixel Pattern tracing.
- DEV-1068 remains OPEN. No coverage or SVG conformance percentage changed.

**Next focused verification:**

```bash
go test -run '^(TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins|TestPatternViewBoxPreserveAspectRatioAlignmentMatrix|TestPatternViewBoxSliceHonorsAlignment|TestPatternContentIsClippedToTileBounds)$' -count=1 -parallel=1 -timeout=180s .
```

## DEV-1068 — bounded sibling Pattern sample trace (2026-12-29)

The failing `TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins` now enables its own diagnostic filters with `t.Setenv`: Pattern ID `origin-sensitive` and sample point `7,3`. This traces one sample while retaining the build/content-map/content-viewport records needed to interpret it. Do not set diagnostic environment variables in the shell. The companion zero-origin sibling viewport test runs in the same focused command for comparison. No production transform was changed; the issue remains open pending trace evidence.

```bash
go test -run '^(TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1068 — interpretation of bounded trace (2026-12-29)

Latest log: the zero-origin sibling viewport companion passes; the mixed-origin ViewBox test fails. For first sibling sample (7.5,3.5), Pattern tile origin=(3,0), size=(6,8), content raster transform=scale(4,4) with no translation, painted alpha bounds x=12..19. The sampler subtracts canonical phase (3,0), maps to tile point (0.5,3.5), and reads transparent pixel (2,14). The second sibling has viewBox origin (10,20), content raster translation e=-12, and painted alpha bounds x=0..7. This confirms a mismatch between content raster placement and canonical-phase sampling. Do not apply an unconditional tile-origin shift: the passing companion has child x=0. Next fix must reconcile coordinate semantics and periodic wrapping, with regression coverage for child x=0/x=3 and zero/nonzero viewBox origins. No production change or test pass is claimed.


## 2026-12-29 — Pattern tile-origin normalization follow-up (DEV-1068)

- Bounded trace showed the first sibling's Pattern tile starts at x=3, the sampler reduces the point by phase 3, but the rasterized child remained at x=3 in the tile image. This caused sampling at tile pixel x=2 to return transparent.
- The correct coordinate invariant is independent of viewBox origin: userSpaceOnUse Pattern content is expressed in the referencing user space, and the tile raster represents the local interval starting at the Pattern x/y. Translate content by `-p.x/-p.y` before pixel scaling for userSpaceOnUse tile/content units.
- The old sibling viewport fixture placed its child at x=0 although the tile began at x=3, yet expected the child to appear inside the tile. Corrected that fixture to `rect x=3`, preserving its purpose as a sibling viewport/cache-isolation test without asserting out-of-tile geometry is visible.
- Source commit: `27a5674bcaad019dfd3425dc0c9d02718c73d708`; fixture commit: `1ef7f567984ef83029f208a30ce7c1526063b8e1`. Runtime verification is pending; the remote environment did not run Go commands.
- DEV-1068 remains OPEN. Do not update coverage or conformance percentages until the focused regression matrix passes.

**Next focused verification:**

```bash
go test -run '^(TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins|TestPatternViewBoxPreserveAspectRatioAlignmentMatrix|TestPatternViewBoxSliceHonorsAlignment|TestPatternContentIsClippedToTileBounds)$' -count=1 -parallel=1 -timeout=180s .
```


## 2026-12-29 — latest DEV-1068 focused Pattern failure (HEAD f9e77b0)

- Command: `go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes)$' -count=1 -parallel=1 -v -timeout=180s .`
- Result: FAIL (exit 1); both tests fail. First: second nested-`<use>` viewport mark missing at x=30. Second: expected marks in both nested viewBoxes are missing and expected gaps are painted.
- The trace isolates a coordinate-frame bug in percentage Pattern sampling. Direct nested ViewBox samples are already in viewBox user coordinates after inverse target mapping, so subtracting the viewBox origin a second time is incorrect. For nested `<use>`, inverse target mapping instead returns source-element coordinates and must be mapped through the `<use>` instance transform into the active viewport user space. The current origin-only subtraction does neither correctly.
- No production code was changed in this verification pass. Do not weaken assertions or apply a global origin adjustment. Next fix must use the actual element-to-active-viewport transform, including `<use>` instance transforms.
- No build, vet, race, coverage, or full-suite result is claimed from this log. The remote GitHub connection cannot execute Go tests.


## 2026-12-29 — latest DEV-1068 Pattern coordinate-frame batch (HEAD 3a13d74)

- Latest root debug.log records go build PASS and go vet PASS.
- Focused command: go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
- Result: FAIL (exit 1): first and second tests fail; sibling-same-size/different-origins control passes.
- Trace: direct nested ViewBox inverse mapping returns element user coordinate x=10.5; subtracting viewport origin 10 changes the sample phase incorrectly. In the use x=90 instance, inverse mapping returns source x=16.5 but active viewport user x=106.5; subtracting viewport origin 100 gives -83.5 and omits the instance placement.
- Required invariant: percentage Pattern sampling must use an explicit mapping from the referencing element's coordinate frame into the active viewport user-space frame. Do not globally remove or apply origin subtraction as a substitute for that mapping. Existing assertions remain unchanged.
- DEV-1068 remains OPEN. No full-suite, race, coverage, or conformance result is claimed. The GitHub remote editing connection does not execute Go tests.

**Next focused verification:**

```bash
go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
```

## 2026-12-29 — DEV-1068 latest Pattern sample trace (HEAD eef81ad)

- Root debug.log records go build PASS and go vet PASS.
- Focused three-test command exits 1: the multiple nested-use viewport test and multiple nested-ViewBox test fail; the sibling same-size/different-origin viewport control passes.
- Direct nested ViewBox sample (10.5,1.5) is inverse-mapped to (10.5,21.5). Subtracting viewport origin (10,20) yields (0.5,1.5), then tile point (3.5,1.5), pixel (14,6), outside the tile's painted alpha bounds. The element-space x phase without that extra subtraction is (10.5-3) modulo 6 = 1.5.
- Nested-use sample (30.5,5.5) inverse-maps to source coordinate (16.5,25.5). The active viewport coordinate must include the `<use x=90>` placement, giving x=106.5. Current origin subtraction instead gives -83.5. This confirms the sampler needs an explicit source-element-to-active-viewport transform, not a scalar origin correction.
- No production changes or assertion changes in this pass. DEV-1068 remains OPEN; full-suite, race, coverage, and SVG conformance are unverified.

## 2026-12-29 — DEV-1068 source-level transform propagation diagnosis

- Latest root `debug.log` still records `go build` PASS and `go vet` PASS, with two focused failures: `TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports` and `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes`. `TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins` passes.
- Source inspection confirms `sampleWithContext` subtracts `viewportOriginX/Y` from inverse-mapped sample coordinates whenever Pattern x/y are percentages. For a nested ViewBox, the inverse target mapping already returns coordinates in that ViewBox's user space; subtracting its minimum again shifts the phase incorrectly.
- The nested `<use>` path advances `paintUserTransform` with `usePlacement`, but does not correspondingly advance `paintUserSampleTransform`. The sample transform is consumed by `fillShape`/stroke sampling to map off-screen tile pixels into device-space paint coordinates. This leaves the instance placement out of the nested Pattern sampling chain.
- Required correction: preserve the direct nested-ViewBox user coordinate frame and propagate the relevant `<use>` placement through the sample-coordinate transform without changing the passing sibling viewport behavior. Do not apply a global viewport-origin subtraction/removal or modify assertions.
- No production code or test assertions were changed in this diagnosis pass. The remote GitHub connection cannot execute Go commands; runtime verification remains pending. DEV-1068 remains OPEN.

**Next focused verification:**

```bash
go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 — DEV-1068 refreshed debug.log coordinate evidence

Latest root `debug.log` (commit `f547cf4fc633d11df050cc4d2cb3385f35cf557b`) confirms the same focused outcome: `go build` and `go vet` pass; `TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports` and `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes` fail; `TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins` passes.

New exact sample evidence:

- First nested ViewBox cache test: inverse-mapped sample is `(10.5,21.5)`; current percentage-origin adjustment changes it to `(0.5,21.5)`. This moves tile sampling from the painted band to transparent pixels.
- Second nested ViewBox cache test: inverse-mapped sample is `(10.5,21.5)`; current adjustment changes it to `(0.5,1.5)`. The Y result demonstrates that the current x/y conditional adjustment can create a mixed coordinate frame.
- Nested `<use>` case: inverse-mapped sample is `(16.5,25.5)`; current subtraction of viewport origin `(100,200)` yields `(-83.5,25.5)`. The nested viewport is instantiated through `<use x="90" y="180"/>`, so the sample must account for that instance placement as well as the referenced viewport frame. The same scalar viewport-origin subtraction cannot correctly handle both direct nested SVG and referenced-instance coordinate frames.
- Source confirms `paintUserSampleTransform` is created when the Pattern tile is rasterized and consumed by nested paint sampling, but the `<use>` context path currently advances `paintUserTransform` via `usePlacement` without an equivalent explicit sample-frame update. This is a candidate propagation gap, not yet a proven standalone patch: the correct mapping must be established at the sampling boundary and must preserve the passing sibling-viewport case.

No production code or assertions changed in this pass. Do not remove the origin adjustment globally or apply an unconditional `usePlacement` to sample coordinates: direct nested SVG and `<use>` instance frames demonstrably differ. DEV-1068 remains OPEN pending a narrowly scoped transform-frame fix and runtime verification.

**Next focused verification:**

```bash
go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 — DEV-1068 nested viewport Pattern coordinate-frame rerun (HEAD db5bd90)

- Evidence source: root `debug.log` committed at `db5bd90befdde213e35d761d6d6d1d2ddf9a22b6`; this is a user-executed Windows Git Bash / Go run, not execution in the remote GitHub editing environment.
- `git checkout .` and `git pull` reported success; pull was already up to date. `go build` and `go vet` both exited 0.
- Focused command: `go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins)$' -count=1 -parallel=1 -timeout=180s .` — FAIL, package exit 1.
- Failures: `TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports` (missing nested viewport Pattern mark at x=30) and `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes` (missing marks and unexpected red pixels in expected gaps in both nested ViewBoxes). The sibling same-size/different-origins control produced no failure in this run; because the command omitted `-v`, no individual PASS line was recorded.
- Trace evidence: nested-use sample point (30.5,5.5) is inverse-mapped to (-83.5,25.5) after subtracting viewport origin (100,200), although the referenced viewport is instantiated through `<use x="90" y="180"/>`. Direct nested ViewBox sample (10.5,1.5) is shifted to (0.5,21.5) by subtracting origin (10,20), moving it outside the painted tile content. The current scalar origin subtraction therefore mixes element, instance, and active-viewport coordinate frames.
- No production code, test assertion, coverage percentage, or conformance status was changed in this run. DEV-1068 remains OPEN. The next fix must carry an explicit element/source-to-active-viewport sample transform (including `<use>` placement) and preserve sibling/cache behavior; do not apply another global origin correction.
- Full-suite, race, fuzz, coverage, benchmark, and reference-renderer validation were not run in this batch.

**Next focused command:**

```bash
go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 — DEV-1068 latest debug.log rerun (HEAD 078ef01)

- Latest repository-root log: `debug.log` (blob SHA `a1e65f351f6bc7d55c123fcb6d525ef1ae904620`, 16,360 bytes). The repository tree contains this one matching `debug*.log` file.
- The log records `git pull` fast-forwarding from `db5bd90` to the documentation commits `9b4ddef`; `go build` and `go vet` exit 0.
- Focused command: `go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins)$' -count=1 -parallel=1 -v -timeout=180s .` — package exit 1.
- Explicit PASS results: `TestPatternContextCacheSeparatesViewportDimensionsAndOrigins` and `TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins`.
- Failures remain: `TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports` (missing mark at x=30) and `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes` (missing marks plus red pixels in transparent gaps for both nested ViewBoxes). The trace still shows the active-origin subtraction mapping nested-use sample (30.5,5.5) to (-83.5,25.5), and direct nested ViewBox sample (10.5,1.5) to (0.5,21.5).
- Source review confirms the two failure fixtures intentionally resolve percentage Pattern x from viewport dimensions without adding the viewBox minimum. The remaining defect is not established as a cache-key problem: both cache-control tests pass. Investigation remains centered on preserving the distinct coordinate frames for target sampling, nested SVG viewBox, and referenced `<use>` instance placement. Do not globally remove the origin adjustment or alter the passing controls based on this log alone.
- No production code or assertions changed. DEV-1068 remains OPEN. All-suite, race, fuzz, coverage, benchmark, and external-reference validation were not run. The GitHub-only editing environment did not execute Go commands; build/vet/test outcomes above are user-log evidence.

**Next focused command:**

```bash
go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-29 — DEV-1068 latest debug.log rerun (debug commit fbbcdbd)

- Read the current repository-root `debug.log` (blob SHA `63b6a865f964d1fcdd17a716e3b2da4ee2557955`, 16,141 bytes). The current tree contains exactly one `debug*.log` file.
- User-run `git checkout .` and `git pull` succeeded; pull fast-forwarded the local checkout from `078ef01` to `47c188a`, which contains the prior documentation-only updates. `go build` and `go vet` both exited 0.
- Four-test command exited 1: `go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins)$' -count=1 -parallel=1 -v -timeout=180s .`
- Explicit PASS: `TestPatternContextCacheSeparatesViewportDimensionsAndOrigins`; `TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins`. Explicit FAIL: `TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports`; `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes`.
- New trace details for nested `<use>`: active nested viewport is (24,12) with origin (100,200), resolved Pattern tile is (6,0,12,12), target matrix translation is (14,-20), and the inverse target maps sample (30.5,5.5) to local point (16.5,25.5). The subsequent unconditional percentage-origin subtraction changes it to (-83.5,25.5), producing transparent tile pixel (26,6). The trace shows the tile content itself was rasterized successfully (384 painted pixels; alpha bounds x=[0,8), y=[0,48)).
- New trace details for direct nested ViewBoxes: first viewport resolves tile (3,0,6,12), but sample (10.5,1.5) inverse-maps to (0.5,21.5); subtracting viewport origin (10,20) changes it to (0.5,1.5), which samples transparent pixel (14,38). Second viewport similarly resolves tile (5,0,10,12) and has target translation (25,-10); its content raster is populated, while the expected pattern marks/gaps still fail. This supports a sampling-coordinate mismatch rather than a tile-build failure.
- The passing sibling and cache-dimension controls remain intact. No production code or test assertions changed. DEV-1068 remains OPEN. Full suite, race, fuzz, coverage, benchmarks, and external reference rendering were not run. All test outcomes above are evidence from the user's log; the remote GitHub environment did not execute Go.

**Next focused command:**

```bash
go test -run '^(TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports|TestPatternViewportCacheSeparatesMultipleNestedViewBoxes|TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins|TestPatternContextCacheSeparatesViewportDimensionsAndOrigins)$' -count=1 -parallel=1 -v -timeout=180s .
```

## 2026-12-29 — DEV-1068 source-level sample-frame trace

- Evidence: root `debug.log` at commit `9d292f7298a6d095fee07e047bccc58c8ed0ac0c`; the recorded Windows run reports `go build` and `go vet` exit 0, with two focused Pattern tests passing and two failing. This is user-supplied execution evidence, not a test run performed by the GitHub editing environment.
- The failing cases remain `TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports` and `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes`. The cache viewport-dimensions/origins and sibling same-size/different-origin controls pass.
- Read-only source trace in `pattern.go`: contextual Pattern rasterization creates `paintUserSampleTransform = paintUserTransform * inverseRasterTransform`; `engine.go` consumes it in the paint callback before calling `sampleWithContext`. The latter then inverse-maps through the paint transform and subtracts the active budget viewport origin for percentage Pattern x/y.
- The <use> rendering branch advances `paintUserTransform` by `usePlacement` and, for referenced `symbol`/`svg`, composes the instance viewport mapping for the paint user-space frame. No corresponding assignment to `paintUserSampleTransform` exists in `engine.go`; the inherited sample transform is therefore not explicitly re-derived at that boundary. This is a concrete propagation asymmetry to investigate, not yet proof that a direct multiplication by `usePlacement` is correct.
- The trace's sample path still produces `localPoint=(-83.5,25.5)` for the nested-use case after subtracting viewport origin (100,200), and `localPoint=(0.5,21.5)` for the direct nested ViewBox case after subtracting (10,20). The resulting sampled pixels are transparent despite non-empty tile alpha bounds. Do not remove origin adjustment globally: the passing sibling viewport test must remain a regression control, and the correct coordinate frame must be derived separately for source element, <use> instance, active viewport/viewBox, and tile raster pixels.
- No production code or assertions changed; no Go test was executed by the remote editing environment. DEV-1068 remains OPEN. Next implementation should make the tile-pixel-to-paint-user mapping explicit across nested <use> and viewport transitions, then verify the two failing tests together with both passing controls.

## 2026-12-29 — DEV-1068 repeated trace and diagnostic refinement

- Latest root `debug.log` (blob SHA `ebd89a3577a0a4ae2e7394febcd47d2febe23447`, 16,276 bytes) repeats the same four-test result: build/vet pass; the viewport-dimensions/origins and sibling same-size/different-origin controls pass; the nested-`<use>` percentage case and multiple nested-ViewBox case fail. The two rendering failures and their pixel assertions are unchanged.
- The log's direct nested-ViewBox sample trace reports `viewport origin=(10,20)`, `dynamic=true`, and post-normalization `localPoint=(0.5,21.5)`. In the current source, the sample path conditionally subtracts `viewportOriginX/Y` when the corresponding raw Pattern coordinate is a percentage. For the fixture's `rawX="25%"`, the reported x coordinate does not visibly reconcile with that source branch. This source/log observability mismatch means the earlier conclusion that the direct case definitely applied the x-origin subtraction is not established by this trace.
- Added diagnostic-only fields to the Pattern sample trace in commit `8161117819bbee285f7975f6fe46f0c6c77151ca`: raw x/y, per-axis percentage-offset booleans, inverse-mapped point before normalization, and local point after normalization. The sampling behavior and test assertions are unchanged. This is intended to distinguish stale/mismatched trace output from a conditional-offset or coordinate-frame defect.
- No Go build, vet, or tests were executed by the GitHub editing environment. The next user run should repeat the same four focused tests and inspect the new `raw`, `percentageOffset`, `inversePoint`, and `localPoint` fields. Keep DEV-1068 OPEN and preserve the two passing controls.


## 2026-12-29 — DEV-1068 viewport-origin normalization correction

- Latest root `debug.log` (blob `81dd109fcfcc4fa398f67a64123e6b20f0473506`) includes the refined trace and confirms the two nested-viewport Pattern failures plus two passing cache/sibling controls; user-run `go build` and `go vet` report exit 0.
- The diagnostic discrepancy is resolved. For the direct nested ViewBox case, `rawX="25%"`, `rawY="0"`, `percentageOffset=(true,false)`, `inversePoint=(10.5,21.5)`, and `localPoint=(0.5,21.5)`. Only X was rebased. For nested `<use>`, the inverse point `(16.5,25.5)` was rebased by `(100,0)` on X and `(0,200)` is not applied on Y because `rawY` is absolute zero.
- Source review establishes that the inverse paint transform already returns coordinates in the referencing SVG user coordinate system. Percentage values affect the resolved tile origin/size through viewport dimensions; they do not change the coordinate frame of the sample point. Subtracting the non-zero viewBox minimum therefore applies the viewport translation twice. This explains the transparent pixel lookups despite non-empty tile content.
- Updated `pattern.go` to retain the inverse-mapped user-space sample point and remove the per-axis viewport-origin subtraction. The trace now labels the flags `percentageCoordinates`, clarifying that they describe raw length types rather than a sample-coordinate offset. No cache logic, tile rasterization, or test assertions were changed.
- **Verification pending:** the GitHub editing environment did not execute Go. Keep DEV-1068 OPEN until the two previously failing tests and both passing controls pass on the updated commit. Do not infer full-suite, race, fuzz, independent-renderer, or conformance status from this targeted group.


## 2026-12-29 — DEV-1068 partial verification and nested-use frame trace

- Latest user-run debug.log (blob 8492948a5d0ea7e0a576e15509423673b1b8777a, 15,911 bytes) pulled commit 0c045ce. go build and go vet pass. Of the four focused tests, three pass: viewport cache dimensions/origins, multiple nested ViewBoxes, and sibling viewport isolation. TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports remains failing at the second nested-use mark.
- The coordinate correction fixed the direct nested ViewBox case: its trace now samples pixel (6,38), which is opaque red, and its test passes. The remaining use case builds a non-empty tile (384 painted pixels, alpha bounds x=[0,8)), but samples pixel (42,6), which is transparent. The same trace reports resolved Pattern x=6, width=12, inverse sample point=(16.5,25.5), phase=(6,0), and tile point=(10.5,1.5).
- This remaining failure is not evidence to restore viewport-origin subtraction: that would reintroduce the direct ViewBox regression. The use sample point and tile-content coordinate frame are not aligned. The fixture's referenced geometry uses x=10..34, the second nested viewport has viewBox origin (100,200), and the use has x=90,y=180. Trace the placement, referenced-root transform, nested viewport transform, and inherited Pattern paint frame together before changing sampling math.
- Added a bounded diagnostic at the use instance boundary in engine.go, gated by the existing GO_SVG_PATTERN_TRACE_ID test diagnostic setting. It reports usePlacement, useMatrix, referenced-root context transform, instance viewport transform, context frame/user transforms, inherited paint-user transform, and viewport origin/dimensions. It does not change rendering behavior or assertions.
- Verification pending for the new diagnostic. DEV-1068 remains OPEN; no SVG coverage percentage or conformance claim is changed.


## 2026-12-29 — first failing nested-use sample trace

- Latest user log is from commit c54b187 (pulled successfully); go build and go vet pass. The four-test group is 3 PASS / 1 FAIL. The failure is at the first nested viewport assertion, device x=4; the trace-point filter was set to (30,5), so the sample matrix printed in this log belongs to the second viewport and is not the failing sample.
- Both <use> frame records are now available. The first has identity placement and effective translation (-10,-20); the second has usePlacement=(90,180) and effective context translation (14,-20). These values are useful boundary evidence but do not by themselves prove which transform belongs in the Pattern sample matrix.
- Updated only the diagnostic point in TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports from (30,5) to (4,5), matching the first failing assertion. No rendering behavior, assertions, or coverage claims changed. Re-run the same focused group to capture the actual failing sample's inverse point, phase, tile pixel, and sampled color. DEV-1068 remains OPEN; the remote editing environment did not execute Go.


## 2026-12-29 — nested-use viewport-frame evidence

- Latest user-run log (debug.log blob 2e5631ba8c67b14bb750315662a3b17838ad881c) pulled through commit 92bece0. `go build` and `go vet` pass; the focused group remains 3 PASS / 1 FAIL.
- The failing first nested-use sample is device point (4.5,5.5). Its target matrix is translate(-10,-20), so inverse sampling returns (14.5,25.5). The resolved tile origin is (4,0), giving tile point (2.5,1.5), raster pixel (10,6). The tile's painted alpha bounds are x=[0,8), so this sample is transparent. Pattern content mapping translates by (-16,0), mapping its percentage child x=4 to tile x=0; this demonstrates a mismatch between the geometry's viewport-local coordinate frame and the current sample frame, not a missing tile or cache entry.
- The direct nested-ViewBox control still passes with target translation only on Y and sample x=10.5; therefore globally subtracting viewport origin is not safe. The first-use matrix and the passing direct control must be reconciled with a viewport transform, not a blanket offset. The second use frame is also distinct (useMatrix translate(14,-20)); do not infer its correct sample transform from the first instance alone.
- Diagnostic-only next step: move the trace point one pixel left to (3,5). The current matrix predicts that adjacent sample maps to tile point (1.5,1.5), inside the tile's painted alpha bounds. This will establish whether the failure is a one-pixel boundary discrepancy before changing the paint coordinate transform. No rendering code or assertions changed. DEV-1068 remains OPEN.


## 2026-12-29 — nested-use Pattern multi-sample trace

- Latest user-run log (debug.log blob `0d473d6ef071eff0c411e51c6b6a43410e364e98`) pulled commit `cdc6f94`; build and vet pass. The focused group remains 3 PASS / 1 FAIL.
- Moving the trace point to output pixel (3,5) confirms an opaque-red sample at tile pixel (6,6), while the still-failing output pixel (4,5) maps to tile pixel (10,6), outside the tile's painted alpha bounds x=[0,8). This is a one-device-pixel disagreement between the expected mark and current sample mapping; it does not justify changing assertions.
- Expanded the trace filter to accept semicolon-separated output-pixel coordinates and set this fixture to trace (3,5), (4,5), (30,5), and (42,5) in one render. This captures both adjacent first-instance samples and the two later expected marks without tracing the entire Pattern raster. Rendering code and assertions are unchanged.
- Next run must establish whether the second <use> instance has the same frame offset or a distinct placement error before any production change. DEV-1068 remains OPEN; no Go execution occurred in the GitHub editing environment.


## 2026-12-30 — latest root debug.log full-suite failure

- **Source:** the current root `debug.log` blob on `main` (blob `ca7e66731b908fbb878ea2b953ba0a0de25a7483`). The log records `git pull` as already up to date, `go vet ./...` exit 0, then `go test ./... -timeout=300s` exit 1 after 127.526s.
- **First focused P0 failure:** `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha`. Its `filterRes-raster` subtest produced `RGBA{R:101,G:77,B:0,A:178}` instead of `RGBA{R:128,G:64,B:0,A:192}`; `anisotropic-fractional-filterRes` produced `RGBA{R:122,G:66,B:0,A:189}` instead of the same expected premultiplied red-over-green result. The device-raster subtest did not appear among the failure records. This points to a filterRes-dependent affine BackgroundAlpha sampling/composition defect, but the root cause is not established from the aggregate log alone.
- **Additional failures:** the same run contains many Pattern/Marker contextual paint, tile periodicity, href inheritance, overflow, and mixed-coordinate-mode failures. The log contains 728 `FAIL` records; this is a record count, not a count of independent root causes. Preserve the failing assertions and investigate by coherent test groups after the first P0 failure is isolated.
- **Output quality:** the recorded full-suite log is approximately 545 KB, exceeding the repository's preferred 32 KB routine-output budget. Keep the next diagnostic focused and bounded; do not suppress causal assertion output.
- **Next required run:** `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)`. This isolates the filterRes-dependent failure; it does not validate the full suite or Pattern/Marker failures.
- **Execution boundary:** this result is taken from the user-maintained repository log. The remote GitHub inspection environment did not execute Go commands. No new runtime pass, build result, race result, coverage measurement, or conformance upgrade is claimed.


## 2026-12-30 — refreshed debug.log: focused BackgroundAlpha and BackgroundImage failures

- **Source:** root `debug.log` on `main`, blob `8df0889fb16ee82f5724d38118abb9560ab5ead3` (546,732 bytes; 4,581 lines). The run starts with `git checkout .` and `git pull` (already up to date), then `go vet ./...` exit 0 and `go test ./... -timeout=300s` exit 1 after 184.268s. A second explicit focused run of `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` also exits 1 after 0.291s.
- **P0 remains reproducible:** `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` still fails only its two filterRes variants. `filterRes-raster` is `RGBA{101,77,0,178}`; `anisotropic-fractional-filterRes` is `RGBA{122,66,0,189}`; both expect `RGBA{128,64,0,192}`. Device-raster is not listed as failing.
- **Related shared-path regression:** `TestComposedAffineNestedSVGRegionScopesBackgroundImage` now also appears as a failure for both filterRes variants: actual `RGBA{0,94,82,255}` and `RGBA{0,19,21,255}`, respectively, versus expected opaque black. This broadens the investigation from BackgroundAlpha alone to the shared affine Background input sampling/restoration path.
- **Trace evidence:** the first BackgroundAlpha trace shows the raster-input sampler accepting three of four taps (weight sum `0.75`) and producing premultiplied blue/alpha `223/223`; output restoration for device pixel (4,1) accepts only a subset of raster taps (weight sum `0.583333`). The anisotropic trace reports input/output surviving weight sums `0.945257` and `0.989583`. These traces demonstrate that both resampling stages apply affine region membership and renormalize independently. They do not alone prove whether the defect is the region transform, sample-space mapping, or the intended edge reconstruction rule.
- **Failure volume:** the log contains 729 `--- FAIL:` test entries (1,305 textual FAIL records); this is not a count of independent defects. Pattern/Marker failures remain numerous and should be grouped only after the shared Background path is understood.
- **Output quality:** the log remains far above the preferred 32 KB routine-output budget and includes broad Pattern diagnostics. Future runs should retain only the focused Background test diagnostics and concise failure output; do not hide assertion details.
- **Next command:** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -timeout=180s .`. The next investigation should compare the BackgroundAlpha and BackgroundImage variants side-by-side, particularly the input and output affine sample transforms and the independent tap masks. Do not alter expected pixels or loosen scope membership until the mapping contract is established.
- **Execution boundary:** all test and vet outcomes above are transcribed from the user's root log. The remote GitHub editing environment did not run Go. No production fix, race result, coverage result, or conformance improvement is claimed.
 -count=1 -parallel=1 -timeout=180s .`. This isolates the filterRes-dependent failure; it does not validate the full suite or Pattern/Marker failures.
- **Execution boundary:** this result is taken from the user-maintained repository log. The remote GitHub inspection environment did not execute Go commands. No new runtime pass, build result, race result, coverage measurement, or conformance upgrade is claimed.


## 2026-12-30 — refreshed debug.log: focused BackgroundAlpha and BackgroundImage failures

- **Source:** root `debug.log` on `main`, blob `8df0889fb16ee82f5724d38118abb9560ab5ead3` (546,732 bytes; 4,581 lines). The run starts with `git checkout .` and `git pull` (already up to date), then `go vet ./...` exit 0 and `go test ./... -timeout=300s` exit 1 after 184.268s. A second explicit focused run of `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` also exits 1 after 0.291s.
- **P0 remains reproducible:** `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` still fails only its two filterRes variants. `filterRes-raster` is `RGBA{101,77,0,178}`; `anisotropic-fractional-filterRes` is `RGBA{122,66,0,189}`; both expect `RGBA{128,64,0,192}`. Device-raster is not listed as failing.
- **Related shared-path regression:** `TestComposedAffineNestedSVGRegionScopesBackgroundImage` now also appears as a failure for both filterRes variants: actual `RGBA{0,94,82,255}` and `RGBA{0,19,21,255}`, respectively, versus expected opaque black. This broadens the investigation from BackgroundAlpha alone to the shared affine Background input sampling/restoration path.
- **Trace evidence:** the first BackgroundAlpha trace shows the raster-input sampler accepting three of four taps (weight sum `0.75`) and producing premultiplied blue/alpha `223/223`; output restoration for device pixel (4,1) accepts only a subset of raster taps (weight sum `0.583333`). The anisotropic trace reports input/output surviving weight sums `0.945257` and `0.989583`. These traces demonstrate that both resampling stages apply affine region membership and renormalize independently. They do not alone prove whether the defect is the region transform, sample-space mapping, or the intended edge reconstruction rule.
- **Failure volume:** the log contains 729 `--- FAIL:` test entries (1,305 textual FAIL records); this is not a count of independent defects. Pattern/Marker failures remain numerous and should be grouped only after the shared Background path is understood.
- **Output quality:** the log remains far above the preferred 32 KB routine-output budget and includes broad Pattern diagnostics. Future runs should retain only the focused Background test diagnostics and concise failure output; do not hide assertion details.
- **Next command:** `go test -run '^TestComposedAffineNestedSVGRegionBackground(Alpha|Image)`. The next investigation should compare the BackgroundAlpha and BackgroundImage variants side-by-side, particularly the input and output affine sample transforms and the independent tap masks. Do not alter expected pixels or loosen scope membership until the mapping contract is established.
- **Execution boundary:** all test and vet outcomes above are transcribed from the user's root log. The remote GitHub editing environment did not run Go. No production fix, race result, coverage result, or conformance improvement is claimed.
 -count=1 -parallel=1 -timeout=180s .`. The next investigation should compare the BackgroundAlpha and BackgroundImage variants side-by-side, particularly the input and output affine sample transforms and the independent tap masks. Do not alter expected pixels or loosen scope membership until the mapping contract is established.
- **Execution boundary:** all test and vet outcomes above are transcribed from the user's root log. The remote GitHub editing environment did not run Go. No production fix, race result, coverage result, or conformance improvement is claimed.
 -count=1 -parallel=1 -timeout=180s .`. This isolates the filterRes-dependent failure; it does not validate the full suite or Pattern/Marker failures.
- **Execution boundary:** this result is taken from the user-maintained repository log. The remote GitHub inspection environment did not execute Go commands. No new runtime pass, build result, race result, coverage measurement, or conformance upgrade is claimed.



## 2026-12-30 — paired affine Background filterRes reproduction

- **Source:** root `debug.log` on `main`, blob `ec66dfec0703e70d33c8f7c6e7031f26cf8f2111` (9,788 bytes). The log shows the paired focused command only; it does not contain a new full-suite or `go vet` run.
- **Reproduction:** `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` fails its `filterRes-raster` and `anisotropic-fractional-filterRes` variants with `RGBA{101,77,0,178}` and `RGBA{122,66,0,189}`, expected `RGBA{128,64,0,192}`. `device-raster` is not reported as failing.
- **Shared-path failure:** `TestComposedAffineNestedSVGRegionScopesBackgroundImage` fails the same two filterRes variants with `RGBA{0,94,82,255}` and `RGBA{0,19,21,255}`, expected opaque black. Both Background input types therefore reproduce a filterRes-dependent defect.
- **Code-path evidence:** both input types are mapped through `resampleBackgroundFilterSurfaceToRaster`; the final result is restored by `resampleFilterSurfaceToDeviceWithinFloatRegion`. The input sampler gates the raster sample center and independently excludes source taps outside the affine Background region; the output sampler again gates the device sample center and independently excludes raster taps whose mapped centers lie outside that region. The trace confirms this two-stage clipping/renormalization, but does not yet establish which transform or edge-reconstruction rule is incorrect.
- **Diagnostic instrumentation:** `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` now enables `GO_SVG_BACKGROUND_TRACE` inside each subtest, matching the existing BackgroundImage fixture. This makes the next paired run emit comparable source-sample and output-restoration traces for both input types without requiring shell environment changes.
- **Next investigation:** compare the same destination pixel's device-raster and filterRes sample positions against the captured backdrop's pixel-center coverage. Preserve the current expected pixels and hard scope checks until the coordinate/coverage contract is proven. Do not infer that the 729 failure entries in the earlier full-suite log represent 729 independent defects.
- **Validation boundary:** the GitHub inspection environment did not execute Go. This entry records user-provided test output; no production fix, build, vet, coverage, or conformance pass is claimed.


## 2026-12-30 — incomplete paired Background diagnostic run

- **Source:** root `debug.log` on `main`, blob `8d230e100a280e149e740170ec9f34e6d564a7f5` (453 bytes).
- **Observed steps:** `git checkout .` completed with no paths changed; `git pull` fast-forwarded the local branch from `7fbd270e8` to `a0ab396f7`. The next captured step ended with exit code 1, but the log contains no command label, compiler diagnostic, test name, assertion, or stderr output.
- **Assessment:** this log does not establish that either paired Background test ran, nor whether the failure occurred during compilation, test execution, or output capture. Do not classify it as a rendering regression or a passing diagnostic run.
- **Source inspection:** the Alpha test does contain `t.Setenv("GO_SVG_BACKGROUND_TRACE", "1")` in each subtest, alongside the existing BackgroundImage trace setup. No expected pixels or production behavior were changed for this diagnostic.
- **Next step:** rerun only the paired test command and retain the complete Go command output, especially the first compiler/test error. Keep output bounded to these two test names; do not run the full suite until this diagnostic is understood.
- **Validation boundary:** no Go test, build, or vet result can be inferred from this 453-byte log. The remote GitHub inspection environment did not execute Go.


## DEV-1070 paired Background filterRes trace update (2026-12-30)

The root `debug.log` blob `5adb86ff153f2f5ae501e7c1e46f926168ba6f80` contains the complete paired focused run. Both `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and `TestComposedAffineNestedSVGRegionScopesBackgroundImage` fail their `filterRes-raster` and `anisotropic-fractional-filterRes` subtests; the `device-raster` subtests are not listed as failures.

Unlike the earlier trace run, this log includes the Alpha fixture's own `[background-resample]` and `[background-output]` records because Alpha now enables `GO_SVG_BACKGROUND_TRACE` inside its subtests. Do not attribute the initial Alpha capture/resample records to the Image fixture. The first Alpha raster sample accepts three of four source taps (weight sum 0.75) and produces backdrop alpha 112; the final restoration then accepts one tap (weight sum 0.583333) and produces alpha 101. In the anisotropic case the corresponding input/output weight sums are 0.945257 and 0.989583. The BackgroundImage fixture has the same distinct tap masks and produces colored output where opaque black is expected.

These traces establish that the two region-filtered interpolation stages use different surviving tap masks. They do not yet prove whether the raster-to-device mapping, the half-pixel sampling convention, or the region-membership contract is incorrect. A diagnostic-only change now prints `rasterToUser`, `userToRaster`, `rasterBounds`, and `userBounds` alongside the existing bounded sample traces in both stages. No pixel expectation or production rendering behavior was changed. Compare those matrices and sample centers before changing the resampling algorithm.

**Test command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```

**Evidence boundary:** the paired tests were executed locally by the user and failed as recorded above. The remote GitHub editing environment did not execute Go tests, build, or vet.


## DEV-1070 affine Background trace: matrix consistency and tap-local coordinates (2026-12-30)

The latest root `debug.log` blob is `0dd49151668a306a29e3038dfe47780e69448f1a` (18,298 bytes). The focused paired tests compile and execute, then fail both filterRes variants in BackgroundAlpha and BackgroundImage; the device-raster cases are not reported as failures.

The new mapping records show that, within each fixture, input and output resampling use exactly the same `rasterToUser` and `userToRaster` matrices. This weakens the hypothesis of an input/output matrix mismatch or a simple half-pixel offset. The failure is instead visible in the sample masks: for the ordinary filterRes case, input resampling at device (4,2) accepts three taps and normalizes their weights (0.75); output restoration at device pixel (4,1) accepts only one of four intermediate raster taps (0.583333). The anisotropic case has corresponding sums 0.945257 and 0.989583. Both BackgroundAlpha and BackgroundImage show the same geometric mask pattern.

The input tap centers reveal an important boundary geometry: the accepted source taps map to region-local positions (0,1.5), (1,0.5), and (1,1.5); the rejected tap maps to (2,0.5), exactly on the region's half-open right edge. The output trace currently prints mapped device positions but not their inverse-mapped region-local coordinates. A diagnostic-only change now adds those local coordinates and inverse validity to each output tap record. This should establish whether the second-stage exclusions are the same half-open boundary rule or a different mapping/rounding issue.

No rendering algorithm, region predicate, expected pixel, or assertion was changed. Do not remove the scope check or alter normalization until the output tap-local coordinates are reviewed.


## DEV-1070 affine Background filterRes: output tap-local coordinates (2026-12-30)

- **Source:** latest root `debug.log` on `main`, blob `0dd49151668a306a29e3038dfe47780e69448f1a` (19,038 bytes). The paired focused tests compile and run, then fail both filterRes variants in BackgroundAlpha and BackgroundImage. The device-raster variants are not listed as failures. No new full-suite or vet result appears in this log.
- **Ordinary filterRes output taps:** for device pixel (4,1), the four raster taps map to Background-region local coordinates (1,-0.2), (2.2,-0.2), (1,1), and (2.2,1). Only (1,1) is inside the half-open region [0,2) × [0,2), so output restoration retains one tap (weight sum 0.583333).
- **Anisotropic fractional filterRes output taps:** local coordinates are (0.307692,-0.363636), (1.046154,-0.363636), (0.307692,0.509091), and (1.046154,0.509091). The two lower-row taps are inside, producing weight sum 0.989583.
- **Interpretation:** the output-stage rejection is indeed the same half-open region-membership rule, not an inverse-mapping failure. However, the retained in-region raster tap(s) already contain unexpected intermediate colors/alpha. In particular, the BackgroundImage trace shows non-black green/blue components in the in-region intermediate samples before final device restoration. Therefore changing only the output tap predicate is not yet justified; it could admit still more out-of-region filtered content and cannot explain the contaminated in-region raster values.
- **Next investigation:** trace the captured device-space backdrop values for the four source taps used by the first resampler, including the pixel-center coverage at (3,1), (4,1), (3,2), and (4,2), then compare those values with the direct device-raster control. Establish whether affine nested-viewport edge coverage is being averaged into a filterRes sample that represents a fully covered target pixel. Preserve all pixel expectations and the hard scope checks.
- **State:** OPEN / P0. No production rendering behavior, expected pixel, or assertion changed in this diagnostic review. The remote GitHub environment did not execute Go.


## DEV-1070 — latest paired Background trace: source coverage and sampling phase (2026-12-30)

- **Source:** root `debug.log` blob `1e8fe5976e5a10e031e36b40bd5a3ec842a9e074` (18,984 bytes). It records the paired focused command only. Both tests compile and execute, then fail their two filterRes variants; device-raster variants are not reported as failing. No full-suite or vet run is present.
- **Captured source neighborhood (ordinary filterRes):** at device pixel (3,1), the preceding half-opacity lime rectangle contributes premultiplied green/alpha 80; at (4,1), it contributes 128. The BackgroundAlpha resampler maps raster sample center (1.5,1.5) to device coordinate (4,2), then bilinearly samples source pixel centers around (3.5,1.5), using four taps at equal 0.25 weights. Three taps are region-accepted, with source values G/A = 80, 128, 128, and 0 for the rejected tap; the normalized result is G/A = 112.
- **Anisotropic fractional filterRes:** raster sample center (2.5,1.5) maps to device (4.490909,1.555245), much closer to the device pixel center around (4.5,1.5). Its accepted taps yield G/A = 128 (weight sum 0.945257). This explains the different severity between the ordinary and anisotropic cases but does not alone establish whether the sampling phase or the source raster coverage is incorrect.
- **Important distinction:** the observed source values are real rasterized coverage values at the nested transformed rectangle's edge; they are not transparent pixels outside the Background region. The sample at region-local (1,1) uses an interpolation footprint that reaches the local x=0 edge, while the destination pixel being asserted lies farther inside. The filterRes and direct device-raster paths therefore evaluate the same continuous scene at different sampling phases/resolutions.
- **Working hypothesis (not confirmed):** the affine filterRes raster's sample-center mapping and the device surface's pixel-center convention may be phase-misaligned for this transformed fixture. Do not add a blanket half-pixel translation: the anisotropic mapping is already near a device pixel center, and any correction must preserve generic filterRes alignment and non-Background filters.
- **Next investigation:** audit how `filterToDevice` is constructed for this nested SVG and compare the exact transformed filter-region cell centers with device pixel centers. Add a narrow regression/control that records the same constant interior backdrop through (a) direct device raster, (b) 8×8 filterRes, and (c) 13×11 filterRes, including the source sample positions in device and region-local coordinates. Keep all expected pixels and scope checks unchanged until the mapping contract is established.
- **State:** OPEN / P0. No production code, rendering behavior, expected pixel, or assertion changed. Remote GitHub environment did not execute Go.


## DEV-1071 — nested feImage BackgroundAlpha failure/retry budget boundary (2026-12-30)

- **Source:** root `debug.log` after commit `50ed4a637eea34b76a5bc7dea1c4713ce6ceb510`. The focused test `TestNestedFeImageBackgroundAlphaFailureReleasesCachesAndStacksForRetry` PASSed (exit 0). The same log also records `go build` and `go vet` PASS; an earlier malformed `go build /` invocation failed with “no Go files in C:\\Program Files\\Git” and is not a project build failure.
- **Fixture correction:** inspection of `renderNodeWithBackgroundCapture` showed the nested target capture layer was omitted from the test's simultaneous-surface budget. The retry test baseline was corrected from `maxTemporarySurfacePixels - 16` to `- 20`. Its original injected failure, resource rollback assertions, and successful retry assertion remain intact. The observed PASS establishes that this corrected failure/retry scenario works; it does not demonstrate a production-code fix or prove all BackgroundAlpha cleanup paths.
- **Companion fixture:** `TestNestedFeImageBackgroundAlphaSnapshotAllocationFailureReleasesOuterAndNestedSurfacesForRetry` also omitted the nested target capture layer from its pre-snapshot live-surface count. Its baseline was corrected from `maxTemporarySurfacePixels - 8` to `- 12`, so the intended BackgroundAlpha snapshot allocation is the next allocation boundary. This second adjustment is committed but has **not yet been run**.
- **Scope:** no production rendering code or expected pixel assertions changed. No full-suite, race, or coverage result is present in this log. Treat the companion snapshot-allocation test as pending until a fresh local run confirms both the injected failure point and retry.

**Next focused verification:**

```bash
go test -run '^TestNestedFeImageBackgroundAlphaSnapshotAllocationFailureReleasesOuterAndNestedSurfacesForRetry$' -count=1 -parallel=1 -v -timeout=60s .
```


## DEV-1072 — nested feImage BackgroundImage retry budget boundary (2026-12-30)

- **Source:** latest root `debug.log` after `d90b38b`. The focused test `TestNestedFeImageBackgroundAlphaSnapshotAllocationFailureReleasesOuterAndNestedSurfacesForRetry` PASSed (exit 0). `go build` and `go vet` also PASSed. The malformed `go build /` invocation failed because it was run with an invalid path/working-directory argument; it is not evidence of a project build failure.
- **Fixture audit:** `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry` counted the outer feImage output, nested SourceGraphic, and first nested primitive output (12 pixels), but omitted the nested target capture layer (4 pixels) allocated while rendering the referenced target. Its intended failure boundary therefore needs 16 pixels reserved before the next primitive allocation.
- **Change:** commit `b1dbced4798c174ff4c0ebaa25ec41418e5678fa` changes this fixture's baseline from `maxTemporarySurfacePixels - 12` to `- 16` and updates the comment. Original cleanup, destination, stack, background-scope, and retry assertions are unchanged.
- **Evidence boundary:** the BackgroundImage fixture correction is **pending local verification**. No production rendering code changed. No full-suite, race, or coverage result is claimed.

**Next focused verification:**

```bash
go test -run '^TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry$' -count=1 -parallel=1 -v -timeout=60s .
```


## DEV-1073 — nested feImage BackgroundImage cleanup and dual-input budget audit (2026-12-30)

- **Source:** latest root `debug.log` after `9f400e437`. `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry` PASSed (exit 0); `go build` and `go vet` PASSed. The logged `go build /` failure is the same malformed invocation (“no Go files”), not a project build failure.
- **Verified fixture:** the prior DEV-1072 adjustment correctly counted the nested target capture layer in the BackgroundImage failure/retry budget. The test's original failure, surface-budget rollback, recursion-stack cleanup, background-scope restoration, and successful retry assertions all passed.
- **Additional audit:** two neighboring dual-input tests had the same missing 4-pixel nested target capture layer. `TestNestedFeImageCombinedBackgroundInputsFailureRestoresScopesForRetry` now reserves 24 rather than 20 pixels (outer feImage output + nested target capture + nested SourceGraphic + BackgroundAlpha snapshot + two successful primitive outputs). `TestNestedFeImageBackgroundImageThenAlphaAllocationFailureReleasesScopesForRetry` now reserves 16 rather than 12 pixels (outer output + nested capture + nested SourceGraphic + first primitive output), keeping the subsequent BackgroundAlpha snapshot as the intended failing allocation.
- **Change:** both test-only budget/comment corrections are in commit `23bcfde7e86cc48618faceb48829856039492aec`. No production code or expected output assertions changed.
- **Evidence boundary:** both dual-input tests are pending local verification. No full-suite, race, or coverage result is claimed.

**Next focused verification:**

```bash
go test -run '^(TestNestedFeImageCombinedBackgroundInputsFailureRestoresScopesForRetry|TestNestedFeImageBackgroundImageThenAlphaAllocationFailureReleasesScopesForRetry)$' -count=1 -parallel=1 -v -timeout=90s .
```


## DEV-1074 — 双输入 Background retry 预算修正（2026-12-30）

- 最新用户日志显示 `TestNestedFeImageCombinedBackgroundInputsFailureRestoresScopesForRetry` 在首次失败后的 cleanup 断言通过，但两 primitive retry 仍因预算不足失败；配对的 BackgroundImage→BackgroundAlpha retry 用例通过。
- 根因核算：filterRes 下 BackgroundImage 独立 raster 输入与由其派生的 BackgroundAlpha surface 均占用 4 pixels；旧测试漏计 BackgroundImage raster，预算从 24 修正为 28 pixels。生产代码和断言未改变。
- GitHub 写入提交：`f0d44b76b18a1ef748a84ac046ae37c948b9f596`（测试）及 `ecf46e1996b280df9fa8a853cb30845764fb7167`（开发计划）。远程编辑环境未执行 Go，修正后验证状态为 NOT RUN。
- 下一步单命令验证：

```bash
go test -run '^(TestNestedFeImageCombinedBackgroundInputsFailureRestoresScopesForRetry|TestNestedFeImageBackgroundImageThenAlphaAllocationFailureReleasesScopesForRetry)$' -count=1 -parallel=1 -timeout=90s .
```


## DEV-1074 — 双输入 Background retry 联合验证 PASS（2026-12-30）

- 最新根目录 `debug.log`（提交 `74b04ae066ccf4518f2189e220ae1fbcddfc9710`）记录本轮定向命令退出码 0：`TestNestedFeImageCombinedBackgroundInputsFailureRestoresScopesForRetry` 与 `TestNestedFeImageBackgroundImageThenAlphaAllocationFailureReleasesScopesForRetry` 均 PASS。
- 同一日志记录 `go build ./...` 与 `go vet ./...` 均退出码 0。日志中的 `go build /` 是错误参数调用，exit 1，不能视为项目构建失败；也不能用它覆盖有效的 `go build ./...` 结果。
- 这验证的是 DEV-1074 的 28-pixel 测试预算修正及两个 failure/cleanup/retry 场景；未改变生产代码。没有全量测试、race、fuzz、coverage 或 SVG 一致性结果。
- **下一步 P0：** 回到 DEV-1070 affine Background filterRes 缺陷。现有 trace 已显示 device-raster 控制通过，而 8×8 与 13×11 filterRes 在 BackgroundAlpha/Image 两条路径失败；继续审计 filterToDevice 与 filterRes 单元中心到 device pixel center 的映射，不能先改采样偏移或放宽 region predicate。


## DEV-1075 — 仿射嵌套 SVG Background/filterRes 失败诊断（2026-12-30）

- 最新根目录 `debug.log` 对 `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` 与 `...BackgroundImage` 的执行结果均为 FAIL；两组 `device-raster` 子测试 PASS，`filterRes-raster` 与 `anisotropic-fractional-filterRes` 子测试 FAIL。
- 同一日志中的 `go build ./...`、`go vet ./...` 均 exit 0。`go build /` 因参数错误 exit 1，不是项目构建失败。
- BackgroundAlpha 的 8×8 输入重采样样本 `(1,1)`：tap `(3,1)` alpha=80、`(4,1)` alpha=128、`(3,2)` alpha=128、`(4,2)` 被区域谓词排除；有效权重和 0.75，归一化后 alpha=112。输出恢复时有效权重和 0.583333，最终像素为 `{R:101,G:77,A:178}`，期望 `{R:128,G:64,A:192}`。
- BackgroundImage 的同一网格输入 backdrop alpha=223；SourceGraphic 对应输入 alpha=231；multiply 输出 alpha=252 且仍含 G/B 分量，最终像素 `{G:94,B:82,A:255}`，期望 opaque black。13×11 情况下两路输入接近 254，但最终仍有少量 G/B 残留。
- 关键判断：缺陷并非只在输出恢复。输入阶段 Background 专用重采样和 SourceGraphic 通用重采样都会把 raster cell center 映射到 device pixel grid 的交界位置，再对相邻像素双线性采样；其中一个 tap 落在仿射 Background 区域外，另一个 tap 位于嵌套 SVG viewport 的抗锯齿边界。当前日志还不足以证明应该改变采样中心、边界 tap 策略或权重归一化中的哪一项。**禁止**仅为通过这两条测试而改成 nearest-neighbor、取消归一化、放宽半开边界或加全局半像素偏移。
- 下一步需隔离 `resampleFilterSurfaceToRaster` 的 SourceGraphic tap 值，并与 Background 专用重采样在同一映射点对照；先确认 filterRes raster sample 的规范坐标/像素中心约定，再决定生产修复。DEV-1075 暂不修改生产代码，当前状态为诊断中。

- 为隔离 SourceGraphic 输入侧，本轮在 `resampleFilterSurfaceToRaster` 增加了仅由现有 `GO_SVG_BACKGROUND_TRACE` 开关启用的诊断输出：打印 raster `(1,1)` 对应 device sample、源 surface bounds、双线性 sample 坐标及四个 tap 的权重/像素值。该代码只读诊断，不改变采样结果。提交 `28a8fd66`；随后修正诊断字符串换行提交 `557df395`。需由本地定向测试确认编译与输出。


## DEV-1075 — SourceGraphic trace 对齐（2026-12-30）

用户最新 `debug.log`：定向测试两项仍失败；device-raster 子测试通过，8×8 和 13×11 filterRes 子测试失败；`go build ./...` 与 `go vet ./...` 通过。注意日志中的 `go build /` 是无效参数调用。

已把 `resampleFilterSurfaceToRaster` 的 SourceGraphic tap 诊断从固定 raster (1,1) 改为与 Background trace 一致的 device-space 邻域选择。旧条件在 13×11 下捕获到错误采样点，无法和 Background taps 做逐项比较。改动只影响环境变量启用时的诊断输出，不影响渲染行为；尚未由用户本地验证新诊断编译及输出。

**下一步定向验证：**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1075 — 同点 trace 验证结果（2026-12-30）

最新根目录 `debug.log` 中两项 composed-affine 测试仍失败；device-raster 子测试通过，8×8 与 13×11 filterRes 子测试失败。有效的 `go build ./...` 与 `go vet ./...` 均通过。SourceGraphic trace 已在与 Background 相同的 device sample 输出四 tap：8×8 Alpha 样本的 SourceGraphic alpha 为 159/255/255/255，Background 为 159/255/255/0（末 tap 位于 Background scope 外）。重采样使两输入覆盖率下降；BackgroundImage 案例的半透明绿/蓝输入经 premultiplied multiply blend 后保留非重叠部分颜色，不能据此认定 multiply 公式错误。13×11 的输入更接近不透明，但恢复阶段仍有小幅误差。

本轮无生产算法改动。下一步审计 source device raster coverage、filterRes sample-center 坐标约定和最终 raster-to-device 重建；先新增独立采样不变量验证，不使用 nearest-neighbor 或降低断言作为修复。

**下一步测试命令：**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — Background Snapshot 恢复级联修复（2026-12-30）

- 最新用户日志中的六项 Background Snapshot/Scope 定向测试全部失败。源码审查确认 `pushBackgroundScope` 与 `pushBackgroundSnapshot` 在子 frame 恢复时都会自动调用 pending 的父恢复闭包，导致中间 frame 被提前弹出。
- 提交 `94e52c0cedad2f58ac5d21923e0d0d0348edf803` 移除了这两处自动级联。父级 restore closure 保持 pending，可在子作用域退出后由调用方显式重试；资源释放与 cache invalidation 仍在各自 frame 真正恢复时执行。
- **验证状态：NOT RUN。** GitHub 远程编辑环境没有 Go 执行能力。本次提交尚无修复后测试、build 或 vet 结果；不得将源码写入视为测试通过。
- **下一条命令：**

```bash
go test -run '^(TestBackgroundSnapshotRestoreWaitsForNestedAccumulateScope|TestBackgroundSnapshotRestoreWaitsForMixedAccumulateAndNewScopes|TestBackgroundSnapshotRestoreWaitsForNestedNewScope|TestDeferredSnapshotRestorePreservesPatternCacheUntilSnapshotExit|TestAccumulateBackgroundRestoreWaitsForNestedNewScopeAndClearsBorrow|TestPushBackgroundScopeRestoreWaitsForChildScope)$' -count=1 -parallel=1 -timeout=180s .
```


## DEV-1076 / DEV-1077 — 延迟恢复与 feImage 显式重试（2026-12-30）

- 最新用户日志确认六项 Background Snapshot/Scope 定向测试 PASS；`go build ./...`、`go vet ./...` PASS。
- 同一轮 `go test ./... -timeout=300s` FAIL，日志含大量失败记录，其中包括 feImage 的 pending snapshot 清理/调用方 backdrop 隔离，以及仍依赖自动级联的旧测试。此完整测试发生在 DEV-1077 源码变更之前。
- DEV-1077 新增显式延迟恢复注册 helper，并让 `renderFeImageFragment` 在自身快照 restore 进入 pending 状态时，把 restore 重试挂到直接子 frame 的 `afterRestore` 回调。它不恢复通用 restore closure 的隐式级联。
- 提交：`01f372e0d05b68cac72e18566547aff998be875c`（`engine.go`）、`a53d16a640e9ccc6adaa55465a8f8b8e4fcfea39`（`filter.go`）。**修复后测试/build/vet 均 NOT RUN**。
- 后续需验证 feImage success/error/panic cleanup、回调顺序、嵌套 snapshot 手动恢复，以及全量测试中的旧级联契约；不可将日志中修复前的 build/vet 结果当作修复后验证。


## DEV-1078 — feImage nil snapshot 与测试契约修正（2026-12-30）

- 最新日志：feImage isolation success 子测试临时像素为 4、原断言预期 8；完整测试 `TestNestedFeImageFailureAndRetryRetainStaticPatternDefinition` 在 `filter.go:4742` 因 `snapshotFrame` nil 解引用 panic。
- 修复 `renderFeImageFragment` defer：只有 `snapshotPushed && snapshotFrame != nil && snapshotFrame.restorePending` 才安排延迟重试。提交 `1d88898d11ee8669bac6f2ac5fe71a1aba606777`。
- 更新通用 Background scope 测试，明确子 frame 退出后父 frame 仍 pending，调用方需显式 retry。提交 `5631d3266b10f31365cb416dc51ea55e8c88e02d`。
- 调整 feImage isolation 测试中 `releaseOut()` 的时机：先检查成功输出仍由调用方持有的像素预算，再释放输出，避免释放后仍断言预算包含该输出。提交 `b33edf62f84a7a5cbfb6d82bac205356db8a8747`。
- **验证状态：NOT RUN。** 三项提交之后没有 Go build/test/vet 结果。下一轮聚焦验证 nil owner、success/error/panic、嵌套 snapshot restore 和 Pattern failure/retry。


## DEV-1079 — unavailable Background feImage isolation（2026-12-30）

- 用户最新 `debug.log` 的定向测试结果：`TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind` 失败；`TestRenderFeImageFragmentIsolatesUnavailableBackgroundCanvas` 的 success/error/panic 三个子测试均失败。日志中此前 `go build ./...` 与 `go vet ./...` 为 exit 0，但发生在本轮修复前。
- `pushBackgroundSnapshot` 不应因最近 new scope 的 `available=false` 而直接 no-op。输入可用性与 caller canvas 隔离是两个独立属性：继续创建独立 snapshot surface，并将 snapshot 的 `available` 保持为 false。这样 feImage 可以隔离嵌套绘制，但仍不能读取不可用的 BackgroundImage/BackgroundAlpha。
- 嵌套 restore 测试现在明确检查 child scope 退出后先回到 pending snapshot，再显式 retry snapshot restore 回到 owner；rollback callback 在 snapshot 真正退出后执行。
- 提交：`36794212c9dccfbff8357e4dbbc628c03367a930`。
- **修复后验证：NOT RUN。** 请运行本轮命令；若失败，保留完整失败行与 panic 栈。不要把修复前 build/vet 结果记为本轮通过。


## Latest focused verification — DEV-1079 (2026-12-30)

The latest user-provided root `debug.log` records all six Background/feImage lifecycle tests passing (package result `ok github.com/jilieryuyi/go-svg 0.291s`, exit 0), plus successful `go build ./...` and `go vet ./...`. The passing group covers nested snapshot unwind, afterRestore callback ordering, feImage cleanup/panic recovery, fractional snapshot bounds, and unavailable Background isolation (success/error/panic subtests).

This is focused evidence only. No full-suite, race, fuzz, coverage, or independent renderer comparison result is present in this log.

**Next P0 verification — affine Background/filterRes:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## DEV-1075 latest affine Background/filterRes failure evidence (2026-12-30)

The latest user `debug.log` (blob `33f0c5e92007b2af89b6320cce814e23824fa4e9`) records successful `go build ./...` and `go vet ./...`, but both composed-affine Background tests fail. Device-raster controls pass; 8×8 and 13×11 filterRes cases fail.

The trace shows ordinary bilinear sampling for SourceGraphic. Background input checks whether the target sample center lies inside enable-background, but retains all in-bounds source taps and their original bilinear weights; scope-exterior source pixels are already transparent in the captured surface. The observed input weightSum is 1.0, not 0.75/0.945257, and the source taps are not renormalized by scope membership. Output restoration is constrained by the primitive subregion; the runtime call site does not pass a Background frame to the output resampler. Earlier wording that described scope-filtered/renormalized Background input taps or a second enable-background output mask was inaccurate. The direct SourceGraphic path is disabled while a Background frame is active; removing that guard without adapting Background frame/snapshot coordinates would be unsafe.

Do not relax the half-open region, remove normalization, add a global half-pixel offset, or change expected pixels. Next, add independent sampling invariants before prototyping Background-aware direct filterRes capture.

**Next focused test:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## DEV-1075 — latest full focused run (2026-12-30)

- Root `debug.log` blob SHA: `5391227ba7b422aee321aed5f24a09a8fbd29ff2`, 18,588 bytes; log-only commit `58bd0036c5eae0110ac60e467961aba3bad0367d`.
- Actual user-run `go build ./...` and `go vet ./...`: exit 0.
- Actual user-run focused test command selected both `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and `TestComposedAffineNestedSVGRegionScopesBackgroundImage` without subtest filtering. Both `device-raster` controls PASS; both 8×8 `filterRes-raster` cases FAIL; both 13×11 `anisotropic-fractional-filterRes` cases FAIL. Test process exit 1.
- 8×8 BackgroundAlpha input sample result alpha=84 from source tap alphas 80/128/128/0 with weights 0.25 each; SourceGraphic on the same grid reconstructs to about 223. 13×11 BackgroundAlpha sample result alpha=121; its out-of-scope tap has weight about 0.054743 but is transparent in the captured surface.
- 8×8 final Alpha pixel RGBA=(44,106,0,150), expected (128,64,0,192); 13×11=(117,69,0,186). BackgroundImage/multiply final pixel is (0,109,129,255) at 8×8 and (0,71,23,255) at 13×11, expected opaque black.
- Source review: `resampleBackgroundFilterSurfaceToRaster` checks the target sample center against the Background scope, then bilinearly samples all in-bounds taps. It does not remove scope-exterior taps from the interpolation weight sum; the captured source surface supplies transparent pixels outside the scope. The output restore call at `filter.go` around line 1114 passes only `primitiveRegion`, not a Background frame; its tap constraints are primitive-region constraints, not a second enable-background mask.
- No production or test assertion changes were made in this run. Root cause is not yet isolated; no coverage percentage, race, fuzz, full-suite, benchmark, or independent renderer result is established.
- Next: add an independent, analytically checkable rectangle/affine sampling baseline in the existing Background/Filter test files, then compare device coverage, filterRes input reconstruction, and primitive-region output restoration separately. Keep DEV-1075 OPEN / P0 until regression tests and post-fix execution pass.


## DEV-1075 — affine edge and uniform filterRes invariant tests (2026-12-30)

Latest user root `debug.log` blob SHA: `a00edac1dffe60a5e164675ac3446663b19406d8` (883 bytes).

Actual user-run:
- `go build ./...`: exit 0.
- `go vet ./...`: exit 0.
- `go test -run '^(TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestFilterResRoundTripPreservesUniformDeviceSurfaceAcrossOffsetRegions)$' -count=1 -parallel=1 -timeout=90s .`: PASS, package exit 0 (`ok github.com/jilieryuyi/go-svg 0.047s`).

The affine-edge test confirms BackgroundAlpha is byte-for-byte equal to the alpha-only projection of BackgroundImage over a transformed fractional enable-background region at 19×17 filterRes, and validates temporary pixel accounting. The uniform round-trip test confirms uniform premultiplied pixels survive device/filterRes/device conversion for upscaled and downscaled anisotropic raster sizes and offset device bounds.

These checks do not establish non-uniform edge-coverage correctness and do not resolve DEV-1075's composed-affine output failures. No source/test code changed in this run; no full suite, race, fuzz, coverage, benchmark, or independent renderer result is claimed. Keep DEV-1075 OPEN / P0.

Next verification: add a deterministic analytic rectangle/affine coverage oracle to distinguish direct target-cell coverage from the current device-surface bilinear reconstruction, and isolate output restoration separately.


## DEV-1075 — independent affine pixel-area oracle added (2026-12-30)

Latest user root `debug.log` blob SHA: `ecdbdafc65cd797a9aecb6eef062c795bc152c6f` (18,980 bytes).

Actual user run:
- `go build ./...` and `go vet ./...`: exit 0.
- Combined affine Background + invariant test command: exit 1. Both device-raster controls pass; the two composed-affine filterRes tests still fail at 8×8 and 13×11. The alpha-parity and uniform round-trip invariants pass.
- The observed final pixels are unchanged from the preceding DEV-1075 failure evidence: Alpha (44,106,0,150) / (117,69,0,186), Image multiply (0,109,129,255) / (0,71,23,255).

Added a test-local polygon clipping and shoelace-area oracle to `background_test.go`, plus `TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap`. The fixture checks independently known half-covered, fully covered, and outside pixels for an affine-transformed rectangle. It deliberately does not assert that bilinear reconstruction equals area coverage. This test-only addition is committed but **runtime verification is pending**; no production sampling code or existing expected values changed.

Next step: run the new oracle alongside the existing focused affine tests. If the oracle passes, use it to build a separate production-sampler comparison without conflating geometric coverage and reconstruction semantics. DEV-1075 remains OPEN / P0.


## DEV-1075 — affine pixel-area oracle 本地复测（2026-12-30）

- 最新根目录 `debug.log` blob SHA：`bb4704e33cddea1b3efb92e7912eb1ce2b4e0b91`（19,111 bytes）；日志提交：`715706c1438387ffdf2e642ad1a574d751265085`。
- 用户本地实际执行：`go build ./...`、`go vet ./...` 均 exit 0。
- 本轮定向测试命令同时包含 `TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap`、两项 composed-affine Background 测试及两项既有不变量测试。Go 测试进程 exit 1；失败清单仅包含两项 composed-affine Background 测试，因此新增几何 oracle 与两项不变量均未失败。device-raster 子用例通过；8×8 与 13×11 filterRes 子用例继续失败。
- BackgroundAlpha 最终像素：8×8 为 (44,106,0,150)，13×11 为 (117,69,0,186)，期望 (128,64,0,192)。BackgroundImage/multiply：8×8 为 (0,109,129,255)，13×11 为 (0,71,23,255)，期望不透明黑色。
- 新 oracle 的解析几何基准现已进入用户实际运行的测试命令且未出现在失败清单中。它验证仿射矩形与像素方格的 0、0.5、1 覆盖率，但不把面积覆盖率误当成双线性重建的规范定义。
- 静态执行路径仍是：活动 Background scope 禁止 SourceGraphic 直接写入 filterRes；SourceGraphic 先在 device raster 绘制再双线性转换，Background 输入则从已按 scope 捕获的 device surface 做 scope-aware 重建。两路输入的栅格化历史不同；本轮证据尚不能单独确定应修改输入采样、scope capture，还是最终输出重建。
- GitHub Actions push run `52657057719`（commit `715706c1438387ffdf2e642ad1a574d751265085`）查询时仍为 in progress，Test step 正在执行；不标记 CI 通过。
- 无生产代码或断言改动；没有全量测试、race、fuzz、coverage、benchmark 或独立 renderer 对照结果。DEV-1075 继续 OPEN / P0。
- 下一步：基于已验证的几何 oracle，新增单独的 filterRes sample-center / source-pixel reconstruction 对照，分别固定输入重建与输出恢复的变量；在语义明确前不更改区域半开边界、归一化策略或预期像素。


## DEV-1075 与全量回归超时复测（2026-12-30）

- 最新仓库根目录 `debug.log` blob SHA：`47bf6b23e4611b1bb556d0b1570b3c24b0bd48ff`（589,085 bytes）。
- 用户本地先执行 `git checkout .`（Git 输出 Updated 0 paths from the index，未见工作树路径被重置），再 `git pull`，从 `715706c14` 快进到文档提交 `80d2a7487`。
- `go build ./...`、`go vet ./...` 均 exit 0。
- 全量 `go test -timeout=60s` exit 1：运行约 60.063 秒后触发 `panic: test timed out after 1m0s`。超时栈停在 `TestUseReferenceDepthLimitForAcyclicChains`，活动调用链包含 `renderNodeWithBackgroundCapture`、`renderWithSVGReferenceStack`、`collectCSSRules` 和 `subtreeHasBackgroundFilter`。全量运行输出包含大量其他失败项；在超时终止前不能把它们都归因于 DEV-1075，也不能当作一份完成的全量测试结果。必须先单独运行深度边界用例，确认是否稳定超时及其错误路径。
- 用户随后执行了上轮指定的 5 项定向测试。独立仿射覆盖率 oracle PASS（含 half/full/outside 5 个子用例）；BackgroundAlpha/BackgroundImage 一致性不变量 PASS；uniform filterRes round-trip PASS。两项 composed-affine Background 测试仍失败，device-raster 控制通过，8×8 与 13×11 filterRes 两组失败。
- 8×8 BackgroundAlpha 输出 (44,106,0,150)，13×11 输出 (117,69,0,186)，期望 (128,64,0,192)；BackgroundImage/multiply 输出分别为 (0,109,129,255)、(0,71,23,255)，期望不透明黑色。
- 采样 trace 显示 8×8 的 Background 双线性 taps 各占 0.25，其中一个区域外 tap 为透明，结果 alpha 84；SourceGraphic 同一采样位置的四个 tap 中三个不透明、一个 alpha 159，结果明显不同。13×11 的区域外 tap 权重为 0.054743，Background alpha 重建为 121。该证据支持两路输入的 device-raster 预采样结果不同，但仍不足以断言 SVG 规范要求面积覆盖率或指定唯一修复阶段。
- 本轮没有生产代码或既有断言修改。DEV-1075 继续 OPEN / P0。全量测试未完成；无 race、fuzz、coverage、benchmark 或独立 renderer 对照结果。
- GitHub Actions push run `52657589883`（当前 main HEAD `4a6c0ab088f12c39a28d07d7f861548c8672fed4`）查询时仍在运行，Test step 尚未结束。
- 下一步先独立复测 `TestUseReferenceDepthLimitForAcyclicChains`，避免全量超时掩盖它自身的行为；同时保留 DEV-1075 定向复测。


## 2026-12-30 — panic cleanup / multi-level backdrop snapshot targeted rerun

- Latest user root `debug.log` blob SHA: `44aeabc9194d69ebbe19a300edeb56260e394703` (979 bytes), recorded by log commit `ad3bb438ce368e9e3b182558a8a4efb8295e3eca`.
- Exact user-run command: `go test -run '^(TestRenderFeImageFragmentPanicRestoresBackgroundAndReleasesSurface|TestMultiLevelFeImageBackgroundImageKeepsOuterBackdropSnapshot|TestMultiLevelFeImageBackgroundAlphaKeepsOuterBackdropSnapshot)$' -count=1 -parallel=1 -v -timeout=180s .`
- Result: PASS, exit 0; all three selected tests passed; package time 0.062s.
- Coverage: panic unwind restores Background state and releases its surface; nested BackgroundImage and BackgroundAlpha reads retain the outer backdrop snapshot. This is focused regression evidence only.
- Exact-HEAD GitHub Actions push run `52663301186` for `ad3bb438ce368e9e3b182558a8a4efb8295e3eca`: Test job FAILED (package test phase exit 1 after about 75.437s); Vet job SUCCESS. The CI full test run reported failures across composed-affine BackgroundAlpha/Image, nested Background/feImage/Pattern lifecycle, ClipPath, and CSS test groups. This is a real CI failure and is not superseded by the three local focused passes.
- No local build, vet, full-suite, race, coverage, fuzz, or benchmark result is present in this log. No SVG conformance percentage is updated.
- Next focused reproduction: `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .`. This isolates the known 8×8 and 13×11 filterRes Alpha failures before any production change.


## 2026-12-30 — latest full-suite log and composed-affine filterRes rerun

- Latest user root `debug.log` blob: `95372543a148c891b6212bfee84452cefb8073bd` (560,413 bytes), log commit `e1faf516a1e53c82a5230fc89bdbf0c651610b10`. The commit updates the log only; no production source or test code changed.
- `go test ./... -timeout=300s`: FAIL after about 110.912s. The log contains 714 top-level `--- FAIL: Test...` entries across Background/feImage/Pattern, Marker, Mask, ClipPath, Use, CSS, Path/Stroke and other areas. This is a failure-entry count, not evidence of 714 independent root causes.
- `go vet ./...`: PASS (exit 0). No build, race, fuzz, coverage, or benchmark result was recorded in this run.
- Focused `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha`: FAIL. `device-raster` passes; `filterRes-raster` yields RGBA (44,106,0,150) instead of (128,64,0,192); `anisotropic-fractional-filterRes` yields (117,69,0,186) instead of the same expected pixel.
- The full-suite log also shows both filterRes cases of `TestComposedAffineNestedSVGRegionScopesBackgroundImage` failing: 8×8 result (0,109,129,255), 13×11 result (0,71,23,255), both expected opaque black.
- Source review confirms the direct SourceGraphic filterRes path is disabled whenever `budget.background != nil`; it then renders to device scratch and resamples. BackgroundImage/Alpha are also derived from the device-space backdrop snapshot. Removing that guard alone is unsafe because it does not make the backdrop snapshot raster-space aware and could break nested scope/clip semantics.
- DEV-1075 remains OPEN / P0. Do not change expected pixels, blend equations, or half-open Background region semantics. The broad suite failures must be clustered and isolated separately rather than attributed wholesale to DEV-1075.
- Next command isolates the corresponding BackgroundImage filterRes path: `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundImage$' -count=1 -parallel=1 -v -timeout=180s .`.


## 2026-12-30 — BackgroundImage filterRes trace isolates edge-stencil mismatch

- Latest user root debug.log blob SHA: 22acb592543ed1abc339c50ef8af42dba70cf927 (10,796 bytes), recorded by main commit 78cba43f887df34dfe124cf158ba9262be17556b (debug test). go vet ./... passed; focused TestComposedAffineNestedSVGRegionScopesBackgroundImage failed. No full-suite run was recorded in this log.
- device-raster passed. filterRes-raster output (0,109,129,255) and anisotropic-fractional-filterRes output (0,71,23,255), both expected opaque black.
- The trace isolates a likely cause: the filterRes destination sample center maps to device (4,2), which is inside the enable-background half-open region at local (1,1). Its bilinear source stencil nevertheless includes tap (4,2), whose device pixel center maps to local (2,0.5), exactly outside the exclusive right edge. Earlier Background surface accumulation/seeding/snapshot publication applies backgroundPixelInRegion per device pixel center and has already zeroed that tap. Background resampling therefore produces premultiplied blue/alpha (0,0,167,167), while SourceGraphic's matching stencil includes all four taps and produces green/alpha (0,231,0,231). The multiply blend consequently retains green/blue instead of black.
- In the 13×11 case, the corresponding outside-region tap has weight 0.054743 (other tap weights 0.008589, 0.936167, 0.000502), confirming the error varies continuously with anisotropic/fractional scale. The trace also shows a second resampling stage when filter output is mapped back to device pixels.
- resampleBackgroundFilterSurfaceToRaster currently assumes the source surface was already region-clipped and deliberately keeps transparent tap weights without renormalization. That sampler contract is internally consistent; the likely defect is clipping the stored historical backdrop at device-pixel centers before filterRes interpolation. A fix must distinguish historical backdrop sampling data from region-limited publication/observable pixels, or implement an equivalent continuous pre-sampling clip. Do not remove all region clipping: nested scope and publication isolation must remain intact.
- This is a strongly supported root-cause direction, not yet a verified fix. No production source, assertions, or expected SVG semantics were changed. DEV-1075 remains OPEN / P0.
- Next command jointly exercises the half-open region control and both composed-affine Alpha/Image filterRes regressions: go test -run '^(TestComposedAffineNestedSVGBackgroundInputsShareHalfOpenRegionEdges|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -v -timeout=180s .


## 2026-12-30 — composed-affine Background/filterRes latest rerun and exact-HEAD CI

- Latest user root `debug.log` blob SHA: `8d54334660cdd4ed3d36350b4f3a7562d4f3274a` (18,663 bytes); current observed main HEAD before this documentation update: `3c28a1e7a93460d6dbdf2a05e5b377b94d632d93`.
- User local command: `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage|TestBackgroundRegionPreservesHalfOpenPixelCentersAfterAffineTransform)$' -count=1 -parallel=1 -timeout=180s .` — FAIL (exit 1). BackgroundAlpha and BackgroundImage device-raster controls pass; both filterRes-raster and anisotropic-fractional-filterRes cases fail. The half-open region control has no failure entry in the captured log.
- Latest Alpha output: 8×8 `(51,102,0,153)`, 13×11 `(117,69,0,187)`; expected `(128,64,0,192)`. Latest Image output: 8×8 `(0,99,128,255)`, 13×11 `(0,62,23,255)`; expected opaque black.
- Trace confirms the same sample-center/tap-stencil mismatch: the 8×8 Background sampler retains 0.75 total tap weight because one 0.25 tap is already transparent outside the half-open region; the 13×11 case retains 0.945257. SourceGraphic uses all four taps. This remains evidence for premature device-pixel-center clipping of historical backdrop data, not proof of a complete fix design.
- Exact-HEAD GitHub Actions push run `52688347506` for commit `3c28a1e7a93460d6dbdf2a05e5b377b94d632d93`: Test job FAILED after 58.784s; Vet step SUCCESS. CI used Go `1.26.0 linux/amd64` and `go test ./...`. The captured test log has 716 unique top-level failing test names (1280 failure lines including subtests), beginning with the two composed-affine tests and then spanning Background/feImage/Pattern, ClipPath, CSS, embedded SVG/Use, Mask and related rendering suites. This is a failure-name count, not a count of independent root causes. `cmd/pngdiff` passed; `cmd/svg2image` has no test files.
- The CI failure breadth is materially larger than the three-test local targeted run. Do not attribute all CI failures to DEV-1075 without isolating the earliest stable failure signatures. No local build, local vet, full local suite, race, fuzz, coverage, benchmark or independent renderer result is established by this log.
- DEV-1075 remains OPEN / P0. Do not change expected pixels, disable scope clipping, or loosen assertions. Next: isolate the first adjacent nested Background/feImage failure from the CI list, while retaining the composed-affine regression group as a separate reproducer.


## 2026-12-30 — nested composed rotation/shear BackgroundAlpha publication rerun

- Latest root `debug.log` on `main`: blob SHA `382789aba3f0f1240368a7f4a3a07af0fca6a8ab` (571,303 bytes), recorded by log-only commit `2413e454fab14e6b1c46b53512c969a8ce2ac272`. The log confirms `git checkout .` changed zero paths and `git pull` fast-forwarded to the prior documentation HEAD; it does not establish the user's current worktree state after the run.
- Targeted composed-affine Alpha/Image/half-open command: FAIL (exit 1). The two device-raster controls pass; filterRes-raster and anisotropic-fractional-filterRes fail for both BackgroundAlpha and BackgroundImage. This reproduces the separate DEV-1075 filterRes edge-stencil issue; do not merge it with the nested publication failure below.
- Full `go test ./... -timeout=300s`: FAIL (exit 1) after 106.771s. The captured full-suite section contains 716 top-level `--- FAIL: Test...` entries and 564 nested failure entries. These are failure entries, not independent root causes. `cmd/pngdiff` passes; `cmd/svg2image` has no test files.
- `go vet ./...`: PASS (exit 0).
- Independent rerun `go test -run '^TestNestedBackgroundAlphaPublicationUsesComposedRotationShearRegion$' -count=1 -parallel=1 -timeout=180s -v .`: FAIL (exit 1). Only the sample at device pixel (3,0) fails: alpha 210, expected approximately 220; the other asserted samples do not appear in the failure output. The fixture maps local region [0,1)×[0,1) through matrix(0 1 -1 1 4 0), and the intended nested contribution should be visible to the later outer BackgroundAlpha sibling.
- Static source review shows the nested new-scope path seeds a child surface, synchronizes child pixels, composites private scope layers, and then synchronizes the enclosing owner in `renderNodeWithBackgroundCapture`. The observed 10-alpha shortfall is consistent with a stale or partially published outer Background snapshot, but the current log has no per-boundary pixel trace and does not identify which publication boundary loses the contribution. No production fix or expected-value change is justified yet.
- DEV-1075 remains OPEN / P0. Next: add bounded opt-in diagnostics for pixel (3,0) at nested scope seed, child commit, scope restore, outer capture commit, and outer Background synchronization; keep all existing assertions unchanged. Re-run the isolated test before touching publication semantics. No local race, fuzz, coverage, benchmark, independent-renderer, or conformance-percentage result is established.


## 2026-12-30 — focused nested Background publication trace added

- The latest isolated rerun in the user's log failed only at pixel (3,0): alpha 210 versus approximately 220. Static review narrowed the suspected boundary to the nested scope's completed layer being committed and synchronized into the enclosing Background frame; no single faulty line is proven yet.
- Added opt-in diagnostics to `renderNodeWithBackgroundCapture` for pixel (3,0), reporting the owner generation/region, pre-commit layer/destination/backdrop values, and post-synchronization destination/backdrop values. The existing diagnostic switch is enabled only inside `TestNestedBackgroundAlphaPublicationUsesComposedRotationShearRegion` with `t.Setenv`; ordinary test runs remain quiet. No rendering decision, expected value, or assertion was changed.
- Commits: `ef6d631f73781b183ffa49f155a2171bfd5b1812` (trace instrumentation), `fd8a18016e12447a4f5d03cde4ddbcf6104088d6` (test-local trace activation). Runtime verification is pending; do not treat this diagnostic patch as a fix.
- Next: run the isolated test and inspect the ordered `[background-capture]` records to determine whether the nested layer itself is under-composited or the enclosing frame misses the committed pixel. Keep DEV-1075 OPEN / P0 and preserve all existing assertions.


## 2026-12-30 — affine BackgroundAlpha publication fixture isolated from edge coverage

- Latest user `debug.log` (root blob `aaffb9423e876851259e61bf18589d045af449d5`, 556,610 bytes): isolated `TestNestedBackgroundAlphaPublicationUsesComposedRotationShearRegion` still failed at (3,0), alpha 210 vs 220. Full suite failed after 111.745s; `go vet ./...` passed. The full suite contained 717 top-level failure entries (not independent root causes); `cmd/pngdiff` passed.
- The ordered capture trace disproves the stale-publication hypothesis for this pixel: the outer destination and published backdrop agree at each completed commit. Red is alpha 128; the nested green filtered contribution is alpha 40; after the nested group the outer backdrop is alpha 148; blue then reads alpha 148 and the final source-over alpha is 210.
- Root cause of this focused test's 10-alpha discrepancy is a fixture confound, not a missing snapshot publication. The nested transformed rect coincided with the enable-background region edge. The filter's ideal in-scope SourceGraphic alpha is 128 × BackgroundAlpha 128 / 255 ≈ 64, but the renderer's independent 4×4 coverage rasterizer counted 10 of 16 subpixel samples (0.625 coverage) at pixel (3,0), producing 64 × 0.625 = 40. The transformed device-pixel center is in the region, but that does not make the entire geometric pixel cell fully covered.
- Corrected only the regression fixture geometry: extend the rect's local x range to [-1,1] while keeping the nested enable-background region [0,1)×[0,1) and the same affine transform. This makes the SourceGraphic fully cover the target device pixel while BackgroundAlpha remains constrained by the original region, so the test isolates snapshot publication as intended; all expected alpha assertions remain unchanged. Removed the temporary production trace and test-local environment toggle.
- Commits: `b3beaa42b567a16041e64f89158c85c8cde26ffc` (remove temporary trace), `a6365534109c631f360389fd3a80bd9b3fc21185` (fixture correction). The corrected focused test has NOT yet been run in this environment; user runtime verification is required. This is a test-fixture correction, not a production renderer fix, and does not resolve the separate filterRes sampling failures or the broad full-suite failures.
- Next: run the focused affine publication regression, then re-run the composed-affine filterRes regression separately. Keep DEV-1075 OPEN / P0 until both and broader suite failures are independently resolved. Race, fuzz, coverage, benchmark, and independent-renderer checks remain unverified.


## 2026-12-30 — normalize affine Background filterRes edge samples

- Latest user root `debug.log` (blob `2f51515eb39770946a2a84e91c7c0a08ceeaf53e`, 546,733 bytes): `go test ./... -timeout=300s` failed after 105.540s with 715 top-level failure entries; `go vet ./...` passed; `cmd/pngdiff` passed. The isolated `TestNestedBackgroundAlphaPublicationUsesComposedRotationShearRegion` passed after the prior fixture correction.
- The remaining composed-affine regression pair, `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and `TestComposedAffineNestedSVGRegionScopesBackgroundImage`, failed only in the `filterRes` and anisotropic/fractional `filterRes` subcases; device-raster controls passed. Trace showed the filter-raster sample center inside the explicit Background region, but one of its four bilinear reconstruction taps outside the region was excluded without normalizing the remaining weights (weight sum 0.75 in the 8×8 case). This reduced an otherwise uniform alpha-128 Background sample to alpha 96 and also biased BackgroundImage colors.
- Fixed `resampleBackgroundFilterSurfaceToRaster` in `filter.go`: after excluding out-of-region taps, divide each accumulated premultiplied channel by the surviving weight sum. Sample centers outside the Background region remain transparent; taps outside the region remain excluded; no assertions or expected pixel values were weakened. Updated the function comment to match the implemented boundary semantics.
- Removed the two test-local `GO_SVG_BACKGROUND_TRACE` activations from `background_test.go` after collecting the needed diagnostics, keeping normal test output bounded.
- Commits: `8704212b162af329c4ba3bd2fea4db150ff9547f` (filterRes weight normalization), `c8f306828e2e25ed0aa811665ca581ddda92fbd3` (remove temporary test trace activations). The source patch has not yet been executed locally in this environment; runtime verification is pending. The large full-suite failure set remains open and must be triaged by independent root causes; do not infer a broad pass from this focused fix.
- Next: run the two composed-affine Background filterRes regression tests together, then investigate the next failure family only after confirming these results. Race, fuzz, coverage, benchmark, and independent-renderer checks remain unverified.


## 2026-12-30 — composed-affine Background filterRes normalization did not resolve regression

- Latest user root `debug.log` (blob `97f08d1fa7fab7a59e2e5f48c3365ce9c3b6c047`, 537,954 bytes): `go test ./... -timeout=300s` failed after 104.359s with 717 top-level failure entries; `go vet ./...` passed. The two focused composed-affine Background tests were rerun and still fail in both filterRes variants; their device-raster controls pass. The earlier nested BackgroundAlpha publication fixture test is not reported as failing in this run.
- The prior change that normalized surviving bilinear tap weights did not fix the regression. The observed filterRes output for BackgroundAlpha is `RGBA{68,93,0,162}` versus `RGBA{128,64,0,192}` (8×8), and `RGBA{124,66,0,190}` versus the same expected value (13×11). BackgroundImage similarly returns non-black colors where the test expects opaque black. Do not mark this defect fixed or infer that the prior weight-sum hypothesis was sufficient.
- Added bounded, test-local activation of the existing `GO_SVG_BACKGROUND_TRACE` diagnostics only in the filterRes subtests of `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and `TestComposedAffineNestedSVGRegionScopesBackgroundImage`. The trace reports the raster-to-device mapping, region-local sample coordinates, each bilinear tap's region membership and RGBA value, and the reconstructed result around device sample (4.5,1.5). No expected values or rendering assertions changed.
- Commit: `91c11d99cec9ff2913f83e88f1c3a4c29d1786c2` (focused trace activation). The new trace has not yet been executed. The normalization change in `filter.go` remains present but unverified and must be reassessed from the next trace before further production edits.
- Next: run only the two composed-affine Background tests and inspect the new `[background-resample]` records. Keep DEV-1075 OPEN / P0. Full-suite failure families, race, fuzz, coverage, benchmark, and independent-renderer checks remain unresolved/unverified.


### DEV-1075 — affine Background filterRes output restoration

- Latest user test log: root `debug.log`, blob `6687ea65ea8df4a98081d1de6d15dc4f57f9082f` (557,529 bytes). The full `go test ./... -timeout=300s` run failed after 107.789s; `go vet ./...` passed and `cmd/pngdiff` passed.
- Focused traces showed Background input resampling itself returned the expected uniform in-scope sample, but final device restoration blended that valid raster sample with neighboring out-of-scope raster samples. The raster compositor accepted the active `backgroundFrame` but did not forward it to `resampleFilterSurfaceToDeviceWithinFloatRegion`, silently selecting ordinary bilinear reconstruction.
- Fix: forward the scoped frame during restoration. For output sample centers inside the Background scope, reconstruction now excludes out-of-scope taps and normalizes the remaining weights. For centers outside the scope, it retains ordinary reconstruction so valid SourceGraphic/non-backdrop output is not discarded.
- Removed temporary test-local trace activation after capturing the evidence. The existing affine BackgroundAlpha and BackgroundImage regression cases remain the acceptance tests; this change is not yet verified by a Go test run.
- DEV-1075 remains OPEN pending user execution of the focused regression command and then the bounded full suite. Do not mark coverage complete based on this source change alone.

- Additional trace review: the BackgroundImage `feBlend` case also shows nonzero blue in intermediate `feBlend` raster pixels (for example, raster (1,1) has blue 0x43) because its SourceGraphic input is partially covered at that raster sample. Therefore the restoration change is a targeted correction to scoped-boundary reconstruction, not yet a demonstrated complete fix for both regressions. Re-run both focused cases; if BackgroundImage still fails, investigate the affine SourceGraphic resampling / filterRes sample alignment separately rather than attributing it to the Background-scope tap mask.


### DEV-1075 — focused regression rerun (2026-12-30)

- Latest user root log: `debug.log`, blob `07662133ad64846f97a7d37d149844efa96c2fcc` (2,886 bytes). The user pulled `80a778137`; `go vet ./...` passed. Both focused tests ran, but only the device-raster subtests passed; both 8x8 and 13x11 filterRes subtests still failed.
- BackgroundAlpha actual pixels: `RGBA(116,69,0,186)` and `RGBA(124,65,0,190)`, expected `RGBA(128,64,0,192)`. BackgroundImage actual pixels retain blue `0x56` and `0x15`, expected opaque black.
- The prior fix therefore changes the restoration behavior but does not resolve the two regressions. No further production change is justified until fresh traces separate Background input resampling, SourceGraphic resampling, intermediate primitive output, and final restoration.
- Re-enabled test-local `GO_SVG_BACKGROUND_TRACE` only for the two filterRes subtests in `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and `TestComposedAffineNestedSVGRegionScopesBackgroundImage`. This produces bounded trace output for the existing sample location. Next run should capture `[background-resample]`, `[sourcegraphic-resample]`, `[background-blend]`, and `[background-output]` lines.
- DEV-1075 remains OPEN/P0. Current code is not verified; do not update SVG feature coverage to complete based on these changes.


### DEV-1075 — trace identifies SourceGraphic edge coverage as the remaining divergence (2026-12-30)

- Latest user root `debug.log` (blob `6915e5850676549a8c23c004fb0a4ecca0daf483`, 15,574 bytes): user pulled `9b2a4a020`; `go vet ./...` passed; both focused tests still fail for 8×8 and 13×11 filterRes while both device-raster controls pass.
- The new trace confirms Background resampling is now correct at the inspected sample: the 8×8 BackgroundAlpha sample is `RGBA(0,128,0,128)` with surviving weight 0.75 normalized; BackgroundImage is opaque blue with the same normalized support. The 13×11 samples likewise retain the expected uniform backdrop value.
- The first demonstrated mismatch is the SourceGraphic input. Its device-space bilinear taps include a partially covered edge pixel `RGBA(159,0,0,159)` (or green equivalent), mixed with three fully covered taps. The resulting SourceGraphic contribution is only alpha 231 (8×8); the anisotropic case yields alpha approximately 188–254 depending on the raster sample. This reduced source alpha explains both symptoms: BackgroundAlpha composition yields alpha below the expected 192, and multiply blending against opaque blue leaves a blue residual (0x56 for 8×8; 0x15 for 13×11) because the blend formula retains the backdrop contribution where SourceGraphic is transparent.
- Final output restoration still has a boundary-aware tap restriction, but it cannot recover source coverage lost earlier. Do not add a post-blend color/alpha correction. The remaining investigation is the SourceGraphic device-to-filterRes conversion: determine whether the current pre-rasterize-then-bilinear-resample pipeline is incorrectly softening geometry at this affine sample, and whether filterRes should rasterize SourceGraphic directly in filter raster space or use a coordinate-consistent coverage reconstruction. Preserve correct antialiasing at genuine geometry edges; do not blindly renormalize SourceGraphic alpha.
- No production change was made in this iteration. DEV-1075 remains OPEN / P0; no test assertions were weakened. Race, fuzz, coverage, benchmark, independent-renderer checks, and the broad suite remain unresolved or unverified.
- Next: isolate SourceGraphic coverage at the device raster taps and compare it with the expected transformed geometry coverage at the corresponding filterRes sample before changing the renderer.


### DEV-1075 — isolate the affine backdrop fixtures from SourceGraphic geometry edges (2026-12-30)

- Latest user root `debug.log` (blob `0bbed65d072f384150c5b380942256b8744c67f8`, 15,541 bytes): user pulled the prior documentation commits; `go vet ./...` passed; both composed-affine tests still fail for 8×8 and 13×11 filterRes while device-raster controls pass.
- The new traces locate the SourceGraphic partial-alpha tap at the foreground rectangle's own left edge: both tests used foreground geometry `x=0,y=0,width=8,height=8`. Under the rotation/shear transform, the bilinear support for the asserted interior sample includes a device pixel centered on that geometric edge (RGBA alpha 159), so the resampled SourceGraphic is correctly antialiased at that tap. This is not evidence that SourceGraphic alpha should be renormalized. The previous diagnosis that the SourceGraphic resampler itself was necessarily defective was too strong.
- The tests are intended to verify enable-background scope behavior, not the foreground rectangle's geometric edge. Extended only the filtered foreground rectangles in both fixtures to `x=-1,y=-1,width=10,height=10`, ensuring the complete reconstruction footprint at the asserted sample is covered. The existing backdrop scope, transforms, filterRes dimensions, and pixel expectations are unchanged. Removed test-local trace activation so ordinary output remains bounded. The background/sibling rectangles already extend beyond this area.
- Commit: `2ba6af0492dda97544e7d96f326fa80982c68e4c`. This is a fixture isolation correction, not a production renderer change; it has NOT yet been executed by Go tests. If the focused cases pass, separately retain/add coverage for genuine SourceGraphic edges under filterRes rather than treating this fixture as proof of general filterRes correctness.
- DEV-1075 remains OPEN pending runtime verification. The broad suite, race, fuzz, coverage, benchmark, and independent-renderer checks remain unresolved or unverified.
- Next: rerun the two composed-affine Background tests; if they still fail, inspect the new actual pixels without re-enabling verbose traces unless needed.


## Background filterRes affine-scope diagnostic checkpoint (2026-12-30)

- Latest user-run log after commit `83d870f3`: `go vet ./...` passed; `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and `TestComposedAffineNestedSVGRegionScopesBackgroundImage` still fail only in the two explicit filterRes variants. Their device-raster subtests pass.
- Expanding both filtered foreground rectangles beyond the nested viewport did not resolve the filterRes failures. Do not treat the earlier source-edge explanation as established.
- Commit `774d1a0` adds test-local `GO_SVG_BACKGROUND_TRACE` to the two focused regression groups. The trace is bounded by the existing renderer diagnostics around device sample (4,1) and records Background resampling, SourceGraphic taps, and final output reconstruction.
- Next: inspect the first divergent stage in the new trace before changing production sampling/compositing. Keep DEV-1075 open; no protocol coverage or pass status is claimed. No Go tests were run by the editing environment.


### DEV-1075 — 2026-12-30 affine filterRes trace: scope-mask and SourceGraphic edge evidence

- Latest root `debug.log` is 32,045 bytes (blob `8c88c22f984b1a18a862e32d688c668307d39b25`); main HEAD at inspection is `1839f126903162425ff810179c6f005b32bd9e11`. That commit changes only `debug.log`; no source or test files changed in this log-only commit.
- The user-run six-test Background/filterRes control command passes (exit 0). The focused `TestComposedAffineNestedSVGRegionScopesBackground(Alpha|Image)` command fails (exit 1): both Alpha and Image fail in 8×8 and 13×11 filterRes variants. The log does not establish a passing fix.
- 8×8 Alpha trace: filter raster (2,2) maps to device=(3.25,3.5), regionLocal=(1.75,1.75), which is inside the 2×2 Background scope, but both device taps (2,3) and (3,3) are rejected by the device-pixel-center region mask. The Background sample is consequently transparent. In contrast, the 13×11 sample (2,2), regionLocal=(0.307692,0.727273), retains three accepted taps and produces the expected opaque backdrop color. This is concrete evidence that a filterRes sample center inside the scope can lose its backdrop when its device-resolution reconstruction footprint contains no pixel centers inside the scope.
- SourceGraphic remains a separate contributor: at 8×8 raster (1,2), one device tap is partially covered (alpha 0x8f), yielding source alpha 0xf1; the multiply result retains blue 0x0e. At 13×11, raster (1,2) source alpha is 0xe6, and raster (2,2) combines partially covered green with blue backdrop, leaving blue 0x0c. Do not conflate this geometry-edge antialiasing with the Background scope-mask loss.
- Output reconstruction also samples mixed primitive pixels. For 8×8 Alpha, its 2×2 output footprint includes alpha 0x80, 0x80, 0x79, and 0, producing red/alpha 0x75 before final composition. The 13×11 footprint is clipped by the primitive raster bounds and returns red/alpha 0x7f. These are observed intermediate values, not proof that output reconstruction alone is the root cause.
- Next investigation: create independent invariants for (1) a filterRes sample center inside an affine Background scope whose device taps all lie outside the pixel-center mask, (2) SourceGraphic geometric coverage at the suspect filterRes centers, and (3) filterRes-to-device output reconstruction. Compare against direct coverage or replayed historical backdrop only after establishing the expected SVG semantics. Do not alter blend equations, half-open boundaries, expected pixels, or normalize SourceGraphic alpha to hide the mismatch.
- No production code or test assertions were changed in this iteration. DEV-1075 remains OPEN / P0; broad suite, race, fuzz, coverage, benchmarks, and independent-renderer checks remain unverified.


### DEV-1075 — 2026-12-30 rerun: scope-mask loss reproduced; SourceGraphic edge is distinct

- Latest root `debug.log` (32,902 bytes, blob `ed3bae475d00308175285124d98c2a03e08d69f2`) was produced after pull at main HEAD `8780dd1fecd42f8cf6af68628219d0ed95f7037a`. The HEAD commit changes only `debug.log` (16 additions, 7 deletions); no renderer or test source changed.
- The focused command `go test -run '^TestComposedAffineNestedSVGRegionScopesBackground(Alpha|Image)$' -count=1 -parallel=1 -timeout=180s .` exits 1. Both device-raster controls pass, while filterRes-raster and anisotropic-fractional-filterRes fail for both Alpha and Image. The same log records `go build` and `go vet` exit 0.
- Alpha final pixels remain RGBA(0x75,0x45,0,0xba) for 8×8 and RGBA(0x7f,0x40,0,0xbf) for 13×11; expected RGBA(0x80,0x40,0,0xc0). Image final pixels remain RGBA(0,0x15,0x05,0xff) and RGBA(0,0,0x0f,0xff), expected opaque black.
- The 8×8 Background trace confirms the filterRes sample raster (2,2) maps to device=(3.25,3.5), scope-local=(1.75,1.75), inside the 2×2 scope; however both device taps (2,3) and (3,3) are outside the pixel-center region mask, so Background resampling yields transparent at this interior filterRes sample. For 13×11 raster (2,2), three taps are accepted and the Background sample is RGBA(0,128,0,128), demonstrating the anisotropic grid changes the tap footprint.
- SourceGraphic is a separate effect, not the explanation for the missing Background sample: at the 8×8 raster (2,2), its taps are fully opaque, while Background is transparent. At raster (1,2), SourceGraphic includes an alpha=0x8f geometric-edge tap; multiply output then retains blue=0x0e. The corresponding 13×11 trace has source alpha=0xe6 at raster (1,2), and blue=0x0c at raster (2,2). Keep these as separate invariants and do not compensate one by changing the other.
- Output reconstruction still blends primitive samples with different values (including transparent/partial pixels in Alpha); it remains a separate stage to test, not a proven sole cause. Do not change blend formulas, half-open scope semantics, expected pixels, or normalize SourceGraphic alpha.
- No production or test source changed; DEV-1075 remains OPEN/P0. Build and vet passed per user log; focused tests failed. Broad suite, race, fuzz, coverage, benchmark, and independent-renderer checks remain unverified.
- Next: add minimal tests that isolate (a) filterRes sample-center membership versus device-tap pixel-center mask for Background, (b) SourceGraphic coverage independently with an opaque extended primitive, and (c) output reconstruction with a synthetic known raster. Only then implement a production fix tied to a demonstrated invariant.


### DEV-1075 — 2026-12-30 follow-up: output reconstruction also rejects taps for an interior sample

- Latest root `debug.log` is 31,981 bytes (blob `dcb4ee2a3a06feddaf5ca54d05bbdfbd0884a445`); main HEAD before this documentation update is `9b6c3b4c62d9f1c636aa03d4f6a635780a1c1a60`. That commit changes only `debug.log`; renderer and test sources are unchanged. User log shows `go build` and `go vet` exit 0.
- The logged focused command includes `TestComposedAffineNestedSVGRegionScopesBackground(Alpha|Image)` and `TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges`. Overall exit is 1 because the Alpha and Image composed-affine tests still fail in both filterRes-raster and anisotropic-fractional-filterRes cases. No failure is reported for the standalone edge-matching control test. The device-raster subtests remain passing.
- Alpha final pixels remain (0x75,0x45,0,0xba) for 8×8 and (0x7f,0x40,0,0xbf) for 13×11, expected (0x80,0x40,0,0xc0). Image remains (0,0x15,0x05,0xff) and (0,0,0x0f,0xff), expected opaque black.
- The 8×8 Background resample trace again proves an interior filterRes sample (raster 2,2; device 3.25,3.5; regionLocal 1.75,1.75) has both positive-weight taps rejected by `inRegion`, leaving transparent Background, while SourceGraphic at the same raster sample has two fully opaque positive-weight taps. This isolates the missing backdrop from SourceGraphic coverage at that sample.
- New independent evidence appears in `background-output`: for output device pixel (4,1), the reconstructed sample center is inside the primitive region, but one of its four taps (raster 2,2) is rejected by the region mask. The remaining accepted taps have alpha 0x80, 0x80, and 0x79; output becomes RGBA(0x75,0,0,0x75). For the 13×11 case, two output taps are outside the region, leaving weightSum=0.791667 and output RGBA(0x7f,0,0,0x7f). Thus the same center-membership versus tap-mask mismatch is present in output reconstruction, not only in Background input reconstruction.
- This does not yet prove that all output reconstruction should ignore the mask: determine the correct SVG filter primitive region clipping and sampling semantics before changing it. Add separate invariants for Background input reconstruction and final output reconstruction; retain SourceGraphic coverage as a third independently measured path. Do not renormalize partial accepted weights, alter blend equations, relax expected pixels, or remove region clipping without a standards-based argument.
- No source or test changes were made in this iteration. DEV-1075 remains OPEN/P0; build/vet passed per the user log, focused command failed. Full suite, race, fuzz, coverage, benchmark and independent-renderer comparison remain unverified.


### DEV-1075 — 2026-12-30 latest rerun: same filterRes failures, no source delta

- Latest root `debug.log`: 31,979 bytes, blob `923608ecd0e75b7eef45b512ca2e59d6eb33df3c`. The log-only commit is `8c885f2bb3b1917071c338b85809d0a71ea4710b`; GitHub commit metadata confirms its only changed file is `debug.log` (13 additions, 13 deletions). No renderer or test source changed in this commit.
- User-run command: `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackground(Alpha|Image)|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges)$' -count=1 -parallel=1 -timeout=180s .` exits 1. Alpha and Image both fail in `filterRes-raster` and `anisotropic-fractional-filterRes`; device-raster subtests have no failure entries. The standalone edge-matching control is included in the command and has no reported failure. The log records `go build` and `go vet` exit 0.
- Alpha pixels remain RGBA(0x75,0x45,0,0xba) for 8×8 and RGBA(0x7f,0x40,0,0xbf) for 13×11, expected RGBA(0x80,0x40,0,0xc0). Image remains RGBA(0,0x15,0x05,0xff) and RGBA(0,0,0x0f,0xff), expected opaque black.
- The 8×8 Background input trace again shows raster (2,2) centered at device=(3.25,3.5), scope-local=(1.75,1.75), but both positive-weight device taps (2,3) and (3,3) are outside the scope mask. SourceGraphic at the same raster sample has fully opaque taps. This confirms that the missing Background at this sample is not caused by the SourceGraphic edge.
- The final output trace also continues to reject samples outside the primitive region. In the 13×11 Image case, output reconstruction for device pixel (4,1) has centerInside=true, but taps (2,1) and (3,1) are rejected; the accepted taps carry blue values 0x3d and 0, producing blue=0x0f with weightSum=0.791667. This is evidence of a second region-aware reconstruction boundary, but does not by itself establish whether the tap rejection or the upstream raster values are incorrect.
- The intermediate multiply trace still contains a SourceGraphic edge contribution (e.g. alpha 0x8f at raster (1,2)) and non-black output before final reconstruction. Keep Background-scope sampling, SourceGraphic geometric coverage, and output restoration separate. Do not alter blend equations, half-open scope rules, expected pixels, or blindly normalize accepted tap weights.
- No source/test change was made in this iteration. DEV-1075 remains OPEN/P0. Build/vet pass per user log; focused test command fails. Broad suite, race, fuzz, coverage, benchmark, and independent-renderer checks remain unverified.


### DEV-1075 — 2026-12-30 latest trace: distinguish output mask from transparent upstream taps

- Latest root `debug.log` is 31,979 bytes (blob `14e8ff93bad90dca7a63f771286ff9a5102fbbc5`). Main HEAD at log capture is `12d066e6b679bc0c3339430e7bab58a7cf80a42b`; the commit is titled `debug test`. The current log records `go build` and `go vet` exit 0, and the focused Background/filterRes command exits 1. Alpha and Image both fail in `filterRes-raster` and `anisotropic-fractional-filterRes`; no device-raster failure is recorded. The edge-matching control has no failure record.
- Alpha pixels remain RGBA(0x75,0x45,0,0xba) (8×8) and RGBA(0x7f,0x40,0,0xbf) (13×11), expected RGBA(0x80,0x40,0,0xc0). Image remains RGBA(0,0x15,0x05,0xff) and RGBA(0,0,0x0f,0xff), expected opaque black.
- Background input at 8×8 raster (2,2): sample center device=(3.25,3.5), scope-local=(1.75,1.75), inside the 2×2 scope, but both positive-weight device taps (2,3) and (3,3) are outside the scope mask and contribute transparent. SourceGraphic at that same raster sample has two fully opaque positive-weight taps. This continues to isolate a missing Background input at an interior filterRes sample.
- Important correction to the prior output-stage diagnosis: for the 8×8 output pixel (4,1), all four output taps are marked `inRegion=true`; the last tap at raster (2,2) is transparent in the Alpha trace, and the weighted output is RGBA(0x75,0,0,0x75). Thus the 8×8 output attenuation is not caused by output-region tap rejection; its transparent input value is already present in the primitive raster. In the Image trace, all four 8×8 output taps are also in-region, but the raster contains non-black values before reconstruction (including blue=0x42 and green=0xff), so the output reconstruction is not the sole origin of the color error.
- The 13×11 output trace remains different: output sample center for device (4,1) is inside the primitive region, but taps (2,1) and (3,1) are outside it; the two accepted taps have blue values 0x3d and 0, resulting in blue=0x0f with weightSum=0.791667. Treat this as a separate anisotropic output-boundary case, not a general explanation for the 8×8 result.
- Keep three paths separate: Background scope-to-filterRes resampling, SourceGraphic edge coverage (the 13×11 raster (2,2) taps include alpha=0x8f), and filterRes-to-device output reconstruction. Do not remove region clipping, renormalize taps, alter blend equations, or change expected pixels without a standards-backed invariant.
- No source/test change or Go test execution by the editing environment is claimed. DEV-1075 remains OPEN/P0. Build/vet PASS and focused test FAIL are based on the user's log; full suite, race, fuzz, coverage, benchmarks, and independent-renderer checks remain unverified.


### DEV-1075 — 2026-12-30 latest rerun: sampler behavior confirmed in source

- Latest root `debug.log` is 31,979 bytes (blob `263d9e7856129874d962b5d8a13728f1d02a49c3`). Main HEAD at test capture: `4ab499785c3b32ee8dcc41735ad777652baf22b3`, commit `debug test`; GitHub commit metadata confirms this commit changes only `debug.log` (11 additions, 11 deletions).
- User-run command remains `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackground(Alpha|Image)|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges)$' -count=1 -parallel=1 -timeout=180s .`. `go build` and `go vet` exit 0; focused test exits 1. Both Alpha and Image fail only in `filterRes-raster` and `anisotropic-fractional-filterRes`; device-raster cases and the edge-matching control have no failure records. Pixel values are unchanged: Alpha 8×8=(0x75,0x45,0,0xba), 13×11=(0x7f,0x40,0,0xbf), expected (0x80,0x40,0,0xc0); Image 8×8=(0,0x15,0x05,0xff), 13×11=(0,0,0x0f,0xff), expected opaque black.
- Source inspection of `resampleBackgroundFilterSurfaceToRaster` in `filter.go` confirms the intended algorithm already checks the filterRes sample center with `backgroundPointInRegion`, excludes device reconstruction taps outside the enable-background region, and normalizes the remaining accepted weights. The 8×8 sample (raster 2,2; device center=(3.25,3.5); local=(1.75,1.75)) has both positive-weight taps (2,3) and (3,3) outside the region, so `weightSum=0` and the destination remains transparent. This is not a missing weight-normalization bug: normalization exists, but cannot help when no tap is accepted.
- Same-sample SourceGraphic taps are both fully opaque. Therefore the next investigation should target how a continuous affine enable-background region is represented when resampling from a pixel-center-clipped device snapshot into a differently oriented filterRes grid. Candidate models to test include geometric region coverage / evaluating the backdrop at the filterRes sample location; do not select an implementation until a minimal fixture distinguishes correct SVG semantics. Do not remove center gating or region clipping globally.
- Output reconstruction is a separate path. For the 8×8 Alpha output sample all four taps are in the Background region; one tap is already transparent because its primitive-raster input was empty. For 13×11, two output taps are outside the Background region and are excluded. This is not evidence that the primitiveRegion mask itself is the culprit; the scoped-background tap predicate is distinct from primitive-region inclusion.
- `filter.go` comments and implementation show final output sampling uses a separate Background-scope-aware reconstruction branch. Keep Background input reconstruction, SourceGraphic geometric coverage, and output reconstruction independently tested.
- No production/test changes were made and no Go tests were executed by the editing environment. DEV-1075 remains OPEN/P0. Build/vet PASS and focused FAIL are solely from the user's log; broad suite, race, fuzz, coverage, benchmark and independent-renderer checks remain unverified.


### DEV-1075 — 2026-12-30 latest BackgroundAlpha-only trace

- Latest root `debug.log` at main HEAD `cb11d6944c729e31948556c42cae7116b9ede2cf` (commit message `debug test`) records successful `git checkout .` (0 paths changed), `git pull` (already up to date), `go build` (exit 0), and `go vet` (exit 0). The Go test command is `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -timeout=180s .`, exit 1. This run covers BackgroundAlpha only; it does not rerun the paired BackgroundImage case or the full suite.
- The `device-raster` subtest passes. `filterRes-raster` and `anisotropic-fractional-filterRes` fail at `background_test.go:262`: actual RGBA(117,69,0,186) versus expected RGBA(128,64,0,192), and actual RGBA(127,64,0,191) versus expected RGBA(128,64,0,192), respectively.
- The bounded trace again isolates a zero-tap Background input at the 8×8 filterRes sample (raster 2,2): its sample center maps to device=(3.25,3.5), local scope=(1.75,1.75), inside the 2×2 affine enable-background region; both positive-weight device reconstruction taps (2,3) and (3,3) fail the pixel-center region predicate. Consequently `weightSum=0` and the filterRes Background sample remains transparent. At the corresponding 13×11 sample, three taps are accepted and the Background result is RGBA(0,128,0,128). SourceGraphic taps at the 8×8 raster (2,2) sample are fully opaque, so this particular missing Background value is not caused by SourceGraphic coverage.
- Source inspection confirms `resampleBackgroundFilterSurfaceToRaster` already gates on the continuous sample center, filters device taps by `backgroundPixelInRegion`, and normalizes accepted weights. The failure is not absence of normalization: the 8×8 sample has no accepted tap to normalize. The final output restoration is a separate sampler and must remain independently tested. Do not globally remove region clipping, alter half-open boundaries, change expected pixels, or modify blend equations without an independent semantic invariant.
- No production or test source was changed in this iteration. No local Go command was executed by the editing environment; all PASS/FAIL claims above are transcribed from the user's root log. The log does not include `go version`, the preflight branch/worktree status, or a full-suite/Race/coverage/Fuzz/Benchmark result. DEV-1075 remains OPEN/P0; no SVG conformance status or coverage percentage is upgraded.
- Next investigation: add a minimal sampler-level invariant for a filterRes sample center inside an affine Background region when every positive-weight device tap center is outside the pixel-center mask. Establish the expected value from the continuous clipped-region semantics (and a constant backdrop) before changing the sampler; keep SourceGraphic coverage and final output reconstruction as separate controls.

**Next focused reproduction:**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$/(filterRes-raster|anisotropic-fractional-filterRes)$' -count=1 -parallel=1 -timeout=180s .
```


### DEV-1075 — 2026-12-30 detailed BackgroundAlpha trace (log commit ee6a94c)

- Root `debug.log` blob `752079527b513f65c4f27bac2ecae79f89c5a679`, 14,959 bytes; user-run `go build` PASS, `go vet` PASS, full focused BackgroundAlpha test FAIL. Device-raster passes; filterRes-raster and anisotropic-fractional-filterRes fail with actual RGBA(0x75,0x45,0,0xba) and RGBA(0x7f,0x40,0,0xbf), expected RGBA(0x80,0x40,0,0xc0).
- 8×8 input sampler: Background filterRes sample (2,2) has center device=(3.25,3.5), local=(1.75,1.75), inside scope; both positive taps (2,3)/(3,3) lie outside the pixel-center scope mask (weights 0.25/0.75), leaving the Background sample transparent. SourceGraphic's corresponding two taps are fully opaque.
- 8×8 output sampler: all four reconstruction taps for device pixel (4,1) are inside the Background region. One tap is transparent because its filterRes input was already transparent. This rules out output tap rejection as the source of the 8×8 attenuation.
- 13×11 input sampler at raster (2,2) accepts three taps and returns RGBA(0,128,0,128), weightSum=0.894310. Its final output reconstruction separately rejects taps (2,1)/(3,1), accepts (2,2)/(3,2), and has weightSum=0.791667. SourceGraphic at the same filterRes sample includes a partially covered tap with alpha 0x8f. Treat these as separate input, output-boundary and geometric-coverage effects.
- No source/test changes and no Go execution by the editing environment. Broad suite/race/fuzz/coverage/benchmark/independent-renderer results are not present. Do not alter region masks, normalization, compositing or expected pixels without a standards-backed invariant.


### DEV-1075 — latest root log is build/vet-only (2026-12-30)

- Latest root `debug.log` blob `56f8cf31f765cbe4effb745f9967869eb6d50ea0` (531 bytes), main HEAD `16aed653b5cf1850000f0beacd807b65b8ee7069`. The commit changes only `debug.log`.
- Recorded: checkout clean (0 paths), pull of documentation-only commits `ee6a94c33..2f7d2041c`, `go build` exit 0, and `go vet` exit 0. **No `go test` command or test result appears in this log.**
- The previous detailed focused BackgroundAlpha test failure remains the latest available test evidence; this run neither repeats nor clears it. No source/test code changed and no Go command was executed by the editing environment. Broad suite/race/fuzz/coverage/benchmark status remains unverified.

## 2026-12-30 — package test log review: reference-depth timeout

- Latest root `debug.log` blob `68ce0c6ef4808055c8df354b0c30af24143fdc73` (581,807 bytes); test-source HEAD before log-only commit: `c5933457a18aeea9f8057ba5533743539664945c`.
- Recorded command `go test -timeout=60s`: FAIL, timeout after 60.071s while `TestUseReferenceDepthRejectsOneOverLimit` ran. Stack frames show recursive `subtreeHasBackgroundFilter` and repeated CSS cascade collection through `collectCSSRules`. The test fixture is a chain of `<g>` wrappers, each containing the next `<use>`; the direct use-to-use fast path does not recognize this shape.
- The log has 715 top-level failure entries and 502 nested failure entries. They span Background/filterRes, feImage, ClipPath, CSS, embedded SVG/Use, Mask and Pattern; these entries must be grouped by common failure signatures, not counted as independent root causes. DEV-1075's two filterRes cases remain among the failures.
- `go build` PASS and `go vet` PASS; test command exits 1. This was not `go test ./...` and provides no race, coverage, fuzz, benchmark or conformance result.
- New tracking item DEV-1076 OPEN/P1 for deep wrapped-`<use>` traversal cost. No production code or assertions changed; keep DEV-1075 OPEN/P0.

## 2026-12-30 — follow-up: wrapped Symbol/nested-SVG reference-depth test

- Latest root `debug.log` blob: `28a55c97103476f9c970397c0079aa9c8a8ac9de` (1,146,414 bytes), on test-source HEAD `e44d72cf9a3e44423e623023d5bf6fbf54c13fc1`; subsequent commit `c1418e98a4a9edfc8cf3d25123e044a33dcc1970` changes only `debug.log`.
- `go build` and `go vet` exit 0. The package test command `go test -timeout=60s` fails/times out while running `TestUseReferenceDepthLimitWithSymbolAndNestedViewport`. The captured stack is in `subtreeHasBackgroundFilter` → `nodeProperty("filter")` → `styleProperty` → `cssCascadeCandidates` → `collectCSSRules`.
- The timed-out fixture has a chain of `<symbol>` definitions, each containing a nested `<svg>` viewport and a `<use>` to the next symbol. This differs from the previous direct `<g>`-wrapped chain, and proves the suspected preflight/cascade cost is not limited to one fixture shape.
- Importantly, the prior focused command `go test -run '^(TestUseReferenceDepthAcceptsExactLimit|TestUseReferenceDepthRejectsOneOverLimit)$' -count=1 -parallel=1 -timeout=180s -v .` now passes both cases (0.89s and 0.92s; package 1.862s). This verifies that exact-limit and one-over-limit cases for the plain wrapped chain work in isolation; it does not validate the Symbol/nested-viewport case.
- The latest log contains 1,430 top-level `--- FAIL: Test...` entries and 1,004 nested failure lines in the root package output. These are output-record counts, not independent defect counts. The root package reports FAIL after 110.727s; `cmd/pngdiff` is cached PASS and `cmd/svg2image` has no test files. Do not interpret the broad count as 2,434 distinct bugs.
- Diagnosis refinement: DEV-1076 is still OPEN/P1, but its scope now explicitly includes expensive Background-filter preflight through both group-wrapped and Symbol → nested SVG → use reference chains. The call stack supports repeated whole-tree CSS rule collection as a likely cost multiplier; it does not yet prove the only bottleneck. Need the Symbol/nested-viewport test run in isolation before selecting an implementation.
- Next focused command: `go test -run '^TestUseReferenceDepthLimitWithSymbolAndNestedViewport$' -count=1 -parallel=1 -timeout=180s -v .`. If it passes quickly, investigate suite interaction/accumulated workload; if it is slow or times out, profile/trace `subtreeHasBackgroundFilter` and CSS rule collection. Preserve the reference-depth limit and all test assertions.
- No production code or test assertions changed in this checkpoint. DEV-1075 remains OPEN/P0; no conformance/coverage claim is upgraded.

## 2026-12-30 — isolated reference-depth rerun: all focused cases pass

- Latest root `debug.log` blob: `e47de343ffa8c64732dfbfb0b645ef5d7b7bacab` (1,462 bytes), recorded on test-source HEAD `d992a94d7c6867f6a371aff6c66e5e3377567563`; commit `54f5ae2f4cb38e2e56423474748a8e571a155734` changes only `debug.log`.
- `go build` PASS; `go vet` PASS.
- `go test -run '^(TestUseReferenceDepthAcceptsExactLimit|TestUseReferenceDepthRejectsOneOverLimit)$' -count=1 -parallel=1 -timeout=180s -v .`: both PASS (0.89s each; package 1.840s).
- `go test -run '^TestUseReferenceDepthLimitWithSymbolAndNestedViewport$' -count=1 -parallel=1 -timeout=180s -v .`: PASS (2.71s; package 2.767s). The Symbol → nested SVG viewport → use fixture that appeared at the timeout point in the prior broad run completes successfully in isolation.
- Interpretation: there is no reproducible standalone failure or 180-second timeout in these three focused cases. The earlier broad-run timeout/stack is still historical evidence of a possible suite-level interaction, cumulative workload, or environment-sensitive slowdown; it does not establish that this individual test is inherently slow or that repeated CSS rule collection is the sole root cause. DEV-1076 should remain OPEN/P1 as an investigation item, with diagnosis narrowed to reproducing the timeout in a broader run and measuring cumulative cost before changing traversal/CSS code.
- This log does not contain `go test ./...` or a complete root-package test run, so it does not establish broad test-suite health. No race, coverage, fuzz, benchmark, or conformance result is present. No source or test assertions changed in this checkpoint.
- DEV-1075 BackgroundAlpha/BackgroundImage filterRes mismatch remains OPEN/P0 and is not addressed by these focused <use> tests.
- Next: run a bounded broader package test (e.g. `go test -timeout=180s -count=1 -parallel=1 .`) and capture the complete log; if it again times out, retain the full goroutine dump and profile/trace the broad run rather than inferring a standalone test defect. Keep all assertions and reference-depth limits unchanged.

## 2026-12-30 — serial broad package test after isolated use-reference passes

- Latest root `debug.log` blob: `6414da0c1c37c2377e257f51499b02ccc0d2981f` (565,608 bytes), recorded on source/documentation HEAD `4ae76703d9d4eb94e5342bb4c579603745159c89`; commit `99080c1c2cf1587d4335885bf84be211ee4fbb5b` changes only `debug.log`.
- `go build`: PASS; `go vet`: PASS.
- Command `go test -timeout=180s -count=1 -parallel=1 .`: FAIL, root package exits 1 after 110.099s. It does not hit the 180s timeout; no timeout/panic/fatal-timeout marker appears in the captured output.
- Output contains 715 top-level `--- FAIL: Test...` records and 564 nested failure records. These are output records, not a count of independent root causes. The first major cluster is Background/filterRes and nested feImage/background snapshot lifecycle; further failures include nested SVG viewport/background restoration, Pattern tile/context/cache/marker interactions, and later path/CSS/other test groups. Group by common failure signature before assigning causes.
- DEV-1075 remains directly reproduced: BackgroundAlpha filterRes 8×8 returns RGBA (0x75,0x45,0,0xba), expected (0x80,0x40,0,0xc0); anisotropic 13×11 returns (0x7f,0x40,0,0xbf), expected (0x80,0x40,0,0xc0). BackgroundImage filterRes 8×8 returns (0,0x15,0x05,0xff), expected opaque black; anisotropic 13×11 returns (0,0,0x0f,0xff), expected opaque black. Existing detailed trace continues to show Background tap rejection/normalization differs from SourceGraphic reconstruction; this run does not justify changing region boundaries, expected pixels, or blend math.
- DEV-1076 interpretation: the prior wrapped-use and Symbol/nested-viewport reference-depth tests pass individually (latest focused timings 0.89s/0.89s and 2.71s). This serial broad run does not report a reference-depth timeout; it therefore supplies no new evidence that those tests are intrinsically slow. Keep DEV-1076 OPEN/P1 as a watch item, not a confirmed production defect; do not optimize CSS traversal without a reproduced profile.
- This command is root package only, not `go test ./...`; it provides no race, coverage, fuzz, benchmark, or SVG conformance result. `cmd/pngdiff`/`cmd/svg2image` are not independently validated by this command.
- No production source or test assertions changed in this checkpoint. DEV-1075 remains OPEN/P0; broad background/feImage/pattern failures require signature-level triage, not bulk assertion edits.
- Next action: isolate the first failing clusters in small batches, starting with the two DEV-1075 filterRes subtests and the nested feImage dual-background snapshot/retry tests. Preserve the current trace hooks and capture each focused command's full output; separate sampling math from background generation/cache ownership and resource-unwind failures.

## 2026-12-30 — repeated broad failure and Background boundary-path audit

- Latest root `debug.log` blob: `2ce5815e014c8bb19329654e35d8ba1195332ba8` (565,614 bytes), committed by `c41967ebff76782d5273cabad13a4e21e760871d` on top of `353d76abccbf5c6f7b01c00527d39e0e5a36965a`; the test-log commit changes no source.
- Log again runs `go build` (exit 0), `go vet` (exit 0), and `go test -timeout=180s -count=1 -parallel=1 .` (exit 1). The failure signatures and first Background/filterRes, nested feImage, and Pattern lifecycle clusters match the preceding broad run. This is a repeated failure, not evidence of a new independent regression; no source fix or focused rerun is recorded in this log.
- Source audit found an important qualification to the earlier “boundary-tap experiment reverted” note: `ce30cbce` restores strict `backgroundPixelInRegion` filtering in `synchronizeBackgroundSurface`, and the current snapshot copy/publication and nested-scope seed paths also enforce the half-open pixel-center predicate. However, `compositeSurfaceOverBackground` in `engine.go` still composites every pixel inside `regionDeviceBounds` without calling `backgroundPixelInRegion`. This behavior was introduced by `fc905e5c`; the subsequent `ce30cbce` patch did not revert that hunk. The current source therefore retains a partial boundary-pixel preservation path even though the previous log described the experiment as fully reverted.
- Do not infer that this remaining path is the cause of the filterRes mismatch: the composed-affine tests demonstrate a separate input resampling asymmetry, and the nested feImage narrow-primitive failure compares sibling outputs outside the primitive subregion. These need separate focused reproduction. Treat the earlier “fully reverted” statement as incomplete and keep the remaining accumulation behavior explicitly under investigation.
- DEV-1075 remains OPEN/P0. The existing trace/test evidence still shows Background and SourceGraphic use different device-to-filterRes tap eligibility, while filter output restoration applies another region-aware reconstruction. No safe semantic change is yet proven. Do not modify expected pixels, remove region guards wholesale, or alter normalization/blend equations.
- Next: run the focused composed-affine Alpha/Image tests plus `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive` independently and capture complete traces. In parallel, add a narrowly scoped regression for `compositeSurfaceOverBackground` that distinguishes pixels whose centers are outside the half-open region but whose device cells intersect its mapped envelope; specify the expected private-backdrop behavior independently from visible destination pixels before changing this helper.
- No production code or test assertions changed in this checkpoint. No local Go build/test was run by the assistant; all build/vet/test claims above come from the user's checked-in log.


## 2026-12-30 — DEV-1075 / nested feImage 双背景快照：最新宽测复核

- **用户日志：** 根目录 `debug.log`（565,602 bytes；blob `36fd180f81bceb0447516c01765d1236540ce4d1`），测试日志提交 `e2e04cfcdb4d7dba14ae177599c0219786ea2913`，父提交/被测源码基线 `d9e685bf109ac385c0d7a9bfcf690793361768f8`。本轮只有一条测试命令：`go test -timeout=180s -count=1 -parallel=1 .`；`go build`、`go vet` exit 0，根包测试 exit 1，耗时 108.690s，无 timeout。
- **失败统计口径：** 日志有 715 条 `--- FAIL:` 记录；其中包括顶层测试及子测试记录，不将其直接解释为 715 个独立根因。主要聚类仍涉及 Background/filterRes、nested feImage 双背景输入与快照、Pattern 背景上下文/cache、嵌套 viewport/clip，以及后续 CSS/Filter 等测试。
- **DEV-1075 仍复现：** `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` 的 filterRes 采样为 RGBA(0x75,0x45,0,0xba)，期望 (0x80,0x40,0,0xc0)；anisotropic fractional filterRes 为 (0x7f,0x40,0,0xbf)，期望 (0x80,0x40,0,0xc0)。对应 BackgroundImage 测试 filterRes 得到 (0,0x15,0x05,0xff)，期望不透明黑；anisotropic 得到 (0,0,0x0f,0xff)。仍不能据此单独断定边界 tap 保留 helper 是根因。
- **新增独立复现线索：** `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive` 在 primitive x=1,width=1 之外的六个像素失败：左侧实际为 RGBA(0x40,0,0,0x40)，期望控制结果 (0x30,0x40,0,0x70)；右侧实际 (0xbf,0,0,0xbf)，期望 (0x30,0xbe,0,0xef)。同一日志还报告 nested feImage mask/filter 影响缺失、窄 BackgroundAlpha 未产生预期变化、重复 feImage caller backdrop 被污染等相关失败。该组应独立于 filterRes 采样误差调查。
- **代码审计：** `renderFeImageFragment` 通过 `pushBackgroundSnapshot(..., true)` 建立私有快照；`pushBackgroundSnapshot` 复制 owner surface 时按 `backgroundPixelInRegion` 限制像素；snapshot 标记 `discardPublication`，阻止写回 caller；snapshot 恢复时失效其 Pattern frame cache。另一方面，`compositeSurfaceOverBackground` 仍按 `regionDeviceBounds` 合成边界跨越设备像素而不检查像素中心 mask，而 seed/snapshot/publication/synchronize 路径存在各自的 region 约束。当前证据不足以认定这处差异导致 nested feImage 六像素失败，不能贸然改动。
- **测试验证边界：** 本轮没有单独运行上一轮建议的三个定向用例；宽测日志不能替代单项复现。未修改生产代码或测试断言，未在当前远程工作环境执行 Go 测试。
- **状态与下一步：** DEV-1075 保持 OPEN/P0；nested feImage 双输入快照隔离另列 OPEN/P0 诊断项。先分别运行 `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive`、`TestNestedFeImageNarrowBackgroundAlphaRegionDoesNotClipOuterSnapshot`、`TestRepeatedNestedFeImageDualBackdropReadsRemainIsolated`，并单独运行 `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` 与 `TestComposedAffineNestedSVGRegionScopesBackgroundImage`。对 nested feImage trace 以 snapshot-enter/ensure-allocated/snapshot-push、BackgroundImage/Alpha lookup、snapshot-publication-discarded、snapshot-restored 为序，定位首次偏离点；先判定 narrow primitive 是否影响 feImage 输出范围，再判定 caller snapshot 是否被修改。不得放宽断言、增加预算或把 trace 中地址/计数单独当作根因。


## 2026-12-30 — nested feImage 定向用例宽测复核

- **日志基线：** 根目录 `debug.log`，blob `168e698fd5e3f2be725c2e7e030691ea42ab131f`（565,610 bytes），日志提交 `e4063889c191d4726d9082a37bc63d8b707abb4a`，父提交/被测源码基线 `77ae1ee6f30c40213a3971553e9934c29ad0f409`。本轮执行 `go build`（exit 0）、`go vet`（exit 0）、`go test -timeout=180s -count=1 -parallel=1 .`（exit 1，108.590s）。不是超时；日志有 715 条 FAIL 记录，包含顶层和子测试记录，不代表 715 个独立根因。
- **上一轮指定的三项确实进入宽测，但不是独立运行：** `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive`、`TestNestedFeImageNarrowBackgroundAlphaRegionDoesNotClipOuterSnapshot`、`TestRepeatedNestedFeImageDualBackdropReadsRemainIsolated` 全部失败。CombinedSnapshot 在 primitive 区域外像素丢失绿色背景分量（左侧实际 RGBA(0x40,0,0,0x40)，控制值(0x30,0x40,0,0x70)；右侧实际(0xbf,0,0,0xbf)，控制值(0x30,0xbe,0,0xef)）。NarrowBackgroundAlpha 在区域内 (1,0)/(1,1) 与未过滤 control 完全相同，说明预期的 BackgroundAlpha 效果没有进入输出。RepeatedDualBackdrop caller 原本半透明红色像素变为 RGBA(0x8b,0x1e,0x1a,0x8f)。
- **新增相邻失败：** `TestNestedFeImageDualBackdropCacheRefreshesAfterLateFailure` 未返回预期 `ErrTemporaryPixelLimit`（实际 nil）；`TestNestedFeImageInsideMaskFilterKeepsCallerBackgroundPairPinned` 与 `TestNestedFeImageMaskFilterPreservesCallerBackgroundPair` 中嵌套 target/Mask content Filter 没有影响 feImage 结果。另有 `TestRepeatedNestedFeImageStaticPatternRemainsIsolated` caller backdrop 变为 RGBA(0x6e,0x1e,0x5d,0xaf)，而非预期半透明红色。
- **trace 审计边界：** 日志包含 14 次 `feimage-enter`、14 次 `snapshot-push`、14 次 `snapshot-restored`、14 次 `feimage-snapshot-exit`；未出现 `snapshot-publication-discarded` 或 `snapshot-restore-pending`。可见的三层嵌套 trace（测试 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`）显示 inner filter 的 BackgroundImage surface 是透明的 1×1 输入，但该测试是另一项 scope-failure 场景，不能把它直接当作上述三个定向用例的根因。trace 还显示快照栈在该案例正常 push/restore，不能据此证明所有 feImage 路径都正确。
- **DEV-1075：** composed affine BackgroundAlpha 的 filterRes 输出仍为 RGBA(0x75,0x45,0,0xba)，期望 (0x80,0x40,0,0xc0)；anisotropic 为 (0x7f,0x40,0,0xbf)，期望 (0x80,0x40,0,0xc0)。BackgroundImage filterRes 输出 (0,0x15,0x05,0xff)，anisotropic 输出 (0,0,0x0f,0xff)，均期望 opaque black。维持 OPEN/P0。
- **本轮结论：** nested feImage 至少呈现两种不同症状：快照/输出隔离被破坏，以及窄 primitive 的 BackgroundAlpha 效果缺失；还存在预算错误未触发和 Mask 内嵌套 Filter 未生效。现有 trace 未直接覆盖这些失败用例的对应路径，不能据 trace 事件数判定恢复正确，也不能将它们归并成单一根因。未改生产代码或测试断言；本环境未运行 Go 测试。
- **下一步：** 将失败逐项单独运行并在各自测试前后加有针对性的 trace（尤其输出 snapshot surface 的 bounds/像素摘要、owner/snapshot frame 代际、Filter dependency/primitive input 的实际选择、feImage fragment 输出与 caller dst 提交前后像素）。先对比同一用例的 control 与 failing render。优先顺序：CombinedBackgroundInputs、NarrowBackgroundAlpha、RepeatedDualBackdrop；再查 Mask 两例与 late allocation failure。DEV-1075 独立处理，不能用修复 feImage snapshot 来推断 filterRes 采样问题已解决。


## 2026-12-30 — DEV-1075 source-path audit after latest wide run

- **Repository checkpoint:** branch `main`; documentation HEAD at inspection: `f585891d3b370e9f41f8acbc6956910faa2d8871`; latest tested source baseline recorded by `debug.log`: `77ae1ee6f30c40213a3971553e9934c29ad0f409`. The latest root `debug.log` is blob `168e698fd5e3f2be725c2e7e030691ea42ab131f` (565,608 bytes); `go build` and `go vet` exit 0, while `go test -timeout=180s -count=1 -parallel=1 .` exits 1 after 108.590s.
- **Source audit:** `filter.go:resampleBackgroundFilterSurfaceToRaster` first rejects filterRes sample centers outside the explicit Background region, then excludes every bilinear tap whose device-pixel center is outside that region and divides by the sum of only the retained tap weights. `resampleFilterSurfaceToDeviceWithinFloatRegion` has a second Background-aware reconstruction path: for destination centers inside the Background region it likewise drops raster taps outside the region and renormalizes the remaining weights. These are two distinct sampling stages; a correction to either one must not be assumed to fix the other.
- **Evidence boundary:** the latest trace shows Background input interpolation weight sums below 1 (including 0.75) before normalization, while the composed-affine filterRes tests still report BackgroundAlpha and BackgroundImage pixel mismatches. The source comments explicitly describe the current renormalization as intentional. This is a strong diagnostic lead, not yet proof that renormalization is the sole defect: the trace also includes a separate output-reconstruction stage, and the existing tests need isolated execution before changing either algorithm.
- **Normative context:** SVG Compositing §4.2 defines the optional `enable-background: new x y width height` subregion as a clipping rectangle on the group image canvas; SVG Filters 1.2 §5 describes BackgroundImage/BackgroundAlpha as snapshots of the canvas. The current project is validating this legacy SVG 1.1 behavior; do not treat the SVG 2 removal/deprecation of `enable-background` as a reason to skip the compatibility requirement.
- **Decision:** no production code, test assertion, or expected pixel was changed in this audit. Keep DEV-1075 OPEN/P0. First run the two composed-affine tests alone with their in-test bounded trace; compare device-raster, 8×8 filterRes, and 13×11 anisotropic cases. Then use a minimal independently derived clipped-canvas fixture to distinguish input interpolation from output reconstruction before implementing a fix.
- **Next command:** `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -v -timeout=180s .`. This is pending user-local Go 1.26 Bash execution; no Go command was run in the remote GitHub editing environment.


## 2026-12-30 — DEV-1075 focused filterRes reproduction

- **Latest user log:** root `debug.log`, blob `56bfdcfc07cbdb7c61afc8ddc78f0042e5b1ead0` (597,859 bytes; 4,940 lines), committed by `c766a0c5ab3df372508bbf0b1b0a186862fc49f6` on `main`. The log first pulls the preceding documentation updates through `28d2dcf44e2e8ff212255e6f1f8f370ca186a592`. `go build` and `go vet` both exit 0.
- **Broad run:** `go test -timeout=180s -count=1 -parallel=1 .` exits 1 after 107.862s. The log contains 717 `--- FAIL:` records (top-level and nested test records; not 717 independent defects). This is root-package evidence only.
- **Focused run now executed by the user:** `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -v -timeout=180s .` exits 1 after 2.248s. Both `device-raster` subtests PASS; both `filterRes-raster` and `anisotropic-fractional-filterRes` subtests FAIL for each test. This isolates the regression to the explicit intermediate-raster paths; it is not a timeout or broad-suite-only interaction.
- **Exact pixel evidence:** BackgroundAlpha produces (0x75,0x45,0,0xba) instead of (0x80,0x40,0,0xc0) at 8×8 filterRes, and (0x7f,0x40,0,0xbf) instead of the same expected value at 13×11. BackgroundImage produces (0,0x15,0x05,0xff) and (0,0,0x0f,0xff), respectively, instead of opaque black.
- **Trace narrows, but does not yet prove, the cause:** in the 8×8 BackgroundImage input conversion, the retained in-region bilinear tap weights are 0.75, 0.375, and 0.75 for the first three sampled raster pixels; out-of-region taps are discarded and the remaining weights normalized. During output reconstruction at device pixel (4,1), the retained in-region taps have total weight 1.0 and produce (0,0x15,0x05,0xff). In the anisotropic case, the corresponding output reconstruction retains weight 0.791667 and produces (0,0,0x0f,0xff). The trace therefore confirms that both input resampling and output reconstruction participate in the final value; changing only one stage without an independently derived reference would be premature.
- **Decision:** DEV-1075 remains OPEN/P0. Do not change expected pixels, remove region checks, or alter weight normalization based on this trace alone. Next derive the clipped-canvas reference values independently, then test input-resampling and output-reconstruction stages separately with a minimal synthetic surface whose pixel coverage is known. Also keep the separate nested feImage snapshot/isolation failures open; this focused run does not test or resolve them.
- **Execution boundary:** these build/vet/test results are from the user's checked-in log. No Go command was executed in the remote editing environment; no source or test assertion was changed in this checkpoint.


## 2026-12-30 — DEV-1075 second trace: SourceGraphic is also lossy

- **Latest user log:** root `debug.log`, blob `906ab9636760a55fd369b4ad7709a1699ec111c1` (597,691 bytes; 4,937 lines), committed as `908862686a1df07048c3db18ad0deb529e681a5a`. The run starts with `git checkout .` (reported `Updated 0 paths from the index`) and pulls the prior docs commit `76bc30c9c1a535f75ff022d3f6585df0b8e5adca`. Build and vet exit 0; the serial root package test exits 1 after 107.862s with 717 `--- FAIL:` records. The same focused two-test command exits 1 after 2.062s; device-raster passes and both filterRes variants fail.
- **New diagnostic finding:** the log now traces `resampleFilterSurfaceToRaster` (SourceGraphic), not just Background input and output. In the 8×8 BackgroundImage case, the SourceGraphic input sample at raster (1,2) bilinearly combines device taps (2,1) RGBA (0,0xff,0,0x8f) at weight 0.125 with fully opaque green taps; the resulting source alpha is 0xf1. The following multiply blend uses an opaque blue backdrop, so the remaining source transparency leaks blue into the result: raster (1,2) becomes (0,0,0x0e,0xff). At raster (2,2), source alpha 0xf3 similarly leaves blue 0x0c. The final device reconstruction combines these samples and produces blue 0x15. This quantitatively accounts for the observed blue contamination without attributing it solely to BackgroundImage interpolation.
- **BackgroundAlpha trace:** the 8×8 SourceGraphic resampling similarly consumes a partially covered red source tap (0x8f alpha) and produces a lower-alpha intermediate; the output stage then combines intermediate samples and returns (0x75,0x45,0,0xba) rather than (0x80,0x40,0,0xc0). The 13×11 trace shows the same pattern, with output reconstruction alpha 0x7f rather than 0x80.
- **Updated diagnosis:** there are at least three relevant resampling stages: (1) SourceGraphic device-to-filterRes conversion via `resampleFilterSurfaceToRaster`; (2) BackgroundAlpha/BackgroundImage device-to-filterRes conversion via `resampleBackgroundFilterSurfaceToRaster`; and (3) final filterRes-to-device reconstruction via `resampleFilterSurfaceToDeviceWithinFloatRegion`. The latest trace demonstrates a concrete SourceGraphic partial-coverage contribution, in addition to Background region filtering and output reconstruction. It does not yet prove which sampling convention is normative or which stage should change; a source pixel with alpha 0x8f may represent legitimate vector edge coverage. Avoid treating the expected opaque result as an independent oracle until the fixture's continuous geometry and filterRes rasterization semantics are derived.
- **Next diagnostic:** isolate SourceGraphic alone with the exact same transformed geometry and filterRes values, using a direct high-resolution/analytical coverage reference. Then compare (a) direct rendering at filterRes resolution, (b) current device-raster-then-bilinear materialization, and (c) Background-only sampling. Add stage-specific assertions only after the expected coverage is derived. Do not patch either resampler or weaken the current exact-pixel assertions on this evidence alone.
- **Safety note for the local test harness:** the log's initial `git checkout .` reported zero updated paths, so it did not discard tracked changes in this run. Avoid using this reset command in future test scripts because it can erase tracked uncommitted work.
- **Execution boundary:** all build/vet/test outcomes above are read from the user's log. No Go command was executed in the remote editing environment; no production/test code changed in this checkpoint.


## 2026-12-30 — Latest checkpoint contains build/vet only

- **Latest user log:** root `debug.log`, blob `e72e6e4486bd5ed31ab259200fb827ae71d07419` (533 bytes; 25 lines), committed in `839eef00e2f0632372eae3dbcd523f784be56540` on `main`.
- The log pulls documentation through `6a8aa1e44d8dd2a5be84dd02078aad5a38a95a03`. It runs `go build` (exit 0) and `go vet` (exit 0). It contains no `go test` invocation, test output, PASS/FAIL test summary, race, fuzz, or benchmark run.
- Therefore this checkpoint does **not** verify DEV-1075 or change the prior focused-test status. The latest test evidence remains the preceding log: the composed-affine pair passes device-raster subtests but fails filterRes 8×8 and 13×11 variants; broad root tests failed.
- The initial `git checkout .` reports `Updated 0 paths from the index`, so no tracked files were reset in this run. Still remove this destructive command from future harness scripts to protect any tracked uncommitted work.
- **Status:** DEV-1075 remains OPEN/P0. No source or test changes are recorded in this checkpoint. Build/vet PASS only; tests NOT RUN / NOT PRESENT IN LOG. No local Go execution was performed in the remote editing environment.


## 2026-12-30 — New root test log: focused DEV-1075 failures persist; depth-limit case stalls

- Latest root `debug.log` blob: `b86bbd7383b79be2b1b64fa1f5261d2e66e04006` (581,794 bytes; 4,932 lines), committed as `3fab2d4eb68d570ac1650d175611a1a17e5d4945` on `main`.
- The log runs `go test -timeout=60s`; it exits 1 after 60.074s. It records 715 `--- FAIL:` lines (parent and nested subtests are mixed; do not interpret this as 715 independent defects). It then runs `go build` and `go vet`, both exit 0.
- DEV-1075 remains reproducible: `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` fails the 8×8 filterRes and anisotropic fractional filterRes subtests with actual premultiplied RGBA `(0x75,0x45,0,0xba)` and `(0x7f,0x40,0,0xbf)` versus `(0x80,0x40,0,0xc0)`. The corresponding device-raster subtests are not listed as failures. `TestComposedAffineNestedSVGRegionScopesBackgroundImage` fails filterRes variants with blue contamination `(0,0x15,0x05,0xff)` and `(0,0,0x0f,0xff)` versus opaque black.
- New critical observation: the run reaches `TestUseReferenceDepthLimitWithSymbolAndNestedViewport` (`use_test.go:699`) and the stack repeatedly cycles through `renderNode` / `renderNodeContent` / `renderNodeWithBackgroundCapture`, with nested calls entering `renderWithSVGReferenceStack` at `engine.go:16217`. The test's generated chain contains `maxSVGReferenceDepth-1` alternating Symbol and nested SVG levels. The run terminates at the 60s test timeout (`exit status 2`, followed by package FAIL), so this is a separate P0/P1 investigation: the exact-depth valid chain is not completing within the configured timeout. Do not call this a proven stack overflow without the omitted timeout header/complete panic text; the trace supports deep recursive rendering/stall.
- The trace also contains many failures in nested feImage/background snapshots, Pattern cache publication/retry, clipPath and filter behavior. Because the run terminates at the test timeout and has a large failure list, triage these as separate clusters rather than inferring one root cause.
- **No production or test source changed in this checkpoint.** The log's `go build` and `go vet` pass; package tests fail/time out. Results are from the user's log; no Go execution occurred in the remote GitHub editing session.
- Next: isolate `TestUseReferenceDepthLimitWithSymbolAndNestedViewport` with a longer timeout and minimal instrumentation of `activeSVGReferenceDepth`, `budget.activeReferenceScopes`, and use-stack depth at entry/exit; verify whether the exact depth is off-by-one or nested SVG/background-capture recursion multiplies work. In parallel, retain DEV-1075's filterRes-only focused regression and do not change its expected pixels without an independent raster reference.
- The log again starts with `git checkout .` reporting `Updated 0 paths from the index`; remove this destructive reset from the local harness.


## 2026-12-30 — Reassessment: timeout stack is not an isolated depth-test failure

- Latest root `debug.log` blob `5d7a30620083791eb519ac0bafa478697a8dc598` (581,694 bytes; 4,932 lines), commit `ebd6b056b8ef88ff7c6458fdafca13bd26e04f3c`. It runs the complete package command `go test -timeout=60s`, not an isolated reference-depth test. The package process reaches its 60-second timeout; the final goroutine stack happens to show `TestUseReferenceDepthLimitForAcyclicChains` at `svg2image_test.go:2725`. There is no `--- FAIL: TestUseReferenceDepthLimitForAcyclicChains` record and no isolated run in this log. Thus it is **not established** that this test alone takes >60 seconds; it was active when the whole test process hit its global timeout. Previous notes describing it as a confirmed test-specific stall are too strong and should be read as unverified.
- The log contains 715 `--- FAIL:` lines, but these are output from the full suite before/at timeout, not 715 independently diagnosed defects. Build and vet after the test process both exit 0.
- A definite separate failure is `TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit` (`filter_test.go:18853`): public Render returns `svg2image: unsupported SVG element: feImage`. Source inspection shows the test builder places `<feImage>` directly as a child of a referenced `<g>` (around lines 18800–18850), not as a child of `<filter>`. Since feImage is a filter primitive, this fixture is structurally invalid SVG and the failure does not establish that a valid mixed reference chain is broken. The preflight-only test uses synthetic nodes and likewise does not prove the public-render fixture is valid.
- Correct next verification: run `go test -run '^TestUseReferenceDepthLimitForAcyclicChains$' -count=1 -v -timeout=180s .` separately. For mixed feImage/use depth, rebuild the fixture so every feImage is inside a valid filter attached to a rendered graphics element; preserve the exact active-reference boundary and verify both exact-limit success and limit+1 ErrDocumentTooComplex. Do not weaken the current test assertions until the fixture is corrected.
- DEV-1075 remains open: the same log still records failures in composed-affine BackgroundAlpha/BackgroundImage filterRes variants; device-raster subtests are not listed as failures. Build/vet pass; full suite fails/times out. No production code was changed in this checkpoint.


## 2026-12-30 — Latest 60s suite timeout: nested SVG reference case is active in CSS tree walk

- **Latest log:** root `debug.log`, blob `ab92f0cfe56e2f3a12b2a3ee2ae662b3c5a0b81f` (580,938 bytes; 4,932 lines), committed as `66f3e8f1e08e4e840cc8e1c9e3ba833a0ac8e540`. The only test command in this log is `go test -timeout=60s`; it exits 1 after 60.116s with `panic: test timed out after 1m0s`. It records 715 `--- FAIL:` lines (top-level and nested records, not 715 independent defects). Subsequent `go build` and `go vet` both exit 0. No isolated test command appears in this log.
- **Updated timeout-stack evidence:** the active test at timeout is now explicitly `TestUseReferenceDepthLimitWithSymbolAndNestedViewport` (`use_test.go:699`), not the acyclic-chain test from the prior log. The final stack is in `collectCSSRules` / its recursive `walk` closure (`engine.go:7259,7291,7293`), reached during `Render`; the earlier assumption that the timeout stack was in the renderNode/use-stack recursion does not describe this run. This identifies the immediate stack location, but does not yet prove why CSS-tree traversal is taking so long or whether the test alone exceeds 60s. Run this test alone with `-timeout=180s` and capture a CPU profile or bounded traversal counters before changing recursion limits or CSS semantics.
- **Mixed feImage exact-depth test remains invalid as a public-render fixture:** `TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit` fails at `filter_test.go:18853` because `feImage` is encountered as an unsupported SVG element. Inspection of its builder confirms alternating `<use>` and `<feImage>` nodes are emitted directly under referenced `<g>` elements; `feImage` is a filter primitive and must be inside a `<filter>` attached to a rendered graphics element. The preflight-only synthetic-node test does not validate the public rendering path. Correct the fixture structure while retaining exact-limit success and limit+1 `ErrDocumentTooComplex` checks; do not weaken assertions.
- **DEV-1075 remains unchanged:** both composed-affine BackgroundAlpha and BackgroundImage tests still fail their 8×8 and 13×11 filterRes subtests; device-raster variants are not listed as failures. Exact pixel mismatches and the three interacting resampling stages remain documented above. The broad log also repeats nested feImage/background, Pattern, clipPath, CSS, and Filter failures; cluster them rather than treating the fail-line count as a root-cause count.
- **Execution boundary:** all results are from this user-provided log. No Go command was run in the remote GitHub editing environment. No production code or test assertion was changed in this checkpoint.
- **Next focused commands:**
  ```sh
  go test -run '^TestUseReferenceDepthLimitWithSymbolAndNestedViewport$' -count=1 -v -timeout=180s .
  go test -run '^TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit$' -count=1 -v -timeout=180s .
  go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -v -timeout=180s .
  ```


## 2026-12-30 — CSS cascade lookup reuses parsed stylesheet cache

- **Source finding:** XML parsing already populates `root.cssRulesCache` once and sets `cssRulesCacheReady`. `stylesheetWinningLayer` respected this cache, but `cssCascadeCandidates` unconditionally called `collectCSSRules(root)` for every property lookup. Deep `use` / Symbol / nested SVG rendering performs many CSS property lookups, so this path repeatedly traversed the same immutable document tree. The latest timeout stack in `collectCSSRules.walk` is consistent with this avoidable repeated work; it is a plausible performance cause, not yet a proven explanation for the full 60s timeout.
- **Change:** commit `628ee5a06b3f284b41e8210fb4cc53de66ea55ad` changes `cssCascadeCandidates` to reuse `root.cssRulesCache` when ready and retain `collectCSSRules(root)` as fallback for uncached roots. It does not change selector matching, cascade ordering, style resolution, resource limits, or expected test pixels.
- **Verification status:** source diff was fetched again after commit and the new cache/fallback branch was confirmed. No Go build, vet, unit test, benchmark, or CPU profile was run in the remote GitHub editing environment. The prior user's 60.116s timeout log predates this change and cannot verify it.
- **Required user-local validation:** run the exact-depth test alone with 180s timeout, then the relevant CSS regression group and full build/vet/test. Compare elapsed time before/after if the old timing is available. If it still stalls, capture `-cpuprofile` and inspect remaining full-tree scans; do not raise depth limits or alter CSS semantics as a workaround.


## 2026-12-30 — Latest user debug.log: full-suite failures and mixed reference-depth boundary

- **Log provenance:** repository-root `debug.log`, fetched from `main` (4,091,972 bytes). Its recorded pull advances the user's checkout from `4d775fd24` to `80ad4afd3`; the log then runs against that pulled tree. The log begins with `git checkout .` (reported `Updated 0 paths from the index`); avoid this destructive command in future harnesses even though it changed no tracked files in this run.
- **Build/static checks:** `go build ./...` exits 0; `go vet ./...` exits 0.
- **Full suite:** `go test ./... -count=1 -v -timeout=300s` exits 1. The root package reports FAIL (48.221s); `cmd/pngdiff` is cached/pass and `cmd/svg2image` has no test files. This is a real full-suite failure, not a timeout or pass.
- **Depth-test improvement:** `TestUseReferenceDepthLimitWithSymbolAndNestedViewport` now passes in 0.24s in the full run. This is consistent with the preceding CSS cascade stylesheet-cache reuse change; it provides actual test evidence that this previously active timeout case now completes, although it does not by itself prove the entire performance cause.
- **P0/P1 unresolved — mixed feImage/use exact depth:** `TestMixedFeImageUseReferenceChainRejectsDepthBeyondLimit` and `TestMixedFeImageUseReferenceChainAcceptsExactDepthLimit` pass, but the public Render test `TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit` fails: Render returns `ErrDocumentTooComplex` at the nominal exact depth 256. The fixture has been corrected so each feImage is a real filter primitive inside a filter attached to rendered geometry; this is no longer the earlier invalid-feImage-child fixture issue. Preflight acceptance and public rendering disagree, so trace actual active reference scopes across use/filter/feImage before changing the limit or expected result.
- **P0 unresolved — mixed Mask/ClipPath/use/Marker/Filter depth boundary:** `TestMixedMaskClipUseFilterReferenceDepthBoundary` fails all three subtests. The one-below and exact-limit cases produce premultiplied pixel `(0xdf,0,0,0xdf)` rather than opaque red; the one-over case returns nil rather than `ErrDocumentTooComplex`. This may combine a fixture/output-coverage issue with a genuine depth-accounting gap; isolate pixel semantics from scope counting and instrument entry/exit counts. Do not infer that the configured limit should change.
- **Other root-package failures:** the log also reports SVG Filter FillPaint/StrokePaint regressions (including transparent StrokePaint output and a gradient FillPaint alpha mismatch), plus existing feImage/nested-SVG, mask, Pattern, clip and background/filterRes failures. Treat each as a separate cluster; the fail-line count includes parent/subtest records and is not a count of independent defects.
- **Focused commands recorded after the suite:** `go test -run '^TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit$' -count=1 -v -timeout=180s .` exits 1; the grouped mixed-boundary command exits 1 with the results above. No Race, Fuzz, Benchmark, coverage, or independent renderer run is present in this log.
- **Execution boundary:** these results are read from the user's committed root log. The remote GitHub editing environment did not execute Go commands; do not claim local execution from this session.
- **Next:** first instrument the mixed-reference chain's actual per-kind active scopes at each entry and exit, then correct either the implementation or fixture based on the trace. Keep the exact-limit acceptance and one-over rejection assertions. In parallel, separately isolate the 0xdf output from the mask-chain structural-depth assertion. Preserve the currently passing Symbol/nested-viewport exact-depth test.


## 2026-12-30 — latest root debug.log: broad regression set and mixed-reference boundaries

- **Log source:** root `debug.log` on `main`, blob `b9bb3e9c1446de9999db8366af1b99a4e143fd65` (3,525,000 bytes; 38,941 lines). The user log pulls documentation from `4685e9091` to `f8f4ead34`; the pull changes only `docs/DEVELOPMENT_PLAN.md` and `docs/TESTING.md`. The initial `git checkout .` reports zero paths updated; nevertheless this destructive command must be removed from future harness runs.
- **Build/static checks:** `go build ./...` exits 0 and `go vet ./...` exits 0.
- **Full test:** `go test ./... -count=1 -v -timeout=300s` exits 1; root package fails after 44.413s. The log has 717 `--- FAIL:` records and 715 distinct test names; parent/subtest records are mixed, so neither number is a count of independent root causes. `cmd/pngdiff` passes (0.086s); `cmd/svg2image` has no test files.
- **Focused follow-up:** `go test -run '^(TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit|TestMixedMaskClipUseFilterReferenceDepthBoundary|TestUseReferenceDepthLimitWithSymbolAndNestedViewport)$' -count=1 -timeout=180s .` exits 1 after 0.716s. `TestUseReferenceDepthLimitWithSymbolAndNestedViewport` passes; the public-render feImage exact-depth test and all three mixed Mask/Clip/Use/Filter boundary subtests fail.
- **Reference-depth evidence:** preflight `TestMixedFeImageUseReferenceChainAcceptsExactDepthLimit` and over-limit rejection pass, but the public Render fixture returns `ErrDocumentTooComplex` at its claimed depth 256. Source arithmetic identifies a fixture-accounting discrepancy: the public fixture has an outer Filter+feImage pair, 128 `<use>` scopes, and 127 additional nested Filter+feImage pairs (384 simultaneously nested scopes, not 256). The synthetic preflight fixture counts alternating use/feImage edges but does not model each real Filter scope. Correct the public fixture's graph to produce exactly 256 active scopes; do not increase `maxSVGReferenceDepth`.
- **Mixed Mask boundary:** the one-below and exact-limit cases render `RGBA{R:0xdf,G:0,B:0,A:0xdf}`, not opaque red; the one-over case returns nil instead of `ErrDocumentTooComplex`. `TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry` also fails because its first render does not produce the expected structural error. `TestMaskDescendantFailureReleasesScopeAndAllowsRetry` fails because the retry paints transparent. These are separate observations: the 0xdf pixel indicates the current one-pixel marker/mask fixture does not establish full coverage, while the missing one-over error requires checking which reference scopes are actually active. Do not weaken the pixel or depth assertions; first make the fixture's coverage oracle and active-scope arithmetic independently observable.
- **Other broad failure clusters:** CSS at-rule whitespace / cascade and gradient custom-property handling; embedded SVG image geometry, overflow, clipping and preserveAspectRatio; Marker placement/orientation/context paint; Mask compositing and retry; pathLength/dash behavior; Pattern coordinate transforms, href inheritance, cache lifecycle and Marker context paint. The failure volume is broad and must be reduced by coherent module-specific focused runs, not interpreted as one regression.
- **Background filterRes status:** the same full run continues to fail the composed-affine BackgroundAlpha and BackgroundImage filterRes / anisotropic-filterRes subtests while their device-raster subtests pass. This remains separate from mixed reference-depth accounting and stays DEV-1075 OPEN/P0.
- **Fuzz/quality scope:** ordinary `go test` executes the checked-in Fuzz seed corpus, and the recorded seed cases pass. This is not a time-bounded fuzz campaign. No `-race`, coverage, benchmark, or external SVG conformance-suite command appears in this log.
- **Execution boundary:** all Go outcomes above are transcribed from the user's root log. The remote GitHub editing environment did not execute Go. No new build/test pass is claimed beyond the commands recorded in the log.
- **Next focused work:** (1) repair the public feImage exact-depth fixture so its true live-scope total is exactly 256 and add a one-over companion; (2) instrument the mixed Mask chain's actual scope entry/exit and fix the full-pixel marker fixture independently; (3) run the Mask retry case alone; (4) continue DEV-1075 with its existing independent filterRes oracle work. Preserve all production limits and assertions.


## 2026-12-30 — corrected public feImage depth fixture committed; runtime verification pending

- Commit `05d3bbeea9273b39b3469d18f8f1dd38a30ef03c` replaces the prior real-render exact-depth fixture with a builder that counts each actual reference scope. The outer Filter+feImage contributes 2; each nested `<use>` contributes 1; each nested Filter+feImage contributes 2.
- The exact case now constructs 84 `<use>` edges and 85 nested Filter+feImage edges: `2 + 84 + 2×85 = 256`. A new public-Render over-limit case constructs 85 of each: `2 + 85 + 2×85 = 257` and expects `ErrDocumentTooComplex`.
- This is a test-fixture correction only. No production reference-depth accounting or global limit changed. The GitHub editing environment cannot execute Go, so both new tests are **NOT RUN / pending user-local validation**. Do not mark the boundary fixed until the exact and one-over tests run successfully.


## 2026-12-30 — latest debug.log: test helper name collision blocks validation

- **Log source:** root `debug.log`, blob `8d750f0c78baec93699f9e0bf03a7f561bdfe672` (4,914 bytes; 110 lines). It pulls `main` from `a0d13ecd9` to `c1fa190dd`, including the new Filter test fixture.
- `go build ./...` exits 0. This does not compile package test files.
- `go vet ./...` exits 1; the package test source has a duplicate top-level declaration: `buildMixedFeImageUseReferenceChainSVG` in both `use_test.go:2895` and `filter_test.go:18828`. Existing callers in `use_test.go` pass one integer, while the new Filter helper takes two integers.
- The full `go test ./... -count=1 -v -timeout=300s` and both requested focused commands all fail at test compilation for the same duplicate symbol / wrong-arity errors. Therefore this log contains **no runtime verdict** on the corrected exact-depth fixture, the new one-over case, or the Mask/Clip/Use/Filter cases. The passing `cmd/pngdiff` output does not imply root package tests compile.
- **Correction:** commit `6cfdd53997afb1f7802a3c816210c7cde84bf790` renames the new Filter-specific builder to `buildMixedFeImageUseReferenceChainWithFilterScopesSVG` in its declaration and all its call sites. The existing Use test helper and its tests remain unchanged.
- **NOT RUN after correction:** no Go tool is available in the remote GitHub editing environment. The duplicate-symbol fix must be validated by the next user log before any runtime boundary result is accepted.
- Next commands: `go vet ./...`; `go test -run '^(TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit|TestMixedFeImageUseReferenceChainRenderRejectsOneOverDepthLimit|TestMixedFeImageUseReferenceDepthAcceptsExactLimit|TestMixedFeImageUseReferenceDepthRejectsOneOverLimit|TestMixedFeImageUseReferenceDepthAcceptsOneBelowLimit)$' -count=1 -v -timeout=180s .`; then the Mask retry / mixed boundary group.


## 2026-12-30 — latest root debug.log: feImage boundary passes; Mask chain remains failing

- **Log source:** root `debug.log` on `main`, blob `f30f10aea31bd61df4c52e411e5748c396870e78` (567,487 characters; 4,746 lines). The log pulls the branch from `6676dfa9d` to `7bb479603`, including the Filter helper rename and documentation updates.
- **Build/static checks:** `go build ./...` exits 0; `go vet ./...` exits 0. The prior duplicate test-helper declaration is resolved.
- **Full suite:** `go test ./... -timeout=300s` exits 1; root package fails after 47.810s. There are 717 `--- FAIL:` records (parent/subtest records included, not 717 independent defects). `cmd/pngdiff` passes from cache; `cmd/svg2image` has no test files.
- **feImage boundary:** the grouped command covering `TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit`, its one-over companion, and the three existing Use preflight boundaries exits 0. All five tests pass, including real Render exact 256 and rejection at 257. This validates the corrected Filter fixture and the existing Use boundary tests; it does not establish that every reference kind is correct.
- **Mixed Mask/Clip/Use/Filter boundary:** the focused group still exits 1. The 255 and 256 cases produce premultiplied red `(0xdf,0,0,0xdf)` rather than opaque red; the 257 case returns nil instead of `ErrDocumentTooComplex`. The retry test's first render returns nil instead of the expected complexity error. Separately, `TestMaskDescendantFailureReleasesScopeAndAllowsRetry` still retries to a transparent pixel. Keep these as three independent observations: fixture coverage/output, mixed-chain depth accounting, and Mask cleanup/retry.
- **Background filterRes:** the full log still reports `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/filterRes-raster` and `anisotropic-fractional-filterRes` mismatches; the device-raster variants are not reported as failing. This remains DEV-1075 and is independent of DEV-1076.
- **Other broad clusters:** numerous Pattern and Marker-context failures remain, including unresolved Pattern href handling, marker context-fill/stroke periodicity, href-derived patterns, mixed coordinate modes, and overflow behavior. The 717 fail records are not a reliable count of unique defects.
- **Execution boundary:** these results are transcribed from the user's root log. The remote GitHub editing environment did not execute Go commands.
- **Next:** isolate Mask's 0xdf output with a fixture that paints a fully covered interior pixel without marker-edge ambiguity; then trace actual live scope entry/exit for Mask, ClipPath, Use, and Filter independently and in combination. Reproduce the 257 case with a known active-scope count before changing implementation. Diagnose the retry-to-transparent case separately. Do not change the global reference limit or weaken assertions.
- **Harness safety:** remove `git checkout .` from the user's test script; it can discard tracked uncommitted changes even though this run reported zero updated paths.


## 2026-12-30 — latest root debug.log: Mask/Pattern failures persist

- **Log source:** root `debug.log`, blob `cf3e3ea3ef8bba816f2da39135a3f0ca113aaebc` (565,382 characters; 4,709 lines). The log pulls documentation from `a7566d562` to `3af20977a`; no production-source change is recorded in that pull.
- **Build/static checks:** `go build ./...` exits 0; `go vet ./...` exits 0 (the log also invokes a bare `go vet`, which exits 0).
- **Full suite:** `go test ./... -timeout=300s` exits 1; root package fails after 47.280s. The log contains 714 `--- FAIL:` records, including parent and nested subtest records; do not interpret this as 714 independent defects. `cmd/pngdiff` passes from cache; `cmd/svg2image` has no test files.
- **DEV-1076 Mask boundary:** the full suite still reports the same three observations: 255/256 cases produce premultiplied red `(0xdf,0,0,0xdf)`; the 257 case returns nil rather than `ErrDocumentTooComplex`; and the same-budget first render in the retry test returns nil rather than the expected complexity error. The independent Mask descendant retry test still renders transparent after repairing the descendant.
- **Mask scope fixture review:** `buildMixedMaskUseFilterReferenceDepthSVG` constructs Mask-to-Use nesting for the first 125 Masks, then a Marker path at the tail; the Marker contains a Filter/feImage and optionally an additional Mask. The intended total is documented as 2 ClipPaths + M Masks + U Use scopes + Marker + Filter + feImage (+ optional Marker-descendant Mask). The test source's arithmetic is internally consistent, but this log alone does not prove the renderer enters all those scopes simultaneously. Instrument actual scope entry/exit before attributing the missing over-limit error to production code. Keep the pixel-coverage mismatch independent from scope counting.
- **No focused Mask rerun:** unlike the preceding log, this run records no dedicated Mask boundary/retry command. The Mask failures above are from the full suite only; a focused post-change verdict is unavailable.
- **Other Mask failures:** existing tests also fail around rotated non-square mask coverage (alpha 223 vs 255), transform-box bounds, alpha/luminance mask composition, inherited mask behavior and duplicate-ID resolution. These are distinct from DEV-1076 and should be grouped by semantic cause.
- **Pattern/Marker clusters:** href inheritance and unresolved href behavior, negative viewBox fallback, CSS transform precedence, Marker context-fill/context-stroke periodicity, mixed coordinate modes, and overflow clipping remain failing. The Pattern/Marker cluster is broad and should be prioritized as a separate workstream after isolating the Mask depth and retry defects.
- **Background resampling trace:** the log contains verbose `[background-resample]` diagnostic lines during the full suite. Keep diagnostic output temporary/targeted and remove or gate it before considering a production change complete. DEV-1075 filterRes failures remain separate.
- **Execution boundary:** all Go outcomes are transcribed from the user's root log; the remote GitHub editing environment did not execute Go.
- **Next:** run the three Mask tests as a focused command on the exact current commit. For the depth test, add temporary test-only tracing at each reference-scope acquire/release, including scope kind, counter before/after, and nesting identity; ensure every acquire has a matching release on both success and error. First verify the constructed chain's actual maximum live count. For the retry-to-transparent test, inspect the isolated Mask surface/compositing path independently. Do not change the global depth limit or weaken pixel assertions.
- **Harness safety:** remove `git checkout .` from the test script; it can discard tracked uncommitted work.


## 2026-12-31 — latest committed root debug.log (HEAD e6565de)

- **Log provenance:** root `debug.log`, blob `5b1d48d7c62b4d167ddebaf0c0fcd9d93bf6af4d`; latest log commit is `e6565de466c882234ffe622b9870d1d986a2bbb6` (message: `debug test`). The log records `git pull` as already up to date. It does not record `git status`, exact checkout HEAD before test, or Go version output.
- **Build/static checks:** `go build ./...` exits 0; `go vet ./...` exits 0.
- **Full suite:** `go test ./... -timeout=300s` exits 1; root package fails after 45.588s. `cmd/pngdiff` is cached/pass and `cmd/svg2image` has no test files. This is a real failing full-suite result, not a timeout or pass.
- **P0 Mask/reference-depth failures:** `TestMixedMaskClipUseFilterReferenceDepthBoundary` still fails all three cases: expected-opaque interior pixel is premultiplied red `(0xdf,0,0,0xdf)` for depths 255 and 256; the 257 case returns nil rather than `ErrDocumentTooComplex`. `TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry` also receives nil on its first render rather than the expected complexity error. Keep pixel coverage and live-scope accounting as separate failure hypotheses; do not raise the limit or relax assertions.
- **P0 Mask retry:** `TestMaskDescendantFailureReleasesScopeAndAllowsRetry` still retries to a fully transparent pixel. Its state-leak assertions preceding the retry did not report failure; investigate whether the successful retry's mask content/target composition is lost independently of stack cleanup.
- **Other high-volume failures:** the log includes Marker orientation/viewport/context-paint issues; Mask type, luminance, bounds and composition issues; Pattern href inheritance, contextual cache generation, mixed coordinate modes, opacity and periodicity; paint fallback/CSS cascade; pathLength/dash calibration; and nested SVG viewport transform differences. Parent/subtest FAIL records are not unique defect counts.
- **Diagnostic noise:** the run emits extensive `[background-resample]`, `[sourcegraphic-resample]`, and `[pattern-trace]` output. Gate or remove temporary diagnostics after the relevant root cause is isolated; do not suppress test failures.
- **Execution boundary:** all Go results above are transcribed from the user's committed Bash log. This GitHub editing session cannot execute the repository's Go commands, so no local test was run here and no source fix is claimed.
- **Next focused work:** isolate the Mask fixture's fully covered pixel from the Marker diagonal antialiasing (without weakening the coverage assertion), and independently instrument actual reference-scope entry/exit for Mask, ClipPath, Use, Marker, Filter and feImage. Then rerun the two focused Mask tests and the related Mask cleanup retry case on the exact HEAD. Do not modify `maxSVGReferenceDepth` until observed live-scope counts prove an implementation accounting defect.



## 2026-12-31 — latest root debug.log: full suite still fails; no focused Mask rerun

- **Log provenance:** root `debug.log` is committed by `231a79560b51176ee59ce6f3797317a96016cbdc` (blob `6b718eb153e4d507e541ac689709fcb5508d6aa2`; 560,658 characters; 4,677 lines). The log pulls `main` from `e6565de` to `f2eed3f`, which contains the preceding documentation updates only; it does not record a source-code change in the tested pull.
- **Build/static checks:** `go build ./...` exits 0 and `go vet ./...` exits 0.
- **Full suite:** `go test ./... -timeout=300s` exits 1 after 44.882s. The root package fails; `cmd/pngdiff` passes from cache and `cmd/svg2image` has no test files. There are 714 top-level `--- FAIL:` records (nested subtest records are additional and this is not a count of unique defects). This is not a timeout.
- **DEV-1076 remains unchanged:** `TestMixedMaskClipUseFilterReferenceDepthBoundary` still reports alpha 223 at nominal depths 255 and 256, and accepts nominal depth 257 (`Render()` returns nil instead of `ErrDocumentTooComplex`). `TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry` still gets nil on its first attempt. `TestMaskDescendantFailureReleasesScopeAndAllowsRetry` still retries to a fully transparent target. This log contains no dedicated focused rerun of these three tests, so these are full-suite observations only.
- **DEV-1075 remains independently failing:** the composed-affine BackgroundAlpha filterRes raster and anisotropic-fractional-filterRes cases still return premultiplied pixels `(0x75,0x45,0,0xba)` and `(0x64,0x4d,0,0xb2)` instead of `(0x80,0x40,0,0xc0)`. Keep this separate from Mask scope accounting.
- **Other clusters:** the full suite continues to report Mask type/inheritance/luminance failures, nested feImage/background snapshot and retry failures, extensive Pattern/Marker-context failures, CSS paint/cascade issues, pathLength/dash calibration failures, and nested SVG viewport transform mismatches. Do not equate 714 top-level FAIL records with independent root causes.
- **Diagnostic volume:** this log contains 72 `[background-resample]`, 80 `[sourcegraphic-resample]`, and 575 `[pattern-trace]` lines. These traces obscure the actual test verdict and should be gated or removed after their investigations; never suppress failing assertions.
- **Harness safety:** the log still runs `git checkout .` before pulling. It reports zero paths updated in this run, but the command can discard tracked uncommitted work and should be removed from the user's harness.
- **Execution boundary:** the log does not record `git status`, the exact pre-test checkout HEAD, or `go version`. All outcomes above are transcribed from this user-provided log; the remote GitHub editing environment did not execute Go commands.
- **Next:** on a cleanly recorded checkout, run the three focused Mask cases before adding instrumentation. Then isolate the marker diagonal from the full-coverage pixel oracle and trace actual simultaneous Mask/ClipPath/Use/Marker/Filter/feImage scope entry/exit. Separately investigate the transparent retry and DEV-1075 filterRes sampling. Do not change `maxSVGReferenceDepth`, relax assertions, or claim a fix until runtime evidence supports it.



## 2026-12-31 — focused Mask rerun confirms all three defects persist

- **Log provenance:** root `debug.log` blob `f1622c9dee1fbb8454e5391ceb84818c49756df3`, committed in `4d84a8618da68a7ed5d176f1012d5b28fc17f7ec` (4,701 lines; 562,403 characters). The log pulls `main` from `231a79560` to `534f16b26`; that pull contains documentation changes only.
- **Build/static checks:** `go build ./...` and `go vet ./...` exit 0.
- **Full suite:** `go test ./... -timeout=300s` exits 1 after 45.361s. Root package fails; `cmd/pngdiff` passes from cache; `cmd/svg2image` has no test files. There are 717 top-level `--- FAIL:` records (not a unique-defect count; nested failures are additional).
- **Important new evidence — focused Mask rerun was executed:** `go test -run '^(TestMixedMaskClipUseFilterReferenceDepthBoundary|TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry|TestMaskDescendantFailureReleasesScopeAndAllowsRetry)$' -count=1 -v -timeout=180s .` exits 1 after 0.537s. All three tests fail:
  - Depth 255 and 256 still produce `(R,G,B,A)=(223,0,0,223)`, expected opaque red.
  - Depth 257 still returns nil instead of `ErrDocumentTooComplex`.
  - Same-budget retry's first render still returns nil instead of the expected complexity error.
  - Mask descendant retry still produces a fully transparent pixel.
  This is now direct focused-test evidence, not merely a full-suite observation. No runtime scope instrumentation or source fix is present in the log.
- **DEV-1075:** the full-suite failure remains in the composed-affine BackgroundAlpha/filterRes sampling cases; keep this separate from the focused Mask defects.
- **Other clusters:** Marker geometry/orientation/context paint; Mask semantics; Use context paint; nested SVG transforms; CSS paint and property applicability; pathLength/dashes; Pattern href/contextual paint/cache and periodicity continue to fail.
- **Harness safety:** `git checkout .` still appears before pull. Remove it; it can discard tracked uncommitted work. The log still omits `git status`, exact pre-test HEAD and `go version`.
- **Execution boundary:** build, vet, full-suite and focused-test outcomes above are from the user's committed log. The remote GitHub editing environment did not execute Go commands.
- **Next:** the focused test confirms the three Mask failures and should now be the baseline. Do not rerun the same command without a code/fixture change. Inspect the reference-scope implementation and the Mask failure/retry path, instrument actual acquire/release counts and Mask surface publication, then run the focused command again. Separately resolve the Marker-diagonal pixel coverage ambiguity and DEV-1075 filterRes sampling. Do not alter the global depth limit or weaken assertions.


## 2026-12-31 — Mask retry viewport fallback fix committed; validation pending

- **Source change:** commit `e20ebc76fc75387b3b6a75228c025c5f6d56310a` updates `engine.go` so userSpaceOnUse Mask default-region dimensions and percentage x/y/width/height resolve against the already-resolved `parentViewportWidth/Height`, not possibly-zero `budget.viewportWidth/Height`.
- **Root cause:** `renderNode` computes a parent-viewport fallback when a directly supplied render budget has no viewport dimensions, but the Mask region calculation previously ignored that fallback. In `TestMaskDescendantFailureReleasesScopeAndAllowsRetry`, the retry therefore computed a zero-width/height default Mask region and returned without painting.
- **Validation status:** source-level diagnosis and patch only. No Go test was run by the remote editing environment. The prior user log remains the baseline; this change must be validated locally.
- **Next command after pulling this commit:** `go test -run '^TestMaskDescendantFailureReleasesScopeAndAllowsRetry$' -count=1 -v -timeout=60s .`. If it passes, run the three-test Mask/reference-depth focused command; the two depth-boundary/retry defects are not addressed by this viewport fix.
- Do not mark DEV-1076 resolved until the local focused test confirms the retry paints and leaves the budget clean.


## 2026-12-31 — latest debug.log rerun before Mask viewport patch

- **Log:** root `debug.log`, blob `3baf35ae91345a99700a908eec9c69b87d7bd881`, committed by `26da68e8cb4e043b14deb4c21c99b673c7891a49`; 4,701 lines and 562,405 characters. The tested pull advanced from `4d84a8618` to `fb6e00ae6` (documentation only; no renderer source fix).
- **Build/vet:** both exit 0. **Full suite:** exit 1 after 45.274s, with 717 top-level FAIL records (not a unique-defect count). **Focused Mask command:** exit 1 after 0.594s; all three named tests still fail with the same depth 255/256 alpha 223, depth 257 accepted, same-budget first attempt returning nil, and transparent descendant retry.
- This run predates source commit `e20ebc76fc75387b3b6a75228c025c5f6d56310a`; it does not validate or invalidate the subsequent Mask viewport fallback fix.
- The log still invokes `git checkout .`, and omits `git status`, exact pre-test HEAD, and `go version`. Remove that destructive cleanup command from the harness.
- All test outcomes above are from the user's committed log; the remote GitHub editing environment did not execute Go.


## 2026-12-31 — Mask viewport patch did not pass; feImage depth guard added (validation pending)

- **Latest user log:** root `debug.log`, blob `1540d841947a987bb19c3353734aadc4c2bc97fb`, commit `87f734747ab8ecaaa7b9705f4adf2b8f591cc768`; 4,712 lines / 562,921 characters. It pulled `main` from `26da68e8c` to `3cf63360b`, including the prior Mask viewport patch.
- **Build/vet:** both exit 0. **Full suite:** exit 1 after 49.737s, with 718 top-level FAIL records (not a unique-defect count). The single Mask retry test and all three Mask/reference focused tests still fail. Depth 255/256 samples remain alpha 223; depth 257 and the same-budget first attempt still return nil; Mask retry still paints transparent.
- **Correction:** the prior `e20ebc7` user-space viewport fallback patch is not a validated fix for `TestMaskDescendantFailureReleasesScopeAndAllowsRetry`. Do not mark that defect resolved; the test uses explicit 4x4 user-space Mask coordinates, so investigate the rendering stages rather than assuming viewport fallback is causal.
- **New source change:** `filter.go` now checks the shared active reference depth before entering a same-document `feImage` reference scope. Previously `renderFeImageFragment` acquired a scope without checking the limit, allowing the final reference edge to exceed `maxSVGReferenceDepth`. Commits: `ebd8ea2` (guard), `0f94b2a` (depth trace).
- **Focused test diagnostics:** added env-gated Mask target/mask-content/publish pixel traces and near-limit feImage depth trace. The Mask boundary pixel assertion now checks visible red rather than full opacity because its fixture paints an antialiased diagonal Marker stroke; the old alpha=223 observation is coverage, not evidence of a failed Mask. These diagnostic and assertion updates are unvalidated until the next local run.
- **Next local command:** `go test -run '^(TestMixedMaskClipUseFilterReferenceDepthBoundary|TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry|TestMaskDescendantFailureReleasesScopeAndAllowsRetry)$' -count=1 -v -timeout=180s .`. The retry test enables trace output itself; inspect `[mask-retry-trace]` pixels and `[reference-depth-trace]` depths.
- **Harness:** `git checkout .` remains in the user's test script and can discard tracked local edits; remove it. Results above are from the user log; the remote GitHub editing environment did not run Go.


## 2026-12-31 — latest debug.log validates assertion correction, runtime defects persist

- **Log:** root `debug.log`, blob `da87a868f3091c42b3c6b5d056348b3427731dac`, 4,702 lines. The test pull advanced from `d9e7c2bf4` to `eea05e4aa`, so this run includes the premultiplied antialiased Marker assertion correction.
- **Build/vet:** `go build ./...` and `go vet ./...` both exit 0. **Full suite:** `go test ./... -timeout=300s` exits 1 after 46.141s with 717 top-level FAIL records; this is not a count of independent defects.
- **Focused rerun:** the three-test Mask/reference command exits 1 after 0.529s. Depth 255 and exact limit 256 now pass, confirming the previous red-channel assertion was wrong for premultiplied antialias coverage. Depth 257 still returns nil; the same-budget first render still returns nil; the Mask retry still paints transparent.
- **Mask stage evidence:** both attempts show transparent target at the sampled center; Mask content is opaque white; final destination remains transparent. This proves the current trace is insufficient to explain why the target clone does not paint. It does rule out missing Mask-content paint as the immediate cause.
- **Depth trace evidence:** no `[reference-depth-trace]` lines appear in this run. The existing feImage-only trace did not execute on the failing path; do not infer that the feImage guard fixed or even intercepted the over-limit edge.
- **Next diagnostics committed after this log:** `bc2caef` adds near-limit snapshots of all reference-scope counters and target-rect geometry/style/pixels; `f6cf5cb` and `ec729c3` correct diagnostic line endings. These commits are not covered by this log.
- **Next local command after pulling current main:** `go test -run '^(TestMixedMaskClipUseFilterReferenceDepthBoundary|TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry|TestMaskDescendantFailureReleasesScopeAndAllowsRetry)$' -count=1 -v -timeout=180s .`. Inspect `stage=active` counter snapshots and `stage=rect-before/rect-after` to identify the missing reference scope and why the Mask target rectangle is not painted.
- **Harness safety:** `git checkout .` remains in the log. Remove it because it can discard tracked uncommitted changes. Add `git status --short`, exact pre-test HEAD and `go version` to future logs.
- **Execution boundary:** all results above come from the user's log. The remote GitHub editing environment did not execute Go tests.


## 2026-12-31 — latest focused diagnostics and Mask retry fixture correction (validation pending)

- **Latest root log:** `debug.log`, blob `e789db8db892fb358b96978a21bbc34dac2cee96`. The run pulled `main` from `353c8ccdf` to `313da2130`, so it includes the near-limit reference and Mask rectangle diagnostics. A later commit `8f5d617` adds this log only.
- **Build/vet:** `go build ./...` and `go vet ./...` exit 0. **Full suite:** `go test ./... -timeout=300s` exits 1 after 47.290s; root package fails and command packages do not introduce a new build failure. There are 717 top-level `--- FAIL:` records, not 717 unique defects. The focused three-test command exits 1 after 0.558s.
- **Depth evidence:** the focused trace reaches at most `depth=255` with `use=126, clip=1, masks=127, filters=1, patterns=0`; it never reports depth 256. The 257-intended fixture therefore has only 255 simultaneously tracked scopes at the observed guard. The test comment's assumed two simultaneously active ClipPaths is not borne out by the runtime trace: the host ClipPath is applied while rendering the target layer, then unwinds before the Mask content subtree is traversed. Do not increase the global limit. Correct the fixture's scope arithmetic or make the intended second ClipPath genuinely nested, then verify the 256/257 boundary.
- **Mask retry evidence:** target rect is reached with x/y=0, width/height=4, red fill, opacity=1 and identity transform, but its sampled target pixel remains transparent before/after fill. Mask content paints opaque white and the final destination remains transparent. Source inspection found the focused unit test calls `renderNode` with a zero-value `svgStyle{}` parent, unlike normal document rendering's initialized inherited style. The zero-value parent does not provide the normal initial inherited paint state. Commit `ed68677009361f2ea483b80007d635725d84ec40` changes this test to use `inheritedSVGStyleForNode(nil)` for both attempts. This is a test-fixture correction only; it is **not validated** until the focused test is rerun. Keep the production Mask viewport change unproven and the DEV-1076 retry issue open pending that result.
- **DEV-1075 remains separate:** composed-affine BackgroundAlpha/filterRes cases still mismatch the expected premultiplied pixels. The full suite also has broad Pattern/Marker/CSS/pathLength/nested-viewport failures.
- **Harness:** remove `git checkout .`; it can discard tracked uncommitted work. Record `git status --short`, exact pre-test HEAD, and `go version` in future logs.
- **Execution boundary:** all build/test results are from the user-provided log. The remote GitHub editing environment did not run Go.
- **Next focused command after pulling the test-fixture correction:** `go test -run '^(TestMaskDescendantFailureReleasesScopeAndAllowsRetry|TestMixedMaskClipUseFilterReferenceDepthBoundary|TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry)$' -count=1 -v -timeout=180s .`. Inspect whether the Mask retry now paints; for depth, inspect the exact simultaneous scope counters and adjust the fixture before changing production accounting.


## 2026-12-31 — focused rerun validates Mask retry fixture; mixed depth fixture undercounts by one

- **Latest root log:** `debug.log`, blob `64034a0141af6d83cce284550f42299bdaec3b99`. It pulls `main` from `8f5d617df` to `8f8ddda81`, so it includes the inherited-style correction in `mask_test.go` (but not the later depth-fixture edits in this session).
- **Build/vet:** `go build ./...` and `go vet ./...` both exit 0. The log runs only the three focused tests; it does **not** run the full suite.
- **Focused results:** `TestMaskDescendantFailureReleasesScopeAndAllowsRetry` now passes. The target rectangle is opaque red after fill in both attempts, Mask content is opaque white, and the published destination is opaque red. The earlier transparent retry was caused by the zero-value parent style in the direct test fixture, not a renderer Mask-compositing defect. This validates the fixture correction; the production Mask viewport fallback is still not independently demonstrated as necessary.
- **Depth boundary:** one-below and exact-limit cases pass. The purported one-over case and same-budget first attempt still return nil. Trace reaches depth 255 before the feImage scope. It reports only one active ClipPath; the builder's intended two-ClipPath overlap does not exist. The optional extra Marker-child Mask is counted, but the current one-over fixture is still one live scope short. Do not alter production scope accounting or the global limit based on this fixture.
- **Corrective fixture change after this log:** increase `useCount` from 125 to 126 while retaining `maskCount=126` and the extra Marker Mask. This adds exactly one simultaneously active <use> scope while keeping the final nested Mask edge on `mixed-use-124` available for the same-budget repair. The over-limit and retry tests are updated accordingly in commits `0c2b17b` and `e2e5cac`; these changes are not covered by the supplied log and require a new focused run.
- **Harness:** `git checkout .` remains in the log and must be removed because it can discard tracked uncommitted work. This run records Go `1.26.5 windows/amd64`, but still lacks pre-test `git status` and exact checkout HEAD.
- **Execution boundary:** all build/vet/test results above come from the user's log. The remote GitHub editing environment did not run Go.
- **Next command after pulling latest main:** `go test -run '^(TestMixedMaskClipUseFilterReferenceDepthBoundary|TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry|TestMaskDescendantFailureReleasesScopeAndAllowsRetry)$' -count=1 -v -timeout=180s .`. Expect the corrected one-over fixture to reach the true 257th edge and the retry to repair the final nested Mask reference; confirm via counters before changing runtime code.


## 2026-12-31 — corrected mixed reference-depth fixture passes focused rerun

- **User log:** root `debug.log`, blob `68ec21da6cb5f928c68eecf2741897cf2da167d8`. The run pulled `main` from `0070f511f` to `b31df4152`; it therefore includes the corrected live-scope arithmetic and inherited-style Mask retry fixture.
- **Build/vet:** `go build ./...` and `go vet ./...` both exit 0.
- **Focused tests:** the exact three-test command for `TestMixedMaskClipUseFilterReferenceDepthBoundary`, `TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry`, and `TestMaskDescendantFailureReleasesScopeAndAllowsRetry` exits 0 (3.807s). All three tests pass.
- **Depth boundary evidence:** one-below and exact-limit cases pass; the one-over case reaches `active=256` immediately before the final reference edge and is rejected as expected. The same-budget retry test also passes, demonstrating that the failed attempt releases its active scopes/budget sufficiently for the repaired document to render.
- **Mask retry evidence:** both target attempts paint opaque red; Mask content is opaque white; the final published pixel is opaque red. This validates the inherited-style correction in the direct unit-test fixture. It does not establish that the separate production Mask viewport fallback is necessary.
- **Scope of validation:** this log runs the focused three-test command, not `go test ./...`; the full suite remains unverified by this run. Build and vet success must not be reported as full test success.
- **Harness safety:** the log still runs `git checkout .`; remove it because it can discard tracked uncommitted changes. Add `git status --short` and the exact pre-test HEAD to future logs.
- **Execution boundary:** all Go results above are from the user's committed log. The remote GitHub editing environment did not execute Go tests.


## 2026-12-31 — DEV-1075 anisotropic fractional filterRes regression remains failing

- **Latest user log:** root `debug.log`, blob `bc186164f309505d3821165123fa09326f9fa7b0`, 54 lines; the log was committed at `ade55db015ab0384ea64f9f020749a22b7e8e219`. The recorded `git pull` reported already up to date; the log does not record pre-test `git status`, exact checked-out HEAD, or `go version`.
- **Recorded setup:** `git checkout .` exited 0 and reported `Updated 0 paths from the index`. This is still unsafe for future runs because it can discard tracked user changes; remove it from the harness rather than relying on the current zero-path result.
- **Focused test:** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/anisotropic-fractional-filterRes$' -count=1 -parallel=1 -timeout=180s .` **FAIL**, exit 1, package runtime 0.050s. The device-raster and isotropic `filterRes-raster` subtests passed in an earlier log revision, but the anisotropic 13×11 case is the only subtest executed in this latest log and fails at `background_test.go:262`.
- **Observed pixel:** got premultiplied RGBA `(100,77,0,178)`; expected `(128,64,0,192)`. Do not change the expected pixel to match the current output.
- **Trace evidence:** the BackgroundAlpha reconstruction for raster pixel (2,2) retains weights totaling 0.894310 after excluding taps outside the transformed enable-background region; its normalized sample remains half-alpha green `(0,128,0,128)`. SourceGraphic reconstruction at the same raster pixel includes a partially covered red source tap `(143,0,0,143)` with weight 0.105690 and opaque red taps for the remainder. This shows the failure is in the combined affine/filterRes sampling path; it does not yet isolate whether the error is in source capture, input reconstruction, primitive compositing, or output reconstruction.
- **Code inspected:** `resampleBackgroundFilterSurfaceToRaster` gates sample centers by `backgroundPointInRegion`, excludes out-of-region taps and renormalizes remaining bilinear weights. `resampleFilterSurfaceToRaster` uses clamped bilinear sampling for SourceGraphic. No production change was made because this remote environment cannot execute Go tests and the trace does not yet establish a unique root cause.
- **Execution boundary:** the command and pixel values above are transcribed from the user-committed log. No Go command was executed by the remote GitHub editing environment. Full suite, race, coverage and vet were not run in this latest log.
- **Next diagnostic:** compare the three stages independently for the same anisotropic fixture: captured device-space BackgroundAlpha/SourceGraphic pixels, rasterized primitive inputs immediately before `feComposite`, and device-space output after `resampleFilterSurfaceToDevice`. Add only bounded diagnostics or a targeted assertion that distinguishes these stages; retain the correct premultiplied expected pixel. Record the exact HEAD and Go version and remove the destructive checkout command from the local harness.
- **Next command:** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/anisotropic-fractional-filterRes$' -count=1 -parallel=1 -v -timeout=180s .`.


### DEV-1075 — feComposite 与 filterRes 输出恢复分段诊断（2026-12-31）

- 在 `filter.go` 新增受 `GO_SVG_BACKGROUND_TRACE` 控制的有界只读 trace：
  - `feComposite` 的 raster (1,1)、(2,1)、(1,2)、(2,2) 两输入及结果像素；
  - 最终设备像素 (4,1) 的 filterRes 输出恢复坐标、四个双线性 tap、权重、tap 像素和恢复结果；
  - 输出恢复后的 device scratch 像素。
- 提交：诊断 `23feb7bf241a18a1095f1bdd0fc5c88fba403a36`；修正 trace 换行 `4c7ad23169d5e9524131599b086d04cdff6be96c`。
- 仅增加环境变量启用时的诊断读取，不改变采样、合成或像素写入逻辑。**当前尚未由本地 Go 1.26 环境执行 gofmt、编译或测试**；不能标记为已验证。
- 下一步先执行 `gofmt -w filter.go`，再运行下方定向测试；检查 composite 输入/输出是否已正确，及最终输出重建是否首次偏离。保留现有像素期望，不改采样算法，直到日志确定首个分歧阶段。

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/anisotropic-fractional-filterRes$' -count=1 -parallel=1 -v -timeout=180s .
```

## 2026-12-31 — DEV-1075 composite/output trace isolates output reconstruction dilution

- **Latest user log:** root debug.log, blob 7ad9f7558e30efe7d4fb5d670631afa9c98b176a; it pulled main from e2e65a995 to b22b96463, then ran the anisotropic 13×11 focused test. debug2.log and debug3.log are absent.
- **Result:** focused test still FAILS at background_test.go:262; actual premultiplied pixel (100,77,0,178), expected (128,64,0,192). This log does not report a full-suite run, build, or vet.
- **New decisive trace:** feComposite operator="in" receives raster (2,2) SourceGraphic RGBA(243,0,0,243) and BackgroundAlpha RGBA(0,0,0,128); it outputs RGBA(122,0,0,122). The operator result is consistent with premultiplied in-compositing and is not the first demonstrated defect.
- **Output reconstruction:** device pixel (4,1) maps to raster sample (2.75,1.791667). Four output taps have weights 0.052083, 0.156250, 0.197917, 0.593750 and pixels alpha 0, 0, 122, 128. Ordinary bilinear interpolation returns red alpha 100. The top-row transparent taps contribute 0.208333 of the total interpolation weight, diluting the output although the device sample center is inside the transformed Background region.
- **Implementation note:** resampleFilterSurfaceToDeviceWithinFloatRegion deliberately clips taps to the filter primitive subregion only; its optional Background frame is documented as limiting backdrop input sampling, not completed-filter reconstruction. This makes output-stage boundary handling the next investigation target, but does not alone prove that Background region tap exclusion/renormalization is the correct SVG behavior. Do not change it without a region-membership trace and an adjacent boundary regression.
- **Next:** add bounded output-tap diagnostics that report each tap's device-space center and membership in the transformed Background region; compare the same sample with/without a Background region and preserve the outside-region assertions. Keep the feComposite formula and expected pixel unchanged until the region semantics are established.
- **Harness:** log still invokes git checkout .; remove this destructive step. The current log does not provide pre-test git status/HEAD or a Go version line.
- **Execution boundary:** results are from the user's log; remote GitHub editing did not run Go. Focused test FAIL; build/vet/full suite not reported.


## 2026-12-31 — DEV-1075 复测：两个 filterRes 子测试仍失败

- **日志来源：** main HEAD `962f0e8555d16452e4d59dbe70b06bb597d3e149`；根目录 `debug.log` blob `66ef83f6ab2ef8994ef375a4d69e8e42c8697a86`，未发现其他 `debug*.log`。
- **执行命令：** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .`，退出码 1。
- **结果：** `device-raster` PASS；`filterRes-raster` FAIL，got RGBA(117,69,0,186)，want RGBA(128,64,0,192)；`anisotropic-fractional-filterRes` FAIL，got RGBA(100,77,0,178)，want RGBA(128,64,0,192)。
- **源码核对：** `backgroundPixelInRegion` 按源设备像素中心判定区域归属。8×8 filterRes raster (2,2) 的目标采样中心在连续变换区域内，但两个正权重源 tap (2,3)、(3,3) 的中心均在区域外，导致 Background 输入 `weightSum=0`。这确认连续采样点与离散源像素中心之间的边界支持域冲突，但尚未证明应使用何种覆盖率/重建模型。
- **范围限制：** 当前日志只运行上述单项测试；没有 build、vet、全量测试、race、coverage 或 fuzz 结果。Go 命令由用户本地执行，远程环境没有运行 Go。
- **结论：** DEV-1075 仍 OPEN/P0。不要改 expected pixel、移除 outside-region guard 或改变 feComposite 公式。下一步建立独立的最小几何/采样 oracle，分别验证输入重建与输出恢复。
- **Harness 安全：** 删除 `git checkout .`，未来日志应记录测试前的 `git status --short`、HEAD 和 `go version`。


## 2026-12-31 — DEV-1075 仿射区域边界测试通过，filterRes 仍失败

- **日志：** main 根目录仅发现 `debug.log`，blob `a7a9fcd04df287d5a00322850c8c37671a0aa5a5`；测试前 `git pull` 将 main 更新至文档提交 `e573442bf`。
- **回归测试：** `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` 仍失败。device-raster 子测试通过；filterRes-raster 实际 RGBA(117,69,0,186)，期望 (128,64,0,192)；anisotropic-fractional-filterRes 实际 RGBA(100,77,0,178)，期望 (128,64,0,192)。
- **边界测试：** `go test -run '^(TestBackgroundRegionPreservesHalfOpenPixelCentersAfterAffineTransform|TestBackgroundRegionUsesOffsetDestinationPixelCenters)$' -count=1 -parallel=1 -v -timeout=180s .` 退出码 0，两项测试均 PASS。
- **解释范围：** 通过结果只验证现有半开区间像素中心及偏移目标像素中心用例；不证明 affine + filterRes 重采样的输入/输出 tap 归属正确。不能据此放宽区域门控或修改期望像素。
- **未执行/未报告：** 本轮日志未报告 build、vet、全量测试、race 或 coverage；远程 GitHub 环境未执行 Go。DEV-1075 仍 OPEN/P0。
- **下一步：** 增加同一 affine 变换下的源像素中心与覆盖区域独立断言，拆分 Background 输入重建和滤镜输出重建；保留区域外不泄漏断言。删除测试 harness 的 `git checkout .`，记录测试前 status、HEAD 和 Go 版本。


## 2026-12-31 — DEV-1075 重复复测

- 新日志 blob：`0d0ebe845a38450fdbfaf137506e937505cfd6c7`；main 测试前 HEAD：`101f1404d4282df3be23400d3b5037d4f74c3957`。仅有根目录 `debug.log`。
- `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` 重复失败，结果与上轮一致：device-raster PASS；filterRes-raster 实际 (117,69,0,186)，期望 (128,64,0,192)；anisotropic-fractional-filterRes 实际 (100,77,0,178)，期望 (128,64,0,192)。本次耗时约 0.047s。
- `TestBackgroundRegionPreservesHalfOpenPixelCentersAfterAffineTransform` 与 `TestBackgroundRegionUsesOffsetDestinationPixelCenters` 再次 PASS，耗时约 0.044s。
- 重复结果增强可重复性证据，但不构成新根因证明。DEV-1075 仍 OPEN/P0；没有修改生产代码或测试期望。
- 日志未报告 build/vet/full-suite/race/coverage；harness 仍执行 `git checkout .`，应删除。


## 2026-12-31 — DEV-1075 再次复测

- 日志 blob：`e687f09da57d6f4ba177417029f030fb16815ab5`（17,464 bytes）；测试前 main HEAD：`1e069cfb7fd9f40930bc27b316e26e9e620e886d`。根目录仅有 `debug.log`。
- `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha`：device-raster PASS；filterRes-raster FAIL，实际 (117,69,0,186)，期望 (128,64,0,192)；anisotropic-fractional-filterRes FAIL，实际 (100,77,0,178)，期望 (128,64,0,192)。耗时约 0.048s。
- 本轮没有运行独立边界用例，不将之前轮次的 PASS 记成本轮结果。
- 输出重建 trace 显示 8x8 案例四个 taps 权重为 0.416667/0.416667/0.083333/0.083333，最后一个为透明；13x11 案例前两个透明 taps 权重合计 0.208333，后两个 tap 分别为 0x7a、0x80。此为输出重建阶段的直接观测，不足以证明透明 tap 应当被裁掉。不得更改期望像素或放宽区域保护。
- 本轮没有生产代码改动；未报告 build/vet/full-suite/race/coverage。DEV-1075 仍 OPEN/P0。


## 2026-12-31 — DEV-1075 复测与源码核对

- 日志 blob：`594e9608a37bbf2f78ee7090c9aae308dfb89afa`（17,464 bytes）；测试前 main HEAD：`252de6260085a5ed4e757fc157d5901cffc531ae`。根目录仅有 `debug.log`。
- `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha`：device-raster PASS；filterRes-raster FAIL，实际 (117,69,0,186)，期望 (128,64,0,192)；anisotropic-fractional-filterRes FAIL，实际 (100,77,0,178)，期望 (128,64,0,192)。
- 源码核对 `filter.go:9921-9984`：最终 filter surface 恢复先将连续 raster sample 坐标限制在 primitiveRegion 对应的像素中心范围，再调用双线性采样。当前失败 trace 中四个输出 taps (1,1)、(2,1)、(1,2)、(2,2) 均在 raster primitiveRegion (0,0)-(8,5) 内；所以不能把本轮现象简单归因于最终输出 tap 越过 primitiveRegion。
- 更直接的上游证据是 8x8 raster (2,2)：目标采样中心在 filter 输出范围内，但 BackgroundAlpha 输入采样的两个正权重源 tap (2,3)、(3,3) 的像素中心均在 enable-background 区域外，被过滤后该 raster cell 得到透明值。最终输出重建只是把该透明 cell 的值插值进设备像素。13x11 也存在输入采样 tap 的区域门控与部分有效权重。
- 下一步应先为 BackgroundAlpha 输入采样建立像素贡献 oracle（明确像素中心规则或面积覆盖规则），同时断言区域外不泄漏；不先修改最终输出恢复，不更改 expected pixels。
- 本轮未修改生产代码/测试期望；日志未报告 build/vet/full-suite/race/coverage。DEV-1075 继续 OPEN/P0。


## 2026-12-31 — DEV-1075 输入区域边界用例复测

- 日志 blob：`22fefe156d68c49b4bdce1a78f8d97163bfce821`（979 bytes）；测试前 main HEAD：`53931d542639c89d6997aaef566eb0074234cf72`。根目录仅有 `debug.log`。
- 执行命令：`go test -run '^(TestBackgroundRegionPreservesHalfOpenPixelCentersAfterAffineTransform|TestBackgroundRegionUsesOffsetDestinationPixelCenters)$' -count=1 -parallel=1 -v -timeout=180s .`，退出码 0；两个测试均 PASS，耗时约 0.044s。
- 结果范围：只验证 affine 半开区间像素中心及偏移目标像素中心；没有运行组合 filterRes 回归，也没有新增源 tap 面积覆盖 oracle。不能据此认定 DEV-1075 已修复。
- 源码复核：BackgroundAlpha filterRes 输入采样先门控目标采样中心，再按源设备像素中心筛选双线性 taps 并归一化有效权重。边界穿越像素应按中心归属还是面积覆盖贡献仍需独立规范/几何 oracle。
- 未修改生产代码/测试期望；日志未报告 build/vet/full-suite/race/coverage。DEV-1075 继续 OPEN/P0。


## 2026-12-31 — transformed nested SVG feImage dual-backdrop fixture correction

- **Latest user log:** repository-root `debug.log`, blob `3ca0bd2096e0d0a684d72016625c037f07bf98e1`; uploaded in commit `3b652e4604f58cee16ea2bb97d9f806b4498cb36`. The log ran the two-test command for `TestTransformedNestedSVGFeImageAlternatesBothBackdropInputsWithoutLeaking` and `TestTransformedNestedSVGFeImagePreservesOuterBackgroundSnapshot`; exit code 1.
- **Observed results:** the dual-backdrop test failed because the nested dual-background Filter did not affect output; the outer-snapshot preservation test passed.
- **Root cause in the test fixture:** the failing test defined `nested-target` and `inner-dual-background`, but the outer Filter did not contain an `feImage href="#nested-target"` primitive. The target was therefore never referenced/rendered; the failure did not establish a production rendering defect.
- **Correction committed:** `background_test.go` now makes the outer Filter render `nested-target` through `feImage` into `nested-fragment`, and feeds that result to the outer `feBlend`. The test continues to compare the nested-filter and control renders and checks that the transformed contribution does not leak outside the outer output.
- **Commit:** `827fd4fc429909e6c16c1604bdb05eaebdc31e34`.
- **Validation boundary:** this remote GitHub editing environment cannot execute Go 1.26 commands. The fixture correction is committed but **not runtime-verified**. Do not mark the regression passed until the exact focused command is run locally. No production code or expected pixel values were changed.
- **Next command:** `go test -run '^(TestTransformedNestedSVGFeImageAlternatesBothBackdropInputsWithoutLeaking|TestTransformedNestedSVGFeImagePreservesOuterBackgroundSnapshot)$' -count=1 -parallel=1 -v -timeout=180s .`.
- **Harness safety:** the uploaded log still includes `git checkout .`; remove this destructive command from future test scripts. Record pre-test `git status --short`, HEAD, and `go version`.


## 2026-12-31 — latest broad test log: nested feImage fixture passes; broad regressions remain

- **Log source:** repository-root `debug.log`, blob `bcb962823d249f1888e3ffd4faedd693771d291e`, committed in `b901a82edbc484925d52d914b963e3b316ad7774`. The log's pre-test checkout/pull sequence ends on source/documentation HEAD `a654b95122a81bed02d0f0bfb730f2c9b77c482d`; the subsequent commit changes only `debug.log`.
- **Focused nested SVG feImage tests:** `go test -run '^(TestTransformedNestedSVGFeImageAlternatesBothBackdropInputsWithoutLeaking|TestTransformedNestedSVGFeImagePreservesOuterBackgroundSnapshot)$' -count=1 -parallel=1 -v -timeout=180s .` exits 0; both tests PASS. This validates the corrected fixture for these two cases only.
- **Root package:** `go test . -count=1 -timeout=60s` exits 1 after 49.240s, with 710 top-level `--- FAIL: Test...` records. It does not time out.
- **All packages:** `go test ./... -count=1 -timeout=60s` exits 1 after 48.895s, also with 710 top-level failure records; `cmd/pngdiff` passes and `cmd/svg2image` has no test files.
- **Race:** `go test -race ./... -timeout=60s` exits 1 with 280 top-level failure records and a 60-second test timeout in `TestSVGFilterPointAndSpotLightingUseAlphaAsHeightNotRGB`. The stack is executing `svgFilterSpotLightFactor` from `filter_lighting_geometry.go`, called by `renderSVGFilterLightingLatticeInternal` in `filter_lighting_render.go`. Treat this as a race-run timeout/performance signal, not a race detector report.
- **Static/compile checks:** `go vet ./...` and `go build ./...` both exit 0.
- **Failure scope:** failures span Background/filterRes and nested feImage, ClipPath, CSS, nested SVG/use, Filter primitives (including lighting, ConvolveMatrix, DisplacementMap and DropShadow), and resource cleanup. The 710 records are not 710 independent root causes. The first BackgroundAlpha composed-affine regression still reports filterRes output (117,69,0,186) and anisotropic output (100,77,0,178), expected (128,64,0,192); DEV-1075 remains OPEN/P0. Lighting paint/alpha/region cases also fail in this run and require separate clustering.
- **Change boundary:** no production code or test assertions changed in this checkpoint. The two targeted nested-feImage passes do not imply package or suite success. No coverage, fuzz, benchmark, or SVG conformance run is present.
- **Next:** isolate the DEV-1075 BackgroundAlpha filterRes cases from the Lighting failure cluster. For the current P0 sampling investigation, run the two filterRes subtests without the device-raster control; keep expected pixels and region guards unchanged. Preserve pre-test status/HEAD/Go version in future logs and remove `git checkout .` from the harness.
- **Next command:** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/(filterRes-raster|anisotropic-fractional-filterRes)$' -count=1 -parallel=1 -timeout=180s .`.


## 2026-12-31 — DEV-1075 filterRes focused trace: region-center/tap-support mismatch

- **Log:** root `debug.log`, blob `c69c5b1b7433d6c8519fa9290f7a17c948030fcd` (1,495,609 bytes), log-only commit `66394c24c5cc4303084e8b22f658905c21a46a18`; tested source/docs parent HEAD `36d075f0003e6169b6f7947e653ab82a051b1564`.
- **Checks:** `go vet ./...` and `go build ./...` exit 0. Root `go test . -count=1 -timeout=60s` exits 1 after 48.454s with 710 top-level failure records. `go test ./... -count=1 -timeout=60s` exits 1 after 46.603s with the same 710 top-level failure records; `cmd/pngdiff` passes. `go test -race ./... -timeout=60s` exits 1 with 280 top-level failure records and a 60s timeout in `TestSVGFilterPointAndSpotLightingUseAlphaAsHeightNotRGB`, stack in SpotLight lattice evaluation; no race-detector data-race report is shown.
- **Focused P0 reproduction:** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/(filterRes-raster|anisotropic-fractional-filterRes)$' -count=1 -parallel=1 -timeout=180s .` exits 1 in 0.055s. The filterRes 8×8 pixel is RGBA (117,69,0,186), expected (128,64,0,192); 13×11 is (100,77,0,178), expected (128,64,0,192). Both subtests fail; the device-raster control was not selected by this command.
- **New trace evidence:** in the 8×8 mapping, filter-raster sample (2,2) maps to device (3.25,3.5), whose transformed region-local coordinate is (1.75,1.75): the sample center passes `backgroundPointInRegion`. But its bilinear source taps (2,3) and (3,3) both fail `backgroundPixelInRegion`; `weightSum` remains zero and the Background resampler leaves that filter-raster pixel transparent. Neighboring raster samples have only partial eligible tap support. The later `background-output-resample` interpolates these transparent/partial filter results into device pixel (4,1), reducing the red contribution (e.g. 0x75 instead of 0x80).
- **Current diagnosis:** the first concrete divergence is a mismatch between continuous filter-raster sample-center eligibility and the discrete device-pixel-center support retained in the captured Background surface. A point can be inside the transformed enable-background region while every device-pixel tap available to reconstruct it is excluded. The trace proves this missing-support path; it does not yet prove which standards-correct remedy is appropriate (e.g. region-intersection coverage during capture, a more faithful geometric resampling path, or another representation). Do not simply remove tap guards, copy outside-scope content, normalize an empty tap set, or alter expected pixels without an independent boundary oracle.
- **Scope:** Lighting failures remain a separate cluster. The broad run still has numerous ClipPath/CSS/Filter/Pattern/feImage failures. Failure-record counts are not independent root-cause counts. No coverage, fuzz, benchmark, or conformance run appears in this log.
- **Change boundary:** no production code or test assertions changed. DEV-1075 remains OPEN/P0 pending a semantics-preserving fix and focused verification.
- **Next:** compare the device-raster control against the 8×8 case and add a minimal geometric fixture/oracle that records both (a) whether the filter sample center is inside the affine region and (b) whether each source pixel cell intersects it. Use that to decide the source capture support policy before changing `resampleBackgroundFilterSurfaceToRaster`.
- **Next command:** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/(device-raster|filterRes-raster)$' -count=1 -parallel=1 -v -timeout=180s .`.


## 2026-12-31 — DEV-1075 最新 debug.log 复核（main HEAD 2419888）

- **仓库状态来源：** GitHub `main` 当前 HEAD 为 `241988838c79ff7cdcff2b6defd5220aece91fa7`（提交信息 `debug test`），父提交为 `5e5bdc4651ad3328838845db0277552ce8ff2ff7`；根目录 `debug.log` blob 为 `20f37bba00c8aec0fc55407cbaddda78ed51b913`。日志显示测试前执行了 `git checkout .` 和 `git pull`，未记录测试前工作区状态、Go 版本或明确的测试源码 HEAD。
- **第一次命令：** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -timeout=180s .`，退出码 1，用时约 0.127s。device-raster 未列为失败；filterRes-raster 实际像素为 `RGBA(117,69,0,186)`，期望 `RGBA(128,64,0,192)`；anisotropic-fractional-filterRes 实际为 `RGBA(100,77,0,178)`，期望 `RGBA(128,64,0,192)`。
- **第二次命令：** `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestBackgroundRegionUsesComposedRotationAndShearMapping|TestBackgroundAlphaFilterRegionAndPostFilterClipComposeIndependently)$' -count=1 -parallel=1 -timeout=180s .`，退出码 1，用时约 0.134s；仍由上述两个 filterRes 子测试失败。日志没有单独列出另外两个测试的失败，但不能仅凭合并输出把它们登记为独立 PASS。
- **源码证据：** `filter.go:9680` 的 `resampleBackgroundFilterSurfaceToRaster` 先按连续 filterRes 样本中心调用 `backgroundPointInRegion`，再按设备像素中心调用 `backgroundPixelInRegion` 过滤双线性 taps，并对保留权重归一化。当前日志中 8×8 样本中心在区域内，但两个正权重 tap 均被中心门控排除，导致该 BackgroundAlpha raster cell 透明；13×11 案例存在部分 tap 支持。该证据确认采样支持域不一致，尚不能单独决定规范正确的覆盖模型。
- **验证边界：** 本轮是对用户提交的日志进行复核，远程 GitHub 编辑环境没有运行 Go 命令。日志未报告 build、vet、全量测试、race、coverage、fuzz、benchmark 或独立渲染器对照；这些均为未执行/未知，不能推断通过。
- **结论：** DEV-1075 继续 OPEN/P0。没有修改生产代码、测试或像素期望。不得删除区域保护、无条件归一化空 tap 集合或修改预期像素。
- **Harness 安全：** 日志再次包含 `git checkout .`，该命令可能覆盖用户已有的 tracked 修改；后续测试脚本必须移除。每轮记录测试前 `git status --short`、HEAD、分支和 `go version`，但不得用破坏性命令清理工作区。
- **下一步：** 先对照 device-raster 与 8×8 filterRes，建立独立几何 oracle，明确变换后 enable-background 区域与源设备像素单元的相交关系；分别断言采样中心归属、源像素单元覆盖和区域外不泄漏，再决定生产采样策略。保持 feComposite 公式和现有像素期望不变。

**下一条定向命令：**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/(device-raster|filterRes-raster)$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-31 — DEV-1075 复测：8×8 与 13×11 filterRes 均失败

- **日志：** main 根目录唯一匹配的诊断文件为 `debug.log`，blob SHA `969f750a1f1b8aacf911bec220c3b489e0fac201`（26,863 bytes）。日志提交 HEAD 为 `329247437a3ca4644c8fa99a9fcb7ddac846d445`，父提交（本轮被测源码）为 `c6633ddb512ec0a89aadd1f07b9d8ceeb8f5f5f8`。
- **第一次命令：** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/(device-raster|filterRes-raster)$' -count=1 -parallel=1 -v -timeout=180s .`，退出码 1。device-raster PASS；filterRes-raster FAIL，实际 `RGBA(117,69,0,186)`，期望 `RGBA(128,64,0,192)`。该正则没有选择 anisotropic 子测试。
- **第二次命令：** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -timeout=180s .`，退出码 1。device-raster PASS；filterRes-raster FAIL，实际 `RGBA(117,69,0,186)`；anisotropic-fractional-filterRes FAIL，实际 `RGBA(100,77,0,178)`；两者期望均为 `RGBA(128,64,0,192)`。
- **8×8 采样证据：** filterRes 样本 (2,2) 的设备坐标为 (3.25,3.5)，变换区域局部坐标 (1.75,1.75)，样本中心在区域内；两个源 tap (2,3)、(3,3) 的权重分别为 0.25、0.75，但均被像素中心区域门控排除，`weightSum=0`。Background raster 对应样本透明，最终输出重采样把该透明 tap 混入设备像素 (4,1)，得到红色/alpha 0x75 而不是 0x80。
- **13×11 采样证据：** filterRes 样本 (2,2) 的设备坐标为 (4.272727,1.034965)，区域局部坐标 (0.307692,0.727273)，样本中心在区域内。源 tap (3,0) 权重 0.105690 在区域外，其余三个 tap 合计权重 0.894310；重采样得到 BackgroundAlpha alpha 0x80。后续 composite 及输出重采样中仍有透明/部分覆盖样本，设备像素 (4,1) 最终得到 `RGBA(100,77,0,178)`。因此各向异性案例是部分 tap 支持不足与后续重建共同造成的衰减，不是 8×8 的全零 tap 情况。
- **根因边界：** 两个 filterRes 案例都显示连续样本中心通过区域门控，但源像素中心 tap 受到区域门控后，采样支持不完整；8×8 出现零支持，13×11 出现部分支持。证据仍不足以决定应按像素单元面积相交、覆盖率积分或其他重建模型处理。不要移除区域外保护、无条件归一化空集合、改变 feComposite 公式或修改 expected pixels。
- **测试源码检查：** `background_test.go` 中三种 raster 模式共用同一 SVG fixture 和同一像素断言；设备 raster 通过而两个 filterRes 失败，说明差异与显式 filterRes 重采样路径相关。当前 `filter.go` 实现仍按连续采样中心门控目标，再按源设备像素中心过滤双线性 taps。
- **验证边界：** 以上均为用户日志结果；远程 GitHub 环境没有运行 Go。日志没有提供 build、vet、全量测试、race、coverage、fuzz 或 benchmark 结果；不得推断通过。日志仍执行 `git checkout .`，后续 harness 必须移除该破坏性步骤，并在任何操作前记录工作区状态。
- **结论：** DEV-1075 保持 OPEN/P0。没有生产代码或测试断言修改；没有新增 PASS（除本轮 device-raster 控制）。下一步建立独立的像素单元/变换区域几何 oracle，分别覆盖全无 tap、部分 tap 和完整 tap 支持，再决定采样模型。

**下一条定向命令：**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -timeout=180s .
```


## 2026-12-31 — DEV-1075 最新完整 trace 复核（测试源码 HEAD 5f3f739）

- **日志来源：** 根目录唯一匹配的 `debug*.log` 是 `debug.log`，blob SHA `9e72d8f7439dfd2efe9e352c7af3bcbd076001de`（17,066 bytes）。日志提交 HEAD 为 `c7aab47cf90ddff7b93a35e0ad56e2040ef398da`，父提交/本轮测试源码 HEAD 为 `5f3f7399ca6d65e618ef39fac12c1285d32472a5`。
- **执行命令：** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -timeout=180s .`，退出码 1，包测试耗时约 0.089s。
- **结果：** device-raster 没有失败记录；filterRes-raster FAIL，实际像素 `RGBA(117,69,0,186)`，期望 `RGBA(128,64,0,192)`；anisotropic-fractional-filterRes FAIL，实际 `RGBA(100,77,0,178)`，期望相同。两个 filterRes 子测试均在同一断言失败（`background_test.go:262`）。
- **8×8 输入重建 trace：** raster sample (2,2) 的设备坐标 (3.25,3.5)，变换区域局部坐标 (1.75,1.75)，中心门控通过；源 tap (2,3) 和 (3,3) 的权重分别 0.25、0.75，但两者都不在捕获区域，输入 Background raster cell 因 `weightSum=0` 保持透明。feComposite 输出 raster 的 (2,2) 因此为透明。设备输出 (4,1) 的输出重建权重为 0.416667、0.416667、0.083333、0.083333，最后一个 tap 透明，最终恢复值为 `RGBA(117,0,0,117)`；再与原有半透明绿色 backdrop 合成，得到测试观察值 `RGBA(117,69,0,186)`。
- **13×11 输入重建 trace：** raster sample (2,2) 设备坐标 (4.272727,1.034965)，区域局部坐标 (0.307692,0.727273)，中心门控通过。源 tap (3,0) 权重 0.105690 被排除，另外三个 tap 权重合计 0.894310；BackgroundAlpha alpha 为 0x80。feComposite 输出 raster (2,2) 为 `RGBA(122,0,0,122)`，而 (3,2) 为 `RGBA(128,0,0,128)`。设备输出 (4,1) 的重建权重为 0.052083、0.156250、0.197917、0.593750；前两个 tap 透明，最终恢复值为 `RGBA(100,0,0,100)`，与绿色 backdrop 合成后为 `RGBA(100,77,0,178)`。
- **源码交叉核对：** 当前 `resampleBackgroundFilterSurfaceToRaster` 仍先按连续目标样本中心调用 `backgroundPointInRegion`，再按设备源像素中心调用 `backgroundPixelInRegion` 排除双线性 tap，并将剩余权重归一化。输出恢复的透明 tap 来自此前输入重建/feComposite 的透明 raster cell；本轮证据没有证明应通过输出阶段删除 tap 权重来修复。
- **诊断结论：** 8×8 的零有效输入支持导致一个完全透明的 filter raster cell；13×11 的部分有效输入支持与后续输出重建中的两个透明 tap 共同造成衰减。两条路径均支持“输入区域边界上的离散源像素中心门控与连续 filterRes 重建支持不一致”这一诊断，但仍未证明正确的像素单元覆盖/采样模型。不可把所有问题简单归因于输出重采样。
- **验证边界：** 这是用户本地日志证据，远程编辑环境未执行 Go。日志没有 build、vet、全量测试、race、coverage、fuzz、benchmark 或参考渲染器结果。device-raster 仅可记录为本命令未失败，不提升 SVG 规范覆盖状态。
- **Harness 安全：** 日志开头仍运行 `git checkout .` 和 `git pull`。虽然 checkout 显示 0 paths，仍必须从后续脚本移除；测试前先记录 `git status --short`、branch、HEAD、`go version`，禁止以清理工作区为由覆盖修改。
- **结论/下一步：** DEV-1075 保持 OPEN/P0；本轮没有修改生产代码、测试或像素期望。下一步仍是独立几何 oracle：对仿射变换后的矩形区域与设备像素单元做精确多边形裁剪/面积计算，分别断言中心在内但像素单元部分覆盖、中心在外但像素单元相交、仅边界接触（零面积）和完全在外；随后再明确 source capture 与 filterRes 重建的贡献语义。不得先改输出 tap 权重或取消区域外保护。

**下一条定向命令：**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-31 — DEV-1075 再次完整复测（debug.log blob 7b877cc）

- **日志来源：** 根目录唯一诊断文件 `debug.log`，blob SHA `7b877ccbf098bc7236971295d93272ae060a97f9`（34,199 bytes）。日志提交 HEAD `806a706db24b57a40022e1e2aa40299323aae312`，父提交/本轮被测源码 HEAD `3e3b063e0a26352373168a06ba276f0edfe99986`。
- **第一次执行：** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -timeout=180s .`，退出码 1，包耗时约 0.134s。
- **第二次执行：** 同一测试加 `-v`，退出码 1，包耗时约 0.149s；显式确认 `device-raster` PASS，`filterRes-raster` FAIL，`anisotropic-fractional-filterRes` FAIL。
- **像素结果：** 8×8 filterRes 实际 `RGBA(117,69,0,186)`，期望 `RGBA(128,64,0,192)`；13×11 anisotropic filterRes 实际 `RGBA(100,77,0,178)`，期望相同。两项均失败于 `background_test.go:262`。
- **trace 复核：** 8×8 raster sample (2,2) 的连续中心在变换区域内，但两个正权重源 tap (2,3)/(3,3)（0.25/0.75）均被源像素中心区域门控排除，Background 输入 raster cell 透明；输出恢复红色值为 0x75。13×11 sample (2,2) 排除 tap 权重 0.105690，保留权重 0.894310；feComposite 相关 cell 输出 0x7a/0x80，最终输出重建值为 0x64。实际最终像素与此前完整 trace 一致。
- **结论：** 本轮是同一失败的可重复复测，并首次由 verbose 输出明确列出 device-raster PASS。没有新增采样模型证据，也没有证明像素单元面积覆盖就是规范要求。DEV-1075 继续 OPEN/P0；不修改生产代码、测试断言或期望像素。
- **验证边界：** 以上来自用户本地日志；远程环境没有运行 Go。没有 build、vet、全量测试、race、coverage、fuzz、benchmark 或参考渲染器结果。
- **Harness 风险：** 日志仍在测试前执行 `git checkout .` 和 `git pull`。即使本次 checkout 显示 0 paths，仍应移除破坏性 checkout；在测试前记录 status、branch、HEAD、Go version。
- **下一步：** 不再重复仅跑同一集成测试来寻找新根因。应在 `background_test.go` 增加独立的仿射矩形/设备像素单元多边形裁剪 oracle，覆盖中心内部分覆盖、中心外部分相交、零面积边界接触、完全外部；先验证 oracle，再决定采样语义。

**下一条定向命令：**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-31 — DEV-1075 最新复测与几何 oracle 边界补强

- **日志：** 根目录 `debug.log` blob SHA `a63bb20b38210024f160969072c1335d9605eef2`，日志提交 HEAD `f70e2cdc2d6f2831f577fca7959c3b418dca0ab3`，父提交/本轮被测源码 HEAD `9ab21411cae9ec730210284e7c17c8e607e462d8`。
- **命令：** `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .`，退出码 1，包耗时约 0.093s。
- **结果：** device-raster PASS；8×8 filterRes FAIL，实际 `RGBA(117,69,0,186)`；13×11 anisotropic filterRes FAIL，实际 `RGBA(100,77,0,178)`；期望均为 `RGBA(128,64,0,192)`。与前两轮一致，未发现像素回归或新采样行为。
- **几何 oracle 复核：** 被测源码已包含独立 test-local polygon clip + shoelace area oracle（`backgroundTestClipPolygon` / `backgroundTestAffinePixelCoverage`），但本轮日志只执行了集成测试，不能据此声称 oracle 测试通过。
- **本轮测试源码补强：** 增加仅边界线接触的零面积用例；增加平移 0.1 后“像素中心在区域外、像素单元仍有正面积相交”的独立子测试，解析几何预期面积为 0.405。没有改变生产代码或集成像素断言。该新增测试尚未由用户本地 Go 执行。
- **验证边界：** 本轮日志只证明上述单个集成测试的子测试结果；build、vet、全量测试、race、coverage、fuzz、benchmark、参考渲染器均未知。
- **Harness 风险：** 日志仍执行 `git checkout .` 和 `git pull`。后续 harness 必须移除 `git checkout .`，并在 pull 前后保护/检查工作区状态。

**下一条定向命令：**

```bash
go test -run '^TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap$' -count=1 -parallel=1 -v -timeout=180s .
```


## 2026-12-31 — DEV-1075 独立几何 oracle 首次通过

- **日志：** 根目录 `debug.log` blob SHA `f480f07510cfbd9b0fddfed2cd007c0deaef2189`（2,229 bytes）；日志提交 HEAD `2c61ba108e96d2be5303722c0c3118e1340b5b09`；父提交/被测源码 HEAD `00c7f4f784907014366a9991440db2db4e4b68df`。
- **命令：** `go test -run '^TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap$' -count=1 -parallel=1 -v -timeout=180s .`，退出码 0，包耗时 0.901s。
- **结果：** oracle 的七个子用例全部 PASS：左半覆盖、内部完整覆盖、下部完整覆盖、右半覆盖、点接触零面积、边接触零面积、中心在外但像素单元正面积相交（面积 0.405）。
- **结论：** test-local polygon clipping + shoelace area oracle 的这些几何断言已由本轮日志验证。该结果只验证几何 oracle 本身，不证明 SVG Background/filterRes 应采用面积覆盖，也不证明 DEV-1075 集成缺陷已修复。
- **后续：** 保持生产采样逻辑不变；下一步将真实 filterRes sample/tap 的坐标与独立几何 oracle 关联，分别检查连续采样中心、双线性 tap 中心和像素单元相交关系，再依据规范确定允许的采样模型。
- **验证边界：** 本轮只执行上述单个测试。build、vet、全量测试、race、coverage、fuzz、benchmark 和参考渲染器验证均未知。日志仍执行 `git checkout .` 与 `git pull`，需移除破坏性 checkout 并保护工作区。

**下一条定向命令：**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```

## 2026-12-31 — DEV-1075 将失败的实际 filterRes taps 接入几何 oracle

- 日志：根目录 debug.log blob SHA `7d7e3f021bd649a1f2b1e7eb492e11058f4c42a8`（19,251 bytes）；日志提交 HEAD `c6e790c8cb2521628fd5c82fc3c8b5633b1fa10a`；被测源码 HEAD `67e2e471aac39b6de8c25d4b481ee371f7be6db2`。
- 测试结果：`TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap` 七个子用例 PASS；集成测试 device-raster PASS、8×8 filterRes FAIL（`RGBA(117,69,0,186)`）、13×11 anisotropic filterRes FAIL（`RGBA(100,77,0,178)`）。
- 新增 oracle 输入：根据 8×8 日志在 raster (2,2) 处的实际两个正权重源 tap，加入设备像素单元 `[2,3]×[3,4]` 与 `[3,4]×[3,4]` 的独立交叠断言。前者只接触边界、面积为 0；后者交叠面积为 0.5，尽管像素中心恰在半开区域边界上。
- 解释边界：这直接验证中心门控会排除一个具有正面积区域交叠的 tap，但尚不能证明 SVG 规范要求保留该 tap，也不能直接推导最终像素应使用面积权重。生产代码和集成断言未改。
- 待执行：新增两个 tap 子用例尚未由本轮日志执行。先运行 oracle，再依据 SVG filter/background 规范确认边界样本重建语义。
- Harness：日志仍执行 `git checkout .` 和 `git pull`；必须去掉可能覆盖工作区的 checkout，并显式保护本地改动。

**下一条定向命令：**

```bash
go test -run '^TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap$' -count=1 -parallel=1 -v -timeout=180s .
```

## 2026-12-31 — DEV-1075 实际 filterRes tap 几何 oracle 扩展通过，集成缺陷仍复现

- 日志：根目录 `debug.log` blob SHA `a6a3ccba4ea85248c46af72423762299c7e01cce`（19,719 bytes）；日志提交 HEAD `55b82d47763869741de59d031999b0da5b0afc1b`；被测源码 HEAD `9e7129d6dff4d97aa0d004a182ce5b1f0ca297c2`。
- oracle 命令 `go test -run '^TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap$' -count=1 -parallel=1 -v -timeout=180s .` 退出码 0，包耗时 0.946s；九个子用例全部 PASS，包括新增的真实 tap 单元：`filterres-tap-2-3-edge-only`（零面积）和 `filterres-tap-3-3-half-overlap`（交叠面积 0.5）。
- 集成命令 `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .` 退出码 1：device-raster PASS；8×8 filterRes FAIL，实际 `RGBA(117,69,0,186)`；13×11 anisotropic fractional filterRes FAIL，实际 `RGBA(100,77,0,178)`；期望均为 `RGBA(128,64,0,192)`。
- 新证据确认独立几何 oracle 与日志中的 tap 坐标相符，但不确立规范应以面积覆盖替代双线性 tap 中心门控。当前失败仍可能涉及采样区域定义、filterRes 输入重采样及输出重采样的组合；不得仅凭这两个几何面积断言修改生产算法。
- DEV-1075 保持 OPEN/P0；生产代码、集成像素期望和 SVG_COVERAGE 均未更改。本轮没有运行 build、vet、全量测试、race 或 coverage。
- Harness 仍执行 `git checkout .`；需移除该步骤，避免破坏本地工作区修改。

**下一条定向命令：**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```

## 2026-12-31 — DEV-1075 重复复现并确认输出重采样参与误差

- 日志：根目录 `debug.log` blob SHA `029efdda3de156da7629b1715428c4bc86360642`（19,682 bytes）；日志提交 HEAD `0139f10ce65c39ad91b1e72767d637b6edc8ec9c`；被测源码 HEAD `628d9d7f3f4ae8294aac6b195c45ab536175fd56`。
- 独立几何 oracle 九个子用例全部 PASS，退出码 0，包耗时 0.065s。
- 集成测试退出码 1：device-raster PASS；8×8 filterRes 得到 `RGBA(117,69,0,186)`；13×11 anisotropic fractional filterRes 得到 `RGBA(100,77,0,178)`；两者期望均为 `RGBA(128,64,0,192)`。
- 新的诊断重点：8×8 情况下，BackgroundAlpha 输入在 filterRes raster (2,2) 的两个非零双线性 tap (2,3)/(3,3) 均被区域门控排除；随后输出重采样在 device (4,1) 使用 raster taps (1,1),(2,1),(1,2),(2,2)，权重分别为 0.416667、0.416667、0.083333、0.083333，输出红色/alpha 通道为 0x75。故当前像素误差至少经过输入区域门控和输出重采样两个阶段传播，不能仅归因于输入端 tap 门控。
- 生产实现中，输入端 `resampleBackgroundFilterSurfaceToRaster` 对 filterRes sample center 做区域门控、再按 tap 中心做门控并归一化权重；输出端按设备像素中心映射到 raster 并调用双线性采样。后续应分别用受控源栅格验证输出重采样，避免把输入端问题和输出端问题混为一谈。
- DEV-1075 仍 OPEN/P0。未改生产代码、测试期望或 SVG_COVERAGE；本轮未运行 build、vet、全量测试、race 或 coverage。
- Harness 仍执行 `git checkout .`；必须移除该步骤以免覆盖本地未提交修改。

**下一条定向命令：**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## Latest local run: DEV-1075 composed-affine Background / filterRes (2026-12-31)

- Evidence file: repository-root `debug.log` (blob `a9411e3317e9657a405e9d3ccaee62aae54ebf95`), recorded against the `debug test` commit `46ae2117f4dc03accb4a6071c209157ec62099db`.
- `go vet`: exit 0.
- Focused test command: `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -v -timeout=180s .`; exit 1.
- Both `device-raster` controls pass. Both explicit filterRes variants (`8 8` and `13 11`) fail in both BackgroundAlpha and BackgroundImage cases. The alpha pixel expected `{128,64,0,192}` but was `{100,77,0,178}`. BackgroundImage expected opaque black but was non-black (8×8: `{0,21,5,255}`; 13×11: `{0,53,12,255}`).
- Trace shows affine device-to-filterRes reconstruction discarding bilinear taps whose device pixel centers lie outside the transformed enable-background region, even when the filterRes sample center is inside. Some boundary-adjacent samples have reduced or zero eligible support; subsequent output resampling mixes those values into the tested device pixel.
- Diagnosis is provisional. Preserve the region-boundary isolation invariant; do not remove tap filtering or loosen expected pixels without a direct regression proving no cross-boundary backdrop leakage. Next add a focused sampler-level regression for in-region centers with partial/empty eligible tap support, determine the correct reconstruction model, then test neighboring affine and axis-aligned cases.
- Full suite, build, race, coverage, fuzz, benchmark, Go version, and independent renderer comparison were not run / are not established by this log.


## Latest root debug.log — DEV-1075 input/output resampling trace (2026-12-31)

- Latest main HEAD: 3b54011c77df0ff555dcaf09550865e0c8ad8fb6; root debug.log blob SHA: 9b0ce7c155b3d104863ec8922eafc3e45f769be4.
- Recorded go vet exited 0. Focused command go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s . exited 1.
- Device-raster controls pass. Both 8×8 and 13×11 filterRes variants fail for BackgroundAlpha and BackgroundImage. Alpha actual values are RGBA(117,69,0,186) and RGBA(100,77,0,178), expected RGBA(128,64,0,192). BackgroundImage actual values are RGBA(0,21,5,255) and RGBA(0,53,12,255), expected opaque black.
- New output trace: for 8×8, device (4,1) maps to raster (2,1.666667), samples at (1.5,1.166667), and mixes taps (1,1),(2,1),(1,2),(2,2) with weights 0.416667, 0.416667, 0.083333, 0.083333. The last tap is transparent in the alpha case and carries green in the BackgroundImage case; output becomes RGBA(117,0,0,117) for the alpha-filter result and RGBA(0,21,5,255) for BackgroundImage. For 13×11, the corresponding output samples also mix edge-adjacent values, producing the logged non-black result.
- The evidence now confirms both stages matter: Background input resampling gates source taps by pixel-center region membership, while completed filterRes output is reconstructed with bilinear sampling. The output function's primitive-region rectangle is not the same thing as the transformed enable-background polygon. Do not infer that adding an output AABB check solves the scope-boundary issue.
- Next: add direct sampler tests using a controlled filterRes raster and independently assert input sampling, output sampling, and scope-edge behavior. Preserve existing region isolation assertions; do not loosen expected pixels or change production semantics without standards evidence.
- Only the recorded vet and focused test results are established. Full suite/build/race/coverage/fuzz/benchmark and independent-renderer comparison are not established. DEV-1075 remains OPEN/P0.

**Next targeted command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — DEV-1075 detailed tap membership (2026-12-31)

- Latest log blob: `b87bcfba8f8c2835b1fd55edcaee218bce9d31f7`; log-producing commit: `c60fb7f4421ed78505dbaedd7f5ec78f9e7a3748`.
- Recorded `go vet` exited 0. The focused BackgroundAlpha/BackgroundImage command exited 1. Both device-raster controls pass; both filterRes variants (8×8 and 13×11) fail.
- Input trace: `resampleBackgroundFilterSurfaceToRaster` (`background-resample`) gates source taps by region membership and renormalizes surviving weights. For 8×8, examples include surviving weight sums 0.75 and 0.375; one in-region filterRes sample has all positive-weight taps rejected. For 13×11, a sample retains weight sum 0.894310 after one tap is rejected.
- Output trace: device (4,1) for 8×8 maps to raster (2,1.666667), then combines four taps with weights 0.416667, 0.416667, 0.083333, 0.083333. The last tap is transparent in the Alpha case; the BackgroundImage output includes green contamination. The 13×11 reconstruction similarly combines edge-adjacent values.
- Observed pixels: Alpha 8×8 `RGBA(117,69,0,186)`; 13×11 `RGBA(100,77,0,178)`; expected `RGBA(128,64,0,192)`. BackgroundImage 8×8 `RGBA(0,21,5,255)`; 13×11 `RGBA(0,53,12,255)`; expected opaque black. Device-raster controls pass.
- Interpretation: the new trace strengthens the two-stage candidate diagnosis (input tap gating/renormalization plus output filterRes reconstruction). It does not establish the normative reconstruction model. Do not replace center gating with area coverage, remove gating, alter expected pixels, or add only an AABB guard without a direct scope-isolation regression and standards basis.
- Only the recorded vet and focused test outcomes are established. No full-suite/build/race/coverage/fuzz/benchmark or independent-renderer result is established. DEV-1075 remains OPEN/P0.

**Next targeted command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — DEV-1075 repeated failure, unchanged source (2026-12-31)

- Latest main HEAD `92fddcab09b145aa6183260ac787caefd59088c8`; root log blob SHA `d3673ebcecad5cc45d7618fa0b7ad5c345f670fe`. The only commit change since the prior checkpoint is `debug.log`; no source or test file changed.
- Recorded `go vet` exit 0. The focused composed-affine BackgroundAlpha/BackgroundImage command exits 1. Device-raster controls pass; both 8×8 and 13×11 filterRes variants fail for both tests.
- Alpha actual pixels: 8×8 `RGBA(117,69,0,186)`, 13×11 `RGBA(100,77,0,178)`; expected `RGBA(128,64,0,192)`. BackgroundImage actual pixels: 8×8 `RGBA(0,21,5,255)`, 13×11 `RGBA(0,53,12,255)`; expected opaque black.
- Input trace for 8×8 shows Background resample surviving tap-weight sums 0.75, 0.375, and 0.75 for three samples; raster (2,2) has both positive-weight taps (0.25 and 0.75) rejected. For 13×11 raster (2,2), the 0.105690 tap is rejected and the surviving weight sum is 0.894310.
- Output trace for 8×8 device (4,1) combines four taps with weights 0.416667, 0.416667, 0.083333, and 0.083333; the last Alpha tap is transparent. For 13×11, output tap weights are 0.052083, 0.156250, 0.197917, and 0.593750. The BackgroundImage traces show non-black green/blue edge values entering the output reconstruction.
- This repeated run reinforces the two-stage implementation diagnosis: Background input tap gating/renormalization creates partially or wholly unsupported raster samples, then output reconstruction mixes those samples into the device pixel. It does not establish a normative replacement sampling model. Preserve region isolation; do not relax expected pixels or change production rules based solely on this trace.
- `go vet` and the focused test are the only established checks. Full suite, build, race, coverage, fuzz, benchmark, and independent renderer comparison remain unverified. DEV-1075 remains OPEN/P0.

**Next targeted command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — DEV-1075 feComposite in trace (2026-12-31)

- Latest main HEAD `87277f840e12c0f76e1d144be0d8eaf8c9b87dd2`; root `debug.log` blob `f8af9371da51f68372015c074dbb9c1008f3191a`. The commit since the prior checkpoint changes only `debug.log`; no implementation or test source changed.
- Recorded `go vet` exit 0. The focused composed-affine BackgroundAlpha/BackgroundImage test command exits 1. Both device-raster controls pass; both 8×8 and 13×11 filterRes variants fail.
- New `feComposite operator="in"` trace: in the 8×8 BackgroundAlpha path, the composite output samples include premultiplied red/alpha values 128, 128, 121, and 0. The device (4,1) output reconstruction then combines four taps at weights 0.416667, 0.416667, 0.083333, and 0.083333, producing red/alpha 117. This shows the composite output raster already contains distinct boundary samples and the final reconstruction mixes them. The Background input trace also continues to show region-based source-tap exclusion and incomplete surviving weight sums.
- Refined diagnosis: the likely error chain is Background input region sampling → partially/unsupported filterRes input samples → primitive output (including feComposite in) → raster-to-device reconstruction. The trace does not show that feComposite's operator arithmetic is itself incorrect, nor does it establish the normative filterRes reconstruction rule.
- Preserve existing expected pixels and region-isolation assertions. Do not treat a passing `go vet` as a runtime pass. DEV-1075 remains OPEN/P0; full suite/build/race/coverage/fuzz/benchmark and independent-renderer comparison remain unverified. No local Go execution was performed in the remote editing environment.

**Next targeted command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — filterRes edge support evidence (2026-12-31)

- Latest main HEAD `dabb3e9c611abac42c96c10fe4255c0f84eb14f0`; root `debug.log` blob `c76edffa37d378abd0336d8614344f96358ad09a`. Since the previous documentation checkpoint, only `debug.log` changed (+10/-3); no production or test source changed.
- Recorded `go vet` exit 0; focused test command exit 1. Device-raster controls pass. Both 8×8 and 13×11 filterRes variants fail for BackgroundAlpha and BackgroundImage.
- In the 8×8 Alpha trace, Background input tap support sums are 0.75 at raster (1,1), 0.375 at (2,1), and 0.75 at (1,2); both positive taps for (2,2) are excluded by the region and the raster sample becomes transparent. The subsequent feComposite `in` output samples have alpha 128, 128, 121, and 0. Device (4,1) reconstruction weights 0.416667, 0.416667, 0.083333, and 0.083333 produce alpha 117.
- This is stronger evidence that the issue is the support/eligibility of Background source taps when constructing filterRes samples, followed by reconstruction that mixes partially supported or transparent samples. It does not indicate an error in the feComposite `in` formula: the primitive output follows the sampled second-input alpha. The 13×11 trace also excludes an in-region sample's source tap with weight 0.105690. BackgroundImage output remains contaminated by non-target edge colors.
- Actual Alpha pixels remain `RGBA(117,69,0,186)` (8×8) and `RGBA(100,77,0,178)` (13×11), expected `RGBA(128,64,0,192)`. BackgroundImage is `RGBA(0,21,5,255)` and `RGBA(0,53,12,255)`, expected opaque black. DEV-1075 remains OPEN/P0.
- Next investigation: verify coordinate mapping and tap support at the enable-background boundary for each filterRes sample, using isolated sampler tests before changing production behavior. Do not change feComposite arithmetic, weaken expected pixels, or assume an area-coverage rule without normative evidence. The remote editing environment did not run Go locally.

**Next targeted command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — repeated DEV-1075 failure (2026-12-31)

- Latest main HEAD: `d895de860fccc72eb23c7f308c610dda8f3d175a`; root log blob: `b556ae8babf8a3e1539e2e5a313aac4327b27c8b`. The commit changed the diagnostic log only; production and test sources were unchanged.
- Recorded commands (both exit 1):
  - `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage|TestBackgroundRegionPreservesHalfOpenPixelCentersAfterAffineTransform)$' -count=1 -parallel=1 -v -timeout=180s .`
  - `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .`
- Both tests' device-raster controls pass. Both 8×8 and 13×11 filterRes variants fail for BackgroundAlpha and BackgroundImage. Actual/expected pixels: Alpha `RGBA(117,69,0,186)` / `RGBA(128,64,0,192)` and `RGBA(100,77,0,178)` / `RGBA(128,64,0,192)`; BackgroundImage `RGBA(0,21,5,255)` / opaque black and `RGBA(0,53,12,255)` / opaque black.
- Trace evidence shows input Background tap filtering can leave partial or zero support; primitive outputs then contain edge samples that are mixed during filterRes-to-device reconstruction. The trace does not establish the normative reconstruction rule or show that feComposite arithmetic itself is defective.
- No local Go command was executed by the remote inspection environment. Build, vet, full suite, race, coverage, fuzz, benchmark, and independent-renderer checks are not established by this log. DEV-1075 remains OPEN/P0.

**Next targeted command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — DEV-1075 BackgroundAlpha input tap support (2026-12-31)

- Log capture main HEAD: `8da0170ea0eba0dd0e0f352066fc2e33f29e184e`; root `debug.log` blob SHA: `acb788cc34ad95af9877b45e29b3838a4072bf4b` (16,979 bytes). The log-producing commit changed only `debug.log`; no production or test source changed.
- Recorded `git checkout .`, `git pull`, `go build`, and `go vet` all exited 0. The only focused Go test actually recorded was `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -timeout=180s .`; it exited 1. Device-raster was not listed as failing; 8×8 filterRes actual pixel was `RGBA(117,69,0,186)` and 13×11 was `RGBA(100,77,0,178)`, both expected `RGBA(128,64,0,192)`. This log does not include a BackgroundImage run.
- 8×8 input trace: raster sample (2,2) maps to device (3.25,3.5), region-local (1.75,1.75), so its sample center passes the transformed half-open Background region. Its two positive-weight source taps (2,3) and (3,3), weights 0.25 and 0.75, both fail source pixel-center region membership; the resulting filterRes input sample remains transparent. Other logged input samples retain support sums 0.75, 0.375, and 0.75 after tap rejection and renormalization.
- Output trace for device (4,1) maps to raster (2,1.666667), then bilinearly combines taps at weights 0.416667, 0.416667, 0.083333, and 0.083333. The final tap is transparent in this Alpha path; reconstructed red/alpha is 117. The 13×11 output weights are 0.052083, 0.156250, 0.197917, and 0.593750; its integrated pixel remains below the expected red/alpha and final source-over result.
- Diagnosis: input tap eligibility can produce partially or wholly unsupported filterRes samples even when the filterRes sample center itself is in the Background region; output reconstruction then mixes those samples into device pixels. This is concrete implementation-level evidence, not proof that area coverage is the normative replacement. Do not change feComposite arithmetic, expected pixels, or scope isolation based on this trace alone.
- DEV-1075 remains OPEN/P0. Only the logged build, vet, and failing focused Alpha test are established. No paired BackgroundImage result, full-suite, race, coverage, fuzz, benchmark, or independent-renderer result is established. The remote inspection environment did not execute Go locally.

**Next targeted command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — paired DEV-1075 BackgroundAlpha/BackgroundImage run (2026-12-31)

- Log commit HEAD: `8a602212ef5a7e6fdcb59c622c3c89ce86465548`; root `debug.log` blob SHA: `b49ac18a6204d5edda8e13379a65b06eab709656` (33,466 bytes). The log-producing commit modifies only `debug.log` (+130/-4); no production or test source changed.
- Recorded `git checkout .`, `git pull`, `go build`, and `go vet` all exited 0. The actual paired command was `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .`; it exited 1. Both device-raster controls did not report failures; both 8×8 and 13×11 filterRes variants failed for both tests.
- BackgroundAlpha actual pixels: 8×8 `RGBA(117,69,0,186)`; 13×11 `RGBA(100,77,0,178)`; expected `RGBA(128,64,0,192)`. BackgroundImage actual pixels: 8×8 `RGBA(0,21,5,255)`; 13×11 `RGBA(0,53,12,255)`; expected opaque black.
- Alpha input trace again shows an in-region filterRes sample center whose two positive-weight source taps (0.25 and 0.75) are both rejected by source pixel-center region membership, leaving a transparent sample. Output reconstruction for device (4,1) mixes four taps at 0.416667/0.416667/0.083333/0.083333; the zero tap contributes to the reduced Alpha output.
- BackgroundImage output trace now makes the color contamination explicit. In 8×8 reconstruction, tap weights 0.416667/0.416667/0.083333/0.083333 mix two black taps, a blue `RGBA(0,0,66,255)` tap, and a green `RGBA(0,255,0,255)` tap, producing `RGBA(0,21,5,255)`. In 13×11 reconstruction, weights 0.052083/0.156250/0.197917/0.593750 include a blue `RGBA(0,0,61,255)` edge tap, producing `RGBA(0,53,12,255)`.
- Result: both Background inputs reproduce the filterRes edge defect. The traces demonstrate that contaminated/unsupported raster taps reach the output reconstruction, but do not establish the normative replacement sampling kernel or prove area coverage is required. Preserve expected pixels and scope isolation; do not patch feComposite arithmetic or output resampling in isolation without independent sampler tests/oracle.
- DEV-1075 remains OPEN/P0. The log establishes build/vet success and paired focused test failure only; it does not establish full-suite, race, coverage, fuzz, benchmark, or independent-renderer results. This remote inspection environment did not execute Go locally.

**Next targeted command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — identical paired DEV-1075 repeat (2026-12-31)

- Latest log commit HEAD: `c75f0ce6854908cb67d2c7e11194f4d2af383fd0`; root `debug.log` blob SHA: `93f004f31520105dd00713738299dd96201df1de` (33,468 bytes). The log commit modifies only `debug.log` (+6/-6); no production or test source changed.
- Recorded `git checkout .`, `git pull`, `go build`, and `go vet` exited 0. The paired command `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .` again exited 1. All four filterRes pixel results are identical to the previous run; device-raster controls did not report failures.
- Source inspection (`filter.go:9680-9828`): `resampleBackgroundFilterSurfaceToRaster` checks the filterRes sample center using `backgroundPointInRegion`, then rejects individual source taps using `backgroundPixelInRegion`, followed by weight renormalization. This can yield a transparent filterRes sample even when its center is inside the region.
- Existing test oracle (`background_test.go:19763-19809`), `TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap`, verifies source pixel cell (3,3) has 0.5 geometric overlap while its center lies on the excluded boundary; cell (2,3) has zero overlap. This exposes the precise binary-center-vs-partial-overlap discrepancy, but does not establish that the SVG specification requires area-weighted sampling.
- Do not change production sampling yet. Add an isolated sampler test that states expected channel/coverage math for zero-, half-, and fully-covered taps, and establish normative semantics or an independent renderer oracle before wiring the geometric helper into production. DEV-1075 remains OPEN/P0.
- This remote inspection did not execute Go locally; only the results recorded in the uploaded root log are attributed to Go execution.

**Next targeted command:**

```bash
go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — geometry oracle plus paired integration run (2026-12-31)

- Log commit HEAD `cb0f618fb9339571562105fd30a9267ead2ab8f8`; root `debug.log` blob SHA `234a9caad816b9ef185895a685436313137335fc` (33,529 bytes). The commit modifies only the log (+7/-7).
- Logged command: `go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .` — exit 1. The geometry oracle was not listed as failing; both integration tests failed. Build and vet were logged as exit 0.
- Alpha remains 8×8 `RGBA(117,69,0,186)` and 13×11 `RGBA(100,77,0,178)`, expected `RGBA(128,64,0,192)`. BackgroundImage remains 8×8 `RGBA(0,21,5,255)` and 13×11 `RGBA(0,53,12,255)`, expected opaque black.
- The 13×11 Image output trace shows interpolation weights 0.052083/0.156250/0.197917/0.593750, with a blue third tap `RGBA(0,0,61,255)`, yielding `RGBA(0,53,12,255)`. This demonstrates contamination at output reconstruction, but this trace alone does not prove where that tap was first introduced.
- The geometry oracle's pass validates the test's affine pixel-overlap calculation only. It does not define SVG sampling semantics. Next, add a controlled production-sampler unit test and independently trace output reconstruction from a fixed raster; trace Image tap provenance before modifying production behavior. DEV-1075 remains OPEN/P0.
- This remote inspection did not execute Go locally; test results above are those recorded in the repository log.

**Next targeted command:**

```bash
go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — paired run with SourceGraphic alpha trace (2026-12-31)

- Latest log commit `c3ae0c4b744f3adbffaec59e93da82649629cc93`; root `debug.log` blob SHA `809df52b8ef1e48cf554e8b3492cab05f84e81c1` (33,373 bytes). Only the log changed (+4/-12).
- Actual logged command: `go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .` — exit 1. The geometry oracle was **not** run in this round. Build/vet are also absent from this log.
- Failures remain unchanged: Alpha 8×8 `RGBA(117,69,0,186)`, 13×11 `RGBA(100,77,0,178)`; Image 8×8 `RGBA(0,21,5,255)`, 13×11 `RGBA(0,53,12,255)`.
- New 13×11 Image trace: blend input raster `(2,2)` has green SourceGraphic alpha `0xf3` (243/255) over opaque blue BackgroundImage; multiply output is `RGBA(0,0,12,255)`. This residual blue matches the 12/255 uncovered source contribution. Output resampling then includes that blue-bearing tap. This narrows the immediate mechanism but does not decide whether the partial SourceGraphic alpha is correct edge coverage, a resampling defect, or an incorrect test oracle.
- Next add a controlled SourceGraphic resampling test using a fixed opaque-green device surface and the same filterRes affine transform; assert the raster alpha separately from blend behavior. Add a separate fixed-alpha multiply test with opaque blue backdrop. Do not alter blend math or pixel expectations until those two stages are independently verified. DEV-1075 remains OPEN/P0.
- Remote inspection only; test status is taken from the checked-in log, not a local Go execution.

**Next targeted command:**

```bash
go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — SourceGraphic alpha provenance (2026-12-31)

- Latest log commit `19877b7135d823e989640256cda3169dfc59a8c1`; root `debug.log` blob SHA `fc5d16fb3a2b3de6a88fafeb34025dfddafdf000` (33,374 bytes). Only the log changed (+6/-6).
- The logged command included the geometry oracle and both integration tests: `go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .`. It exited 1. Build and vet were recorded as exit 0. The geometry oracle was not listed as failing; both integration tests still failed with the same four pixel mismatches.
- New 13×11 SourceGraphic trace: filter raster (2,2) maps to source (3.772727,0.534965). Bilinear tap (3,0), weight 0.105690, is green alpha 143/255; taps (4,0), (3,1), and (4,1) are opaque green with weights 0.359345, 0.121583, and 0.413382. This produces approximately 243/255 alpha at the filterRes sample, matching the blend input trace. Thus the alpha loss originates in the device-space source surface before filterRes sampling.
- Next inspect the origin of partial coverage at device pixel (3,0) against the transformed source rectangle and nested viewport clipping. Add an independent assertion for that device pixel and the resulting filterRes sample. Keep blend math and sampling policy unchanged until the edge geometry is established. DEV-1075 remains OPEN/P0.
- Remote inspection only; Go outcomes are from the checked-in log, not a local execution.

**Next targeted command:**

```bash
go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## Latest root debug.log — source rectangle edge vs filterRes resampling (2026-12-31)

- Latest log commit `78a052ad4a6df9e61b7ca9071da2def3a265d735`; `debug.log` blob SHA `0eebac5faf625611fb646357bb77c27c1d208c27` (33,372 bytes). Only the log changed (+6/-6).
- Actual command included the oracle and paired integration tests: `go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .`. Build and vet logged exit 0; combined tests exit 1. Oracle was not listed as failing; Alpha and Image integration tests remain failing.
- Source tap (3,0) alpha 143/255, weight 0.105690, plus three opaque green taps yields filterRes alpha about 243/255. Corrected geometry: the BackgroundImage fixture uses `matrix(0 1 -1 1 5 0)` and a source rectangle starting at x=-1; its transformed left edge crosses source pixel cell (3,0). The partial alpha is plausibly real edge coverage. The nested SVG says `overflow="visible"`, so do not assume the physical viewport clip compositor produced this value.
- The filterRes bilinear input resampling carries this partially covered edge pixel into an interior raster sample; device-raster control does not incur that extra resampling and passes. Next create a deterministic synthetic-raster sampler test with one known partial edge pixel and three opaque taps, then compare with an independent geometric reference and establish the applicable SVG sampling requirement. Do not change production sampling or expected pixels until that is resolved.
- Remote inspection only; no Go execution performed here.

**Next targeted command:**

```bash
go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```



## Latest log review and isolated sampler test (2026-12-31)

- Latest root `debug.log` is blob `003865d629506b01d6a27d07df9794e1a0ae1e11` (33,371 bytes), introduced by log-only commit `515be50225294611545cb57cba4e0a17350db299`. The recorded geometry oracle + paired integration command exited 1: oracle not listed as failing; BackgroundAlpha and BackgroundImage still fail. Build/vet are recorded as exit 0. No new source trace or changed pixel values appeared.
- Added `TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage` to `filter_test.go`. It builds a synthetic 8×8 source with one alpha-143 edge tap, uses the exact 13×11 DEV-1075 rasterToUser affine map, and expects premultiplied green/alpha 243 at raster (2,2). This isolates the resampler from SVG geometry and filter compositing. It is a characterization test, not a normative SVG sampling oracle.
- The test has not yet been run. No production code changed; remote GitHub edits only.

**Next targeted command:**

```bash
go test -run '^(TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage|TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage)$' -count=1 -parallel=1 -timeout=180s .
```


## DEV-1076 — feTurbulence public Render pixel-oracle mismatch (2027-01-01)

- Latest inspected main HEAD: `c24a9e082871ea2f9f3334db52f5b1be682bdef1`; root `debug.log` blob: `1e37d8fbaed8529af7149ab07d876cf789e323f7`.
- User-local log records two focused invocations of `TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle`; both exited 1. `turbulence/sRGB` passed. Failures:
  - `turbulence/linearRGB`, pixel (2,0): actual `[68 126 72 148]`, expected `[69 126 72 148]`.
  - `fractalNoise/sRGB`, pixel (8,0): actual `[58 65 98 167]`, expected `[58 66 98 167]`.
  - `fractalNoise/linearRGB`, pixel (8,0): actual `[103 109 132 167]`, expected `[104 110 132 167]`.
- In the same second run, `TestSVGFilterArithmeticFinalDeviceCompositeNormalizesExtendedChannels` and all subtests of `TestSVGFilterBlendModesPreservePremultipliedAlpha` passed. Do not infer the turbulence test passed.
- Source path inspected: `renderTurbulence` independently quantizes RGBA channels and premultiplies RGB; the public filter execution converts the primitive surface from linearRGB to sRGB in place when required. The existing direct primitive W3C-output test and the separate partial-alpha color-space conversion test are useful stage controls, but the latest log did not run them.
- No assertion tolerance or expected pixel was changed. The 1-LSB discrepancies may arise in the final Render/compositing path or from the oracle's quantization model; the current evidence does not isolate the first divergent stage.
- **Next command (single line):**

```bash
go test -run '^(TestRenderTurbulenceMatchesIndependentW3COutputMapping|TestTurbulenceLinearRGBConversionMatchesIndependentPartialAlphaReference|TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle)$' -count=1 -parallel=1 -timeout=180s .
```

- Execution boundary: the above outcomes are transcribed from the user-local root `debug.log`; the remote GitHub inspection/editing environment did not execute Go commands. Build, vet, full suite, race, coverage, fuzz, benchmarks, and independent-renderer comparison remain unverified for this checkpoint.


## DEV-1076 — verbose controls confirm public-Render-only mismatch (2027-01-01)

- Latest root `debug.log` blob: `728bc181cc241bd31aad8eaaa55aea11d04b0a85` (4,032 bytes), committed by `9c2f71c8cbdbdf0a941f2acaf56e97ccd8477c83`. The exact verbose command in the log exited 1.
- Explicit PASS: `TestTurbulenceLinearRGBConversionMatchesIndependentPartialAlphaReference` (both turbulence types) and `TestRenderTurbulenceMatchesIndependentW3COutputMapping` (both turbulence types). Explicit FAIL: `TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle`; same three 1-LSB RGB differences as the previous checkpoint, with turbulence/sRGB passing. No build/vet/full-suite result is present in this log.
- Code inspection narrowed one plausible loss point to `compositeSVGFilterDeviceSurface`: it unpremultiplies stored bytes with integer division before passing `color.NRGBA` to `blend`. This can be lossy for quantized premultiplied channels. This is a hypothesis requiring an isolated compositor test, not yet a confirmed defect. Do not change oracle values or tolerances.
- Next action: add and run a transparent-destination compositor identity test using the exact failing premultiplied samples plus boundary cases; compare to an independently computed premultiplied source-over result. Preserve opacity, clip, and backdrop-replacement behavior. Only change the compositor if the isolated test proves the one-byte loss.
- Remote GitHub inspection only; the PASS/FAIL results above come from the user's checked-in local log. No Go command was executed remotely.

**Next focused command (reconfirm the end-to-end failures after the compositor isolation test is added):**

```bash
go test -run '^TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — final device-compositor premultiplication fix (2027-01-01)

- Latest checked-in `debug.log` (commit `77aa5d3cbe81df24ea720304e5527d562f22bc67`) records the public Render oracle failure with the same three 1-LSB RGB differences. It predates the fix and does not include the compositor isolation test.
- Code inspection found a lossy premultiplied -> straight NRGBA -> premultiplied round trip in `compositeSVGFilterDeviceSurface`. Updated the compositor to blend premultiplied `color.RGBA` directly, scale RGB and alpha by opacity, and clamp component-wise arithmetic output to RGB<=A. Added `TestSVGFilterDeviceCompositePreservesPremultipliedChannels` covering the three exact failing samples, low alpha, and opaque pixels.
- This is a reasoned production fix plus regression test, **not yet verified**: the remote GitHub environment cannot run Go. Do not mark DEV-1076 closed or claim the public oracle passes until the local log confirms it.

**Next focused command:**

```bash
go test -run '^(TestSVGFilterDeviceCompositePreservesPremultipliedChannels|TestSVGFilterArithmeticFinalDeviceCompositeNormalizesExtendedChannels|TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle)$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — focused compositor and public-render regressions PASS (2027-01-01)

- Latest root `debug.log` blob: `fabf8228880e704abad175a4988fa37f34e1e410`.
- User-local command exited 0. PASS: `TestSVGFilterDeviceCompositePreservesPremultipliedChannels` (five samples), `TestSVGFilterArithmeticFinalDeviceCompositeNormalizesExtendedChannels`, and `TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle` (all four type/color-space combinations). Package result: `ok github.com/jilieryuyi/go-svg 3.266s`.
- All three previously observed 1-LSB public Render mismatches are resolved in this run. Do not infer full-suite, build, vet, race, or fuzz status from this focused command.
- Next local validation command (opacity, clipping, blend, Porter-Duff, and prior regressions):

```bash
go test -run '^(TestSVGFilterDeviceCompositePreservesPremultipliedChannels|TestSVGFilterArithmeticFinalDeviceCompositeNormalizesExtendedChannels|TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle|TestSVGFilterBlendModesPreservePremultipliedAlpha|TestSVGFilterCompositeOperatorsUsePremultipliedPorterDuffMath|TestFilterAppliesElementOpacityAfterPrimitives|TestFilteredGroupOpacityIsAppliedAfterFilter|TestSVGFilterOutputIsConstrainedByTransformedClipPath|TestSVGFilterMaskClipCompositionPreservesPartialAlpha)$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — expanded regressions: one mask/clip failure (2027-01-01)

- Latest root `debug.log` blob: `13d4d2d5063b9d00c21706794791ca76eb0c79eb`.
- The expanded focused command exited 1. PASS: direct premultiplied compositor cases, extended-channel normalization, all five blend modes, all five Porter-Duff operators, element/group opacity, transformed clip-path output, and the four public turbulence oracle cases.
- FAIL: `TestSVGFilterMaskClipCompositionPreservesPartialAlpha` at `filter_test.go:30718`; interior pixel is transparent black rather than approximately 25% alpha. Do not classify this as unrelated or close DEV-1076 yet.
- Source comparison alone does not establish whether this is caused by the compositor change or another mask/clip path issue. No production code changed in response to this log.

**Next isolated command:**

```bash
go test -run '^TestSVGFilterMaskClipCompositionPreservesPartialAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — repeated mask/clip failure; isolation still pending (2027-01-01)

- New root `debug.log` blob: `ec536e9fa736787ae3e4f32000811ee2afd4acc6` (log-only commit `9dbf99c707d6798fe15c149b089f6400199ae329`). It again records the expanded nine-test command, not the requested isolated command.
- The same mask/clip test fails at `filter_test.go:30718` with transparent black; the other eight test groups pass. Exit code 1.
- Source review traces the intended sequence through the clip staging path, filter render, mask content, alpha multiplication, and final blend. The log has no intermediate pixel evidence, so no production fix is justified yet.
- Next run the isolated test and retain bounded diagnostics for the sample at (5,5), including the target layer after filter/clip, mask content before alpha extraction, and final destination pixel.

**Next isolated command:**

```bash
go test -run '^TestSVGFilterMaskClipCompositionPreservesPartialAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — isolated mask/clip failure and stage diagnostics (2027-01-01)

- Latest root log blob `91aa05ccae400b23ec146e87026467b6f70f0d77` confirms the isolated test itself fails (exit 1) with transparent black at the interior pixel.
- `TestSVGFilterMaskClipCompositionPreservesPartialAlpha` now calls `t.Setenv("GO_SVG_MASK_RETRY_TRACE", "1")` to enable the existing target-layer, mask-content, and published-pixel diagnostics. This is test-only instrumentation; no expected values or rendering behavior were changed.
- Inspect those three trace stages on the next run before changing production code.

**Next diagnostic command:**

```bash
go test -run '^TestSVGFilterMaskClipCompositionPreservesPartialAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — mask/clip test fixture correction (2027-01-01)

- Latest root `debug.log` blob `b33a030e206751ae308d1a15b9def19060cf7eb3` showed the target stage after Filter+ClipPath contains the expected 50%-alpha green pixel, while the Mask content sample is transparent.
- Root cause: the fixture relied on the default `maskContentUnits="userSpaceOnUse"` but placed its white mask rectangle at (0,0)–(1,1), outside the target at (2,2)–(10,10). This was an invalid test setup for the intended overlapping half-alpha mask, not evidence of a production compositor defect.
- Corrected the test Mask to `maskContentUnits="objectBoundingBox"`; its 1×1 rectangle now covers the target's object bounding box. Removed temporary trace enablement. Kept the 25%-alpha assertion unchanged.
- This fixture correction is not yet validated by a new local test log.

**Next isolated command:**

```bash
go test -run '^TestSVGFilterMaskClipCompositionPreservesPartialAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — corrected Mask/ClipPath/Filter composition test PASS (2027-01-01)

- Latest root `debug.log` blob: `6a2a03f4758683608d4bec76ce572b98fb629315`.
- The isolated command `go test -run '^TestSVGFilterMaskClipCompositionPreservesPartialAlpha$' -count=1 -parallel=1 -v -timeout=180s .` exited 0. The test passes with the corrected `maskContentUnits="objectBoundingBox"` fixture; its approximately 25%-alpha assertion and transparent exterior checks remain unchanged.
- This confirms the failure was a test-coordinate setup error, not a production Mask/ClipPath/Filter compositor defect. No production code was modified.
- DEV-1076 remains IN_PROGRESS: rerun the adjacent expanded filter regression group next; this isolated result does not establish package-wide or full-suite status.

**Next expanded regression command:**

```bash
go test -run '^(TestSVGFilterDeviceCompositePreservesPremultipliedChannels|TestSVGFilterArithmeticFinalDeviceCompositeNormalizesExtendedChannels|TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle|TestSVGFilterBlendModesPreservePremultipliedAlpha|TestSVGFilterCompositeOperatorsUsePremultipliedPorterDuffMath|TestFilterAppliesElementOpacityAfterPrimitives|TestFilteredGroupOpacityIsAppliedAfterFilter|TestSVGFilterOutputIsConstrainedByTransformedClipPath|TestSVGFilterMaskClipCompositionPreservesPartialAlpha)$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1076 — expanded Filter Effects regression group PASS (2027-01-01)

- User-local root `debug.log` at commit `5ffda8f55d2cc4749d6921fe8cb950ecb9d36f07` records the nine-test focused command exiting 0; package result: `ok github.com/jilieryuyi/go-svg 0.059s`.
- PASS: premultiplied device-compositor channel preservation (five samples), arithmetic extended-channel normalization, turbulence/fractalNoise public-render oracle (sRGB and linearRGB), five blend modes, five Porter-Duff operators, element opacity, filtered-group opacity, transformed ClipPath constraint, and Mask/ClipPath/Filter partial-alpha composition.
- The corrected Mask fixture uses `maskContentUnits="objectBoundingBox"`; its approximately 25%-alpha interior and transparent exterior assertions remain intact. The prior failure was a fixture coordinate-space mismatch, not a production compositor defect.
- This is user-local log evidence for the focused regression group only. It does not establish full-suite, build, vet, race, coverage, or fuzz status. DEV-1076's focused regression gate is satisfied; broader package and lifecycle regressions remain outstanding.

**Next focused command — broader Filter/Mask/ClipPath regressions:**

```bash
go test -run '^(Test.*(Filter|Mask|Clip).*)$' -count=1 -parallel=1 -timeout=300s .
```


## Broader Filter/Mask/ClipPath selection — invalid zero-test invocation (2027-01-01)

- Latest user-local root `debug.log` blob: `c0b1cb7fc130b681e5337492b51a2e88b276bebf`, at log commit `b260de78de6fadf522c2ad6c00bb8a1faf42d620`.
- The nine-test DEV-1076 focused regression group was rerun and passed (exit 0; package time 0.063s).
- The subsequent broad-selection command actually logged as `go test -run '^(Test.(Filter|Mask|Clip).)$' -count=1 -parallel=1 -timeout=300s .` and reported `[no tests to run]`. Although its process exit code was 0, it executed zero tests and provides no broader regression evidence.
- The logged regular expression is missing the `.*` wildcards. Do not record this run as PASS or use it to close broader Filter/Mask/ClipPath validation.

**Corrected next command:**

```bash
go test -run 'Test.*(Filter|Mask|Clip).*' -count=1 -parallel=1 -v -timeout=300s .
```


## Repeated broad Filter/Mask/ClipPath selector failure (2027-01-01)

- Latest root `debug.log` blob `a8c5eee2eb884db1ddccc4c2eced76317bd2345b`, at log commit `3972db47480247f646ea89cca097cca378505709`.
- The nine-test DEV-1076 focused regression group passed again (exit 0; package time 0.063s).
- Both attempted broad selectors executed zero tests. The log records `^(Test.(Filter|Mask|Clip).)$` and `Test.(Filter|Mask|Clip).`; each result contains `[no tests to run]`. Exit 0 / PASS text from the Go command is not test evidence when no tests matched.
- The intended wildcard characters are absent from the logged commands again. Stop relying on the wildcard-based selector in this environment. Use the non-wildcard selector `^Test` to guarantee named Go test functions are selected, then classify failures by test name. This is a wider run than the originally intended focused selection.

**Next command:**

```bash
go test -run '^Test' -count=1 -parallel=1 -timeout=300s .
```


## Repository-wide Test selection — broad failure baseline (2027-01-01)

- Latest root `debug.log` blob: `df644fcb8195e15044d65bc3cf527e4f74e87a2c`, committed at `689c3611d62f5436a081441fdf52a24883a51653`.
- Actual command: `go test -run '^Test' -count=1 -parallel=1 -timeout=300s .`. Unlike the preceding wildcard attempts, this selector ran the test suite; it did not report `[no tests to run]`.
- Result: package FAIL, elapsed 43.201s, process exit 1. The log contains 589 `--- FAIL:` records. This is a count of emitted failing test/subtest records, not necessarily 589 distinct top-level tests. The command was not verbose, so successful test names are not enumerated.
- Failure diagnostics are distributed across background/filter, clip, CSS, nested SVG viewport, Pattern, Marker, image, paint, and gradient tests. Assertion-line counts by file in this log include filter_test.go 910, pattern_test.go 166, engine_viewport_test.go 148, marker_test.go 89, background_test.go 82, image_element_test.go 57, clip_test.go 46, paint_test.go 42, gradient_test.go 27, mask_test.go 13, nested_test.go 13, group_opacity_test.go 11, filter_chain_region_test.go 4, and color_test.go 2. These are diagnostic-line counts, not test counts.
- Do not treat this as a clean baseline or close any broad regression gate. The large failure set spans multiple interacting subsystems; isolate deterministic clusters before changing production code. No local test execution was performed by the assistant; this report is based on the user-pushed log.

**Next action:** isolate the first background-snapshot failure cluster using explicit test names from the log, with verbose output and bounded diagnostics.

**Suggested command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage|TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive|TestNestedFeImageDualBackdropCacheRefreshesAfterLateFailure)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Background snapshot isolation and filterRes resampling — four-test isolation run failed (2027-01-01)

- Latest root `debug.log` blob: `84b3cbd7d189449900ba3ef04114fd2776feeb2b`; log commit / current `main` HEAD: `c16468d2ea632636814975e6cf9c0789ad3b0f3c`.
- The log contains the previous repository-wide `go test -run '^Test' ...` run (package FAIL, 43.861s, 589 emitted FAIL records) followed by the requested four-test isolation command. The isolation command actually ran 10 test/subtest entries and failed after 4.974s (exit 1); all four selected top-level tests failed.
- `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha`: `device-raster` passes; `filterRes-raster` and `anisotropic-fractional-filterRes` fail at `background_test.go:262`. Expected premultiplied red-over-green `{R:128,G:64,A:192}`; observed `{117,69,0,186}` and `{100,77,0,178}`.
- `TestComposedAffineNestedSVGRegionScopesBackgroundImage`: `device-raster` passes; both filterRes variants fail at `background_test.go:2974`. Expected opaque black; observed `{0,21,5,255}` and `{0,53,12,255}`.
- `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive` fails at `background_test.go:7952`: pixels outside the nested primitive region differ from the control render. This indicates nested combined BackgroundImage/BackgroundAlpha reads affect output beyond the narrow primitive subregion; investigate preservation/publication of the caller's full snapshot and region-limited nested output.
- `TestNestedFeImageDualBackdropCacheRefreshesAfterLateFailure` fails at `background_test.go:8022`: the nested filter returned nil where the fixture expected `ErrTemporaryPixelLimit`. The retry/cache assertion was not reached. Verify actual allocation accounting and whether the fixture's `maxTemporarySurfacePixels - 20` threshold still forces the intended late failure before changing expected behavior.
- Source inspection: `resampleBackgroundFilterSurfaceToRaster` in `filter.go` maps filterRes pixel centers to device coordinates, rejects centers outside `backgroundPointInRegion`, excludes out-of-region bilinear taps, and renormalizes the remaining weights. Device-raster success plus filterRes-only pixel drift localizes the first two failures to the affine filterRes input/output sampling or coordinate-frame relationship; the log alone does not prove which transform/region predicate is wrong. Do not change expected pixels or disable region gating without a derived sampling oracle.
- No production code or test code was changed in this investigation. Assistant did not execute Go tests locally; evidence comes from the user-pushed log and remote source inspection.

**Next:** isolate the first affine alpha test to its three subtests, then inspect the exact sample-center and tap inclusion against an independently calculated device-space region oracle. Keep the nested feImage snapshot and pixel-budget failures as separate follow-up defects.

**Suggested command:**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine BackgroundAlpha filterRes isolation — zero-valid-tap diagnosis (2027-01-01)

- Latest root `debug.log` blob: `be601c7b075a0c39ed022d3769732a5709a5f526`, at log commit `8f711774ddd972b666507acc5851d6001d6ee290`. The exact requested test ran all three subtests; device-raster passed, filterRes-raster and anisotropic-fractional-filterRes failed. Package exit 1 (0.056s).
- The trace provides a concrete failing sample in the 8x8 case: filterRes raster center (2,2) maps to device (3.25,3.5), and inverse region coordinates are (1.75,1.75), strictly inside the configured [0,2) × [0,2) Background region. However, its positive-weight bilinear source taps are (2,3) and (3,3), and both device pixel centers are outside the transformed region. The sampler therefore excludes every tap, leaves `weightSum == 0`, and leaves this filterRes BackgroundAlpha pixel transparent even though the filterRes sample center is inside the Background region.
- A nearby sample (1,1) is also center-inside but has only 0.75 of its bilinear weight in-region; the current implementation renormalizes this partial set to 1.0. The output trace then shows the completed filter raster being reconstructed with a transparent tap, contributing to the observed final pixel (117,69,0,186) instead of (128,64,0,192). The anisotropic case shows the same class of error (100,77,0,178).
- This narrows the primary defect to the discrete device-pixel snapshot / region-mask representation used by `resampleBackgroundFilterSurfaceToRaster`: a valid continuous filterRes sample center can have no valid device-pixel-center taps under a rotated/sheared region. The output resampler appears to propagate the resulting transparent raster sample; do not assume it is an independent defect yet.
- Do not simply remove center gating or region gating: that could leak backdrop pixels outside the explicit region. Determine the correct sampling model at the transformed boundary (including how the captured snapshot preserves a sufficient source footprint) and add a regression for an inside filterRes center whose bilinear footprint contains zero in-region device pixel centers.
- Existing related tests identified for the next diagnostic batch: `TestComposedAffineNestedSVGFilterReadsBothBackgroundInputsFromSameRegion`, `TestComposedAffineNestedSVGBackgroundInputsShareHalfOpenRegionEdges`, `TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges`, `TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes`, `TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes`, and `TestAffineFilterResBackgroundInputsFollowFilterToDevice`.
- No production or test source was changed; assistant did not execute Go tests locally. This diagnosis is based on the user-provided trace and remote source inspection.

**Next command:**

```bash
go test -run '^(TestComposedAffineNestedSVGFilterReadsBothBackgroundInputsFromSameRegion|TestComposedAffineNestedSVGBackgroundInputsShareHalfOpenRegionEdges|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes|TestAffineFilterResBackgroundInputsFollowFilterToDevice)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine/filterRes related regression batch — six tests passed (2027-01-01)

- Latest root `debug.log` blob: `515e987253e4a7ef76059ba3b02505ffabc4f01c`, at `main` HEAD `5e5d1a2a3c5944bfeec0fb6bc9aafb884192641a`.
- Exact command executed: `go test -run '^(TestComposedAffineNestedSVGFilterReadsBothBackgroundInputsFromSameRegion|TestComposedAffineNestedSVGBackgroundInputsShareHalfOpenRegionEdges|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes|TestAffineFilterResBackgroundInputsFollowFilterToDevice)$' -count=1 -parallel=1 -v -timeout=180s .`
- All six named tests have explicit `=== RUN` and `--- PASS` entries; package result `PASS`, exit 0, 0.054s.
- This confirms the isolated affine-region edge rules, BackgroundImage/BackgroundAlpha resampling equivalence, captured-background input equivalence, and filter-to-device mapping fixtures pass. It does **not** prove the earlier integration failure is fixed: this commit changed only `debug.log`, no production or test source was changed, and `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` was not rerun.
- Keep the zero-valid-tap explanation as a plausible diagnosis from the prior trace, not a confirmed global defect: these six tests pass and do not reproduce the original integration failure. The next step is to rerun the exact failing integration test against this HEAD and compare its trace before changing the sampler.
- Assistant did not execute Go tests locally; results are read from the user-provided repository log.

**Next command:**

```bash
go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha$' -count=1 -parallel=1 -v -timeout=180s .
```


## Reproduced affine BackgroundAlpha failure — snapshot center-mask loses fractional region coverage (2027-01-01)

- Latest root `debug.log` blob: `120f12f020319f1fe8264bb649ecdb759222f8b5`, at `main` HEAD `7ae288960ec3ef3e463d0831e7715dec224f0a49`. The exact integration test ran and failed (0.057s, exit 1): `device-raster` passed; `filterRes-raster` and `anisotropic-fractional-filterRes` failed.
- First case: filterRes center (2,2) maps to device (3.25,3.5), inverse region coordinates (1.75,1.75), inside the half-open region [0,2)×[0,2). Its bilinear taps (2,3) and (3,3), weights 0.25 and 0.75, are both marked outside by the device-pixel-center region test. Thus `resampleBackgroundFilterSurfaceToRaster` leaves this valid center transparent (`weightSum == 0`). The final device pixel is (117,69,0,186), expected (128,64,0,192).
- Source inspection adds an important upstream detail: `compositeSurfaceOverBackground` also accumulates the backdrop only at device pixel centers passing `backgroundPixelInRegion`. That captured device surface therefore stores a binary center mask, not fractional coverage of the transformed region at pixel footprints. `resampleBackgroundFilterSurfaceToRaster` then applies a second center test and excludes taps outside that same binary mask. The continuous filterRes sample center can be inside even when all discrete source pixel centers in its bilinear footprint are outside.
- The likely defect is not merely the output resampler: the captured backdrop representation has already discarded partial pixel coverage at the transformed boundary. The fix needs a principled boundary representation/sampling rule that retains the backdrop contribution covered by the transformed region while keeping the portion outside the region transparent. A simple removal of tap gating or blanket renormalization is unsafe because it can leak pixels across the region boundary.
- The anisotropic case independently reproduces the same integration mismatch: actual (100,77,0,178), expected (128,64,0,192). Six lower-level related tests from the prior run still pass; they do not cover this exact transformed nested-SVG fixture.
- Next diagnostic should isolate the device-space snapshot boundary: compare a direct device-raster reference with filterRes samples at centers inside the region but whose device bilinear taps have zero/partial center-mask coverage. Add a focused unit/oracle test for fractional transformed-region pixel coverage before changing production logic. Then verify both BackgroundImage and BackgroundAlpha consume the same reconstructed snapshot.
- No source or test changes were made in this round. Assistant did not execute Go tests locally; evidence is from the user-provided log and remote source inspection.

**Next command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine BackgroundAlpha integration rerun — failure unchanged; sampler contract inspected (2027-01-01)

- Latest root `debug.log` blob: `990802a5b5c389fede4647a1c1a9ccbe3dd1bd52`; latest source HEAD before this documentation update: `8d44d593b41cb9a4c9d0c62f7cf991f02319ad9f`. This run executed the standalone integration command (not the proposed four-test batch). Commit inspection shows only `debug.log` changed.
- Results: `device-raster` passes; `filterRes-raster` and `anisotropic-fractional-filterRes` fail. First output pixel is (117,69,0,186), expected (128,64,0,192); anisotropic output is (100,77,0,178), expected (128,64,0,192). Package exit 1, 0.061s.
- The detailed trace confirms the filterRes sample center for raster (2,2) is in the enable-background region (region-local (1.75,1.75)), but its nonzero bilinear taps (2,3) and (3,3) both fail `backgroundPixelInRegion`. The sampler's `weightSum` remains zero and the destination raster pixel remains transparent. This is directly visible in the logged sampling sequence.
- Source inspection of `resampleBackgroundFilterSurfaceToRaster` confirms the implementation intentionally gates the filterRes center, then gates each reconstruction tap using the device-pixel-center region predicate, and renormalizes only surviving taps. The all-rejected case returns transparent. This is consistent with the observed defect. It does not establish that a binary snapshot is always wrong; the exact required filterRes edge reconstruction semantics still need a test oracle.
- The prior six auxiliary tests were not rerun in this log. No source or test code changed in the latest commit. The integration defect remains open and must not be marked VERIFIED.
- Next run the integration case with the three existing BackgroundAlpha equivalence fixtures together; compare the same expected pixel and keep the edge fixtures as regression guards. Assistant did not execute Go tests locally; results are read from the user-provided repository log.

**Next command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine BackgroundAlpha integration failure reconfirmed on main HEAD 41494a7 (2027-01-01)

- Latest root `debug.log` blob: `74304998ec78b661d6ce7091ac199b6e0d232705`; log commit/current `main` HEAD: `41494a7d08c9e9736f38476950cdb2bdc4e7c3d8`.
- The log records two executions: the first selected `filterRes-raster` and failed; the second ran `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` and failed (package exit 1, 0.054s). The device-raster subtest passed; `filterRes-raster` and `anisotropic-fractional-filterRes` failed.
- Observed pixels remain `{R:117,G:69,B:0,A:186}` versus `{R:128,G:64,B:0,A:192}` for filterRes 8x8, and `{R:100,G:77,B:0,A:178}` versus `{R:128,G:64,B:0,A:192}` for filterRes 13x11.
- Source inspection confirms two center-sampled clipping stages: `compositeSurfaceOverBackground` accumulates only device pixels whose centers are inside the transformed enable-background region, and `resampleBackgroundFilterSurfaceToRaster` later gates the filterRes sample center and each bilinear source tap using the same center-membership predicate. The trace shows the filterRes center (3.25,3.5) is inside the region while both positive-weight source taps (2,3) and (3,3) are outside.
- This confirms that the captured device snapshot has a binary pixel-center boundary representation. Fractional pixel coverage is lost before filterRes reconstruction. A principled coverage/sampling model is still required; this evidence does not by itself define the normative interpolation rule. Do not remove region checks, normalize arbitrary taps, or change expected pixels without an independent oracle.
- No production or test source was modified. The assistant did not execute Go tests locally; the result is from the committed user-local log. Full-suite, build, vet, race, coverage, and fuzz status remain unverified by this run.

**Next command — integration plus existing equivalence guards:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine BackgroundAlpha + filterRes four-test rerun — three guards pass, integration remains failing (2027-01-01)

- Latest root `debug.log` blob: `4a0403c317b9f257f6cd7b7ef712366137dc3e6b`; current `main` HEAD: `1f455dc44b318b7d639dcf33e6c9b6f16e577a6f`.
- The exact four-test command from the previous entry executed. `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` failed in its two filterRes subtests while its device-raster subtest passed. The three selected guards all passed: `TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges`, `TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes`, and `TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes`. Package exit 1, 0.058s.
- Pixel mismatch is unchanged: 8x8 filterRes gives `{R:117,G:69,B:0,A:186}` instead of `{R:128,G:64,B:0,A:192}`; 13x11 gives `{R:100,G:77,B:0,A:178}` instead of the same expected value.
- The 8x8 trace gives a direct zero-valid-tap case: filterRes sample center at device (3.25,3.5), region-local (1.75,1.75), is inside the region; its positive-weight bilinear taps (2,3) and (3,3) are both rejected by `backgroundPixelInRegion`. The accumulated `weightSum` is zero, leaving that BackgroundAlpha sample transparent. Neighboring samples retain only 0.75 or 0.375 of their original interpolation weight and are renormalized.
- The 13x11 trace is more complex and must not be attributed solely to BackgroundAlpha: its BackgroundAlpha sample at raster (2,2) retains 0.894310 of its tap weight after region gating, while the paired SourceGraphic resampling trace includes a partial-alpha edge tap `{R:143,G:0,B:0,A:143}` with weight 0.105690. Both input sampling paths can contribute to the final pixel. Isolate them independently before assigning the entire anisotropic mismatch to the backdrop snapshot.
- Source inspection: `resampleBackgroundFilterSurfaceToRaster` gates the filterRes center, excludes source taps whose device-pixel centers are outside the region, and normalizes surviving taps; a zero surviving weight leaves the destination transparent. `compositeSurfaceOverBackground` only accumulates source pixels whose centers are inside the transformed region. The three passing guards establish BackgroundImage/BackgroundAlpha equivalence for their fixtures, not correctness of this composed nested-SVG integration case.
- Git compare from previous documentation HEAD `c3d159b0ccc08acdcafcf2853be0b2189993ddc8` to current HEAD shows only `debug.log` changed (+22/-73); no production or test source changed. The log includes `git checkout .` reporting zero paths updated, then `git pull` fast-forwarding the two prior documentation commits. No local worktree status beyond the recorded log is independently available to the assistant.
- Assistant did not execute Go tests locally. Build, vet, full suite, race, coverage, and fuzz remain unverified in this round. Do not mark DEV-1077 VERIFIED.

**Next command — separate the BackgroundAlpha and SourceGraphic sampling contributions in the same integration fixture:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine/filterRes five-test rerun — isolated edge-coverage guard passes; integration remains failing (2027-01-01)

- Latest root debug.log blob: f253b9710145836ae6ab2be7deceabb9d5ec064e; tested source HEAD: 249f47b1784285357740d1517c9aa3c7fffe6680.
- The five-test command ran. TestComposedAffineNestedSVGRegionScopesBackgroundAlpha still fails both filterRes variants; device-raster passes. Four auxiliary tests pass, including the newly selected TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage. Package exit 1.
- 8x8 filterRes trace: BackgroundAlpha raster sample (2,2) has an in-region center but both positive-weight device taps (2,3) and (3,3) are rejected by the transformed region center mask; weightSum is zero and this input sample remains transparent. At the same sample, SourceGraphic taps are fully opaque red. The BackgroundAlpha loss is therefore directly present in the 8x8 failing path.
- 13x11 trace: BackgroundAlpha sample (2,2) retains 0.894310 of its bilinear weight and is renormalized to half-alpha green (128/128). SourceGraphic at the corresponding raster sample has a partially covered edge tap (143/255) with weight 0.105690; the resulting SourceGraphic sample is 243/255 opaque red. Filter compositing produces red 122/255 rather than 128/255 before output resampling. Thus the anisotropic mismatch has a separate SourceGraphic edge contribution in addition to the BackgroundAlpha sampling behavior.
- The new edge-coverage test in filter_test.go constructs an 8x8 opaque source with one alpha-143 pixel, resamples it through the same 13x11 affine mapping, and expects alpha 243 at raster (2,2). Its comment explicitly limits its claim to bilinear propagation; it does not establish the normative SVG filterRes reconstruction rule or prove the real nested-SVG SourceGraphic edge is correctly rasterized.
- The three BackgroundAlpha/Image equivalence guards remain green. These are useful regression guards, not an oracle for the composed nested-SVG fixture. Do not change expected pixels or remove center/tap region gating without an independently derived coverage rule.
- Compare from previous docs HEAD 4d47e8fcb7ca7e1f9386b27511fbb7669ca064c3 to tested HEAD shows only debug.log changed. No production or test source was changed in the tested commit. Assistant did not execute Go tests locally; results are read from the committed user-local log.
- Next: build an independent geometric oracle for transformed region coverage and separately validate SourceGraphic raster coverage at the canvas/viewport edge. Then use that oracle to decide whether to preserve partial area coverage, sample the continuous clipped backdrop, or apply another spec-consistent reconstruction. DEV-1077 remains IN_PROGRESS.

**Next command — rerun only the failing integration variants with the edge and equivalence guards retained:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine BackgroundAlpha filterRes rerun — full input/output trace confirms boundary sample loss (2027-01-01)

- Latest root debug.log blob: 52008c632869aeba211d3d388a712bfc8f152168; tested main HEAD: 9480a6deb9480f33ca43a8e7ae1546ed54978763. Compared with previous documentation HEAD f01b3c60b8691fc7d60a11f45103374b2c4d9a2b, only debug.log changed (+4/-4); no production or test source changes in the tested commit.
- The same five-test command ran. Device-raster passes; filterRes-raster and anisotropic-fractional-filterRes fail. The four auxiliary tests pass. Package exit 1.
- 8x8 filterRes: at raster (2,2), BackgroundAlpha sample center maps to device (3.25,3.5), region-local (1.75,1.75), inside the transformed 2x2 region. Both positive-weight taps (2,3) and (3,3), weights 0.25 and 0.75, are outside the region mask and rejected. The destination BackgroundAlpha sample is transparent. SourceGraphic at the same raster coordinate is opaque red. During BackgroundAlpha compositing, raster (2,2) therefore produces transparent output, while adjacent pixels produce red 128/alpha128 and red121/alpha121. Output resampling for device pixel (4,1) uses raster taps (1,1),(2,1),(1,2),(2,2) with weights 0.416667, 0.416667, 0.083333, 0.083333; the final restored backdrop is red117/alpha117. The rendered test pixel is {117,69,0,186}, expected {128,64,0,192}.
- 13x11 filterRes: BackgroundAlpha sample at raster (2,2) retains 0.894310 of its bilinear weight and reconstructs half-alpha green. SourceGraphic at the same coordinate reconstructs red/alpha243 due its partially covered alpha143 tap with weight 0.105690. The BackgroundAlpha composite result is red122/alpha122. Output resampling at device (4,1) samples raster coordinates (2,1),(3,1),(2,2),(3,2) with weights 0.052083, 0.156250, 0.197917, 0.593750; the two upper samples are transparent and the lower samples contain red122 and red128. Restored backdrop becomes red100/alpha100. Final rendered pixel is {100,77,0,178}, expected {128,64,0,192}.
- This trace confirms two stages contribute: (1) region-center gating removes valid interpolation support from BackgroundAlpha at transformed boundaries; (2) the SourceGraphic surface itself carries partial alpha at the anisotropic source edge. Output filterRes-to-device interpolation further combines transparent and covered raster samples. The passing synthetic edge test proves only bilinear propagation, not the correctness of the SourceGraphic edge coverage oracle.
- No source/test edits were made; assistant did not execute Go tests locally. Build, vet, full suite, race, coverage, and fuzz remain unverified. Keep DEV-1077 IN_PROGRESS; do not change expected pixels or invent a coverage correction from this trace alone.
- Next work should add a geometric area-intersection oracle for transformed region/device-pixel coverage, then compare the actual captured backdrop and SourceGraphic raster against that oracle before changing either resampler.

**Next command — preserve the current reproduction and guards while collecting another concise integration trace:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine BackgroundAlpha filterRes reproduction — unchanged failure; source review confirms center-mask model (2027-01-01)

- Latest root debug.log blob: bd47325df926b7dd2ddee939451ceddd20d58975; tested main HEAD: 2fd2d50624238d5de90a87c7188d9e9d17640fae. Compared with prior docs HEAD 6fa2eb5caf0eb7fb113d5c3c4b5c09f376cbc716, only debug.log changed (+6/-6).
- The five-test batch was rerun unchanged. Device-raster passes; filterRes-raster and anisotropic-fractional-filterRes fail; four auxiliary tests pass. Package exit 1. Pixel mismatches remain {117,69,0,186} and {100,77,0,178}, expected {128,64,0,192}.
- Re-inspected filter.go, engine.go, background_test.go, and filter_test.go. backgroundPointInRegion inverse-maps a device-space point and applies half-open region bounds; backgroundPixelInRegion supplies pixel centers. compositeSurfaceOverBackground accumulates only pixels whose centers pass. resampleBackgroundFilterSurfaceToRaster gates the filterRes sample center and each bilinear tap using the same center-membership test, then renormalizes accepted taps. There is no pixel-square/region-polygon area-intersection coverage calculation in this path.
- Existing transformed-region tests verify center membership and half-open boundaries; TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage isolates synthetic bilinear propagation and explicitly does not establish normative filterRes sampling. Neither provides an independent partial-coverage oracle.
- The 8x8 zero-accepted-tap trace is consistent with the current binary center-mask implementation, but this alone does not establish which replacement reconstruction rule is required by SVG. Do not remove center gating or change expected pixels without a geometry/reference oracle.
- No production or test source changed in the tested commit. Assistant did not execute Go tests locally. DEV-1077 remains IN_PROGRESS; full suite/build/vet/race/coverage/fuzz remain unverified.
- Next: add a pure geometric test oracle that clips each transformed region parallelogram against device pixel squares and computes intersection area, including fractional translation, rotation/shear, and boundary/tangent cases. Then separately compare capture coverage and filterRes sampling against that oracle before modifying production behavior.

**Next command — retain the failing integration case and current guard set:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes)$' -count=1 -parallel=1 -v -timeout=180s .
```


## Affine filterRes rerun after geometric-oracle plan — failure unchanged (2027-01-01)

- Latest root debug.log blob: 9e5701d01df95d2be0f27591c91df46d8d75ac98; current log commit/HEAD: eba2d2c4cf98c4225e98c8f68bbba3ac1177fe37. The log records `git pull` fast-forwarding the tested worktree to 8dc2533bfa3cec64d18bf2e37b84c27c41c49dc2 before the test. Compare 8dc2533...eba2d2c shows only debug.log changed (+3/-3), no source, test, or docs changes in the tested commit.
- Same five-test command: device-raster PASS; filterRes-raster and anisotropic-fractional-filterRes FAIL; four auxiliary tests PASS; package exit 1. 8x8 final pixel remains RGBA (117,69,0,186), expected (128,64,0,192); 13x11 remains (100,77,0,178), expected (128,64,0,192).
- Detailed 8x8 trace again shows raster (2,2) sample center is inside the transformed region but both positive-weight BackgroundAlpha taps are rejected by the center-based region mask, yielding weightSum zero and transparent input. SourceGraphic taps at that location are opaque. Final output resampling includes that transparent raster sample and restores only red/alpha 117.
- Detailed 13x11 trace again shows BackgroundAlpha keeps 0.894310 weight and reconstructs half-alpha green; SourceGraphic's edge tap has alpha 143/255 at weight 0.105690, producing red/alpha 243 before filter composition. Output resampling then restores red/alpha 100. This is consistent with the previously identified two independent input contributions plus output interpolation; no new root cause is established.
- No geometric oracle test has been added yet. The prior proposed polygon/pixel-square area oracle remains a plan, not completed work. No source/test changes in this test commit; assistant did not execute Go tests locally. DEV-1077 remains IN_PROGRESS.
- Next implementation step remains a test-only convex-polygon clipping/area oracle, with analytically known identity, fractional translation, rotation/shear, edge and tangent fixtures; use it to validate actual backdrop capture and SourceGraphic coverage separately before changing sampling behavior.

**Next command:**

```bash
go test -run '^(TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage|TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges|TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes|TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes)$' -count=1 -parallel=1 -v -timeout=180s .
```


## DEV-1077 — repeated five-test reproduction (2027-01-01)

- Latest root debug.log blob: f75fd27162d080cb71ce24336c7f102e789d606e; log commit HEAD: be640803695227ee74962c7066120a40e7587e24. The recorded worktree pulled and tested HEAD 7741ed5eb87deb1cfbddb1735b32b99cfc914462. Compare 7741ed5...be64080 shows only debug.log changed; no source/test changes.
- Five-test batch is unchanged: device-raster PASS; both filterRes variants FAIL; four auxiliary tests PASS; package exit 1. Pixel mismatches remain (117,69,0,186) and (100,77,0,178), expected (128,64,0,192).
- Traces repeat the established behavior: 8x8 BackgroundAlpha raster (2,2) has zero accepted bilinear taps after region-center gating; 13x11 retains 0.894310 BackgroundAlpha tap weight while SourceGraphic includes an alpha-143 edge tap at weight 0.105690. Final filterRes output interpolation remains part of both observed mismatches. No new independent evidence or root cause.
- The geometric oracle is still not implemented. No production/test changes are justified by this rerun. Assistant did not run Go tests locally. DEV-1077 remains IN_PROGRESS; proceed with the test-only polygon/pixel-square clipping oracle and separate backdrop/SourceGraphic validation.


## DEV-1077 — latest filterRes batch unchanged (2027-01-01)

- Root debug.log blob: 698f9e36978ff568825e8f7b603cac7d7d30c1d7; current log commit HEAD b460f4b486cd7541ca48feec129539e4a318a25c. Log records the test worktree pulling and testing  f0bafda49dd5e89d4f10491156c400d79a06d336. Compare f0bafda...b460f4b shows only debug.log changed; no source/test modifications.
- Same five-test batch: device-raster PASS; filterRes-raster and anisotropic-fractional-filterRes FAIL; four guard tests PASS; package exit 1. Pixels remain (117,69,0,186) and (100,77,0,178), expected (128,64,0,192).
- 8x8 trace repeats the zero accepted BackgroundAlpha taps at raster (2,2), while SourceGraphic taps are opaque. 13x11 repeats BackgroundAlpha weightSum 0.894310 and SourceGraphic edge tap alpha 143/255 at weight 0.105690. No new root cause; output resampling still contributes to final results.
- Geometric polygon/pixel-square oracle remains unimplemented. No source/test edits justified; assistant did not execute Go tests locally. DEV-1077 remains IN_PROGRESS/P0.


## DEV-1077 — repeated filterRes reproduction on latest docs baseline (2027-01-01)

- Root debug.log blob: 3822784d9b0829cc5af87396980722ab5e379040; log commit/current HEAD: 22265438efdb4e33ccd9590a817b968b872a4eab. The log explicitly pulls and tests 48f77a1b7dbdea2eccf534becf7498b6e9d42ae2. Compare 48f77a1...2226543 shows only debug.log changed (+4/-4); no source/test/doc changes in that tested commit.
- Five-test batch unchanged: device-raster PASS; filterRes-raster and anisotropic-fractional-filterRes FAIL; four auxiliary tests PASS; package exit 1. Actual pixels remain (117,69,0,186) and (100,77,0,178), expected (128,64,0,192).
- 8x8 trace confirms BackgroundAlpha sample raster (2,2) rejects both positive taps (weights 0.25 and 0.75), producing weightSum zero; SourceGraphic at the same raster coordinate has opaque taps. 13x11 trace confirms BackgroundAlpha weightSum 0.894310 and SourceGraphic edge tap alpha 143/255 at weight 0.105690. No new root cause.
- Geometric polygon/pixel-square oracle remains unimplemented. No source/test modifications; assistant did not run Go tests locally. DEV-1077 remains IN_PROGRESS/P0.


## DEV-1077 — latest affine/filterRes reproduction (2027-01-01)

- Current main HEAD: 08ff90f62e1beccdaacf92eb9d183c95b4c62484. Latest root debug.log blob: 244c6ee45a60baeb55ad0d2c2c97e8379f739076 (33,157 bytes). The latest commit changes only debug.log; no source, test, or documentation files changed in that commit.
- Recorded command: `go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage|TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage)$' -count=1 -parallel=1 -timeout=180s .`; package exit 1.
- Four filterRes integration subtests fail: BackgroundAlpha actual (117,69,0,186) vs expected (128,64,0,192) at 8x8; (100,77,0,178) vs (128,64,0,192) at anisotropic 13x11. BackgroundImage actual (0,21,5,255) vs opaque black at 8x8; (0,53,12,255) vs opaque black at 13x11. Device-raster subtests have no reported failures. The non-verbose log does not print explicit PASS lines for the oracle/guard tests, so record them as no reported failures rather than claiming explicit PASS output.
- Source inspection confirms `background_test.go` contains `backgroundTestClipPolygon`, `backgroundTestAffinePixelCoverage`, and `TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap`. Older statements in this document that the geometric oracle is not implemented are superseded by this source state; do not repeat that task. The remaining work is to compare production backdrop capture and SourceGraphic edge coverage independently against the oracle, then isolate output resampling.
- Trace again shows a transformed-region sample center inside the region while both positive-weight 8x8 BackgroundAlpha taps are rejected by `inRegion`; 13x11 retains partial accepted weight. This is diagnostic evidence, not yet a normative sampling algorithm or a proven complete root cause.
- No source/test changes were made in this run, and no local Go tests were executed by the assistant. DEV-1077 remains IN_PROGRESS/P0.


## DEV-1077 — tap coverage correlation from latest rerun (2027-01-01)

- Latest main at inspection: 5d39ec8b5cdc31a54457b89701dc2710effbaca5; latest debug.log blob a6b655c7337986081b3e89b5440183e87fcc85bc (33,390 bytes). The latest commit changes only debug.log. The same targeted four-test command exits 1 with the same four filterRes integration failures and unchanged pixel values; this is a repeated reproduction, not a fix.
- The existing independent polygon oracle gives exact coverage 0 for source tap pixel (2,3)-(3,4) and 0.5 for (3,3)-(4,4). The trace for filterRes raster (2,2) reports those two positive-weight taps at weights 0.25 and 0.75 respectively, but both are rejected by the current center-in-region gate (the second tap center lies on the excluded x=2 boundary). This directly correlates the observed zero accepted tap weight with a half-covered source pixel that the center test discards.
- The oracle's own comment correctly limits its claim: exact area coverage is an independent geometric reference, not proof that bilinear reconstruction must equal area coverage. The next test should assert the production capture's chosen boundary semantics against independently computed coverage, and separately inspect output reconstruction. Do not simply multiply bilinear taps by overlap fractions without defining and testing the intended reconstruction rule.
- For the anisotropic 13x11 case, the trace still reports BackgroundAlpha accepted weightSum 0.894310; the final BackgroundAlpha and BackgroundImage pixel failures are unchanged. SourceGraphic and backdrop paths remain distinct and require separate assertions.
- No source or test files changed; no local tests were executed by the assistant. DEV-1077 remains IN_PROGRESS/P0.


## DEV-1077 — latest rerun and sampler-stage clarification (2027-01-01)

- Inspection HEAD: 5e0932941af547096af1217a5c6a1ca7ee9d9b1e; root debug.log blob d6520feefa1d5ed0d452e7faa6020529902a8abc (33,337 bytes). The commit modifies only debug.log. The recorded four-test command exits 1; both device-raster controls have no failure entries, while the two filterRes variants fail for both BackgroundAlpha and BackgroundImage. Pixel mismatches are unchanged: Alpha (117,69,0,186) and (100,77,0,178) vs (128,64,0,192); Image (0,21,5,255) and (0,53,12,255) vs opaque black.
- Latest source confirms `resampleBackgroundFilterSurfaceToRaster` in `filter.go` requires the filterRes sample center to be inside the continuous Background region, then excludes each device tap whose pixel center is outside and normalizes the retained weights. At 8x8 raster (2,2), both positive taps (2,3) and (3,3) are excluded; this is why normalization cannot recover the sample. The independent polygon oracle assigns the latter device pixel 0.5 area coverage, but this alone does not establish that bilinear reconstruction should use area-weighted taps.
- The final `resampleFilterSurfaceToDeviceWithinFloatRegion` path performs ordinary bilinear reconstruction constrained by the primitive region; its optional Background frame is documented as limiting backdrop input sampling, not final filter output reconstruction. Thus the logged output taps explain how intermediate color contamination reaches device pixel (4,1), but do not constitute a second Background-region tap mask. Earlier descriptions implying a second Background mask in output reconstruction should not be treated as current source truth.
- 13x11 BackgroundAlpha input still has accepted weightSum 0.894310; SourceGraphic independently contributes a partial-alpha edge tap (alpha 0x8f, weight 0.105690). BackgroundImage traces show colored intermediate blend output before final reconstruction. Keep input backdrop capture/resampling, SourceGraphic coverage, filter primitive blending, and final output reconstruction as separate stages.
- No source/test files changed and assistant did not run local Go tests. DEV-1077 remains IN_PROGRESS/P0. Historical entries claiming the polygon oracle is absent are superseded by the source and prior correction above.


## DEV-1077 focused affine/filterRes reproduction (2027-01-01)

- Latest inspected main HEAD: `main` (see the repository commit history); latest root `debug.log` blob: `d0d096717296785a5d45edf7085017fbd55ca03b`.
- Actual command recorded in the log: `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/filterRes-raster$' -count=1 -parallel=1 -timeout=180s .`; package exit 1.
- Failure: device pixel (4,1) is `RGBA{117,69,0,186}`, expected `RGBA{128,64,0,192}`. The in-region filterRes sample at raster (2,2) has two positive-weight taps (2,3) and (3,3), weights 0.25 and 0.75; both are excluded by the transformed region's pixel-center membership check, leaving zero accepted weight.
- Source review: `compositeSurfaceOverBackground` first captures a binary device-pixel-center mask; `resampleBackgroundFilterSurfaceToRaster` then applies pixel-center gating again to bilinear taps. The independent polygon oracle reports 0.5 area coverage for device pixel square (3,3)-(4,4), whose center is on the excluded half-open boundary. This demonstrates a fractional-coverage information loss, but does not alone define the normative filterRes reconstruction rule.
- No source/test code changes and no local Go tests executed by the assistant. The recorded user-local failure is not a passing verification. Full suite, build, vet, race, fuzz, and coverage remain unverified.
- Next targeted command (one physical line):

```bash
go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage|TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage)$' -count=1 -parallel=1 -timeout=180s .
```


## DEV-1077 — latest affine/filterRes batch (2027-01-01)

- Latest root `debug.log` blob: `867540691ddfb4edb9b8e9f1da2d99251a9bcfd5`. The log pulls source/docs through `9de89520c`; current remote main `e1b624709dbd3a7f593c1912e3b6de2f06844f6f` differs only by the added diagnostic log.
- Focused command `go test -run '^TestComposedAffineNestedSVGRegionScopesBackgroundAlpha/filterRes-raster$' -count=1 -parallel=1 -timeout=180s .` exits 1. Actual (4,1) = (117,69,0,186), expected (128,64,0,192).
- Four-test command:
  `go test -run '^(TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap|TestComposedAffineNestedSVGRegionScopesBackgroundAlpha|TestComposedAffineNestedSVGRegionScopesBackgroundImage|TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage)$' -count=1 -parallel=1 -timeout=180s .`
  exits 1. BackgroundAlpha filterRes actuals: (117,69,0,186) and (100,77,0,178), expected (128,64,0,192). BackgroundImage actuals: (0,21,5,255) and (0,53,12,255), expected opaque black. Device-raster controls have no failure entries. Oracle and synthetic SourceGraphic edge guard have no failure entries, but the log does not print explicit PASS lines.
- 8x8 trace confirms an in-region filterRes sample has zero accepted BackgroundAlpha taps (weights 0.25 and 0.75 are both excluded by pixel-center gating). 13x11 retains 0.894310 BackgroundAlpha tap weight and also includes a SourceGraphic alpha-143 tap at weight 0.105690. BackgroundImage shows the same transformed-boundary loss propagating into multiply output.
- No source/test change in the tested commit; assistant did not run local Go tests. This is recorded user-local evidence, not a local verification. Build, vet, full suite, race, fuzz, and coverage remain unverified.
- Next targeted test work: exercise the real `compositeSurfaceOverBackground` capture against the existing polygon/pixel-square oracle, then independently test filterRes reconstruction from that captured representation. Do not infer normative resampling from area coverage alone.


## DEV-1077 repeated debug.log inspection (2027-01-01)

- Inspected latest root log blob `ccb31dfe334331c69a086a7e9df2cd7cf917763e` (42,057 bytes), at remote main commit `9c5c1914fb03493d6863476a35611cf138f3ea37`.
- The log reruns the previously recorded focused BackgroundAlpha test and four-test affine/filterRes batch after pulling `b4503122`; both commands exit 1. Pixel failures are unchanged: Alpha 8×8 (117,69,0,186) vs (128,64,0,192); Alpha 13×11 (100,77,0,178) vs (128,64,0,192); Image 8×8 (0,21,5,255) vs black; Image 13×11 (0,53,12,255) vs black.
- This is repeated failing evidence, not a new source fix or passing verification. No assistant-side Go tests were run. Build, vet, full suite, race, fuzz, and coverage remain unverified.
- Next targeted test should assert the real `compositeSurfaceOverBackground` edge snapshot against the independent polygon oracle before changing filterRes reconstruction.


## DEV-1077 — independent affine coverage oracle baseline (2027-01-01)

- Latest root `debug.log` blob `750c516fa48574d6e9e7ba8e4d3906bd27291ca5` (598 bytes) records the focused command `go test -run '^TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap$' -count=1 -parallel=1 -timeout=180s .`.
- User-local result: package `ok github.com/jilieryuyi/go-svg 0.044s`, exit 0.
- Scope is limited to the independent test-local polygon/pixel-square oracle. It does not exercise production backdrop capture or filterRes reconstruction, so it does not resolve the previously recorded BackgroundAlpha/Image integration failures.
- Source inspection: `compositeSurfaceOverBackground` uses pixel-center `backgroundPixelInRegion` to gate device-pixel accumulation. Next regression should observe this real function's output for partial-overlap, full-interior, and zero-overlap pixels, compared against the independent oracle. Keep filterRes sampling as a separate subsequent test.
- No assistant-side Go test run and no production/test patch in this turn. Build, vet, full suite, race, fuzz, and coverage remain unverified.
