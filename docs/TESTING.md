# Go-SVG testing guide

## Scope and baseline

- Repository: https://github.com/jilieryuyi/go-svg
- Required branch: `main`
- Go module baseline: `go 1.26.0` (use the project's supported Go 1.26 toolchain)
- Standards: SVG 2 primary; SVG 1.1 Second Edition tracked separately.
- This guide records test commands and evidence status. A source file or test existing is not a passing test.

## User command-format preference (mandatory)

- Never give the user a bundled shell script for routine or focused Go tests. In particular, do not prepend `git pull`, combine setup and test execution, or add shell pipelines, redirection, `tee`, or log-file capture to a test instruction.
- When diagnostic environment variables are needed, provide their assignments as separate setup commands first (for example, set `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` in the user's shell), then provide only the plain `go test ...` command.
- Keep the test instruction to the `go test` command itself. It is acceptable to ask the user to print or inspect environment-variable values separately when diagnostically useful, but do not wrap the test in logging or shell plumbing.
- Apply this rule to all future Go-SVG work, including regression tests, build checks, and verification follow-ups. Do not reintroduce the old compound command style.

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
- **Diagnostic setup:** Set `GO_SVG_TEMP_PIXEL_TRACE=1` in the shell as a separate command.
- **Test command:**

```bash
go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=180s .
```

- Inspect the test's diagnostic output directly. Compare primitive-enter/exit/skip events and the `used` reservation values across the first attempt and retry. Do not increase the fixture budget or weaken its expected failure until the peak allocation sequence is understood.
- **Evidence boundary:** This is a user-reported FAIL. The trace rerun is pending; no Go command was executed by the remote GitHub editing environment.


## User-reported nested feImage retry and backdrop-isolation failures (2026-12-28)

- **Command scope:** five focused regressions covering mixed New/Accumulate retry, contextual Pattern cache retention, multi-level BackgroundAlpha retry, nested backdrop isolation, and dual BackgroundImage/BackgroundAlpha reads.
- **Reported FAIL details:**
  - `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`: retry allocation rejected by `ErrTemporaryPixelLimit` at `background_test.go:6359`.
  - `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`: retry rejected by `ErrTemporaryPixelLimit` at `background_test.go:6808`.
  - `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`: four pixels changed from the expected half-alpha red caller backdrop; actual pixel reported as `RGBA{0xac,0x60,0x68,0xb4}`.
  - No failure was printed for the contextual Pattern cache test or the single BackgroundImage/BackgroundAlpha isolation test in this user-provided output; this is not an independent PASS record.
- **Diagnostic setup:** Set each variable separately in the shell:

```bash
GO_SVG_TEMP_PIXEL_TRACE=1
GO_SVG_PATTERN_TRACE_ID=feimage
```

- **Test command:**

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' -count=1 -parallel=1 -v -timeout=300s .
```

- **Trace interpretation:** correlate `primitive-enter/exit/skip` and live pixel reservations with `background-stack` snapshot/scope transitions, `snapshot-publication-discarded`, `snapshot-published`, and `background-surface` allocation/rollback events. Identify the first unexpected transition or rejected allocation. Do not relax backdrop pixel assertions or raise the budget to mask the failure.
- **Evidence boundary:** This is a user-reported FAIL. Correlated trace rerun pending; no Go command was executed by the remote editing environment.


## User-reported static analysis checkpoint (2026-12-28)

- **Command:** `go vet ./...`
- **Result:** PASS, exit code 0, as reported by the user in the Go 1.26.5 environment.
- **Scope:** Static analysis only. This result does not establish test execution success, build success, rendering correctness, or SVG conformance.
- **Outstanding regression:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` previously failed during retry with `ErrTemporaryPixelLimit`. Background rollback/callback lifecycle tests and nested feImage retry behavior still require functional test execution. If retry fails, preserve the full `GO_SVG_TEMP_PIXEL_TRACE=1` output; do not raise the pixel budget or weaken assertions.


## User-reported nested feImage regression rerun (2026-12-28, DEV-1059)

The five-test run failed again:

- Mixed-scope outer-failure retry: `ErrTemporaryPixelLimit` at `background_test.go:6359`.
- Multi-level BackgroundAlpha retry: `ErrTemporaryPixelLimit` at `background_test.go:6808`.
- Nested backdrop isolation: actual `RGBA(0x83,0x46,0x86,0xc3)` instead of the original half-alpha red backdrop.
- Dual-backdrop isolation: actual `RGBA(0xac,0x60,0x68,0xb4)` instead of the original half-alpha red backdrop.
- The Pattern-cache test was not reported as failing in this combined output; this is not an independent PASS.

The reported command did not enable the opt-in trace variables, so it provides no allocation rejection stack or correlated Background/cache lifecycle events. Re-run with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` before changing production semantics. Do not increase the temporary pixel limit or weaken assertions. No production fix or new functional PASS is claimed.


## Full-suite regression report (2026-12-28, DEV-1060)

User-reported command `go test ./... -count=1 -timeout=300s` failed. Visible failures include composed-affine nested SVG BackgroundAlpha/BackgroundImage filterRes pixel mismatches; a nested New-group BackgroundImage publication alpha mismatch (192 vs approximately 239); nested feImage retry budget failures; caller-backdrop contamination in multi-level nested feImage reads; and a composed rotation/shear BackgroundAlpha publication alpha mismatch (210 vs approximately 220). The report was truncated during `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry`, so no claim is made about the unseen tail.

These symptoms span affine/filterRes sampling, nested New-scope publication, feImage read isolation, and retry surface lifetime. A shared lifecycle cause is possible but unproven. The full-suite command did not enable diagnostic tracing. Next run a focused subset with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage`; inspect and share the command output directly. Do not change the pixel budget or weaken assertions. No production fix or new functional PASS is claimed.


## Background rollback lifecycle group (2026-12-28, DEV-1061)

The user-reported seven-test command exited 1. Only `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` was reported failing, at the retry after the expected first failure: allocating an SVG Filter intermediate raster returned `ErrTemporaryPixelLimit`. The other six lifecycle tests were not listed as failures in this combined run; they have not been independently rerun.

The failing fixture checks that temporary pixel reservations return to its baseline and that Background/filter/feImage stacks are restored before retry. Therefore the remaining failure cannot be labeled a simple counter leak from this output alone. The exact retry allocation peak and live surfaces remain unknown because the command did not enable `GO_SVG_TEMP_PIXEL_TRACE=1`. Run the single test with both existing trace switches; do not increase the budget or relax the fixture.
 -count=1 -parallel=1 -v -timeout=180s .
```

- inspect and share the trace output directly. Compare primitive-enter/exit/skip events and the `used` reservation values across the first attempt and retry. Do not increase the fixture budget or weaken its expected failure until the peak allocation sequence is understood.
- **Evidence boundary:** This is a user-reported FAIL. The trace rerun is pending; no Go command was executed by the remote GitHub editing environment.


## User-reported nested feImage retry and backdrop-isolation failures (2026-12-28)

- **Command scope:** five focused regressions covering mixed New/Accumulate retry, contextual Pattern cache retention, multi-level BackgroundAlpha retry, nested backdrop isolation, and dual BackgroundImage/BackgroundAlpha reads.
- **Reported FAIL details:**
  - `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`: retry allocation rejected by `ErrTemporaryPixelLimit` at `background_test.go:6359`.
  - `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`: retry rejected by `ErrTemporaryPixelLimit` at `background_test.go:6808`.
  - `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`: four pixels changed from the expected half-alpha red caller backdrop; actual pixel reported as `RGBA{0xac,0x60,0x68,0xb4}`.
  - No failure was printed for the contextual Pattern cache test or the single BackgroundImage/BackgroundAlpha isolation test in this user-provided output; this is not an independent PASS record.
- **Next diagnostic command:**

```bash
set -o pipefail

git pull --ff-only origin main

GO_SVG_TEMP_PIXEL_TRACE=1 GO_SVG_PATTERN_TRACE_ID=1 go test \\
  -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' \\
  -count=1 -parallel=1 -v -timeout=300s . \\
  2>&1 | tee /tmp/go-svg-nested-feimage-correlated-trace.log
```

- **Trace interpretation:** correlate `primitive-enter/exit/skip` and live pixel reservations with `background-stack` snapshot/scope transitions, `snapshot-publication-discarded`, `snapshot-published`, and `background-surface` allocation/rollback events. Identify the first unexpected transition or rejected allocation. Do not relax backdrop pixel assertions or raise the budget to mask the failure.
- **Evidence boundary:** This is a user-reported FAIL. Correlated trace rerun pending; no Go command was executed by the remote editing environment.


## User-reported static analysis checkpoint (2026-12-28)

- **Command:** `go vet ./...`
- **Result:** PASS, exit code 0, as reported by the user in the Go 1.26.5 environment.
- **Scope:** Static analysis only. This result does not establish test execution success, build success, rendering correctness, or SVG conformance.
- **Outstanding regression:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` previously failed during retry with `ErrTemporaryPixelLimit`. Background rollback/callback lifecycle tests and nested feImage retry behavior still require functional test execution. If retry fails, preserve the full `GO_SVG_TEMP_PIXEL_TRACE=1` output; do not raise the pixel budget or weaken assertions.


## User-reported nested feImage regression rerun (2026-12-28, DEV-1059)

The five-test run failed again:

- Mixed-scope outer-failure retry: `ErrTemporaryPixelLimit` at `background_test.go:6359`.
- Multi-level BackgroundAlpha retry: `ErrTemporaryPixelLimit` at `background_test.go:6808`.
- Nested backdrop isolation: actual `RGBA(0x83,0x46,0x86,0xc3)` instead of the original half-alpha red backdrop.
- Dual-backdrop isolation: actual `RGBA(0xac,0x60,0x68,0xb4)` instead of the original half-alpha red backdrop.
- The Pattern-cache test was not reported as failing in this combined output; this is not an independent PASS.

The reported command did not enable the opt-in trace variables, so it provides no allocation rejection stack or correlated Background/cache lifecycle events. Re-run with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` before changing production semantics. Do not increase the temporary pixel limit or weaken assertions. No production fix or new functional PASS is claimed.


## Full-suite regression report (2026-12-28, DEV-1060)

User-reported command `go test ./... -count=1 -timeout=300s` failed. Visible failures include composed-affine nested SVG BackgroundAlpha/BackgroundImage filterRes pixel mismatches; a nested New-group BackgroundImage publication alpha mismatch (192 vs approximately 239); nested feImage retry budget failures; caller-backdrop contamination in multi-level nested feImage reads; and a composed rotation/shear BackgroundAlpha publication alpha mismatch (210 vs approximately 220). The report was truncated during `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry`, so no claim is made about the unseen tail.

These symptoms span affine/filterRes sampling, nested New-scope publication, feImage read isolation, and retry surface lifetime. A shared lifecycle cause is possible but unproven. The full-suite command did not enable diagnostic tracing. Next run a focused subset with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage`; inspect and share the command output directly. Do not change the pixel budget or weaken assertions. No production fix or new functional PASS is claimed.


## Background rollback lifecycle group (2026-12-28, DEV-1061)

The user-reported seven-test command exited 1. Only `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` was reported failing, at the retry after the expected first failure: allocating an SVG Filter intermediate raster returned `ErrTemporaryPixelLimit`. The other six lifecycle tests were not listed as failures in this combined run; they have not been independently rerun.

The failing fixture checks that temporary pixel reservations return to its baseline and that Background/filter/feImage stacks are restored before retry. Therefore the remaining failure cannot be labeled a simple counter leak from this output alone. The exact retry allocation peak and live surfaces remain unknown because the command did not enable `GO_SVG_TEMP_PIXEL_TRACE=1`. Run the single test with both existing trace switches; do not increase the budget or relax the fixture.
 -count=1 -parallel=1 -v -timeout=300s .
```

- **Trace interpretation:** correlate `primitive-enter/exit/skip` and live pixel reservations with `background-stack` snapshot/scope transitions, `snapshot-publication-discarded`, `snapshot-published`, and `background-surface` allocation/rollback events. Identify the first unexpected transition or rejected allocation. Do not relax backdrop pixel assertions or raise the budget to mask the failure.
- **Evidence boundary:** This is a user-reported FAIL. Correlated trace rerun pending; no Go command was executed by the remote editing environment.


## User-reported static analysis checkpoint (2026-12-28)

- **Command:** `go vet ./...`
- **Result:** PASS, exit code 0, as reported by the user in the Go 1.26.5 environment.
- **Scope:** Static analysis only. This result does not establish test execution success, build success, rendering correctness, or SVG conformance.
- **Outstanding regression:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` previously failed during retry with `ErrTemporaryPixelLimit`. Background rollback/callback lifecycle tests and nested feImage retry behavior still require functional test execution. If retry fails, preserve the full `GO_SVG_TEMP_PIXEL_TRACE=1` output; do not raise the pixel budget or weaken assertions.


## User-reported nested feImage regression rerun (2026-12-28, DEV-1059)

The five-test run failed again:

- Mixed-scope outer-failure retry: `ErrTemporaryPixelLimit` at `background_test.go:6359`.
- Multi-level BackgroundAlpha retry: `ErrTemporaryPixelLimit` at `background_test.go:6808`.
- Nested backdrop isolation: actual `RGBA(0x83,0x46,0x86,0xc3)` instead of the original half-alpha red backdrop.
- Dual-backdrop isolation: actual `RGBA(0xac,0x60,0x68,0xb4)` instead of the original half-alpha red backdrop.
- The Pattern-cache test was not reported as failing in this combined output; this is not an independent PASS.

The reported command did not enable the opt-in trace variables, so it provides no allocation rejection stack or correlated Background/cache lifecycle events. Re-run with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` before changing production semantics. Do not increase the temporary pixel limit or weaken assertions. No production fix or new functional PASS is claimed.


## Full-suite regression report (2026-12-28, DEV-1060)

User-reported command `go test ./... -count=1 -timeout=300s` failed. Visible failures include composed-affine nested SVG BackgroundAlpha/BackgroundImage filterRes pixel mismatches; a nested New-group BackgroundImage publication alpha mismatch (192 vs approximately 239); nested feImage retry budget failures; caller-backdrop contamination in multi-level nested feImage reads; and a composed rotation/shear BackgroundAlpha publication alpha mismatch (210 vs approximately 220). The report was truncated during `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry`, so no claim is made about the unseen tail.

These symptoms span affine/filterRes sampling, nested New-scope publication, feImage read isolation, and retry surface lifetime. A shared lifecycle cause is possible but unproven. The full-suite command did not enable diagnostic tracing. Next run a focused subset with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage`; inspect and share the command output directly. Do not change the pixel budget or weaken assertions. No production fix or new functional PASS is claimed.


## Background rollback lifecycle group (2026-12-28, DEV-1061)

The user-reported seven-test command exited 1. Only `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` was reported failing, at the retry after the expected first failure: allocating an SVG Filter intermediate raster returned `ErrTemporaryPixelLimit`. The other six lifecycle tests were not listed as failures in this combined run; they have not been independently rerun.

The failing fixture checks that temporary pixel reservations return to its baseline and that Background/filter/feImage stacks are restored before retry. Therefore the remaining failure cannot be labeled a simple counter leak from this output alone. The exact retry allocation peak and live surfaces remain unknown because the command did not enable `GO_SVG_TEMP_PIXEL_TRACE=1`. Run the single test with both existing trace switches; do not increase the budget or relax the fixture.
 -count=1 -parallel=1 -v -timeout=180s .
```

- inspect and share the trace output directly. Compare primitive-enter/exit/skip events and the `used` reservation values across the first attempt and retry. Do not increase the fixture budget or weaken its expected failure until the peak allocation sequence is understood.
- **Evidence boundary:** This is a user-reported FAIL. The trace rerun is pending; no Go command was executed by the remote GitHub editing environment.


## User-reported nested feImage retry and backdrop-isolation failures (2026-12-28)

- **Command scope:** five focused regressions covering mixed New/Accumulate retry, contextual Pattern cache retention, multi-level BackgroundAlpha retry, nested backdrop isolation, and dual BackgroundImage/BackgroundAlpha reads.
- **Reported FAIL details:**
  - `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`: retry allocation rejected by `ErrTemporaryPixelLimit` at `background_test.go:6359`.
  - `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`: retry rejected by `ErrTemporaryPixelLimit` at `background_test.go:6808`.
  - `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`: four pixels changed from the expected half-alpha red caller backdrop; actual pixel reported as `RGBA{0xac,0x60,0x68,0xb4}`.
  - No failure was printed for the contextual Pattern cache test or the single BackgroundImage/BackgroundAlpha isolation test in this user-provided output; this is not an independent PASS record.
- **Next diagnostic command:**

```bash
GO_SVG_TEMP_PIXEL_TRACE=1
GO_SVG_PATTERN_TRACE_ID=feimage
```

Then run the tests separately:

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)

- **Trace interpretation:** correlate `primitive-enter/exit/skip` and live pixel reservations with `background-stack` snapshot/scope transitions, `snapshot-publication-discarded`, `snapshot-published`, and `background-surface` allocation/rollback events. Identify the first unexpected transition or rejected allocation. Do not relax backdrop pixel assertions or raise the budget to mask the failure.
- **Evidence boundary:** This is a user-reported FAIL. Correlated trace rerun pending; no Go command was executed by the remote editing environment.


## User-reported static analysis checkpoint (2026-12-28)

- **Command:** `go vet ./...`
- **Result:** PASS, exit code 0, as reported by the user in the Go 1.26.5 environment.
- **Scope:** Static analysis only. This result does not establish test execution success, build success, rendering correctness, or SVG conformance.
- **Outstanding regression:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` previously failed during retry with `ErrTemporaryPixelLimit`. Background rollback/callback lifecycle tests and nested feImage retry behavior still require functional test execution. If retry fails, preserve the full `GO_SVG_TEMP_PIXEL_TRACE=1` output; do not raise the pixel budget or weaken assertions.


## User-reported nested feImage regression rerun (2026-12-28, DEV-1059)

The five-test run failed again:

- Mixed-scope outer-failure retry: `ErrTemporaryPixelLimit` at `background_test.go:6359`.
- Multi-level BackgroundAlpha retry: `ErrTemporaryPixelLimit` at `background_test.go:6808`.
- Nested backdrop isolation: actual `RGBA(0x83,0x46,0x86,0xc3)` instead of the original half-alpha red backdrop.
- Dual-backdrop isolation: actual `RGBA(0xac,0x60,0x68,0xb4)` instead of the original half-alpha red backdrop.
- The Pattern-cache test was not reported as failing in this combined output; this is not an independent PASS.

The reported command did not enable the opt-in trace variables, so it provides no allocation rejection stack or correlated Background/cache lifecycle events. Re-run with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` before changing production semantics. Do not increase the temporary pixel limit or weaken assertions. No production fix or new functional PASS is claimed.


## Full-suite regression report (2026-12-28, DEV-1060)

User-reported command `go test ./... -count=1 -timeout=300s` failed. Visible failures include composed-affine nested SVG BackgroundAlpha/BackgroundImage filterRes pixel mismatches; a nested New-group BackgroundImage publication alpha mismatch (192 vs approximately 239); nested feImage retry budget failures; caller-backdrop contamination in multi-level nested feImage reads; and a composed rotation/shear BackgroundAlpha publication alpha mismatch (210 vs approximately 220). The report was truncated during `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry`, so no claim is made about the unseen tail.

These symptoms span affine/filterRes sampling, nested New-scope publication, feImage read isolation, and retry surface lifetime. A shared lifecycle cause is possible but unproven. The full-suite command did not enable diagnostic tracing. Next run a focused subset with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage`; inspect and share the command output directly. Do not change the pixel budget or weaken assertions. No production fix or new functional PASS is claimed.


## Background rollback lifecycle group (2026-12-28, DEV-1061)

The user-reported seven-test command exited 1. Only `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` was reported failing, at the retry after the expected first failure: allocating an SVG Filter intermediate raster returned `ErrTemporaryPixelLimit`. The other six lifecycle tests were not listed as failures in this combined run; they have not been independently rerun.

The failing fixture checks that temporary pixel reservations return to its baseline and that Background/filter/feImage stacks are restored before retry. Therefore the remaining failure cannot be labeled a simple counter leak from this output alone. The exact retry allocation peak and live surfaces remain unknown because the command did not enable `GO_SVG_TEMP_PIXEL_TRACE=1`. Run the single test with both existing trace switches; do not increase the budget or relax the fixture.
 -count=1 -parallel=1 -v -timeout=300s .
```

- **Trace interpretation:** correlate `primitive-enter/exit/skip` and live pixel reservations with `background-stack` snapshot/scope transitions, `snapshot-publication-discarded`, `snapshot-published`, and `background-surface` allocation/rollback events. Identify the first unexpected transition or rejected allocation. Do not relax backdrop pixel assertions or raise the budget to mask the failure.
- **Evidence boundary:** This is a user-reported FAIL. Correlated trace rerun pending; no Go command was executed by the remote editing environment.


## User-reported static analysis checkpoint (2026-12-28)

- **Command:** `go vet ./...`
- **Result:** PASS, exit code 0, as reported by the user in the Go 1.26.5 environment.
- **Scope:** Static analysis only. This result does not establish test execution success, build success, rendering correctness, or SVG conformance.
- **Outstanding regression:** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` previously failed during retry with `ErrTemporaryPixelLimit`. Background rollback/callback lifecycle tests and nested feImage retry behavior still require functional test execution. If retry fails, preserve the full `GO_SVG_TEMP_PIXEL_TRACE=1` output; do not raise the pixel budget or weaken assertions.


## User-reported nested feImage regression rerun (2026-12-28, DEV-1059)

The five-test run failed again:

- Mixed-scope outer-failure retry: `ErrTemporaryPixelLimit` at `background_test.go:6359`.
- Multi-level BackgroundAlpha retry: `ErrTemporaryPixelLimit` at `background_test.go:6808`.
- Nested backdrop isolation: actual `RGBA(0x83,0x46,0x86,0xc3)` instead of the original half-alpha red backdrop.
- Dual-backdrop isolation: actual `RGBA(0xac,0x60,0x68,0xb4)` instead of the original half-alpha red backdrop.
- The Pattern-cache test was not reported as failing in this combined output; this is not an independent PASS.

The reported command did not enable the opt-in trace variables, so it provides no allocation rejection stack or correlated Background/cache lifecycle events. Re-run with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage` before changing production semantics. Do not increase the temporary pixel limit or weaken assertions. No production fix or new functional PASS is claimed.


## Full-suite regression report (2026-12-28, DEV-1060)

User-reported command `go test ./... -count=1 -timeout=300s` failed. Visible failures include composed-affine nested SVG BackgroundAlpha/BackgroundImage filterRes pixel mismatches; a nested New-group BackgroundImage publication alpha mismatch (192 vs approximately 239); nested feImage retry budget failures; caller-backdrop contamination in multi-level nested feImage reads; and a composed rotation/shear BackgroundAlpha publication alpha mismatch (210 vs approximately 220). The report was truncated during `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry`, so no claim is made about the unseen tail.

These symptoms span affine/filterRes sampling, nested New-scope publication, feImage read isolation, and retry surface lifetime. A shared lifecycle cause is possible but unproven. The full-suite command did not enable diagnostic tracing. Next run a focused subset with both `GO_SVG_TEMP_PIXEL_TRACE=1` and `GO_SVG_PATTERN_TRACE_ID=feimage`; inspect and share the command output directly. Do not change the pixel budget or weaken assertions. No production fix or new functional PASS is claimed.


## Background rollback lifecycle group (2026-12-28, DEV-1061)

The user-reported seven-test command exited 1. Only `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` was reported failing, at the retry after the expected first failure: allocating an SVG Filter intermediate raster returned `ErrTemporaryPixelLimit`. The other six lifecycle tests were not listed as failures in this combined run; they have not been independently rerun.

The failing fixture checks that temporary pixel reservations return to its baseline and that Background/filter/feImage stacks are restored before retry. Therefore the remaining failure cannot be labeled a simple counter leak from this output alone. The exact retry allocation peak and live surfaces remain unknown because the command did not enable `GO_SVG_TEMP_PIXEL_TRACE=1`. Run the single test with both existing trace switches; do not increase the budget or relax the fixture.


## Test command format correction (2026-12-29)

The earlier diagnostic examples in this guide used compound shell commands with `git pull`, `set -o pipefail`, redirection, and `tee`. Those examples are superseded by the mandatory user command-format preference above. Do not copy or reuse those forms. Environment setup and the plain Go test command must be separate steps; test commands must not include output redirection or log capture.
