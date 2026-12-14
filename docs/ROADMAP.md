# Development Roadmap

This roadmap reflects the implementation recorded in `README.md` and
`docs/ENGINE_DESIGN.md`. It is an implementation plan, not a claim of full
SVG 1.1 or SVG 2.0 conformance.

## Release gates

Before starting or merging any new feature:

1. GitHub Actions must successfully allocate a runner and execute the workflow.
2. `go test ./...` must pass.
3. `go vet ./...` must pass.
4. A feature must include focused regression tests and bounded-input tests where
   it processes untrusted SVG data.
5. Keep runtime dependencies within the Go standard library and preserve the
   existing public API unless an API change is explicitly justified.

The CI workflow is currently an external blocker: recent runs fail before any
job step executes. Do not bypass tests, weaken the workflow, or treat a
pre-runner failure as a passing test result. Resolve runner allocation first.

## Phase 1 — Complete Pattern paint servers

**Status: planned; prerequisite to implementation is a green CI run.**

The existing implementation supports explicit
`patternUnits="userSpaceOnUse"` and
`patternContentUnits="userSpaceOnUse"`, bounded tile rasterization, and
periodic sampling. The following gaps remain:

- `patternUnits="objectBoundingBox"` coordinate resolution against the
  painted element's object bounds.
- `patternContentUnits="objectBoundingBox"` mapping for pattern contents.
- Pattern `viewBox` and `preserveAspectRatio` mapping.
- Local `href` inheritance, including inherited attributes and content,
  with cycle detection and bounded reference depth.
- Specification-derived tests for nested transforms, zero-sized bounds,
  percentages, opacity, clipping, and invalid/cyclic references.

Acceptance criteria:

- Coordinate systems and inheritance follow SVG-defined semantics for the
  supported subset.
- Invalid, cyclic, or over-budget references return explicit errors.
- Existing user-space pattern behavior remains unchanged.
- Focused tests, full `go test ./...`, and `go vet ./...` pass in CI.

## Phase 2 — Text layout and font abstraction

**Status: planned.**

- Define a deterministic internal text layout model without CGO or external
  runtime dependencies.
- Establish a font abstraction and explicit font lookup/fallback behavior.
- Add text positioning, baseline, anchoring, and text-span inheritance in
  incremental, testable slices.
- Keep unsupported shaping and font features explicit rather than silently
  rendering incorrect output.

Acceptance criteria include deterministic output, bounded text/font resource
usage, documented supported behavior, and regression fixtures.

## Phase 3 — SVG conformance and robustness

**Status: ongoing; expand continuously alongside feature work.**

- Build a specification-derived fixture matrix for implemented elements,
  attributes, coordinate systems, style inheritance, and error handling.
- Add golden-image comparisons with stable rasterization tolerances.
- Expand parser, renderer, image sampling, filter, and reference-resolution
  fuzz targets; keep fuzz inputs and allocations bounded.
- Add benchmarks for path flattening, strokes, patterns, text, and filters.
- Document unsupported SVG behavior and distinguish unsupported features from
  malformed input.

## Phase 4 — Filter, mask, and resource semantics

**Status: partial; continue by closing documented gaps.**

- Evaluate remaining filter primitive semantics and edge cases against
  specification-derived fixtures.
- Review filter color-interpolation behavior, primitive subregions, named
  inputs/results, and filter-region calculations.
- Expand mask coordinate systems, content units, region handling, and nested
  composition where not yet supported.
- Keep embedded raster decoding and all intermediate surfaces under explicit
  byte, pixel, dimension, and reference-depth budgets.
- Continue to reject external resource loading unless a separately designed,
  bounded, opt-in resource model is introduced.

## Phase 5 — Compatibility review and performance

**Status: planned.**

- Audit the implementation against selected SVG 1.1 and SVG 2.0 requirements.
- Publish a feature support matrix that distinguishes complete, partial, and
  unsupported behavior.
- Run the full test, vet, fuzz smoke-test, golden-image, and benchmark suites.
- Review API compatibility, memory budgets, and error behavior before release.

## Working sequence

Work directly on `main`, with one commit per independent improvement.
After each change, inspect the resulting commit and its GitHub Actions run.
Do not begin the next feature phase until the CI release gates above are green.
