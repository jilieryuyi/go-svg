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

**Status: implementation and regression inventory substantially complete; formal acceptance is pending local execution, SVG specification review, and reference-renderer comparison. See [`docs/PATTERN_ACCEPTANCE.md`](PATTERN_ACCEPTANCE.md).**

Implemented in the current source and regression suite:

- Bounded tile rasterization, periodic sampling, and aggregate pattern-count/pixel budgets.
- `patternUnits="userSpaceOnUse"` and `patternUnits="objectBoundingBox"`, each combined with either supported `patternContentUnits` mode, including both mixed-coordinate directions.
- Object-bounding-box-relative tile coordinates and percentages.
- Pattern transforms.
- Pattern `viewBox` and `preserveAspectRatio` mapping, including `none`, `meet`, and `slice` alignment behavior.
- Hardened Pattern `viewBox` matrix construction against finite-but-overflowing numeric inputs: both `preserveAspectRatio="none"` and aligned `meet`/`slice` mappings now reject non-finite derived matrices, with regression coverage for scale and translation overflow.
  - Added direct transform-matrix coverage for all nine SVG alignment positions under both `meet` and `slice`, using a non-zero viewBox origin; malformed `preserveAspectRatio` tokens and combinations are explicitly rejected.
- Local `href` / `xlink:href` inheritance of attributes and children, including descriptive-only child handling and cycle/depth protection. Added a boundary regression that accepts a local Pattern href chain exactly at `maxSVGReferenceDepth` (256), verifies terminal attributes inherit through the full chain, and rejects a chain one reference deeper.
- Nested pattern paint servers and cycle termination.
- Pattern fills and strokes, opacity, and gradient content within tiles.
- Pattern paint content inherits fill/stroke and `currentColor` from the Pattern definition's ancestor style chain, while excluding styles from the referencing target and non-inherited ancestor group opacity; focused pixel-level regressions cover inherited fill, `currentColor`, and the opacity boundary.
- Pattern `href` templating copies only the SVG 2-defined geometry/content-coordinate attributes; presentation attributes and `style` are not copied from the template, so cloned content inherits from the referencing Pattern host and its ancestor chain. Multi-level regression coverage also checks leaf-host `fill`/`currentColor` inheritance and explicit child paint overrides.
- Added an end-to-end composition regression proving Pattern fills remain clipped by an ancestor `clipPath` and receive group opacity as a single composed layer; the fixture checks both the clipped interior alpha and transparent exterior.
- Added an end-to-end Pattern plus alpha-mask regression: a repeated Pattern remains visible inside the mask, while Pattern-painted pixels outside the mask region remain fully transparent.
- Added an end-to-end Pattern plus Gaussian Filter regression: filtered Pattern paint remains visible across repeated tile periods and does not leak beyond the element's filter region.
- Added an end-to-end Pattern + alpha Mask + ClipPath composition regression. It checks an opaque Pattern pixel in the intersection and transparent pixels outside either the mask or clip region.
- Added opacity-composition regressions for Pattern element opacity, child-element opacity, and opacity on a nested Pattern paint server; each checks the resulting rendered alpha rather than only parser state.
- Pattern definition opacity is now applied once to the completed tile sample, including target-specific mixed-unit tiles; child opacity remains rasterized within the tile. This keeps Pattern-level transparency separate from the paint operation's fill/stroke opacity and ancestor Group compositing.
- Added href opacity inheritance and override regressions: a derived Pattern inherits its base definition's opacity when omitted, while an explicit derived opacity replaces the inherited value, including restoring full opacity.
- Added href-based `viewBox` inheritance and override rendering coverage: a derived Pattern without its own `viewBox` uses the base content mapping, while an explicit derived `viewBox` changes that mapping.
- Added href-based `preserveAspectRatio` inheritance and override rendering coverage: inherited `xMidYMid meet` retains vertical letterboxing, while an explicit derived `none` stretches the content to the full tile viewport.
- Added pixel-level href inheritance coverage for Pattern tile geometry and transforms: omitted derived `x`/`y`/`width`/`height` and `patternTransform` inherit from the base definition, while explicit derived `x` and `patternTransform` override the inherited values.
- Hardened Pattern href resolution: a non-empty reference must resolve to a local Pattern definition; missing IDs, wrong element types, and external URIs fail closed instead of silently rendering the derived node as an unrelated Pattern. Added end-to-end transparent-output regressions for each invalid-reference class.
- Added viewport-percentage boundary tests for negative and over-100% coordinates (which remain valid SVG values), large finite percentages, multiplication/addition overflow, invalid viewport extents, and wrong coordinate-unit modes.

Remaining work:

- Continue validating mixed `patternUnits` / `patternContentUnits` rendering across non-square and transformed targets, nested groups/viewports, cache reuse, and failure/budget paths.
- Replaced the obsolete mixed-coordinate regression that expected transparent output before contextual rendering existed. It now asserts painted pixels and transparent tile gaps for both mixed-coordinate directions, using the same known-good geometry cases as the established Pattern rendering tests.
- Added end-to-end rendering regressions for both mixed combinations: `objectBoundingBox` tile with `userSpaceOnUse` content, and `userSpaceOnUse` tile with `objectBoundingBox` content. Both verify repeated tile content and transparent tile gaps.
- Added href-inheritance integration coverage for both mixed-coordinate directions. Derived Pattern definitions inherit the base `patternUnits`, `patternContentUnits`, and drawable children, and the rendered output is checked for repeated painted regions and transparent tile gaps.
- Added a target-reuse fixture proving one mixed-unit definition builds distinct cached tiles for different non-square target bounds, plus a non-uniform group-scale fixture verifying tile periods and content remain aligned in the transformed target's local coordinate system. Added a rotation-plus-skew fixture that checks every interior pixel against inverse-mapped target-local coordinates.
- Verify content coordinate transforms for target bounds, nested transforms, non-square geometry, and zero-sized bounds.
- `userSpaceOnUse` x/y/width/height percentage coordinates now resolve against the active root viewport basis, including the viewBox origin for positional coordinates; continue validating nested viewport and transformed-context behavior.
- Keep the shared-tile fast path for matching coordinate modes; mixed modes now build target-specific tiles lazily through the render-scoped transactional cache. Each tile uses exact target bounds and CTM in its cache key, and its allocation is charged to the temporary-surface budget. The active target tile is memoized during per-pixel sampling to avoid repeating key construction and cache lookups for every covered pixel.
- Contextual Pattern rasterization now guards recursive paint-server definitions independently of exact target-context cache keys; this prevents self-references and mutual cycles from recursing indefinitely when nested targets have different bounds. End-to-end self-reference and mutual-reference fixtures verify transparent termination.
- Added exact `floatBounds` propagation through fill/stroke paint sampling. Rectangles and ellipses use analytic bounds, polygons use their source vertices, and paths use analytic path extrema; Gradient and Pattern object-bounding-box mapping no longer depends on integer raster rectangles.
- Added fractional-bound unit coverage and an end-to-end path-fill fixture proving Pattern sampling can select a different texel than rounded integer bounds. Local test execution remains outstanding.
- Added independent `patternContentUnits` metadata and a target-content transform helper: object-bounding-box content maps through exact fractional target bounds and then the target CTM, while user-space content uses the target CTM directly. This transform remains separate from tile placement and `patternTransform`.
- Added unit coverage for fractional bounds, shear/non-uniform target transforms, user-space passthrough, degenerate bounds, and non-finite target matrices. The target-to-tile transform is now used by the mixed-mode raster builder.
- Added direct regression coverage proving the target-content transform rejects finite endpoint pairs whose derived width or height overflows, independently of the contextual cache-key guard.
- Added a render-operation-scoped target-context cache primitive. Its key includes definition identity, exact float bounds, complete target matrix, viewport basis, and output scale; its limits are 64 entries and 4 million aggregate pixels, with reservations released at close. The cache is now used by lazy target-context tile construction; it also rejects same-key lookups with a different raster rectangle. The cache also rejects same-key lookups with a different raster rectangle, with a regression test. A separate key-completeness regression test independently changes all 16 target-context inputs (target bounds, affine transform, viewport basis, and output scale). The key builder also rejects finite endpoints whose derived width or height overflows, covered on both axes. The target-relative content-transform helper now applies the same guard, with separate width/height regression cases. A dedicated aggregate-capacity regression fills the full 4-million-pixel allowance with two 2-Mi-pixel tiles, rejects the next pixel without changing cache/accounting state, and verifies close releases all reservations.
- Added a target-to-tile content transform that converts child coordinates into tile raster pixels for both mixed coordinate combinations. It cancels the common target CTM in local coordinates (avoiding a numerically fragile device-matrix inverse), validates target-space overflow, and is now used by the contextual tile builder.
- The target-context cache supports transactional tile construction: contextual tiles are published only after their child nodes render successfully; failures release the temporary-surface reservation and do not consume cache entries or aggregate pixel capacity. Existing cache tests cover failure/retry, cache-hit reuse, and resource release. Integration tests now force child-render failure and shared temporary-surface budget exhaustion, asserting that neither path leaves a partial cache entry or pixel reservation. Added integration-level tests that force contextual child rendering to fail and exhaust the shared temporary-surface budget, asserting that neither path leaves a partial cache entry or pixel reservation.
- The temporary-surface budget owns a lazily initialized Pattern context cache for one render operation. `renderTree` closes it on all return paths; contextual Pattern fills and strokes request cached tiles during sampling, and cache closure releases all reservations. Tests cover reuse, reservation accounting, and idempotent cleanup. Contextual definitions also use a definition-level in-progress guard, because a cycle can change target bounds and therefore evade exact cache-key equality.
- Added `patternContextRasterBounds`, which maps all four corners of target-local geometry through the target CTM, clips in floating-point space to the output surface before integer conversion, and rejects invalid, non-finite, or fully off-canvas contexts. Regression coverage includes identity, translation, rotation, skew, clipping, and extreme finite coordinates. This computes the bounded device region needed by a future contextual raster builder; it is not yet called by the paint pipeline.
- Extended raster-bounds regression coverage to destination images whose `Bounds().Min` is non-zero, including an affine transform with rotation/skew components and clipping against the offset destination rectangle. This protects the device-space/local-surface boundary when rendering into subimages or other offset `image.RGBA` surfaces.
- Added `contentTransformForRaster`, mapping target-relative Pattern content from device space into a zero-based surface representing a clipped device-space rectangle. It subtracts the clipped rectangle's origin from the target-space content transform and rejects empty regions. Regression tests verify the transform and render a rectangle through it into a real local surface; this remains a separately tested utility for future clipped-region rendering.
- Next, validate nested viewport and transformed-target behavior, then expand the Pattern conformance matrix for percentages, clipping, opacity composition, and invalid references.
- Nested-viewport follow-up (active; viewport-scope foundation implemented): buildPatterns currently constructs shared tiles before tree traversal, using the root viewport basis, while renderNodeContent updates the active viewport only during traversal. Add end-to-end fixtures for patterns declared in nested <svg> viewports and for root-declared patterns referenced from multiple nested viewports. Cover non-zero nested viewBox origins, percentage x/y/width/height, <use>-instantiated content, and repeated use at root level after leaving the nested viewport. The implementation must resolve percentages against the correct active viewport at paint time, avoid mutating shared pattern definitions across nested scopes, include viewport identity/basis in contextual cache keys, and preserve bounded allocation plus transactional rollback. Do not solve this by globally rebuilding every pattern per element or by silently changing absolute user-space coordinates.
  - Implemented a scoped viewport context in renderNodeContent: nested SVG descendants now inherit the nested viewBox extent and non-zero origin (or the nested viewport dimensions with a zero origin), and parent context is restored on all returns. Added unit coverage for nested scope restoration and nested push/pop ordering. This does not yet defer Pattern tile x/y/width/height percentage resolution; that remains the next required implementation item.
  - Implemented deferred resolution for `userSpaceOnUse` Pattern percentage `x`, `y`, `width`, and `height` at paint-sampling time. Dynamic tiles are rendered with the active viewport context, including viewBox origins, and the existing contextual cache key includes viewport dimensions/origin. Added a pixel fixture that reuses one root-defined Pattern in the root viewport and a nested non-zero-origin viewBox, checking distinct tile periods and offsets. Local Go test execution remains pending because the previous environment could not resolve GitHub for checkout.
  - Added a focused cache-key regression test proving that identical Pattern definitions, target bounds, and transforms produce distinct contextual cache entries when the active viewport dimensions or viewBox origin differ; the test also verifies that cache closure releases all temporary-pixel reservations.
  - Added cache lifecycle regressions: a failed contextual tile builder must release its pixel reservation, publish no partial entry, and allow a retry with the same key; the cache must reject the 65th entry without changing accounting and release all accepted reservations on close.
  - Added a rendering regression fixture for a root-defined Pattern referenced by geometry instantiated through `<use>` inside a nested SVG with a non-zero `viewBox` origin. It verifies that the instance inherits the active nested viewport for percentage tile placement and repetition.
  - Reordered the root/nested pixel fixture so the root Pattern is sampled again after leaving the nested SVG; this checks that the parent viewport dimensions and non-zero origin are restored rather than merely validating the initial root context.
- Added an end-to-end nested-viewBox regression covering percentage `x`, `y`, `width`, and `height` together. The fixture uses a non-zero viewBox origin, checks both tile axes and repeated periods, and samples the same root-defined Pattern again after leaving the nested viewport to verify parent-context restoration.
- Added a multi-viewport cache-isolation fixture: one root-defined percentage Pattern is sampled in two nested SVG viewBoxes with different extents and non-zero origins, then sampled again at root scope. Pixel assertions distinguish each viewport's tile period and verify root context restoration after both nested scopes.
- Acceptance evidence for this follow-up: pixel-level fixtures must distinguish root and nested viewport periods/origins, exercise entering and leaving nested viewports in one render, and verify that cache hits from one viewport cannot leak into another. Run focused Pattern tests, go test ./..., and go vet ./... locally when the Go toolchain and repository source are available; report unavailable checks explicitly.
- Preserve the separation between target-local content mapping and tile placement: object-bounding-box content maps through `T(bounds.min) * S(bounds.size)`, while `patternUnits`, tile coordinates, and `patternTransform` control tile placement. A pattern `viewBox` overrides `patternContentUnits`.
- Expand regression coverage for cache exhaustion, allocation rollback, contextual render errors, and mutual cycles across multiple Pattern definitions.
- Added regression fixtures reusing one object-bounding-box Pattern across differently sized, non-square targets and across a non-uniformly scaled target. Added a tile-edge overflow fixture to ensure pattern content is clipped to its tile, plus nested group-transform coverage for `userSpaceOnUse` tile mapping. Added zero-width and zero-height object-bounding-box target coverage, including a valid target rendered afterward. Added rotated- and sheared-target coverage to verify that object-bounding-box pattern periods and content remain aligned to the target's local axes; deeper nested viewport contexts remain. Added a focused regression where nested Group translation and non-uniform scale push Pattern child content across a tile edge; only the in-tile pixels may repeat, and overflow columns must remain transparent. Added negative-side overflow coverage for nested Group transforms: child geometry extending left of the tile must be clipped before periodic sampling, with each tile retaining only its in-bounds columns. Added a multi-child transformed Group fixture with separate red/blue children and Group opacity; it verifies the tile edge, untouched transparent columns, per-tile color isolation, and single group-opacity composition.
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
- Continue the bounded SVG 1.1 `enable-background` / `BackgroundImage` / `BackgroundAlpha` acceptance track in `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`; source-level coverage now includes fractional horizontal and vertical region pixel-center boundaries, while independent-renderer parity and local runtime validation remain open.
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
- Added a non-zero 90-degree Pattern child rotation regression: the rotated child crosses the negative tile edge, and pixel assertions verify clipping before periodic sampling on both axes.
- Added skewX(45) and skewY(45) Pattern child regressions: diagonal content crossing tile edges is sampled only within each tile, with repeated interior pixels and transparent exterior samples checked across adjacent tiles.
- Added an end-to-end nested SVG viewport fixture that paints a root-defined, skewX-transformed userSpaceOnUse Pattern inside a non-zero-origin nested viewBox with overflow hidden; pixel assertions check the viewport's four exterior edges and require visible interior paint.

- Added `TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip`: a skewed Pattern is rendered inside a nested non-zero-origin `viewBox`, while an ancestor applies translation and non-uniform viewport scaling. Pixel assertions verify all four transformed viewport edges remain transparent and an interior sample is painted. This extends nested viewport clipping coverage from identity parent transforms to transformed parent coordinate systems. Local Go execution is still pending in the current environment; do not treat the test commit or GitHub CI as a passing test result.

- Added `TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports`: the same root-defined percentage Pattern is sampled by a shared `<use>` target in two nested SVG viewBoxes with different extents and non-zero origins, then sampled again at root scope. Pixel assertions distinguish each viewport's independently resolved tile period and verify that leaving both nested scopes restores the root basis. This combines `<use>` instantiation, multi-viewport cache isolation, and viewport restoration in one end-to-end fixture. Local Go test execution remains pending; the regression is committed but not yet verified by a local test run.

- Added `TestNestedSVGViewportIsRestoredWhenDescendantRenderingFails`: a nested SVG with a non-zero `viewBox` origin enters its own viewport context, then encounters an unsupported descendant. The regression asserts that all four parent viewport values (width, height, origin X, origin Y) are restored on the error return, preventing later siblings or callers from inheriting stale nested percentage bases. The test is committed but has not yet been executed locally.

- Added `TestContextualPatternCacheCanRetryAfterContentRenderError`: a contextual Pattern tile build first encounters an unsupported child, then verifies that the definition-level recursion guard, cache entry/pixel accounting, and temporary-surface reservation are all rolled back. The same Pattern definition is then retried with valid content and must publish an opaque tile; closing the render cache must release its reservation. The regression is committed but has not yet been executed locally.

- Fixed a contextual Pattern fast-path cache gap: the last-tile shortcut previously compared target bounds and CTM but omitted the active viewport, even though the full cache key includes viewport origin and dimensions. The shortcut now also compares all four viewport values. Added `TestContextualPatternFastCacheSeparatesViewportContexts` to assert that identical target geometry sampled under different viewport dimensions receives separate tiles and cache entries. Local Go test execution remains pending.

- Expanded `TestContextualPatternFastCacheSeparatesViewportContexts` to cover viewport-origin changes as well as dimension changes, and to verify returning to a prior viewport reuses its original full-cache entry. This checks both separation and stable reuse across context transitions. Local Go test execution remains pending.

- Corrected contextual Pattern failure memoization: unsuccessful key validation or tile construction no longer marks a `nil` last-context result as a valid fast-cache hit. This preserves same-context retries after transient child-render/resource failures; the existing `TestContextualPatternCacheCanRetryAfterContentRenderError` exercises the retry path. Local Go test execution remains pending.

- Added `TestContextualPatternCycleDoesNotBlockIndependentPattern`: two contextual Pattern definitions reference each other and must remain transparent without preventing a third, independent contextual Pattern from rendering its expected blue mark and transparent gap in the same document. This checks that definition-level recursion protection is scoped to the active cycle and does not poison unrelated paint servers. Local Go test execution remains pending.

- Fixed contextual Pattern fast-cache lifetime isolation: the shortcut now verifies that its memoized tile belongs to the current render-scoped `patternContextCache`, not merely that target bounds, CTM, and viewport match. This prevents a tile released when one render cache closes from being returned if the same Pattern object is sampled in a later render operation. Added `TestContextualPatternFastCacheDoesNotReuseTileAfterRenderCacheClose` to assert release, independent cache creation, tile rebuild, and second cleanup. Local Go test execution remains pending.

- Added `TestContextualPatternCacheRetriesAfterNestedFilterValidationError`: a Pattern tile's child initially invokes a filter containing an unsupported primitive. The failed nested filter must unwind `filterStack`, the Pattern definition guard, and the transactional tile reservation without publishing a cache entry. After removing the invalid filter reference, the same Pattern and render budget must successfully build and publish the tile, then release its reservation on cache close. This extends failure/retry coverage across the Pattern-to-filter composition boundary. Local Go test execution remains pending.

- Fixed `clipStack` cleanup on temporary-surface allocation failures in `renderNode`: once a clipPath reference is entered, its recursion marker is now removed on every return path, including failure to allocate the clip-mask surface after the target layer has already been allocated. Added `TestClipPathStackRestoredWhenMaskSurfaceAllocationFails`, which leaves budget for exactly one of the two surfaces, verifies the second allocation fails without leaking the recursion marker or pixel reservation, then restores the budget and retries the same target successfully. This closes a Pattern composition-adjacent resource/error recovery gap in clipPath. Local Go test execution remains pending.

- Added `TestNestedClipPathStacksRestoreAfterInnerMaskBudgetFailure`: nested `outer`/`inner` clip references exhaust the shared temporary-surface budget specifically while allocating the inner mask, then assert both recursion markers and all temporary reservations unwind. The same target is retried after restoring the budget and must render successfully. Local Go execution remains unavailable in this environment; this regression is committed but not yet executed locally.
- Added `TestNestedClipPathStacksRestoreAfterDescendantRenderError`: an unsupported element inside the inner ClipPath forces a descendant render error after both nested recursion markers and temporary surfaces are active. The test verifies both markers and all pixel reservations unwind, repairs the inner definition, and retries successfully with the same render state. Local Go execution remains outstanding.
- Added `TestObjectBoundingBoxClipPathAppliesNestedGroupTransformInNormalizedSpace`: an `objectBoundingBox` clipPath wraps a normalized rectangle in a translated group. Pixel assertions verify that the group transform is applied in normalized target space (the shifted middle region paints while both outside regions remain transparent). This adds rendering-level coverage for nested group transforms within object-bounding-box clipping. Local Go execution remains pending.
- Strengthened `TestObjectBoundingBoxClipPathAppliesNestedGroupTransformInNormalizedSpace` to compose `scale(0.5 1)` with `translate(0.25 0)` inside the object-bounding-box clipPath. The pixel fixture now checks the transformed normalized interval `[0.25, 0.5]`, covering transform composition rather than translation alone. Local Go execution remains pending.
- Added `TestObjectBoundingBoxClipPathFollowsRotatedTargetTransform`: a half-width `objectBoundingBox` clip is applied to a rectangular target rotated by 90 degrees. Pixel assertions verify that the local first half follows the target transform into the upper device-space region while the other half remains transparent. This extends ClipPath coordinate coverage from transforms inside the clip definition to transforms on the clipped target. Local Go execution remains pending.
- Added `TestObjectBoundingBoxClipPathFollowsSkewedTargetTransform`: a half-width object-bounding-box clip is applied to a target with `skewX(45)`. Pixel assertions at a fixed device-space scanline distinguish the transformed local first half from the clipped second half. This complements the 90-degree rotation fixture with a non-orthogonal target transform. Local Go execution remains pending.
- Added `TestObjectBoundingBoxClipPathRestrictsPatternOnSkewedTarget`: a user-space Pattern fills a target transformed by `skewX(45)`, while an object-bounding-box ClipPath restricts it to the target's local first half. Pixel assertions verify visible Pattern paint inside the transformed clip and transparent output outside it, covering the Pattern/ClipPath composition boundary under a non-orthogonal target transform. Local Go execution remains pending.
- Added `TestObjectBoundingBoxPatternAndClipPathShareTargetCoordinates`: one target uses object-bounding-box units for both Pattern tile placement/content and ClipPath geometry. Pixel assertions distinguish painted Pattern content inside the clipped first half, the transparent gap within the first tile, and the clipped second half. This exercises shared target-local coordinate mapping across both paint and clipping servers. Local Go execution remains pending.
- Added `TestPatternMaskAndObjectBoundingBoxClipCompose`: a target combines object-bounding-box Pattern tile/content coordinates, an object-bounding-box ClipPath, and a user-space alpha Mask. Pixel checks cover the intersection where Pattern paint must survive and several regions excluded by the mask or clip, exercising all three resource types in one render. Local Go execution remains pending.
- Added `TestContextualPatternCacheRetriesAfterNestedMaskClipError`: a contextual Pattern child combines a Mask and ClipPath, then a deliberately unsupported Mask descendant forces the nested render to fail. The test checks that failed construction publishes no cache entry and retains no temporary pixels, repairs the Mask, retries using the same Pattern/resource map/budget, verifies the resulting tile, and closes the cache to confirm reservation release. Local Go execution remains pending.

- Added `TestContextualPatternBudgetExhaustionCanRetrySameTarget`: a contextual Pattern first fails because the shared temporary-surface budget has insufficient capacity, then retries the identical target successfully after capacity is released. The regression checks that the rejected attempt publishes no cache entry or successful fast-context memo, that the retry paints the expected pixel and publishes exactly one tile, and that cache closure releases the reservation. The test is committed; local execution remains pending, and no GitHub Actions result is being used as a substitute.

- Added `TestPatternContextCachePreservesNonZeroRasterOrigin`: a contextual tile is built into an offset raster rectangle with negative and positive origins. The regression verifies the builder receives the exact rectangle, pixels remain addressable at absolute image coordinates, an identical context reuses the same tile, a same-sized rectangle with a different origin is rejected for the same key, accounting remains unchanged after rejection, and cache closure releases the full reservation. This protects offset destination/subimage rendering at the cache boundary. The test is committed; local execution remains pending.

- Added `TestUserSpacePatternPercentagesUseNestedViewBoxBeforeParentTransform`: one root-defined `userSpaceOnUse` percentage Pattern is sampled inside a nested SVG viewBox under a translated, non-uniform parent transform, then sampled again at root scope. Pixel assertions verify that percentage coordinates are resolved from the nested viewBox's own origin and extent before the parent CTM is applied, the transformed nested viewport still clips Pattern paint, tile gaps remain transparent, and leaving the nested scope restores the root percentage basis. This closes a transformed nested-viewport gap in the active Pattern validation matrix. The regression is committed; local Go execution remains pending.

- Added `TestPatternContentTransformForRasterAccountsForOffsetOrigin` and `TestPatternContentTransformForRasterRejectsEmptyRasterAndOverflow`: these directly exercise the currently isolated device-space raster transform helper for both `userSpaceOnUse` and `objectBoundingBox` content. The fixtures verify that a non-zero (including negative) raster origin is subtracted after target-space mapping, and that empty raster regions and overflowing object-bounds composition are rejected. This establishes explicit coordinate-space expectations before considering integration of bounded device-space contextual rasterization into the render path. The tests are committed; local Go execution remains pending.

- Added `TestContextualPatternRendersIntoOffsetDestinationSurface`: this exercises the actual `renderNode` → shape paint → `patternSVGPaint` → contextual tile path with an RGBA destination whose bounds begin at `(40,-30)` and a matching translated target CTM. A mixed `userSpaceOnUse`/`objectBoundingBox` Pattern must produce the expected alternating painted/transparent tile pixels at absolute destination coordinates, publish one contextual cache entry, and release all temporary pixels when the render cache closes. This moves offset-origin validation beyond helper/cache unit tests into the real paint pipeline. Local Go execution remains pending.

- Added `TestContextualPatternCacheSeparatesDifferentTargetBounds`: renders two shapes through the same mixed-coordinate Pattern definition in one render-scoped cache, with different object-bounding-box origins and extents. It asserts that the cache publishes two distinct target-context tiles rather than aliasing one target's content transform for the other, then verifies all temporary-pixel reservations are released. This covers multi-target cache isolation in the real renderer; local Go execution remains pending.

- Added `TestContextualPatternMaskAndObjectBoundingBoxClipCompose`: exercises a mixed `userSpaceOnUse`/`objectBoundingBox` Pattern through the SVG-level renderer while an object-bounding-box ClipPath and a user-space alpha Mask are both active. The expected visible intersection is checked at pixel level, with pixels outside the Pattern/clip/mask intersection required to remain transparent. This extends the composition matrix to contextual Pattern tiles; local Go execution remains pending.

