# SVG Protocol Development Status

Last updated: 2026-12-19

## Operating constraints

- Develop directly on `main`; do not create feature branches or pull requests.
- SVG 1.1 static-rendering semantics are the primary baseline; track SVG 2 additions separately.
- Keep tests grouped by module. Prefer extending the existing module test file; introduce a new file only when the existing file cannot be safely amended through the available remote editing interface.
- GitHub Actions failures are temporarily non-blocking at the user's direction. Do not weaken workflows or count skipped/failed CI as passing validation.
- Never claim runtime, full-suite, or reference-renderer success unless it was actually executed.

## Active priority

Filter Effects primitive input/subregion propagation and cross-primitive composition.

| Increment | Scope | Implementation | Regression authored | gofmt / compile | Focused / full tests | Reference comparison | Acceptance |
|---|---|---:|---:|---:|---:|---:|---:|
| L2058 | Downstream primitive receives clipped named intermediate; implicit/explicit input equivalence | Existing path under probe; no production change asserted | 100% | 0% | 0% | 0% | 0% |

L2058 regression: `filter_chain_region_test.go`, committed directly to `main` (commit `99e1282089038aef25a044958bbe13aa0717715a`). A separate focused file was used because the existing consolidated `filter_test.go` is extremely large and the remote contents API only permits whole-file replacement; this avoids a risky full-file rewrite. The test remains unexecuted.

## Next queue

1. L2059: verify the upstream named-result subregion remains clipped when the downstream primitive has a larger explicit subregion and performs a second operation.
2. L2060: verify a downstream multi-input primitive unions only the clipped intermediate bounds and the second input's own bounds.
3. L2061: audit default and explicit primitive subregions against the enclosing Filter region, including empty and negative/fractional bounds.
4. Continue the Filter + Mask + ClipPath composition matrix without duplicating existing cases.
5. Run focused Go tests, `go test ./...`, `go vet ./...`, and independent-renderer comparisons when a compatible Go environment is available.

## Scope and reporting

The goal remains 100% coverage of the explicitly defined SVG static-rendering protocol profile. No global percentage is published until the normative requirement denominator and exclusions are fixed. Parser acceptance, authored tests, executed tests, independent renderer parity, and formal acceptance remain separate evidence states.
