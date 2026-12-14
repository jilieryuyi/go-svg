# Development Roadmap

This roadmap reflects the implementation recorded in `README.md`, `docs/ENGINE_DESIGN.md`, and the current source tree. It is an implementation plan, not a claim of full SVG 1.1 or SVG 2.0 conformance.

## Development validation policy

GitHub Actions has repeatedly failed before assigning a hosted runner (latest recorded evidence: push run #1263, with runner ID 0, no runner name, and no executed steps). The user has explicitly requested that this infrastructure issue be temporarily ignored so feature development can continue. Do not change or weaken the workflow to hide the problem.

During this temporary waiver:
- Continue implementation directly on `main`; do not create branches or pull requests.
- Add focused regression tests and bounded-input tests for untrusted SVG data.
- Run local `go test ./...` and `go vet ./...` whenever a working Go environment is available; report precisely which checks actually ran.
- Treat unavailable GitHub Actions results as an infrastructure limitation, not as evidence that code passed or failed.
- Keep runtime dependencies within the Go standard library and preserve the existing public API unless an API change is explicitly justified.
- Revisit the CI release gate when the user asks or runner allocation becomes available.

## Phase 1 — Complete Pattern paint servers

**Status: partially implemented; feature work is active under the temporary CI waiver.**

Implemented in the current source and regression suite:

- Bounded tile rasterization, periodic sampling, and aggregate pattern-count/pixel budgets.
- `patternUnits="userSpaceOnUse"` and `patternUnits="objectBoundingBox"` for matching supported content coordinate modes.
- Object-bounding-box-relative tile coordinates and percentages.
- Pattern transforms.
- Pattern `viewBox` and `preserveAspectRatio` mapping, including `none`, `meet`, and `slice` alignment behavior.
- Local `href` / `xlink:href` inheritance of attributes and children, including descriptive-only child handling and cycle/depth protection.
- Nested pattern paint servers and cycle termination.
- Pattern fills and strokes, opacity, and gradient content within tiles.

Remaining work:

- Support `patternContentUnits="objectBoundingBox"` independently of `patternUnits`, including mixed coordinate modes; do not silently approximate unsupported combinations.
- Added a two-direction regression matrix confirming that both mixed combinations (`userSpaceOnUse` tile with `objectBoundingBox` content, and the reverse) remain transparent rather than being incorrectly rasterized as a shared tile. The implementation remains intentionally unsupported until target-contextual content rendering is available.
- Verify content coordinate transforms for target bounds, nested transforms, non-square geometry, and zero-sized bounds.
- `userSpaceOnUse` x/y/width/height percentage coordinates now resolve against the active root viewport basis, including the viewBox origin for positional coordinates; continue validating nested viewport and transformed-context behavior.
- Implement mixed `patternUnits` / `patternContentUnits` with target-contextual content rendering. Preserve the shared-tile path for matching coordinate modes and budget any target-specific intermediate surfaces.
- Added exact `floatBounds` propagation through fill/stroke paint sampling. Rectangles and ellipses use analytic bounds, polygons use their source vertices, and paths use analytic path extrema; Gradient and Pattern object-bounding-box mapping no longer depends on integer raster rectangles.
- Added fractional-bound unit coverage and an end-to-end path-fill fixture proving Pattern sampling can select a different texel than rounded integer bounds. Local test execution remains outstanding.
- Added independent `patternContentUnits` metadata and a target-content transform helper: object-bounding-box content maps through exact fractional target bounds and then the target CTM, while user-space content uses the target CTM directly. This transform remains separate from tile placement and `patternTransform`.
- Added unit coverage for fractional bounds, shear/non-uniform target transforms, user-space passthrough, degenerate bounds, and non-finite target matrices. The helper is not yet connected to content rasterization; mixed modes remain unsupported.
- Added direct regression coverage proving the target-content transform rejects finite endpoint pairs whose derived width or height overflows, independently of the contextual cache-key guard. Mixed coordinate modes remain disabled until the bounded contextual rendering path is integrated.
- Added a render-operation-scoped target-context cache primitive. Its key includes definition identity, exact float bounds, complete target matrix, viewport basis, and output scale; its limits are 64 entries and 4 million aggregate pixels, with reservations released at close. The cache is currently infrastructure only and is not yet connected to rendering. The cache also rejects same-key lookups with a different raster rectangle, with a regression test. A separate key-completeness regression test independently changes all 16 target-context inputs (target bounds, affine transform, viewport basis, and output scale). The key builder also rejects finite endpoints whose derived width or height overflows, covered on both axes. The target-relative content-transform helper now applies the same guard, with separate width/height regression cases.
- Added a target-to-tile content transform that converts child coordinates into tile raster pixels for both mixed coordinate combinations. It cancels the common target CTM in local coordinates (avoiding a numerically fragile device-matrix inverse), validates target-space overflow, and preserves the existing shared-tile mapping when coordinate modes match. Focused transform tests cover fractional target bounds, both mixed directions, and invalid contexts. This helper is not yet connected to per-target rasterization.
- The target-context cache now supports transactional tile construction: a tile is published only after its raster builder succeeds; failures release the temporary-surface reservation and do not consume cache entries or aggregate pixel capacity. Regression tests cover failure/retry, cache-hit reuse, and resource release. This is cache infrastructure; the renderer still needs to supply the target-specific builder.
- The temporary-surface budget now owns a lazily initialized Pattern context cache for the lifetime of one render operation. `renderTree` defers cache closure on all return paths, and cache closure releases all tile reservations before the render budget is discarded. Tests cover cache reuse, reservation accounting, and idempotent cleanup. The renderer has not yet requested contextual tiles, so this establishes lifecycle ownership rather than enabling mixed-mode output.
- Added `patternContextRasterBounds`, which maps all four corners of target-local geometry through the target CTM, clips in floating-point space to the output surface before integer conversion, and rejects invalid, non-finite, or fully off-canvas contexts. Regression coverage includes identity, translation, rotation, skew, clipping, and extreme finite coordinates. This computes the bounded device region needed by a future contextual raster builder; it is not yet called by the paint pipeline.
- Extended raster-bounds regression coverage to destination images whose `Bounds().Min` is non-zero, including an affine transform with rotation/skew components and clipping against the offset destination rectangle. This protects the device-space/local-surface boundary when rendering into subimages or other offset `image.RGBA` surfaces.
- Added `contentTransformForRaster`, mapping target-relative Pattern content from device space into a zero-based surface representing a clipped device-space rectangle. It subtracts the clipped rectangle's origin from the target-space content transform (rather than applying tile-pixel scaling), and rejects empty regions. Regression tests verify mixed-unit coordinate conversion and render a rectangle through the resulting transform into a real local surface. It remains a preparation helper; per-target rasterization is not yet invoked by `fillShape`.
- Next, separate the shared Pattern definition from tile rasterization and add bounded target-contextual content rendering for mixed `patternUnits` / `patternContentUnits`.
- Keep target-local content mapping independent from tile placement: apply `T(bounds.min) * S(bounds.size)` to object-bounding-box content, then the target CTM; apply `patternUnits`, tile coordinates, and `patternTransform` only to tile placement. A pattern `viewBox` overrides `patternContentUnits`.
- Add bounded contextual-surface preparation and cache-key rules covering definition identity, exact target bounds, target transform, viewport basis, and output scale; reject degenerate and over-budget contexts.
- Added regression fixtures reusing one object-bounding-box Pattern across differently sized, non-square targets and across a non-uniformly scaled target. Added a tile-edge overflow fixture to ensure pattern content is clipped to its tile, plus nested group-transform coverage for `userSpaceOnUse` tile mapping. Added zero-width and zero-height object-bounding-box target coverage, including a valid target rendered afterward. Added rotated- and sheared-target coverage to verify that object-bounding-box pattern periods and content remain aligned to the target's local axes; deeper nested viewport contexts remain.
- Add specification-derived coverage for opacity composition, clipping, percentages, transformed targets, inherited `viewBox` / `preserveAspectRatio`, and invalid or over-budget references.
- Review reference-resolution error semantics so malformed definitions are distinguishable from unsupported combinations where the public behavior permits it.

Acceptance criteria:

- Coordinate systems and inheritance follow SVG-defined semantics for the supported subset.
- Invalid, cyclic, or over-budget references terminate safely and never exceed configured surface budgets.
- Existing user-space and currently supported object-bounding-box behavior remains unchanged.
- Focused tests, full `go test ./...`, and `go vet ./...` pass in CI.

## Phase 2 — Text layout and font abstraction

**Status: planned; start after Phase 1 acceptance criteria are met and focused local validation is available.**

- Define a deterministic internal text layout model without CGO or external runtime dependencies.
- Establish a font abstraction and explicit font lookup/fallback behavior.
- Add text positioning, baseline, anchoring, and text-span inheritance in incremental, testable slices.
- Add bounded text length, glyph, and font-resource handling.
- Keep unsupported shaping, bidirectional layout, and advanced font features explicit rather than silently rendering incorrect output.

Acceptance criteria include deterministic output, bounded text/font resource usage, documented supported behavior, and regression fixtures.

## Phase 3 — SVG conformance and robustness

**Status: ongoing; expand continuously alongside feature work.**

- Build a specification-derived fixture matrix for implemented elements, attributes, coordinate systems, style inheritance, and error handling.
- Add golden-image comparisons with stable rasterization tolerances.
- Expand parser, renderer, image sampling, filter, and reference-resolution fuzz targets; keep fuzz inputs and allocations bounded.
- Add benchmarks for path flattening, strokes, patterns, text, and filters.
- Document unsupported SVG behavior and distinguish unsupported features from malformed input.

## Phase 4 — Filter, mask, and resource semantics

**Status: partial; continue closing documented gaps after the active Pattern work.**

- Evaluate remaining filter primitive semantics and edge cases against specification-derived fixtures.
- Review filter color-interpolation behavior, primitive subregions, named inputs/results, and filter-region calculations.
- Expand mask coordinate systems, content units, region handling, and nested composition where not yet supported.
- Keep embedded raster decoding and all intermediate surfaces under explicit byte, pixel, dimension, and reference-depth budgets.
- Continue to reject external resource loading unless a separately designed, bounded, opt-in resource model is introduced.

## Phase 5 — Compatibility review and performance

**Status: planned.**

- Audit the implementation against selected SVG 1.1 and SVG 2.0 requirements.
- Publish a feature support matrix that distinguishes complete, partial, and unsupported behavior.
- Run the full test, vet, fuzz smoke-test, golden-image, and benchmark suites.
- Review API compatibility, memory budgets, and error behavior before release.

## Working sequence

Work directly on `main`, with one commit per independent improvement. After each change, inspect the resulting commit. During the temporary CI waiver, continue feature work with focused regression coverage and run local test/vet checks whenever possible; do not describe unavailable CI runs as passing. Reassess the CI release gate separately from feature progress.