- Added `TestContextualPatternRotatedAndSkewedTargetKeepsPaintAndTransparentGaps`: renders a mixed-coordinate contextual Pattern on a target with a non-zero local origin and combined translate, rotation, and skew transforms. It checks that the transformed target receives Pattern paint while the rest of the viewport remains transparent, extending transform coverage beyond axis-aligned and offset-surface cases. Local Go execution remains pending.

- Added `TestContextualPatternCacheSeparatesAffineTargetTransforms`: renders the same contextual Pattern and identical local target geometry under identity, rotation/translation, and skew/translation matrices within one render-scoped cache. It verifies each distinct affine target context receives its own immutable tile and that closing the cache releases all temporary-pixel reservations. This directly covers transform-sensitive cache identity, not merely distinct target bounds. Local Go execution remains pending.

- Added `TestContextualPatternAffineBudgetFailureCanRetrySameTarget`: forces temporary-surface budget exhaustion while building a contextual Pattern for a translated/skewed target, verifies the failed build leaves no cache entry, pixel reservation, release callback, or fast-path memoization, then frees capacity and retries the exact same affine context. The successful tile is checked at the content origin mapped into tile pixels, and cache closure must release the reservation. Local Go execution remains pending.

- Added `TestObjectBoundingBoxPatternTransformMovesTileInTargetCoordinates`: verifies that `patternTransform` is applied in the normalized target coordinate system for a Pattern using object-bounding-box units, with pixel assertions for the translated first tile, repeated content, and transparent gaps. Local Go test execution remains pending in this environment.

- Added `TestObjectBoundingBoxPatternTransformMovesTileOnBothAxes`: verifies normalized `patternTransform` translation on both X and Y for an object-bounding-box Pattern, including horizontal repetition, transparent tile gaps, and the shifted vertical origin. This complements the existing X-only transform regression. Local Go test execution remains pending.

- Added `TestUserSpacePatternTransformRotatesTileLattice`: a user-space Pattern with a half-width vertical mark is rotated by 90 degrees. Pixel assertions verify the resulting horizontal band, its repetition across adjacent tiles, and preservation of the transparent band. This adds a direct patternTransform rotation fixture alongside the existing translation and mixed-unit target-transform coverage. Local Go test execution remains pending.

- Added `TestObjectBoundingBoxPatternTransformScalesTilePeriod`: an object-bounding-box Pattern applies `scale(2 1)` to its normalized pattern coordinate system. Pixel assertions verify that the tile period and painted content width expand together, leaving the expected transparent half within the target. This adds scale coverage alongside normalized translation and user-space rotation fixtures. Local Go test execution remains pending.

- Added `TestUserSpacePatternTransformAppliesNonUniformScaleToTileLattice`: verifies `patternTransform="scale(2 0.5)"` independently changes horizontal and vertical tile periods and preserves the transformed painted/transparent subregions. The expected pixels are derived from inverse-mapped pixel centers to avoid depending on device-space tile assumptions. Local Go test execution remains pending.

- Added `TestUserSpacePatternTransformCombinesRotationAndNonUniformScale`: exercises an explicit affine matrix combining a quarter-turn with unequal axis scales. It classifies the full target pixel grid in inverse-mapped Pattern coordinates and checks both painted content and transparent gaps, covering a transformed lattice that is no longer axis-aligned. Local Go test execution remains pending.

- Added `TestUserSpacePatternTransformShearsTileLattice`: verifies an affine shear changes the Pattern tile lattice while retaining the expected painted and transparent subregions. Every target pixel is classified using the inverse shear (`localY = deviceY - 0.5*deviceX`), exercising sampling across diagonal tile boundaries. Local Go test execution remains pending.

- Added `TestUserSpacePatternNegativeCoordinatesWrapAcrossTileBoundary`: places the visible target before a positive user-space Pattern origin so sampling exercises negative tile-relative coordinates on both axes. Pixel-center assertions verify negative remainders wrap into the correct tile regions without painting transparent gaps. Local Go test execution remains pending.

- Added `TestUserSpacePatternExactTileBoundariesAreHalfOpen`: aligns output pixel centers exactly with the Pattern origin, content end, and subsequent tile origins. Assertions pin down inclusive starts and exclusive ends on both axes, including repetition at the next tile boundary. Local Go test execution remains pending.

- Added `TestObjectBoundingBoxPatternMapsNonSquareTargetOnBothAxes`: uses an 8×4 target and normalized half-bounds tiles with quarter-bounds content, making the expected device-space tile/content dimensions differ across axes. It checks the complete output grid against normalized target coordinates, including target clipping and transparent tile regions. Local Go test execution remains pending.


- Added `TestObjectBoundingBoxPatternMapsTallTargetAndClipsContentToTile`: exercises an 8×12 target (the inverse aspect ratio of the preceding wide-target fixture) with independent normalized tile and content extents. The tile maps to 2×6 pixels while child content maps to 4×3 pixels; the test checks that tile clipping removes horizontal overflow and that the vertical transparent gap repeats at the expected period across the full target. This extends the non-square object-bounding-box matrix to tall targets and explicitly validates content clipping against the tile viewport. The regression is committed on `main`; local execution remains to be verified.


- Added `TestPatternNonPositiveTileDimensionsDoNotPaint`: table-driven SVG-level regression for zero and negative `width`/`height` values on `userSpaceOnUse` Pattern tiles. Each case renders a fully covered target and asserts every output pixel remains transparent, while requiring rendering itself to complete without an error. This pins down the invalid-tile fallback and guards against accidental division-by-zero, unbounded repetition, or painting from malformed tile periods. The regression is committed on `main`; local Go execution remains pending.


- Added `TestPatternHrefInheritsAndOverridesPatternTransform`: table-driven SVG regression verifies that a derived Pattern inherits its base `patternTransform` when omitted, and that an explicitly supplied derived transform replaces (rather than concatenates with) the inherited value. Pixel assertions distinguish the translated base tile from the derived identity transform at both the original and translated content positions. This closes an attribute-inheritance gap alongside existing href coverage for opacity, viewBox, and preserveAspectRatio. Local Go execution remains pending.


- Added `TestPatternHrefOverridesIndividualTileGeometryAttributes`: table-driven SVG regression covers independent derived-pattern overrides for `x`, `y`, `width`, and `height`. Origin overrides must move the tile away from the inherited origin, while period overrides must change the repeat interval without losing paint at the original tile origin. This complements existing href inheritance tests for content, units-related behavior, opacity, viewBox, preserveAspectRatio, and patternTransform. Local Go execution remains pending.


- Added `TestPatternHrefTakesPrecedenceOverXLinkHref`: an SVG Pattern declares both the unprefixed `href` and legacy `xlink:href`, each pointing to a different drawable Pattern. Pixel assertions require the unprefixed reference to win and preserve the inherited transparent tile gap. This pins down reference selection precedence while retaining the existing xlink-only fallback coverage. The regression is committed on `main`; local Go execution remains pending.


- Added `TestPatternWhitespaceHrefFallsBackToXLinkHref`: a derived Pattern whose unprefixed `href` contains only whitespace must use its valid `xlink:href` fallback. Pixel assertions verify inherited paint and the transparent portion of the tile. This covers the normalized-empty reference boundary in addition to unprefixed-reference precedence and xlink-only inheritance. The regression is committed on `main`; local Go execution remains pending.


- Added `TestPatternInvalidHrefDoesNotFallBackToXLinkHref`: when a non-empty unprefixed `href` points to a missing Pattern ID, a valid legacy `xlink:href` must not silently take over. The fixture asserts the entire output remains transparent, preserving deterministic unprefixed-reference precedence for invalid references as well as valid ones. The regression is committed on `main`; local Go execution remains pending.


- Added `TestPatternHrefMultiLevelInheritanceCombinesNearestAttributesAndBaseChildren`: a leaf Pattern inherits through an intermediate Pattern that overrides only tile width, while drawable children come from the base definition. Pixel assertions verify that the nearest explicit attribute and the deepest inherited content are both retained through a multi-level href chain. The regression is committed directly on `main`; local Go execution remains pending.


- Added `TestPatternHrefMultiLevelAttributeOverridesComposeByNearestDefinition`: a three-level inheritance fixture distributes `x`/`width` overrides across the middle Pattern and `y`/`height` overrides across the leaf. A full output-grid assertion verifies that each attribute comes from the nearest definition that explicitly supplies it, while the base drawable child remains inherited. The regression is committed directly on `main`; local Go execution remains pending.


- Added `TestPatternHrefThreeNodeCycleFailsClosedAndAllowsIndependentPattern`: exercises a three-definition `a → b → c → a` href cycle, including drawable children on the referencing node, and asserts that the cyclic paint server remains transparent. The same render includes an unrelated valid Pattern and verifies that cycle rejection does not poison subsequent Pattern rendering. The regression is committed directly on `main`; local Go execution remains pending.


- Added `TestPatternHrefReferenceDepthAcceptsLimitAndRejectsLimitPlusOne`: directly exercises Pattern href resolution at exactly `maxSVGReferenceDepth` and one node beyond it. The over-depth case also verifies deferred visiting-set cleanup and confirms an unrelated Pattern remains resolvable after rejection. This pins down the accepted boundary and failure recovery without relying on raster output. The regression is committed directly on `main`; local Go execution remains pending.


- Added `TestPatternHrefInvalidIntermediateReferenceFailsClosedAndPreservesIndependentPattern`: verifies that a derived Pattern does not fall back to its own drawable children when an intermediate href target is broken, and that the broken chain does not prevent an unrelated valid Pattern from rendering. This covers failure propagation across multiple inheritance edges. The regression is committed directly on `main`; local Go execution remains pending.


- Added `TestPatternHrefDescriptiveChildrenInheritContentButDrawableChildrenReplaceIt`: verifies that a derived Pattern containing only `title`, `desc`, and `metadata` inherits its ancestor's drawable children, while a derived Pattern with its own drawable rectangle replaces the ancestor's drawing rather than combining with it. Pixel assertions cover both the expected color and the transparent area left by replacement. The regression is committed directly on `main`; local Go execution remains pending.


- Added `TestPatternFilterMaskAndClipPathCompose`: a single SVG render target combines a repeated Pattern fill, an `feOffset` filter, a user-space ClipPath, and an alpha Mask. Pixel assertions verify visible output only in the intersection after filtering and require transparency outside the clip/mask intersection. This closes the four-way integration gap beyond the existing separate Pattern+Filter and Pattern+Mask+ClipPath fixtures. The regression is committed directly on `main`; local Go execution remains pending.


### Phase 1 acceptance review (2026-12-14)

- Added `docs/PATTERN_ACCEPTANCE.md`, a coverage matrix spanning coordinate modes, tile geometry, transforms, viewBox mapping, viewport percentages, href inheritance, paint composition, Filter/Mask/ClipPath integration, contextual cache lifecycle, failure recovery, and numeric hardening.
- The matrix distinguishes regression-test presence from actual acceptance. No claim of complete SVG conformance or passing local tests is made.
- The four-way Pattern + Filter + alpha Mask + ClipPath render fixture is recorded in the matrix and in the implementation log above.
- Phase 1 remains open until `go test ./...`, `go vet ./...`, targeted SVG specification review, and representative external-renderer comparisons can be completed.

### Next planned phase — Text layout and font abstraction

Phase 2 is planned and documented in [`docs/TEXT_LAYOUT_PLAN.md`](TEXT_LAYOUT_PLAN.md). Its implementation entry gate is the complete Phase 1 acceptance checklist in [`docs/PATTERN_ACCEPTANCE.md`](PATTERN_ACCEPTANCE.md). Until those gates are satisfied, do not start production text rendering; continue only with Pattern acceptance evidence and plan/specification refinement.

The Phase 2 sequence is: (1) inventory parser/style/renderer behavior and pin a compatibility baseline; (2) define deterministic text-run, font-face, and font-resolver interfaces; (3) establish bounded text, run, glyph, outline, cache, and temporary-mask budgets; (4) implement horizontal metrics, baseline positioning, text-anchor, inherited spans, and positioning lists in isolated increments; (5) integrate glyph rasterization with existing transforms, paint, clipping, opacity, and resource accounting; and (6) run unit, integration, fuzz, race, and reference-renderer validation.

The initial scope explicitly excludes full shaping, bidirectional reordering, ligatures, text-on-path, vertical writing, external/system font discovery, and third-party runtime dependencies. Unsupported behavior must remain explicit; do not silently approximate browser text layout.

The Phase 2 kickoff must include a focused test baseline and a documented compatibility boundary; it must not silently substitute approximate glyph placement for unsupported shaping behavior.


### Phase 1 follow-up decision (2026-12-14)

The latest Pattern href style-inheritance work is recorded in the source tests and acceptance matrix. The implementation/regression inventory is substantially complete, but Phase 1 is not accepted: local Go execution, specification review, and independent-renderer comparison remain outstanding. The next development slice is therefore evidence collection and defect-driven fixes, not another broad Pattern feature expansion and not production text rendering. See the updated Next execution slice in PATTERN_ACCEPTANCE.md. The GitHub Actions runner-allocation issue remains temporarily waived by the user and must not be treated as a successful validation result.


### SVG 2 Pattern review follow-up (2026-12-14)

- Completed a first-pass source review against W3C SVG 2 Paint Servers §§14.1, 14.1.1, 14.3.1 and 14.3.2; findings and implementation/test references are recorded in `docs/PATTERN_ACCEPTANCE.md`.
- Confirmed existing coverage for `viewBox` overriding `patternContentUnits`; added a regression for Pattern definitions under a `display:none` ancestor remaining referenceable.
- Recorded two deliberate boundaries: external Pattern template resources remain unsupported and fail closed; CSS `transform` cascade is not implemented as a general renderer feature, so `patternTransform` attribute coverage must not be described as complete CSS transform support.
- Phase 1 remains open pending local test/vet execution, a named/versioned independent-renderer comparison, and follow-up review of the documented CSS transform boundary.


### Pattern CSS transform precedence increment (2026-12-14)

- `buildPatternTile` now resolves inline `style="transform:…"` before the `patternTransform` presentation attribute, and treats `transform:none` as the identity matrix. Added `TestPatternCSSInlineTransformNoneOverridesPatternTransform`.
- This is a narrow cascade fix only. The existing parser is not a complete CSS Transforms parser; CSS units, transform origin/box, stylesheet cascade, and full inherited/computed-value semantics remain unsupported. Keep these limits visible and do not describe CSS transform support as complete.
- The code and regression test were committed directly to `main`; local Go test execution remains blocked by the unavailable GitHub checkout path, so the new test is not yet reported as passing.


### Pattern CSS 2D transform parser increment (2026-12-14)

- Added a dedicated bounded parser for a useful CSS 2D transform subset on Pattern definitions, including CSS `px` translations and explicit angle units (`deg`, `rad`, `grad`, `turn`). Inline CSS still takes precedence over the `patternTransform` presentation attribute, and `none` resets the transform.
- Added direct parser tests and Pattern render tests for precedence. Unsupported percentage/font-relative lengths, 3D functions, transform reference-box/origin semantics, external stylesheets, and full computed-style cascade remain explicitly unsupported.
- The implementation and test commits are on `main`; execution remains pending because the available shell cannot resolve GitHub for checkout. Phase 1 is not accepted until local test/vet and independent renderer comparisons are completed.

- Follow-up hardening: CSS transform function names and unit suffixes are normalized case-insensitively; CSS `matrix()` and axis functions have regression coverage; `skew(ax, ay)` now builds the CSS shear matrix directly to avoid introducing an unintended cross-term. These tests remain unexecuted locally.

- Parser hardening follow-up: reject empty comma arguments (including whitespace between commas) and require CSS comma separators for multi-argument transform functions. Added malformed-input cases and a direct expected-matrix test for `translate(...) scale(...)` composition order. No local Go test/vet result is claimed.

- Pattern href transform follow-up: added pixel-level tests confirming that inline CSS `transform` from the referenced template is not copied, while a transform declared on the referencing Pattern takes precedence over its inherited `patternTransform` attribute. This keeps CSS declaration behavior distinct from the SVG 2 Pattern template-attribute list. Tests are not yet executed locally.

- Transform-composition validation: added pixel-level render tests for SVG `patternTransform` and inline CSS `transform` with `translate(2, 0) scale(2)`, checking both the transformed tile placement and repeated tile period. Pending actual Go test execution and external renderer comparison.

- Coordinate-space regression coverage: add pixel tests for Pattern tile placement versus child-content mapping with `viewBox` and mixed `userSpaceOnUse` / `objectBoundingBox` units. Keep Phase 1 acceptance pending actual test execution and renderer comparison.

- Context-cache isolation: verify one Pattern definition cannot reuse a tile across changed target bounds or affine CTMs, while exact prior contexts remain reusable and render-scope cleanup releases all cached pixels.


- Repeated-render determinism: added an end-to-end mixed-coordinate Pattern test that compares the full pixel buffer across 16 sequential `Render` calls and checks repeated tile content plus transparent gaps. The regression is committed; execute it with the full local suite when a working checkout is available.


- Pattern external-renderer corpus: added three standalone fixtures covering mixed coordinate modes, viewBox/preserveAspectRatio meet/slice, and href + transforms + transformed targets/stroke. The corpus README defines reproducible renderer/version and pixel-difference reporting. Fixtures are inputs only; comparison remains pending and must not be reported as passing.

- Pattern cache exceptional-exit coverage: a new regression verifies that a panic in the contextual tile builder propagates without leaking the temporary-surface reservation or publishing a partial cache entry, and that the same key can be retried afterward. Test execution remains pending.

- Concurrent Pattern render coverage: a new test compares 48 concurrent mixed-coordinate Pattern renders across 12 distinct output viewport sizes against matching sequential baselines to detect render-scope cache/budget leakage and scale-sensitive state contamination. Run the test and `go test -race ./...` when a working Go checkout is available; no execution result is claimed yet.

- Pattern comparison tooling: added `cmd/pngdiff` using only the Go standard library. It compares straight-alpha 8-bit RGBA values (including RGB under zero alpha), reports exact/tolerated/differing pixel counts, alpha mismatches, per-channel maxima and bounded samples, and supports JSON plus documented exit codes. Added unit tests and documented fixture workflow; execute the tool tests and run actual external-renderer comparisons when a working Go environment and renderer outputs are available.

- PNG comparator transparency regression: `cmd/pngdiff` reads `image.NRGBA` and `image.NRGBA64` directly before generic color conversion, preserving RGB values under fully transparent pixels. A PNG encode/decode regression test covers this behavior.
- PNG comparator precision follow-up: 16-bit `NRGBA64` channels are converted to 8-bit with rounded full-range scaling, not high-byte truncation. Added both a direct conversion test and a 16-bit PNG encode/decode regression test; execution remains pending.
- PNG comparator CLI testability: `run` now accepts generic `io.Writer` outputs, allowing tests to assert decoded JSON metrics, human-readable match output, and invalid/non-PNG input diagnostics independently of filesystem-backed output streams. These assertions are committed; execution remains pending.
- Reproducible Pattern renderer harness: `scripts/compare-pattern-reference.sh` now renders the three fixtures with `rsvg-convert` and the native CLI at matching dimensions, compares exact RGBA output, and retains reference/candidate PNGs, JSON reports, and renderer/toolchain manifest. Harness implementation is committed; actual execution and discrepancy review remain open acceptance work.

- Added `TestStraightNRGBA64PreservesTransparentRGB` to the `pngdiff` suite. It verifies that 16-bit straight-alpha RGB channels survive conversion when alpha is zero, and that a one-channel hidden-RGB difference is still reported without an alpha mismatch. This closes the transparent-pixel boundary for both 8-bit and 16-bit NRGBA inputs. The regression is committed on `main`; local execution remains pending, so no test-pass claim is made.

- Fixed the Pattern comparison harness manifest writer: the printf format now emits actual line breaks between the reference-renderer and project-toolchain records instead of literal \\n text. This keeps manifest.txt readable and machine-processable. Script execution remains pending because the current environment has Go 1.23.2 (the module requires Go 1.27.0) and does not have rsvg-convert; no harness result is claimed.


- PNG comparator property-fuzz coverage: added `FuzzCompareImagesInvariants` with seed cases for exact, tolerated, and differing pixels. The fuzz target checks pixel-count accounting, comparison symmetry, alpha mismatch counts, and maximum per-channel errors while using images with different non-zero bounds. This is additional robustness coverage for the Pattern acceptance harness; it is committed directly to `main`. Run the seed corpus with `go test ./cmd/pngdiff` and sustained fuzzing with `go test ./cmd/pngdiff -run=^$ -fuzz=FuzzCompareImagesInvariants` when the required Go 1.27 toolchain is available. No test or fuzz pass is claimed yet.


- Pattern coordinate parser hardening coverage: added fuzz targets for strict SVG Pattern coordinate parsing and viewport-relative percentage resolution. Seeds include malformed and extreme numeric syntax, physical units, percentages, non-finite spellings, and invalid unit modes. Accepted parser results are required to remain finite. Execute the root-package seed tests and both fuzz targets with the module-required Go 1.27 toolchain; these tests are committed but not yet run, and do not close the Pattern acceptance gate.


- Added bounded graph fuzzing for Pattern `href` resolution. The new target exercises self/multi-node cycles, chains, and cross-linked local references, checks deterministic resolution and cleanup of the recursion-visiting set, and reuses the same guard map to catch leaked state. The target is committed directly to main; run seed tests and sustained fuzzing with the required Go 1.27 toolchain. Pattern external-renderer comparison and full-suite validation remain outstanding.


- Pattern viewBox parsing now rejects empty comma-separated components (leading/trailing commas, doubled commas, and commas separated only by whitespace) before token normalization. Regression tests preserve valid comma-wsp forms with spaces, tabs, and newlines. Changes are committed on `main`; run the focused Pattern tests and full suite with Go 1.27. No test result is claimed.


- Added focused Pattern `href` regression coverage for `viewBox` and `preserveAspectRatio`: base inheritance across references plus nearest-definition overrides in a multi-level chain. This is test-only because the current resolver already implements the template-attribute inheritance. Execution remains pending Go 1.27; Pattern acceptance is still open.


- Added a combined integration regression for contextual/mixed-coordinate Pattern + offset Filter + objectBoundingBox ClipPath + userSpaceOnUse alpha Mask. It checks the expected pixel intersection and surrounding transparency. Run remains pending Go 1.27; acceptance is still open.


- Added a same-Pattern/two-target regression with different object bounds. Pixel checks verify objectBoundingBox content scales independently per target and that contextual tiles do not leak between target contexts. Go 1.27 execution remains pending; Pattern acceptance remains open.


- Added coverage for a shared percentage-based Pattern used by sibling nested SVG viewports with equal dimensions but different origins. Assertions cover independent placement, no cross-viewport leakage, and restoration of root viewport coordinates. Execution remains pending Go 1.27.


- Added regression coverage for a contextual cache containing a completed tile while a second key fails to build. It checks isolation of the existing entry, retry of the failed key, exact pixel/release accounting, and full cleanup on cache close. Execution remains pending Go 1.27.


- Added a focused regression for the definition-level recursion guard when nested rendering changes target bounds. It verifies rejection without allocation, preservation of the outer guard marker, and successful retry after unwind. Execution remains pending Go 1.27.
- Rotated mixed-coordinate Pattern regression: added `TestMixedUnitPatternWithObjectBoundingBoxTilesRespectsRotatedTarget` for `patternUnits="objectBoundingBox"` combined with `patternContentUnits="userSpaceOnUse"`. The test verifies that tile placement and user-space tile content remain aligned to the target-local X axis after a 90-degree target rotation, preserving both painted regions and transparent tile gaps. The regression is committed directly to `main`; execute it with the required Go 1.27 toolchain before treating the scenario as runtime-verified.
- Contextual Pattern opacity regression: added `TestContextualPatternOpacityComposesWithChildOpacityOnce` for a mixed-coordinate paint server. It verifies that child opacity is applied during tile construction, Pattern-level opacity is applied once to the completed paint server, the resulting alpha is approximately 25%, and transparent tile regions remain transparent. The test is committed to `main`; execute it with the required Go toolchain before marking it runtime-verified.
- Contextual Pattern group-opacity regression: added `TestContextualPatternOpacityAppliesAfterChildCompositing`. Two opaque overlapping children must first composite into the tile; Pattern opacity is then applied once to that completed result (expected overlap alpha ~50%, not per-child accumulated opacity). Committed to `main`; runtime execution remains pending.
- Contextual Pattern + nested Group opacity regression: added `TestContextualPatternAndNestedGroupOpacityComposeOnce`. Overlapping opaque children are composited within a 50%-opacity Group, then the completed contextual Pattern receives its own 50% opacity; the overlap should retain the later child's color and end near 25% alpha. Runtime verification is pending.
- Pattern + Gradient opacity regression: added `TestPatternOpacityComposesWithGradientStopOpacity`. A Gradient with 50% stop opacity is painted inside a 50%-opacity Pattern; the sampled red result should retain approximately 25% alpha. This covers paint-server opacity composition beyond solid Pattern children. Runtime verification remains pending.
- Nested contextual Pattern opacity regression: added `TestNestedContextualPatternOpacityComposesAtEachLevel`. Both inner and outer paint servers use mixed coordinate modes and 50% opacity; the inner result is composited into the outer tile before outer opacity is applied, targeting approximately 25% final alpha. Runtime verification remains pending.


- Contextual Pattern + Gradient opacity follow-up: added `TestContextualPatternOpacityComposesWithGradientStopOpacity`. Unlike the existing non-contextual Pattern/Gradient case, this fixture uses mixed `userSpaceOnUse` / `objectBoundingBox` coordinates so the Gradient is painted into a target-specific tile. It checks that 50% stop opacity and 50% Pattern opacity produce approximately 25% final alpha while unused contextual tile space remains transparent. The test is committed directly to `main`; execution remains pending the required Go 1.27 toolchain.


- Contextual href/style follow-up: added a pixel-level regression for a derived Pattern inheriting mixed coordinate modes and child content from a template. It verifies that inherited content resolves fill from the derived Pattern's host ancestry, that a derived Pattern presentation attribute overrides that inherited fill, and that contextual tile gaps remain transparent. The test is committed directly to `main`; execution remains pending the required Go 1.27 toolchain.


- Contextual paint-server reference follow-up: added an end-to-end regression where contextual Pattern content uses a derived linearGradient with stops inherited through Gradient `href`. Assertions cover repeated red paint and transparent tile gaps. The regression is committed directly to `main`; execution remains pending the required Go 1.27 toolchain.


- Contextual Pattern composition follow-up: added a nested, independent user-space Pattern paint server inside mixed-coordinate contextual Pattern content. This covers nested paint-server sampling and transparency across repeated outer tiles; Go 1.27 execution is still pending.



- Contextual nested Pattern href follow-up: added `TestContextualPatternContentCanUseHrefDerivedNestedPattern`. The nested user-space Pattern is derived from a base Pattern, overrides only its tile width, and inherits drawable content. Pixel assertions check inherited blue content at each outer tile origin and transparent pixels across the inherited content gaps. This extends nested paint-server coverage to the interaction between contextual rasterization and Pattern template inheritance. The test is committed on `main`; Go 1.27 execution remains pending.



- Nested contextual Pattern follow-up: added `TestContextualPatternContentCanUseNestedContextualPattern`. The outer contextual Pattern child is painted by a second Pattern that is itself contextual (mixed user-space tile units and object-bounding-box content units). Pixel assertions cover repeated paint origins plus inner-content and outer-tile transparency. The regression is committed directly to `main`; run it with Go 1.27 and inspect nested cache/resource cleanup before treating this composition as verified.



- Three-level contextual Pattern follow-up: added `TestThreeLevelContextualPatternContentKeepsNestedBoundsIsolated`, extending the nested contextual Pattern chain from two levels to three. It asserts expected paint at repeated outer tile origins and transparency through inner content and outer tile gaps. Run with Go 1.27 and inspect resource accounting before treating deep nesting as verified.



