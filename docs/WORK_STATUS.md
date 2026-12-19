# SVG Protocol Development Status

Last updated: 2026-12-20

## Current verified checkpoint

- Active branch: `main`; branch inventory currently contains only `main`.
- Current HEAD: `77ff65e0a223b9b64823e53e5f7824ad6b205bc5` (`docs: record L2193 validation-first checkpoint`).
- Latest implementation increment: L2192, `feSpotLight.specularExponent` now follows unrestricted finite SVG `<number>` semantics; the distinct `feSpecularLighting.specularExponent` 1–128 constraint remains.
- Recent implementation increments L2188–L2192 cover ComponentTransfer table/discrete defaults, duplicate channel precedence, lighting `kernelUnitLength` fallback, signed `surfaceScale`, and Spotlight focus exponent semantics.
- Current code/test evidence is authored and committed; local Go formatting, compilation, focused/full test execution, and independent renderer comparison have not been verified in this session. Do not report these increments as accepted.
- GitHub Actions workflow `.github/workflows/go.yml` is active and unchanged. Latest push run #17346 (ID `50510604094`) targets current HEAD and has status `queued`; its sole `test` job has no steps. Run #17345 (ID `50510598671`) and older runs are also queued, with no diagnostics or failure to fix yet.
- The prior CLI import mismatch was corrected on 2026-12-19, but the correction is not yet CI-verified. Do not change or weaken CI to mask the runner queue.

## Operating constraints

- Develop directly on `main`; do not create feature branches or pull requests.
- SVG 1.1 static-rendering semantics are the primary baseline; track SVG 2 additions separately.
- Keep tests grouped by module. Prefer extending the existing module test file; introduce a new file only when the existing file cannot be safely amended through the available remote editing interface.
- GitHub Actions failures are temporarily non-blocking at the user's direction. Do not weaken workflows or count skipped/failed CI as passing validation.
- Never claim runtime, full-suite, or reference-renderer success unless it was actually executed.

## Active priority

**Validation-first gate:** the recent Filter Effects batch is already authored on `main`; Actions is queued rather than failed, so no CI error log exists to patch. Re-check the queue and validate the committed batch before adding speculative or duplicate cases.

| Increment | Scope | Implementation / regression | Formatting / compile | Focused / full tests | Independent renderer | Acceptance |
|---|---|---|---:|---:|---:|---:|
| L2186 | Empty/whitespace `flood-color` and `flood-opacity` fallback | Implemented; grouped public-Render tests in `filter_test.go` | Pending | Pending | Pending | 0% |
| L2187 | Filter Effects enum/presence consistency | Source audit; no duplicate tests added | Pending | Pending | Pending | Pending |
| L2188 | `feComponentTransfer` table/discrete empty-list semantics | Implemented; grouped parser regressions | Pending | Pending | Pending | 0% |
| L2189 | Duplicate `feComponentTransfer` channel precedence | Corrected contradictory test; retained last-wins regression | Pending | Pending | Pending | 0% |
| L2190 | Lighting `kernelUnitLength` zero/negative fallback | Implemented; grouped parser regressions | Pending | Pending | Pending | 0% |
| L2191 | Signed finite `surfaceScale` | Implemented; parser/render regressions | Pending | Pending | Pending | 0% |
| L2192 | `feSpotLight.specularExponent` unrestricted finite number | Implemented; parser and attenuation formula regressions | Pending | Pending | Pending | 0% |
| L2193 | Validation gate: current HEAD, CLI module path, Actions runner availability | Inspect run #17346; no code change until a concrete defect is observed | Pending | Pending | Pending | Pending |

**Next execution sequence:** (1) re-check run #17346 and its job; (2) if it starts, inspect both `go test ./...` and `go vet ./...` logs and fix concrete failures; (3) if the queue remains unavailable, run focused tests in a verified Go-capable checkout, then `go test ./...` and `go vet ./...`; (4) resume clause-by-clause Filter Effects audit and independent-renderer comparison. Keep related tests in `filter_test.go`; do not add one-case files.


