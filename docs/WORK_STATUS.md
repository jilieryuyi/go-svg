# SVG Protocol Development Status

Last updated: 2026-12-20

## Current verified checkpoint

- Active branch: `main`; branch inventory currently contains only `main`.
- Latest implementation commits: `2ed2167` (SpotLight overflow saturation) and `aa7148d` (grouped regression tests); subsequent documentation commits reconcile the clause ledger and progress records.
- Latest implementation increment: L2193, finite saturation for extreme negative `feSpotLight.specularExponent` values; L2192's unrestricted finite-number semantics remain intact, while `feSpecularLighting.specularExponent` retains its separate 1–128 constraint.
- Recent implementation increments L2188–L2193 cover ComponentTransfer table/discrete defaults, duplicate channel precedence, lighting `kernelUnitLength` fallback, signed `surfaceScale`, Spotlight focus exponent semantics, and overflow-safe rendering.
- Current code/test evidence is authored and committed; local Go formatting, compilation, focused/full test execution, and independent renderer comparison have not been verified in this session. Do not report these increments as accepted.
- GitHub Actions workflow `.github/workflows/go.yml` is active and unchanged. Run #17348 (ID `50510653111`) targets the pre-L2193 head and remains `queued`; its `test` job has zero steps and no logs. Earlier runs #17344–#17347 are also queued. New L2193/source and documentation commits will have their own push runs; no diagnostics are available to repair yet.
- The prior CLI import mismatch was corrected on 2026-12-19, but the correction is not yet CI-verified. Do not change or weaken CI to mask the runner queue.

## Operating constraints

- Develop directly on `main`; do not create feature branches or pull requests.
- SVG 1.1 static-rendering semantics are the primary baseline; track SVG 2 additions separately.
- Keep tests grouped by module. Prefer extending the existing module test file; introduce a new file only when the existing file cannot be safely amended through the available remote editing interface.
- GitHub Actions failures are temporarily non-blocking at the user's direction. Do not weaken workflows or count skipped/failed CI as passing validation.
- Never claim runtime, full-suite, or reference-renderer success unless it was actually executed.

## Active priority

**Validation-first gate:** L2193 fixes a concrete numerical overflow in Spotlight focus evaluation. The full L2186–L2193 batch is committed on `main`; Actions is queued rather than failed, so no CI error log exists to patch. Re-check the queue and validate the committed batch before adding speculative or duplicate cases.

| Increment | Scope | Implementation / regression | Formatting / compile | Focused / full tests | Independent renderer | Acceptance |
|---|---|---|---:|---:|---:|---:|
| L2186 | Empty/whitespace `flood-color` and `flood-opacity` fallback | Implemented; grouped public-Render tests in `filter_test.go` | Pending | Pending | Pending | 0% |
| L2187 | Filter Effects enum/presence consistency | Source audit; no duplicate tests added | Pending | Pending | Pending | Pending |
| L2188 | `feComponentTransfer` table/discrete empty-list semantics | Implemented; grouped parser regressions | Pending | Pending | Pending | 0% |
| L2189 | Duplicate `feComponentTransfer` channel precedence | Corrected contradictory test; retained last-wins regression | Pending | Pending | Pending | 0% |
| L2190 | Lighting `kernelUnitLength` zero/negative fallback | Implemented; grouped parser regressions | Pending | Pending | Pending | 0% |
| L2191 | Signed finite `surfaceScale` | Implemented; parser/render regressions | Pending | Pending | Pending | 0% |
| L2192 | `feSpotLight.specularExponent` unrestricted finite number | Implemented; parser and attenuation formula regressions | Pending | Pending | Pending | 0% |
| L2193 | Negative finite Spotlight focus exponent overflow | Clamp only unrepresentable positive focus factors; grouped helper + diffuse/specular render regressions | Authored | Pending | Pending | Pending |

**Next execution sequence:** (1) re-check the newest push run for L2193; (2) if a runner starts, inspect `go test ./...` and `go vet ./...` logs and fix concrete failures; (3) otherwise obtain a working Go checkout and run focused Lighting tests, the full suite, and vet; (4) compare negative Spotlight exponent and cone behavior against an independent SVG renderer; (5) resume clause-by-clause Filter Effects audit. Keep related tests in `filter_test.go`; do not add one-case files.