- Added a bounded active-build depth for contextual Pattern paint servers, reusing `maxSVGReferenceDepth` so distinct-ID acyclic nested chains cannot recurse without a limit. The follow-up test checks the last allowed level and verifies that one level beyond is rejected without allocating or publishing cache state. Runtime verification remains pending.



- End-to-end deep-chain follow-up: generate an acyclic contextual Pattern chain longer than `maxSVGReferenceDepth` and verify it fails closed while a separate Pattern in the same document still paints. This checks recovery across independent paint servers, beyond the direct active-stack unit test.



- Nested contextual Pattern failure propagation: track a render-budget failure generation so an enclosing tile build aborts if any nested contextual Pattern failed while its children were rendered. Verify no outer transparent tile is cached after inner Filter validation failure, then repair the inner definition and retry the same outer context successfully. Keep Phase 1 open until runtime verification.



- Also cover pre-build sampling rejection: invalid contextual Pattern dimensions/viewport coordinates, unsupported units, and invalid transforms must mark the nested paint-server attempt as failed so enclosing contextual tiles are not cached as successful transparent results. Add a same-context repair-and-retry regression; runtime validation remains pending.


- Expanded invalid nested contextual Pattern sampling recovery into a table-driven regression covering unsupported tile units, non-positive tile dimensions, malformed viewport percentages, unsupported content units, and non-invertible Pattern transforms. Each case asserts that neither nested nor outer tiles are cached and that the same outer context succeeds after repairing the inner definition. Runtime execution remains pending.


- Pattern viewBox parser follow-up: added `TestPatternViewBoxTransformValidatesPreserveAspectRatioGrammar`. It checks default/valid `none`, `defer`, alignment and meet/slice forms, and rejects invalid alignment keywords, modes, token counts, and malformed defer forms. Runtime execution remains pending Go 1.27; Phase 1 acceptance remains open.


- Pattern viewBox follow-up: extended preserveAspectRatio coverage from token grammar to computed transform geometry. Regression tests now assert all nine alignment keywords, horizontal/vertical letterboxing offsets, `slice` crop translation, `none` independent scaling, malformed comma separators, and non-finite transform rejection. Runtime execution and reference-renderer pixel comparison are still pending; do not close Phase 1 based on source coverage alone.
 

- Pattern integration follow-up: added end-to-end render fixtures combining `viewBox` content mapping with Pattern placement transforms, including CSS transform precedence over `patternTransform`. Runtime and independent browser pixel verification remain pending; Phase 1 remains open.
 

- Pattern clipping follow-up: added default and explicit-hidden overflow render fixtures. SVG 2 specifies hidden overflow by default and leaves visible overflow undefined, so the tests deliberately avoid prescribing visible-overflow behavior. Go runtime and browser comparison remain pending; Phase 1 stays open.

- Pattern coordinate-system follow-up: added a render fixture confirming `viewBox` overrides `patternContentUnits="objectBoundingBox"`, as required by SVG 2. Source implementation already selects the viewBox content transform; the new regression case guards against future content-unit scaling leaks. Runtime and independent browser verification remain pending.

- Added an end-to-end pixel fixture for `patternTransform` combined with `patternUnits="objectBoundingBox"` and `patternContentUnits="objectBoundingBox"`. Next verify additional scale/rotation/skew cases and compare transform order with an independent SVG renderer; runtime execution is still pending.

- Extended the objectBoundingBox + `patternTransform` matrix coverage with a `scale(2)` pixel fixture. SVG 2 confirms the explicit transform is post-multiplied after the implicit bounding-box mapping. Remaining transform matrix cases (rotation/skew), cross-target isolation, and independent renderer comparison remain open.

- Added a non-commutative transform-list fixture for `objectBoundingBox` tile/content coordinates. It checks `translate(0.25 0) scale(2)` ordering at rendered-pixel level, complementing the independent translate and scale cases. Execution and reference-renderer confirmation remain part of Phase 1 acceptance, not grounds to advance the phase.

- Added `TestPatternObjectBoundingBoxSkewTransformsTileAndContentTogether` to verify that a skew transforms the objectBoundingBox tile basis and child-content basis together. The pixel matrix samples two rows so the skew-dependent tile phase changes with target-local y; runtime execution and independent renderer comparison remain pending.

- Added `TestPatternObjectBoundingBoxRotationTransformsTileAndContentTogether` for a 90-degree `patternTransform` with both Pattern coordinate modes set to `objectBoundingBox`. The fixture checks that the fractional Pattern x interval becomes alternating vertical bands in target space; execution and independent renderer comparison remain pending.

- Added `TestPatternObjectBoundingBoxRotationScaleListMatchesEquivalentMatrix`, comparing rendered pixels for `rotate(90) scale(2)` and its equivalent `matrix(0 2 -2 0 0 0)` on an objectBoundingBox Pattern. This adds a composition-equivalence regression without hard-coding raster edge expectations; execution and independent renderer comparison remain pending.

- Added `TestPatternObjectBoundingBoxRotationAroundCenterMatchesEquivalentMatrix`, checking that `rotate(90 0.5 0.5)` produces the same complete pixel buffer as its equivalent affine matrix. This extends Pattern transform coverage to an explicit non-origin rotation center; execution and independent renderer comparison remain pending.

- Added `TestSharedPatternDefinitionRendersContentAgainstEachTargetBounds`, an end-to-end SVG fixture that paints one user-space-tiled Pattern onto two differently sized targets while its content uses objectBoundingBox. Pixel assertions distinguish the per-target content widths while preserving the shared tile period; execution and independent renderer comparison remain pending.

- Added `TestSharedPatternDefinitionSeparatesSameSizeTargetsAtDifferentOrigins`. Unlike the different-size fixture, both targets have identical dimensions but distinct objectBoundingBox origins; pixel assertions verify each receives target-relative content and gaps. Runtime execution and independent renderer comparison remain pending.

- Added `TestSharedNestedContextualPatternRendersForDifferentTargets`, exercising a shared outer contextual Pattern whose content references a second contextual Pattern while painting two targets of different widths. The fixture checks that both targets receive nested paint and that the inter-target gap remains transparent; runtime and independent renderer comparison remain pending.

- Added `TestSharedPatternDefinitionSeparatesSameBoundsAcrossCTMs`: two identical local target boxes use one mixed-coordinate Pattern definition under identity and translated parent CTMs. Pixel assertions verify the target-local painted bands and transparent gaps move consistently with each transform, without paint leaking between targets. Execution and independent renderer comparison remain pending.


### Pattern acceptance review update (2026-12-14)

- Continued the SVG 2 Pattern source review and reconciled the CSS transform notes with current `pattern.go`: inline `style="transform:…"` is supported through the bounded CSS 2D parser and overrides `patternTransform`; full stylesheet cascade, external stylesheets, `transform-origin` / `transform-box`, and external Pattern template resources remain outside the current implementation scope.
- Expanded `docs/PATTERN_ACCEPTANCE.md` with a traceability table for geometry attributes, initial coordinate-unit values, viewBox precedence, transform composition, href template allowlist, tile clipping, and descriptive-only template children.
- This slice changes documentation only. No additional regression fixture was added because the next priority is execution and reference-renderer evidence, not duplicating existing Pattern pixel tests. Phase 1 remains open pending Go tests/vet, normative review completion, and independent renderer comparison.


### Pattern scope clarification — static SVG only (2026-12-14)

- Cross-checked the Pattern content model and animatable flags against the 2026-10-06 SVG 2 Candidate Recommendation. Pattern geometry, coordinate attributes, `patternTransform`, and `href` are marked animatable; the renderer currently evaluates static values only.
- Recorded SMIL/timeline animation, animation child execution, and Pattern event processing as explicit non-goals for the current static-renderer scope. Do not count static regression fixtures as animation coverage or imply full SVG 2 conformance.
- Updated `docs/PATTERN_ACCEPTANCE.md` with a scope table and normative reference. Pattern acceptance remains open for executed tests, `go vet`, and independent renderer comparisons.

### Legacy xlink Pattern reference fixture (2026-12-14)

- Added `testdata/pattern-reference/xlink-href-template.svg` to exercise an `xlink:href`-only Pattern template reference. The derived Pattern inherits the base definition's drawable children and coordinate mode while overriding the tile width; a direct base reference is rendered beside it as a control.
- Added the fixture to `scripts/compare-pattern-reference.sh` at its intrinsic 96×48 dimensions and documented the expected visual distinction in the reference corpus guide.
- This extends the independent-renderer corpus; it does not establish that either renderer passes. The comparison script, Go tests, and vet remain unexecuted in the current environment. Phase 1 acceptance remains open.

- Added `TestPatternHrefTakesPrecedenceOverXLinkHref` and `TestInvalidPatternHrefDoesNotFallBackToXLinkHref`. Together with the existing xlink-only inheritance case, these pin the selection rule: use unqualified `href` when present; consult legacy `xlink:href` only when `href` is absent; do not fall back after an invalid or unsupported modern `href`. The tests and documentation are committed; execution and independent renderer comparison remain pending.

- Added `TestPatternMultiLevelHrefInheritsAttributesAndContent` to verify base → middle → derived Pattern template chains. The test checks that drawable children and absent attributes propagate through intermediate nodes, while the nearest explicit `width` override wins. Runtime execution remains pending.

- Added regression coverage for the Pattern template content boundary: descriptive-only `title` / `desc` children do not suppress inherited drawable children, and presentation style comes from the referencing Pattern host rather than being copied from the referenced template. Execution and independent-renderer validation remain pending.

- Added `TestPatternMetadataChildDoesNotBlockTemplateContentInheritance` to cover the remaining non-rendering child category. Pattern template inheritance now has explicit regression coverage for metadata-only as well as title/description-only derived nodes. Execution and independent-renderer validation remain pending.

- Added `TestInvalidNestedPatternReferenceDoesNotAffectIndependentPattern` to guard failure isolation: an unresolved Pattern template must not prevent unrelated valid Pattern definitions from painting. Runtime and external-renderer validation remain pending.

- Added `TestDuplicatePatternIDLastDefinitionWinsForDirectAndHrefReferences` to characterize deterministic recovery from invalid duplicate-ID SVG. The last document-order Pattern must be selected consistently for direct paint and template `href` resolution. This is implementation recovery behavior, not a normative claim about invalid SVG. Execution and independent-renderer validation remain pending.

- Aligned Pattern collection with the global document-order ID index: a Pattern shadowed by a later non-Pattern node is no longer exposed as a paint server. Added regression coverage for direct paint and template `href` lookup under cross-element duplicate IDs. This is deterministic recovery for invalid duplicate-ID documents; runtime validation remains pending.

- Extended duplicate-ID regression coverage to inline CSS `url(#id)` paint, ensuring CSS declarations and presentation attributes observe the same global ID winner.

- Added `TestPatternPaintServerCanBeUsedForStroke` to verify Pattern paint-server integration with stroke painting, including transparent repeated tile gaps and stroke bounds. Execution and independent renderer validation remain pending.

- Added `TestPatternStrokeComposesWithDashArrayAndOpacity` to cover Pattern-backed strokes combined with dash segmentation and stroke opacity. Runtime and independent-renderer validation remain pending.


- Added `TestPatternStrokePreservesNonScalingStrokeGeometry` in `pattern_stroke_vector_effect_test.go`. This checks Pattern paint on a transformed `non-scaling-stroke` path, including the expected host-space stroke width. Runtime execution and independent-renderer comparison remain pending.


- Added `TestPatternStrokeDoesNotInheritNonScalingVectorEffect` to verify that a group-level `vector-effect` does not leak into a child Pattern-backed stroke. Together with the explicit non-scaling case, this pins both sides of the SVG inheritance boundary; runtime verification remains pending.


- Added `TestPatternStrokeMatchesSolidPaintForLineCapsAndJoins` in `pattern_stroke_cap_join_test.go`. It compares complete pixel buffers for Pattern-backed and solid-color strokes across butt/square/round caps and miter/bevel/round joins, keeping stroke geometry and paint composition independently observable. Runtime verification remains pending.


- Added `TestPatternStrokeClosedPathMatchesSolidPaintWithDash` in `pattern_stroke_closed_path_test.go`, comparing Pattern and solid paint across continuous, separated, and near-seam dash runs on a closed path. This extends stroke parity coverage from open paths to closed-path seam behavior; execution remains pending.


- Added `TestPatternStrokeFlowsIntoMarkerContextStroke` in `pattern_marker_context_stroke_test.go` to verify Pattern-backed host stroke paint is propagated into marker `context-stroke` rendering. Execution remains pending.


- Added `TestPatternFillFlowsIntoMarkerContextFill` in `pattern_marker_context_fill_test.go` to complement the Pattern-backed `context-stroke` marker case with Pattern-backed `context-fill` propagation. Execution remains pending.


- Added `TestMarkerGeometryUsesReferencedPatternFill` in `pattern_marker_paint_server_test.go` to exercise a direct Pattern paint-server reference from geometry inside a marker, separate from contextual paint inheritance. Execution remains pending.


- Added `TestPatternPaintInMarkerRespectsMarkerViewBoxTransform` in `pattern_marker_viewbox_test.go` to cover Pattern sampling inside marker geometry after non-uniform marker viewBox mapping, including viewport clipping. Execution remains pending.


- Added `TestPatternTransformComposesWithTransformedMarkerPlacement` in `pattern_marker_transform_test.go` to exercise Pattern `patternTransform` together with a transformed referencing path and its resulting marker placement. Execution remains pending.


- Added `TestMarkerGeometryUsesMultiLevelHrefDerivedPattern` in `pattern_marker_href_inheritance_test.go` to cover a two-edge Pattern href chain, inherited base children, and a nearer tile-width override when the paint server is used inside marker geometry. Execution remains pending.


- Added `TestPatternOpacityComposesWithMarkerOpacity` in `pattern_marker_opacity_test.go` to check multiplicative alpha composition when a Pattern-painted marker child is additionally composited through marker-level opacity. Execution remains pending.


- Added `TestPatternPaintUsesMarkerUnitsStrokeWidthScale` in `pattern_marker_units_test.go`. It compares the complete rendered pixel buffer for a Pattern-painted marker using `markerUnits="strokeWidth"` against an equivalent `userSpaceOnUse` marker with explicitly doubled marker, Pattern-tile, and child geometry. This checks that marker-unit scaling reaches Pattern sampling consistently rather than only scaling the marker outline. The regression is committed directly to `main`; execution and independent-renderer comparison remain pending.


- Fixed inline Pattern CSS transform parsing to ignore a trailing case-insensitive `!important` priority annotation before parsing the transform value. Added `TestPatternCSSInlineTransformAcceptsImportant`, comparing full raster output with and without the annotation while a conflicting `patternTransform` attribute is present. This is a bounded inline-style cascade correction, not general stylesheet or computed-style support. Execution and independent-renderer comparison remain pending.


- Refined Pattern inline CSS transform priority parsing to accept whitespace between `!` and `important`, plus case-insensitive priority spelling. Expanded the full-raster regression to cover `!important`, `! IMPORTANT`, and mixed-case/whitespace variants. Runtime execution and independent-renderer comparison remain pending.


- Added a full-raster regression for inline `transform:none ! IMPORTANT` overriding a non-identity Pattern `patternTransform` presentation attribute. This covers priority normalization on the `none` keyword path, not only function-list parsing; execution remains pending.


- Fixed shared inline CSS declaration preprocessing to ignore comments without splitting quoted content, and added direct parser coverage for semicolons/colons inside comments plus `! /* comment */ important`. Full Go test execution remains pending.


- Inline CSS declaration parsing now respects quoted strings, escapes, and nested parentheses/brackets when locating declaration semicolons and property/value colons. Added regression cases for URL-like values, quoted separators, and nested functions. Full Go test execution remains pending.


- Hardened inline CSS declaration parsing against malformed delimiters and unterminated strings. Mismatched closer recovery and invalid-declaration rejection now have regression tests; unterminated strings intentionally prevent unsafe semicolon-based recovery. Full test execution remains pending.


- Hardened inline-style priority parsing: `!important` is stripped only as a trailing top-level priority token, not when it appears inside strings or nested functions. Added regression coverage for literal text and case/whitespace variants.


- Added bounded CSS escape decoding and validation for inline declaration property identifiers. Ordinary names normalize case-insensitively; custom property names retain case. Custom-property substitution and full CSS tokenization remain out of scope.


- Inline CSS scanning now respects escaped separators and escaped comment openers; priority detection no longer mistakes an escaped `!` for a top-level `!important` marker. Regression tests added. Full test execution remains pending.



## Next implementation slice — CSS escape-token correctness

The current inline-style scanner has bounded handling for comments, strings, nested delimiters, escaped declaration separators, escaped property identifiers, and top-level `!important`. The next slice should close the remaining CSS escape-token edge cases before broadening stylesheet support.

Acceptance criteria:
- Treat CSS escaped newline continuations (LF, CR, FF, and CRLF) consistently in identifier scanning; CRLF is one continuation.
- Decode one-to-six-digit hexadecimal escapes using CSS code-point rules, including replacement of zero, surrogate, and out-of-range values with U+FFFD.
- Preserve the optional whitespace terminator after a hexadecimal escape without consuming following identifier characters.
- Reject malformed trailing escapes and invalid raw identifier characters without corrupting later declarations.
- Keep custom-property names case-sensitive and ordinary property names ASCII-case-insensitive.
- Add focused table-driven tests for decoder boundaries and declaration-level integration; avoid claiming full CSS Syntax or stylesheet-cascade support.
- Keep scans linear in input length and avoid unbounded allocation for hostile style attributes.

This is a bounded inline-declaration parsing increment. Full tokenization, custom-property substitution, stylesheet selectors/cascade, and external stylesheets remain out of scope. Local Go tests and vet remain the required evidence when a Go runtime is available; GitHub Actions runner-allocation failures remain temporarily non-blocking under the validation policy above.


### CSS hexadecimal escape CRLF terminator (2026-12-14)

- Corrected `decodeCSSPropertyName` so the optional whitespace terminator after a hexadecimal escape consumes CRLF as one newline sequence. Previously it consumed only CR and left LF to be rejected as an illegal raw identifier character.
- Added direct decoder coverage for CRLF termination, explicit rejection of escaped LF/CR/FF in property identifiers, and declaration-level integration proving subsequent declarations remain available.
- This is a narrow CSS escape-token correctness fix; it does not expand support to stylesheet parsing or the general CSS cascade. Tests are committed but were not executed in this environment; local Go test/vet evidence remains outstanding.


### CSS hexadecimal escape Unicode boundary tests (2026-12-14)

- Added table-driven coverage for escaped code point zero, UTF-16 surrogate values, values above U+10FFFF, and the maximum valid Unicode code point U+10FFFF.
- Added a boundary test proving a hexadecimal escape consumes only its one optional whitespace terminator; a second raw space remains invalid in an identifier.
- The existing decoder already maps invalid code points to U+FFFD and caps hexadecimal consumption at six digits; this increment locks those rules down with regression tests rather than duplicating implementation logic.
- Test execution remains pending in this environment. Do not treat GitHub Actions runner errors as a reason to stop implementation, but retain local test execution as a release gate.


### CSS identifier UTF-8 validation and escaped code-point preservation (2026-12-14)

- Reject inline property-name byte strings that are not valid UTF-8 before decoding, preventing malformed byte sequences from entering property lookup and case normalization.
- Removed the post-decoding raw-control filter: escaped code points are valid CSS identifier content even when the decoded scalar is whitespace or punctuation. Raw unescaped forbidden delimiters and whitespace remain rejected by the scanner.
- Added regression coverage for invalid UTF-8 and a hexadecimal escape that decodes to a space. This distinguishes raw token delimiters from escaped identifier code points.
- The implementation remains a deliberately narrow identifier decoder, not a complete CSS tokenizer. Full Go test execution remains outstanding.


### CSS property-name ASCII case folding (2026-12-14)

- Corrected ordinary inline CSS property-name normalization to fold only ASCII A–Z. CSS property names are ASCII-case-insensitive; Unicode lowercasing could incorrectly merge distinct non-ASCII identifiers.
- Custom properties continue to preserve their complete case-sensitive spelling.
- Added decoder and declaration-map regressions covering mixed ASCII/non-ASCII names and distinct non-ASCII case variants.
- This remains bounded inline declaration support, not a general CSS tokenizer or stylesheet cascade. Go test/vet execution remains outstanding.


### CSS identifier start and ASCII folding correctness (2026-12-14)

- Ordinary property-name normalization now folds ASCII letters only. Non-ASCII code points are preserved, avoiding Unicode case-fold collisions that CSS property-name matching does not define.
- Added the CSS identifier-start lookahead before escape decoding: a lone hyphen and a hyphen followed by an unescaped digit are rejected, while double-hyphen names and valid escaped starts remain accepted.
- Added direct decoder and declaration-map regressions for ASCII/non-ASCII case behavior and identifier-start boundaries.
- The parser remains a bounded inline-style subset. Full CSS Syntax tokenization, custom-property substitution, and stylesheet cascade are not claimed; Go tests and vet remain unexecuted.


### CSS declaration nesting bounds and scanner literal correction (2026-12-14)

- Added a maximum inline CSS delimiter nesting depth of 256. The declaration splitter tracks overflow without growing its delimiter stack beyond the limit, rejects the over-deep declaration, and resumes at the next top-level semicolon. The property/value splitter rejects over-deep values directly.
- Added regression tests proving that an over-deep declaration is discarded while a following valid declaration is still parsed.
- Corrected five backslash rune literals in the comment/declaration/priority/property scanners. Their source spelling contained duplicated escape slashes and was not a valid single-rune backslash literal; they now consistently compare against one backslash character.
- Existing XML structural limits bound node depth and attribute count, but no separate arbitrary inline-style byte limit was added in this change.
- Go test/vet execution remains outstanding; this update is not represented as runtime-verified.


### CSS !important delimiter validation (2026-12-14)

- Reworked the trailing !important recognizer to validate a typed delimiter stack instead of a scalar nesting count. Mismatched closers, unmatched closers, unterminated strings, unclosed delimiters, and nesting beyond the shared CSS limit no longer cause the priority marker to be stripped.
- Added regression coverage for crossed/mismatched parentheses and brackets, unmatched closers, and excessive nesting.
- Declaration parsing continues to reject malformed property/value structures independently; this change prevents priority detection from silently normalizing malformed values when used directly or in future parser paths.
- Full Go tests and vet remain unexecuted in this environment.


### Escaped CSS !important marker parity (2026-12-14)

- Fixed priority-marker detection so an exclamation mark preceded by an odd-length run of backslashes is treated as escaped, while even-length runs leave the marker active.
- Added regression cases for one through four consecutive backslashes immediately before !important. This closes a gap in the existing escaped-marker coverage: the declaration scanner already preserved escaped punctuation, but the priority recognizer previously stripped it.
- Full Go tests and vet remain unexecuted in this environment.


### CSS comment escape-boundary regression coverage (2026-12-14)

- Added focused tests for one through four consecutive backslashes immediately before a CSS comment opener, confirming that odd runs escape the slash and even runs allow the comment to begin.
- Added coverage that an unterminated comment consumes the remainder of the declaration text, and that comment-like text following an escaped quote remains inside the quoted string.
- Inspection found the current comment scanner's pairwise backslash consumption already follows the tested odd/even behavior; this increment strengthens regression coverage without changing parser semantics.
- Full Go tests and vet remain unexecuted in this environment.


### CSS quoted-string newline recovery (2026-12-14)

- CSS strings containing an unescaped LF, CR, or form-feed now terminate as invalid string tokens in the comment, declaration-splitting, property/value, and priority-marker scanners.
- Declaration splitting marks the affected declaration invalid and can resume at the next top-level semicolon, rather than allowing an unterminated invalid string to consume later declarations.
- Backslash-newline continuations remain supported, including CRLF as one continuation sequence.
- Added regression tests for LF/CR/FF recovery, escaped newline continuations, and direct priority-marker rejection. Full Go tests and vet remain unexecuted in this environment.


### CSS comment termination boundary regressions (2026-12-14)

- Added coverage that comment contents are opaque to quote, backslash, and nested-opener syntax: CSS comments do not nest, and the first closing `*/` terminates the comment.
- Added declaration-level coverage proving that quote-like and backslash content inside a comment cannot corrupt the following property/value scanner state.
- The implementation behavior was already consistent with these boundaries; this increment adds focused regression tests without changing comment semantics. Go tests and vet remain unexecuted in this environment.


## CSS inline-declaration scanner hardening — slice review (2026-12-14)

The bounded scanner hardening slice is complete for the currently identified edge cases: comment boundaries, quoted-string newline termination and escaped continuations, typed delimiter nesting, escaped separators, property-name escape decoding, ASCII case normalization, and top-level `!important` recognition. Focused regression tests and implementation notes are recorded above. This completion applies only to the inline declaration subset used by the current renderer; it does not imply full CSS Syntax, custom-property substitution, stylesheet selectors, computed-style cascade, or external stylesheet support.

The next implementation work returns to the Phase 1 Pattern acceptance gates in `docs/PATTERN_ACCEPTANCE.md`, not broad CSS or Text Layout expansion. Priorities are to strengthen the normative clause-to-code/test traceability, finish the independent-renderer fixture corpus and comparison report, and run the Go test/vet gates when a checkout-capable Go environment is available. Do not mark Phase 1 accepted, and do not start production Text Layout, until those gates are satisfied. The user's temporary CI runner-error waiver remains in effect and is not a passing validation result.

### CSS comment termination boundary regressions (2026-12-14)

- Added coverage that comment contents are opaque to quote, backslash, and nested-opener syntax: CSS comments do not nest, and the first closing `*/` terminates the comment.
- Added declaration-level coverage proving that quote-like and backslash content inside a comment cannot corrupt the following property/value scanner state.
- The implementation behavior was already consistent with these boundaries; this increment adds focused regression tests without changing comment semantics. Go tests and vet remain unexecuted in this environment.


## Pattern acceptance execution slice — 2026-12-15

The bounded CSS inline-declaration scanner hardening slice is closed. The next work returns to Phase 1 Pattern acceptance; this is an acceptance-evidence phase, not permission to start production Text Layout.

Ordered work:
1. Close explicit reference-precedence regression gaps for Pattern `href` versus legacy `xlink:href`, including invalid/missing/wrong-type unprefixed references when a valid legacy reference is also present. A present unprefixed `href` must remain authoritative; do not silently fall back to `xlink:href` after it fails.
2. Keep the normative clause-to-code/test matrix in `docs/PATTERN_ACCEPTANCE.md` synchronized with concrete source functions and test names. Mark source review separately from executed behavior.
3. Build and record a deterministic external-renderer fixture corpus for mixed coordinate modes, nested viewport percentages, viewBox/preserveAspectRatio, href templating, and Filter/Mask/ClipPath composition. Record renderer name/version and pixel tolerances; do not infer parity from internal pixel tests.
4. Run `go test ./...`, `go vet ./...`, and appropriate repeated-render/resource-lifecycle checks when a checkout-capable Go environment is available. Until then, report these checks as not run.
5. Fix only concrete defects revealed by code review, local execution, specification review, or reference-renderer comparison. Keep the GitHub Actions runner-allocation waiver unchanged.

Exit criteria remain the Phase 1 gates in `docs/PATTERN_ACCEPTANCE.md`. Text Layout remains gated until Pattern acceptance evidence is complete.


### Pattern href negative-precedence regression expansion (2026-12-15)

- Extended `TestPatternInvalidHrefDoesNotFallBackToXLinkHref` to cover three non-empty unprefixed href failures while a valid `xlink:href` is available: missing local target, target of the wrong element type, and external URI.
- The test checks the complete output surface remains transparent for each invalid-reference class, proving that an invalid authoritative `href` does not silently fall back to the legacy attribute.
- This is regression-authored only; local Go execution and independent-renderer validation remain outstanding.


### Empty Pattern href remains authoritative (2026-12-15)

