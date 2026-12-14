# Pattern Paint Server Acceptance Matrix

This document is a test-coverage and review checklist for Phase 1 of `docs/ROADMAP.md`. A checked item means the source tree contains focused regression coverage for the behavior; it does **not** claim that the full SVG specification is implemented or that the tests have been executed in the current environment.

## Coverage matrix

| Area | Current evidence | Status |
|---|---|---|
| Tile coordinate systems | `userSpaceOnUse`, `objectBoundingBox`, both mixed tile/content unit combinations | Regression coverage present |
| Tile geometry | x/y/width/height, non-positive dimensions, non-square and tall/wide targets, tile clipping | Regression coverage present |
| Content mapping | target object bounds, offset raster origins, non-uniform transforms, rotation and skew | Regression coverage present |
| Pattern transforms | translation, both axes, rotation, non-uniform scale, affine matrix, shear, negative coordinates, half-open tile edges, multi-level `href` inheritance and nearest-definition overrides | Regression coverage present |
| ViewBox mapping | viewBox transforms, preserveAspectRatio none/meet/slice, alignment positions, malformed values and overflow | Regression coverage present |
| Viewport percentages | root and nested viewports, non-zero viewBox origins, transformed nested viewport, boundary and overflow values | Regression coverage present |
| href inheritance | href/xlink precedence, whitespace fallback, SVG 2 template-attribute allowlist (excluding template presentation/style attributes), multi-level shadow-content inheritance from the leaf Pattern host (including currentColor and explicit child overrides), attribute overrides (including multi-level `patternUnits` / `patternContentUnits` overrides), multilevel chains, descriptive-only children, cycles, invalid references and depth limits | Regression coverage present |
| Paint composition | fill/stroke and currentColor inheritance from Pattern element and definition ancestors into tile children (without inheriting from the referencing target or ancestor group opacity), Pattern opacity, nested Pattern, gradients in Pattern content | Regression coverage present |
| Filter / Mask / ClipPath | individual combinations and a single target combining Pattern + Filter + alpha Mask + ClipPath | Regression coverage present |
| Contextual tile cache | cache key isolation by bounds and affine transform, immutable reuse, render lifetime and close | Regression coverage present |
| Failure and budget recovery | contextual cache-builder panic unwinding (regression tested), deferred cleanup for shared tile rendering and previously built tiles if a later build panics, nested Mask/ClipPath failures, temporary pixel budget exhaustion, retry and release | Regression coverage present |
| Adversarial numeric input | malformed coordinates, non-finite and overflowing matrices/bounds, empty raster bounds | Regression coverage present |

## Acceptance gates still required

These gates are deliberately separate from the regression-coverage inventory:

- [ ] Execute `go test ./...` in a working Go environment and resolve every failure.
- [ ] Execute `go vet ./...` and resolve or document findings.
- [ ] Review the implementation against the exact SVG 1.1 / SVG 2 clauses the project intends to support; record intentional unsupported behavior rather than implying full conformance.
- [ ] Add external reference-renderer comparisons for representative Pattern fixtures, especially mixed coordinate modes, viewBox/preserveAspectRatio, nested viewports, and transformed targets.
- [ ] Confirm resource limits and cache behavior under repeated renders and large but valid inputs; include race testing if the package's supported usage permits concurrent renders.
- [ ] Re-enable the CI release gate when runner allocation is available or the user asks to resume CI repair.

## Known scope boundaries

- The matrix records tested behavior, not universal SVG conformance.
- Unsupported or partially implemented SVG features must continue to fail safely and must not be silently represented as supported.
- GitHub Actions runner allocation is currently waived by the user; this waiver is not a passing test result.
- Local Go test and vet execution have not been performed as part of the remote-only GitHub editing workflow.

## Phase exit decision

**Phase 1 status: implementation and regression inventory substantially complete; acceptance is pending the gates above.**

Do not start broad Pattern feature expansion solely to increase test count. Fix concrete defects found by local execution, specification review, or reference-renderer comparison. In parallel, the next planned feature phase is Text layout and font abstraction, as outlined in `docs/ROADMAP.md`.


## Next execution slice (2026-12-14)

The regression inventory is broad enough that adding more similar href or pixel fixtures without new evidence has diminishing value. The next work is acceptance-oriented:

1. Run the complete local Go suite and static analysis in a working Go environment; classify failures as product defects, environment failures, or existing unrelated failures. The current remote-only editing path cannot execute these commands, so their status remains **not run**.
2. Perform a clause-by-clause review of the implemented Pattern subset against SVG 2 paint-server and paint-server inheritance requirements. Record each supported rule, intentional deviation, and corresponding test path here; do not infer conformance from test names.
3. Create a small deterministic fixture corpus for mixed coordinate modes, nested viewport percentages, viewBox/preserveAspectRatio, href templating, and Filter/Mask/ClipPath composition. Render the exact same fixtures with an independent reference renderer and record pixel/geometry differences, renderer/version, and any justified tolerance.
4. Exercise repeated renders and cache/resource cleanup; add race coverage only after confirming the package's concurrency contract.
5. Fix only concrete defects revealed by these checks. Keep GitHub Actions runner allocation waived as requested; do not weaken workflow definitions or report skipped checks as passing.

### Exit decision

Phase 1 remains **open**. Regression coverage is present for the listed areas, but test execution, specification review, and external-renderer comparison are still evidence gaps. Phase 2 text production work remains gated; the existing Text Layout plan is the next feature design, not permission to bypass Pattern acceptance.