- Corrected Pattern template reference selection to distinguish attribute absence from an empty value. The SVG 2 `href` attribute is now authoritative whenever present; legacy `xlink:href` is consulted only when the unprefixed attribute is absent.
- Expanded `TestPatternInvalidHrefDoesNotFallBackToXLinkHref` with empty and whitespace-only `href` values, each paired with a valid legacy target. This closes the empty-value fallback hole in addition to missing, wrong-type, and external-reference cases.
- Regression-authored and source-reviewed; runtime Go tests and independent-renderer validation remain outstanding.


### Pattern XLink fallback compatibility boundary (2026-12-15)

- Reconciled the pre-existing whitespace-fallback regression with SVG 2 URL-reference processing: legacy `xlink:href` is processed only when the unprefixed `href` attribute does not exist, not when its present value trims to an empty string.
- Updated `pattern_href_whitespace_fallback_test.go` to assert that a present whitespace-only `href` suppresses XLink fallback, and added `TestPatternUsesXLinkHrefWhenHrefAttributeIsAbsent` to preserve legacy-only compatibility.
- The new test expectations are specification-traced against SVG 2 Linking §16.1.7. Runtime execution remains outstanding.


### Conditional Pattern template URL resolution (2026-12-15)

- SVG 2 §14.1.1 requires template URL processing only when a listed template attribute is absent or the current paint server has no child elements other than descriptive elements. Pattern's copied-attribute list is defined in §14.3.1.
- Updated `resolvePatternDefinition` to skip optional `href` resolution for a self-contained Pattern with all nine template attributes present and drawable child content. An unresolved, external, wrong-type, or cyclic optional template reference no longer disables that independent local definition; no fallback to `xlink:href` is introduced.
- Added `TestSelfContainedPatternDoesNotRequireHrefResolution` for missing-local, wrong-element-type, and external href values with all template attributes and local drawable content supplied.
- Status: source-reviewed and regression-authored; Go execution and independent-renderer comparison remain outstanding.


### Multi-level Pattern fallback and local-content boundaries (2026-12-15)

- Rechecked the implementation against SVG 2 §14.1.1: each copied attribute is resolved independently through the template chain; child-content cloning is independent and occurs only when the current Pattern has no non-descriptive child elements.
- Added `TestPatternHrefMultiLevelAttributeResolutionPreservesLeafContent`: nearest values win per attribute across base → middle → leaf, while a drawable leaf child replaces inherited base content.
- Added `TestPatternInvalidOptionalHrefKeepsOwnContentWhenAttributesAreMissing`: an unresolved optional href does not invalidate the Pattern's own drawable content; missing attributes remain absent for normal initial-value processing.
- Regression-authored and source-reviewed. Runtime Go tests and independent reference-renderer comparisons remain pending.


### Invalid-template and depth-limit semantics (2026-12-15)

- Corrected cycle, invalid-intermediate-reference, and over-depth regressions to distinguish stopping an unsafe template traversal from invalidating the current Pattern. A broken optional template reference must not erase the current Pattern's own drawable children; missing template attributes remain unresolved and use their initial values.
- Updated the acceptance matrix to state that XLink fallback applies only when unprefixed `href` is absent, and to distinguish empty/whitespace `href` precedence.
- Source-reviewed against SVG 2 §14.1.1; runtime Go execution and independent renderer checks remain pending.


### Pattern initial values after template-chain exhaustion (2026-12-15)

- SVG 2 §14.1.1 requires initial values to be substituted only after all valid template references are exhausted. Pattern §14.3.1 defines initial values: `x/y/width/height = 0`, `patternUnits = objectBoundingBox`, `patternContentUnits = userSpaceOnUse`, and `patternTransform = identity`; `viewBox` is as-if-not-specified and `preserveAspectRatio` defaults to `xMidYMid meet` when applicable.
- Added `TestPatternHrefInvalidTailUsesPatternInitialValues`: a valid intermediate Pattern contributes width/height, its own missing template target exhausts the chain, and the derived Pattern is expected to use the initial coordinate-unit modes. The pixel assertions distinguish objectBoundingBox tile sizing from userSpaceOnUse content coordinates.
- Existing parser/render defaults were inspected; no default-value code change was needed. Test is regression-authored, not runtime-verified.


### Multi-level Pattern shadow-content source selection (2026-12-15)

- Added `TestPatternHrefMultiLevelShadowContentUsesNearestNonDescriptiveTemplate`.
- The fixture checks both branches of SVG 2 §14.1.1: a descriptive-only intermediate Pattern recursively uses the base Pattern's drawing, while an intermediate Pattern with drawable content becomes the nearest source for a further derived Pattern. It also verifies the original base remains independently paintable.
- Existing shadow-style tests continue to check that template Pattern presentation attributes and inline style do not become derived-host styles, while cloned child declarations remain in effect. Source-reviewed; runtime execution remains pending.


### Multi-level Pattern viewBox and preserveAspectRatio rendering (2026-12-15)

- Added `TestPatternHrefMultiLevelViewBoxAndPreserveAspectRatioRender`: the base supplies `viewBox` and tile geometry, the middle overrides only `preserveAspectRatio`, and the leaf inherits both across two href edges.
- Pixel assertions distinguish the middle template's `xMidYMid meet` from the base's `none` by checking the vertical letterbox margin. This also exercises the rule that `viewBox` establishes the content coordinate system and overrides `patternContentUnits`.
- Source-reviewed against SVG 2 §14.3.1; test authored but not runtime-verified.


### Multi-level viewBox versus inherited patternContentUnits (2026-12-15)

- Added `TestPatternHrefMultiLevelViewBoxOverridesInheritedContentUnits`: the base supplies `patternContentUnits="objectBoundingBox"` and child content, the middle supplies `viewBox`, and the leaf inherits both through the href chain.
- Rendered-pixel assertions verify the inherited viewBox controls child coordinates: the one-unit-wide child remains narrow rather than being expanded to the full object-bounding-box tile. This checks the SVG rule that `patternContentUnits` has no effect when `viewBox` is specified.
- Regression-authored and source-reviewed; runtime Go tests and reference-renderer comparison remain pending.


### Multi-level patternTransform with inherited viewBox (2026-12-15)

- Added `TestPatternHrefMultiLevelTransformComposesWithInheritedViewBox`: the base template supplies the viewBox and drawable content, the middle template supplies `patternTransform`, and the leaf inherits both independently.
- Pixel expectations verify that viewBox content mapping remains separate from transformed tile placement: the scaled child appears at the translated repeated-tile positions, while the unshifted positions remain transparent.
- Regression-authored; runtime Go tests and independent renderer comparison remain pending.


### Rendered viewBox slice clipping (2026-12-15)

- Added `TestPatternViewBoxSliceCropsContentToTileViewport` for a 2:1 viewBox mapped into a square Pattern tile with `preserveAspectRatio="xMinYMid slice"`.
- Pixel expectations verify the enlarged child content is clipped at each tile viewport and repeats at the expected tile offsets. Runtime execution and independent-renderer comparison remain pending.


### Pattern slice four-edge coverage and next acceptance plan (2026-12-15)

- Added `pattern_viewbox_slice_left_top_edges_test.go` with explicit left- and top-edge child-overflow pixel regressions. Existing right- and bottom-edge fixtures complete the four-boundary inventory.
- Updated `docs/PATTERN_SLICE_CLIPPING.md` and `docs/PATTERN_ACCEPTANCE.md` to map each tile edge to its concrete test and state that the cases are authored, not runtime-verified.
- No production renderer behavior changed in this slice.

#### Next execution plan: Pattern acceptance evidence closure

1. **Source/spec traceability:** audit the current Pattern implementation against SVG 2 §§14.1, 14.1.1, 14.3.1 and 14.3.2. For each supported behavior, record the concrete source function and focused test; explicitly list unsupported external references and CSS cascade boundaries.
2. **Transform matrix:** strengthen exact pixel oracles for nested Pattern-content transforms and combined target transforms (translation, non-uniform scale, rotation and skew). Avoid adding duplicate fixtures without a distinct coordinate-space assertion.
3. **Reference corpus:** define deterministic SVG fixtures for mixed coordinate modes, nested viewport percentages, viewBox meet/slice, href template inheritance, and Pattern + Mask / Filter / ClipPath composition. Record the independent renderer and version, raster dimensions, color/alpha comparison method, and per-fixture tolerance before interpreting differences.
4. **Execution evidence:** run focused Pattern tests, `go test ./...`, `go vet ./...`, repeated-render/resource-lifecycle checks, and race tests where the concurrency contract permits. Record commands and actual outcomes; if the Go checkout/runtime remains unavailable, mark each check not run rather than passing.
5. **Defect-only fixes:** make production changes only for defects demonstrated by source/spec review, executable regressions, or independent-renderer comparisons. Keep public APIs stable and the Go standard-library-only constraint.
6. **Exit review:** update the acceptance matrix with evidence and explicit limitations. Phase 1 remains open until all required gates in `docs/PATTERN_ACCEPTANCE.md` have evidence. Only then may Phase 2A Text compatibility inventory begin; do not start production Text rendering early.

The GitHub Actions runner-allocation waiver remains unchanged and is not a validation result.

### Pattern source traceability and non-zero viewBox origin (2026-12-15)

- Audited `pattern.go` entry points for template/shadow-content resolution, coordinate-unit separation, viewBox mapping, Pattern transform application, viewport-relative percentages, and tile/context raster lifecycle.
- Added a source-to-requirement table and explicit compatibility boundaries to `docs/PATTERN_ACCEPTANCE.md`. The audit distinguishes local-fragment-only href resolution and transform-specific inline CSS handling from full external-resource and CSS support.
- Added `TestPatternViewBoxTransformAccountsForNonZeroViewBoxOrigin` for exact meet, slice, and none affine matrices with non-zero viewBox origins.
- No production renderer change was justified by this source-only pass. All newly authored tests remain unexecuted in this session.

#### Next focused increment

1. Add a rendered-pixel fixture proving a non-zero viewBox origin is applied consistently to child geometry, including when tile placement has a Pattern transform.
2. Review nested viewport percentage resolution against SVG viewport establishment and nested SVG behavior; identify any unsupported unit syntax explicitly.
3. Inspect contextual tile cache keys and lifecycle against target transforms, bounds, and viewport changes; add tests only where a cache collision or stale-context scenario is not already represented.
4. When local Go execution is available, run the new geometry test and focused Pattern tests before broadening the fixture corpus. Keep the full suite, Vet, race checks, and independent renderer comparison as explicit acceptance gates.

No Phase 1 exit is declared, and Text rendering remains gated on Pattern acceptance.

### Rendered non-zero Pattern viewBox origin with transformed tile placement (2026-12-15)

- Added `pattern_viewbox_nonzero_origin_render_test.go` with `TestPatternViewBoxNonZeroOriginComposesWithPatternTransform`.
- The exact pixel oracle combines a non-zero viewBox origin, meet alignment, and translated Pattern tile placement. This complements the affine-only meet/slice/none matrix added in `pattern_viewbox_geometry_test.go`.
- Test authored but not runtime-verified; no production code changes were made.


### Pattern viewport percentage resolution matrix (2026-12-15)

- Added `pattern_viewport_percentage_resolution_test.go` to isolate positional versus length percentage semantics: x/y include the active viewport origin; width/height use the extent only.
- Covered negative percentages, axis-specific extents, invalid/non-finite viewport contexts, malformed percent syntax, and unsupported units.
- Source review found the contextual cache key already records target bounds, all six CTM values, viewport origin/dimensions, and raster scales; the fast per-Pattern shortcut additionally checks render-cache identity and viewport context. Existing tests already exercise matrix-field changes, viewport changes, transformed bounds, sibling nested viewports, retry, and release behavior. No duplicate cache test or production modification is warranted by this pass.
- Test authored and documented; runtime Go execution remains pending.

#### Next focused increment

1. Add rendered integration coverage for percentage x/y/width/height under a rotated or skewed nested SVG viewport, asserting both placement and clipping.
2. Review Pattern percentage behavior when viewport dimensions are established through nested viewBox plus preserveAspectRatio meet/slice; record any unsupported corner cases.
3. Once a local Go runtime is available, run the viewport percentage unit tests and the nested viewport/cache integration subset before any implementation changes.
4. Keep full-suite, Vet, race, resource lifecycle, and independent-renderer parity as separate acceptance gates.


### Transformed nested viewport percentage rendering (2026-12-15)

- Added `pattern_transformed_nested_viewport_percent_render_test.go` to join percentage coordinate resolution with an ancestor-transformed nested SVG viewport. The fixture asserts tile placement, gaps, and transformed viewport clipping in rendered pixels.
- This complements the unit-level positional-versus-length percentage matrix, nested viewport cache isolation fixtures, and skewed viewport clipping regression. It does not yet cover percentages under skew/rotation or all preserveAspectRatio meet/slice combinations.
- Regression authored and source-reviewed; runtime execution remains pending.

#### Next focused increment

1. Add a second rendered fixture with a skewed or rotated ancestor transform and percentage-based Pattern tile geometry; assert placement using robust interior samples and transformed viewport clipping.
2. Cover percentage resolution with a nested viewBox whose aspect ratio differs from the viewport under preserveAspectRatio meet and slice.
3. Run the focused viewport/Pattern tests and `go test ./...` / `go vet ./...` when a checkout-capable Go runtime is available; do not report unexecuted checks as passing.
4. Continue building the independent renderer corpus and leave Phase 1 open until execution and parity evidence are recorded.


### Skewed nested viewport percentage rendering (2026-12-15)

- Added `pattern_skewed_nested_viewport_percent_render_test.go`: percentage tile coordinates and dimensions are rendered inside a nested non-zero-origin viewBox under an ancestor `skewX(15)` transform. Pixel samples cover tile periods, gaps, and the transformed viewport boundary.
- Together with the prior scale/translation fixture, this now exercises two materially different ancestor transforms. Rotation and meet/slice letterboxing/cropping remain uncovered by this specific combined percentage fixture.

#### Next focused increment

1. Add percentage Pattern geometry coverage for a nested viewBox using `preserveAspectRatio="xMidYMid meet"` where letterboxing is visible.
2. Add a corresponding `slice` case and assert clipping against the tile/viewBox and nested viewport boundaries independently.
3. When a Go checkout/runtime is available, run both transformed viewport fixtures plus the existing nested viewport and Pattern viewBox suites; then run `go test ./...` and `go vet ./...`.
4. Compare the focused SVG fixtures with an independent SVG renderer before closing Pattern Phase 1.


### Nested viewBox meet/slice percentage rendering (2026-12-15)

- Added an end-to-end paired fixture for `preserveAspectRatio="xMidYMid meet"` and `"xMidYMid slice"` with a non-zero-origin viewBox whose aspect ratio differs from the nested viewport.
- The test checks percentage-derived Pattern tile origins and periods after viewBox mapping, internal mark/gap samples, and clipping at the nested viewport edges.
- Together with the existing scale/translation and skew fixtures, percentage Pattern geometry now has authored rendering coverage across translation/scale, skew, meet letterboxing, and slice cropping. Rotation remains a possible follow-up; local execution and reference-renderer comparison are still acceptance requirements.

#### Next focused increment

1. Review the percentage resolution path against the relevant SVG coordinate-system rules, especially which viewport establishes userSpaceOnUse percentage bases before preserveAspectRatio mapping.
2. Add a rotation + nested viewport percentage fixture only if the existing rotation coverage does not already exercise this exact combination.
3. When a Go checkout/runtime is available, run the new meet/slice test and the transformed/skewed viewport tests, then `go test ./...` and `go vet ./...`.
4. Compare representative meet/slice fixtures against an independent SVG renderer and record pixel-level parity or intentional differences before closing Pattern Phase 1.


### Correct Pattern viewport percentage origin handling (2026-12-15)

- Source review against SVG 2 Coordinates §8.9 found that the previous resolver added the non-zero viewBox minimum to percentage-based Pattern x/y values. The specification defines these as percentage values of the active viewport's viewBox width/height in user units; the viewBox transform already accounts for the source origin.
- Corrected `parsePatternCoordinateInViewport` to resolve percentages from the active width/height only, and updated direct and rendered regression expectations for non-zero-origin nested viewports, ancestor transforms, skew, and meet/slice.
- This is a behavioral correction, not merely additional test coverage. The updated fixtures and source are committed, but no Go tests have yet been executed in this remote-only workflow.

#### Next focused increment

1. Inspect the other viewport-relative percentage consumers (notably marker and nested SVG geometry) for the same origin-versus-extent confusion; do not change them without a matching SVG rule and focused regression.
2. Verify the corrected Pattern fixtures against an independent renderer and run focused tests plus `go test ./...` / `go vet ./...` when a checkout-capable runtime is available.
3. Keep Pattern Phase 1 open until runtime and reference-renderer evidence is recorded.


### Audit of adjacent viewport percentage consumers (2026-12-15)

- Reviewed `nestedSVGLength` and marker `refX`/`refY` percentage handling. Both use an extent-relative percentage result and do not add a non-zero viewBox minimum, so no corresponding origin correction was needed.
- Added `nested_svg_percentage_nonzero_parent_viewbox_test.go` to preserve nested SVG x/y percentage behavior with a non-zero parent viewBox.
- Identified the mask `userSpaceOnUse` percentage-region calculation as a separate audit item: it currently derives percentages from target bounds, so its base and coordinate semantics need dedicated SVG-spec review before any change.
- No Go tests were run in this remote editing pass.

#### Next focused increment

1. Add the nested non-zero-viewBox mask percentage fixture and confirm the active viewport's viewBox extents are used without adding its minimum coordinates.
2. Audit filter region percentage/default handling: current source uses viewport extents for explicit userSpaceOnUse percentages but adds viewport origins and retains target-bounds defaults; verify these against Filter Effects before changing them.
3. Add a non-zero-origin parent viewBox regression for marker percentage refX/refY if existing marker coverage does not already exercise it.
4. Run the corrected Pattern and adjacent viewport percentage tests in a checkout-capable Go environment; then run `go test ./...` and `go vet ./...`.
4. Keep Pattern Phase 1 open until runtime and independent-renderer evidence is recorded.


### Correct userSpaceOnUse mask percentage regions (2026-12-15)

- SVG 2 viewport-unit rules and the mask region coordinate model show that userSpaceOnUse mask x/width percentages use the active viewport's viewBox width, while y/height percentages use its viewBox height. They must not be derived from the painted target's object bounds.
- Corrected the mask region calculation in `engine.go`; its default `-10%/-10%/120%/120%` region is now also based on the active viewport when `maskUnits="userSpaceOnUse"`.
- Added `mask_user_space_percentage_region_test.go` to cover explicit viewport-relative percentages, nested non-zero-viewBox extents, and default-region sizing against a target smaller than the viewport.
- The mask change is authored and documented; Go execution and independent renderer comparison remain pending.

#### Next focused increment

1. Add a nested non-zero-viewBox mask percentage fixture to confirm the active viewport's viewBox extents are used without adding its minimum coordinates.
2. Review filter region percentage handling for the same viewport-versus-target-bounds distinction.
3. Run focused Pattern, mask, and viewport tests, then `go test ./...` and `go vet ./...` when a checkout-capable runtime is available.
4. Keep Pattern Phase 1 open until runtime and independent-renderer evidence is recorded.


### Correct userSpaceOnUse filter region percentages (2026-12-15)

- Reviewed Filter Effects Level 1 §8. The filter region coordinate system is selected by `filterUnits`; userSpaceOnUse values are interpreted in the referencing element's current user coordinate system, while objectBoundingBox values are relative to the referencing element's bounds.
- Corrected `svgFilterRegion`: userSpaceOnUse x/y percentages now resolve from the active viewport extents without adding a non-zero viewBox minimum. The default `-10%/-10%/120%/120%` region now uses the same viewport coordinate system. objectBoundingBox percentages and defaults remain target-bounds-relative.
- Added `filter_user_space_region_percentage_test.go` covering non-zero viewBox transform behavior, viewport-relative defaults, and unchanged objectBoundingBox percentages.
- Removed now-obsolete viewport-origin plumbing from filter-region resolution.
- No Go tests have been executed in this remote editing pass.

#### Next focused increment

1. Audit explicit `primitiveUnits="userSpaceOnUse"` subregion percentages. The current resolver derives percentage axes from target bounds and adds target minima to x/y; compare this with the active user coordinate system and viewport percentage rules before changing it.
2. Rework primitive subregion defaults against Filter Effects Level 1 §9.4: normally use the union of referenced input subregions; for standard inputs and `feTile`, the specification defines the special 0%/0%/100%/100% default relative to the filter region. Do not treat target geometry bounds as a universal default.
3. Add rendered filter-region clipping coverage with nested non-zero viewBox and transformed target geometry.
4. Run focused filter/Pattern/mask tests, then `go test ./...` and `go vet ./...` in a checkout-capable Go environment.
5. Compare the filter fixtures with an independent SVG renderer and retain Pattern Phase 1 as open until its runtime/reference evidence is complete.


### Filter primitive subregion specification follow-up (2026-12-15)

- Filter Effects Level 1 §9.4 specifies that primitive x/y/width/height default to the union of the subregions of referenced inputs. For primitives with no referenced inputs, standard inputs, and `feTile`, the special default is 0%/0%/100%/100% relative to the filter region.
- The current implementation's fallback to target geometry bounds is therefore not a generally valid default model. This requires input-graph-aware resolution, not a simple viewport percentage substitution.
- Explicit userSpaceOnUse primitive percentages also need review against the active referencing user coordinate system. Current code derives their axes from target bounds and adds target minima to positional values; do not change until a focused test matrix covers standard inputs, named results, and objectBoundingBox behavior.
- Source changes for this follow-up are intentionally deferred; only the specification-backed task has been recorded.


### Correct explicit userSpaceOnUse filter primitive percentages (2026-12-15)

- Filter Effects Level 1 §9.4 defines primitive subregion coordinates in the coordinate system selected by `primitiveUnits`. For `userSpaceOnUse`, percentage lengths use the active viewport's width/height extents; x/y percentages are not offset by the referencing target's geometry bounds.
- Updated `svgFilterPrimitiveRegion` to receive the active viewport extents, resolve userSpaceOnUse percentages per axis, and avoid adding target bounds minima. `objectBoundingBox` percentages remain fractions of the target bounds.
- Added `filter_primitive_user_space_percentage_test.go` for non-zero viewBox transform behavior and objectBoundingBox regression coverage.
- This increment corrects explicit percentage coordinate resolution only. Primitive subregion defaults remain a separate open issue: §9.4 requires the union of referenced input subregions in the general case, and filter-region-relative 0%/0%/100%/100% for no-input, standard-input, and `feTile` special cases. Current code does not yet track per-result subregions.
- No Go tests have been executed in this remote editing pass.

#### Next focused increment

1. Introduce per-result primitive subregion tracking alongside the existing `results` image map, including standard inputs and named results.
2. Derive each primitive's omitted x/y/width/height from the union of referenced input subregions; implement the §9.4 special cases for no inputs, standard inputs, and `feTile`.
3. Add coverage for a named result whose subregion differs from the target bounds, a two-input `feBlend`/`feComposite` union, and `feTile` defaulting to the full filter region.
4. Run focused filter/Pattern/mask tests, then `go test ./...` and `go vet ./...` in a checkout-capable Go environment.


### Track filter primitive input subregions (2026-12-15)

- Added per-filter execution tracking for the current primitive subregion and named `result` subregions alongside the existing image result map.
- Added input-subregion selection for named results, the standard inputs `SourceGraphic`/`SourceAlpha`, multi-input primitives, and `feMergeNode` inputs (including its implicit current input).
- `feFlood`, `feImage`, `feTurbulence`, and `feTile` use the filter region as their default primitive subregion, matching the Filter Effects §9.4 special handling.
- When all four primitive region attributes are omitted, the primitive now clips to the computed input-subregion default rather than unconditionally using the entire filter region.
- Added `filter_primitive_input_subregion_test.go` for named-result inheritance, two-input union, standard inputs, feTile, input-independent primitives, and feMerge implicit current input.
- Important limitation: partial explicit x/y/width/height attributes still use the legacy target-bounds fallback for omitted components. Mapping a device-space input union back through transformed/objectBoundingBox primitive coordinate systems is a separate remaining task. Runtime tests have not been run.

#### Next focused increment

1. Implement partial-attribute defaults by transforming the input-subregion union back into primitive coordinate space, including non-axis-aligned transforms and objectBoundingBox.
2. Confirm no-input primitive categories and the exact feTile/input defaults against the current Filter Effects specification text; expand validation and tests.
3. Add end-to-end filter chain rendering tests where named-result bounds are smaller than target bounds, then blend/composite unions and tile behavior.
4. Run focused filter tests, `go test ./...`, and `go vet ./...` in a checkout-capable environment; compare fixtures with an independent renderer.



### Partial filter primitive subregion defaults (2026-12-15)

- Added inverse mapping of the input-subregion device rectangle into primitive coordinate space before resolving omitted x/y/width/height components.
- The inverse mapping transforms all four rectangle corners, preserving conservative bounds for rotated and skewed targets and for objectBoundingBox primitive units.
- A non-invertible transform now fails explicitly when partial attributes require input-subregion-derived defaults; fully explicit primitive regions and the all-attributes-omitted fast path do not require this inverse mapping.
- Added focused helper and integration tests for axis-aligned, rotated, skewed, userSpaceOnUse partial attributes, objectBoundingBox partial attributes, and non-invertible transforms.
- Runtime tests and independent renderer comparisons remain pending; do not mark this work as validated until executed.

- Added an end-to-end named-result filter chain regression: a small `feFlood` result is offset into a primitive whose explicit x is combined with inherited y/width/height defaults; the rendered output is checked pixel-by-pixel for exact clipping.

- Fixed default input-subregion union for two-input filter primitives: when `in` is omitted and `in2` is named, the implicit current result is now included alongside the second input. Added focused coverage for `feBlend`, `feComposite`, and `feDisplacementMap`, including clipping to the filter region.

- Added an end-to-end pixel regression for `feBlend` with omitted `in` and named `in2`: the current result and second input occupy disjoint regions, and both must survive the primitive's default subregion union while pixels outside the union remain transparent.

- Tightened the implicit-current/in2 union rule to the actual two-input primitives (`feBlend`, `feComposite`, and `feDisplacementMap`). A regression ensures an irrelevant `in2` attribute on a single-input primitive cannot expand its default subregion.

- Added a pixel-level `feComposite operator="over"` regression with omitted `in` and named `in2`, verifying both disjoint input subregions remain visible and output outside their union is transparent.

- Added an end-to-end `feMerge` regression combining two disjoint named `feFlood` results. Pixel assertions verify both source subregions survive and pixels outside their union are transparent.

- Added an end-to-end `feMerge` regression combining an implicit-current `feMergeNode` with an explicitly named input. Pixel assertions verify both disjoint subregions survive the merge and output outside their union remains transparent.

- Added an end-to-end `feDisplacementMap` regression with an omitted `in` and a separately bounded named `in2` map. With zero displacement, the source pixels remain unchanged and the disjoint map-only subregion contributes no output pixels; the test guards the two-input default-region union path.

- Rechecked the default-subregion special cases against Filter Effects §9.4: if any referenced input is one of the standard inputs (`SourceGraphic`, `SourceAlpha`, `BackgroundImage`, `BackgroundAlpha`, `FillPaint`, or `StrokePaint`), the default primitive subregion is the complete filter region, even when another input is a smaller named result. Added a table-driven regression for all six standard input names mixed with a named second input. Specification reference: https://www.w3.org/TR/filter-effects-1/#filter-primitive-subregion.

- Corrected `feTile` to repeat the referenced primitive's recorded subregion rather than infer a tile from non-transparent pixel bounds. The source subregion is passed explicitly, clipped to the source surface, and transparent pixels within that rectangle remain part of the repeated tile. Added an end-to-end regression where a small explicitly bounded `feFlood` is tiled across the complete default `feTile` region.
- Specification basis: Filter Effects §9.4 and §9.20 define `feTile` as repeating the referenced primitive subregion to fill its own primitive subregion; the input tile's subregion, not its non-transparent pixel extent, determines tile dimensions and origin.

- Added a focused `feTile` surface test with a non-zero-origin, non-transparent-pattern source subregion. It verifies tile phase/origin and confirms transparent pixels inside the referenced subregion are preserved rather than trimmed away.

- Fixed the initial `SourceGraphic` surface to be clipped to the filter region before any primitive samples it. This enforces the filter region's input-image hard clipping boundary, not merely output clipping after each primitive.
- Added an end-to-end regression where the source graphic lies entirely outside an explicit filter region but a blur could otherwise spread its pixels into that region.

- Added a companion regression proving `SourceAlpha` is derived from the already filter-region-clipped `SourceGraphic`, so the alpha input cannot reintroduce pixels that the filter region excluded.

- Fixed `feTile in="namedResult"` to use the referenced result's recorded primitive subregion, rather than the immediately preceding primitive's region. Added an end-to-end regression with two differently colored results in disjoint regions and an explicit tile reference to the first result.

- Added an end-to-end regression for reusing the same `result` name on successive primitives. It verifies that both the named surface and its recorded subregion resolve to the latest preceding result when consumed by `feTile`.


### Partial primitive subregion composition regressions (2026-12-15)

- Added an end-to-end partial-attribute `feBlend` fixture with two disjoint named `feFlood` results. Explicit `x` replaces only that component; omitted `y`/width/height must be derived from the union of both input subregions. Pixel assertions verify both inputs and the clipped output boundary.
- Added an end-to-end partial-attribute `feTile` fixture. Explicit `x` is combined with the Filter Effects §9.4 filter-region defaults for omitted components, while the repeated source tile continues to use the referenced named result's own subregion.
- These tests extend the existing partial-default matrix from a single named input to multi-input union and the `feTile` special case. They are authored but not runtime-validated in this remote-only pass.

#### Next focused increment

1. Review partial primitive subregion resolution under nested viewBox transforms and transformed target geometry; add rendered fixtures where inverse-mapped input bounds are rotated or skewed and one or two explicit region attributes override the corresponding defaults.
2. Verify objectBoundingBox partial defaults against Filter Effects §9.4 with non-zero target origins and non-uniform target transforms; keep normalized primitive coordinates separate from user-space viewport percentages.
3. Audit per-primitive clipping and named-result region replacement together for `feMerge`, repeated result names, empty results, and primitives whose output is transparent but whose declared subregion is non-empty.
4. Run focused filter tests, `go test ./...`, and `go vet ./...` when a checkout-capable Go environment is available; compare representative transformed fixtures with an independent SVG renderer. GitHub Actions runner failures remain temporarily waived and must not be represented as passing validation.


### Transformed partial primitive subregion coverage (2026-12-15)

- Added direct region-resolution regressions for partial primitive attributes under a 90-degree rotation and a skew transform. Each fixture supplies a device-space input subregion, explicitly overrides only x, and verifies that omitted components are inverse-mapped into primitive coordinates before the region is transformed and clipped.
- Added an objectBoundingBox case with a non-zero target origin and non-uniform target scale. It verifies that the input union is normalized in the target bounding-box coordinate system before an explicit percentage x is applied.
- The coverage is source-authored only; local execution and independent SVG renderer comparison remain pending.

#### Next focused increment

1. Add end-to-end rendered fixtures for rotated and skewed targets with partially explicit primitive subregions, verifying actual pixels rather than only computed rectangles.
2. Exercise empty named-result subregions and transparent-but-non-empty named results; ensure region metadata is not inferred from alpha bounds and that partial defaults remain deterministic.
3. Verify the same cases through `feMerge` and `feTile`, including non-zero-origin result subregions and repeated result names.
4. Run focused filter tests, `go test ./...`, and `go vet ./...` when a checkout-capable Go environment is available; compare representative fixtures against an independent renderer. Keep CI infrastructure failures separate from code-validation results.


### Preserve empty named filter input subregions (2026-12-15)

- Fixed `filterPrimitiveInputRegion` so a successfully resolved named input with an empty subregion remains empty instead of falling back to the previous primitive's current subregion.
- The input-union calculation now distinguishes “no input was resolved” from “resolved inputs whose union is empty”. This prevents empty named results from unexpectedly expanding downstream primitive bounds.
- Added focused coverage for an empty named result, unions containing an empty and a non-empty named result, transparent-but-non-empty result metadata, and the implicit-current fallback.
- No runtime tests were executed in this remote editing pass.

#### Next focused increment

1. Add end-to-end filter-chain fixtures where a primitive declares a non-empty region but produces fully transparent pixels; verify subsequent primitives inherit that declared region rather than alpha-derived bounds.
2. Add end-to-end coverage for an empty named-result input followed by a partial primitive region, ensuring omitted components do not expand to the preceding current result.
3. Review empty-region behavior for `feMerge`, `feTile`, and two-input primitives, including one empty input paired with one non-empty input.
4. Run the focused filter suite, `go test ./...`, and `go vet ./...` when a checkout-capable Go environment is available. Keep CI infrastructure failures separate from code-validation results.


### feMerge input-subregion union validation (2026-12-15)

- Added focused unit coverage for `feMerge` input-region union across multiple named results, including an empty named input paired with a non-empty input.
- Covered the `feMergeNode` default input behavior: an omitted `in` references the current previous-primitive result and contributes its declared subregion to the union.
- Added an end-to-end render fixture with two disjoint named `feFlood` results merged without explicit primitive-region attributes. Pixel assertions verify both islands survive and pixels outside the union remain transparent.
- No source-code change was required in this increment; the existing region resolver already handles the tested `feMerge` semantics. Tests are committed but have not been executed in a local Go runtime.

#### Next focused increment

1. Add end-to-end transparent-but-non-empty result chains: produce a fully transparent result with a declared non-empty primitive region, reference it by name in a later primitive, and verify region metadata is retained independently of alpha bounds.
2. Cover an empty named result followed by partially explicit primitive attributes, confirming omitted region components remain empty rather than falling back to the prior current result.
3. Exercise `feTile` with empty and transparent named inputs and verify its special filter-region output defaults remain distinct from the input tile's source subregion.
4. Review named-result replacement when the same `result` name is declared more than once; ensure subsequent references resolve to the most recent surface and its matching subregion.
5. Run the focused filter tests, `go test ./...`, and `go vet ./...` when a checkout-capable Go environment is available. Continue to treat GitHub Actions infrastructure failures as non-blocking, without claiming tests passed when not executed.


### Transparent and empty named-result subregion chains (2026-12-15)

- Added an end-to-end transparent-result regression: `feFlood` creates a fully transparent named surface with a non-empty declared region; a downstream arithmetic `feComposite` generates opaque pixels from its constant term. Pixel assertions prove output is limited to the transparent input's declared region, not alpha-derived bounds.
- Added an end-to-end empty-result/partial-attribute regression: an empty named result is retained, a later primitive establishes a larger current region, and a partial `feComposite` explicitly references the earlier empty result. Its omitted region components must remain empty instead of expanding to the current result.
- These fixtures exercise the named result image and region metadata as separate pieces of state through actual filter execution.
- No production-code change was necessary in this increment; existing `resultRegions` bookkeeping and the empty-input distinction satisfy these cases by inspection. The new tests are committed but have not been executed in a local Go runtime.

#### Next focused increment

1. Exercise transparent and empty named results through `feTile`, including non-zero-origin source regions and a fully transparent tile whose declared subregion still controls tile phase and repetition.
2. Add an end-to-end `feMerge` case where an empty named input is combined with a non-empty input, then verify the output region is the union and no pixels appear outside it.
3. Audit repeated `result` names across different primitive types, checking that the latest image and latest subregion are replaced together; include a chain where the earlier and later regions are disjoint.
4. Run focused filter tests, `go test ./...`, and `go vet ./...` when a checkout-capable Go environment is available. Remote CI infrastructure failures remain non-blocking and must not be reported as successful test execution.


### Empty-input feTile and feMerge integration; tile-test API alignment (2026-12-15)

- Added an end-to-end `feTile in="emptyNamedResult"` fixture. A later non-empty current result is deliberately present, so the assertion detects accidental fallback from the explicitly referenced empty tile region to the current result.
- Added an end-to-end `feMerge` fixture combining an empty named input with a disjoint non-empty named input. Pixel assertions verify that the non-empty island survives and no pixels are emitted outside its region.
- Audited existing tile helper tests against the current `tileFilterSurface(dst, src, sourceRegion)` signature. Two legacy phase tests still called the older two-argument form; updated them to pass `src.Bounds()` explicitly. This is a source-level test compile correction, not a renderer behavior change.
- Existing direct tile tests already cover non-zero-origin source regions, transparent holes inside the tile, negative-coordinate phase, and clearing a destination for an empty transparent source. The new end-to-end test adds the named-empty-result path.
- No Go test command was executed in this remote-only pass; do not interpret the CI issue waiver as a passing test result.

#### Next focused increment

1. Audit every `tileFilterSurface` call site and every filter tile test for signature consistency, including any non-test helper or benchmark references.
2. Add an end-to-end transparent-but-non-empty named tile result with internal transparent gaps and non-zero source origin; verify the tile phase is determined by the declared primitive subregion, not visible pixel bounds.
3. Verify repeated `result` names across different primitive types replace both the surface and its recorded subregion; add a disjoint-region rendered regression if existing coverage is not sufficient.
4. Run focused filter tests, `go test ./...`, and `go vet ./...` when a checkout-capable Go environment is available.


### Transparent tile patterns and cross-type named-result replacement (2026-12-15)

- Added an end-to-end transparent named-tile fixture. Two disjoint `feFlood` outputs are merged into a named pattern whose declared region has a non-zero origin and contains transparent gaps; `feTile` must repeat the full declared union rectangle, including those gaps, rather than trimming to visible pixels.
- Added an end-to-end repeated-result-name fixture across different primitive types: an initial `feFlood` writes a red surface and region under a name, then `feComposite` reuses that name with a disjoint white source region. A downstream `feTile` must consume the latest surface and the latest region together. The rendered result is expected to tile only the replacement white surface.
- Audited tile-related test sources in the repository tree. The direct helper tests now use the three-argument `tileFilterSurface(dst, src, sourceRegion)` API; the primitive implementation passes its resolved input subregion. Existing helper tests cover negative origins, phase, and transparent cells.
- Source inspection confirms named-result surface and region are replaced together in the same primitive-loop assignment (`results[name]` and `resultRegions[name]`). The new rendered regression guards against future divergence.
- No production-code change was required. The two new rendered tests are committed but were not executed in a Go runtime during this remote-only pass.

#### Next focused increment

1. Audit `feTile` input lookup and its primitive output-region defaults against Filter Effects §9.20, especially unknown names, built-in inputs, empty source regions, and partial explicit output attributes.
2. Add targeted tests for `feTile` with an explicitly empty output primitive region and with partial output attributes, ensuring the tile source subregion remains independent from the tile output region.
3. Review named-result lifetime and memory-budget release behavior when names are overwritten repeatedly; ensure old surfaces remain valid only as long as already-consumed primitive outputs require them.
4. Run focused filter tests, `go test ./...`, and `go vet ./...` when a checkout-capable Go environment is available; no CI infrastructure failure should be represented as a passing code test.


### feTile output-region semantics and intermediate-surface lifetime audit (2026-12-15)

- Added `filter_tile_output_region_render_test.go` with two end-to-end cases:
  - An explicitly zero-width `feTile` output region must remain fully transparent even when its named tile input is non-empty.
  - A partial explicit output region (`x` only) clips the rendered tile while preserving the source tile's non-zero-origin phase and transparent gaps.
- Reviewed input resolution: `feTile`'s explicitly named input resolves through the same lookup used by other primitives; built-in inputs use the filter region for tile phase, and a known empty named result keeps its empty source region. An unresolved name fails in the shared lookup rather than silently falling back.
- Reviewed primitive-region defaults: `feTile` currently deliberately uses the filter region as its default output region, while its tile source region is resolved separately from the selected input. Explicit output attributes are then applied and the result is clipped. The new partial-output test locks down this separation.
- Reviewed intermediate surface ownership: each allocated primitive output is appended to the per-filter `releases` stack and released in reverse order when filter evaluation exits. Replacing a `result` map entry does not prematurely release the old surface, so previously consumed inputs remain valid; the tradeoff is that intermediate surfaces remain budget-accounted until filter completion. The existing 32-primitive cap bounds this retention. No unsafe early-release optimization was introduced.
- No production-code change was necessary in this increment. The new Go tests were committed remotely but not executed locally.

#### Next focused increment

1. Compare `feTile` default output-region behavior and built-in input region handling with the normative Filter Effects specification; document any intentional implementation limits.
2. Audit all supported filter primitives' default input-region calculations, especially multi-input primitives with omitted `in`/explicit `in2`, and verify empty named inputs remain empty where required.
3. Add tests for `feTile` built-in inputs and unknown named inputs, including error behavior and no accidental fallback.
4. When a Go checkout/runtime is available, run focused tile/filter tests, `go test ./...`, and `go vet ./...`; do not treat remote CI failures as successful test execution.


### feTile built-in and unresolved input coverage (2026-12-15)

- Added `filter_tile_builtin_and_unknown_input_render_test.go` with rendered coverage for the two built-in inputs currently supported by the filter input resolver:
  - `SourceGraphic` must preserve the source object's red pixels and transparency outside its geometry.
  - `SourceAlpha` must produce an opaque black alpha silhouette, transparent outside the source geometry.
- Added an unknown named-input case and asserted the renderer returns the explicit unresolved-input error instead of silently using the current primitive result.
- Audited the early filter-input validation: it tracks `SourceGraphic`, `SourceAlpha`, and prior named results, and validates both `in` and `in2` plus `feMergeNode in`. The runtime `feTile` special-case for Background/FillPaint/StrokePaint does not make those names usable today: the shared lookup does not resolve them and early validation rejects them. They remain unsupported rather than being accidentally treated as supported built-ins.
- No production change was made; the tests document the current supported-input boundary and the no-fallback behavior. Tests have not been executed in a local Go runtime.

#### Next focused increment

1. Review whether the SVG filter built-in inputs beyond `SourceGraphic` and `SourceAlpha` should be implemented or explicitly documented as unsupported; avoid leaving misleading dead branches in `feTile`.
2. Audit multi-input default subregion behavior for `feBlend`, `feComposite`, and `feDisplacementMap`, including omitted `in` with explicit `in2`, and ensure input-region unions are clipped consistently.
3. Add focused rendered tests for those multi-input region defaults and empty named inputs.
4. Run focused filter tests, `go test ./...`, and `go vet ./...` when a local Go environment is available.


### Multi-input primitive subregion unions (2026-12-15)

- Added `filter_primitive_multi_input_region_test.go` to directly verify region resolution for `feBlend`, `feComposite`, and `feDisplacementMap`:
  - Explicit two-input primitives union both named input regions.
  - When `in` is omitted but `in2` is present, the implicit current result participates in the union.
  - A known empty named input remains empty and does not widen the union.
  - Irrelevant `in2` attributes on single-input primitives do not widen their region.
  - An unresolved name does not invent a named region in this helper; the full filter validation path rejects unresolved names before rendering.
- Added `filter_blend_default_input_region_render_test.go` as an end-to-end case: `feBlend` omits `in`, references a disjoint named result via `in2`, and must preserve both the current blue input and the named red input in the computed output union.
- Source audit confirms `filterPrimitiveInputRegion` already models the omitted-`in` current input for the three two-input primitive types and clips the union to the filter region. This increment adds regression coverage rather than changing production behavior.
- Go tests have not been executed in a local runtime in this remote-only pass.

#### Next focused increment

1. Add rendered subregion-union cases for `feComposite` and `feDisplacementMap`, including omitted `in` with explicit `in2`.
2. Check whether the output region defaults and pixel operations agree for disjoint inputs, especially operators whose alpha math can legitimately produce transparent output despite a non-empty region.
3. Add empty named-result cases as `in2` for all three two-input primitives.
4. Audit multi-input region semantics against Filter Effects specification and document unsupported inputs consistently; run focused tests and the full Go suite when a local runtime is available.


### Multi-input primitive rendered-region follow-up (2026-12-15)

- Added `filter_composite_input_region_render_test.go`: an arithmetic `feComposite` with omitted `in` and a disjoint named `in2` verifies both input regions survive in the output. The chosen arithmetic coefficients add the two premultiplied inputs, making both disjoint color regions observable.
- Added `filter_displacement_map_input_region_render_test.go`: a `feDisplacementMap` with omitted `in`, a disjoint named map input, and zero scale verifies the source image remains intact and no pixels leak outside its source region. The map contributes to the primitive's calculated input-region union, but with zero displacement it must not create color where the source is transparent.
- Added `filter_primitive_empty_in2_region_test.go`: all three two-input primitives (`feBlend`, `feComposite`, `feDisplacementMap`) preserve the current input region when `in2` names a known empty result.
- Production audit: the renderer resolves the default first input to the current surface, resolves `in2` independently, and computes the default primitive region from the union of both input regions. The pixel operations are consistent with their respective input semantics; notably displacement-map pixels are sampled as a map and do not themselves become output color.
- No production change was necessary in this increment. Tests remain unexecuted because no local Go runtime is available in this remote-only environment.

#### Next focused increment

1. Inspect SVG Filter Effects normative language for primitive subregion defaults and the interaction between the computed input union and explicit `x`/`y`/`width`/`height`.
2. Add tests proving explicit primitive subregions clip multi-input unions, including partially intersecting and zero-area output regions.
3. Audit whether an empty `in2` result is consistently handled by all three pixel operations, not just by the region resolver.
4. Continue the built-in input audit: decide whether unsupported `BackgroundImage`, `BackgroundAlpha`, `FillPaint`, and `StrokePaint` should receive implementations or clearer deterministic errors; remove unreachable special-case code if it remains misleading.


### Partial explicit regions for multi-input primitives (2026-12-15)

- Added `filter_multi_input_partial_region_render_test.go` with end-to-end pixel regressions for `feBlend` and arithmetic `feComposite`.
- Both fixtures omit `in`, reference a disjoint named `in2`, and explicitly override only primitive `x`. The expected output proves that the explicit x clips the previously computed input-region union while omitted y/width/height continue to derive from that union.
- The assertions check the surviving current-input pixels and require transparency everywhere outside the resulting primitive subregion. This covers the interaction between two-input default-region union and per-component explicit overrides at the rendered-pixel level.
- The test was committed directly to `main`; it has not yet been executed. No production behavior change is claimed.

#### Next focused increment

1. Add end-to-end empty named `in2` cases for `feBlend`, `feComposite`, and `feDisplacementMap`; verify the current input remains intact and the empty map/input does not widen output or introduce pixels.
2. Add explicit zero-area partial-region coverage for a multi-input primitive, ensuring a zero width or height remains empty after input-union defaults are resolved.
3. Reconcile the input-region helper and actual pixel operators for empty and disjoint inputs, including transparent-but-non-empty map surfaces; change production code only if a concrete mismatch is demonstrated.
4. Run focused filter tests, `go test ./...`, and `go vet ./...` from a complete checkout when available. The current environment has a Go toolchain but no repository checkout, so these checks remain unrun; GitHub Actions runner allocation remains temporarily waived.


### Empty second inputs and zero-area multi-input output (2026-12-15)

- Added `filter_multi_input_empty_second_render_test.go` with end-to-end coverage for an explicitly named, fully transparent `in2` result consumed by `feBlend`, `feComposite`, and `feDisplacementMap`.
- Each case verifies that the current blue input remains visible, while no pixels appear outside its declared region. The displacement case uses zero scale so the test isolates empty-map handling from displacement geometry.
- Added a partial-region `feBlend` case with explicit `x` and zero `width`; it must produce a fully transparent result even though both input regions are non-empty and disjoint.
- These are committed regression fixtures, not executed test results. No production change is claimed in this increment.

#### Next focused increment

1. Review the new rendered fixtures against the actual empty-surface behavior in `lookup`, `blendFilterSurfaces`, `compositeFilterSurfaces`, and `displacementMapRGBA`; fix only demonstrated discrepancies.
2. Check that partial explicit region resolution remains bounded for extreme finite coordinates and non-invertible transforms when some components are omitted.
3. Reconcile the multi-input Filter Effects §9.4 region rules with the source and acceptance notes, then identify the next independent Filter correctness gap.
4. Execute focused tests, `go test ./...`, and `go vet ./...` from a full checkout when available. They remain unrun here because only the Go toolchain is present, not the repository working tree.


## Next Filter verification stage — transformed partial subregions (2026-12-15)

The multi-input input-region increment is now covered at helper and rendered-pixel levels for disjoint inputs, empty named `in2`, explicit partial overrides, and zero-area output. Source review found no concrete mismatch in the current input lookup or pixel operators, so the next stage is to strengthen transformed-coordinate evidence rather than make speculative production changes.

Acceptance plan:

1. Add end-to-end pixel fixtures for partially explicit primitive subregions on rotated and skewed targets. The tests must prove that omitted components are inverse-mapped from the device-space input union, while explicit components remain in primitive coordinate space.
2. Add an objectBoundingBox fixture with a non-zero target origin and non-uniform target transform, checking that normalized defaults and explicit percentages compose in the correct order.
3. Add adversarial finite-coordinate cases for partial defaults: inverse-mapped bounds, derived width/height, and forward-transformed corners must remain finite and bounded before integer conversion. Preserve deterministic empty output or explicit errors for invalid transforms.
4. Keep the source-region metadata independent from alpha bounds, and retain named-result replacement/lifetime accounting under the existing primitive and temporary-surface limits.
5. Run focused transformed Filter tests, `go test ./...`, and `go vet ./...` from a complete checkout; compare representative fixtures with an independent SVG renderer and record its name/version and tolerance.

No production Text Layout work is authorized by this stage. Pattern Phase 1 remains formally unaccepted pending its separate runtime and independent-renderer gates. GitHub Actions runner-allocation failures remain temporarily non-blocking and must not be described as successful validation.


### Rotated and skewed partial primitive regions: rendered-pixel coverage (2026-12-15)

- Added `filter_primitive_partial_transform_render_test.go` with end-to-end fixtures for a 90-degree rotated target and a `skewX(45)` target.
- Each fixture generates a named `feFlood` input region, then applies an `feOffset` primitive with only x explicitly overridden. Exact pixel assertions verify the transformed partial output region and require transparency outside it.
- These tests complement the earlier direct rectangle-resolution tests: they exercise transform composition, inverse-mapped omitted defaults, forward mapping, surface clipping, and final filter compositing together.
- The test is committed to `main`, but has not been executed locally. Its expected pixels are source-derived and must not be reported as runtime-confirmed.

#### Next focused increment

1. Add an end-to-end `objectBoundingBox` partial-region case using a target with non-zero geometry origin and non-uniform scale; distinguish normalized omitted defaults from explicit percentage overrides.
2. Add finite-but-overflowing transform/coordinate cases to confirm partial defaults fail closed before integer conversion, while a subsequent valid render remains unaffected.
3. Review whether the conservative axis-aligned inverse bounds under skew intentionally enlarge the primitive region as required by the current bounding-rectangle model; record any renderer parity differences rather than weakening pixel assertions without evidence.
4. Run the transformed Filter tests, full Go tests, and vet from a complete checkout; independent renderer comparison remains outstanding.


### ObjectBoundingBox partial primitive region rendering (2026-12-15)

- Added `filter_primitive_object_bbox_partial_render_test.go` with an end-to-end pixel fixture using a target with non-zero geometry origin and non-uniform scale.
- The filter uses `primitiveUnits="objectBoundingBox"`; a named full-box `feFlood` result feeds an `feOffset` whose x is explicitly overridden by 50%, while y/width/height derive from the inverse-mapped input subregion.
- The expected output checks the normalized-to-target transform composition and confirms that the explicit percentage clips the left half of the source region without changing its vertical extent.
- This regression is authored and committed; runtime and independent-renderer validation remain pending.

#### Next focused increment

1. Add finite-but-overflowing transform and derived-bound cases for partial primitive defaults, verifying deterministic rejection before float-to-integer conversion.
2. Add a valid follow-up render after each malformed filter case to prove errors do not contaminate later render operations or temporary-surface accounting.
3. Revisit conservative inverse bounds for skewed rectangles and document the exact rasterization tolerance expected from independent renderers.
4. Run focused Filter tests, `go test ./...`, and `go vet ./...` from a full checkout when available; retain the CI runner waiver without changing workflow files.


### Extreme partial-region transform rejection (2026-12-15)

- Added `filter_primitive_partial_region_safety_test.go`.
- Direct region-resolution tests exercise a finite but extreme scale whose affine inverse is not representable, and a finite target/viewport composition that overflows. Both must return errors before any device rectangle conversion.
- Added a render-level recovery check: an SVG containing an extreme transform must fail, and a separate valid render immediately afterward must still produce the expected opaque red pixel.
- This increment adds defensive regression coverage only; no production code was changed. The tests are committed but remain unexecuted in this remote-only pass. In particular, scientific-notation transform parsing and exact failure paths still require local runtime confirmation.

#### Next focused increment

1. Verify the new safety tests compile and execute; adjust only failures that reveal incorrect assumptions, not by weakening overflow guarantees.
2. Add overflow cases for inverse-mapped corner coordinates and transformed primitive bounds, including finite inputs whose intermediate arithmetic becomes non-finite.
3. Confirm temporary surface budget and filter recursion state are released after errors during primitive processing.
4. Compare rotated/skewed/objectBoundingBox partial-region fixtures against an independent SVG renderer and record renderer version plus raster tolerance.
5. After these gates, return to the Filter Effects built-in input gap and decide whether to implement BackgroundImage/BackgroundAlpha/FillPaint/StrokePaint or document deterministic unsupported behavior.


### Filter allocation-failure cleanup and same-reference retry (2026-12-15)

- Added `filter_failure_retry_cleanup_test.go`.
- The test deliberately leaves room for exactly one 2×2 temporary surface, then runs a two-`feFlood` filter so the second allocation fails with `ErrTemporaryPixelLimit`.
- It asserts that the first primitive's surface reservation is returned and the filter reference is removed from `budget.filterStack` on the error path.
- It then retries the same filter reference with one primitive and the same budget. The retry must succeed, restore the original budget baseline, clear the reference stack again, and produce the expected red pixel.
- This test exercises both cleanup defers across a real mid-chain allocation failure. It is committed directly to `main`; runtime execution is still pending.

#### Next focused increment

1. Add a nested-filter failure/retry case to verify the reference-depth stack is unwound correctly across more than one active filter.
2. Add repeated invocation coverage with the same budget and multiple distinct filter IDs to detect stale recursion entries or pixel reservations.
3. Inspect all primitive-local temporary allocations for symmetric release on both allocation and post-allocation error paths; production changes require a demonstrated leak.
4. Execute focused Filter cleanup tests and the full Go test/vet suite from a complete checkout. Keep CI runner allocation failures waived as requested, without altering workflow configuration.
5. Once cleanup and transformed-region tests run successfully, resume the built-in filter input support audit and compare the completed Filter subset against an independent SVG renderer.


### Nested Filter failure cleanup and retry (2026-12-15)

- Added `filter_nested_failure_retry_cleanup_test.go`.
- The outer filter renders an internal `feImage` fragment whose target invokes a second Filter. The temporary-pixel budget permits the outer image surface and the first inner primitive, but forces the next inner primitive allocation to fail.
- The test asserts the nested error propagates as `ErrTemporaryPixelLimit`, every active Filter reference is removed from `budget.filterStack`, the `feImage` reference is removed from `useStack`, and both outer and inner temporary surface reservations return to the original budget baseline.
- It then reduces the inner filter to one primitive and retries the same outer filter reference with the same budget. Successful output and an empty recursion stack are required.
- This extends the previous single-filter retry test to a genuinely nested render path. The test is committed to `main`, but cannot be marked passing until executed from a complete checkout.

#### Next focused increment

1. The nested failure/retry regression now also asserts that the shared `feImage` `useStack` is empty after both failure and retry. The implementation's explicit delete/release path is covered by this fixture, but remains runtime-unverified.
2. Add a repeated-call case with distinct outer filter IDs sharing one budget, ensuring no stale recursion entries survive between calls.
3. Obtain a complete checkout and execute the new single- and nested-filter retry tests, then all existing Filter cleanup and transformed-region tests. This environment has Go installed but cannot resolve GitHub for a clone, so runtime validation remains blocked by checkout availability rather than by CI.
4. Only after runtime validation, continue the built-in filter input audit and independent-renderer comparisons. Keep the requested GitHub Actions runner waiver and do not modify CI configuration.


### Distinct Filter references sharing one temporary-surface budget (2026-12-15)

- Added `filter_distinct_reference_budget_reuse_test.go`.
- The regression executes two different one-primitive Filter references sequentially with the same `temporarySurfaceBudget`, `useStack`, and `clipStack`.
- It checks each filter's rendered pixel independently, confirms temporary pixel usage returns to zero after each invocation, and verifies all reference stacks remain empty.
- This complements the failure/retry fixtures: successful calls using distinct IDs must not inherit stale recursion state or surface reservations from earlier calls.
- Runtime execution is still pending; this is committed coverage, not a passing test report.

#### Next focused increment

1. Execute all three Filter cleanup regressions (single failure/retry, nested failure/retry, and distinct-reference budget reuse) from a complete checkout before making any production change.
2. Run the full Filter test subset and inspect any failing assertions against the actual renderer semantics; correct fixtures rather than weakening meaningful resource guarantees.
3. Audit primitive branches that allocate more than one temporary surface, especially `feDisplacementMap`, `feComponentTransfer`, `feImage`, and `feDropShadow`, for release on every error path.
4. After resource lifecycle tests are runtime-verified, return to SVG Filter built-in inputs and implement the next supportable subset with pixel-level tests.
5. Continue to leave GitHub Actions runner allocation failures alone as requested; do not alter CI workflows.


### Partial allocation cleanup in linearRGB feBlend (2026-12-15)

- Audited the multi-surface allocation branches in `filter.go`, including `feComponentTransfer`, `feImage`, `feDisplacementMap`, `feDropShadow`, `feConvolveMatrix`, `feBlend`, and `feComposite`.
- The inspected branches explicitly release already-acquired surfaces when a later allocation fails; no production-code leak was established by this static review.
- Added `filter_blend_partial_allocation_cleanup_test.go` to exercise a concrete partial-allocation path: SourceGraphic and the first linearRGB conversion surface fit, while the second conversion surface fails with `ErrTemporaryPixelLimit`.
- The test checks that the first conversion surface and SourceGraphic reservation are both returned, the Filter recursion entry is removed, and a subsequent sRGB invocation succeeds using the same budget and produces the expected red pixel.
- This regression is committed but remains runtime-unverified. Do not treat the static audit as proof that every primitive path is correct.

#### Next focused increment

1. Runtime-verify the partial-allocation regression alongside the single-filter, nested-filter, and distinct-reference budget tests.
2. Add equivalent staged-allocation coverage for another multi-surface primitive (prefer `feDropShadow` or `feDisplacementMap`) where allocation ordering can be forced deterministically.
3. Continue reviewing temporary surface ownership, especially branches that replace an output surface with an intermediate surface, and ensure every early return releases exactly the surfaces already acquired.
4. Once cleanup tests execute successfully, resume built-in Filter input support and independent-renderer pixel comparisons. CI runner allocation failures remain waived; do not change CI configuration.


### Multi-stage feDropShadow allocation failure (2026-12-15)

- Added `filter_dropshadow_partial_allocation_cleanup_test.go`.
- The test reserves enough budget for SourceGraphic, the initial shadow output, and the alpha surface, then forces the additional blur temporary surface allocation to fail.
- It verifies that all three acquired reservations are returned and the Filter recursion stack is cleared.
- It retries with zero blur radius using the same budget, checks successful rendering, verifies the budget returns to its baseline, and checks the expected opaque-red output.
- Together with the linearRGB `feBlend` regression, this covers two distinct multi-surface failure sequences. Both tests are committed but remain runtime-unverified.

#### Next focused increment

1. Obtain a complete checkout and run the four cleanup regressions plus the full Filter test subset; do not infer success from static inspection.
2. If runtime tests confirm the fixtures, audit the remaining allocation-heavy paths and add targeted cases only where a distinct failure stage is not already covered.
3. Resume the Filter built-in input support work after resource cleanup is runtime-verified; compare output pixels with an independent SVG renderer.
4. Continue to ignore GitHub Actions runner allocation failures without changing CI workflows.


### feDisplacementMap output-allocation failure after two linearRGB inputs (2026-12-15)

- Added `filter_displacement_partial_allocation_cleanup_test.go`.
- The test constrains the remaining budget to exactly two 2×2 temporary surfaces. In `linearRGB`, `feDisplacementMap` can allocate both converted inputs, but its output allocation must fail.
- It verifies both converted inputs are released, the Filter recursion stack is cleared, and the same budget can be reused by a subsequent sRGB invocation.
- The retry also checks the expected opaque-red pixel. This test is committed but has not been executed in a complete checkout.

#### Next focused increment

1. Runtime-verify all cleanup regressions, including the staged `feBlend`, `feDropShadow`, and `feDisplacementMap` allocation failures.
2. Review `feComposite` and other branches for equivalent staged-allocation failure coverage; avoid duplicating cases that test the same ownership transition.
3. Revisit any test fixture whose budget assumptions or pixel expectations fail under actual execution, and fix the fixture or production defect based on observed behavior.
4. After runtime verification, resume built-in Filter input support and independent renderer comparisons. GitHub Actions runner allocation failures remain intentionally out of scope.


### feDisplacementMap and feComposite staged-allocation coverage refinement (2026-12-15)

- Corrected the displacement-map budget fixture so it reserves exactly 12 pixels of remaining capacity for a 2×2 SourceGraphic plus both linearRGB input-conversion surfaces. The next 2×2 output allocation is therefore the operation forced to fail; the earlier budget of 8 pixels would have failed while allocating the second converted input and did not match the test's stated scenario.
- Added `filter_composite_partial_allocation_cleanup_test.go` for the analogous `feComposite` path: SourceGraphic and both linearRGB conversion surfaces fit, then output allocation fails.
- Both regressions assert the temporary-pixel budget returns to its pre-call baseline, the Filter recursion stack is cleared, and a subsequent sRGB render succeeds with the expected opaque-red pixel.
- These tests are committed but remain runtime-unverified pending a complete checkout and Go test execution.

#### Next focused increment

1. Obtain a complete source checkout through an available GitHub repository workflow and run the focused cleanup tests before treating the assertions as verified.
2. Review whether additional primitives have genuinely distinct multi-stage ownership transitions; do not add tests solely to increase the count.
3. After runtime verification, resume Filter built-in input support and independent renderer pixel comparisons. Continue to leave CI runner allocation failures untouched.


### SourceGraphic allocation decision regression coverage (2026-12-15)

- Added `filter_source_graphic_budget_decision_test.go` to lock down when the renderer needs to allocate the original SourceGraphic surface.
- The cases cover source-independent chains beginning with `feFlood` or `feImage`, the default SourceGraphic input of an initial `feTile`, explicit SourceGraphic/SourceAlpha references later in a chain, SourceAlpha referenced by `feMergeNode`, and an empty descriptive-only filter.
- This is a focused allocation-planning regression, not a claim that the remaining SVG filter built-in inputs (BackgroundImage, BackgroundAlpha, FillPaint, StrokePaint) are implemented.
- The test is committed but has not been run locally. GitHub Actions runner failures remain out of scope.

#### Immediate next work

1. Acquire a complete checkout or another genuine Go execution environment and run the new allocation-decision test plus all Filter cleanup regressions.
2. Do not add more allocation-only tests until those tests have runtime results.
3. Once runtime verification is available, continue implementing Filter built-in inputs with explicit coverage for paint servers and source/background semantics; do not silently substitute approximations.


### Partial primitive-region overflow boundary coverage (2026-12-15)

- Extended `filter_primitive_partial_region_safety_test.go` with two adversarial partial-default cases.
- The first uses a finite affine matrix whose inverse is finite, but whose mapping of an input-region corner overflows; the resolver must reject the non-finite inverse-mapped corner before deriving omitted components.
- The second supplies individually finite explicit x/width values whose sum overflows, while y/height remain omitted; transformed primitive bounds must be rejected before any float-to-integer conversion.
- These are regression tests only. They do not claim a production fix or runtime pass.
- Next: run the complete transformed-region and Filter cleanup test set from a full checkout, then run `go test ./...` and `go vet ./...`; compare representative rotated, skewed, and objectBoundingBox fixtures with an independent renderer.


### Filter built-in input implementation design (2026-12-15)

The remaining built-in inputs are not interchangeable aliases for the current primitive result. Implement them in separate increments so each input has explicit rendering semantics and temporary-surface ownership.

#### Increment A — FillPaint and StrokePaint

- Add lazy, per-filter materialization of `FillPaint` and `StrokePaint` in the input resolver. Render the target's existing paint server against the target geometry, with the filter itself and element/group opacity excluded from the source paint pass.
- For `FillPaint`, suppress only the target stroke; for `StrokePaint`, suppress only the target fill. Preserve inherited styles, currentColor, gradients, patterns, stroke width/caps/joins, transforms, and clip/mask behavior.
- Allocate each requested input through `temporarySurfaceBudget`, cache it for the lifetime of the filter invocation, and register its release exactly once in the existing deferred release stack. Do not allocate either input unless a primitive references it.
- Extend input validation to recognize these two names only after the resolver is implemented. Keep `filterNeedsSourceGraphic` independent: a paint-only chain must not allocate SourceGraphic unless a later primitive explicitly requests it.
- Add pixel-level tests for solid fill/stroke, inherited paint, gradient and Pattern paint servers, transformed geometry, `feBlend`/`feComposite`/ `feTile` consumption, repeated references, and budget failure/retry cleanup.

#### Increment B — BackgroundImage and BackgroundAlpha

- Do not implement these by copying SourceGraphic. They represent the accumulated backdrop behind the filtered target and require an explicit background-capture model in the renderer.
- First define the renderer's background accumulation boundary and the semantics of `enable-background` / isolated groups. Capture the backdrop before painting the filtered element, with nested group/filter behavior and recursion bounded.
- Store background snapshots under the same temporary pixel budget, make capture lazy where possible, and define ownership/release behavior for nested filters and early errors.
- Derive BackgroundAlpha from the captured BackgroundImage alpha channel, not from the current element's alpha.
- Add overlapping-sibling, transparent-backdrop, nested-group, nested-filter, `feMerge`, and allocation-failure tests before enabling either input in validation.

#### Verification gates

1. Obtain a complete source checkout or a genuine Go execution environment; run the existing coordinate-safety, allocation-decision, and Filter cleanup tests before further runtime-sensitive refactoring.
2. For each increment, run focused pixel tests and `go test ./...`; run `go vet ./...` after the full Filter pass.
3. Compare supported paint/background fixtures against an independent SVG renderer. Unsupported backdrop semantics must remain explicitly rejected rather than silently approximated.
4. Leave GitHub Actions runner allocation failures and workflow configuration untouched as requested.


### FillPaint and StrokePaint filter inputs — initial implementation (2026-12-15)

- Implemented lazy `FillPaint` and `StrokePaint` materialization in the Filter input resolver. Each requested input renders the target node into a budgeted temporary surface with the active Filter and target opacity removed.
- `FillPaint` suppresses only stroke; `StrokePaint` suppresses only fill. The remaining target paint, geometry, transforms, and existing renderer paint-server path are retained.
- Paint surfaces are cached for the current Filter invocation and released through the same deferred cleanup stack as other Filter inputs. They are not allocated unless referenced.
- Filter input validation now recognizes these two built-ins. `filterNeedsSourceGraphic` also recognizes a first-primitive paint-only chain, avoiding an unnecessary SourceGraphic allocation unless a later primitive explicitly requests it.
- Added pixel-level solid fill/stroke separation tests and allocation-decision tests. These tests are committed but have not been executed locally; do not treat them as runtime-verified.

#### Next focused work

1. Run the new paint-input tests and existing Filter cleanup/coordinate-safety suite from a complete Go checkout.
2. Add pixel regressions for inherited `currentColor`, gradients, Pattern paint, transforms, clipping/masking, `feBlend`, `feComposite`, and `feTile` consumption.
3. Add budget-exhaustion and retry tests proving paint-input reservations and Filter recursion state are released after failures.
4. Only after the paint-input matrix is covered, proceed to BackgroundImage/BackgroundAlpha design. Keep them unsupported until a real backdrop accumulation model exists.


#### Paint-input coverage expansion (2026-12-15)

- Added regression fixtures for inherited `currentColor` on both FillPaint and StrokePaint, plus a red-to-blue linearGradient sampled through FillPaint.
- The tests exercise the existing inherited-style and paint-server resolution paths through the lazy input surface renderer. They are committed but remain unexecuted in this environment.
- Remaining focused coverage: Pattern-backed FillPaint/StrokePaint, transformed geometry, clip-path/mask interaction, feBlend/feComposite/feTile consumers, and temporary-surface budget exhaustion/retry cleanup.
- Do not enable BackgroundImage/BackgroundAlpha yet. Their semantics still require renderer-level backdrop capture rather than reuse of SourceGraphic.

- Added a Pattern-backed FillPaint pixel regression using a repeating userSpaceOnUse tile; this extends paint-server coverage beyond linear gradients. The fixture is committed but not runtime-executed here.

- Added transformed-target FillPaint coverage and an `feBlend` regression consuming FillPaint as `in2`, verifying that the independent fill input composes with the original SourceGraphic (including its stroke). These fixtures are committed but have not been executed in this environment.

- Added a Filter paint-input budget-failure/retry regression: it exhausts the remaining pixel budget after the lazy paint surface is allocated, checks deferred release and recursion-stack cleanup, then retries successfully with sufficient capacity. Committed, not runtime-executed here.


#### StrokePaint paint-server and primitive-consumer coverage (2026-12-15)

- Added StrokePaint pixel fixtures for a userSpaceOnUse linearGradient and a repeating userSpaceOnUse Pattern, including transparent pattern gaps and repeated tile samples.
- Added `feComposite` coverage using FillPaint as `in2` with the `in` operator; the expected output retains fill pixels while removing stroke-only pixels.
- Added `feTile` coverage consuming StrokePaint, checking a painted stroke sample and a transparent sample outside the stroke.
- These are regression fixtures only. They are committed but have not been executed in this environment; pixel expectations must be confirmed by running the focused tests from a complete Go checkout.
- Remaining before BackgroundImage/BackgroundAlpha: cover FillPaint through feTile and StrokePaint through feComposite; add ClipPath/Mask interaction and repeated-reference/cache behavior; inspect and correct any fixture failures before claiming the paint-input acceptance gate is complete.

- Completed the remaining input/consumer cross-checks in fixtures: StrokePaint is consumed as `feComposite in2`, FillPaint is consumed by `feTile`, and target clip-path plus alpha mask constraints are exercised while materializing FillPaint. These tests are committed but remain unexecuted; verify pixel expectations before marking this acceptance item complete.


#### Paint-input cache reuse acceptance (2026-12-15)

- Added direct Filter-level regression cases where `feBlend` references the same FillPaint or StrokePaint surface as both `in` and `in2`.
- The fixtures constrain the temporary pixel budget to exactly one paint-input surface plus one primitive output. This makes a duplicate paint materialization fail with a budget error, while a cached reuse path can complete.
- Each case also checks that deferred cleanup restores the temporary pixel reservation to its starting baseline and that the resulting pixel retains the expected paint color.
- These tests are committed but not executed in this environment. Run the focused test and the full Go suite from a complete checkout before treating cache reuse as runtime-verified.


### BackgroundImage / BackgroundAlpha renderer design (2026-12-15)

- Added `docs/FILTER_BACKGROUND_INPUT_DESIGN.md` before implementation. It records why the current destination surface is not a reliable backdrop abstraction: ClipPath, Mask, group opacity, nested SVG viewport clipping, and nested Filter paths introduce isolated offscreen layers.
- The design requires a separate background accumulation context and a single compositing boundary that keeps foreground layers distinct from the accumulated backdrop. Copying the current destination opportunistically or aliasing SourceGraphic is explicitly rejected.
- The implementation is split into semantics/context plumbing, accumulation-boundary refactoring, lazy Filter input materialization, and acceptance/enablement. BackgroundImage and BackgroundAlpha remain unsupported until the complete acceptance matrix is met.
- Next implementation work: inspect SVG enable-background semantics, introduce the background context through renderer traversal, and add sibling-order tests before connecting Filter input resolution.


### Background-input Phase A: SVG 1.1 semantics and scope model (2026-12-15)

- Confirmed the compatibility target: implement the legacy SVG 1.1 Filter Effects background-input model explicitly. Filter Effects Level 1 deprecates `enable-background` and does not require it; do not conflate the legacy background buffer with CSS compositing isolation.
- Added parsing for `enable-background` values `accumulate`, `new`, `new x y width height`, and the explicit `inherit` keyword. Region parsing disables access for partial tuples, rejects non-finite coordinates and negative dimensions, and disables access for zero width/height.
- Added a renderer-owned background scope frame and initialized the root render budget with the default `accumulate` context. The frame is currently structural only: no background pixels are captured and Filter inputs remain unsupported.
- Added parser regression fixtures for defaulting, region parsing, zero-sized regions, invalid tuples, and presentation-attribute/style lookup. Tests are committed but not executed in this environment.
- Next: resolve explicit `inherit` against the parent computed value, push/pop scope frames for container traversal, and establish the transparent buffer for `new` before implementing the shared foreground/backdrop compositing boundary.

### Background-input Phase B plan (2026-12-15)

- Added `docs/FILTER_BACKGROUND_INPUT_PHASE_B.md` before implementation.
- Phase B will resolve the SVG 1.1 computed value of `enable-background` (absent means initial `accumulate`; explicit `inherit` resolves the parent's computed value) and introduce renderer scope push/pop for `g` and `svg`.
- This phase is structural only: it must not allocate or capture backdrop pixels, change compositing boundaries, or enable `BackgroundImage` / `BackgroundAlpha`.
- Acceptance requires scope restoration on early errors and nested traversal, while preserving existing opacity, ClipPath, Mask, viewport, and Filter behavior.
- Phase C is reserved for the shared foreground/backdrop compositing boundary and lazy filter-input materialization. Background inputs remain unsupported until that work and its acceptance matrix are complete.

### Background-input Phase B implementation progress (2026-12-15)

- Added a pure computed-value resolver: an absent declaration evaluates to the initial `accumulate`, while explicit `inherit` copies the parent's computed value. Added focused fixtures for both parent modes, explicit `new`, and invalid declarations.
- Added structural background-scope push/pop support. Frames retain parent links and region metadata, propagate an active ancestor's availability through `accumulate`, and restore the exact prior pointer through a deferred cleanup closure. No backdrop pixels are allocated.
- Added scope tests for nested restoration, inherited availability, zero-area regions, and the invariant that Phase B does not allocate a background surface.
- Remaining: add renderer-level sibling-order observation and verify no behavior changes to opacity, ClipPath, Mask, nested SVG viewport, and Filter paths. Nested container/error cleanup and wrapper/clone single-entry handling are now implemented. Do not enable BackgroundImage/BackgroundAlpha.
- Runtime test status: not executed in this environment; no test-pass claim is made.

- Phase B traversal integration advanced: root SVG, `g`, and nested `svg` now resolve computed `enable-background` values and enter scoped frames at the content boundary. Deferred cleanup restores the parent frame even when descendant rendering fails. ClipPath/Mask/Filter target clones enter the scope once at content rendering, avoiding duplicate frames. Added focused traversal cleanup, nested `g` → `svg` error-unwind, and non-container tests. Runtime Go tests remain unexecuted in this environment.

- Additional Phase B tests now cover sibling scope isolation, `accumulate` ancestor-surface visibility, nested `new` surface isolation, and successful as well as failing nested `g` → `svg` renderer traversal. Remaining gate is runtime regression execution for opacity, ClipPath, Mask, nested viewport, and Filter paths, plus review of clone-based scope lifecycle. Background pixel capture remains deferred to Phase C.

- Added Background scope cleanup coverage through ClipPath, Mask, and Filter source clone paths. A code review found that filter primitive evaluation occurs after the temporary source-clone scope is restored; Phase C must carry the target's computed background context across the full filter evaluation and avoid duplicate scope entry.

- Added Background scope restoration regression coverage around isolated group opacity and nested SVG viewport clipping. Renderer-level sibling traversal identity remains a Phase B acceptance item; current sibling coverage checks stack topology only.

- Added a renderer-level sibling traversal regression for sequential child groups with distinct `enable-background: new` regions. It verifies both siblings paint normally and the original root scope is restored after traversal; pixel backdrop ordering remains deferred to Phase C.

- Added a renderer-level sibling traversal regression for sequential child groups with distinct enable-background: new regions. It verifies both siblings paint normally and the parent/root scope is restored after the actual child loop; pixel backdrop ordering remains Phase C work.
- Added docs/FILTER_BACKGROUND_INPUT_PHASE_C.md with the planned compositing-boundary architecture, backdrop ownership invariants, prior-sibling capture, isolated compositing integration, filter input exposure, budget accounting, and pixel-level acceptance matrix. Phase C implementation has not started; Phase B Go regression execution remains an outstanding validation gate.

- Phase C1: audited direct raster writes and isolated compositing paths; added a shared `compositeSurfaceOver` helper for completed foreground surfaces and routed group-opacity compositing through it. Added focused helper tests. Backdrop capture and Background filter inputs remain unimplemented.

- Phase C2 foundation: added lazy budgeted ownership of transparent surfaces for valid `new` scopes, release on scope unwind, ancestor sharing for `accumulate`, and a helper for compositing completed contributions into the nearest active owner. Ownership and cleanup tests added. Renderer traversal wiring and region-to-device clipping remain outstanding.

- Phase C2: connected root/container child traversal to a transactional offscreen capture boundary for regionless `enable-background: new` scopes. Completed child layers publish to visible output and the nearest backdrop owner only after success; failed children publish nothing. Nested capture-owner tracking prevents duplicate accumulation and preserves independent nested `new` scopes. Added pixel tests for sibling order, error atomicity, and nested publication. At this point region mapping and specialized final-compositor integration remained outstanding; subsequent entries document the transformed-region implementation and remaining independent-renderer acceptance.

## SVG 1.1 Background filter inputs — implementation slice (2026-12-15)

- Connected `BackgroundImage` and `BackgroundAlpha` to filter input validation and lookup. Active scopes provide their captured surfaces; missing scopes/captures return transparent black per SVG 1.1.
- `BackgroundImage` reuses the active backdrop surface. `BackgroundAlpha` materializes an alpha-only surface through the shared temporary pixel budget and releases it with the filter's other intermediate inputs.
- Added nearest-active-scope selection so intervening `accumulate` frames do not hide their owning `new` frame.
- Added integration regressions for `feBlend` with `BackgroundImage` and `feComposite` with `BackgroundAlpha`, including pixel-level blend/alpha expectations, transparent fallback outside a `new` scope, and alpha-surface budget release.
- These tests are committed but not executed in the current environment. Do not treat authored tests as passing evidence; run Go test/vet and reference-renderer comparisons when the compatible toolchain is available.
- At the time of this entry, transparent initialization, transformed region clipping, and painter-order behavior were still open. They are implemented in the follow-up entries below; independent-renderer parity remains outstanding.

### Background scope snapshot initialization follow-up (2026-12-15)

- Newly entered `enable-background:new` scopes now start with transparent buffers, matching SVG 1.1. Pixels painted before the outermost `new` scope are not imported into its background image.
- Nested `new` scopes initialize from the nearest active ancestor buffer and overlay earlier content in their own transactional destination, while publication still occurs through the outer child transaction exactly once.
- Opacity-created offscreen group layers remain separate from the background buffer. A `new` container's own group opacity is applied to its completed visible result, not to the children accumulated into its background buffer.
- Added regressions for excluding pre-scope canvas pixels, nested `new` scope composition, and opacity boundaries. Tests remain authored but unexecuted; reference-renderer parity and deeper opacity nesting remain acceptance work.

### Explicit SVG 1.1 background region mapping (2026-12-15)

- Implemented mapping of `enable-background: new x y width height` from the active user coordinate system through the composed element transform into device space. Nested SVG viewBox/viewport mapping is included because the scope is configured after the renderer composes that mapping.
- Added finite/overflow checks for the region's maximum user-space coordinates and all transformed corners. Device-space bounds are clipped against the destination before floor/ceil conversion.
- Backdrop seeding and child accumulation now apply the transformed region. The backing surface remains destination-sized and shared-budget-accounted, while pixels outside the region remain transparent. A pixel-center inverse-transform test preserves the actual rotated/sheared quadrilateral rather than treating its axis-aligned bounding box as the region.
- Added unit regressions for rotated and sheared regions, destination clipping, singular transforms, transformed bounds, and derived overflow; added SVG integration fixtures for BackgroundImage and BackgroundAlpha outside/inside an explicit region, a scaled/translated group, and nested SVG viewBox mapping.
- Corrected non-isolated `accumulate` container traversal so its children publish independently in painter order; added a nested-group regression where a later sibling's BackgroundImage blend must observe an earlier sibling.
- Tests are committed but have not been executed. Nested viewport behavior beyond the current viewBox fixture, exact edge coverage comparison with an independent renderer, broader nested `new`/`accumulate` behavior, and budget/error-path validation remain open.
### SVG 1.1 background buffer semantics correction (2026-12-15)

- A normative review of SVG 1.1 Filter Effects 15.5 / the background-image algorithm found that every `new` buffer must start transparent. The previously recorded behavior of seeding the outermost `new` scope from the already-painted destination was incorrect and has been removed.
- A nested `new` buffer composes the nearest ancestor's accumulated buffer with earlier content in its own transactional destination. Pixels painted before the outermost `new` scope remain outside the background image.
- Updated regression expectations so pre-scope canvas pixels are excluded, while earlier siblings inside the `new` scope remain visible. Region-limited `BackgroundImage` and `BackgroundAlpha` fixtures now paint their backdrop siblings inside the scope.
- Normative reference: [SVG 1.1 Second Edition, Filter Effects, accessing the background image](https://www.w3.org/TR/SVG11/REC-SVG11-20110816.pdf#page=423). The W3C algorithm initializes each ancestor buffer to transparent black and composites nested buffers in order.
- Tests remain committed but unexecuted. The normative correction must be checked with the full Go suite and an independent renderer before acceptance.
### SVG 1.1 unavailable background input fallback (2026-12-15)

- Normative SVG 1.1 specifies that BackgroundImage/BackgroundAlpha requests without an ancestor `enable-background:new` continue rendering with a transparent-black input; they must not abort the filter.
- Filter validation now recognizes both built-in inputs unconditionally, and lazy lookup shares one budget-accounted transparent surface for unavailable BackgroundImage/BackgroundAlpha requests.
- Added regressions proving BackgroundImage falls back to SourceGraphic over transparent black and BackgroundAlpha yields a transparent result outside any `new` scope. Tests are committed but unexecuted.
### Background opacity boundary regressions (2026-12-15)

- Added pixel-level alpha fixtures for the SVG 1.1 rule that a `new` container's own group opacity does not affect its child buffer, while opacity on a child group is applied before that child is published into the ancestor background buffer.
- These tests are authored only; confirm exact alpha values with the compatible Go toolchain and an independent SVG renderer.

### Background-input Phase C progress (2026-12-15)

- C1 shared compositing primitive and C2 transactional child capture are implemented, including transformed `enable-background:new` region clipping, nested viewport mapping, transparent scope initialization, painter-order publication, nested owner isolation, and budget/error rollback coverage.
- C2 formal acceptance remains pending local `go test ./...`, `go vet ./...`, and independent SVG renderer comparison. Authored tests are not runtime-pass evidence.
- C3 isolated-compositor acceptance has begun. Added pixel-level tests proving ClipPath, Mask, and nested SVG viewport contributions enter the backdrop only after their final clipping/masking operation; outside pixels must not leak into BackgroundImage.
- Next: cover group-opacity and Filter final-output boundaries, then `use`/Pattern composition and duplicate-publication/error cleanup. Keep the existing shared temporary-surface budget and direct-main workflow.

- Expanded C3 regression inventory to include final Filter output, `<use>` instance contributions, and Pattern-painted contributions, in addition to ClipPath, Mask, nested SVG viewport clipping, and group-opacity boundaries. Tests are authored but not executed locally.

- Added an alpha-sensitive nested-`new` regression to detect duplicate publication of a completed child scope into its ancestor backdrop. C3 now covers both contribution completeness and single-publication semantics.

- C3 error-path coverage expanded: failed primitive capture must not publish partial pixels and must release its temporary layer; failure inside nested opacity-isolated `enable-background:new` must restore the outer background scope/capture owner and release nested surfaces. Runtime execution remains pending.
- C3 nested-filter integration coverage: a filtered group reads `BackgroundImage` inside a multi-primitive filter and publishes its completed output for an ancestor backdrop consumer. Runtime execution remains pending.
- C3 now includes nested group-filter coverage for both `BackgroundImage` (multi-primitive blend) and `BackgroundAlpha` (ancestor alpha masks the filtered group source). These regressions are authored but not runtime-verified.
- C3 combined-compositor coverage added for Filter + Mask + ClipPath on one painted element; the ancestor backdrop consumer checks that only the mask/clip intersection is published. Test execution remains pending.
- C3 chained-filter coverage added: `feComposite` reads `BackgroundAlpha`, then `feBlend` reads `BackgroundImage` with the named intermediate result. Test execution remains pending.
- C3 nested-scope alpha coverage added: an inner `enable-background:new` filter reads the half-transparent ancestor backdrop through `BackgroundAlpha`; execution remains pending.
- C3 filter-reference cleanup regression added: repeated invalid-filter attempts must return primitive-validation errors, not stale cycle errors, and leave the reference stack empty. Execution remains pending.

- C3 resource-lifecycle regression added for background scope restoration: child backdrop release must clear its surface, restore the parent scope, return temporary-pixel usage to zero, and tolerate repeated restore calls. Runtime execution remains pending.


- C3 nested SVG/filter interaction: added `background_nested_svg_filter_test.go`. A nested SVG viewport owns a nested `enable-background:new` scope, an inner filter reads the captured `BackgroundAlpha`, and a subsequent ancestor filter consumes the completed nested viewport contribution. The fixture checks the resulting alpha and verifies no backdrop/visible contribution leaks outside the nested viewport. Authored and committed; local execution and independent-renderer comparison remain pending.
- Next C3 increment: add transformed nested-viewport cases (non-zero viewport origin with scale/rotation/shear), region-bearing nested background scopes, and repeated nested-filter snapshot/budget lifecycle checks. Then run focused background/filter/viewport tests, `go test ./...`, and `go vet ./...`; do not treat CI runner-allocation failures as code-validation results.


- C3 transformed Nested SVG backdrop integration: added `background_transformed_nested_svg_viewport_test.go`. A nested SVG with non-zero origin and translation has overflowing child paint; an ancestor `BackgroundImage` filter checks that only the transformed viewport contribution enters the backdrop. Test is authored/committed, execution and transform/pixel expectation confirmation remain pending.
- Next C3 increment: combine transformed nested viewports with explicit `enable-background:new x y width height` regions and `BackgroundAlpha`, then verify repeated nested-filter snapshot stability and temporary-surface budget restoration. Complete focused and full Go validation before C3 sign-off.


- C3 transformed explicit-region interaction: added `background_transformed_nested_svg_region_test.go`. A nested SVG has non-zero origin, translation, and `enable-background:new 0 0 1 2`; a filter checks that only the transformed region can read the preceding blue backdrop. Authored/committed; runtime and reference-renderer verification remain pending.
- Follow-up: add `BackgroundAlpha` assertions for transformed explicit regions and verify repeated nested-filter snapshot identity plus temporary-surface budget restoration. Then complete focused and full Go validation before C3 sign-off.


- C3 transformed-region BackgroundAlpha: added `background_transformed_nested_svg_alpha_test.go`, covering a translated nested SVG with an explicit one-unit `enable-background:new` region and a `BackgroundAlpha` composite. The test checks the half-alpha sibling contribution only inside the transformed region.
- C3 snapshot lifecycle: added `background_alpha_snapshot_lifecycle_test.go`, checking repeated alpha-input materialization against one backdrop, source immutability, and temporary-surface budget release/reacquisition. Both tests are authored/committed; runtime verification remains pending.
- Remaining before C3 sign-off: repeated nested Filter graph evaluation, rotation/shear interactions, focused/full Go tests, `go vet`, and normative SVG 1.1 comparison.


- C3 affine transform coverage: added `background_rotated_sheared_region_test.go` with end-to-end `BackgroundImage` tests for rotated and sheared explicit regions. The shear case probes a point inside the region's bounding box but outside its transformed parallelogram. Authored/committed; runtime verification remains pending.
- Next: inspect/reduce repeated `BackgroundAlpha` input materialization within a single filter graph, then complete focused/full Go validation and SVG 1.1 normative comparison.


- C4 repeated-input optimization: `filter.go` now lazily materializes and reuses one BackgroundAlpha surface for all primitive lookups within a single filter evaluation; its release remains tied to the filter invocation. Added `background_alpha_filter_graph_test.go` for two sequential composites consuming the same input. Runtime verification and error-path budget validation remain pending.


- C4 cache-budget regression: added `background_alpha_filter_budget_reuse_test.go`. Two filter primitives consume BackgroundAlpha while the temporary-pixel budget permits only one alpha snapshot plus both outputs; successful evaluation demonstrates per-filter reuse, and the test checks full budget restoration afterward. Runtime verification remains pending.
- Follow-up: add combined nested SVG rotation/shear and explicit background-region coverage; then run focused/full tests, `go vet`, and SVG 1.1/reference-renderer comparison.


- C3 composed-affine mapping: added `background_composed_rotation_shear_region_test.go` for a composed rotation + shear + translation transform. It validates inverse-mapped pixel-center membership and rejects false positives inside the axis-aligned bounding box. Runtime verification remains pending.


- BackgroundAlpha exceptional cleanup: added `background_alpha_failure_cleanup_test.go` to force a later primitive allocation failure after the cached alpha surface has been created. It checks exact temporary-pixel budget restoration, recursion-stack cleanup, and successful retry. Runtime verification remains pending.


- C3 composed affine Nested SVG integration: added `background_composed_affine_nested_svg_integration_test.go`. It combines a nested viewport, rotation+shear+translation, explicit background region, and `BackgroundImage` filter; probes an interior point and points outside the region but inside the viewport. Runtime execution and reference-renderer comparison remain pending.
- Next C3 work: cover equivalent composed-affine `BackgroundAlpha` behavior and nested filter snapshot stability, then execute focused background/filter/viewport tests and the full Go validation suite.


- C3 composed-affine Nested SVG alpha integration: added `background_composed_affine_nested_svg_alpha_integration_test.go`, paired with the BackgroundImage integration fixture. It checks that BackgroundAlpha is visible only within the transformed explicit region. Runtime verification remains pending.


- C3 sequential Filter snapshot progression: added `background_sequential_filtered_siblings_snapshot_test.go`. Two filtered siblings consume BackgroundAlpha in painter order; the second must observe the first filter's completed composited contribution rather than a stale earlier snapshot. Runtime verification remains pending.
- Remaining nested-filter work: exercise recursive filter invocation through internal `feImage` references while preserving the caller's backdrop snapshot, then complete focused/full Go validation and SVG 1.1 reference comparison.


- C3 nested Filter snapshot isolation: added `background_nested_feimage_filter_snapshot_test.go`. An outer filter evaluates an internal-fragment feImage whose referenced element has its own BackgroundAlpha filter; the isolated feImage result must not mutate the caller's backdrop. Runtime verification remains pending.
- The sequential sibling and nested feImage cases now cover two complementary contracts: backdrop updates after visible sibling composition, and no backdrop updates from isolated intermediate rendering. Next add normative acceptance inventory and execute focused/full validation.


- C3 BackgroundAlpha named-result propagation: added `background_alpha_named_result_subregion_test.go` to verify a BackgroundAlpha-derived named result retains its producing primitive's explicit subregion when consumed by a later primitive.
- Expanded `docs/ENABLE_BACKGROUND_ACCEPTANCE.md` with an evidence-oriented SVG 1.1 feature matrix covering declaration/scope behavior, painter order, nested Filter isolation, background inputs, affine regions, budget cleanup, and the outstanding independent-renderer gate. File presence is explicitly not treated as passing validation.


- C3 fractional region boundary semantics: added `background_region_pixel_center_boundary_test.go` to pin down pixel-center inclusion at the inclusive left edge and exclusion at the half-open right edge. Runtime execution and independent-renderer edge parity remain pending.

- C3 vertical fractional boundary coverage: added `background_region_vertical_pixel_center_boundary_test.go` for top-inclusive/bottom-exclusive pixel-center semantics; runtime execution and independent-renderer parity remain pending.
- C3 transformed fractional boundary coverage: added `background_region_transformed_pixel_center_boundary_test.go` to verify that scale-and-translation mapping preserves the half-open pixel-center rule at exact transformed edges. Runtime execution and independent-renderer parity remain pending.

- C3 rotated/sheared fractional boundary coverage: added `background_region_rotated_sheared_pixel_center_boundary_test.go`. The fixtures exercise inclusive/exclusive pixel-center edges after a quarter-turn and a shear, complementing the existing scale/translation case. Source committed; runtime execution and independent-renderer parity remain pending.

- C3 combined background-input integration: added `background_composed_affine_nested_svg_combined_inputs_test.go`. One nested SVG filter graph consumes `BackgroundAlpha` and `BackgroundImage` together under the same composed rotation/shear/translation region, checking the in-region composite and preserving the prior sibling backdrop outside the region. Authored and committed; runtime execution and independent-renderer comparison remain pending.

- C3 repeated nested Filter snapshot coverage: added `background_nested_feimage_repeated_snapshot_test.go`. Two `feImage` primitives evaluate the same internally filtered target before the outer filter reads `BackgroundAlpha`; the caller backdrop must remain unchanged across both isolated evaluations. Source committed; runtime execution and reference-renderer parity remain pending.

- C3 nested feImage failure recovery: added `background_nested_feimage_alpha_failure_cleanup_test.go`. A nested fragment filter materializes BackgroundAlpha, then exhausts the shared temporary-surface budget on a later primitive; the fixture checks budget restoration, preservation of the active background scope, cleanup of filter/feImage reference stacks, and successful retry. Source committed; runtime execution remains pending.

- C3 multi-level nested feImage failure recovery: added `background_multilevel_feimage_alpha_failure_cleanup_test.go`. Two nested internal-fragment `feImage` evaluations lead to a third-level filter that materializes BackgroundAlpha and then exhausts the shared surface budget. The fixture checks complete reservation release, restoration of filter and feImage recursion stacks, preservation of the original background scope, and successful retry. Source committed; runtime execution remains pending.

- C3 multi-level feImage backdrop isolation: added `background_multilevel_feimage_snapshot_isolation_test.go`. It compares a three-level internal-fragment rendering chain with and without the innermost BackgroundAlpha filter. The outer filter explicitly consumes the named result of its multi-level `feImage` chain (rather than `SourceGraphic`), then applies `BackgroundAlpha`. It checks the distinct expected final alpha values (approximately 160 with the inner alpha mask and 192 without it), proving the inner filter has its intended effect while the outer filter continues to use the original sibling backdrop snapshot. Source committed; runtime execution remains pending.

- C3 nested feImage test-strengthening: corrected the single-level and repeated-nested backdrop fixtures so their outer `feComposite` consumes the named output from `feImage` (`nested-image` / `second-image`) instead of bypassing the nested render by reading `SourceGraphic`. This makes the alpha assertions exercise the actual nested image result and its isolation from the caller backdrop. Source committed; runtime execution remains pending.


- C3 nested feImage BackgroundImage isolation: added `background_multilevel_feimage_background_image_snapshot_test.go`. The fixture consumes the named output of a multi-level internal-fragment `feImage` chain with the caller's `BackgroundImage`, and compares nested-filter and unfiltered output alpha to detect mutation of the caller backdrop. This complements the existing multi-level BackgroundAlpha snapshot test. Source committed; local runtime execution and independent-renderer comparison remain pending.


- C3 nested feImage BackgroundImage failure cleanup: added `background_nested_feimage_background_image_failure_cleanup_test.go`. The test exhausts the temporary-surface budget after a nested filter reads the caller's BackgroundImage, then verifies all reservations and reference stacks are restored and the same filter can be retried. Source committed; Go runtime execution remains pending.


- C3 nested feImage combined background-input failure recovery: added `background_nested_feimage_combined_background_inputs_failure_cleanup_test.go`. The nested filter consumes BackgroundAlpha and BackgroundImage in consecutive primitives, then hits temporary-surface exhaustion; retry without the deliberate failing primitive verifies budget, active backdrop scope, and both reference stacks are restored. Source committed; runtime execution remains pending.


- C3 transformed nested SVG feImage backdrop isolation: added `background_transformed_nested_svg_feimage_snapshot_test.go`. An internal-fragment `feImage` references an SVG with a bounded viewport, viewBox scaling, and rotation transform; an inner filter reads BackgroundAlpha while the outer filter consumes the named image and its own BackgroundAlpha. Paired renders verify that the nested filter changes only transformed image coverage and never mutates the caller's sibling backdrop. Source committed; runtime execution and independent-renderer parity remain pending.


- C3 shared Filter cache isolation across sibling scopes: added `background_shared_filter_sibling_scope_cache_isolation_test.go`. The same filter definition is evaluated independently in two sibling `enable-background="new"` scopes with different backdrop alpha values. The test checks both scope-specific output alpha values and reverses paint order to detect stale BackgroundAlpha snapshots leaking between filter evaluations. Source committed; runtime execution remains pending.


- C3 cross-filter backdrop refresh: added `background_distinct_sequential_filters_updated_snapshot_test.go`. Two distinct filters run sequentially in one `enable-background="new"` scope: the first consumes BackgroundAlpha, while the second consumes BackgroundImage. Expected pixel alpha and green-channel values verify that the second evaluation sees the updated sibling backdrop, not a stale snapshot from the first Filter invocation. Source committed; runtime execution and independent-renderer comparison remain pending.


- C3 failed-evaluation snapshot lifecycle: added `background_alpha_snapshot_failure_retry_refresh_test.go`. The test exhausts the temporary-surface budget after BackgroundAlpha is materialized, checks that the failed invocation restores the pixel budget and filter stack, changes the same active backdrop, then retries and checks that the new alpha is observed. Runtime execution and independent-renderer comparison remain pending.


- C3 documentation maintenance: repaired literal escaped newline sequences in `docs/ENABLE_BACKGROUND_ACCEPTANCE.md` so the evidence bullets and acceptance matrix render as separate Markdown lines and rows. No implementation or acceptance status changed.


- C3 rotated nested SVG fractional-region integration: added `background_rotated_nested_svg_fractional_region_integration_test.go`. The SVG-level fixture combines a nested viewport, quarter-turn affine transform, fractional `enable-background="new"` region, and BackgroundAlpha filter input. Pixel samples target transformed inclusive and exclusive boundaries plus an outside point. Expected alpha values are source-level expectations only until the test is executed; independent-renderer parity remains pending.


- C3 sheared nested SVG fractional-region integration: added `background_sheared_nested_svg_fractional_region_integration_test.go`. This complements the quarter-turn fixture with a shear matrix and samples the transformed inclusive top/left and exclusive right/bottom edges through BackgroundAlpha. The expected pixel alpha values remain unverified until execution; independent-renderer parity is still an open gate.


- C3 composed-affine fractional-region boundary integration: added `background_composed_affine_nested_svg_fractional_region_boundary_test.go`. One nested SVG fixture combines rotation, shear, and translation, then checks BackgroundAlpha at pixel centers inverse-mapped to the inclusive left/top and exclusive right/bottom explicit-region edges. The Phase C plan and Background acceptance matrix were updated first. Source committed; focused/full Go execution, `go vet`, and independent-renderer comparison remain pending. C3 and Phase C are not accepted.

- C3 shared background-input edge parity: extended `background_composed_affine_nested_svg_fractional_region_boundary_test.go` with a Filter graph that consumes BackgroundAlpha and BackgroundImage under the same composed rotation/shear/translation and fractional region. Pixel expectations distinguish the interior multiply contribution from unchanged backdrop pixels at exclusive edges. The Phase C plan and acceptance matrix record this as source-level evidence only; runtime tests and independent-renderer parity remain pending.

- C3 BackgroundAlpha / post-filter clip composition: added `background_alpha_filter_clip_region_composition_test.go`. The fixture distinguishes the explicit backdrop-input region from final clip coverage and checks the previous sibling backdrop in the three excluded areas. The Phase C plan and Background acceptance matrix were updated before implementation. Source committed; Go execution and independent-renderer parity remain pending.

- C3 BackgroundAlpha / post-filter alpha Mask composition: added `background_alpha_filter_mask_region_composition_test.go`. The SVG fixture independently defines the explicit backdrop region and a user-space alpha Mask, then checks the intersection and all excluded sample classes. The Phase C plan and Background acceptance matrix were updated before implementation. Source committed; Go execution and independent-renderer parity remain pending.

- C3 BackgroundImage / post-filter alpha Mask composition: added `background_image_filter_mask_region_composition_test.go`. The fixture exercises full-color backdrop blending in an explicit region with independent user-space Mask coverage, checking both intersection color/alpha and preserved backdrop pixels in excluded areas. Plan and acceptance matrix updated before implementation; runtime execution and independent-renderer parity remain pending.

- C3 combined BackgroundAlpha / BackgroundImage / Mask / ClipPath coverage: added `background_inputs_filter_mask_clip_composition_test.go`. The fixture composes both backdrop inputs in one Filter graph with independently bounded user-space Mask and ClipPath, then samples the intersection and excluded regions. Plan and acceptance matrix updated; Go execution and independent-renderer parity remain pending.

- C3 nested SVG Mask / ancestor BackgroundAlpha snapshot isolation: added `background_nested_svg_mask_snapshot_isolation_test.go`. The nested SVG owns a private `enable-background:new` scope, masks its child, and is followed by an ancestor-scope BackgroundAlpha Filter that verifies only the completed masked contribution is published. Source committed; Go execution and independent-renderer parity remain pending.

- C3 three-stage alternating BackgroundAlpha / BackgroundImage sibling Filters: added `background_three_stage_alternating_filter_snapshots_test.go`. The sequence consumes BackgroundAlpha, then refreshed BackgroundImage, then refreshed BackgroundAlpha; the expected accumulated alpha reaches 255. Source committed; Go execution and independent-renderer parity remain pending.

- C3 nested SVG to ancestor dual-input snapshot propagation: added `background_nested_svg_ancestor_dual_inputs_snapshot_test.go`. A nested-scope Filter changes the completed nested SVG output; a later ancestor Filter reads both BackgroundAlpha and BackgroundImage, with outside-viewport pixels serving as an unchanged backdrop control. Source committed; Go execution and independent-renderer parity remain pending.

- C3 alternating nested scope publication: added `background_new_accumulate_new_snapshot_test.go`. An inner `new` scope sits inside an opacity-isolated `accumulate` group inside an outer `new` scope; paired renders check that the inner Filter's completed output reaches a later ancestor Filter through both background inputs, while outside-viewport control pixels remain unchanged. Runtime execution and independent-renderer comparison remain pending.

- C3 effected accumulate-group publication: added `background_accumulate_group_mask_clip_snapshot_test.go`. A group with `enable-background="accumulate"` applies intersecting user-space Mask and ClipPath coverage plus group opacity; the following sibling reads BackgroundAlpha and checks both the effected intersection and independently excluded areas. Runtime execution and independent-renderer parity remain pending.

- C3 four-level alternating scope publication: added `background_new_accumulate_new_accumulate_snapshot_test.go`. Two nested `new` scopes and two opacity-isolated `accumulate` groups exercise deepest Filter output publication through both group boundaries into a later ancestor backdrop snapshot. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending.

- C3 four-level alternating scope painter-order reversal: added `background_new_accumulate_new_accumulate_order_test.go`. Paired forward/reversed inner-sibling order compares filtered and unfiltered renders and compares their per-channel contribution deltas, isolating backdrop-order effects from ordinary visible painter-order changes. It also verifies the deepest Filter reaches the later ancestor snapshot and that changes remain inside nested `new` scopes. Source committed; focused/full Go execution and independent SVG 1.1 renderer comparison remain pending.

- C3 immutable BackgroundAlpha materialization: extended `background_filter_inputs_test.go` with `TestBackgroundAlphaSnapshotDoesNotTrackLaterBackdropMutation`. The test materializes the alpha-only view, mutates the source backdrop afterward, and verifies cached alpha values remain unchanged and the temporary reservation remains accounted until release. Source committed; focused/full Go execution and independent SVG 1.1 renderer comparison remain pending.

- C3 repeated BackgroundAlpha primitive lookup: added `background_alpha_repeated_lookup_cache_test.go`. Two sequential filter primitives consume BackgroundAlpha under a budget that allows one alpha materialization only; the test checks the final composited alpha, invocation-scoped budget release, and filter-stack restoration. Source committed; Go execution and independent SVG 1.1 renderer comparison remain pending.

- C3 same-scope BackgroundAlpha refresh across shared Filter calls: added `background_shared_filter_same_scope_refresh_test.go`. The same Filter definition is applied to two siblings inside one `enable-background="new"` frame, with an intervening painted sibling mutating the backdrop; a paired no-mutation render checks that the second invocation sees the updated alpha instead of retaining the first invocation's per-call snapshot. Source committed; Go execution and independent SVG 1.1 renderer comparison remain pending.

- C3 Mask / ClipPath failure cleanup: added `enable_background_mask_clip_failure_retry_scope_test.go`. Both effects are exercised on a target with a cloned `enable-background:new` scope; forced temporary-surface allocation failure checks ancestor scope and budget restoration, followed by retry with capacity restored. Source committed; Go execution remains pending.

- C3 chained effect failure cleanup: added `filter_mask_clip_failure_unwind_retry_test.go`. A nested Filter error is raised after ClipPath and alpha Mask layers are acquired; the regression checks Background context, temporary pixel reservations, and all three recursion maps, then repairs the Filter and retries. Go execution remains pending.

- C3 offset destination-surface region coverage: added `background_region_offset_surface_test.go`. The fixture configures a fractional Background region over a destination rectangle with a non-zero image origin and checks absolute device-space pixel-center membership at inclusive left/top and exclusive right/bottom edges. Source committed; Go execution and independent-renderer parity remain pending.

- C3 nearest disabled Background scope semantics: corrected `activeBackgroundFrame` to stop at the nearest `enable-background="new"` frame even when its region disables access. An unavailable nearest scope now yields transparent BackgroundImage/BackgroundAlpha instead of incorrectly falling through to an available outer scope. Added `background_active_scope_selection_test.go` for nested-new precedence, accumulate sharing, and disabled-nearest no-fallback behavior. Source and documentation committed; Go execution and independent-renderer parity remain pending.

- C3 invalid-region scope semantics: filter reads stop at the nearest `new` frame and return transparent black when its region is unavailable, while paint-buffer ownership and nested seeding follow the nearest `new` canvas regardless of filter availability. Added tests for disabled-canvas allocation, direct-child capture isolation, nested canvas seeding, and completed group publication to its parent. Explicit zero-area regions clip the corresponding background canvas; visible destination rendering remains separate. Source committed; Go execution and independent-renderer parity remain pending. Added an end-to-end following-sibling BackgroundAlpha fixture to verify the completed invalid nested group is published to the outer backdrop before the next filter snapshot; expected pixel values remain unverified until execution. Added a paired inner-filter fixture asserting unavailable nearest BackgroundAlpha does not fall through to an outer valid backdrop; expected pixels remain unverified until execution. Added an isolated accumulate-group opacity fixture requiring the completed opacity-composited group to update the outer backdrop before the next sibling filter snapshot; expected pixels remain unverified until execution.

- C3 BackgroundAlpha/BackgroundImage merge ordering: added `background_feMerge_background_inputs_order_test.go`. Two renderings reverse the `feMergeNode` order for BackgroundAlpha and BackgroundImage and assert distinct red-channel results, checking that alpha-only extraction remains distinct from the full-color backdrop and merge painter order is retained. Source committed; Go execution and independent SVG 1.1 renderer comparison remain pending.

- C3 named BackgroundAlpha result through `feMerge`: added `background_feMerge_named_alpha_result_order_test.go`. A BackgroundAlpha-masked SourceGraphic is retained as a named result and merged with BackgroundImage in both orders; assertions distinguish topmost color dominance while checking comparable accumulated coverage. Source committed; Go execution and independent SVG 1.1 renderer comparison remain pending.

- C3 `feMerge` named-result follow-up: corrected the alpha-mask composite input order so the named result preserves SourceGraphic color, and added `background_feMerge_named_alpha_subregion_test.go` to check that a named BackgroundAlpha-derived result merged with BackgroundImage is clipped to an explicit user-space primitive subregion. Runtime execution and independent SVG 1.1 renderer comparison remain pending.

- C3 nested `feImage` + `feMerge` interaction: added `background_feMerge_nested_feimage_order_test.go`. A same-document feImage target runs an inner BackgroundAlpha-consuming Filter, then the outer Filter merges that isolated result with BackgroundImage in both node orders. Runtime and independent SVG 1.1 renderer validation remain pending.

- C3 next increment planned: add a nested `feImage` + `feMerge` failure/retry regression. The outer Filter will merge a named nested-image result (whose referenced element runs an inner BackgroundAlpha Filter) with BackgroundImage, then fail in a later primitive. The test must prove temporary surfaces, caller Background context, and all active recursion state unwind before a retry using the same graph succeeds. Detailed plan recorded in `docs/FILTER_BACKGROUND_INPUT_PHASE_C.md`; implementation and runtime verification are pending.

- C3 nested feImage + feMerge failure recovery: added `background_feMerge_nested_feimage_failure_retry_test.go`. The outer Filter merges a named internal-fragment feImage result (whose target's inner Filter reads BackgroundAlpha) with BackgroundImage, then hits an injected unsupported primitive. The fixture checks temporary-pixel, caller Background, Filter/feImage/ClipPath recursion cleanup and retries the same graph successfully after removing the injected failure. Source committed; runtime execution and independent SVG 1.1 renderer comparison remain pending.

- C3 next increment planned: add nested `feImage` + `feMerge` primitive-subregion integration coverage. An internal-fragment image target will run an inner BackgroundAlpha Filter; the outer merge will combine its named result with BackgroundImage inside a smaller explicit user-space primitive region and assert unchanged backdrop pixels outside. Detailed plan recorded in `docs/FILTER_BACKGROUND_INPUT_PHASE_C.md`; implementation and runtime verification are pending.

- C3 nested feImage feMerge primitive-subregion propagation: added `background_feMerge_nested_feimage_subregion_test.go`. The nested target runs an inner BackgroundAlpha Filter; the outer Filter merges its named feImage result with BackgroundImage inside an explicit 2x2 user-space primitive subregion. Pixel assertions check the nested lime result inside and unchanged red backdrop outside. Source committed; runtime execution and independent SVG 1.1 renderer comparison remain pending.

- C3 BackgroundAlpha region with independent post-filter Mask: added `background_alpha_region_mask_intersection_test.go`. A 2x2 BackgroundAlpha capture region intersects an independently positioned 2x2 user-space alpha Mask over a half-alpha red backdrop. Pixel assertions distinguish region-only, intersection, Mask-only, and outside-both areas; only the intersection may receive the filtered blue contribution, while all excluded pixels retain original color and alpha. Source committed; Go execution and independent-renderer parity remain pending.

- C3 BackgroundImage region with independent post-filter Mask: added `background_image_region_mask_intersection_test.go`. A 2x2 BackgroundImage capture and Filter output region intersects an independently positioned 2x2 user-space alpha Mask over a half-alpha red backdrop. Pixel assertions distinguish region-only, intersection, Mask-only, and outside-both areas; excluded pixels must retain the original backdrop. Source committed; Go execution and independent-renderer parity remain pending.

- C3 three-stage sibling Filter BackgroundAlpha refresh: added `background_three_stage_refreshed_alpha_filters_test.go`. Three distinct sibling Filters each consume BackgroundAlpha under one new scope after a half-alpha red sibling; expected accumulated alpha progresses approximately 128 → 192 → 240 → 255. The final alpha assertion detects stale snapshots between stages. Source committed; Go execution and independent-renderer parity remain pending.

- C3 three-stage alternating BackgroundAlpha / BackgroundImage refresh: added `background_three_stage_alternating_alpha_image_filters_test.go`. Three sibling Filters alternate BackgroundAlpha composite, BackgroundImage multiply blend, then BackgroundAlpha composite. The final alpha assertion checks that each completed sibling output is published to the next Filter's background inputs. Source committed; Go execution and independent-renderer parity remain pending.

- C3 combined BackgroundAlpha + BackgroundImage + Mask + ClipPath intersection: added `background_alpha_image_mask_clip_intersection_test.go`. One Filter consumes BackgroundImage through feBlend and BackgroundAlpha through feComposite; its output is constrained by a user-space alpha Mask, ClipPath, and explicit background/filter region. Full-surface pixel assertions require only the shared intersection to change. Source committed; Go execution, vet, and independent-renderer parity remain pending.
- C3 next: nested SVG Mask background snapshot isolation. Cover nested Mask offscreen rendering that consumes a parent/nested Background input and prove the temporary Mask surface does not replace the parent's snapshot for a later sibling Filter; include viewport/intersection samples and deterministic failure/retry cleanup where supported. Plan recorded in `docs/FILTER_BACKGROUND_INPUT_PHASE_C.md`; implementation pending.

- C3 nested SVG Mask content Background input coverage: added `background_nested_svg_mask_background_alpha_filter_test.go` and `background_nested_svg_mask_background_image_filter_test.go`. Both compare nested viewport output with/without a Filter on the Mask's own content, consuming BackgroundAlpha or BackgroundImage respectively; outside-viewport pixels must remain unchanged while a later ancestor Filter reads the published nested contribution. Source committed; Go execution, vet, and independent-renderer parity remain pending.
- C3 Mask-content BackgroundAlpha Filter failure/retry: added `background_mask_content_filter_failure_retry_test.go`. An injected unsupported primitive after BackgroundAlpha consumption must restore Background context, temporary pixel budget, Mask/Filter recursion stacks, and reference stacks; removing the fault and retrying the same graph must succeed cleanly. Source committed; Go execution, vet, and independent-renderer parity remain pending.
- C3 Mask-content combined BackgroundAlpha + BackgroundImage failure/retry: added `background_mask_content_combined_background_failure_retry_test.go`. A Mask child Filter consumes BackgroundAlpha then BackgroundImage before an injected unsupported primitive; the test checks Background context, temporary pixel accounting, Mask/Filter recursion and reference-stack cleanup, then retries the same graph after removing the fault. Source committed; Go execution, vet, and independent-renderer parity remain pending.
- C3 Mask-content combined Background input budget exhaustion/retry: added `background_mask_content_combined_background_budget_retry_test.go`. The exact baseline reserves the two Mask surfaces and forces the subsequent Mask-child Filter allocation to hit `ErrTemporaryPixelLimit`; scope and recursion cleanup are checked before retrying the same graph after capacity recovery. Source committed; Go execution, vet, and independent-renderer parity remain pending.
- C3 combined Filter + Mask + ClipPath failure/retry: added `background_combined_filter_mask_clip_failure_retry_test.go`. The target Filter consumes BackgroundAlpha and BackgroundImage under nested Mask and ClipPath scopes, then an injected unsupported primitive checks complete resource/context/recursion cleanup; retrying the same graph after removing the fault must succeed. Source committed; Go execution, vet, and independent-renderer parity remain pending.
- C3 Background Filter budget exhaustion within nested Mask + ClipPath: added `background_filter_mask_clip_budget_retry_test.go`. An exact 1x1 allocation baseline lets the ClipPath layer and two Mask surfaces allocate, then forces the Filter SourceGraphic allocation to fail while both scopes are active. The test checks Background and recursion/accounting cleanup and retries the same graph after releasing the reservation. Source committed; Go execution, vet, and independent-renderer parity remain pending.

- C3 `<use>` / Pattern backdrop contribution audit: added `background_use_transformed_instance_snapshot_test.go` to verify a transformed half-transparent `<use>` target is published exactly once, and `background_pattern_translucent_contribution_snapshot_test.go` to verify repeated translucent Pattern marks and transparent tile gaps through BackgroundAlpha. Updated `docs/FILTER_BACKGROUND_INPUT_PHASE_C.md` with the explicit fixture matrix and remaining integration gaps (symbol viewBox use instances and transformed/nested-viewport Pattern backdrop composition). These are source-level regressions only; local Go execution, vet, and independent SVG 1.1 renderer comparison remain pending.

- C3 symbol-backed `<use>` through nested `accumulate`: added `background_symbol_use_accumulate_snapshot_test.go` to verify a non-trivial symbol `viewBox` instance contributes its half-alpha output exactly once through a nested accumulate group to the ancestor BackgroundAlpha snapshot. Source-level regression only; runtime Go tests and independent SVG 1.1 renderer comparison remain pending. The next focused C3 gap is the combined transformed-target / nested-viewport Pattern backdrop publication case.

- C3 nested-viewBox Pattern backdrop integration: added `background_nested_viewport_pattern_percentage_snapshot_test.go` to combine a non-zero-origin nested viewBox, active-viewport percentage tile geometry, translucent Pattern marks/gaps, and a following BackgroundAlpha Filter consumer. Source-level regression only; local Go tests, vet, and independent SVG 1.1 renderer comparison remain pending. The remaining focused Pattern/C3 gap is a rotated or sheared Pattern-painted target inside a nested viewport.

- C3 sheared nested-viewBox Pattern backdrop integration: added `background_sheared_nested_viewport_pattern_snapshot_test.go` to combine a non-zero-origin nested viewBox, percentage Pattern tile geometry, a sheared paint target, and a following BackgroundAlpha Filter consumer. Exact interior mark/gap pixel assertions are source-level only; Go tests, vet, and independent SVG 1.1 renderer comparison remain pending. Rotated and sheared Pattern-painted targets now both have dedicated source-level fixtures; runtime and renderer parity remain pending.

- C3 transformed Pattern backdrop integration follow-up: added `background_sheared_nested_viewport_pattern_snapshot_test.go` and `background_rotated_nested_viewport_pattern_snapshot_test.go`. Together they exercise percentage-based Pattern paint inside a non-zero-origin nested viewBox when the painted target is sheared or rotated, then verify final-location BackgroundAlpha samples and transparent exterior. Source-level only; Go tests, vet, and independent SVG 1.1 renderer comparison remain pending.

- C3 Pattern BackgroundImage follow-up: added `background_pattern_translucent_background_image_snapshot_test.go` to exercise BackgroundImage consumption of repeated half-transparent Pattern marks and transparent tile gaps using `feComposite` operator `in`. Updated the Phase C3 acceptance matrix to include this BackgroundImage case and the already-added sheared/rotated nested-viewBox Pattern fixtures. All are source-level regressions pending Go runtime execution and independent SVG 1.1 renderer comparison.
- C3 Pattern dual-input integration: added `background_pattern_dual_background_inputs_snapshot_test.go`. A single Filter graph consumes BackgroundAlpha and BackgroundImage in sequence over half-transparent Pattern marks; paired single-input controls and transparent tile gaps provide regression oracles. Phase C3 documentation updated. Runtime and independent SVG 1.1 renderer verification remain pending.
- C3 documentation audit: consolidated the repeated Phase C3 Pattern contribution audit and acceptance-matrix blocks in `docs/FILTER_BACKGROUND_INPUT_PHASE_C.md`, removed duplicate sheared/rotated rows, and retained the combined BackgroundAlpha + BackgroundImage Pattern row. This is documentation-only; no runtime acceptance status changed.
- C3 rotated nested-viewBox Pattern BackgroundImage integration: added `background_rotated_pattern_background_image_snapshot_test.go`. The rotated Pattern-painted target is captured inside a non-zero-origin nested viewBox, then consumed through BackgroundImage; exact samples check transformed half-alpha marks and transparent exterior. Phase C3 matrix updated. Source-level coverage only; Go runtime execution and independent SVG 1.1 renderer comparison remain pending.
- C3 sheared nested-viewBox Pattern BackgroundImage integration: added `background_sheared_pattern_background_image_snapshot_test.go`. A sheared Pattern-painted target inside a non-zero-origin nested viewBox is consumed by a following BackgroundImage Filter; pixel samples cover transformed half-alpha marks and transparent gaps. Phase C3 matrix updated. Source-level coverage only; Go runtime execution and independent SVG 1.1 renderer comparison remain pending.
- C3 Pattern BackgroundImage + Mask / ClipPath intersection: added `background_pattern_background_image_mask_clip_intersection_test.go`. A translucent Pattern backdrop is consumed by a following Filter while independent alpha Mask and ClipPath regions constrain its output; a no-Filter baseline comparison requires changes only inside the shared intersection. Phase C3 matrix updated. Source-level coverage only; Go runtime execution and independent SVG 1.1 renderer comparison remain pending.
- C3 Pattern dual BackgroundAlpha + BackgroundImage with Mask / ClipPath: added `background_pattern_dual_inputs_mask_clip_intersection_test.go`. One Filter graph consumes BackgroundImage through feBlend and BackgroundAlpha through feComposite from a translucent Pattern backdrop, with explicit Filter region, alpha Mask and ClipPath. Full-destination comparison against a no-Filter baseline requires changes only inside the common intersection. Source-level coverage only; Go runtime execution and independent SVG 1.1 renderer comparison remain pending.
- C3 Pattern dual-input temporary-budget failure/retry: strengthened `background_pattern_dual_inputs_budget_retry_test.go` to build a real Pattern definition, paint its translucent marks and transparent tile gaps into the backdrop, then force the nested Mask-content Filter allocation to exceed the temporary-pixel budget. The test checks destination/backdrop atomicity, Background scope and recursion-stack restoration, reservation rollback, and retry of the same graph. Pattern tile construction reservations are released before the controlled failure so the test isolates the Mask/Filter boundary. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.
- C3 contextual Pattern cache transactional retry: strengthened `pattern_context_cache_test.go` so a failed tile builder writes a visible partial pixel before returning an error, then the successful retry explicitly asserts that the failed pixel is absent from the published tile. This guards against partial raster content leaking across failed-build retries; runtime Go execution remains pending.
- C3 contextual Pattern cache panic cleanup: added `TestPatternContextCacheBuilderPanicReleasesReservationAndCanRetry`. The builder writes partial content and panics; the test recovers at the caller boundary, asserts reservation and publication cleanup, retries the same key, verifies no partial pixel leak, and closes the cache with zero remaining pixels. Runtime Go execution remains pending.

- C3 cyclic Pattern paint-server dependency: added `TestPatternPaintServerCycleTerminatesWithoutBlockingIndependentPatterns`. Two Pattern definitions paint through each other; rendering must terminate with transparent cyclic output while a third independent Pattern remains fully renderable. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.
- C3 contextual Pattern cache saturation preservation: added `TestPatternContextCacheEntryLimitPreservesCompletedTiles`. It fills the cache to its entry ceiling with independently built tiles, verifies the next build is rejected without evicting or mutating prior entries, checks accounting/reservation counts remain stable, then closes the saturated cache and verifies full release. Runtime Go execution remains pending.
- C3 contextual Pattern cache pixel-budget preservation: added `TestPatternContextCachePixelLimitPreservesCompletedTile`. At the exact aggregate pixel ceiling, a further allocation is rejected while the completed tile remains reusable and unchanged; accounting and reservation ownership remain stable, and cache close releases the full reservation. Runtime Go execution remains pending.
- C3 contextual Pattern backdrop + dual BackgroundAlpha/BackgroundImage budget retry: strengthened `TestPatternDualBackgroundInputsBudgetFailureRestoresScopesForRetry` to use mixed Pattern coordinate modes (`patternUnits=userSpaceOnUse`, `patternContentUnits=objectBoundingBox`). The Mask-content Filter failure/retry fixture now exercises contextual tile construction before verifying backdrop immutability, scope restoration, and temporary-pixel rollback. Runtime Go execution remains pending.
- C3 contextual Pattern cache ownership in Filter retry setup: `TestPatternDualBackgroundInputsBudgetFailureRestoresScopesForRetry` now explicitly closes the render-scoped contextual Pattern cache after painting the backdrop and asserts zero temporary pixels before installing its synthetic Filter budget baseline. This prevents the fixture from overwriting live cache accounting and makes ownership cleanup explicit. Runtime Go execution remains pending.
- C3 nested feImage combined-input failure/retry with contextual Pattern backdrop: strengthened `TestNestedFeImageCombinedBackgroundInputsFailureRestoresScopesForRetry` to generate the caller-owned backdrop through `buildPatterns` and `renderNode` using mixed Pattern coordinate modes. It closes build reservations and the contextual cache before exercising nested feImage Filter budget failure/retry, preserving the backdrop immutability and scope-restoration assertions. Runtime Go execution remains pending.
- C3 multi-level feImage contextual Pattern backdrop isolation: updated `TestMultiLevelFeImageBackgroundImageKeepsOuterBackdropSnapshot` and `TestMultiLevelFeImageBackgroundAlphaKeepsOuterBackdropSnapshot` to paint the outer sibling backdrop through a mixed-coordinate contextual Pattern rather than a direct translucent rectangle. Existing nested BackgroundImage/BackgroundAlpha output comparisons now cover Pattern tile creation and nested feImage isolation together. Runtime Go execution remains pending.

- C3 contextual Pattern cache-key precision: added `pattern_context_key_test.go` to prove that one-ULP changes to fractional target bounds, target translation, viewport origin/dimensions, and raster scale each produce distinct cache keys. Invalid definitions, bounds, transforms, viewport values, and scales are rejected. Runtime Go execution remains pending.

- C3 contextual Pattern raster-bound geometry: added `pattern_context_raster_bounds_test.go` to cover four-corner affine bounds under shear, outward floor/ceil rounding, viewport clipping, and invalid/off-canvas inputs. Runtime Go execution remains pending.

- C3 contextual Pattern cache bounds-mismatch isolation: added `pattern_context_cache_bounds_test.go`. A reused key with a different raster rectangle must be rejected without invoking a builder, replacing or mutating the completed tile, changing pixel/reservation accounting, or preventing reuse with the original bounds. Runtime Go execution remains pending.

- C3 contextual Pattern raster-dimension validation: added `patternContextTileBounds` to validate finite positive dimensions, outward rounding, integer conversion safety, and the per-tile pixel ceiling before constructing an image rectangle or allocating a cache surface. Regression tests cover fractional dimensions, exact/over pixel limits, non-finite values, and multiplication overflow. Runtime Go execution remains pending.

- C3 nested contextual Pattern cache failure recovery: added `pattern_context_cache_nested_failure_test.go`. A completed child tile remains valid and reserved when its parent builder fails; retrying the parent reuses the child without rebuilding or double-reserving it, and cache close releases both entries. Runtime Go execution remains pending.

- C3 Pattern cache close/reuse lifecycle: added `pattern_context_cache_reuse_test.go` to verify that closing a cache releases its generation exactly once, repeated close is harmless, and the same cache object can build and release a fresh independent generation. Runtime Go execution remains pending.

- C3 nested Pattern failure propagation: added `pattern_context_nested_failure_propagation_test.go` to exercise the real contextual renderer: a parent references a self-recursive child, neither partial tile may be published, and repairing the child must allow both definitions to build in the same render cache. Runtime Go execution remains pending.

- C3 contextual Pattern + BackgroundImage Filter + Mask/ClipPath integration: added `background_contextual_pattern_filter_mask_clip_test.go`. It uses mixed `patternUnits`/`patternContentUnits` so the backdrop Pattern takes the target-specific contextual raster path, then verifies the BackgroundImage blend changes pixels only inside the shared Mask/ClipPath intersection. Runtime Go execution remains pending.

- C3 contextual Pattern inside nested `feImage` SVG: added `background_feimage_contextual_pattern_snapshot_test.go` to render a referenced nested SVG whose painted target uses mixed Pattern units, then assert the scaled Pattern marks and transparent tile gaps survive feImage rasterization. Runtime Go execution remains pending.

- C3 nested feImage contextual Pattern with combined background inputs: added `background_feimage_contextual_pattern_background_inputs_test.go`. The referenced nested SVG paints a mixed-unit contextual Pattern, then filters a foreground object using both `BackgroundImage` and `BackgroundAlpha`; pixel assertions require changes on Pattern marks while preserving transparent tile gaps. Runtime Go execution remains pending.


- C3 rotated nested SVG viewport backdrop follow-up: added `background_rotated_nested_svg_viewport_test.go` to verify that an oversized child contributes to the ancestor BackgroundImage snapshot only within a 90-degree-rotated nested viewport. The fixture is source-level only; local Go tests, vet, and independent SVG 1.1 renderer comparison remain pending. The next focused gap is a transformed nested viewport whose own Filter reads its prior-sibling backdrop before the completed viewport contribution is published to the ancestor.


- C3 transformed nested viewport / nested Filter follow-up: added `background_transformed_nested_svg_filter_test.go`. It exercises a nested `enable-background:new` scope under a translated SVG viewport, verifies the inner Filter reads the prior sibling's BackgroundAlpha, and verifies the completed nested contribution is visible to the ancestor exactly once. Source-level only; runtime Go tests, vet, and independent renderer comparison remain pending.


- C3 transformed nested SVG dual-input publication: added `background_transformed_nested_svg_dual_inputs_test.go`. The nested Filter reads both BackgroundImage and BackgroundAlpha inside a translated new scope; an ancestor Filter then observes the completed nested contribution. Paired full-canvas renders assert no changes outside the transformed viewport. Source-level only; runtime Go tests, vet, and independent renderer comparison remain pending.


- C3 nested SVG Mask + ClipPath + dual-background Filter: added `background_nested_svg_mask_clip_background_filter_test.go`. It checks that Mask-content BackgroundAlpha/BackgroundImage reads affect only the ClipPath-covered portion of a nested SVG, while the remaining nested viewport and ancestor backdrop remain unchanged. Source-level only; runtime Go tests, vet, and independent renderer comparison remain pending.


- C3 Mask-content ClipPath + dual-background Filter: added `background_nested_svg_mask_content_clip_background_filter_test.go`, placing ClipPath on the Mask content itself rather than the masked target. Pixel assertions constrain the Filter's visible effect to the clipped mask-content area and preserve the ancestor backdrop outside the nested SVG. Source-level only; runtime tests, vet, and independent renderer comparison remain pending.


- C3 Mask-content ClipPath + dual-background Filter failure/retry: added `background_mask_content_clip_combined_background_failure_retry_test.go`. It injects an unsupported Filter primitive after Mask-content ClipPath and BackgroundAlpha/BackgroundImage scopes are active, then checks atomic output, backdrop immutability, temporary-pixel release, scope unwind, and retry on the same graph. Source-level only; runtime tests, vet, and independent renderer comparison remain pending.


- C3 nested Mask-inside-Mask dual-background snapshot isolation: added `background_nested_svg_nested_masks_dual_background_isolation_test.go`. Both inner and outer Mask-content Filters consume BackgroundAlpha and BackgroundImage; assertions guard against intermediate surface publication beyond the nested SVG viewport and preserve the ancestor backdrop for a following sibling Filter. Source-level only; runtime tests, vet, and independent renderer comparison remain pending.


- C3 nested Mask failure unwind/retry: added `background_nested_masks_dual_background_failure_retry_test.go`, covering inner and outer Mask-content Filters that consume both background channels, injected inner Filter failure, complete scope and temporary-surface cleanup, and retry of the same graph. Runtime validation remains pending.


- C3 nested Mask surface-budget failure/retry: added `background_nested_mask_surface_budget_failure_retry_test.go`, forcing the inner Mask's second full-canvas surface allocation to fail while the outer Mask's two surfaces and the inner Mask's first surface are reserved. It asserts budget rollback, background preservation, scope unwind, and retry success after capacity recovery. Runtime validation remains pending.


- C3 repeated nested Mask budget cycles: expanded the inner-Surface allocation failure regression to exercise four consecutive failures at a stable budget baseline, then four successful renders after capacity recovery. The test compares successful outputs byte-for-byte and checks temporary-pixel and recursion-stack cleanup after each pass. Go runtime validation remains pending.


- C3 nested Mask + contextual Pattern cache retry: added `background_nested_mask_pattern_cache_failure_retry_test.go`. A contextual Pattern supplies the real backdrop; a nested two-level Mask Filter reads BackgroundAlpha and BackgroundImage, fails after cache population, and retries using the same cached tile after removing the injected failure. The test asserts backdrop isolation, scope unwind, cache retention across retry, and complete cache release at render close. Go runtime validation remains pending.



- C3 repeated nested Mask + contextual Pattern cache failure/retry cycles: expanded `background_nested_mask_pattern_cache_failure_retry_test.go` to repeat three additional late Filter failure/recovery cycles after the initial successful retry. Each cycle verifies atomic transparent output on failure, preservation and identity of the completed contextual Pattern tile, unchanged caller backdrop, full scope unwind, and byte-identical successful output. Runtime Go validation remains pending; next C3 work continues with transformed/nested viewport backdrop interactions and allocation-failure boundaries before phase acceptance.


- C3 rotated nested SVG dual-background Filter publication: added `background_rotated_nested_svg_dual_background_filter_test.go`. The nested SVG viewport is rotated 90 degrees and clipped; its Filter consumes both BackgroundImage and BackgroundAlpha after a prior sibling has painted, then an ancestor Filter observes the completed nested contribution. Paired renders assert the nested Filter changes output only at interior pixels of the rotated viewport and does not leak outside it. Source-level only; runtime Go tests, vet, and independent SVG 1.1 renderer comparison remain pending. Next: extend transformed viewport coverage to allocation-failure rollback while nested background scopes and contextual caches are active.


- C3 translated + rotated nested SVG dual-background Filter publication: added `background_translated_rotated_nested_svg_dual_background_filter_test.go`. It composes viewport translation with a 90-degree rotation, reads both BackgroundImage and BackgroundAlpha inside the nested scope, and compares paired renders to constrain the ancestor-visible difference to the transformed viewport's interior. Source-level only; runtime Go tests, vet, and independent SVG 1.1 renderer comparison remain pending. Next: exercise transformed viewport rollback under temporary-surface budget exhaustion and verify successful retry against the same backdrop state.


- C3 transformed nested SVG Filter allocation rollback: added `background_transformed_nested_svg_filter_budget_failure_retry_test.go`. A translated + rotated nested SVG Filter reads BackgroundAlpha; synthetic temporary-pixel pressure permits SourceGraphic and the BackgroundAlpha snapshot but rejects the primitive output allocation. Three consecutive failures assert destination atomicity, exact budget restoration, immutable caller backdrop/context, and recursion-scope unwind; the same graph then succeeds after capacity recovery. Source-level only; runtime Go tests, vet, and independent SVG 1.1 renderer comparison remain pending. Next: combine transformed viewport rollback with a live contextual Pattern cache and verify cache ownership/identity across failure and retry.


- C3 transformed nested SVG Filter rollback with retained contextual Pattern cache: added `background_transformed_nested_svg_pattern_cache_budget_failure_retry_test.go`. It first materializes a contextual Pattern tile as the backdrop, then forces the transformed nested SVG Filter's primitive-output allocation to fail after SourceGraphic and BackgroundAlpha allocations. Three failures verify destination atomicity, exact temporary-pixel baseline restoration, immutable backdrop/context, empty recursion scopes, and preservation of the same cache entry/tile. Releasing pressure allows the same transformed node graph to render successfully; cache close must release the final reservation. Runtime Go validation remains pending. Next: exercise an actual contextual Pattern cache hit from inside the transformed nested SVG content during the same failure/retry path, then audit cache-key isolation across distinct backdrop snapshots and viewport restoration.


- C3 transformed nested SVG Pattern cache hit under Filter allocation failure: expanded `background_transformed_nested_svg_pattern_cache_budget_failure_retry_test.go` so the transformed nested SVG's SourceGraphic paints the same contextual Pattern definition against its own target bounds. The first forced Filter failure must publish the nested target's second contextual tile; subsequent repeated failures and the successful retry must reuse that exact key/tile identity while preserving the original backdrop tile. The synthetic budget leaves room for SourceGraphic, the nested 8x8 Pattern tile, and BackgroundAlpha, then rejects the Filter output. Runtime Go validation remains pending. Next: add distinct backdrop/viewport cache-key isolation checks and confirm restoration does not accidentally reuse a tile from another nested scope.


- C3 contextual Pattern cache isolation across mutable Background snapshots: added Background-scope identity and a monotonically advancing generation to the Pattern context key, and included both in the Pattern object's fast-cache guard. The generation advances when a Background surface is seeded/created and whenever a completed layer is accumulated into it. Added key-level and fast-cache tests for distinct scope identities, changed pixels within one scope, and unavailable nearest scopes. Runtime Go validation remains pending. Next: verify end-to-end rendering when Pattern content itself consumes BackgroundImage/BackgroundAlpha across sequential backdrop updates, and audit generation changes through nested viewport/scope restoration and failure paths.


- C3 end-to-end Pattern-content BackgroundImage refresh: added `background_pattern_filter_background_snapshot_refresh_test.go`. A contextual Pattern contains a child rectangle whose Filter multiplies SourceGraphic by BackgroundImage; the same target geometry is painted again after an opaque backdrop mutation. The final pixel must differ from the no-mutation control and reflect the refreshed backdrop, exercising the contextual tile key through the actual Pattern-content Filter renderer rather than only cache helper tests. Runtime Go validation remains pending. Next: add equivalent BackgroundAlpha coverage and verify the same scenario across nested viewport restoration and budget-failure retry.


- C3 end-to-end Pattern-content BackgroundAlpha refresh: added `background_pattern_filter_background_alpha_refresh_test.go`. A Pattern child Filter clips SourceGraphic using BackgroundAlpha; the same Pattern target is painted again after the backdrop changes from translucent to opaque. The test compares the refreshed render with a no-mutation control. Runtime Go validation remains pending. Next: verify nested viewport restoration and budget-failure retry for Pattern-content BackgroundImage/Alpha filters, then audit cache/surface release.


- C3 nested Background scope restoration for contextual Pattern cache: added `TestContextualPatternFastCacheRestoresOuterBackgroundAfterNestedScope`. It builds an outer-scope tile, enters a distinct nested Background frame, restores the outer frame and verifies its cached tile is recovered, then mutates the restored outer snapshot and verifies generation-based invalidation. The test also checks all three entries are released when the render cache closes. Runtime Go validation remains pending. Next: exercise Pattern-content BackgroundImage/Alpha through nested viewport rendering and temporary-surface failure/retry.
