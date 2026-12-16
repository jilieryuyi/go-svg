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
- Establish a font abstraction and explicit font lookup/fallback behavior.- Add text positioning, baseline, anchoring, and text-span inheritance in incremental, testable slices.- Add bounded text length, glyph, and font-resource handling.- Keep unsupported shaping, bidirectional layout, and advanced font features explicit rather than silently rendering incorrect output.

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
- Review filter color-interpolation behavior, primitive subregions, named inputs/results, and filter-region calculations.- Expand mask coordinate systems, content units, region handling, and nested composition where not yet supported.- Keep embedded raster decoding and all intermediate surfaces under explicit byte, pixel, dimension, and reference-depth budgets.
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
- Corrected contextual Pattern failure memoization: unsuccessful key validation or tile construction no longer marks a `nil` last-context result as a valid fast-cache hit. This preserves same-context retries after transient child-render/resource failures; the existing `TestContextualPatternCacheCanRetryAfterContentRenderError` exercises the retry path. Local Go test execution remains pending.- Added `TestContextualPatternCycleDoesNotBlockIndependentPattern`: two contextual Pattern definitions reference each other and must remain transparent without preventing a third, independent contextual Pattern from rendering its expected blue mark and transparent gap in the same document. This checks that definition-level recursion protection is scoped to the active cycle and does not poison unrelated paint servers. Local Go test execution remains pending.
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
- Added `TestContextualPatternRendersIntoOffsetDestinationSurface`: this exercises the actual `renderNode` → shape paint → `patternSVGPaint` → contextual tile path with an RGBA destination whose bounds begin at `(40,-30)` and a matching translated target CTM. A mixed `userSpaceOnUse`/`objectBoundingBox` Pattern must produce the expected alternating painted/transparent tile pixels at absolute destination coordinates, publish one contextual cache entry, and release all temporary pixels when the render cache closes. This moves offset-origin validation beyond helper/cache unit tests into the real paint pipeline. Local Go execution remains pending.- Added `TestContextualPatternCacheSeparatesDifferentTargetBounds`: renders two shapes through the same mixed-coordinate Pattern definition in one render-scoped cache, with different object-bounding-box origins and extents. It asserts that the cache publishes two distinct target-context tiles rather than aliasing one target's content transform for the other, then verifies all temporary-pixel reservations are released. This covers multi-target cache isolation in the real renderer; local Go execution remains pending.- Added `TestContextualPatternMaskAndObjectBoundingBoxClipCompose`: exercises a mixed `userSpaceOnUse`/`objectBoundingBox` Pattern through the SVG-level renderer while an object-bounding-box ClipPath and a user-space alpha Mask are both active. The expected visible intersection is checked at pixel level, with pixels outside the Pattern/clip/mask intersection required to remain transparent. This extends the composition matrix to contextual Pattern tiles; local Go execution remains pending.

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

- Added a dedicated bounded parser for a useful CSS 2D transform subset on Pattern definitions, including CSS `px` translations and explicit angle units (`deg`, `rad`, `grad`, `turn`). Inline CSS still takes precedence over the `patternTransform` presentation attribute, and `none` resets the transform.- Added direct parser tests and Pattern render tests for precedence. Unsupported percentage/font-relative lengths, 3D functions, transform reference-box/origin semantics, external stylesheets, and full computed-style cascade remain explicitly unsupported.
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
- Contextual Pattern + nested Group opacity regression: added `TestContextualPatternAndNestedGroupOpacityComposeOnce`. Overlapping opaque children are composited within a 50%-opacity Group, then the completed contextual Pattern receives its own 50% opacity; the overlap should retain the later child's color and end near 25% alpha. Runtime verification is pending.- Pattern + Gradient opacity regression: added `TestPatternOpacityComposesWithGradientStopOpacity`. A Gradient with 50% stop opacity is painted inside a 50%-opacity Pattern; the sampled red result should retain approximately 25% alpha. This covers paint-server opacity composition beyond solid Pattern children. Runtime verification remains pending.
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
- Treat CSS escaped newline continuations (LF, CR, FF, and CRLF) consistently in identifier scanning; CRLF is one continuation.- Decode one-to-six-digit hexadecimal escapes using CSS code-point rules, including replacement of zero, surrogate, and out-of-range values with U+FFFD.
- Preserve the optional whitespace terminator after a hexadecimal escape without consuming following identifier characters.
- Reject malformed trailing escapes and invalid raw identifier characters without corrupting later declarations.- Keep custom-property names case-sensitive and ordinary property names ASCII-case-insensitive.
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


### C3 nested viewport Pattern-content BackgroundImage refresh (2026-12-15)

- Added `background_nested_viewport_pattern_content_filter_test.go`. The fixture renders one mixed-unit contextual Pattern inside a nested SVG viewport with `enable-background="new"`; a child Filter reads `BackgroundImage`, then the same target geometry is repainted after the nested backdrop changes. Paired renders assert that the second Pattern-content Filter result changes and remains visible, covering the active nested Background snapshot in the real contextual Pattern renderer.
- This is source-level regression coverage only. Local `go test ./...`, `go vet ./...`, and independent SVG 1.1 reference-renderer comparison have not been run in this environment.
- Next: add the equivalent nested-viewport `BackgroundAlpha` case, then combine nested viewport restoration with deterministic temporary-surface budget failure/retry. Verify that failed attempts leave the caller backdrop and destination unchanged, preserve only completed cache entries, restore the outer Background frame/generation, and release all reservations at render close. Do not treat the Pattern phase as accepted until local execution and reference comparison are completed.

- C3 nested viewport Pattern-content BackgroundAlpha refresh: added `background_nested_viewport_pattern_alpha_refresh_test.go`. The same mixed-unit contextual Pattern is repainted after the nested viewport backdrop changes from translucent to opaque; its child Filter consumes `BackgroundAlpha`, and paired pixel assertions require the refreshed output alpha to increase. This complements the BackgroundImage case above. Runtime Go validation remains pending.
- Next implementation slice: combine nested viewport entry/exit, Pattern-content dual Background inputs, and temporary-surface budget failure/retry in one integration path. Verify destination atomicity, immutable caller backdrop, cache-entry identity across retries, correct restoration of the outer Background frame and generation, and complete reservation release on close.

- C3 nested viewport dual-Background cache failure/retry: added `background_nested_viewport_dual_background_pattern_cache_budget_failure_retry_test.go`, adapting the established deterministic temporary-pixel pressure fixture to a transformed nested SVG with `enable-background="new"`. Its Filter consumes both `BackgroundImage` and `BackgroundAlpha`; repeated forced allocation failures assert destination atomicity, preservation of the caller backdrop and Background context, retention/identity of completed contextual Pattern tiles, and scope-stack unwind. After pressure release, the same graph must render successfully and cache close must release all reservations. Runtime Go validation remains pending; the synthetic budget baseline accounts for SourceGraphic, the nested enable-background scope surface, and the materialized BackgroundAlpha view; BackgroundImage borrows the active scope surface.
- This closes the current source-level implementation slice for nested viewport dual-input failure/retry. Next: inspect the new fixture's exact allocation path against Filter and nested viewport scope implementation, run focused tests plus `go test ./...` and `go vet ./...` when a local Go checkout is available, then continue any gaps exposed by execution. Do not claim acceptance based on source-only coverage.

- Budget-accounting clarification for the nested dual-input retry fixture: `BackgroundImage` borrows the immutable active Background surface and does not allocate a second image; `BackgroundAlpha` materializes one budgeted alpha-only surface. The deterministic three-canvas allowance is for SourceGraphic, the nested `enable-background:new` scope surface, and BackgroundAlpha. The regression comment and roadmap now describe these ownership boundaries explicitly.


- C3 Pattern cache identity across nested Background scope lifetimes: extended `pattern_context_key_test.go` with direct key-level regression coverage. A nested `enable-background:new` frame with the same generation as its ancestor must receive a distinct key; popping the nested frame must restore the exact outer key; incrementing the outer frame generation must invalidate that key; and an unavailable nearest nested frame must not fall through to an available ancestor. These tests exercise the cache-key contract independently of pixel output. Local Go execution is still pending.
- Next: connect these key-level invariants to an end-to-end nested SVG sibling/ancestor rendering fixture, then validate the accumulated C3 tests with focused Go runs and the full suite when a local checkout is available.


- C3 pushed-scope lifecycle coverage: added `background_nested_scope_pattern_cache_identity_test.go`. Unlike the direct key fixture, this regression uses the production `pushBackgroundScope`/restore closures: an intermediate `accumulate` frame must remain transparent to nearest-`new` lookup; a nested valid `new` frame must shadow it; and popping frames in traversal order must restore the exact frame pointers and outer Pattern cache key. Local execution remains pending.
- Next: add a rendering-level fixture in which a nested SVG Pattern is sampled under inner and outer `enable-background:new` scopes, then verify that the inner completed contribution does not contaminate a later outer-scope Pattern sample. After that, run focused and full Go tests when a local checkout is available.


- C3 end-to-end outer Pattern snapshot after nested viewport exit: added `background_nested_svg_pattern_outer_scope_snapshot_test.go`. The same contextual Pattern definition and target geometry are rendered with two different completed inner-viewport contributions. Its Pattern-child Filter consumes both `BackgroundAlpha` and `BackgroundImage`; pixels inside the nested viewport must reflect the changed contribution, while pixels outside that viewport must remain identical. This exercises Pattern sampling after the inner scope has unwound and the ancestor frame has resumed. Runtime Go validation remains pending.
- Next: add a sibling-order permutation for the same fixture to ensure contextual Pattern cache results do not depend on which nested contribution is painted first; then run focused C3 tests and the full suite when a local Go checkout is available.


- C3 outer Pattern sibling-order permutation: extended `background_nested_svg_pattern_outer_scope_snapshot_test.go` with `TestOuterPatternSnapshotIsStableAcrossNestedViewportSiblingOrder`. Two non-overlapping nested `enable-background="new"` viewports publish distinct translucent contributions; the same outer Pattern Filter then reads both Background inputs. Forward and reversed traversal must produce identical nontransparent pixels, guarding against sibling-order-dependent contextual Pattern cache reuse. Runtime Go validation remains pending.
- Next: review whether these rendering fixtures actually exercise multiple Pattern cache generations within one render (rather than only equivalent final snapshots), strengthen the fixture if needed, then run focused tests and full Go validation when a local checkout is available.


- C3 same-target Pattern cache generation refresh within one render: extended `background_nested_svg_pattern_outer_scope_snapshot_test.go` with `TestOuterPatternRebuildsContextTileAfterNestedViewportContribution`. It samples one Pattern target, renders a nested `enable-background="new"` viewport that publishes into the ancestor, then samples the identical Pattern definition at identical target geometry again. Paired renders vary only the nested contribution color; the final output must differ, exercising the ancestor Background generation in the contextual cache key rather than relying on target-bounds changes or a fresh document cache. Runtime Go validation remains pending.- Next: validate these fixtures locally when Go is available; inspect cache generation updates at nested viewport publication and confirm whether failed/retried Pattern builds preserve the old generation entry without exposing partially built tiles.


- C3 direct Pattern cache failed-build ownership/retry coverage: added `pattern_context_cache_build_retry_test.go`. An injected builder writes a partial pixel then fails; the test requires no published entry, no release callback retained, and zero temporary-pixel reservation. Retrying the same key must receive a clean tile, publish exactly one entry/reservation, and serve subsequent hits without rebuilding. Closing the cache must release all resources. This complements the existing nested Pattern and dual-Background Filter failure/retry integration tests with direct cache ownership assertions. Runtime Go validation remains pending.
- Next: inspect cache limit and integer-boundary behavior (entry count, aggregate pixel budget, invalid rectangles, and mismatched bounds on an existing key), add focused edge-case coverage where gaps remain, then perform focused and full Go tests when local execution is available.

- C3 Pattern cache raster-boundary coverage: extended `pattern_context_cache_bounds_test.go` with zero-width, zero-height, inverted-axis, and full signed-int coordinate-span cases. Each invalid rectangle must be rejected before the builder runs and must leave no cache entry, release callback, or temporary-pixel reservation. Existing focused tests already cover exact and exceeded aggregate pixel budgets, exact and exceeded entry counts, and same-key/different-bounds rejection while preserving the original tile. Runtime Go validation remains pending.
- Next: local validation is still blocked by the unavailable repository checkout/network path. Continue with a source-level audit of render-scoped Pattern cache lifecycle and Background generation transitions; add an integration regression only if a concrete uncovered transition is found, rather than duplicating the direct cache boundary suite.

- C3 render-scoped Pattern cache lifecycle: added `pattern_context_cache_lifecycle_test.go`. It verifies cache identity is stable within one render, `closePatternContextCache` releases all tile reservations and clears the cache, repeated close is safe, and a subsequent render receives a distinct cache with independent accounting. Source audit confirms the top-level render path defers cache cleanup after Background setup and before Pattern construction, so later rendering errors still execute cleanup. Runtime Go validation remains pending.
- Next: continue the C3 integration review around nested Background frame restoration and render-error cleanup; prioritize observable regressions over additional tests that merely restate cache helper invariants.

- C3 nested Background render-error cleanup: added `background_nested_scope_render_error_cleanup_test.go`. It forces a nested `enable-background="new"` group to fail while rendering a malformed rectangle after the nested frame and transactional capture layer have been allocated. The test requires exact parent-frame restoration, preservation of the caller-owned parent surface, and release of all temporary pixels allocated by the failed traversal. This directly exercises the deferred cleanup path rather than only testing scope helpers in isolation. Runtime Go validation remains pending.
- Next: extend this regression to cover failures during nested Background surface seeding and failures after a completed sibling has already published a contribution; verify transactional visibility and generation behavior remain consistent when a later sibling fails.

- C3 completed-sibling transactional visibility under later failure: added `background_sibling_render_error_transaction_test.go`. A valid first sibling publishes to both the visible destination and the active Background surface; a malformed later sibling must return its render error without changing either already-published result or leaking its temporary capture layer. The test also verifies the retained parent surface remains owned until its explicit scope cleanup. Runtime Go validation remains pending.
- Next: audit error exits in Filter and Mask paths that can occur after Background capture begins; verify their intermediate surfaces and stack markers unwind while previously completed siblings remain intact. Add an integration test for the first uncovered exit path.


- C3 Filter/Mask sibling failure transaction: added `background_filter_mask_sibling_failure_transaction_test.go`. After a first sibling has been published to both destination and the active `enable-background="new"` surface, a later sibling runs through ClipPath, Mask, and a Filter that consumes `BackgroundAlpha` before an injected unsupported primitive fails. The fixture asserts that the failed sibling leaves the completed destination and immutable backdrop byte-for-byte unchanged, restores Filter/Mask/ClipPath/reference stacks, and releases all transient surfaces while retaining only the caller-owned Background canvas. It then repairs the Filter, retries the same target and graph, verifies visible publication and stack/accounting cleanup, and finally releases the retained Background surface. This is source-level regression coverage only; local focused/full Go tests and `go vet` have not been run. GitHub Actions runner-allocation failures remain waived as requested.
- Next: audit the corresponding Mask-content and Filter-input allocation-failure paths for any remaining post-capture mutation or cleanup gap; only add a further integration regression if the audit identifies a distinct uncovered path. Keep Phase C acceptance blocked on local Go execution and independent SVG 1.1 renderer comparison.


- C3 Mask/Filter allocation-cleanup audit: reviewed the Mask branch in `renderNode`, the Filter input lookup/materialization path, and every `budget.allocate` site in `applySVGFilter`. Mask allocates its target/content layers before setting the recursion marker, defers both releases, and clears the marker on every explicit post-entry error/return path. Filter source surfaces use deferred release; lazily materialized BackgroundAlpha, transparent Background, paint inputs, and SourceAlpha are registered with the invocation release stack; paired linearRGB blend/composite and displacement/drop-shadow/convolution/morphology/offset allocations explicitly release earlier reservations when a later allocation fails. Existing focused regressions already cover Mask-content Filter allocation failure/retry, nested Mask allocation failure/retry, and partial Filter allocation cleanup for Blend, Composite, DisplacementMap, and DropShadow. No distinct uncovered cleanup defect was found in this source audit, so no duplicate regression was added. Runtime validation remains pending.
- Next: perform a separate Filter result-publication audit, concentrating on failures after primitive output allocation but before result registration/current-input advancement, and verify named-result regions and temporary reservations remain consistent. Add a regression only for a concrete uncovered failure transition; keep Phase C acceptance blocked on local Go test/vet execution and independent SVG 1.1 renderer comparison.


- C3 Filter result-publication audit: traced primitive processing from input resolution and default subregion derivation through allocation, primitive execution, clipping, release registration, current-input advancement, and named `result`/`resultRegions` publication. The publication point is intentionally after successful primitive execution and clipping; failed primitives return before replacing `current` or publishing a partial named result. Successful outputs are retained in the invocation release stack, while named result surfaces remain valid through all later primitives and are released in reverse order at invocation exit. Explicit empty named-result regions remain distinguishable from missing names, and `feTile` resolves named input regions separately from the pixel input. Paired temporary allocations in the audited multi-input primitives release the first reservation when the second fails. No concrete publication-order or accounting defect was identified; no speculative regression was added. Runtime validation remains pending.
- Next: review SVG Filter input validation and execution consistency for all primitive families (especially feMerge children, feTile named inputs, and feImage internal references), then compare primitive subregion semantics against SVG 1.1 requirements. Keep Phase C acceptance blocked on local Go test/vet execution and independent renderer comparison.


- C3 Filter input-validation/execution consistency audit: reviewed the preflight primitive validation and runtime dispatch for `feMerge`, `feTile`, and `feImage`. `feMerge` rejects unsupported child elements, nested child elements, empty merge lists, excessive node counts, and unresolved named inputs before execution; runtime repeats structural checks and only publishes the merged surface after all nodes succeed. `feTile` resolves its pixel input through the common lookup path and separately selects the corresponding named-result subregion for tiling. `feImage` validates data-URI metadata before region short-circuiting, fully decodes data payloads on the empty-region path, checks internal fragment existence, and runs reference-cycle/depth validation before rendering. No distinct validation/execution mismatch was established in this pass; no speculative test was added. Runtime validation remains pending.
- Next: audit Filter primitive subregion behavior against SVG 1.1 semantics, focusing on default subregions for multi-input primitives, explicit x/y/width/height resolution under objectBoundingBox and userSpaceOnUse, and named-result region propagation through `feTile` and `feMerge`. Add targeted tests only for concrete semantic gaps; keep Phase C acceptance blocked on local Go test/vet execution and independent renderer comparison.


- C3 Filter primitive subregion semantics audit: traced default input-region derivation for single-input, multi-input, standard-source, input-independent, `feTile`, and `feMerge` primitives; explicit partial x/y/width/height inheritance; normalized `objectBoundingBox` coordinates; viewport-relative `userSpaceOnUse` percentages; inverse mapping of input bounds through target transforms; and clipping before integer conversion. Reviewed the existing focused test suite for named-result unions, empty named results, `feMerge` input unions, `feTile` phase and transparent gaps, partial explicit attributes, object-box defaults, viewport percentages, rotation, skew, and rendered pixel boundaries. The implementation and existing regressions cover these paths; this pass found no concrete semantic discrepancy and did not add duplicate tests. Runtime Go validation and independent renderer comparison remain pending.
- Next: audit numeric safety at the Filter region boundary, including fractional transformed bounds, extreme finite coordinates, degenerate transforms, and integer conversion/clipping invariants. Then review the remaining Phase C acceptance checklist and define a bounded completion plan; do not mark Phase C accepted until local Go tests/vet and independent SVG renderer comparison are completed.


- C3 Filter region numeric-safety audit: reviewed explicit primitive number parsing (including percentage syntax), finite checks for derived right/bottom coordinates, finite affine composition and transformed-corner checks, inverse mapping of all four input-region corners, degenerate/non-invertible transform handling, and the order of floating-point clipping versus floor/ceil conversion. The primitive region is intersected with the viewport before integer conversion; the filter region is likewise bounded by the viewport, and transformed primitive bounds are clipped against that bounded integer rectangle before outward rounding. Empty/default regions short-circuit without unbounded conversion. Existing regressions cover transform composition overflow, x+width overflow, extreme inverse mapping, non-invertible transforms, invalid render recovery, and large off-canvas clipping. No concrete overflow or conversion defect was found in this source pass; no duplicate test was added. Local Go tests and independent renderer validation remain outstanding.
- Next: perform a final Phase C scope/acceptance inventory against `docs/ENABLE_BACKGROUND_ACCEPTANCE.md` and the Filter implementation. Separate completed source-level work from externally unverified behavior, list any remaining implementation gaps (if any), and write a bounded Phase C exit plan with exact local test/vet and independent-renderer tasks. Do not start a broad new feature until that inventory identifies a concrete requirement gap; do not mark Phase C accepted while runtime validation is unavailable.


- C3 / Phase C bounded exit inventory: reviewed the Background acceptance matrix and current implementation evidence across scope lifecycle, transactional backdrop publication, painter order/opacity, transformed fractional regions, BackgroundImage/BackgroundAlpha Filter integration, nested feImage/Mask/ClipPath interactions, and shared-budget failure cleanup. No concrete source-level feature gap was identified in this inventory. Added a bounded exit plan to docs/ENABLE_BACKGROUND_ACCEPTANCE.md with explicit focused-test, full-suite, vet, race, and named independent-renderer comparison gates. All runtime and renderer gates remain blocked/unverified; Phase C remains OPEN. Next: establish a usable checkout and Go toolchain at a recorded main commit, execute the documented gates, and fix only reproducible discrepancies before updating acceptance status.


- Phase C validation environment probe: confirmed go.mod requires Go 1.27.0 and the checked-in Actions workflow uses go-version-file. The available local container only has Go 1.23.2; a shallow main clone also failed because github.com DNS/network access is unavailable. No project Go tests, vet, or race command was run. Recorded the exact blocker in docs/ENABLE_BACKGROUND_ACCEPTANCE.md. Next: resume execution gates when a compatible Go 1.27.0 checkout environment is available; do not downgrade go.mod or change CI to accommodate this container.


- SVG XML namespace parsing fix: `encoding/xml` exposes a prefixed attribute's namespace URI in `Name.Space`, while the previous parser keyed every attribute only by `Name.Local`. Consequently `xlink:href` collided with `href` and legacy XLink references could be lost or override SVG 2 `href` depending on attribute order. `parseSVG` now preserves the XLink href under a distinct `xlink:href` key. Added parser coverage for both attributes and rendered Pattern regressions for XLink-only fallback and SVG 2 precedence. Commit: `14bbb649de02920d58c66969f3ff7105c71ac934`. Tests have **not** been executed: the available local Go 1.23.2 remains below the declared Go 1.27.0 toolchain and no checkout is available. Next: continue auditing namespace-sensitive reference handling and run the new focused tests once the compatible environment is available.

- XML attribute namespace isolation: the parser previously keyed most attributes only by local name, allowing a foreign namespace attribute such as `foreign:href` to collide with an unqualified SVG `href`. Namespaced attributes are now keyed by expanded namespace name, while the XLink namespace's `href` is normalized to the legacy `xlink:href` fallback key. Added regression coverage for foreign-namespace collision, both attribute orders, and alternate prefixes bound to the XLink namespace. Commits: `4a551c1b3d0cf2d6309f1b9ded2d1bd0f3536307` and `c816517ab510eed7c43e4433cd442ed512e897ce`. Runtime validation remains pending because the available environment has Go 1.23.2 while `go.mod` requires Go 1.27.0. Next: audit namespace-sensitive element/reference parsing (including namespaced element names and the SVG namespace boundary), then continue Phase C validation when a compatible Go environment is available.

- XML element namespace boundary: SVG elements in the SVG namespace (or legacy no-namespace documents) retain their supported local names. Elements in unrelated namespaces now retain an expanded-name marker and therefore cannot masquerade as supported SVG elements such as `rect`; a foreign-namespace root is rejected. Added regressions for foreign child elements, explicit prefixed SVG elements, and foreign roots. Commits: `553121bd48a18c8c8433c83b0629cecc56389838` and `d90ec3221cc0a0912f6ea65c5027fe2dd455661c`. Runtime validation remains pending the compatible Go 1.27.0 environment. Next: inspect namespace interactions in local references and ensure parser behavior remains consistent for SVG namespace, no-namespace, and foreign content before returning to Phase C validation.

- SVG `use` reference namespace audit: both rendering and geometry-bound traversal resolve unqualified SVG 2 `href` first and fall back to the normalized XLink namespace key. Added focused rendering regressions proving that an alternate prefix bound to the XLink namespace works, a foreign `href` cannot override an SVG `href`, and a foreign `href` alone cannot resolve a local reference. Commit: `97ad16c7a3caeb2ec2625cbd0f6c69bb837b7303`. Tests remain unexecuted because the available Go toolchain is older than the module's Go 1.27.0 requirement. Next: audit Pattern and Gradient inheritance reference handling for the same namespace precedence/fallback rules, then return to the Phase C validation gates.

- Paint-server reference namespace audit: inspected `gradient.go` and `pattern.go`. Both resolvers already prefer an explicitly present SVG 2 `href` and fall back to the parser-normalized XLink `href` only when the SVG 2 attribute is absent. Added regressions for alternate-prefix XLink inheritance, foreign-namespace `href` not overriding SVG 2 references, and foreign `href` alone not supplying inheritance, covering gradients and patterns. Commits: `37483411a16e8851b18901e8555a364b709c416a`, `e0496abda60a94b77aaa7a1c5f2cb362f51d24ee`, and `b8d92ac0e505b04b3f9277aa150494fc58a41d78`. No implementation change was needed in the paint-server resolvers. Tests remain unexecuted because the available Go toolchain does not satisfy the Go 1.27.0 module requirement. Next: inspect remaining href consumers (markers and image/use references), then return to the Phase C exit validation gates.

- Remaining reference-consumer audit: inspected `image_element.go` and all `href` resolution sites in `filter.go` (feImage validation, empty-region validation, and execution). Each uses the same SVG 2 `href`-first, normalized XLink-fallback behavior; no additional implementation defect was found. Marker rendering has no direct `href` lookup in `marker.go`. The namespace regression suite now exercises use, gradient, and pattern reference paths. Phase C remains OPEN pending compatible-toolchain runtime checks and independent-renderer comparison; do not treat source inspection as acceptance.

- Image reference namespace integration: added SVG-level pixel regressions for `image` and `feImage`. They verify that an alternate prefix bound to the XLink namespace continues to resolve, and that a foreign-namespace `href` cannot replace an explicit SVG 2 `href`. This closes the remaining image/feImage reference namespace test gap identified in the source audit. Commits: `d96753759cae97627845e1bd64a27885d65b5767` and `708b43eab380f77a368e40a81addfc4a57c4a07d`. Runtime tests remain pending a Go 1.27.0 toolchain; no test-pass claim is made.

- Default-namespace reset boundary: corrected XML element classification so an SVG-namespace document no longer treats descendants that explicitly leave the SVG namespace with `xmlns=""` as SVG elements. Such descendants retain an empty-namespace expanded-name marker and cannot masquerade as supported SVG elements. Explicitly prefixed SVG descendants remain recognized, and legacy documents whose root has no namespace retain their existing compatibility behavior. Added parser-level and render-level regressions. Commits: `cdb93ea3302c1a5a5a4bf1d74acab8c74719f0bf` and `d96028c989ad834747e7b2438ca29c55b0ccbe12`. Runtime validation remains pending the Go 1.27.0 toolchain; Phase C remains OPEN.

- XML document boundary validation: `parseSVG` now rejects non-whitespace character data outside the document element rather than silently discarding it. Regression coverage checks text before/after the root and multiple-root input, while preserving legal XML comments, processing instructions, and CDATA inside the root. Commits: `0a399ae392c7147a76a0d249e688d4aff18ef68a`, `2e0f8d0bcf0bae3691f1724d432b42550c784be9`, and `dae9239760c8f7ecdf5f3a6f9c9285cb15d078cd`. Runtime validation remains pending a Go 1.27.0 toolchain; Phase C remains OPEN.

- XML structural-limit boundaries: added exact limit and limit+1 parser regressions for maximum element nesting depth, total element count, and attributes per element. The tests assert that the configured maxima are accepted and the first value above each maximum returns `ErrDocumentTooComplex`. Commits: `e948fe57942d9f8a003129dd8d4be0c7a6d0dfbf` and `cc29ae10b7f964c6bba66e81aac42061f8e99d7d`. Tests have not been executed locally because the available Go toolchain does not meet the module's Go 1.27.0 requirement; Phase C remains OPEN.

- XML attribute and namespace declaration validation: `parseSVG` now rejects duplicate expanded-name attributes, duplicate namespace declarations, invalid reserved `xml`/`xmlns` bindings, empty prefixed namespace bindings, and namespace URIs reserved for XML infrastructure when bound to other prefixes. It also tracks inherited namespace scopes and rejects unresolved element/attribute prefixes. Added regressions for malformed declarations, duplicate attributes, undeclared prefixes, and valid inherited bindings. Commits: `d0142600b904d1a7d4f5aacede12c329d9269d95`, `c129c07f27db6f615e6958e3f526c64a20f0e491`, `a2cb1e798164f14d1ee0eb10573b4f6433d70874`, and `f568c226a5172bf2015620ec1166ce2007cdb1d3`. Runtime tests remain pending Go 1.27.0; Phase C remains OPEN.

- Reserved namespace URI boundary coverage: added regressions proving that the XML and XMLNS reserved namespace URIs are rejected when declared as the default namespace, in addition to the existing prefixed-binding checks. The XML parser audit remains active; runtime validation still requires Go 1.27.0, and Phase C remains OPEN.

- XML document integrity regressions: added `xml_document_integrity_test.go` covering explicit UTF-8 declaration acceptance, unsupported ISO-8859-1 declaration rejection when no charset decoder is configured, truncated root/child input, mismatched end tags, and incomplete closing markup. This records the parser's current fail-closed encoding policy; Go runtime validation remains pending the required Go 1.27.0 toolchain. Phase C remains OPEN.

- Raw XML namespace-prefix resolution: replaced namespace-URI-presence heuristics with `Decoder.RawToken()` and explicit lexical-prefix lookup. Element names use the in-scope default namespace; unprefixed attributes remain unnamespaced; prefixed attributes/elements must resolve the exact declared prefix; expanded-name duplicate attribute checks remain in force. Closing tags are checked against the original lexical QName as required by XML well-formedness. Added regression coverage for the URI/prefix collision (`xmlns:q="p"` with undeclared `p:rect`), declared/inherited prefixes, undeclared attribute prefixes, and mismatched closing prefixes. Runtime validation is still pending Go 1.27.0; Phase C remains OPEN.

- XML namespace-scope restoration regression: added `xml_namespace_scope_test.go` to verify that a nested prefix rebinding affects only its subtree, that namespaced attributes resolve against the same local binding, and that the outer prefix binding is restored for following siblings. A paired default-namespace case verifies that `xmlns=""` applies only within the nested subtree and that the SVG default namespace is restored afterward. This is source-level regression coverage; runtime execution remains pending a Go 1.27.0 environment. Next: continue the XML namespace conformance audit with a focus on reserved-prefix rebinding and lexical end-tag behavior, then resume the documented Phase C exit validation when a compatible checkout/toolchain is available.

- XML expanded-attribute alias regression: added `xml_expanded_attribute_alias_test.go`. It verifies that two different prefixes bound to the same namespace URI cannot be used to create duplicate attributes with the same expanded name, and that an unqualified attribute remains distinct from a namespaced attribute with the same local name. This exercises the existing expanded-name validation and storage boundary; runtime execution remains pending Go 1.27.0.

- XML default-namespace attribute boundary: extended `xml_expanded_attribute_alias_test.go` to prove that a default namespace applies to unprefixed element names but never to unprefixed attributes. The fixture places unqualified `id` and a prefixed attribute bound to the same SVG namespace on one element and checks that both remain distinct in the parsed attribute map. Runtime validation remains pending Go 1.27.0.

- XML reserved-prefix scope regressions: added `xml_namespace_reserved_scope_test.go`. It checks that nested declarations cannot rebind or undeclare the reserved `xml` prefix, cannot declare `xmlns`, and cannot assign the reserved XML/XMLNS namespace URIs to another prefix or the default namespace. It also verifies that the required `xml` prefix binding remains valid when repeated in a nested scope. This is source-level coverage; execution remains pending Go 1.27.0. Next: finish the lexical end-tag conformance matrix (including prefix aliases that resolve to the same URI), then resume Phase C's documented local validation and independent-renderer gates when a compatible environment is available.

- Implicit XML namespace binding regression: extended `xml_namespace_reserved_scope_test.go` to verify that the predefined `xml` prefix is available without an explicit `xmlns:xml` declaration, including on nested elements. Runtime validation remains pending Go 1.27.0.

- XML lexical end-tag matching matrix: extended `xml_raw_namespace_prefix_test.go` to distinguish lexical QName matching from expanded-name equivalence. Cases cover exact prefix/local-name match, alias prefixes mapped to the same namespace URI, different namespace URI, different local name, default namespace names, and prefixed/unprefixed mismatches. The parser must accept only the exact lexical QName used by the corresponding start tag. Source-level regression coverage; execution remains pending Go 1.27.0.

- XML QName validation matrix: added regressions for malformed element and attribute qualified names (leading/trailing/multiple colons and invalid name characters), plus positive cases for valid unprefixed, prefixed, and Unicode XML names. These tests exercise the XML tokenizer/parser boundary; runtime execution is still pending a Go 1.27.0 environment.

- XML markup/document boundary regressions: added positive cases for comments, CDATA, and processing instructions before/inside/after the SVG root; negative cases for malformed or unterminated comments/CDATA, CDATA outside the document element, trailing non-whitespace text, and multiple roots. Added explicit rejection cases for internal, external, and public DOCTYPE declarations. The parser's current policy remains to reject all DOCTYPE declarations; runtime validation awaits Go 1.27.0.

- XML declaration boundary hardening: added regression coverage for a declaration at document start, valid xml-stylesheet processing instructions, declarations after comments or other processing instructions, declarations inside the root, duplicate declarations, and case-insensitive reserved `xml` processing-instruction targets. The parser now rejects reserved XML declaration targets unless the exact lowercase declaration appears before every other XML token. Execution remains pending a Go 1.27.0 toolchain.

- XML declaration grammar hardening: validates the declaration's required version 1.0 field, optional encoding-name syntax, and optional standalone yes/no field in the required order; malformed, duplicate, unsupported-version, and invalid standalone declarations are covered by regression cases. This supplements the document-position and reserved-target checks. Runtime verification remains pending Go 1.27.0.

- Processing-instruction target audit: added regression cases for valid hyphenated, colon-containing, and Unicode PI targets, plus invalid initial characters, empty targets, and unterminated instructions. These cases exercise the XML tokenizer's PI-name and termination checks; runtime verification remains pending the required Go 1.27.0 toolchain.

- XML document boundary matrix: added positive combinations of leading/trailing whitespace, comments, and processing instructions around the single SVG root, plus negative cases for non-whitespace character data before, after, or between document-level markup and the root. Existing parser handling already rejects non-whitespace character data outside the root; this change locks the boundary behavior with regression coverage. Runtime verification remains pending Go 1.27.0.

- UTF-8 input boundary matrix: added byte-level regressions for uppercase/lowercase UTF-8 declarations, a UTF-8 BOM, invalid UTF-8 bytes, and a non-UTF-8 declaration. This documents the parser's UTF-8-only input policy and protects the byte-decoding boundary; runtime verification remains pending Go 1.27.0.

- XML BOM and root-presence audit: `parseSVG` now consumes an optional UTF-8 BOM only at the byte-stream start before passing input to `encoding/xml`. Regression cases cover BOM before a root and before an XML declaration, as well as empty, whitespace-only, comment-only, PI-only, declaration-only, and BOM-only inputs that must fail because no SVG document element exists. Runtime verification remains pending Go 1.27.0.

- XML document-boundary whitespace correction: the parser previously used Go's broad Unicode-aware `strings.TrimSpace` when checking character data outside the document element. XML permits only U+0020, U+0009, U+000D, and U+000A there, so non-breaking space, em space, and next-line characters could be silently accepted as document whitespace. Added `isXMLWhitespace` with the exact XML whitespace set and regression cases before and after the root. Commits: `9c7f1985d7cb343de9f3382be9df9cdc24d7b4ee` and `d80caf470308e77e98caad01c7548c4dde58c3e6`. Runtime validation remains pending a Go 1.27.0 environment; do not treat this source-level change as test-verified. Next: continue the XML document/token conformance audit for character validity and declaration/encoding edge cases, then return to the Phase C exit gates. Phase C remains OPEN.

- XML 1.0 character validity audit: added `isValidXML10String` using the XML 1.0 Fifth Edition `Char` production and applied it to element/attribute names and values, character data, comments, processing-instruction targets/data, and directives. Added negative coverage for forbidden C0 controls in each token category and positive coverage for XML-permitted tab/LF/CR and non-ASCII characters in the legal ranges. Important distinction: U+0085 and U+007F are legal XML 1.0 characters even though they are not XML document-boundary whitespace; regression coverage keeps character validity separate from the four-character `S` production. Commits: `22492c75380e9fa4e28f32c2ebdca169fbd24bb1`, `1c2621bbc5ba1163c3c4abb08c6f00137e4ef868`, and `ebbacd13695ce285b1c0abe1d9ca9eb1b412e32a`. Runtime validation remains pending Go 1.27.0; Phase C remains OPEN.

- XML entity and character-reference boundary matrix: extended `xml_document_integrity_test.go` with positive coverage for the five predefined XML entities and decimal/hexadecimal numeric references in attributes, asserting their decoded values. Added negative cases for unknown and unterminated named entities, empty/malformed decimal and hexadecimal references, zero, XML 1.0-forbidden control characters, surrogate code points, and values beyond Unicode's maximum. This locks down the parser's fail-closed behavior at the `encoding/xml.RawToken` entity-decoding boundary; runtime execution remains pending Go 1.27.0. Commits: `0562662680f2a134c9d34f02d32a74983a2e66aa` and `4a1c2a9ccc17ce2ac0e36ba11fbc0e59308a9f1a`. Phase C remains OPEN.
- Namespace scope regression and parser fuzz baseline: added tests proving that an empty default namespace declaration resets only the nested subtree and that the parent SVG namespace resumes for following siblings. Added explicit rejection coverage for the two reserved XML namespace URIs as default namespace names. Added a standard-library Go fuzz target seeded with valid SVG, namespace use, entity references, malformed nesting, unknown entities, unterminated markup, DOCTYPE, forbidden controls, and empty input; any successful parse must return a non-nil `svg` root. Commits: `b201a32fa2c14a5e0f10695d5098d37bbc829cd7` and `35f2ca6ca99dfe11a2ee255f8198e4ab1d02c6b0`. Fuzz execution and regular tests still require Go 1.27.0; Phase C remains OPEN.
- XML qualified-name lexical validation: added an XML 1.0 Fifth Edition NCName validator and applied it to element prefixes/local names, attribute prefixes/local names, and closing element names before namespace resolution. The validator excludes colons from NCName components, enforces valid start characters, and supports the specified Unicode ranges. Added positive cases for ASCII and Unicode names and negative cases for multiple colons, digit-leading components, and invalid punctuation. Commits: `cb2a6d7e99370cd56b3aa95d532fd6ccb31b5a22`, `8fdfa024d78a0586fed34fc478305f41f19f0d46`, and `062986c026947e198bb8bdd196f2fe8b0aefa726`. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.
- XML attribute whitespace preservation and structural fuzz seeds: removed the parser's blanket `strings.TrimSpace` from attribute storage because it silently discarded leading/trailing XML whitespace and unrelated Unicode whitespace from every attribute. Added regression tests covering literal tabs, CRLF normalization performed by `encoding/xml`, numeric references for tab/LF/CR, NBSP, and whitespace-only values. Extended `FuzzParseSVG` seeds to include documents exceeding the configured element-depth and per-element attribute-count limits. The standard-library decoder's token normalization is preserved as-is; this change avoids applying an additional lossy application-level trim. Commits: `c991528fb3349c722124aaecdb6ba52c7998378f`, `75bd0f1292991c40f71d995281e80692fa8fd856`, and `4097f96263d52edabf8c33a61f9c4b7d2be2dbe5`. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.
- Structural-limit enforcement order and boundary matrix: moved element-depth, per-element attribute-count, and total-element-count checks to the beginning of `xml.StartElement` handling, before namespace-scope cloning, attribute resolution, and node-map allocation. Added exact-limit acceptance and one-over-limit rejection tests for all three guards, including the 100,000-element document boundary. This reduces avoidable work on structurally excessive input and locks down the inclusive limits. Commits: `637083cb190dc8cb1f43551ef03e16f982879fae` and `642aafef4103b9ce7433bfa2b4da5ee0f1e59eb0`. Runtime tests remain pending Go 1.27.0; Phase C remains OPEN.
- XML structural-limit preflight and markup-boundary coverage: structural guards now run immediately on each start-element token, before namespace-scope cloning and per-node attribute-map creation. Added inclusive boundary tests for depth 256, 256 attributes per element, and 100,000 total elements, with one-over-limit rejection cases. Added XML comment/CDATA validity tests and declaration-placement/casing regression cases to exercise the decoder boundary. Commits: `637083cb190dc8cb1f43551ef03e16f982879fae`, `642aafef4103b9ce7433bfa2b4da5ee0f1e59eb0`, and `a17312c5d450f00d87426152a5b13c4353e3283d`. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.
- Namespace expanded-name and prefix-scope regression matrix: added rejection coverage for duplicate attributes that use different prefixes bound to the same namespace URI; positive coverage for same-local-name attributes in distinct namespaces; a check that the default namespace does not qualify unprefixed attributes; and nested prefix shadowing with sibling scope restoration. The default-namespace attribute test uses the SVG namespace on the document root so it exercises attribute semantics without failing the SVG root-name requirement. Commits: `6b5eb170777aa265166c7f52e974b2e7644247d1`, `bcbd54309d2d3da91383f9f376517e0a87545f8e`, and `44b9bf226c4dc4518c6422f5da09010a4d79779f`. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.
- Namespace declaration isolation in the SVG node tree: namespace declarations were used to construct namespace scopes but were also copied into each node's ordinary attribute map. The parser now filters both default `xmlns` and prefixed `xmlns:*` declarations while building SVG attributes. Added a regression test proving declarations do not leak into render attributes and that `xml:lang` remains available under its resolved XML namespace URI. Commits: `d0fba17bf5142638549387e98ef0324388052f93` and `0c0f0a1770d042e08bd5b3b491726f42a48de379`. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.
- XML space/language attribute preservation: added a per-element regression proving `xml:space="preserve"` and `xml:space="default"` remain stored under the expanded XML namespace name, `xml:lang` values are retained, and the parser does not synthesize inherited values onto descendants or siblings. This deliberately tests parser preservation only; inherited whitespace behavior remains part of the future Text layout phase because text rendering is not yet implemented. Commit: `4e82afc402e17e696b35b8706ebff105b30fcd44`. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- XML Base attribute preservation: added a parser regression proving `xml:base` is retained under its expanded XML namespace name on the element where it is declared, while descendants and siblings do not receive synthesized copies. This locks down parser preservation only; URI base resolution and external resource loading remain outside the current parser/rendering contract. Runtime verification remains pending a Go 1.27.0 toolchain; Phase C remains OPEN.

- XML namespace-prefix alias coverage: added a parser regression binding an alternate prefix to the reserved XML namespace URI and verifying that `xml:base`, `xml:lang`, and `xml:space` semantics are represented by expanded namespace names rather than their lexical prefix spellings. The test also checks that lexical `meta:*` keys are not retained. This remains parser-level namespace resolution; it does not implement `xml:base` URI resolution or inherited text behavior. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- Reserved XML attribute duplicate-alias boundary: added a regression proving `xml:base` and an alternate-prefix attribute bound to the same XML namespace/local name are rejected as duplicate expanded-name attributes. This complements the generic namespace-alias duplicate test with the reserved XML namespace used by `xml:base`/`xml:lang`/`xml:space`. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- XML namespace attributes on foreign elements: added parser coverage for `xml:base`, `xml:lang`, and `xml:space` on an element in a non-SVG namespace nested under an SVG root. The regression verifies the foreign element retains its expanded element name and all three attributes under the XML namespace expanded names. This protects XML namespace processing independently of SVG vocabulary recognition; it does not imply rendering support for foreign elements. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- Default namespace reset boundary: added a regression for `xmlns=""` beneath an SVG default namespace. The test verifies subsequent unprefixed elements become unqualified while `xml:lang` remains in the reserved XML namespace; resetting the default element namespace must not affect prefixed XML attribute namespace expansion. This is parser namespace conformance only and does not add foreign-element rendering behavior. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- XLink prefix-shadowing boundary: added a parser regression where a prefix bound to the XLink namespace at the SVG root is rebound to a foreign namespace inside a nested group, then restored for a following sibling. The nested foreign `href` must remain a namespace-expanded foreign attribute and must not alias `xlink:href`; the sibling's restored XLink `href` must retain the legacy `xlink:href` key. This protects namespace-scope restoration at the SVG reference-attribute boundary without claiming end-to-end reference resolution. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- Coexisting SVG 2 and XLink reference attributes: added parser coverage for a `<use>` element carrying both unqualified `href` and a prefixed attribute bound to the XLink namespace. The test verifies both values survive independently (`href` and normalized `xlink:href`) and that the parser does not collapse the two attributes into one slot. This locks down the parser input required by the renderer's SVG 2-first, XLink-fallback lookup; it does not itself assert rendered output or external URI loading. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- End-to-end `<use>` reference precedence: added render-level cases proving a non-empty SVG 2 `href` wins when both `href` and `xlink:href` are present, an empty SVG 2 `href` falls back to XLink, and a non-empty but unresolved SVG 2 target does not silently fall back to the XLink target. These exercise the consumer behavior in addition to the parser's separate-attribute preservation test. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- `<use>` reference-depth boundary: added generated-chain render tests at exactly `maxSVGReferenceDepth` and one reference beyond it. The exact-limit chain must render successfully; the over-limit chain must return `ErrDocumentTooComplex`. This makes the inclusive boundary and the public error contract explicit without relying on cyclic-reference termination. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- Shared `<use>` target across sibling instances: added a render regression that instantiates the same referenced element twice at separate positions in sibling `<use>` nodes. Both instances must render while the gap/outside remains transparent. This verifies the active-reference stack is scoped to the current recursion path rather than incorrectly treating a previously completed sibling reference as a cycle. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- `<use>` reference-stack entry ordering: transform composition and finite-value validation now complete before the target ID is marked active. A rejected transform therefore cannot leave a stale active-reference entry, and the ID remains active for the full recursive target render where cycle detection needs it. Runtime verification remains pending Go 1.27.0; Phase C remains OPEN.

- XML directive fail-closed boundary: parseSVG now rejects every xml.Directive token. The parser intentionally does not process DTDs, and accepting arbitrary unknown declarations exposed a gap because encoding/xml RawToken can surface them as directive tokens. Added regressions for an unknown declaration before the root, after the root, and an element declaration. This preserves the existing no-DTD policy and rejects unsupported document syntax consistently. Local Go tests/vet and independent renderer checks remain pending; Phase C remains OPEN.

- XML parser fuzz corpus refresh: expanded the existing `FuzzParseSVG` seed corpus with unsupported generic directives, element declarations, invalid rebinding of the reserved `xml` prefix, misuse of the reserved XMLNS namespace URI, and mixed-case reserved XML processing-instruction targets. These seeds connect the newly hardened directive boundary and the existing namespace/declaration invariants to the parser's fuzz entry point. The fuzz target is retained as a general no-panic and successful-root invariant; runtime fuzzing remains pending the supported Go toolchain, and Phase C remains OPEN.

- Namespace-scope fuzz corpus expansion: added seeds for undeclared element/attribute prefixes, forbidden prefixed namespace undeclaration, expanded-name duplicate attributes through two aliases, legal default-namespace undeclaration, and nested prefix rebinding. These inputs exercise both rejection and valid scope restoration paths in the existing `RawToken` namespace resolver. Runtime fuzzing and Go test execution remain pending the supported toolchain; Phase C remains OPEN.

- Namespace identity at render time: added a pixel-level regression that mixes foreign-namespace elements and SVG elements expressed through a prefix, then rebinds that prefix inside a nested group. The foreign `rect` nodes must not masquerade as SVG shapes, SVG-prefixed shapes must render, and the outer SVG prefix binding must be restored after the nested foreign scope closes. This bridges parser namespace-scope correctness to observable renderer output. Runtime test execution remains pending the supported Go toolchain; Phase C remains OPEN.

- Shared filter resource isolation: added a pixel-level regression applying one shared filter definition to two distinct source elements with different colors and positions. It verifies each invocation receives only its own SourceGraphic, the expected transformed output retains the correct color, and unfiltered source pixels do not leak into the final image. This specifically guards against accidental caching or reuse of per-element filter intermediates. Runtime execution remains pending the supported Go toolchain; Phase C remains OPEN.

- Shared Pattern target isolation: added a pixel-level regression that applies one `userSpaceOnUse` Pattern definition to two separated target rectangles. It checks that both targets receive the intended tile content, transparent portions of each tile remain transparent, and rendering one target does not leak pixels into the gap or the other target's surrounding area. Runtime execution remains pending the supported Go toolchain; Phase C remains OPEN.

- Shared ClipPath target-bounds isolation: added a pixel-level regression that reuses one `objectBoundingBox` ClipPath across differently sized targets with distinct fill colors. It verifies that each invocation maps the normalized clip geometry against its own target bounds, preserves the correct target color inside the clipped half, and leaves each target's clipped half transparent. This covers per-target geometry isolation for a shared clipping resource; it does not claim Mask coverage. Runtime execution remains pending the supported Go toolchain; Phase C remains OPEN.

- Shared Mask target-bounds isolation: added a pixel-level regression that reuses one alpha Mask with `maskContentUnits="objectBoundingBox"` across differently sized targets with distinct fill colors. It verifies that normalized mask content maps independently to each target's geometry, each target retains its own color in the visible half, and the masked half plus the inter-target gap remain transparent. This is an end-to-end shared-resource regression; runtime execution remains pending the supported Go toolchain and Phase C remains OPEN.

- Shared Mask isolation across `<use>` instances: added a pixel-level integration regression that instantiates one masked definition twice at separate positions. The shared alpha Mask uses `maskContentUnits="objectBoundingBox"`; assertions verify that both instances independently render the visible half, their masked halves stay transparent, and neither instance paints into the gap or beyond its own bounds. This specifically exercises Mask target geometry through the `<use>` reference transform. Runtime execution remains pending the supported Go toolchain; Phase C remains OPEN.

- Filter + Mask composition through shared `<use>` instances: added an end-to-end pixel regression where one referenced rectangle carries both an object-bounding-box alpha Mask and a user-space Filter with an offset primitive, then is instantiated twice at separate positions. Assertions check that filter output is present inside each instance's masked region, the masked halves remain transparent, and no pixels leak between or beyond instances. This covers the existing nested effect path and per-instance transform isolation; runtime execution remains pending the supported Go toolchain and Phase C remains OPEN.

- Filter + Mask + ClipPath composition through shared `<use>` instances: added an end-to-end pixel regression where a single referenced rectangle combines an object-bounding-box alpha Mask, an object-bounding-box ClipPath, and a user-space offset Filter, then is instantiated twice. The assertions cover retained red pixels in each instance, transparent clipped/masked portions, and the inter-instance gap/outside area. This extends the two-effect composition case; runtime execution and independent renderer comparison remain pending, and Phase C remains OPEN.

- Nested `<use>` composition with Filter + Mask + ClipPath: added a pixel-level regression where an outer `<use>` instantiates a referenced group containing an inner `<use>` of a shape that combines an object-bounding-box alpha Mask, an object-bounding-box ClipPath, and a user-space offset Filter. Two outer instances verify transform/reference composition, retained interior pixels, transparent masked/clipped regions, and no inter-instance leakage. This is regression inventory only until executed locally and compared with a reference renderer; Phase C remains OPEN.

- Nested `<use>` effect composition with Group opacity: added a pixel-level regression combining an outer `<use>`, a referenced Group with 0.5 opacity, an inner `<use>`, and a target with 0.5 opacity plus Filter, alpha Mask, and ClipPath. The test checks the composed red pixel alpha is approximately 64 (the two opacity factors applied once each), and checks masked/clipped/outside pixels remain transparent. Runtime execution and reference-renderer comparison remain pending; Phase C remains OPEN.

- Nested `<use>` effects under non-uniform scaling: added a pixel-level regression applying `translate(5 2) scale(2 1)` to an outer `<use>` whose referenced Group contains an inner `<use>` of a Filter + object-bounding-box alpha Mask + object-bounding-box ClipPath target. Assertions verify the normalized mask/clip retain the transformed target's left half and that the right half and outside pixels remain transparent. Runtime execution and reference-renderer comparison remain pending; Phase C remains OPEN.

- Nested `<use>` effects under rotation: added a pixel-level regression applying `translate(20 2) rotate(90)` to an outer `<use>` whose referenced Group contains an inner `<use>` of a Filter + object-bounding-box alpha Mask + object-bounding-box ClipPath target. It checks that the target's local left half rotates into the upper half of the device-space footprint, while the opposite half and outside samples remain transparent. Runtime execution and reference-renderer comparison remain pending; Phase C remains OPEN.

- Nested `<use>` effects under shear transforms: added separate `skewX(45)` and `skewY(45)` pixel regressions. Both fixtures route an outer `<use>` through a referenced Group to an inner `<use>` target carrying an identity Filter, object-bounding-box alpha Mask, and object-bounding-box ClipPath. Samples verify the transformed local left half remains painted and the sheared-away half/outside region remains transparent. Runtime execution and reference-renderer comparison remain pending; Phase C remains OPEN.

- Mixed transform composition through nested `<use>`: added pixel regressions combining translate, rotate, non-uniform scale, and skew in a single transform list while the referenced target carries Filter + object-bounding-box alpha Mask + object-bounding-box ClipPath. Assertions sample transformed visible portions and masked/clipped or exterior regions. Runtime execution and independent reference-renderer comparison remain pending; Phase C remains OPEN.

- Multi-level Group opacity through nested `<use>`: added a pixel regression with three nested referenced Groups, each at 0.5 opacity, surrounding a target at 0.5 opacity with Filter + object-bounding-box alpha Mask + object-bounding-box ClipPath. The retained red pixel is expected to have alpha approximately 16, proving the four opacity factors compose once each; masked, clipped, and exterior samples remain transparent. Runtime execution and independent reference-renderer comparison remain pending; Phase C remains OPEN.

- Overlapping nested `<use>` instances with independent opacity: added a pixel regression that draws the same referenced Group twice at overlapping positions with distinct instance opacity values (0.5 and 0.25). The target shares an identity Filter, object-bounding-box alpha Mask, and object-bounding-box ClipPath. Assertions distinguish first-only, overlap (source-over alpha approximately 0.625), and second-only pixels, while checking masked/clipped/outside pixels remain transparent. Runtime execution and independent reference-renderer comparison remain pending; Phase C remains OPEN.

- Distinct Filter parameters across nested `<use>` instances: added a pixel regression with two referenced Groups whose targets share the same object-bounding-box alpha Mask and ClipPath but use separate user-space Filters (`feOffset` +2 and -2). The test checks each shifted instance retains its own expected color and that unshifted, masked/clipped, gap, and exterior samples remain transparent, guarding against stale or cross-instance Filter state. Runtime execution and independent reference-renderer comparison remain pending; Phase C remains OPEN.

- Shared Filter source isolation through nested `<use>`: added a pixel-level regression that instantiates the same nested referenced Group twice with different inherited fill colors while both instances use one shared user-space `feOffset` Filter. The expected shifted pixels retain their respective red/blue SourceGraphic colors; original unfiltered positions, gaps, and exterior samples remain transparent. This complements the direct shared-Filter test by exercising nested reference transforms and inherited instance styles. Runtime execution and independent reference-renderer comparison remain pending; Phase C remains OPEN.

- Overlapping nested `<use>` instances with a shared Filter: added a pixel regression that paints two same-position nested instances through one shared user-space `feOffset` Filter, with independent red/blue inherited fills and 0.5 opacity. The shifted overlap must equal the expected source-over blend (approximately 0.75 alpha with a 1:2 red/blue contribution); unfiltered source positions and exterior samples remain transparent. This specifically checks that each Filter invocation derives SourceGraphic from its own instance rather than prior sibling output. Runtime execution and independent reference-renderer comparison remain pending; Phase C remains OPEN.

- Overlapping nested `<use>` instances with shared Filter `SourceAlpha`: added a pixel regression using one shared user-space Filter with `feMorphology in="SourceAlpha"`. Two same-position nested instances carry different inherited RGB colors and 0.5 opacity; the dilated overlap must remain black (no SourceGraphic color leakage) with approximately 0.75 combined alpha, while samples outside the dilated region remain transparent. This complements the overlapping SourceGraphic regression by exercising alpha-only filter input under repeated nested references. Runtime execution and independent reference-renderer comparison remain pending; Phase C remains OPEN.

- Overlapping nested `<use>` instances with mixed Filter inputs: added a shared-filter regression that derives an expanded alpha channel from `SourceAlpha` and then combines it with `SourceGraphic` through `feComposite`. Two differently colored, semi-transparent nested instances overlap; both the original and alpha-expanded edge pixels must preserve independent per-instance color/alpha composition. This covers a chained mixed-input case beyond the separate SourceGraphic and SourceAlpha regressions. Runtime execution and reference-renderer comparison remain pending; Phase C remains OPEN.

- Filter + Mask + ClipPath failure destination preservation: added a regression that seeds the caller's destination with nontransparent pixels, injects an unsupported Filter primitive, and verifies the entire destination remains byte-for-byte pixel-equivalent after the nested effect fails. The test also asserts temporary pixel reservations and Filter/Mask recursion stacks are restored. Runtime execution and reference-renderer comparison remain pending; Phase C remains OPEN.

- Pattern cache isolation across sibling nested SVGs with different viewBox origins: added a regression using equal physical viewport sizes but distinct local viewBox origins. The same percentage-based user-space Pattern is applied in both scopes; expected marks must resolve in each local coordinate system without leaking tile content across siblings. This complements existing different-size and same-viewBox-origin sibling coverage. Runtime execution and reference-renderer comparison remain pending; Phase C remains OPEN.

- Pattern cache identity across all affine target-transform components: added a focused key regression that perturbs each of the six matrix coefficients independently (both scale terms, both shear/rotation terms, and both translations) while keeping definition, geometry, viewport, and raster scale fixed. Every distinct finite transform must produce a distinct cache key. Runtime execution remains pending; Phase C remains OPEN.

- Pattern cache identity after nested Background scope seeding: added a lifecycle regression that captures a cache key while a nested `enable-background:new` frame is unseeded, seeds it from its ancestor backdrop plus the current transactional destination, and verifies the frame generation change invalidates the prior key while the seeded key remains stable. The test also checks inherited/current pixels and temporary-surface release. Runtime execution remains pending; Phase C remains OPEN.

- Pattern cache identity after Background accumulation: added a regression for a nested `enable-background:accumulate` frame publishing a completed contribution into its nearest ancestor `new` surface. It verifies the ancestor generation advances, the published pixel is present, the Pattern key changes after the backdrop mutation, and popping the accumulate frame restores the ancestor frame without changing its updated identity. Runtime execution remains pending; Phase C remains OPEN.

- Nested Background generation transitions across `new → accumulate → new → accumulate`: added a multi-level lifecycle regression. It verifies outer seeding and accumulation, inner seeding from the updated outer backdrop, inner-only accumulation, restoration of the outer Pattern cache identity after the inner frame is popped, isolation of inner pixels from the outer surface, resumed outer accumulation, and zero temporary-pixel usage after scope cleanup. Runtime execution remains pending; Phase C remains OPEN.

- Pattern-backed dual BackgroundAlpha/BackgroundImage budget-failure atomicity: strengthened the nested Mask-content Filter retry regression with four distinct pre-existing destination pixels and a byte-for-byte unchanged-destination assertion after temporary-pixel exhaustion. The same graph is retried after capacity recovery; source-level coverage only, with Go execution and independent SVG 1.1 comparison still pending. Phase C remains OPEN.

- Nested-viewport contextual Pattern cache immutability: extended the dual BackgroundImage/BackgroundAlpha temporary-budget failure/retry regression to compare both the outer and nested cached tile pixel buffers byte-for-byte after repeated failures and after successful retry. This verifies image-content immutability as well as cache-entry identity; source-level coverage only, runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Cross-render contextual Pattern tile pixel isolation: extended the render-cache lifetime regression to change Pattern content while preserving definition identity and bounds across two renders. The new render must build distinct pixels and leave the prior render's retained tile byte-for-byte unchanged. This verifies stale fast-cache and cross-render image-buffer isolation; source-level coverage only, runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Nested Background scope seeding and Pattern cache isolation: expanded the generation-key regression to populate the cache before seeding, then populate it again after seeding. The test asserts separate cache entries and image buffers, exact pixel reservation accounting, and immutability of the pre-seed tile. This verifies actual cache isolation across a Background generation transition, not only key inequality; source-level coverage only, runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Pattern fast-path reference cleanup on render-cache close: the render-scoped cache now tracks Pattern objects that retain a fast-path tile pointer and clears those tile/cache/Background references before releasing reservations. The lifetime regression verifies no closed render image remains reachable through the Pattern fast path after either render. Source-level coverage only; runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Shared Pattern cache owner cleanup: added a two-Pattern/one-render-cache regression that verifies cache close clears every owner's fast-path image and Background references, empties the cache registry, and releases the aggregate pixel reservation. A repeated close verifies idempotent deferred cleanup. Source-level coverage only; runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Pattern fast-path owner handoff: added coverage where a long-lived Pattern moves from an older render cache to a newer one before the older cache closes. Out-of-order close must release only the old cache's reservation and preserve the newer tile and owner pointer; closing the current cache then clears it. Source-level coverage only; runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Background scope exit cleanup: Pattern cache entries keyed to an ended Background frame are now invalidated and released at the scope boundary, and matching Pattern fast-path references are cleared before the scope-owned surface is released. Added coverage for immediate tile/surface budget return while the render cache remains open, followed by safe final cache close. Source-level coverage only; runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Bounded Pattern cache cleanup metadata: removed the render-wide release-closure list, which retained one closure for every historical cache entry even after Background-scope invalidation. Live entries now own their release closures, and final cache close releases only entries still present. A 32-cycle Background-scope regression checks that cache metadata and pixel reservations return to zero after every exit. Source-level coverage only; runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Nested Background cache preservation: added a regression proving that exiting an inner `new` scope releases only its own Pattern tile and Background surface, leaves the ancestor scope's cached tile/reservation intact, and allows the same Pattern to reuse that exact outer tile after the inner fast-path reference is invalidated. Final outer-scope exit must release all remaining resources. Source-level coverage only; runtime and independent SVG 1.1 parity pending. Phase C remains OPEN.

- Multi-owner nested Background cache invalidation: added a focused lifecycle regression with two Pattern definitions tied to one inner Background frame and a third tied to the outer frame. Exiting the inner scope must release both inner entries and fast-path owners while preserving the outer entry, reservation, and fast path; final render-cache close must release the remaining owner. Source-level coverage only; Go execution, vet, and independent SVG 1.1 parity remain pending. Phase C remains OPEN.

- Real multi-Pattern nested Background cleanup: added an integration-level regression that builds one outer and two inner contextual Pattern tiles through the production `contextualTile` path, then exits the inner scope through its real restore closure. It checks both inner owners/surfaces are released, the outer fast path remains reusable, and final cleanup returns all resources to zero. Source-level coverage only; Go execution, vet, and independent SVG 1.1 parity remain pending. Phase C remains OPEN.

- Multi-Pattern nested cache budget recovery: added a regression with two real contextual Pattern objects in one nested Background frame. It exhausts the shared pixel budget after the first tile is complete, verifies the second build fails without publishing or evicting cache state, then releases pressure and verifies independent retry plus complete scope cleanup. Source-level coverage only; Go execution, vet, and independent SVG 1.1 parity remain pending. Phase C remains OPEN.

- Nested viewport dual-background Filter retry now covers two distinct contextual Pattern definitions in the same nested SourceGraphic. Repeated deterministic budget failures preserve both nested tiles and the outer backdrop Pattern tile; after pressure release, successful retry reuses all three cache entries. Source-level review only; runtime Go tests and independent SVG 1.1 parity remain pending. Phase C remains OPEN.

- Nested child Background source-error cleanup now uses real contextual Pattern rendering for two inner definitions plus an ancestor-owned Pattern tile. Repeated child traversal failures and a repaired successful retry must invalidate only child entries, preserve/reuse the ancestor tile and surface, and return temporary-pixel accounting to the ancestor baseline. Source-level review only; runtime Go tests, vet, and independent SVG 1.1 parity remain pending. Phase C remains OPEN.

- Added a combined nested-viewport dual-background Filter regression for late temporary-pixel allocation failure and recovery. Two tiny contextual Pattern tiles are built inside the child viewport and must be invalidated when its Background scope exits, while the ancestor Pattern tile/surface remains reusable across repeated failures and a successful retry. Budget sizing is source-reviewed but still requires focused Go execution; full tests, vet, and independent SVG 1.1 parity remain pending. Phase C remains OPEN.

- Follow-up review strengthened the nested-viewport Filter regression: a no-Filter warm-up now proves both child Patterns paint before their scope-owned entries are evicted; the ancestor uses a separate Pattern owner; and synthetic budget pressure is explicitly released before the successful retry. Runtime confirmation is still required.

- Corrected the nested-viewport Filter regression's warm-up accounting while synthetic pressure remains held, and require both red- and blue-dominant pixels so both child Pattern definitions are observably rendered before scope cleanup. Focused Go execution remains pending.

- Corrected the nested Filter budget assertions to include the static Pattern base-tile reservations created by `buildPatterns`; teardown now releases those reservations explicitly before checking that the shared temporary-surface budget reaches zero.

- Added a focused BackgroundAlpha allocation-failure boundary regression: SourceGraphic fits, BackgroundAlpha materialization fails, all transient reservations and Filter state must unwind, and the same Filter must succeed after capacity recovery. Runtime execution remains pending.

- BackgroundAlpha offset-surface boundary coverage: added `background_alpha_surface_bounds_test.go` for partial overlap across negative/non-zero image origins and fully disjoint source/destination bounds. The cases verify alpha-only copying, transparent non-overlap, backdrop immutability, and reservation release. Recorded in `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`; source-level only, with focused/full Go execution and independent SVG 1.1 comparison still pending. Phase C remains OPEN.
- BackgroundAlpha padded-source-stride coverage: added `background_alpha_surface_stride_test.go` with a non-zero-origin RGBA source and padded row stride. It checks per-row alpha extraction, source pixel/padding immutability, and temporary-budget release. Acceptance notes updated; source-level only, runtime and independent renderer parity pending. Phase C remains OPEN.
- BackgroundAlpha budget-failure recovery: added `background_alpha_surface_budget_retry_test.go` to prove an allocation blocked by temporary-pixel pressure returns `ErrTemporaryPixelLimit` without publishing a surface, leaking reservations, or mutating the backdrop; after pressure release the same request succeeds and fully releases its reservation. Acceptance notes updated; runtime and renderer parity remain pending. Phase C remains OPEN.
- Fixed a Pattern cache panic regression that referenced a nonexistent `patternContextCache.releases` field. The test now asserts the actual entry/cache-pixel ownership model after panic, successful retry, and close. This removes a statically identified test compile blocker; runtime Go validation remains unexecuted and Phase C remains OPEN.
- Static review found stale references to the removed `patternContextCache.releases` slice across eight Pattern cache regression files. Updated cache lifecycle, bounds, retry, nested failure, Background/Mask, and transformed nested-SVG tests to use the current `entries` ownership model and pixel-budget accounting. These were test compile blockers; runtime validation remains pending.
- Cleaned redundant duplicate `len(cache.entries)` predicates and repeated diagnostic format arguments left by the Pattern cache field-name migration across eight tests. The intended cache ownership and budget assertions are preserved; runtime validation remains pending.
- Follow-up static review removed additional multiline duplicate Pattern cache predicates and corrected stale diagnostic expectation suffixes. Runtime Go validation remains blocked by the Go 1.27.0 toolchain requirement; Phase C stays OPEN.
- Added an integration-level regression test for the actual Background scope restore closure: it verifies inner-scope Pattern entries and fast-path owners are released without disturbing the outer scope, then verifies final render cleanup. The test is not yet runtime-validated; Go 1.27.0 remains unavailable locally and Phase C stays OPEN.
- Hardened `pushBackgroundScope` restoration against duplicate invocation and added a regression that proves a repeated old restore cannot pop a newer active scope. Runtime Go validation is still pending; Phase C remains OPEN.
- Enforced stack-ordered Background restore: an outer restore attempted while a child scope is active is deferred as a no-op, preserving shared surface ownership until normal child-first unwinding. Added a regression test; runtime validation remains pending and Phase C stays OPEN.

### Go 1.27 toolchain acquisition retry (2026-12-15)

- Retried automatic toolchain acquisition with `GOTOOLCHAIN=go1.27.0 go version` from the available container. Go attempted to download the official `go1.27.0` toolchain from `proxy.golang.org`, but DNS resolution failed (`lookup proxy.golang.org ... connection refused`).
- The container still has Go 1.23.2, which is below the module's declared Go 1.27.0 requirement. No repository checkout is mounted, and this failed download means no valid local Go 1.27.0 execution environment was established.
- No project tests, vet, race checks, or renderer comparisons were run. This is a local environment/network limitation, separate from the waived GitHub Actions runner-allocation issue. Phase C remains OPEN; do not begin Phase 2 text implementation until the documented Pattern/Background acceptance gates have executable evidence.


### Minimum Go version lowered to 1.23.0 (2026-12-15)

- Per project direction, lowered the module's minimum Go version from 1.27.0 to 1.23.0. The repository uses only the Go standard library; this change is intended to make the project buildable with the available Go 1.23 toolchain rather than requiring a newer toolchain download.
- The GitHub Actions workflow uses `go-version-file: go.mod`, so its selected Go version follows the module directive automatically; no separate workflow pin needs to be changed.
- Historical roadmap entries mentioning Go 1.27.0 describe the former requirement and are superseded by this decision. Validation must now be run with Go 1.23.0 or newer, recording the exact patch version and commit.
- Next: run focused Pattern/Background tests, `go test ./...`, `go vet ./...`, and race checks using Go 1.23.2. If compilation exposes APIs newer than Go 1.23, replace them with compatible standard-library or project-local implementations.


### Go 1.23 compatibility source audit (2026-12-15)

- Reviewed all 16 non-test Go source files in the repository tree at the current `main` commit, including the renderer, Filter, Pattern, parser, CLI, and image encoders. The targeted audit found no use of known Go 1.24+ standard-library additions such as `os.OpenRoot`, `testing.T.Chdir`, `testing.T.Context`, `strings.SplitSeq`, `sync.WaitGroup.Go`, or `runtime.AddCleanup`.
- This is a static compatibility review only; it does not establish that the full source and test suite compile on Go 1.23.0. The available Go 1.23.2 toolchain now satisfies the declared minimum.
- Attempted a fresh shallow clone of `main` to run the documented validation, but this environment cannot resolve `github.com`. No checkout was obtained and no Go tests, vet, race checks, or renderer comparisons were run.
- Next: obtain the current `main` source in an environment with GitHub access, record the exact commit and `go version`, then run focused Pattern/Background tests, `go test ./...`, `go vet ./...`, and `go test -race ./...`. Phase C remains OPEN until those results and independent SVG 1.1 comparisons are recorded.


### Go 1.23 repository-wide API compatibility follow-up (2026-12-15)

- Re-enumerated the current Git tree: 553 Go files total, comprising 16 production `.go` files and 537 `_test.go` files. The earlier 16-file review covered all production files, not the test suite.
- Ran targeted GitHub code searches across the repository for known Go 1.24+ additions and newer test APIs: `testing.T.Chdir`, `testing.T.Context`, `testing.B.Loop`, `os.OpenRoot`, `strings.SplitSeq`, `strings.Lines`, `bytes.Lines`, `sync.WaitGroup.Go`, `runtime.AddCleanup`, `slices.Chunk`, `iter.Seq`, and `testing/synctest`. No matches were returned. This narrows compatibility risk but does not replace compiling all 553 files with Go 1.23.2.
- Confirmed `.github/workflows/go.yml` uses `actions/setup-go@v5` with `go-version-file: go.mod`; it now resolves the declared Go 1.23.0 minimum.
- The GitHub connector can read repository files and metadata but does not provide a source checkout or remote shell/Codespaces creation path in this session. The container cannot resolve `github.com`, so local execution remains unavailable.
- Next action remains to establish a checkout-capable execution environment and run the exact focused/full/vet/race gates. Do not expand feature scope or mark Phase C accepted before runtime and independent-renderer evidence exists.


### C3 nested-container backdrop correction (2026-12-15)

- A clause-level SVG 1.1 §15.6 review identified a missing case: descendant filters inside a nested `enable-background:accumulate` container must see earlier siblings within that container, while the container's own opacity/filter/mask/clip effects remain post-render effects.
- Added a budgeted private snapshot for containers whose descendants reference `BackgroundImage` or `BackgroundAlpha`, with transactional publication to the enclosing backdrop after successful completion. Added a focused pixel regression.
- Runtime execution and independent renderer parity are still required; this does not close Phase C.


- Backdrop-consumer discovery now skips uninstantiated `defs` subtrees and follows only actual local `use` instances. This avoids allocating private snapshots merely because a container happens to contain an unused filter definition. Added a unit regression for the unused-definition case.


- Follow-up: the descendant scan also excludes uninstantiated SVG resource subtrees (symbol, filters, gradients, patterns, masks, clip paths, and markers). Local use references still traverse their referenced symbol/resource content. Added paired regressions for unused symbols and symbols instantiated through use.


- Additional detection coverage: added table-driven regression cases for BackgroundImage in a primitive `in`, BackgroundAlpha in `in2`, BackgroundImage in `feMergeNode in`, whitespace-trimmed inputs, and ordinary named intermediate results that must not trigger backdrop snapshots.


- Snapshot lifecycle regression: added coverage proving an accumulate container's private Background snapshot owns an independent surface and Pattern cache identity, does not mutate its ancestor backdrop, invalidates/releases only snapshot-owned Pattern tiles on restore, and leaves the ancestor tile reusable with correct temporary-pixel accounting.


### Nested Background snapshot restore ordering (2026-12-15)

- Added `background_nested_snapshot_out_of_order_restore_test.go` to cover an outer snapshot restore attempted while a nested snapshot is still active.
- The regression requires strict LIFO behavior: the premature parent restore must be deferred without changing the active child, releasing either surface, or changing temporary-pixel accounting; after child restoration, retrying the parent restore must release all owned resources.
- Acceptance evidence is recorded in `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`. The test is source-level only until executed with Go 1.23.0+; independent SVG 1.1 renderer parity also remains outstanding. Phase C remains OPEN.


### One-shot Background snapshot restore closure (2026-12-15)

- Added `background_snapshot_restore_is_one_shot_test.go` to ensure a successfully restored snapshot closure cannot later pop a newer Background scope.
- The test also checks that duplicate restoration does not alter temporary-surface pixel accounting and that the newer scope still restores to its original owner.
- Acceptance details are recorded in `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`. Runtime execution and independent SVG 1.1 renderer comparison remain outstanding; Phase C remains OPEN.


### feBlend backdrop input ordering regression (2026-12-15)

- Added `background_blend_dual_input_order_test.go` to render feBlend with `BackgroundImage` and `BackgroundAlpha` in both input orders.
- The regression checks that swapping the two backdrop inputs changes the rendered pixel result, guarding against accidental input aliasing or order loss.
- Detailed acceptance coverage is recorded in `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`. Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Chained feBlend backdrop named results (2026-12-15)

- Added a two-stage feBlend regression: the first stage writes a named backdrop-derived result, and the second consumes it alongside `BackgroundAlpha`.
- Covers both rendered output and SourceGraphic allocation planning for the named-result chain. Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### feBlend linearRGB backdrop interpolation regression (2026-12-15)

- Added coverage comparing backdrop-only feBlend output under sRGB and linearRGB interpolation, ensuring BackgroundImage/BackgroundAlpha inputs flow through the configured color-space conversion path.
- Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### linearRGB backdrop feBlend allocation rollback

- Added a failure/retry regression that exhausts the temporary-pixel budget specifically at final feBlend output allocation, after BackgroundAlpha materialization and both linearRGB input conversions.
- Confirms rollback to the prior budget, preservation of caller-owned backdrop/destination, and successful retry after capacity recovery. Runtime execution and independent SVG 1.1 renderer comparison remain pending.


### linearRGB backdrop feBlend second-input rollback

- Added a regression that allows BackgroundAlpha materialization and the first linearRGB input conversion, then exhausts the budget at the second conversion.
- Checks rollback of temporary allocations and Filter state, preservation of destination/backdrop pixels, and successful retry after capacity recovery. Runtime execution and independent SVG 1.1 renderer comparison remain pending.


### linearRGB backdrop refresh after failed feBlend

- Added a regression that fails the final linearRGB feBlend output allocation, changes backdrop color and alpha, then retries in the same scope.
- Confirms the retry observes the updated BackgroundImage/BackgroundAlpha inputs and leaves no temporary-pixel or Filter-stack residue. Runtime execution and independent SVG 1.1 renderer comparison remain pending.


### linearRGB named-result backdrop feBlend chain

- Added a two-stage backdrop-only feBlend regression where a named result from the first primitive feeds a second primitive alongside BackgroundAlpha.
- Compares sRGB and linearRGB renders to guard interpolation behavior across named-result lookup. Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### default linearRGB backdrop feBlend behavior

- Added a rendered regression proving that a backdrop-only feBlend with no color-interpolation-filters declaration matches explicit linearRGB and differs from explicit sRGB. Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### default linearRGB backdrop feBlend mode matrix

- Added a rendered table-driven regression covering all five supported feBlend modes with BackgroundImage and BackgroundAlpha inputs.
- Each mode requires the undeclared default to match explicit linearRGB. This broadens the prior multiply-only default check without changing Phase C scope.
- Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### backdrop feBlend interpolation-space discrimination

- Strengthened the five-mode BackgroundImage/BackgroundAlpha matrix to compare default, explicit linearRGB, and explicit sRGB renders.
- Each mode must match linearRGB and differ from sRGB, ensuring the fixture actually detects accidental fallback to encoded-channel blending.
- Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### backdrop feBlend primitive color-space override

- Added coverage for primitive-level `color-interpolation-filters` precedence over the containing filter declaration in both directions (sRGB over linearRGB and linearRGB over sRGB).
- The fixture also asserts that the two interpolation spaces produce different rendered pixels, so precedence assertions cannot pass on indistinguishable output.
- Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### BackgroundAlpha coverage-level regression

- Added source-level coverage for transparent, partially covered, and fully opaque backdrop pixels, including alpha-only output and temporary-surface accounting on non-zero-origin bounds.
- Runtime execution and independent SVG 1.1 renderer parity remain outstanding; Phase C remains OPEN.


### BackgroundAlpha composite transparency integration

- Added an SVG-level regression applying `feComposite operator="in"` with BackgroundAlpha over transparent, partially covered, and opaque backdrop pixels.
- The fixture checks final composited alpha across all three coverage levels, complementing the lower-level alpha-only surface extraction test. Runtime execution and independent renderer parity remain outstanding; Phase C remains OPEN.


### BackgroundImage blend transparency integration

- Added an SVG-level normal-feBlend regression using BackgroundImage and BackgroundAlpha over transparent, partially covered, and opaque backdrop pixels.
- Verifies transparency preservation and color identity across the three coverage levels. Runtime execution and independent renderer parity remain outstanding; Phase C remains OPEN.


### BackgroundAlpha mask / clip integration

- Added an SVG-level regression combining BackgroundAlpha-driven `feComposite` output with an alpha mask and ClipPath intersection.
- Verifies the visible result is constrained to the shared region and retains the backdrop-derived alpha. Runtime execution and independent renderer parity remain outstanding; Phase C remains OPEN.


### BackgroundAlpha source-alpha multiplication

- Added a real SVG Filter regression where both SourceGraphic and BackgroundAlpha have half opacity.
- Checks the resulting alpha is approximately one quarter (64/255), covering the multiplicative interaction between source and backdrop coverage. Runtime execution and independent renderer parity remain outstanding; Phase C remains OPEN.


### BackgroundAlpha sibling snapshot progression

- Added stage-by-stage SVG rendering assertions for zero through three completed filtered siblings.
- Checks that each following Filter observes the refreshed backdrop alpha rather than reusing the initial snapshot. Runtime execution and independent renderer parity remain outstanding; Phase C remains OPEN.


### Nested BackgroundAlpha scope publication

- Added an SVG integration regression for a nested new-background scope seeded from its ancestor and subsequently published back to the parent before an outer sibling consumes BackgroundAlpha.
- Checks the resulting alpha to detect stale parent snapshots after nested-scope completion. Runtime execution and independent SVG 1.1 renderer parity remain outstanding; Phase C remains OPEN.


### Region-limited nested BackgroundAlpha publication (2026-12-15)

- Added `background_nested_alpha_region_publication_test.go` with `TestNestedBackgroundAlphaPublicationRespectsExplicitRegion`.
- Exercises a nested `enable-background="new x y width height"` scope whose BackgroundAlpha-filtered contribution must publish only inside its explicit region; a later outer sibling reads both the updated in-region backdrop and the unchanged out-of-region backdrop.
- Checks the expected alpha progression at pixels on both sides of and inside the region. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Transformed nested BackgroundAlpha region publication (2026-12-15)

- Added `background_nested_alpha_transformed_region_publication_test.go` with `TestNestedBackgroundAlphaPublicationUsesTransformedExplicitRegion`.
- Combines nested `enable-background="new"` publication with a local explicit region and an element translation. A later outer sibling samples the published backdrop across the full destination.
- Requires the nested contribution to update only the translated device-space pixel while preserving the ancestor backdrop on both sides. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Rotated nested BackgroundAlpha region publication (2026-12-15)

- Added `background_nested_alpha_rotated_region_publication_test.go` with `TestNestedBackgroundAlphaPublicationUsesRotatedExplicitRegion`.
- Combines a nested explicit `enable-background` region with a 90-degree affine rotation and a later outer BackgroundAlpha consumer.
- Checks the published contribution at the transformed device-space pixel and verifies neighboring pixels, including the same column outside the transformed region, retain the ancestor backdrop. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Composed rotation/shear nested BackgroundAlpha publication (2026-12-15)

- Added `background_nested_alpha_composed_rotation_shear_publication_test.go` with `TestNestedBackgroundAlphaPublicationUsesComposedRotationShearRegion`.
- Combines nested parent publication with a composed rotation-plus-shear affine transform and an explicit unit background region. The transformed region is a parallelogram; a later outer sibling must observe the nested alpha contribution only at the device pixel whose center maps inside that parallelogram.
- This complements the existing standalone composed-region geometry test and shear-only nested-SVG integration test by exercising the complete nested publication lifecycle. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Nested BackgroundAlpha parent/child region intersection (2026-12-15)

- Added `background_nested_alpha_parent_child_region_intersection_test.go` with `TestNestedBackgroundAlphaPublicationIntersectsParentAndChildRegions`.
- Gives the parent scope region `[0,2) × [0,1)` and the nested scope region `[1,3) × [0,1)`. The child can consume the seeded parent backdrop only in their overlap; its completed contribution is then published through the parent's own region boundary.
- A later outer sibling checks the updated alpha in the overlap, the unchanged parent alpha in the parent-only area, and absence of parent BackgroundAlpha outside the parent region. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Contained nested BackgroundAlpha region publication (2026-12-15)

- Added `background_nested_alpha_contained_child_region_publication_test.go` with `TestNestedBackgroundAlphaPublicationKeepsContainedChildRegion`.
- The child explicit region `[1,2) × [0,1)` is fully contained by its parent's `[0,3) × [0,1)` region. The outer consumer verifies that only the child pixel receives the nested contribution, parent-only pixels retain the seeded backdrop, and pixels outside the parent region remain unavailable.
- This complements the partial-overlap case by checking the opposite containment relation. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Disjoint nested BackgroundAlpha parent/child regions (2026-12-15)

- Added `background_nested_alpha_disjoint_parent_child_regions_test.go` with `TestNestedBackgroundAlphaPublicationDoesNotCrossDisjointRegions`.
- The parent region `[0,1) × [0,1)` and child region `[2,3) × [0,1)` are disjoint. The nested scope must not import ancestor backdrop pixels, and its filtered contribution must not become visible through the parent snapshot. A later outer sibling verifies that only the original parent-region backdrop remains available.
- Together with the partial-overlap and child-contained cases, this covers the three basic axis-aligned parent/child region relations. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Three-level nested BackgroundAlpha ancestor-region intersection (2026-12-15)

- Added `background_three_level_nested_alpha_ancestor_region_test.go` with `TestThreeLevelNestedBackgroundAlphaUsesEveryAncestorRegion`.
- Exercises root, middle, and leaf `enable-background="new"` scopes with regions `[0,4)`, `[1,3)`, and `[2,4)`. The leaf can inherit and publish backdrop data only through the common intersection at x=2; root-only pixels retain the root backdrop and the pixel outside the root region remains unavailable.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Nearest unavailable nested BackgroundAlpha scope isolation (2026-12-15)

- Extended `background_filter_inputs_test.go` with `TestActiveBackgroundFrameDoesNotSkipUnavailableNearestNewScope`.
- Builds an available outer `new` scope with an unavailable nearer `new` scope. Resolution must select the nearer scope first and then deny BackgroundImage/BackgroundAlpha access; it must never fall through to the available outer ancestor.
- This is a resolver-level invariant complementing the three-level region publication integration test. Runtime Go execution remains pending; Phase C remains OPEN.


### Unavailable middle new-scope isolation through accumulate descendants (2026-12-15)

- Extended `background_filter_inputs_test.go` with `TestActiveBackgroundFrameDoesNotFallBackPastUnavailableMiddleNewScope` and `TestActiveBackgroundFrameUsesSameScopeForImageAndAlphaInputs`.
- Places an available outer new scope behind an unavailable middle new scope and an inner accumulate frame. The nearest-new resolver must skip the accumulate frame, select the unavailable middle frame, and reject access without falling through to the outer frame. The paired input assertions document that BackgroundImage and BackgroundAlpha use this same scope resolution.
- Runtime Go execution remains pending; Phase C remains OPEN.

### Unavailable middle-scope snapshot isolation (2026-12-15)

- Added `background_unavailable_middle_snapshot_isolation_test.go` with `TestBackgroundSnapshotDoesNotFallBackPastUnavailableMiddleScope`.
- Exercises an available outer `new` backdrop, an unavailable middle `new` scope, and an inner `accumulate` descendant. The isolated-accumulate snapshot operation must leave the active scope unchanged and must not expose or mutate the outer backdrop.
- Recorded the regression in `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.

### Unavailable snapshot allocation invariant (2026-12-15)

- Strengthened `background_unavailable_middle_snapshot_isolation_test.go` to assert that a nearest unavailable `new` scope causes isolated-snapshot creation to leave temporary-surface pixel accounting unchanged.
- The regression now checks three independent invariants: no fallback to the available outer backdrop, no active-scope replacement, and no unnecessary intermediate-surface allocation.
- Updated `docs/ENABLE_BACKGROUND_ACCEPTANCE.md` to record the allocation invariant. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.

### Unavailable snapshot restore stability across later scopes (2026-12-15)

- Extended `background_unavailable_middle_snapshot_isolation_test.go` to retain and invoke the no-op restore returned when the nearest `new` scope is unavailable.
- After installing a newer background scope, invoking the stale no-op restore must not pop the newer frame or change temporary-surface pixel accounting. The test then verifies that the newer scope's own restore returns to the original accumulate frame.
- Updated `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.

### BackgroundAlpha snapshot detachment and idempotent release (2026-12-15)

- Strengthened `background_alpha_snapshot_lifecycle_test.go` to mutate the source backdrop while a materialized BackgroundAlpha input remains retained, then verify the derived alpha bytes remain unchanged.
- The lifecycle test now invokes the same release callback twice and verifies temporary-surface pixel accounting is returned to baseline exactly once.
- Updated `docs/ENABLE_BACKGROUND_ACCEPTANCE.md` to record both invariants. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.

### BackgroundAlpha refresh after snapshot release (2026-12-15)

- Extended `background_alpha_snapshot_lifecycle_test.go` to distinguish retained-snapshot immutability from subsequent materialization freshness: changing the source while the first snapshot is retained does not mutate that snapshot, while a second materialization after release observes the changed alpha.
- The test also checks an unaffected source pixel, confirms source RGB/alpha bytes are not modified by materialization, and retains the idempotent release-budget assertion.
- Updated `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.

### Mixed background lookup order coverage (2026-12-15)

- Added `background_alpha_first_mixed_lookup_cache_test.go` to exercise BackgroundAlpha → BackgroundImage → BackgroundAlpha within one Filter invocation.
- The regression asserts the expected cumulative alpha, verifies the original backdrop is unchanged, and checks that the single derived alpha allocation plus primitive outputs return temporary pixel accounting to its entry baseline. BackgroundImage must remain a borrowed read of the active backdrop.
- Updated `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.

### Nested feImage BackgroundAlpha region isolation (2026-12-15)

- Added `background_nested_feimage_narrow_alpha_region_test.go` to cover a nested Filter whose BackgroundAlpha primitive region is narrower than the outer Filter region.
- The right-hand outer pixels are compared against a control without the nested Filter, ensuring nested materialization bounds do not leak into or clip the caller's full-region backdrop snapshot.
- Acceptance documentation updated. Go test execution and independent renderer comparison remain pending; Phase C remains OPEN.

### Strengthen nested alpha region regression (2026-12-15)

- Tightened `background_nested_feimage_narrow_alpha_region_test.go`: it now checks both preservation outside the nested primitive region (right column matches the no-inner-filter control) and an observable effect inside the nested region (left column differs from that control).
- This guards against a vacuous region-isolation assertion. Go tests and independent renderer comparison remain pending; Phase C remains OPEN.

### Distinguish nested primitive and Filter regions (2026-12-15)

- Refined `background_nested_feimage_narrow_alpha_region_test.go`: the nested Filter region is now 4×2, while only its `feComposite` primitive subregion is 1×2.
- The test therefore isolates primitive-subregion clipping from Filter-region clipping. It also retains the inside-region effect assertion and outside-region outer-snapshot preservation assertion.
- Updated the acceptance matrix. Go test execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.

### Offset nested primitive subregion coverage (2026-12-15)

- Updated `background_nested_feimage_narrow_alpha_region_test.go` so the nested Filter remains 4×2 but its BackgroundAlpha-consuming `feComposite` primitive subregion is offset to x=1 with size 1×2.
- Assertions now compare pixels on both sides of the subregion against the unfiltered control and require a visible difference inside it. This covers non-zero-origin clipping and guards against accidental translation of the outer BackgroundAlpha snapshot.
- Go test execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Partial nested Filter primitive-region defaults (2026-12-15)

- Strengthened `background_nested_feimage_narrow_alpha_region_test.go`: the nested `feComposite` now specifies only `x` and `width`; omitted `y` and `height` must inherit the input-subregion bounds.
- The inherited vertical extent remains the full 2-pixel Filter region, while the explicit horizontal extent selects only the offset column. Pixel assertions still verify that the nested primitive changes only its own subregion and does not narrow or replace the caller's outer BackgroundAlpha snapshot.
- This composes partial per-component primitive-region defaults with nested `feImage` Filter evaluation and backdrop-snapshot isolation. The regression is committed but not runtime-verified; Phase C remains OPEN.


### Partial feMerge primitive-region inheritance (2026-12-15)

- Added `TestSVGFilterPartialMergeRegionInheritsNamedInputUnion` to `filter_primitive_partial_union_render_test.go`.
- Two named `feFlood` results occupy disjoint positions and feed `feMerge`; only primitive `x` is explicit. Pixel-level assertions verify omitted `y`, `width`, and `height` inherit the bounding union of all `feMergeNode` inputs, including their separated vertical extents.
- This adds full-renderer coverage for partial primitive-region defaults on the structured multi-input `feMerge` path. Source-level regression only; runtime Go tests and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Partial feComposite primitive-region inheritance (2026-12-15)

- Added `TestSVGFilterPartialCompositeRegionInheritsNamedInputUnion` alongside the partial blend and merge integration fixtures.
- Two disjoint named `feFlood` results feed `feComposite operator="over"`; only `width` is explicit. Pixel assertions check both source islands and require transparency elsewhere, exercising inherited x/y/height bounds from the union of both inputs.
- This covers the two-input composite execution path independently of blend and structured merge. The test is committed as source-level evidence only; Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Partial feDisplacementMap primitive-region inheritance (2026-12-15)

- Added `TestSVGFilterDisplacementMapPartialRegionInheritsBothNamedInputs` to `filter_primitive_input_subregion_render_test.go`.
- The displacement source and displacement-map image are separate named results with disjoint subregions. The primitive specifies only `x`; omitted `y`, `width`, and `height` inherit the bounding union of both inputs.
- A zero displacement scale keeps the source pixels deterministic while the map input still participates in primitive-region derivation. Pixel assertions ensure the source result is preserved and no pixels leak outside it.
- This is committed source-level regression coverage only; Go test execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Non-zero feDisplacementMap sampling inside a partial primitive region (2026-12-15)

- Added `TestSVGFilterDisplacementMapNonZeroScaleRespectsPartialPrimitiveRegion` to the displacement-map render regressions.
- The source and map inputs overlap; an opaque white map with `scale=2` shifts source sampling by one pixel. The primitive explicitly narrows its x/width while inheriting y/height from the input union.
- Pixel assertions require the shifted source color only inside the one-column primitive region and transparency everywhere else. This distinguishes real displacement sampling from the earlier zero-scale region-inheritance fixture and verifies final primitive clipping.
- Source-level regression only; Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Transparent and out-of-bounds displacement-map sampling (2026-12-15)

- Added `TestDisplacementMapTreatsTransparentMapPixelsAsZeroChannels` to the filter render regression suite.
- The test exercises both a fully transparent map pixel inside the map bounds and a destination pixel outside the map image bounds. In both cases the selected zero-valued channels produce the expected negative half-scale displacement, sampling the opaque source pixel one position to the left.
- This isolates the transparent-map contract in `displacementMapRGBA` from SVG primitive-region clipping and covers the implementation's explicit transparent-outside-bounds behavior.
- Source-level regression only; Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### feDisplacementMap channel selector coverage (2026-12-15)

- Added `TestDisplacementMapSupportsEachChannelSelector` to the filter render regression suite.
- The table-driven test independently selects R, G, B, and A for both displacement axes. Each case uses a map pixel whose selected channel is zero and verifies the resulting negative half-scale vector samples the expected opaque source pixel.
- The alpha case uses a fully transparent map pixel, while RGB cases retain opaque alpha; this exercises selector dispatch and channel interpretation separately from the transparent-map boundary fixture.
- Source-level regression only; Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Semi-transparent feDisplacementMap RGB channels (2026-12-15)

- Added `TestDisplacementMapUnpremultipliesSemiTransparentRGBChannels` to verify that a half-alpha white map pixel is unpremultiplied before R/G channel selection.
- The fixture uses premultiplied RGBA storage values (128, 128, 128, 128). Correct recovery produces full-intensity RGB channels and a positive one-pixel displacement on both axes; using stored premultiplied values directly would sample a different source location.
- This is source-level regression coverage; Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Bilinear sampling at non-zero source bounds (2026-12-15)

- Added `TestSampleFilterBilinearUsesTransparentPixelsOutsideNonZeroSourceBounds` to exercise source images whose rectangle has a non-zero origin.
- Half-pixel sampling beyond the left edge and quarter-pixel sampling beyond the top-left corner verify that out-of-bounds neighbors contribute transparent zero values while in-bounds premultiplied pixels retain the expected interpolation weights.
- This is source-level regression coverage; Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Bilinear sampling right/bottom and invalid coordinates (2026-12-15)

- Added `TestSampleFilterBilinearHandlesFarAndNonFiniteCoordinates` using a source image with non-zero bounds.
- Covers half-pixel interpolation beyond the right and bottom edges, quarter-weight contribution beyond the bottom-right corner, fully out-of-bounds samples, NaN, and positive/negative infinity.
- Expected edge contributions are checked in premultiplied RGBA; fully rejected coordinates must leave the destination transparent.
- Source-level regression only; Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### C4 nested feImage BackgroundImage primitive-region isolation (2026-12-15)

- Added `background_nested_feimage_narrow_image_region_test.go` as the full-color counterpart to the nested BackgroundAlpha narrow-region regression.
- The nested Filter retains its 4×2 filter region while its BackgroundImage-consuming `feComposite` primitive selects only the offset 1×2 column. The fixture compares both outside columns against an unfiltered control and requires an observable change inside the selected column.
- Updated `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`. This is source-level coverage only; focused/full Go execution, `go vet`, race checks, and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### Nested feImage combined backdrop inputs with narrow primitive regions (2026-12-15)

- Added `background_nested_feimage_combined_narrow_region_test.go` to exercise BackgroundImage and BackgroundAlpha in consecutive primitives of one nested Filter while both primitives select only an offset 1×2 subregion.
- The nested Filter retains its full 4×2 region. Pixels on both sides of the selected column must match an unfiltered control, while the selected column must show an observable combined-input effect. This guards against either backdrop input or the named intermediate's narrow bounds leaking into the caller's full-region snapshot.
- Source-level regression only; focused/full Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### Three-level feImage chain with alternating backdrop inputs (2026-12-15)

- Added `background_three_level_feimage_alternating_inputs_test.go` to exercise a three-level internal-fragment `feImage` chain: the innermost Filter reads `BackgroundAlpha`, the middle Filter reads `BackgroundImage`, and the outer Filter reads `BackgroundAlpha` again.
- The paired control disables only the innermost backdrop read. Every output pixel must remain non-transparent, and the nested-read result must have lower alpha than the control. This checks that alternating backdrop input materialization across nested reference levels does not lose the inner filter's effect or collapse the caller's snapshot chain.
- Source-level regression only; focused/full Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### Three-level combined-backdrop failure cleanup (2026-12-15)

- Added `background_three_level_feimage_combined_failure_cleanup_test.go`. An outer Filter references a middle target through `feImage`; the middle Filter references an inner target; the innermost Filter consumes `BackgroundAlpha` and `BackgroundImage` in consecutive primitives before a later primitive exhausts the shared temporary-surface budget.
- The failure assertions preserve the caller destination and backdrop pixels, restore the original active background, release all temporary pixel reservations, and clear both Filter and feImage recursion stacks. Removing the deliberate failing primitive must then allow a successful retry with the same budget and scopes.
- This is source-level regression coverage only. Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Three-level feImage outer-stage failure after nested completion (2026-12-15)

- Added `background_three_level_feimage_outer_stage_failure_cleanup_test.go` as a complementary failure boundary to the innermost-stage exhaustion case. The innermost Filter successfully consumes both `BackgroundAlpha` and `BackgroundImage`; the middle and outer feImage references then complete before a final outer `feFlood` allocation exhausts the shared temporary-surface budget.
- The test checks caller destination/backdrop immutability, restoration of the original active background, complete temporary-pixel accounting and recursion-stack cleanup, then removes the outer failing primitive and retries successfully. This specifically exercises unwinding after the nested reference chain has completed rather than failing during its innermost Filter.
- Source-level regression only; Go execution and independent renderer comparison remain pending. Phase C remains OPEN.


### Transformed nested SVG feImage with dual backdrop inputs (2026-12-15)

- Added `background_transformed_nested_svg_feimage_dual_inputs_test.go` to extend transformed nested-fragment coverage from a single BackgroundAlpha consumer to consecutive BackgroundImage and BackgroundAlpha consumers at both the nested and outer Filter levels.
- The referenced nested SVG uses a rotated viewBox transform. A paired control omits only the nested Filter; the test requires a visible difference in the outer feImage-driven Filter output while retaining unchanged visible pixels elsewhere in the outer output. This combines transformed fragment rendering, nested feImage snapshot isolation, and alternating dual-input reads.
- Source-level regression only; Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Sheared nested SVG feImage with dual backdrop inputs (2026-12-15)

- Added `background_sheared_nested_svg_feimage_dual_inputs_test.go` for the missing sheared counterpart to the rotated nested-feImage dual-input regression.
- The nested SVG uses an affine shear while its Filter reads `BackgroundImage` followed by `BackgroundAlpha`; the outer Filter also reads both inputs around the referenced fragment. A paired control omits the nested Filter and checks that the nested contribution changes visible outer output without creating pixels outside the outer Filter result.
- Go execution and independent SVG reference-renderer comparison remain pending. Phase C remains OPEN.


### Nested feImage through mixed new/accumulate scopes (2026-12-15)

- Added `background_new_accumulate_new_accumulate_feimage_dual_inputs_test.go` to combine the existing `new → accumulate → new → accumulate` publication chain with a nested `feImage` whose referenced content reads both `BackgroundImage` and `BackgroundAlpha`.
- A later ancestor Filter observes the completed contribution. The paired control disables only the referenced content's dual-backdrop Filter; assertions require a changed result inside the nested scope and identical pixels outside it.
- This closes a specific cross-product gap between mixed-scope publication coverage and nested-feImage dual-input coverage. Go execution and independent SVG reference-renderer comparison remain pending; Phase C remains OPEN.


### Mixed-scope nested feImage failure recovery (2026-12-15)

- Added `background_mixed_new_accumulate_feimage_outer_failure_cleanup_test.go` to exercise a three-level nested `feImage` chain while caller-owned Background frames are nested as `new → accumulate → new → accumulate`.
- The inner Filter consumes both `BackgroundAlpha` and `BackgroundImage`; the complete nested chain is allowed to finish before the outer Filter's final primitive allocation is forced over the shared temporary-pixel limit.
- The test checks destination and caller backdrop preservation, temporary-pixel baseline, recursion-stack cleanup, restoration to the exact innermost caller-owned frame, a successful retry with the same scope chain, and exact parent restoration while unwinding all three scopes.
- This is regression coverage only; Go tests have not been executed in this environment. Phase C remains OPEN.


### Pattern cache preservation across mixed-scope feImage failure (2026-12-15)

- Added `background_mixed_scope_feimage_failure_pattern_cache_test.go`. It creates live contextual Pattern tiles in an ancestor `new` scope and a nested `new` scope separated by `accumulate`, then injects an unsupported primitive inside a referenced nested feImage Filter.
- The regression checks that the failed nested evaluation preserves the exact active Background frame, recursion-stack cleanup, both live cache entries and their pixel accounting, and reuse of both ancestor and active-scope tiles. It then unwinds the nested scopes and verifies only the exited scope's cache resources are released while the ancestor entry remains reusable.
- This complements the mixed-scope failure test by checking Pattern cache ownership and fast-path invalidation, not only Surface and temporary-pixel cleanup. Go tests have not been executed in this environment; Phase C remains OPEN.



### Filter primitive auxiliary-surface unwind protection (2026-12-15)

- Extended primitive-scoped cleanup to auxiliary temporary surfaces used by color-space conversion, Gaussian blur/morphology passes, displacement maps, blend/composite inputs, and drop-shadow processing.
- Every auxiliary allocation is registered immediately in a reverse-order cleanup list. The list is drained on both returned errors and panics; existing explicit early releases remain safe because budget release closures are idempotent.
- Primitive output ownership remains separate: successful outputs transfer to the Filter invocation's shared release list, while uncommitted output surfaces retain their own unwind guard.
- Added focused tests for auxiliary-surface cleanup on error, panic, and explicit early release followed by scope cleanup.
- Go tests have not been executed in this environment. Phase C remains OPEN.


### Filter primitive output-surface unwind protection (2026-12-15)

- Each Filter primitive now runs inside a scoped error boundary with a deferred release guard for its output surface. If primitive execution returns an error or panics after allocating the output but before committing it to the filter's shared release list, the pending output reservation is released.
- Successful primitive outputs are transferred to the filter invocation's existing reverse-order release list; its existing deferred cleanup continues to own committed intermediate results.
- The guard uses the budget's idempotent release closures, so existing explicit cleanup paths remain safe when an error is returned.
- This closes the gap between allocation and the end-of-primitive registration point, including same-document `feImage` rendering and other primitive operations.
- Go tests have not been executed in this environment. Phase C remains OPEN.


### Combined SVG reference-depth enforcement (2026-12-15)

- Runtime reference entry now uses one combined active-depth count across `<use>`, same-document `feImage`, ClipPath, Mask, and Filter. The per-kind maps remain separate for cycle detection and scoped cleanup, but they can no longer each consume the full depth allowance independently.
- Updated the depth guards in `renderNode` and Filter rendering to count all simultaneously active reference scopes before entering another reference.
- Added `reference_stack_depth_test.go` to cover combined counts, nil/empty stacks, and a mixed-mechanism stack reaching the configured limit.
- The geometry-bounds traversal retains its own `useStack` limit because it is a separate, non-rendering traversal and does not carry the render budget or other active reference scopes.
- Go tests have not been executed in this environment. Phase C remains OPEN.


### ClipPath reference-stack cleanup on abnormal unwind (2026-12-15)

- Replaced ClipPath's mixed deferred/manual recursion-key deletion with the shared `enterSVGReferenceStack` scope. All exits—including nested render errors, transform errors, allocation failures after entry, and panics—now unwind the ClipPath key through one deferred cleanup.
- Removed the redundant path-specific `delete(clipStack, ref)` calls so cleanup cannot drift when new error branches are added.
- Existing `clip_path_nested_render_error_test.go` verifies nested ClipPath keys and temporary-surface reservations are restored after a descendant error, then retries successfully with the same recursion map and budget. `reference_stack_unwind_test.go` covers error, panic, and successful completion for the shared stack scope.
- Go tests have not been executed in this environment; Phase C remains OPEN.


### Mask reference-stack cleanup on abnormal unwind (2026-12-15)

- Replaced the Mask renderer's manual recursion-key deletion on individual return paths with a scoped cleanup callback from `enterSVGReferenceStack`. The Mask reference remains active while target and mask content are rendered, and is removed on every return or panic.
- Reused the same scoped-entry primitive in the shared `renderWithSVGReferenceStack` helper used by `use` and same-document `feImage` rendering, keeping reference-stack lifetime rules consistent.
- Existing `filter_mask_clip_failure_unwind_retry_test.go` verifies nested Filter failure restores Mask/ClipPath/Filter stacks, releases temporary surfaces, and permits retry. The shared reference-stack tests cover error, panic, and success unwinding.
- Go tests have not been executed in this environment; Phase C remains OPEN.


### SVG use reference-stack cleanup on abnormal unwind (2026-12-15)

- Centralized reference-stack lifetime management in `renderWithSVGReferenceStack` and reused it for same-document `feImage` fragment rendering and `use` element instantiation.
- `use` references now remove their recursion key through deferred cleanup even when nested rendering panics, while preserving any caller-owned outer reference keys.
- Added focused tests for error, panic, and successful completion, including preservation of an outer stack entry. Go tests have not been executed in this environment; Phase C remains OPEN.


### Nested feImage reference cleanup on abnormal unwind (2026-12-15)

- Refactored same-document `feImage` fragment rendering through `renderFeImageFragment`. The helper scopes the recursion-stack key to the nested render and releases the newly allocated output surface if rendering returns an error or panics; successful output remains owned by the Filter pipeline.
- Added focused regressions for ordinary nested-render errors, panics, and successful surface handoff. These tests verify reference-stack cleanup and exact temporary-pixel accounting.
- Go execution and broader integration validation remain pending. Phase C remains OPEN.


### Pattern cache eviction after Background snapshot generation changes (2026-12-15)

- Updated `patternContextCache.getOrBuild` to retire entries for the same Background frame when their snapshot generation is stale. Retiring an entry releases its temporary-surface reservation and cache pixel accounting before a replacement tile is built.
- Stale Pattern fast-path references for that frame are cleared at the same time, preventing a long-lived Pattern object from retaining a tile from an obsolete snapshot.
- Added `pattern_context_background_generation_test.go` to build a contextual tile, advance the same Background frame through `accumulateBackgroundSurface`, and verify the next lookup replaces the tile without increasing cache entries or temporary-pixel usage. A second regression verifies eviction is limited to the changed frame and preserves current-generation entries and unrelated Background frames.
- Added a failure-path regression that advances a Background frame, forces the replacement Pattern builder to fail, and verifies stale-generation entries and fast-path references are still retired, the failed replacement releases its reservation, and a same-generation retry can subsequently succeed.
- This addresses cache-slot and temporary-surface accumulation across repeated Background updates, including failed rebuilds. The regressions are authored but have not been executed locally; `go test ./...`, `go vet ./...`, and independent SVG renderer comparison remain outstanding. Phase C and Pattern acceptance remain OPEN.


### Filter auxiliary allocation failure rollback (2026-12-15)

- Added a focused regression for a primitive that successfully registers one auxiliary surface and then fails to allocate its next surface because the shared temporary-pixel budget is exhausted.
- The test verifies that the rejected allocation returns no release callback, does not append a phantom cleanup entry, and that the primitive-scope cleanup releases the earlier reservation while preserving the pre-existing budget usage.
- This complements the existing injected-error and panic cleanup cases by exercising the actual allocation-failure boundary. The regression is committed directly to `main`; local Go execution remains outstanding. Phase C remains OPEN.


### feMerge filter color-space semantics (2026-12-15)

- Corrected `feMerge` to resolve `color-interpolation-filters` using the same primitive-over-filter inheritance rules as the other color-processing Filter primitives. The default is `linearRGB`; an explicit `sRGB` declaration remains supported.
- In linearRGB mode, each merge input is converted into a reusable, budget-accounted scratch surface before source-over compositing; the merged output is converted back to the renderer's stored sRGB representation. The scratch surface is released with the primitive's auxiliary-resource cleanup on success or failure.
- Added `filter_merge_color_interpolation_test.go` to compare the undeclared default against explicit linearRGB and sRGB using overlapping translucent flood layers, and to verify invalid interpolation values are rejected even for an empty Filter region.
- The implementation and regression are committed directly to `main`. Go runtime execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### color-interpolation-filters auto value (2026-12-15)

- Extended `filterColorInterpolation` to accept the standards-defined `auto` value. Because `auto` allows the user agent to choose either supported interpolation space, this renderer resolves it deterministically to `linearRGB`.
- Added coverage for `auto` on both the filter primitive and filter element, alongside the existing inheritance and invalid-value cases.
- The implementation and focused regression are committed directly to `main`. Runtime Go tests and independent renderer comparison remain pending; Phase C remains OPEN.


### global CSS keywords for filter color interpolation (2026-12-15)

- Extended `filterColorInterpolation` to accept CSS-wide `initial` and `unset` values. `initial` resolves to the property's initial `linearRGB` value; `unset` follows the property's inherited behavior and continues to the enclosing filter value, falling back to `linearRGB`.
- Added resolver coverage for primitive-level `initial`, primitive-level `unset` inheriting the filter setting, and filter-level `unset` falling back to the initial value.
- The implementation and focused tests are committed directly to `main`. Runtime Go tests and independent renderer comparison remain pending; Phase C remains OPEN.


### feTurbulence color interpolation (2026-12-15)

- Corrected `feTurbulence` to resolve `color-interpolation-filters` and validate the value before rendering, including when its primitive region is empty.
- The generated channel values are interpreted in the selected primitive color space. For the default `linearRGB` mode, the output is converted to the renderer's sRGB-backed premultiplied surface representation; explicit `sRGB` output remains unchanged.
- Added a deterministic render regression asserting that the default matches explicit `linearRGB` and differs from explicit `sRGB`, plus empty-region invalid-value coverage.
- Implementation, regression tests, and this roadmap update are committed directly to `main`. Runtime Go tests and independent renderer comparison remain pending; Phase C remains OPEN.

### feTurbulence stitched-frequency selection (2026-12-15)

- Corrected `stitchTiles="stitch"` base-frequency selection to compare relative changes against the lower and upper integer-cycle candidates, as required by Filter Effects 1 §9.21. The previous implementation compared absolute cycle distances, which can select the wrong candidate near the threshold.
- Added a regression at frequency `0.247` over a 10-unit tile: the specification's relative comparison selects `0.3`, whereas nearest-absolute rounding selects `0.2`.
- This is a targeted stitching correction only. The broader Perlin implementation still differs from the specification's Park–Miller PRNG, per-channel normalized gradient vectors, and lattice-selector algorithm; full algorithm conformance remains open. Runtime Go tests and reference-renderer comparison remain pending; Phase C remains OPEN.


### feTurbulence Park–Miller seed and permutation foundation (2026-12-15)

- Replaced the non-standard xorshift-based permutation shuffle with the SVG Filter Effects Park–Miller generator using Schrage's overflow-safe recurrence (a=16807, m=2147483647, q=127773, r=2836).
- Added SVG seed normalization after the existing truncation-toward-zero step: non-positive seeds are remapped into the generator's valid positive range and oversized values are capped.
- Added regression coverage for the published 10,000th-value vector (1043618065), zero/negative/extreme seed normalization, deterministic seed behavior, and the duplicated permutation-table tail.
- This is an incremental conformance foundation, not full feTurbulence conformance. The renderer still uses its simplified hash-gradient noise function and initializes channels from separate derived seeds; SVG's normalized per-channel gradient tables, one continuous random stream, exact lattice selector, and noise interpolation remain follow-up work.
- Source and tests were committed directly to main. Local Go test execution and independent SVG reference-renderer comparison remain pending; Phase C remains OPEN.


### feTurbulence normalized gradient tables and continuous channel RNG (2026-12-15)

- Replaced the interim per-channel derived-seed permutation tables with one SVG-style initialization table. A single Park–Miller stream now generates all four channel gradient tables in R, G, B, A order, followed by one shared lattice-selector shuffle.
- Gradient vectors are generated from two successive random values, reject the zero vector and vectors outside the unit circle, then normalize accepted vectors to unit length. This follows the Filter Effects reference initialization sequence.
- Added the 514-entry lookup storage and mirrored extension required by the two-dimensional lattice selector, and switched the noise lookup from hash-derived axis gradients to channel-specific normalized gradient dot products.
- Added deterministic table, seed separation, unit-vector, nonzero-vector, lattice-range, and mirrored-table regression coverage.

- Corrected octave accumulation to consume the signed Perlin result directly: `turbulence` accumulates absolute noise and `fractalNoise` accumulates signed noise. The accumulated sum is not divided by the sum of octave amplitudes; final channel conversion applies the SVG mappings (`sum` for turbulence and `sum * 0.5 + 0.5` for fractal noise), then clamps to the byte range.
- Implemented stitch-mode base-frequency adjustment before octave setup: the renderer selects an integer number of cycles across each primitive-tile axis using the smaller relative frequency change, then doubles those adjusted frequencies for successive octaves. Added table-driven tests for exact, lower/upper candidate, minimum-positive, zero, and empty-extent cases.
- Replaced modulo-based pixel wrapping with the specification's Perlin lattice algorithm: coordinates receive the `PerlinN` offset, lattice indices are adjusted against `nWrapX`/`nWrapY`, and the tile's `nWidth`/`nHeight` are subtracted before the 256-entry mask.
- Stitch metadata now includes the tile origin in its wrap thresholds. Each octave doubles the stitch dimensions and updates wrap thresholds as `2 * wrap - PerlinN`, matching the reference algorithm. Added seam-equivalence tests for both axes, all four channels, and non-zero tile origins.
- Pixel-level comparison against independent renderers remains pending.
- Remaining conformance work includes exact stitch wrap-boundary handling, Perlin coordinate offset/selector semantics, and cross-checking pixel output against independent SVG implementations. Runtime Go tests and reference-renderer comparison remain pending; Phase C remains OPEN.


### feTurbulence stitch lattice and octave output mapping (2026-12-15)

- Implemented the reference `noise2` lattice-coordinate path, including the `PerlinN` offset, `nWrapX`/`nWrapY` threshold checks, and subtraction of the stitch width/height before the lattice mask.
- Stitch wrap thresholds include the primitive tile origin. Each octave doubles the stitch dimensions and updates wrap thresholds with `2 * wrap - PerlinN`.
- Added tests for horizontal and vertical seam equality, all four color channels, non-zero tile origins, and octave stitch-state progression.
- Corrected output mapping after inspecting the normative algorithm: octave sums are not normalized by total amplitude. `turbulence` maps the absolute-noise sum directly; `fractalNoise` maps the signed sum with `sum * 0.5 + 0.5`. Final byte conversion performs clamping.
- Phase C remains OPEN pending runtime tests and independent reference-renderer pixel comparisons.


### feTurbulence baseFrequency number-pair parsing (2026-12-15)

- Replaced whitespace/comma splitting with SVG number-list parsing for `baseFrequency`.
- Supports a single value, comma-wsp pairs, and adjacent signed-number pairs (including exponent notation); rejects duplicate commas, missing values, extra values, and invalid separators.
- Added table-driven parser tests. Phase C remains OPEN pending runtime Go tests and independent renderer comparisons.


### feTurbulence deterministic reference vectors (2026-12-15)

- Added fixed-seed (`seed=17`) reference checks for the shuffled lattice selector, representative gradient vectors across all four channels, and `noise2` samples.
- These vectors protect the RNG consumption order, gradient generation, selector shuffle, and channel-specific Perlin sampling against accidental drift.
- They are deterministic implementation regression vectors, not a substitute for comparison against an independent SVG renderer. Phase C remains OPEN.


### feTurbulence rendered RGBA regression pixels (2026-12-15)

- Added single-pixel end-to-end `renderTurbulence` regression cases using seed 17, anisotropic base frequencies (0.125, 0.25), and three octaves.
- Pinned premultiplied RGBA output for both `turbulence` and `fractalNoise`, covering octave accumulation, channel mapping, alpha generation, and RGBA premultiplication in one deterministic check.
- These are internal deterministic regression fixtures; independent SVG renderer comparisons and stitched render fixtures remain outstanding. Phase C remains OPEN.


### feTurbulence stitched rendered-tile seams (2026-12-15)

- Added an end-to-end RGBA seam test that renders a non-zero-origin 16×16 stitch tile plus its far-edge samples, using four octaves and a fixed seed.
- Compares every pixel on the right edge with the left edge and every pixel on the bottom edge with the top edge, after channel mapping and alpha premultiplication.
- This extends the existing scalar-noise periodicity checks to the complete rendered image. Independent renderer comparisons and color-interpolation conformance remain outstanding; Phase C remains OPEN.


### feTurbulence filter color-space regression coverage (2026-12-15)

- Added coverage for `color-interpolation-filters` resolution on `feTurbulence`, including the default `linearRGB`, primitive override, filter inheritance, `inherit`, `initial`, and deterministic `auto` behavior.
- Added sRGB/linearRGB surface-conversion checks for known transfer-function values, alpha preservation, in-place conversion with premultiplied partial alpha, quantized round-trip tolerance, and zero-alpha clearing.
- These tests cover the color-space helpers and property resolution. Full SVG document rendering comparisons against an independent renderer remain outstanding; Phase C remains OPEN.


### feTurbulence document-level color interpolation inheritance (2026-12-15)

- Added full SVG render coverage proving that the default matches explicit filter-level `linearRGB`, primitive-level `sRGB` overrides filter-level `linearRGB`, primitive-level `linearRGB` overrides filter-level `sRGB`, and primitive `inherit` uses the filter value.
- The test also asserts that the rendered output differs between linearRGB and sRGB, exercising the feTurbulence conversion path rather than only testing property resolution.
- Independent renderer pixel comparisons remain outstanding; Phase C remains OPEN.


### feTurbulence CSS style-property inheritance regression coverage (2026-12-15)

- Added end-to-end rendered-pixel cases for `color-interpolation-filters` supplied through the SVG `style` attribute on the root, an intermediate group, the filter, and the primitive.
- Added a precedence case where primitive-level CSS `linearRGB` overrides inherited group-level CSS `sRGB`.
- The cases compare CSS style declarations against an equivalent presentation-attribute rendering, and remain pending runtime Go test execution. Phase C remains OPEN.


### Filter color-interpolation-filters definition-tree inheritance (2026-12-15)

- Added parent links to parsed SVG nodes and resolve inherited filter interpolation from the filter definition's own ancestor chain, rather than from the filtered target element.
- Carry the computed inherited `color-interpolation-filters` value through the filter pipeline while preserving primitive-level and filter-level overrides, including CSS `style` declarations.
- Added rendered-pixel regression coverage proving target-element styles do not leak into filter definitions and `defs` ancestor styles are inherited. Runtime Go test execution and independent renderer comparisons remain outstanding. Phase C remains OPEN.


### Filter execution color-space inheritance consistency (2026-12-15)

- Corrected the execution path so every color-sensitive primitive resolves `color-interpolation-filters` with the inherited value from the filter definition tree, matching the preflight validation path.
- Added a rendered integration regression chaining `feTurbulence` into `feDisplacementMap`. It compares inherited definition-tree sRGB against an equivalent explicit filter-level sRGB while the filtered target declares conflicting linearRGB.
- Runtime Go test execution and independent renderer pixel comparisons remain outstanding. Phase C remains OPEN.


### feTurbulence → feDisplacementMap interpolation-space discrimination (2026-12-15)

- Strengthened the combined primitive regression with non-uniform source artwork so displacement changes are observable in the rendered output.
- Compare inherited and explicit filter-definition `sRGB` and `linearRGB` in both cases while the filtered target declares the opposite value; assert each inherited result matches its equivalent filter-level declaration and that the two color spaces produce different pixels.
- Runtime Go test execution and independent renderer comparison remain outstanding. Phase C remains OPEN.


### feDisplacementMap linearRGB channel sampling (2026-12-15)

- Added a focused unit regression for displacement-map channel interpretation after the primitive's color-space conversion: an encoded sRGB red selector is converted to linear-light before displacement is calculated, while alpha remains unchanged by the conversion.
- The regression also checks that alpha-channel selection yields identical sampling before and after RGB conversion.
- Runtime Go test execution and independent SVG renderer comparison remain outstanding. Phase C remains OPEN.


### feColorMatrix → feDisplacementMap color-space chain (2026-12-15)

- Added an end-to-end chain where `feFlood` supplies a named map, `feColorMatrix` transforms its RGB values, and `feDisplacementMap` consumes the transformed result.
- Compare inherited definition-tree `sRGB` and `linearRGB` against equivalent explicit filter declarations while the filtered target declares the opposite value; assert both inheritance equivalence and a visible difference between interpolation spaces.
- Runtime Go test execution and independent SVG renderer comparison remain outstanding. Phase C remains OPEN.


### feColorMatrix → feComponentTransfer → feDisplacementMap chain (2026-12-15)

- Added a rendered multi-primitive regression in which a flood-generated map is transformed by `feColorMatrix`, then by an R-channel gamma `feComponentTransfer`, and finally consumed by `feDisplacementMap`.
- Verify inherited definition-tree `sRGB` and `linearRGB` against equivalent explicit filter declarations while the target declares the opposite value; assert the two color-space results differ.
- Runtime Go test execution and independent SVG renderer comparison remain outstanding. Phase C remains OPEN.


### feComponentTransfer alpha and premultiplied output (2026-12-15)

- Added helper-level regressions proving RGB is unpremultiplied before component transfer and re-premultiplied using the independently transformed alpha.
- Cover alpha reduction on a semi-transparent pixel and transparent-input behavior when RGB transfer functions have non-zero offsets.
- Runtime Go test execution and independent SVG renderer comparison remain outstanding. Phase C remains OPEN.


### feColorMatrix alpha and premultiplied output (2026-12-15)

- Added helper-level regressions proving `feColorMatrix` unpremultiplies source RGB before matrix evaluation and premultiplies the transformed RGB by the matrix-produced alpha.
- Cover alpha reduction on a semi-transparent pixel and transparent input with non-zero RGB matrix offsets, which must remain transparent.
- Runtime Go test execution and independent SVG renderer comparison remain outstanding. Phase C remains OPEN.


### feComponentTransfer table/discrete alpha boundaries (2026-12-15)

- Added pixel-level coverage for table and discrete transfer functions applied to alpha, including the table interpolation segment and the discrete upper bucket.
- Assert that RGB remains straight-color-equivalent and is re-premultiplied using the mapped alpha; pin byte rounding for both cases.
- Runtime Go test execution and independent SVG renderer comparison remain outstanding. Phase C remains OPEN.


### feComponentTransfer SVG number-list parsing (2026-12-15)

- Corrected `tableValues` parsing to follow SVG number-list separators rather than treating commas and whitespace as the only token boundaries.
- The parser now accepts comma-wsp, whitespace-separated values, and adjacent signed numbers (for example, `0.1-0.2+0.3`), including exponent notation and leading-decimal forms.
- Malformed commas, missing exponent digits, unsupported separators, non-SVG whitespace, values outside the existing numeric limit, and more than 256 entries are rejected.
- Added focused parser regressions for valid separator variants, malformed lists, and the count boundary.
- Implementation and tests are committed directly to `main`. Local Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### feColorMatrix SVG number-list parsing (2026-12-15)

- Reused a bounded SVG comma-wsp number-list parser for `feColorMatrix` values, fixing the same adjacent signed-number issue previously corrected for `feComponentTransfer tableValues`.
- Supports comma-wsp, whitespace, adjacent signed values, exponent notation, and leading-decimal numbers while rejecting malformed separators, non-SVG whitespace, excessive values, and more than 20 entries.
- Preserved the empty-value defaults for matrix, saturate, and hueRotate modes.
- Added focused valid/invalid list regressions and default-value coverage. Runtime Go test execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### feComponentTransfer gamma function coverage (2026-12-15)

- Added direct function-level regressions for gamma amplitude/exponent/offset calculations, including zero and unit input boundaries.
- Covered SVG defaults, the valid zero exponent boundary (including zero input), and rejection of negative exponents, non-finite parameters, and values beyond the configured numeric bound.
- Added a rendered-pixel helper regression applying distinct gamma functions independently to R, G, and B while preserving alpha.
- No runtime Go test execution or independent SVG renderer comparison has been performed in this environment; Phase C remains OPEN.

### feComponentTransfer table, discrete, and linear coverage (2026-12-15)

- Added table-function interpolation checks at endpoints and intermediate positions, plus the single-entry constant-table case.
- Added discrete-function interval-boundary checks, including the final input endpoint, to guard floor-based bucket selection.
- Added linear slope/intercept calculations and default-parameter identity coverage.
- These are focused unit regressions only; Go test execution and independent renderer comparison remain pending. Phase C remains OPEN.

### feComponentTransfer combined rendering regression (2026-12-15)

- Added an end-to-end SVG Render regression combining gamma on red, linear on green, table interpolation on blue, and discrete transfer on alpha in one feComponentTransfer primitive.
- The fixture explicitly selects sRGB filter interpolation and checks the resulting premultiplied pixel channels, exercising independent channel functions and alpha re-premultiplication together.
- The test source and roadmap entry are committed; runtime Go tests and external renderer comparison have not been run. Phase C remains OPEN.

### Named filter-result chaining across primitives (2026-12-15)

- Added an end-to-end Render regression where feComponentTransfer publishes a named result, an intervening feFlood changes the current result, and feColorMatrix explicitly reads the earlier named output through `in`.
- The pixel assertion verifies the color matrix consumes the referenced transformed pixels rather than the immediately preceding flood output.
- The test and roadmap are committed; runtime Go test execution and external SVG renderer comparison remain pending. Phase C remains OPEN.

### Repeated SourceAlpha and SourceGraphic references (2026-12-15)

- Added an end-to-end Render regression that snapshots SourceAlpha into a named result, changes the current filter output with feFlood, then repeatedly composites the original SourceGraphic against the saved alpha snapshot.
- The final pixel assertion checks that explicit source inputs and the named result remain stable across intervening primitives, preserving the expected quarter-alpha red output.
- Runtime Go test execution and external SVG renderer comparison remain pending. Phase C remains OPEN.

### Transparent named layers in feMerge (2026-12-15)

- Added an end-to-end sRGB Render regression that merges two half-transparent named flood results followed by a fully transparent named result.
- The assertion checks the premultiplied output channels and alpha, ensuring a transparent final merge node leaves the preceding composite unchanged.
- Runtime Go test execution and external SVG renderer comparison remain pending. Phase C remains OPEN.

### linearRGB named-result chaining across primitives (2026-12-15)

- Added an end-to-end Render regression with two consecutive feComponentTransfer primitives under linearRGB; the first stores a named result and the second explicitly consumes it.
- The first primitive halves linear-light red and the second squares that intermediate value, distinguishing correct linear-light conversion from applying the operations to encoded sRGB values. Green and blue pass through as controls.
- Runtime Go test execution and external SVG renderer comparison remain pending. Phase C remains OPEN.

### linearRGB color-matrix to named component-transfer chain (2026-12-15)

- Added an end-to-end Render regression that applies zero-saturation feColorMatrix in linearRGB, stores the result, and feeds it explicitly into a following feComponentTransfer primitive.
- The test checks the Rec.709 luminance-derived gray channels and halves only green in linear-light space, exercising color-space conversion at both primitive boundaries while preserving alpha.
- Runtime Go test execution and external SVG renderer comparison remain pending. Phase C remains OPEN.

### linearRGB color-matrix named-result chaining (2026-12-15)

- Added an end-to-end Render regression chaining two `feColorMatrix` primitives through an explicit named result under both `linearRGB` and `sRGB`.
- Each matrix halves red independently. The expected final red channel distinguishes linear-light conversion at each primitive boundary from encoded-channel processing; green, blue, and alpha are controls.
- Runtime Go test execution and independent SVG renderer comparison remain outstanding. Filter Background Inputs Phase C remains OPEN.

### Background filter inputs without an active new scope (2026-12-15)

- Added an end-to-end backdrop-only `feComposite` regression that consumes `BackgroundImage` and `BackgroundAlpha` without any active `enable-background:new` scope.
- Assert that the target remains transparent black and that source planning does not allocate SourceGraphic for this graph.
- Runtime Go execution and independent SVG renderer comparison remain outstanding. Filter Background Inputs Phase C remains OPEN.
 
### Unavailable nested backdrop scope through accumulate (2026-12-15)

- Added an end-to-end regression for BackgroundImage and BackgroundAlpha reads beneath an unavailable nested `enable-background:new` scope with an intervening `accumulate` group.
- Asserted that the outer backdrop remains unchanged and that active-scope selection does not fall through to the available ancestor.
- Runtime Go execution and independent SVG renderer comparison remain outstanding. Filter Background Inputs Phase C remains OPEN.

 
### Shared Filter dual backdrop-input isolation (2026-12-15)

- Added a Render regression reusing one Filter definition across sibling `enable-background:new` scopes with distinct backdrop alpha values.
- The Filter reads BackgroundAlpha and BackgroundImage in the same primitive chain; the test repeats in reversed sibling order to detect cross-scope stale snapshot reuse.
- Runtime Go execution and independent SVG renderer comparison remain outstanding. Filter Background Inputs Phase C remains OPEN.

 
### Filter invocation pins paired backdrop-input surface (2026-12-15)

- Filter input lookup now captures the actual backdrop surface on first BackgroundImage/BackgroundAlpha access, not merely the mutable scope-context pointer.
- BackgroundImage and the lazily generated BackgroundAlpha therefore derive from the same surface for the entire Filter invocation, even if nested rendering changes context fields.
- Go runtime tests and independent renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### BackgroundAlpha cleanup after a later Filter primitive fails (2026-12-15)
- Added a regression where an early primitive materializes BackgroundAlpha successfully and a later primitive fails due to an unresolved input.
- The test checks transactional destination behavior, invocation-scoped temporary-surface release, preservation of the pinned backdrop, and successful retry using the same budget after correcting the input.
- Runtime Go tests and independent SVG renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.

### Unavailable nested BackgroundAlpha in feBlend (2026-12-15)

- Added `TestUnavailableNestedNewScopeBlendDoesNotReadAncestorBackgroundAlpha` to `background_filter_inputs_test.go`.
- The multiply-blend fixture distinguishes transparent-black fallback from an incorrect ancestor-alpha lookup: unavailable BackgroundAlpha preserves the blue source, while an opaque alpha-only ancestor input would produce black.
- Runtime Go execution and independent SVG renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.

### Unavailable nested BackgroundAlpha in feComposite (2026-12-15)

- Added `TestUnavailableNestedNewScopeCompositeDoesNotReadAncestorBackgroundAlpha` to `background_filter_inputs_test.go`.
- Covers the SVG-level `feComposite operator="in"` path: an unavailable nearest nested background scope must supply transparent black rather than alpha from a more distant ancestor.
- Runtime Go execution and independent SVG renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.

### Unavailable nested BackgroundAlpha in feMerge (2026-12-15)

- Added `TestUnavailableNestedNewScopeMergeDoesNotReadAncestorBackgroundAlpha` to `background_filter_inputs_test.go`.
- Exercises explicit `feMergeNode in="BackgroundAlpha"` resolution inside an unavailable nearest new scope; transparent-black fallback must not expose a more distant opaque ancestor.
- Runtime Go execution and independent SVG renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.

### Mixed unavailable backdrop inputs in feMerge (2026-12-15)

- Added `TestUnavailableNestedNewScopeMergeDoesNotReadAncestorBackgroundImageOrAlpha`, combining SourceGraphic, BackgroundImage, and BackgroundAlpha nodes in one merge under an unavailable nested new scope.
- Confirms the combined multi-node path must not expose the more distant opaque ancestor through either backdrop input. Runtime validation remains pending; Filter Background Inputs Phase C remains OPEN.

### Unavailable nested background scope inside an feImage target (2026-12-15)

- Added `TestNestedFeImageUnavailableNewScopeDoesNotReadCallerBackgroundAlpha` to verify that an SVG fragment rendered by `feImage` cannot use the caller's available BackgroundAlpha when its own nearest `enable-background="new"` scope is unavailable.
- This covers background-frame isolation at the nested SVG-fragment boundary. Runtime validation remains pending; Filter Background Inputs Phase C remains OPEN.

### Nested feImage isolation for both backdrop inputs (2026-12-15)

- Added `TestNestedFeImageUnavailableNewScopeDoesNotReadCallerBackgroundImageOrAlpha`.
- The nested SVG target reads BackgroundImage and BackgroundAlpha in sequential composite primitives under an unavailable nearest new scope; neither may fall through to the caller's available red backdrop.
- Runtime validation remains pending; Filter Background Inputs Phase C remains OPEN.

### Caller backdrop snapshot after nested feImage follow-up primitives (2026-12-15)

- Added `TestNestedFeImageFollowupPrimitivesKeepCallerBackdropSnapshot`: after nested SVG fragment evaluation, subsequent caller-side composites read both BackgroundImage and BackgroundAlpha and must continue using the original invocation snapshot.
- Runtime validation remains pending; Filter Background Inputs Phase C remains OPEN.

### Nested feImage BackgroundAlpha snapshot allocation failure (2026-12-15)

- Added a budget-boundary regression that allows the outer feImage surface and nested SourceGraphic, then forces allocation of the nested BackgroundAlpha snapshot to fail.
- Verify transactional output, temporary-surface release, restoration of caller background/reference stacks, and successful retry after capacity recovery. Runtime validation remains pending; Filter Background Inputs Phase C remains OPEN.

### Nested feImage BackgroundImage-first partial allocation rollback (2026-12-15)

- Added a nested Filter regression that successfully reads BackgroundImage and allocates its first primitive result, then fails while materializing BackgroundAlpha under a precise temporary-surface budget.
- Check rollback of outer/nested reservations, caller backdrop/context, reference stacks, and destination pixels, followed by a successful retry after capacity recovery. Runtime validation remains pending; Filter Background Inputs Phase C remains OPEN.

### Nested feImage dual-input cache refresh after late failure (2026-12-15)

- Added a regression that reads both BackgroundImage and BackgroundAlpha in a nested feImage target, then fails a later primitive allocation after both inputs have been consumed.
- Mutate backdrop color and alpha before retrying the same graph; require the retry to produce the new opaque green result, proving invocation-local input caches and surfaces do not leak across failed calls. Runtime validation remains pending; Filter Background Inputs Phase C remains OPEN.


### Unavailable backdrop fallback cache budget regression (2026-12-15)

- Added `background_unavailable_inputs_reuse_fallback_budget_test.go` to exercise repeated `BackgroundImage` / `BackgroundAlpha` reads without an active `enable-background="new"` scope.
- The exact temporary-pixel allowance accounts for two 2×2 primitive outputs and one shared transparent fallback. Reversed input order across consecutive primitives verifies the fallback is reused rather than repeatedly allocated; the fixture selects sRGB interpolation to exclude linearRGB conversion work from that accounting.
- This closes a focused source-level budget-coverage gap only; it does not close Filter Background Inputs Phase C. Go execution, full-suite/vet validation, and independent SVG 1.1 renderer comparison remain pending.


### Unavailable backdrop fallback late-failure cleanup and retry (2026-12-15)

- Added `background_unavailable_fallback_late_failure_retry_test.go`: a Filter first consumes BackgroundImage and BackgroundAlpha with no active new scope, then fails on a later unresolved named input.
- The regression checks transactional destination behavior, release of the shared transparent fallback and primitive/source surfaces, restoration of the caller's pixel-budget baseline and Filter recursion stack, and successful retry after repairing only the invalid input.
- This extends fallback cache coverage from successful repeated reads to late-error cleanup. Runtime Go validation and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### feMerge unavailable backdrop fallback late-failure recovery (2026-12-15)

- Added `background_feMerge_unavailable_fallback_late_failure_retry_test.go`: an initial `feMerge` consumes both unavailable backdrop inputs and publishes a named result before a later primitive fails on an unresolved input.
- Checks that the merge surface and shared transparent fallback are released on failure, destination pixels remain transactional, the caller's pixel-budget baseline and Filter stack are restored, and the graph can be retried with the same budget after fixing only the later input.
- This closes a path-specific error-cleanup coverage gap for `feMerge`; it does not close Filter Background Inputs Phase C. Runtime Go validation and independent SVG 1.1 renderer comparison remain outstanding.


### Unavailable backdrop feMerge linearRGB fallback allocation boundary (2026-12-15)

- Added `background_feMerge_unavailable_linear_rgb_fallback_budget_test.go` to combine unavailable `BackgroundImage` / `BackgroundAlpha` lookups, repeated merge nodes, and linearRGB conversion under an exact temporary-pixel allowance.
- The test permits only the merge result, a single shared transparent fallback, and the reusable linearRGB scratch surface. This complements the existing sRGB fallback reuse test and active-backdrop linearRGB merge tests, while checking transparent-black pixels and full budget/stack cleanup.
- This is a focused source-level coverage increment, not Phase C completion; Go execution and independent renderer comparison remain outstanding.


### Unavailable backdrop feMerge subregion and named-result replacement (2026-12-15)

- Added `background_feMerge_unavailable_subregion_named_result_redefinition_test.go` to combine three behaviors not previously asserted in one fixture: unavailable backdrop fallback for both background keywords, a non-empty primitive subregion, and replacement of an earlier non-empty named result.
- A subsequent merge consumes the redefined name and must see only the transparent fallback within the replacement subregion, not stale pixels from the earlier flood result.
- This is source-level coverage only; runtime Go validation and independent renderer comparison remain outstanding. Filter Background Inputs Phase C remains OPEN.


### Three-level feImage innermost dual backdrop input interaction (2026-12-15)

- Added a three-level nested feImage regression where the innermost filter consumes both `BackgroundImage` and `BackgroundAlpha` (with a named intermediate), the middle filter separately consumes `BackgroundImage`, and the outer filter consumes `BackgroundAlpha`.
- Compared with a control that removes only the innermost filter, checking that its dual backdrop reads measurably affect the final result. This closes a depth/channel cross-product gap not covered by the previous three-level alternating-input fixture, which read only BackgroundAlpha at the innermost level.
- Runtime Go validation and independent SVG 1.1 renderer comparison remain outstanding; Phase C remains OPEN.


### Unavailable nearest new scope inherited by nested feImage (2026-12-15)

- Added a regression crossing unavailable-scope shadowing with nested feImage rendering: an available outer red backdrop is shadowed by an unavailable nearest new scope, and a referenced target's nested filter requests both backdrop inputs.
- The filtered nested feImage must not reveal the outer ancestor backdrop; a control without the nested target filter distinguishes transparent fallback from a broken/empty feImage reference.
- This extends direct-filter unavailable-scope tests into the nested feImage evaluation path. Runtime Go validation and independent SVG 1.1 renderer comparison remain outstanding; Phase C remains OPEN.


### Repeated nested feImage new-scope snapshot restoration (2026-12-15)

- Added a repeated-reference regression in which an outer half-alpha backdrop Filter evaluates the same feImage target twice; the referenced target opens an independent new scope with an opaque backdrop and reads BackgroundAlpha internally.
- The caller then consumes BackgroundAlpha after the nested renders. Its expected output checks that nested scope teardown restores the caller's original snapshot rather than leaving the nested opaque snapshot active or cached for the next reference.
- Runtime Go validation and independent SVG 1.1 renderer comparison remain outstanding; Filter Background Inputs Phase C remains OPEN.


### Repeated nested feImage dual-input isolation (2026-12-15)

- Added a second regression for consecutive references to the same nested target, where its own new scope runs a Filter that consumes both BackgroundAlpha and BackgroundImage.
- The two feImage results are XOR-composited: equivalent isolated renders should cancel, leaving the caller's original backdrop unchanged. This tests both repeatability and isolation of nested snapshots across repeated references.
- Local Go execution and SVG 1.1 reference-renderer comparison remain pending. Filter Background Inputs Phase C remains OPEN.


### Nested feImage sibling Filters consume separate backdrop inputs (2026-12-15)

- Added a referenced target with one new backdrop scope and two sibling filtered children. One child Filter reads BackgroundAlpha; the other independently reads BackgroundImage.
- Two consecutive feImage references to that target are XOR-compared. Identical nested rendering should cancel while preserving the caller's original half-alpha backdrop, covering consistency across multiple Filter invocations inside one referenced target.
- Runtime Go validation and independent SVG 1.1 renderer comparison remain outstanding; Filter Background Inputs Phase C remains OPEN.


### Nested feImage sibling Filter backdrop progression (2026-12-15)

- Added `background_nested_feimage_sibling_snapshot_progression_test.go` with `TestNestedFeImageSiblingFiltersObservePublishedBackdropProgression`.
- The nested target opens one `enable-background="new"` scope seeded by a half-alpha backdrop. Its first sibling Filter consumes `BackgroundAlpha` and publishes a filtered contribution; the following sibling Filter reads `BackgroundAlpha` again.
- A paired render omits only the first sibling. Pixel-alpha assertions require the second sibling's result to reflect the first sibling's completed publication, distinguishing a refreshed scope snapshot from stale per-target or per-reference reuse.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### Nested feImage sibling BackgroundImage progression (2026-12-15)

- Added `background_nested_feimage_sibling_background_image_progression_test.go` with `TestNestedFeImageSiblingFilterReadsUpdatedBackgroundImage`.
- A nested referenced target seeds its own new backdrop scope. Its first sibling Filter reads `BackgroundAlpha` and publishes a blue contribution; the following sibling Filter reads `BackgroundImage` and masks a green source against the updated backdrop.
- A paired render omits the first sibling. The final captured RGBA output must increase in both alpha and green contribution when the first sibling is present, detecting stale nested `BackgroundImage` snapshots independently of the existing alpha-only progression coverage.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### Nested feImage sibling feMerge backdrop publication (2026-12-15)

- Added `background_nested_feimage_sibling_femerge_publication_test.go` with `TestNestedFeImageSiblingFeMergePublishesBackdropForFollowingFilter`.
- The referenced target opens a new backdrop scope. Its first sibling Filter uses `feMerge` to combine `BackgroundAlpha` and `SourceGraphic`; a following sibling Filter consumes `BackgroundImage` through `feComposite`.
- A paired render omits the feMerge sibling. The captured final RGBA pixel must gain both alpha and green contribution when the merge sibling is present, checking that the merge output is published before the next sibling's backdrop snapshot is acquired.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### Nested feImage sibling feTile BackgroundImage progression (2026-12-15)

- Added `background_nested_feimage_sibling_fetile_background_image_progression_test.go` with `TestNestedFeImageSiblingFeTileReadsPublishedBackgroundImage`.
- The referenced target opens a new backdrop scope. Its first sibling Filter publishes a blue contribution through `feMerge`; the next sibling Filter tiles `BackgroundImage` across the filter region.
- A paired render omits the publishing sibling. The captured pixel must gain both alpha and blue contribution when the publisher is present, checking that `feTile` consumes the refreshed nested backdrop rather than a stale snapshot or the previous primitive's region.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### Nested feImage sibling feTile BackgroundAlpha progression (2026-12-15)

- Added `background_nested_feimage_sibling_fetile_background_alpha_progression_test.go` with `TestNestedFeImageSiblingFeTileReadsPublishedBackgroundAlpha`.
- The nested target opens a new backdrop scope. A first sibling Filter publishes a blue contribution through `feMerge`; the following sibling tiles `BackgroundAlpha` and uses that named tile result as the alpha mask for its green SourceGraphic.
- A paired render omits the publisher. The captured pixel must gain both alpha and green contribution when the publisher is present, covering the alpha-only feTile path against the refreshed nested backdrop.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### Nested SVG Mask dual background-input isolation (2026-12-15)

- Added `background_nested_svg_mask_dual_background_inputs_isolation_test.go` with `TestNestedSVGMaskFilterConsumesBothBackgroundInputsWithoutPublishingMaskSurface`.
- The nested SVG Mask content Filter consumes `BackgroundImage` and then `BackgroundAlpha` in a two-stage `feComposite` graph while rendering into the Mask's offscreen surface.
- A paired render without the Mask-content Filter must differ inside the nested viewport, while pixels outside that viewport remain identical. A following ancestor Filter also reads `BackgroundAlpha`, checking that Mask intermediates do not leak into the ancestor backdrop.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### Pattern-content feTile dual-input generation refresh (2026-12-15)

- Added `background_pattern_fetile_dual_input_generation_refresh_test.go` with `TestPatternContentFeTileRefreshesBothBackgroundInputsAfterBackdropChanges`.
- The Pattern content Filter tiles `BackgroundImage` with `feTile`, gates SourceGraphic with that tile, and then gates the result with `BackgroundAlpha`. The fixture paints the same contextual Pattern before and after an opaque backdrop contribution changes the active background generation.
- The paired render must produce a different final pixel after the backdrop mutation, and the mutated result must be opaque blue. This combines Pattern cache invalidation, feTile's full-region backdrop source, and both background channels in one render-level regression.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### feImage nested contextual Pattern feTile dual-background inputs (2026-12-15)

- Added `background_feimage_contextual_pattern_fetile_dual_inputs_test.go` with `TestFeImageNestedPatternFeTileReadsBothBackgroundInputsInPrivateScope`.
- The referenced nested SVG renders a contextual Pattern whose content Filter first tiles `BackgroundImage`, blends that tile with SourceGraphic, and then composites against `BackgroundAlpha`.
- A paired render without the nested Filter checks that Pattern marks change while transparent Pattern gaps remain unchanged. This extends the existing feImage contextual-Pattern dual-input case with feTile and checks that the tiled backdrop is consumed within the referenced SVG's private rendering scope.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### Nested Pattern generation refresh and scope unwind (2026-12-15)

- Added `background_nested_pattern_generation_scope_unwind_test.go` with `TestNestedBackgroundGenerationRefreshReleasesChildPatternTilesAndRestoresParentCache`.
- The test builds a contextual Pattern tile in an outer `enableBackground:new` frame, enters a nested new frame, builds a second tile, publishes a backdrop contribution to advance the child frame generation, and requires the child Pattern to rebuild rather than reuse its stale tile.
- On nested-scope exit, the child-generation tile and child backdrop must be released, the child Pattern fast path must be cleared, and the exact outer Pattern tile must remain reusable. Final root-scope unwind must return all temporary pixel and cache accounting to zero.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.

- Extended the nested Pattern generation/scope-unwind regression to invoke the outer scope's restore closure while the child scope is still active. The test requires this out-of-order restore attempt to leave the child frame, both cache entries, and all reservations untouched; the same outer closure must then successfully restore after the child exits.


### Background snapshot restore across nested new scope (2026-12-15)

- Added `background_snapshot_restore_nested_scope_test.go` with `TestBackgroundSnapshotRestoreWaitsForNestedNewScope`.
- The test creates an owner backdrop, a private snapshot frame, and then a normal nested `enable-background:new` frame. It invokes the snapshot restore closure while the child frame is active and verifies that all three frame/surface ownership relationships and the temporary-pixel reservation remain unchanged.
- After restoring the child, the same snapshot closure must restore the owner and release only the snapshot surface; the final owner restore must release the remaining reservation. This complements the existing snapshot-within-snapshot out-of-order restore case.
- Source-level regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending; Filter Background Inputs Phase C remains OPEN.


### Snapshot restore across a nested accumulate scope (2026-12-15)

- Added `background_snapshot_restore_accumulate_scope_test.go` with `TestBackgroundSnapshotRestoreWaitsForNestedAccumulateScope`.
- The test pushes a sharing `enable-background:accumulate` frame above a private Background snapshot, attempts the snapshot restore out of order, and verifies that the active child retains access to the snapshot-owned surface without mutating the original owner surface.
- After the accumulate frame exits, retrying the same restore closure must release only the private snapshot and return to the original owner; all temporary pixel reservations must return to zero.
- This complements the mixed-frame nested `new` scope test by covering a child frame that aliases rather than allocates the active backdrop. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.


### Snapshot restore across mixed accumulate/new descendants (2026-12-15)

- Added `background_snapshot_restore_mixed_descendants_test.go` with `TestBackgroundSnapshotRestoreWaitsForMixedAccumulateAndNewScopes`.
- The test creates an owner and private snapshot, then nests an `enable-background:accumulate` frame followed by an independently allocated `enable-background:new` frame. It attempts the same snapshot restore while both descendants are active, after only the `new` descendant exits, and finally after the accumulate descendant exits.
- Each intermediate state checks frame identity, shared versus private surface ownership, and exact temporary-pixel reservations. The final unwind must release every allocation and restore the original owner.
- Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.


### Pattern cache lifetime during deferred snapshot restoration (2026-12-15)

- Added `background_snapshot_restore_pattern_cache_lifecycle_test.go` with `TestDeferredSnapshotRestorePreservesPatternCacheUntilSnapshotExit`.
- The regression creates owner, private snapshot, and nested-new Background surfaces alongside contextual Pattern cache tiles keyed to each frame. An out-of-order snapshot restore must leave all live entries and reservations untouched; unwinding the nested-new frame invalidates only its entry, while the snapshot entry remains reusable until the snapshot itself exits.
- Final render-cache close and owner-scope restoration must release every remaining tile and surface. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.


### Snapshot allocation failure preserves owner Pattern cache (2026-12-15)

- Added `background_snapshot_allocation_failure_pattern_cache_retry_test.go` with `TestBackgroundSnapshotAllocationFailurePreservesOwnerPatternCacheForRetry`.
- The test establishes an owner Background surface and a contextual Pattern cache entry, forces the next snapshot allocation over the temporary-pixel limit, and verifies the failed attempt leaves the owner frame, cache tile, fast-path references, and reservation unchanged.
- It then retries with the real reservation baseline, verifies the snapshot can be created and restored without disturbing the owner cache, and checks final cleanup returns all reservations to zero. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.

- Added `background_snapshot_allocation_failure_pattern_cache_retry_test.go` with `TestBackgroundSnapshotAllocationFailurePreservesOwnerPatternCacheForRetry`.
- The regression keeps an owner Background surface, a contextual Pattern tile, and a Pattern fast-path reference live while forcing a subsequent private snapshot allocation to fail at the temporary-pixel limit. It checks the failure leaves the owner/cache state intact, then retries successfully after restoring the budget baseline.
- The successful snapshot must unwind without invalidating the owner Pattern entry; closing the render cache and owner scope must release all resources. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.

### Stale Pattern generation invalidation when replacement allocation fails (2026-12-15)

- Added `pattern_context_cache_background_generation_allocation_failure_test.go` with `TestPatternCacheInvalidatesStaleBackgroundGenerationWhenReplacementAllocationFails`.
- The regression begins with a cached Pattern tile and fast-path reference for one Background generation, advances the frame, and forces allocation of a larger replacement tile to fail after stale-generation invalidation. It verifies the obsolete entry and fast-path references are still released even though the replacement cannot be published.
- After synthetic budget pressure is released, the new generation must allocate and cache successfully, and cache shutdown must return all reservations to zero. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.

### Frame-scoped Pattern eviction during failed generation replacement (2026-12-15)

- Added `pattern_context_cache_failed_generation_frame_scope_test.go` with `TestPatternCacheFailedGenerationReplacementEvictsOnlyStaleEntriesForItsFrame`.
- The regression creates stale and current entries for one Background frame, a live entry for a different frame, and a non-Background entry. It then advances the first frame and forces its larger replacement allocation to fail under temporary-pixel pressure.
- It verifies that only the stale generation and its fast-path owner are evicted; the current generation, other Background frame, and non-Background cache entry remain intact with their reservations. Releasing pressure and closing the cache must return all temporary pixels to zero. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.

### Nested Snapshot out-of-order restore with frame-owned Pattern caches (2026-12-15)

- Added `background_nested_snapshot_out_of_order_pattern_cache_test.go` with `TestNestedSnapshotOutOfOrderRestorePreservesAncestorPatternCacheOwnership`.
- The regression creates owner, outer-snapshot, and inner-snapshot Background frames, each with its own Pattern cache tile. It attempts the outer restore while the inner snapshot is active and verifies the restore is deferred without releasing or replacing any frame's cache entry.
- After restoring the inner and retrying the outer closure, only the corresponding snapshot-owned Pattern entries and surfaces may be released; the owner cache must remain reusable until render-cache shutdown. Final cleanup must return all temporary pixel reservations to zero. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.

### Nested Snapshot allocation failure preserves outer Pattern cache (2026-12-15)

- Added `background_nested_snapshot_allocation_failure_pattern_cache_retry_test.go` with `TestNestedSnapshotAllocationFailurePreservesOuterPatternCacheForRetry`.
- The regression establishes an owner frame and a successful outer private snapshot, each with a contextual Pattern tile and fast-path owner, then forces a second nested snapshot allocation to fail at the temporary-pixel limit.
- It verifies the failed inner allocation leaves the active outer snapshot, both cache entries, fast-path references, and existing reservations unchanged. After restoring the budget baseline, a nested snapshot retry must create and release only its own resources; the outer and owner cache entries must remain intact through their respective restores. Final cleanup checks all temporary reservations and fast-path references are released. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.

### Snapshot dual-input Filter failure preserves owner Pattern cache (2026-12-15)

- Added `background_snapshot_dual_inputs_pattern_cache_failure_retry_test.go` with `TestSnapshotDualBackgroundInputsFailureRetryPreservesPatternOwnerCache`.
- The regression creates an owner Background surface and contextual Pattern cache entry, then pushes a private snapshot. It mutates the owner backdrop after the snapshot is captured and exercises a nested Filter that reads both `BackgroundImage` and `BackgroundAlpha` before a deliberate late unsupported primitive.
- The failed Filter must not publish partial destination pixels, mutate the private snapshot, disturb the owner Pattern cache/fast path, or leak Filter/reference scopes. Removing only the late failure must allow a successful retry against the same snapshot. Restoring the snapshot must preserve the owner cache; final cache/scope cleanup must return all temporary reservations to zero. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.


### Phase C — transformed Background snapshot regression (2026-12-15)

- Added `background_snapshot_transformed_region_test.go` to verify that a private Background snapshot preserves the owner's rotated/translated explicit-region mapping, clipped device bounds, and published pixels.
- The regression checks pixel-center membership before and after snapshot creation, then verifies snapshot restoration and temporary-surface cleanup.
- Phase C remains in progress. Local Go tests/vet and independent SVG 1.1 renderer comparison have not been run; GitHub Actions runner allocation remains non-blocking per the temporary development waiver.


### Phase C — transformed feImage explicit-region isolation (2026-12-15)

- Added `background_transformed_nested_feimage_explicit_region_snapshot_test.go` to combine a rotated nested SVG target, explicit `enable-background:new` region, nested BackgroundImage consumption, and caller-side BackgroundAlpha consumption through `feImage`.
- The regression requires nested rendering to affect the referenced image without changing the caller's BackgroundAlpha snapshot.
- Runtime validation and independent renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — explicit-region snapshot surface isolation (2026-12-15)

- Fixed `pushBackgroundSnapshot` so private snapshots copy only pixels accepted by the owner's explicit Background region; regionless snapshots continue to copy the complete intersecting surface.
- Added a regression that poisons owner pixels outside the declared region and verifies they cannot enter the private snapshot, including restoration and temporary-surface cleanup.
- This closes a concrete data-isolation gap in snapshot creation. Phase C remains open pending runtime Go validation and independent SVG 1.1 renderer comparison.


### Phase C — nested transformed-region snapshot isolation (2026-12-15)

- Added a two-level snapshot regression for a rotated explicit Background region. It injects out-of-region pixels into the outer snapshot before creating the inner one and verifies the second copy independently clips them.
- Both snapshot levels must preserve the exact region mapping and unwind without leaking temporary surfaces. Phase C remains open pending runtime validation and independent renderer comparison.


### Phase C — transformed snapshot isolation through accumulate descendants (2026-12-15)

- Added coverage for creating a nested private snapshot while the active scope is a sharing `accumulate` descendant of a transformed-region snapshot.
- The regression injects an out-of-region pixel through the shared surface alias and verifies the nested snapshot still clips to the nearest `new` frame's inherited transformed region, then unwinds all scopes without leaks. Phase C remains open pending runtime validation and independent renderer comparison.


### Phase C — nested snapshot after accumulate publication (2026-12-15)

- Added a regression proving a nested snapshot created from an `accumulate` descendant captures the completed contribution from its nearest `new` ancestor at the updated generation.
- The test also checks transformed explicit-region clipping, non-publication into the original owner, ordered scope restoration, and zero residual temporary-pixel reservations. Phase C remains open pending runtime validation and independent renderer comparison.


### Phase C — allocation retry after accumulate publication (2026-12-15)

- Added failure/retry coverage for nested snapshot allocation after an `accumulate` child has published into an outer private snapshot.
- The regression checks preservation of the published pixels, generation, active stack, and Pattern cache ownership across budget exhaustion, then verifies a successful retry captures the same published backdrop and releases all resources on unwind. Phase C remains open pending runtime validation and independent renderer comparison.


### Phase C — Pattern cache invalidation on accumulate generation change (2026-12-15)

- Added a lifecycle regression for replacing a Pattern cache tile after an `accumulate` publication advances its owning Background generation.
- Coverage includes stale entry reclamation, fast-path invalidation, current-generation tile retention across scope restore, and final pixel-budget cleanup. Phase C remains open.


### Phase C — repeated Pattern generation reclamation (2026-12-15)

- Added three-generation `accumulate` publication coverage to ensure stale contextual Pattern tiles, fast-path owners, and pixel reservations are reclaimed on every generation transition while the newest tile survives scope restoration. Phase C remains open.


### Phase C — sibling Background Pattern cache isolation (2026-12-15)

- Added regression coverage for sequential sibling `new` scopes with identical initial generations and Pattern raster inputs. Scope teardown must invalidate only the exiting sibling's cache and fast path while preserving the root frame's reusable cache. Phase C remains open.


### Phase C — shared contextual Pattern across sibling backdrop snapshots (2026-12-15)

- Added `background_shared_contextual_pattern_sibling_snapshot_test.go` with `TestSharedContextualPatternReadsEachSiblingBackgroundSnapshot`.
- The end-to-end SVG fixture reuses one contextual Pattern definition in two sibling `enable-background:new` scopes whose prior backdrop alpha differs. Pattern child content applies a Filter that reads `BackgroundAlpha`; pixel assertions distinguish each sibling's own snapshot.
- This complements synthetic cache-identity and fast-path lifecycle tests with renderer-level Pattern/Filter/Background integration coverage.
- Source regression is committed, but runtime Go execution and independent renderer comparison remain pending. Phase C remains OPEN.


### Phase C — shared contextual Pattern BackgroundImage isolation (2026-12-15)

- Added `background_shared_contextual_pattern_sibling_image_test.go` with `TestSharedContextualPatternReadsEachSiblingBackgroundImage`.
- The fixture shares one contextual Pattern definition across sibling `enable-background:new` scopes with different backdrop colors. Pattern content uses a Filter reading `BackgroundImage`; pixel assertions distinguish the per-scope snapshots.
- This complements the sibling `BackgroundAlpha` regression by covering the full backdrop image input.
- Source regression committed directly to `main`. Runtime Go validation and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Phase C — shared Pattern dual backdrop inputs across sibling scopes (2026-12-15)

- Added `background_shared_contextual_pattern_dual_inputs_sibling_test.go` with `TestSharedContextualPatternRefreshesBothBackdropInputsAcrossSiblings`.
- The same contextual Pattern definition is rendered in sibling Background scopes with distinct backdrop colors and alpha values; Pattern content's Filter consumes both `BackgroundAlpha` and `BackgroundImage`.
- Forward and reverse sibling traversal must produce identical pixels, while the two targets must retain distinct backdrop-dependent results.
- Source regression committed directly to `main`. Runtime validation and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Phase C — shared Pattern across nested Background scopes (2026-12-15)

- Added `background_shared_contextual_pattern_nested_scope_test.go` with `TestSharedContextualPatternUsesNearestNestedBackgroundSnapshot`.
- The same contextual Pattern definition is sampled in an outer and nested `enable-background:new` scope. Pattern content consumes both `BackgroundAlpha` and `BackgroundImage`; pixel assertions distinguish the nested backdrop from the outer snapshot.
- Runtime Go validation and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Phase C — nested new/accumulate/new Pattern cache unwind (2026-12-15)

- Added `background_nested_new_accumulate_new_pattern_cache_test.go` to exercise one shared contextual Pattern across an outer `new` scope, an `accumulate` descendant, a nested `new` scope, and an inner `accumulate` publication.
- Coverage checks nearest-new cache identity, inner-generation tile replacement, preservation of the outer tile after ordered unwind, and complete cache/temporary-pixel cleanup.
- Runtime Go validation and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Phase C — nested Pattern Filter failure and retry ownership (2026-12-15)

- Added `background_nested_pattern_filter_failure_retry_cache_test.go` to exercise a nested contextual Pattern build failure caused by an unsupported Filter primitive while an ancestor Pattern cache entry remains live.
- The regression repairs the nested Filter and retries against the same cache/Background frames, then verifies that inner-scope teardown releases only nested entries and leaves the ancestor tile reusable.
- Runtime Go validation and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Phase C — nested Pattern partial parent failure and completed-child reuse (2026-12-15)

- Added `background_nested_pattern_parent_partial_failure_test.go`: a nested Pattern tile completes in an inner Background scope, then a later unsupported parent content node aborts the parent tile build.
- The regression checks that the child entry survives the parent failure, is reused on parent retry, and that inner-scope unwind evicts both nested entries without disturbing the outer scope.
- Runtime Go validation and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Phase C — Pattern build spanning a Background generation transition (2026-12-15)

- Hardened Pattern cache publication: after a tile builder returns, the cache verifies that the nearest-new Background frame and generation still match the key captured before rasterization.
- Added a regression that advances the frame generation from inside the builder, requires the mixed-generation tile reservation to be rolled back without publishing an entry/fast path, then verifies a clean retry under the current generation.
- Runtime Go validation and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Phase C — stale Pattern cache lookup after Background generation advance (2026-12-15)

- Hardened `patternContextCache.getOrBuild` to validate the active Background frame and generation before any cache lookup, not only after a tile builder returns. This closes the interval between contextual-key creation and cache access: an old key can no longer return a tile from an obsolete snapshot.
- When the active frame is unchanged but its generation has advanced, stale entries and fast-path references are reclaimed against the frame's current generation before the stale lookup is rejected. A key for a different active frame is rejected without evicting entries belonging to a suspended ancestor snapshot.
- Added `pattern_context_cache_stale_generation_hit_test.go` to cover stale cache-hit rejection, reservation/fast-path reclamation, current-generation recovery, and final cleanup.
- Corrected `pattern_context_cache_generation_changes_during_build_test.go` so its budget explicitly points at the Background frame being tested; this makes the post-build generation assertion exercise the active-frame contract rather than a detached synthetic frame.
- Source-level changes and regression fixtures are committed directly to `main`. Local Go test/vet execution and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — suspended ancestor Pattern cache lookup isolation (2026-12-15)

- Added `pattern_context_cache_suspended_ancestor_test.go` to verify that a cache key created for an ancestor Background frame is rejected while a nested `new` frame is active.
- The regression also verifies the rejection is non-destructive: the suspended ancestor's tile reservation and fast-path owner remain intact, and the same tile becomes reusable after the nested scope exits.
- Final render-cache close and owner-scope restoration must release all resources. The test is authored but not runtime-verified; Phase C remains OPEN.


- Follow-up refinement: generation/frame validation is applied against an actually active render frame. Synthetic cache-only tests that intentionally model several detached frames can still exercise per-frame invalidation, while a real tile builder with a detached non-nil Background key is rejected. This preserves the focused cache test contract without weakening render-time publication checks.


### Phase C — active Background frame transition during Pattern tile build (2026-12-15)

- Added `pattern_context_cache_active_frame_transition_test.go` to simulate a nested `new` Background frame becoming active from inside a tile builder while the ancestor generation remains unchanged.
- The in-flight tile must be rejected and its temporary-pixel reservation rolled back; the completed ancestor cache entry must remain intact and become reusable after the nested frame exits.
- This complements the existing generation-transition test: it covers frame identity changes independently of generation changes. Runtime execution, vet/race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Phase C — unavailable nearest nested Background scope isolation (2026-12-15)

- Added `pattern_context_unavailable_nested_background_test.go` to exercise the real contextual Pattern cache while an available ancestor `new` frame is suspended by an unavailable nearer `new` frame.
- The test verifies Background lookup does not fall through to the ancestor snapshot, the no-Background tile has a distinct cache identity, and the ancestor tile is reusable after the nested scope exits.
- Final ancestor scope restoration must release both contextual cache entries and all temporary-pixel reservations. The test is authored but not runtime-verified; Phase C remains OPEN.


### Phase C — unavailable Background scope identity and cache reclamation (2026-12-15)

- The new unavailable-scope regression exposed a real lifetime gap: an unavailable nearest `new` frame correctly yields no active Background snapshot, but cache keys previously stored only the available snapshot pointer. A Pattern tile built in that transparent scope therefore had no owner identity and could survive the scope's exit.
- Extended contextual cache keys and Pattern fast-path ownership with the nearest `new` scope identity, independent of whether that scope has an available Background surface. Cache lookup now validates both active snapshot and nearest scope; scope teardown reclaims entries and fast paths owned by unavailable frames as well.
- Generation invalidation and render-cache close also clear the new scope-owner reference. Regression coverage is in `pattern_context_unavailable_nested_background_test.go`.
- Changes are committed directly to `main`; runtime tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


- Follow-up: post-build publication validation now rechecks the nearest Background scope identity as well as the available snapshot and generation. Added `pattern_context_cache_unavailable_scope_transition_test.go` to cover a build that moves between two unavailable `new` scopes while the active snapshot remains nil; the in-flight tile must be discarded and its reservation rolled back.


### Phase C — nested unavailable Background scopes and cache-key fixture alignment (2026-12-15)

- Added `pattern_context_nested_unavailable_background_scopes_test.go`: two nested unavailable `new` scopes must receive distinct Pattern tiles; leaving the inner scope releases only its tile and restores the outer fast path; leaving the outer scope releases all remaining resources.
- Updated the nested Pattern/Filter failure-retry cache assertion to include the new `backgroundScope` key field, preserving its explicit check that the ancestor cache entry survives a nested failure.
- Clarified the cache-key contract in `pattern.go`: nearest-scope identity remains relevant even when the nearest Background input is unavailable and transparent.
- The new and adjusted tests are committed but have not been run locally; Phase C remains OPEN pending runtime tests, vet/race, and renderer comparison.


### Phase C — Pattern-content Filter isolation in unavailable nested Background scopes (2026-12-15)

- Added `background_unavailable_nested_pattern_filter_isolation_test.go`, an end-to-end SVG regression where an outer available `new` scope paints a red backdrop, an inner unavailable `new` scope paints a Pattern, and the Pattern's own Filter reads both `BackgroundImage` and `BackgroundAlpha`.
- The expected output preserves the outer red pixels: Pattern-content Filter evaluation must see the unavailable nearest scope as transparent and must not fall through to the ancestor backdrop.
- This complements the direct cache-identity tests with traversal, Pattern rasterization, and Filter-input integration coverage. The test is committed but not runtime-verified; Phase C remains OPEN.


### Phase C — nested Pattern-chain Filter backdrop isolation (2026-12-15)

- Added `background_unavailable_nested_pattern_chain_filter_isolation_test.go` to extend unavailable-scope integration coverage through two levels of nested Pattern definitions.
- The deepest Pattern child applies a Filter that consumes `BackgroundAlpha`; the test asserts that this nested paint-server traversal cannot escape the nearest unavailable `new` scope and expose the available red ancestor backdrop.
- This is an additional authored regression, not a runtime test result. Phase C remains OPEN; local Go test, vet/race, and renderer-comparison verification remain outstanding.


### Phase C — unavailable Background scope Filter failure/retry and ancestor cache preservation (2026-12-15)

- Added `background_unavailable_scope_pattern_filter_failure_retry_test.go` with `TestUnavailableBackgroundScopePatternFilterFailurePreservesAncestorAndRetries`.
- The regression keeps an ancestor `new` Background snapshot and Pattern tile live while a nearer `new` scope is unavailable. A nested Pattern Filter fails first; neither the incomplete parent nor child tile may be published, and the ancestor cache/pixels must remain unchanged.
- After repairing the Filter, the same nested definitions must publish both tiles under the unavailable scope identity (with no active Background snapshot). Exiting that scope must reclaim both nested entries and fast-path owners while preserving ancestor reuse; final unwind releases all reservations.
- The test is committed directly to `main`. It has not been run locally; Phase C remains OPEN pending Go tests, vet/race checks, and renderer comparison.


### Phase C — reclaim stale Pattern generation after a failed tile build (2026-12-15)

- Hardened `patternContextCache.getOrBuild`: when a tile builder returns an error after the same active Background frame has advanced generation, the cache now immediately invalidates entries and fast paths from the obsolete generation. The unpublished tile reservation is still released by the existing deferred cleanup.
- Added `pattern_context_cache_failed_build_generation_transition_test.go` to cover a builder that publishes a new Background generation and then fails. It verifies immediate stale-entry/owner reclamation, zero leaked temporary pixels, and successful retry under the new generation.
- The implementation and regression are committed directly to `main`. Runtime Go tests, vet/race checks, and independent renderer comparison remain pending; Phase C remains OPEN.


### Phase C — preserve suspended ancestor cache on nested-frame Pattern build failure (2026-12-15)

- Added `pattern_context_cache_failed_nested_frame_transition_test.go` to cover the failure counterpart of the existing active-frame transition regression.
- The test begins with a completed ancestor-frame tile and a registered Pattern fast path. Its second tile builder switches the budget to a nested Background frame and then returns an error.
- It verifies the failed reservation is released while the suspended ancestor entry, pixels, and fast-path owner remain intact; after unwinding to the ancestor frame, the original tile is still a cache hit. Final cache close must release all reservations.
- Committed directly to `main`; runtime Go tests, vet/race checks, and renderer comparison remain pending. Phase C remains OPEN.


### Phase C — verify Pattern failure-generation retry isolation (2026-12-15)

- Added `pattern_context_failure_generation_retry_isolation_test.go` to prove the render-scoped failure generation is a change-detection token rather than a sticky failure state.
- The regression first triggers a failed Pattern build, then builds an unrelated healthy Pattern and retries the repaired original Pattern with the same budget. Both successful builds must leave the historical failure generation unchanged and publish only complete tiles.
- Cache and temporary-pixel accounting are checked before and after render-cache close. Runtime Go tests, vet/race checks, and renderer comparison remain pending; Phase C remains OPEN.



### Phase C — unavailable sibling Background scope cache isolation (2026-12-15)

- Added `pattern_context_unavailable_sibling_background_scopes_test.go` to verify one contextual Pattern definition does not reuse tiles between two sequential unavailable `enable-background:new` sibling scopes.
- The fixture also proves sibling teardown reclaims only the exiting scope's tile and fast-path ownership while preserving the root-scope tile for reuse; final render-cache close must release all temporary-pixel reservations.
- Progress details are recorded in `docs/PHASE_C_BACKGROUND_CACHE_PROGRESS.md`.
- The regression is committed directly to `main`. Runtime Go tests, `go vet`, race checks, and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — mixed-availability sibling Background scope isolation (2026-12-15)

- Added `pattern_context_mixed_availability_sibling_scopes_test.go` to exercise one contextual Pattern definition across available, unavailable, and available sibling `enable-background:new` scopes.
- The regression verifies per-scope tile identity, no fallback from the unavailable scope to an available sibling snapshot, immediate scope-owned cache/fast-path reclamation, and zero leaked temporary-pixel reservations.
- Progress details are recorded in `docs/PHASE_C_BACKGROUND_CACHE_PROGRESS.md`. Runtime Go tests, vet/race checks, and independent renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — nested Background snapshot allocation failure and retry (2026-12-15)

- Added `background_nested_snapshot_allocation_failure_retry_test.go` to exhaust the temporary-pixel budget between outer and inner Background snapshot creation.
- A failed inner allocation must leave the outer snapshot active and unchanged; after releasing budget pressure, retry must succeed, copy the current outer pixels, restore the parent frame correctly, and release all reservations.
- Progress details are recorded in `docs/PHASE_C_BACKGROUND_CACHE_PROGRESS.md`. Runtime tests, vet/race checks, and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — preserve caller Background input pairing across nested feImage (2026-12-15)

- Added `background_nested_feimage_pins_caller_background_pair_test.go` to exercise the ordering-sensitive case where an outer Filter resolves `BackgroundImage`, performs a transformed nested `feImage` render with its own backdrop-reading Filter, and then resolves `BackgroundAlpha`.
- The caller's two inputs must remain tied to the same pre-nested frame; nested Filter evaluation may affect its own feImage pixels but must not switch the caller's alpha source.
- Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — unavailable caller Background remains pinned across nested feImage (2026-12-15)

- Added `background_nested_feimage_unavailable_caller_frame_test.go` to cover the inverse of the available-caller case: the outer Filter pins an unavailable Background frame, then nested `feImage` rendering creates and reads from its own available Background scope.
- The caller's later `BackgroundAlpha` lookup must remain transparent rather than adopting the nested frame. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — caller BackgroundAlpha-first lookup ordering across nested feImage (2026-12-15)

- Added `background_nested_feimage_pins_caller_background_pair_alpha_first_test.go` to cover the inverse lookup order: the caller resolves `BackgroundAlpha`, renders a nested `feImage` whose own Filter reads `BackgroundImage`, then resolves caller `BackgroundImage`.
- The caller's two inputs must remain paired to its original frame in either lookup order. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — nested feImage Mask content Filter preserves caller Background pair (2026-12-15)

- Added `background_nested_feimage_mask_filter_preserves_caller_pair_test.go` to cover a cross-component path: the outer Filter pins its `BackgroundAlpha`, nested `feImage` renders an SVG with its own Background scope, and a Mask-content Filter reads both Background inputs before the caller resolves `BackgroundImage`.
- The caller's paired inputs must remain bound to its original frame while the nested Mask Filter still affects the feImage result. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — nested feImage originating inside Mask content (2026-12-15)

- Added `background_nested_feimage_inside_mask_filter_preserves_caller_pair_test.go` to exercise a deeper recursion path: caller Filter → nested SVG via `feImage` → Mask-content Filter → another `feImage` → target Filter reading both Background inputs.
- The caller's previously pinned Background pair must remain stable across both nested references, while the innermost target Filter remains able to consume its own backdrop inputs. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — nested Mask feImage failure and retry (2026-12-15)

- Added `background_nested_mask_feimage_failure_restores_caller_test.go` for the failure path outer Filter → feImage → target Mask → Mask-content Filter → nested feImage → innermost dual-Background Filter.
- A late unsupported primitive after both Background inputs are read must leave the destination atomic, preserve the caller backdrop and restore all recursion stacks; removing the injected failure must permit a successful retry. Runtime validation remains pending and Phase C remains OPEN.


### Phase C — repeated BackgroundAlpha in feBlend named-result chains (2026-12-15)

- Added `background_alpha_repeated_feBlend_named_result_chain_test.go` to compare repeated `BackgroundAlpha` reads across a three-stage `feBlend` named-result chain with a control that materializes one named alpha snapshot and reuses it.
- Covers semi-transparent and fully transparent backdrops, multiple blend modes, constrained temporary-pixel accounting, and filter-stack cleanup. Runtime validation and independent renderer comparison remain outstanding; Phase C remains OPEN.


### Phase C — repeated dual Background inputs in sRGB feMerge (2026-12-15)

- Added `background_feMerge_repeated_dual_background_snapshot_budget_test.go` to alternate `BackgroundImage` and `BackgroundAlpha` twice in one sRGB `feMerge`.
- A constrained temporary-pixel budget verifies that repeated alpha nodes reuse one lazy snapshot while image nodes borrow the immutable backdrop; backdrop integrity, budget restoration, and recursion cleanup are also checked. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — repeated dual Background feMerge failure recovery (2026-12-15)

- Added `background_feMerge_repeated_dual_background_late_failure_retry_test.go` to exercise repeated `BackgroundImage`/`BackgroundAlpha` reads in one `feMerge`, followed by a forced later `feBlend` allocation failure.
- Covers destination atomicity, backdrop immutability, temporary-surface rollback, filter-stack cleanup, and retry with the same graph. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — feMerge default input after dual Background reads (2026-12-15)

- Added `background_feMerge_dual_background_then_default_input_test.go` to compare an omitted `feMergeNode in` with an explicit reference to the previous named primitive result, after BackgroundImage and BackgroundAlpha have both been consumed in the same merge.
- This protects default-input semantics alongside dual-background snapshot reuse. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — dual Background snapshot across feMerge and feComposite (2026-12-15)

- Added `background_feMerge_then_feComposite_background_alpha_test.go` to exercise BackgroundImage/BackgroundAlpha lookup in a named `feMerge`, followed by another BackgroundAlpha lookup as `feComposite in2`.
- Compares the composite's implicit primary input with an explicit reference to the prior merge result, covering snapshot reuse across primitive boundaries. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — three-stage dual Background filter chain (2026-12-15)

- Added `background_feMerge_feComposite_feBlend_background_chain_test.go` to exercise BackgroundImage and BackgroundAlpha across a `feMerge` → `feComposite` → `feBlend` pipeline.
- The final blend's implicit primary input is compared byte-for-byte with an explicit reference to the prior named composite result; both backdrop inputs are resolved repeatedly across primitive boundaries. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — dual Background refresh across sibling Filter scopes (2026-12-15)

- Added `background_dual_input_filter_sibling_scope_refresh_test.go`. The same Filter reads both BackgroundAlpha and BackgroundImage in sibling `enable-background:new` scopes with different backdrops.
- Forward and reverse sibling traversal must produce identical pixels, while each scope must produce a distinct nontransparent result. This covers per-invocation snapshot refresh outside the contextual Pattern path. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — refresh Filter snapshots after in-place Background mutation (2026-12-15)

- Added `background_same_surface_mutation_refreshes_filter_snapshots_test.go`. It runs the same dual-input Filter twice against one unchanged Background context and surface pointer, mutating the surface pixels between invocations.
- The second result must reflect both the changed BackgroundAlpha and BackgroundImage. Budget and Filter recursion state must return to baseline. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — nested failure retry with updated caller Background (2026-12-15)

- Extended `background_nested_mask_feimage_failure_restores_caller_test.go`: after a late failure in nested Mask/feImage Filter rendering, the original Background surface is cleared in place before retrying the same graph.
- The successful retry must reflect the new transparent backdrop rather than reuse a stale BackgroundAlpha snapshot from the failed invocation; caller scope and nested stacks must remain intact. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — Pattern cache retry after accumulate publication and build failure (2026-12-15)

- Added a focused cache regression proving that a real Background accumulate contribution published during contextual Pattern tile construction advances the snapshot generation, invalidates stale tiles even when the builder subsequently fails, and allows a retry to rasterize the updated backdrop.
- The test also checks immutable old-tile contents and complete temporary-pixel reclamation. Runtime validation remains pending; Phase C remains OPEN.


### Phase C — reject successful Pattern builds spanning Background generations (2026-12-15)

- Added `pattern_context_cache_success_generation_transition_test.go`. A contextual tile builder publishes a Background accumulate contribution but returns successfully; the cache must still reject the tile because its key describes the earlier generation.
- The regression verifies that the prior immutable tile remains unchanged, stale cache entries and temporary-pixel reservations are reclaimed immediately, and a retry keyed to the current generation samples the accumulated Background.
- This complements the failed-builder retry case by covering the successful-return path after a nested generation transition. Runtime validation and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Phase C — reclaim published Pattern generation after successful nested transition (2026-12-15)

- Added `pattern_context_cache_successful_second_generation_transition_test.go`. It starts with a live cached tile and fast-path owner at generation N, then successfully returns from a nested tile builder that publishes an accumulate update to generation N+1.
- The cross-generation tile must not be published, and all now-stale generation-N entries, fast-path references, and temporary-pixel reservations must be reclaimed immediately. A retry using generation N+1 must succeed.
- Fixed `patternContextCache.getOrBuild` to invalidate the just-obsoleted generation on this successful-builder rejection path. Frame changes without a generation change still preserve ancestor cache entries. Runtime Go validation remains pending; Phase C remains OPEN.


### Phase C — invalidate changed ancestor generation while a nested Background frame is active (2026-12-15)

- Added `pattern_context_cache_nested_frame_ancestor_generation_test.go`. A contextual Pattern build begins against an ancestor frame, then a nested `new` frame becomes active while the ancestor generation advances.
- The build must be rejected because the active scope changed, and the ancestor's now-stale cache entry, fast-path owner, and temporary-pixel reservation must still be reclaimed immediately. After nested-scope unwind, a retry against the ancestor's current generation must succeed.
- Fixed both failed-builder and successful-builder rejection paths to invalidate whenever the keyed frame's generation changed, even if a different nested frame is currently active. A mere active-frame transition without an ancestor generation change still leaves the ancestor cache intact. Runtime Go validation remains pending; Phase C remains OPEN.


### Phase C — failed nested Pattern build also reclaims a changed ancestor generation (2026-12-15)

- Added `pattern_context_cache_nested_frame_ancestor_generation_failure_test.go` to exercise the complementary error-return path: an ancestor generation advances, a nested `new` frame becomes active, and the Pattern builder then returns an error.
- The stale ancestor tile, fast-path owner, and pixel reservation must be reclaimed despite the nested frame remaining active. After unwinding to the ancestor, a current-generation retry must succeed and cache shutdown must release the final reservation. Runtime Go validation remains pending; Phase C remains OPEN.


### Phase C — reclaim stale ancestor keys before nested-scope rejection (2026-12-15)

- Added `pattern_context_cache_stale_ancestor_key_child_scope_test.go`. It creates a live ancestor tile and fast-path owner, advances the ancestor generation externally, then probes the old key while a child `new` frame is active.
- Fixed `getOrBuild` to validate and invalidate a stale Background generation before rejecting a mismatched active frame/scope. Previously the early scope return could bypass reclamation when the generation changed between calls rather than during a builder callback.
- The regression checks entry removal, fast-path clearing, and temporary-pixel release. Runtime Go validation remains pending; Phase C remains OPEN.


### Phase C — release Pattern cache entries owned only by unavailable Background scopes (2026-12-15)

- Added `pattern_context_cache_unavailable_scope_lifecycle_test.go` for the case where a nearest `enableBackground:new` frame is unavailable: Pattern keys have no active Background pixel frame, but still retain the unavailable frame as `backgroundScope`.
- The regression allocates a contextual tile and fast-path owner in that scope, then exercises frame invalidation and requires the entry, owner reference, and temporary-pixel reservation to be released.
- This closes a lifecycle coverage gap distinct from generation invalidation: unavailable scopes have no Background generation to invalidate, so their identity must still drive scope-exit cleanup. Runtime Go validation remains pending; Phase C remains OPEN.


### Phase C — Pattern cache close before unavailable root-scope unwind (2026-12-15)

- Extended `pattern_context_cache_unavailable_scope_lifecycle_test.go` with `TestPatternCacheCloseClearsFastPathBeforeUnavailableScopeUnwinds`.
- This models render teardown ordering: the render-scoped Pattern cache closes while the unavailable root Background scope is still active, before its deferred scope restore runs. The test requires the Pattern fast path to release its tile reference and all pixel reservations without changing the active Background frame.
- This specifically verifies the cache-close path independently of per-frame invalidation. Runtime Go validation remains pending; Phase C remains OPEN.


### Phase C — cache teardown followed by deferred Background scope restoration (2026-12-15)

- Added `pattern_context_cache_close_before_scope_restore_test.go` with `TestPatternCacheCloseThenBackgroundScopeRestoreIsSafe`.
- The test uses the production `pushBackgroundScope` restore closure for an unavailable root `new` scope, creates a Pattern tile owned by that scope, closes the render-scoped cache first, and only then invokes the deferred scope restore, matching `renderTree` teardown order.
- It verifies cache close clears the Pattern fast path and pixel reservation, scope restoration tolerates the already-closed cache, and a repeated cache close does not double-release accounting. Runtime Go validation remains pending; Phase C remains OPEN.


### Phase C — static Pattern definitions versus contextual cache teardown order (2026-12-15)

- Added `pattern_context_cache_static_definition_teardown_order_test.go` with `TestPatternDefinitionReleasePrecedesCacheAndBackgroundTeardown`.
- Exercises the same LIFO ownership sequence registered by `renderTree`: release pre-rasterized Pattern definitions, close contextual Pattern cache (including fast-path references), then restore the root Background scope.
- Verifies each stage releases only its own pixel reservation and that invoking the static-definition release closure again is safe because allocation releases are one-shot. Runtime Go validation remains pending; Phase C remains OPEN.


### Phase C — static Pattern ownership across nested feImage retry (2026-12-15)

- Added `background_feimage_static_pattern_definition_lifecycle_test.go` to exercise a static pre-rasterized Pattern used by an internal-fragment feImage target with a nested Filter.
- The nested Filter is forced to fail, then repaired and retried with the same Pattern map. Assertions cover static tile ownership and pixel reservations across failure/retry, recursion-stack unwind, contextual-cache close isolation, and final definition release.
- Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.

### Phase C — static Pattern tile immutability across nested feImage retry (2026-12-15)

- Strengthened `background_feimage_static_pattern_definition_lifecycle_test.go` to snapshot the pre-rasterized tile's pixel buffer, bounds, and stride before nested `feImage` evaluation.
- Both the forced nested Filter failure and the repaired retry must preserve the exact static tile allocation and its pixel contents; the existing assertions continue to verify independent budget ownership and final release.
- This distinguishes resource lifetime from content integrity: retaining the same tile pointer and reservation is insufficient if nested rendering mutates shared static paint data. Runtime Go validation and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.

### Phase C — repeated nested feImage references share an immutable static Pattern (2026-12-15)

- Added `background_repeated_nested_feimage_static_pattern_isolation_test.go` with `TestRepeatedNestedFeImageStaticPatternRemainsIsolated`.
- Two consecutive `feImage` references render the same nested target, whose filtered child paints from one pre-rasterized static Pattern while reading its private `BackgroundAlpha` scope. XOR requires both evaluations to produce equivalent pixels, while the caller's half-alpha red backdrop must remain unchanged.
- This extends static Pattern lifecycle coverage from one nested failure/retry to repeated successful nested renders sharing the same definition. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### Phase C — multi-level nested feImage retains shared static Pattern (2026-12-15)

- Added `background_multilevel_nested_feimage_static_pattern_test.go` with `TestMultilevelNestedFeImageRetainsSharedStaticPattern`.
- The outer Filter references a middle SVG target through `feImage`; rendering that target invokes a second Filter and another `feImage` to a leaf target. The leaf paints from the document's pre-rasterized static Pattern definition.
- The regression checks successful completion and opaque blue output across the full two-level nested reference chain. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### Phase C — backdrop isolation across multi-level nested feImage (2026-12-15)

- Added `background_multilevel_nested_feimage_backdrop_isolation_test.go` with `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`.
- The outer `feImage` renders a middle target; the middle Filter evaluates the same leaf target twice through separate nested `feImage` primitives. The leaf reads its private `BackgroundAlpha` scope and paints from the shared static Pattern.
- XOR requires equivalent leaf evaluations to cancel, while the caller's half-alpha red backdrop remains unchanged across both nesting levels. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### Phase C — dual Background inputs inside multi-level nested feImage (2026-12-15)

- Added `background_multilevel_nested_feimage_dual_backdrop_reads_test.go` with `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`.
- The leaf Filter consumes both `BackgroundAlpha` and `BackgroundImage` in one primitive chain. Its target is evaluated twice beneath a separately nested middle target, while the leaf paints from the shared static Pattern.
- XOR requires equivalent leaf renders to cancel and preserves the caller's half-alpha red backdrop across the nested scopes. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### Phase C — contextual Pattern cache close clears fast paths exactly once (2026-12-15)

- Added `pattern_context_cache_close_fast_path_lifecycle_test.go` with `TestPatternContextCacheCloseReleasesEntriesAndFastPathsOnce`.
- Seeds a cache entry and a Pattern's last-context fast-path references, then verifies close releases the entry once, clears every cache-owned map/counter and Pattern reference, and remains idempotent when called again.
- This isolates render-shutdown ownership from Background-scope invalidation and guards against retaining a contextual tile through a long-lived Pattern after cache teardown. Runtime Go execution remains pending; Phase C remains OPEN.

### Phase C — Background Scope invalidation preserves parent Pattern cache state (2026-12-15)

- Added `pattern_context_cache_background_scope_invalidation_test.go` with `TestPatternContextCacheInvalidatesOnlyExitedBackgroundScope`.
- Covers entries keyed by an exited Background frame and entries keyed only by the exited new-scope identity (including unavailable Background input). Both must release exactly once, and Pattern fast-path references to either identity must be cleared.
- A parent-scope entry and its fast path must remain live with their pixel reservation intact; repeating invalidation must not double-release or disturb the surviving parent cache. Runtime Go execution remains pending; Phase C remains OPEN.



### Phase C — Pattern cache generation reclamation during builder panic unwind (2026-12-15)

- Fixed `patternContextCache.getOrBuild` so its unpublished-allocation defer also invalidates older entries and Pattern fast paths when a builder panics after advancing the owning Background generation.
- Added `pattern_context_cache_panic_generation_transition_test.go` with `TestPatternCacheReclaimsStaleGenerationWhenBuildPanicsAfterAdvance`. It verifies panic propagation, temporary reservation rollback, stale cache/fast-path reclamation, and successful retry with the current generation.
- Removed a newly added standalone generation-invalidation fixture after repository review found existing tests already cover current/stale generation isolation, repeated accumulation, and successful/failed build transitions. Runtime Go execution remains pending; Phase C remains OPEN.

### Phase C — feDropShadow promoted Surface ownership and budget accounting (2026-12-15)

- Fixed the `feDropShadow` primitive's ownership transfer when its temporary alpha Surface becomes the primitive output. Its release callback is removed from the auxiliary-surface cleanup list and transferred to the primitive's pending/output release path, preventing premature release and temporary-pixel under-accounting during subsequent primitives.
- Added `filter_dropshadow_promoted_surface_budget_test.go` with `TestSVGFilterDropShadowPromotedAlphaSurfaceRemainsBudgeted`. A fractional linearRGB `feOffset` must exceed a deliberately tight budget while the promoted output remains live; after failure, an integer-offset retry must succeed with the same budget.
- Runtime Go execution remains pending; Phase C remains OPEN.


### Phase C — feDropShadow blur scratch cleanup before following primitives (2026-12-15)

- Added `filter_dropshadow_blur_scratch_budget_test.go` with `TestSVGFilterDropShadowBlurScratchReleasesBeforeNextPrimitive`.
- The regression explicitly selects sRGB for `feDropShadow` so the two-axis Gaussian-blur path peaks at exactly 16 pixels (SourceGraphic, initial output, promoted alpha output, and blur scratch); the blur scratch must be released before the following primitive. A linearRGB `feBlend` then fails when its two converted inputs and output exceed the same allowance. After unwind, an sRGB retry must succeed with the same budget.
- This complements the zero-deviation promoted-output test by covering the additional blur scratch allocation and its release before the next primitive. This is source-level coverage only; no Go test was executed. Phase C remains OPEN.

### Phase C — feDropShadow one-axis blur budget boundary (2026-12-15)

- Added `filter_dropshadow_one_axis_budget_test.go` with `TestSVGFilterDropShadowOneAxisBlurFitsWithoutScratchSurface`.
- The regression exercises both horizontal (`stdDeviation="1 0"`) and vertical (`stdDeviation="0 1"`) blur under an exact 12-pixel allowance for a 2×2 filter. SourceGraphic, the initial primitive output, and the alpha surface account for the peak; either one-axis Gaussian path writes directly to the output and must not reserve the extra scratch surface used by the two-axis path.
- The test checks successful rendering, nontransparent output, recursion-stack cleanup, and restoration of the shared temporary-pixel baseline. This is source-level coverage only; no Go test was executed. Phase C remains OPEN.

### Phase C — linearRGB feMerge scratch allocation rollback (2026-12-15)

- Added `filter_merge_linear_rgb_scratch_budget_test.go` with `TestSVGFilterMergeReleasesLinearRGBScratchWhenAllocationFails`.
- The 2×2 fixture uses a single `feMergeNode` under `linearRGB`. A constrained shared budget permits the merge output allocation but rejects its additional converted-input scratch Surface.
- The regression checks temporary-pixel rollback, Filter recursion-stack cleanup, destination atomicity on failure, and a successful sRGB retry under the same budget. This is source-level coverage only; no Go test was executed. Phase C remains OPEN.

### Phase C — linearRGB single-input primitive scratch rollback (2026-12-15)

- Added `filter_linear_rgb_single_input_scratch_budget_test.go` with table-driven coverage for `feColorMatrix` and `feComponentTransfer`.
- The constrained 2×2 fixture is intended to let each primitive's linearRGB input-conversion Surface allocate, then reject the primitive output allocation. It checks temporary-pixel rollback, Filter recursion-stack cleanup, destination atomicity, and an sRGB retry under the same budget.
- This is source-level coverage only; no Go test was executed. Phase C remains OPEN.

### Phase C — linearRGB GaussianBlur two-axis scratch allocation rollback (2026-12-15)

- Added `filter_gaussian_blur_linear_rgb_scratch_budget_test.go` with `TestSVGFilterGaussianBlurReleasesLinearRGBInputAndOutputWhenScratchAllocationFails`.
- The 2×2 two-axis blur fixture constrains the budget so SourceGraphic, the linearRGB-converted input, and primitive output fit, while the additional Gaussian scratch Surface fails allocation.
- The regression checks rollback of both already allocated Surfaces, recursion-stack cleanup, destination atomicity, and a successful sRGB retry under the same budget. This is source-level coverage only; no Go test was executed. Phase C remains OPEN.

### Phase C — linearRGB one-axis GaussianBlur output-allocation rollback (2026-12-15)

- Extended `filter_gaussian_blur_linear_rgb_scratch_budget_test.go` with `TestSVGFilterGaussianBlurOneAxisReleasesLinearRGBInputWhenOutputAllocationFails`, covering horizontal and vertical one-axis blur.
- The budget allows SourceGraphic and the linearRGB-converted input Surface but rejects the primitive output Surface. The test checks conversion-Surface rollback, recursion-stack cleanup, destination atomicity, and an sRGB retry under the same budget. One-axis blur must not allocate the two-axis Gaussian scratch Surface.
- This is source-level coverage only; no Go test was executed. Phase C remains OPEN.

### Phase C — feComposite second linearRGB input allocation rollback (2026-12-15)

- Added `filter_composite_second_input_allocation_failure_test.go` with `TestSVGFilterCompositeReleasesFirstLinearInputWhenSecondAllocationFails`.
- The constrained 2×2 fixture permits SourceGraphic and the first converted input Surface, then rejects allocation of the second converted input Surface. It verifies first-input release, temporary-pixel budget rollback, Filter recursion-stack cleanup, destination atomicity, and a successful sRGB retry under the same budget.
- This is source-level coverage only; no Go test was executed. Phase C remains OPEN.

### Phase C — chained linearRGB Primitive retained-Surface budget rollback (2026-12-15)

- Added `filter_linear_rgb_chained_primitive_budget_test.go` with `TestSVGFilterLinearRGBChainedPrimitivesRollbackWhenSecondOutputAllocationFails`.
- The two-Primitive fixture keeps SourceGraphic and the first Primitive result live while the second Primitive allocates its linearRGB input conversion. The constrained budget then rejects the second output Surface.
- The regression checks whole-Filter budget rollback, recursion-stack cleanup, destination atomicity, and a successful sRGB retry under the same budget. This is source-level coverage only; no Go test was executed. Phase C remains OPEN.


### Phase C — linearRGB feBlend second-input allocation rollback (2026-12-15)

- Added `filter_blend_second_input_allocation_failure_test.go` with `TestSVGFilterBlendReleasesFirstLinearInputWhenSecondAllocationFails`.
- The constrained 2×2 fixture allows SourceGraphic and the first `feBlend` linearRGB input conversion to fit, then rejects the second converted input allocation.
- The regression checks temporary-pixel rollback, Filter recursion-stack cleanup, destination atomicity, and a successful sRGB retry under the same budget. This is source-level coverage only; no Go test was executed. Phase C remains OPEN.


### Phase C — linearRGB feBlend output-allocation rollback (2026-12-15)

- Extended `filter_blend_second_input_allocation_failure_test.go` with `TestSVGFilterBlendReleasesBothLinearInputsWhenOutputAllocationFails`.
- The constrained 2×2 fixture permits SourceGraphic and both `feBlend` linearRGB input-conversion Surfaces, then rejects the output Surface allocation.
- The regression checks release of both converted inputs, temporary-pixel rollback, Filter recursion-stack cleanup, destination atomicity, and a successful sRGB retry under the same budget. This is source-level coverage only; no Go test was executed. Phase C remains OPEN.


### Phase C — feComposite output-allocation rollback after dual linearRGB conversion (2026-12-15)

- Extended `filter_composite_second_input_allocation_failure_test.go` with `TestSVGFilterCompositeReleasesBothLinearInputsWhenOutputAllocationFails`.
- The constrained 2×2 fixture permits SourceGraphic and both `feComposite` linearRGB input-conversion Surfaces, then rejects allocation of the composite output Surface.
- The regression checks release of both converted inputs, temporary-pixel rollback, Filter recursion-stack cleanup, destination atomicity, and a successful sRGB retry under the same budget. This is source-level coverage only; no Go test was executed. Phase C remains OPEN.


### Phase C — linearRGB feDisplacementMap input/output allocation rollback (2026-12-15)

- Added filter_displacement_map_linear_rgb_allocation_failure_test.go with focused coverage for failure while allocating the second converted input and while allocating the primitive output after both converted inputs succeed.
- Both cases assert temporary-pixel accounting returns to its pre-filter baseline, the Filter recursion stack is unwound, and the destination remains byte-for-byte unchanged after failure.
- Each case retries in sRGB under the same remaining budget and checks successful opaque output, proving conversion scratch surfaces are not retained after the failed linearRGB attempt.
- This is source-level regression coverage only; no Go test was executed. Phase C remains OPEN.


### Phase C — linearRGB feDropShadow promoted-output rollback (2026-12-15)

- Added filter_dropshadow_linear_rgb_input_allocation_failure_test.go with TestSVGFilterDropShadowReleasesPromotedOutputWhenLinearInputAllocationFails.
- The constrained 2×2 budget permits SourceGraphic, the initial primitive output, and the alpha surface promoted to the DropShadow result, then rejects the additional linearRGB source-conversion surface.
- The regression verifies the promoted output reservation is released, temporary-pixel accounting returns to baseline, Filter recursion state is cleared, and the destination remains unchanged. An sRGB retry under the same budget must succeed with opaque output.
- This is source-level regression coverage only; no Go test was executed. Phase C remains OPEN.


### Phase C — linearRGB feMerge scratch-allocation rollback (2026-12-15)

- Added filter_merge_linear_rgb_scratch_allocation_failure_test.go with TestSVGFilterMergeReleasesOutputWhenLinearInputScratchAllocationFails.
- The constrained 2×2 budget permits SourceGraphic and the feMerge output Surface, then rejects the reusable linearRGB input-conversion scratch allocation.
- The test verifies the pending output reservation is released on the later scratch-allocation failure, temporary-pixel accounting returns to baseline, Filter recursion state unwinds, and the destination remains unchanged. An sRGB retry under the same budget must succeed and produce opaque output.
- Source-level regression coverage only; no Go test was executed. Phase C remains OPEN.


### Phase C — linearRGB feGaussianBlur scratch-allocation rollback (2026-12-15)

- Added filter_gaussian_blur_linear_rgb_scratch_allocation_failure_test.go with TestSVGFilterGaussianBlurReleasesLinearInputAndOutputWhenScratchAllocationFails.
- The constrained 2×2 budget permits SourceGraphic, the converted linearRGB input, and the primitive output, then rejects the additional scratch surface required by a two-axis Gaussian blur.
- The test verifies both live allocations are rolled back, temporary-pixel accounting returns to baseline, Filter recursion state unwinds, and the destination remains unchanged. An sRGB retry under the same budget must succeed using only the blur scratch surface.
- Source-level regression coverage only; no Go test was executed. Phase C remains OPEN.


### Phase C — linearRGB single-input primitives and morphology scratch rollback (2026-12-15)

- Added filter_linear_rgb_single_input_allocation_failure_test.go covering feColorMatrix, feComponentTransfer, and feConvolveMatrix when their converted input has been allocated but primitive output allocation fails. Each case checks budget rollback, Filter stack cleanup, destination atomicity, and same-budget sRGB retry.
- Added filter_morphology_linear_rgb_scratch_allocation_failure_test.go covering feMorphology when SourceGraphic, converted input, and primitive output fit but its additional two-axis scratch surface cannot be allocated. The test checks all reservations are rolled back and the sRGB retry succeeds with the same budget.
- These are source-level regression tests; no Go test was executed. Phase C remains OPEN.


### Phase C — fractional feOffset linearRGB allocation rollback (2026-12-15)

- Extended filter_linear_rgb_single_input_allocation_failure_test.go with a fractional feOffset case (dx=0.5), exercising the linearRGB conversion-input allocation followed by primitive-output allocation failure.
- The shared regression fixture verifies conversion scratch release, temporary-pixel budget restoration, Filter recursion cleanup, destination atomicity, and successful same-budget sRGB retry.
- Source-level regression coverage only; no Go test was executed. Phase C remains OPEN.


### SVG protocol coverage inventory and Filter metadata correction (2026-12-15)

- Added [SVG_PROTOCOL_COVERAGE.md](SVG_PROTOCOL_COVERAGE.md) as the cross-module static SVG coverage inventory. It separates implemented subsets, active work, and explicitly unsupported runtime features; it does not claim a numeric conformance percentage without a fixed specification edition and requirement denominator.
- Fixed Filter Effects descriptive-content handling: SVG filter-level `metadata` is now ignored consistently during default-input discovery, preflight validation, and primitive execution, alongside `title` and `desc`.
- Added `filter_metadata_content_test.go`, which compares the rendered pixels of a filter with and without metadata placed before and after a primitive, and checks the expected `feOffset` result.
- This is source-level coverage only. Local Go tests/vet and independent renderer comparison have not been run. Continue the active Filter Background Inputs Phase C plan; do not start production Text rendering before the Pattern acceptance entry gate is met.


### Filter metadata / first-primitive feMerge default-input regression (2026-12-15)

- Added a focused regression proving descriptive `metadata` before the first `feMerge` does not consume the first-primitive position or change an omitted `feMergeNode in` default from `SourceGraphic`.
- Recorded the source-level test in [FILTER_BACKGROUND_INPUT_PHASE_C.md](FILTER_BACKGROUND_INPUT_PHASE_C.md). Phase C remains open pending local Go execution, full-suite/vet validation, and independent SVG renderer comparison.


### SVG Filter lighting implementation plan (2026-12-15)

- Audited the current Filter Effects preflight and execution dispatcher: `feDiffuseLighting`, `feSpecularLighting`, and their light-source children are not implemented; unsupported content is rejected rather than rendered inaccurately.
- Added [FILTER_LIGHTING_PLAN.md](FILTER_LIGHTING_PLAN.md) defining L1-L5 delivery: content-model validation, shared alpha-height/normal and light-source calculations, diffuse lighting, specular lighting, and resource/conformance acceptance.
- Updated [SVG_PROTOCOL_COVERAGE.md](SVG_PROTOCOL_COVERAGE.md) to link the plan. No lighting feature is marked implemented. Filter Background Inputs Phase C remains independently open.
- Normative baseline is SVG 1.1 Second Edition Filter Effects sections 15.8, 15.14, and 15.22. Runtime tests and independent-renderer comparison remain required before acceptance.


### SVG Filter lighting L1 implementation (2026-12-15)

- Added `filter_lighting_parse.go`: validates `feDiffuseLighting` / `feSpecularLighting`, descriptive children, exactly one supported light-source child, defaults, numeric bounds, `lighting-color`, and `kernelUnitLength`.
- Wired lighting primitive preflight into `filter.go`, including validation before empty-region execution can bypass it.
- Added `filter_lighting_parse_test.go` covering distant/point/spot light parsing and malformed/missing/duplicate/unknown child and numeric cases.
- This is L1 implementation progress only. Local Go tests have not been run; valid lighting primitives still lack raster execution. See `FILTER_LIGHTING_PLAN.md` for remaining L1-L5 work.


### SVG Filter lighting L2 geometry foundations (2026-12-15)

- Added `filter_lighting_geometry.go` with alpha-channel height sampling, central-difference normalized surface normals, distant-light direction vectors, point-light direction/distance, and spot-light cone/focus attenuation.
- Added `filter_lighting_geometry_test.go` for flat and ramp alpha maps, invalid normal parameters, light vectors, coincident point-light samples, and spot cone cutoff.
- Corrected L1 descriptive-content handling: nested metadata XML is allowed and ignored, while light-source elements remain structurally constrained.
- Shared geometry helpers are wired into both diffuse and specular raster paths. Both paths have focused source-level tests, but local Go tests remain unexecuted.


### SVG Filter lighting — initial diffuse raster path (2026-12-15)

- Connected the shared alpha-height and light-vector helpers to the filter primitive dispatcher for `feDiffuseLighting`.
- Added a bounded per-pixel Lambertian diffuse evaluator for distant, point, and spot lights; maps light positions/directions through the target affine transform, scales kernel-unit spacing per transformed axis, applies spot focus/cone attenuation, and handles the effective `linearRGB` / `sRGB` interpolation space.
- Diffuse output is opaque, including black samples where the normal faces away from the light. Source RGB is not used as the height field; only input alpha contributes to surface normals.
- Added direct raster regressions for flat surfaces, back-facing samples, point and spot lights, and sRGB versus linearRGB output, plus an end-to-end `Render` fixture exercising filter dispatch and lighting color.
- This is source-level progress only. Local `go test ./...`, `go vet ./...`, race/fuzz checks, and independent SVG renderer comparison have not been run. `feSpecularLighting` has an initial Phong-style half-vector renderer with premultiplied highlight output. Lighting L1-L4 remain open pending execution and independent conformance checks; L5 and Filter Background Inputs Phase C remain open.


### SVG Filter specular lighting — initial raster path (2026-12-15)

- Added a Phong-style specular evaluator using the half-vector, `specularConstant`, and `specularExponent`; supports distant, point, and spot lights.
- Produces premultiplied highlight pixels and derives alpha from the maximum straight-color component. Zero specular constant produces transparent output.
- Integrated `feSpecularLighting` into filter execution and added direct and end-to-end regression fixtures for premultiplied color/alpha, exponent shaping, zero constant, and filter dispatch.
- Source-level only: local Go tests and independent renderer comparison remain outstanding. Lighting L4 is not accepted; L5 remains pending.


### SVG Filter Lighting — affine normal correction (2026-12-15)

- Corrected diffuse and specular surface-normal evaluation to honor the complete affine transform. The previous independent-axis magnitude approximation could not correctly handle shear.
- Kernel offsets now follow transformed user-space X/Y basis vectors, alpha is bilinearly sampled with transparent out-of-bounds taps, and gradients are converted to device coordinates using the inverse transpose.
- Added direct shear and singular-transform regressions, plus bilinear fractional-sample, transparent-edge, and extreme-coordinate tests. This improves rotation/shear/non-uniform-scale correctness but is not yet conformance-accepted.
- Local Go tests and independent renderer comparison remain outstanding; GitHub CI infrastructure remains intentionally untouched.


Lighting correction (2026-12-15): point/spot light vectors in both renderers now use the actual alpha-derived surface height (`surfaceScale`) as the sample's Z coordinate, not a fixed z=0 plane. A direct diffuse point-light regression covers the 3D vector calculation. Runtime verification remains pending.


SVG lighting update (2026-12-15): Spotlight follow-up: added exact limiting-cone boundary and focus-exponent unit tests, invalid target/focus rejection tests, and a diffuse raster regression proving that a zero-degree cone illuminates only the on-axis sample. Corrected the lighting parser comment to reflect its preflight and raster role. These are committed source-level regressions; runtime execution remains pending.


Lighting conformance correction (2026-12-15): Normative spot-light cone audit (SVG 1.1 §15.8.4): `limitingConeAngle` is an angle in degrees, and the spec's cone test is based on `-L·S < cos(angle)`; it does not impose the implementation's former 90-degree ceiling. The parser and geometry evaluator now accept angles through 180 degrees while still excluding the rear hemisphere. Added parser and geometry regressions for 120 degrees, updated the invalid upper-bound case to 181 degrees, and added a specular-lighting raster regression for cone clipping. The specification recommends smoothing/anti-aliasing at the cone boundary; current raster path still uses a hard threshold, so boundary smoothing remains an explicit conformance gap.


Lighting update (2026-12-15): Spotlight cone antialiasing: both diffuse and specular raster paths now estimate per-pixel spotlight contribution on a 4×4 subpixel grid, averaging the spot focus/cone factor instead of making a single hard center-sample decision. Added geometry coverage asserting fractional illumination for a partially covered pixel and zero contribution for a fully outside pixel; updated both raster regressions to use a narrow 2-degree cone. This is a deterministic supersampling approximation, not a claim of exact analytic coverage. Runtime execution and independent-renderer comparison remain pending.


Lighting follow-up (2026-12-15): Follow-up optimization/correctness guard: subpixel sampling is now limited to spotlights that actually specify `limitingConeAngle`. Without a limiting cone there is no cone edge to antialias, so the renderer preserves the original pixel-center focus evaluation and avoids 16 unnecessary light-factor evaluations per pixel. Added a regression comparing the no-cone helper result exactly against the center-sample angular factor. Runtime execution remains pending.


Lighting update (2026-12-15): Normative surface-normal correction: replaced the renderer's central-difference gradient with the SVG 1.1 §15.14 3×3 Sobel kernels. The implementation selects the prescribed kernel and normalization factor for interior pixels, each edge, and each corner, samples the alpha height field at the transformed kernel offsets, then applies the affine inverse-transpose conversion. Both diffuse and specular renderers share this path. Added a planar alpha-ramp regression checking all nine interior/edge/corner classes against the same analytically expected normal. This remains source-level evidence until Go tests and independent-renderer comparisons run.


Lighting edge-case update (2026-12-15): added deterministic handling for 1×N and N×1 alpha height maps. The singleton axis has no measurable height slope; the remaining axis uses centered differences for interior samples and one-sided differences at its endpoints. A 1×1 height map yields a flat normal. Added analytical regressions for all three shapes. This is an implementation-defined fallback for degenerate raster dimensions; SVG 1.1's published Sobel tables describe interior, edge, and corner cases but do not separately specify singleton-width/height images. Go test execution and independent-renderer comparison remain pending.


### Lighting singleton-origin regression (2026-12-15)

- Added non-zero-origin image.Rectangle coverage for 1×N and N×1 alpha height maps. The fixtures verify that singleton-axis normal calculation respects Bounds().Min rather than assuming an origin of (0,0), while preserving the analytically expected remaining-axis slope.
- This is source-level regression coverage only. Local Go test execution and independent SVG renderer comparison remain outstanding; Filter lighting L5 acceptance and Background Inputs Phase C remain open.


### Specular point-light surface-height regression (2026-12-15)

- Added an analytical specular-lighting regression proving that point-light direction uses the alpha-derived surface Z coordinate, and that the resulting highlight alpha and premultiplied RGB match the expected half-vector calculation.
- This supplements the existing diffuse point-light surface-height regression. It remains source-level evidence until local Go execution and independent SVG renderer comparison; lighting L5 acceptance remains open.


### Lighting preflight atomicity follow-up (2026-12-15)

- Extended the L5 preflight from affine invertibility to sampling inputs: finite non-negative surface scale, positive finite kernel units, and valid spotlight focus exponent, limiting cone angle, and target direction are validated before raster iteration.
- Added paired diffuse/specular destination-atomicity regressions for invalid surface scale and spotlight focus exponent. This prevents known per-pixel validation failures from occurring after earlier pixels have already been written.
- Filter Lighting L5 remains open pending Go test execution, full-suite/vet/race checks, allocation-failure strategy, and independent SVG renderer comparison.


### Lighting direct-input validation follow-up (2026-12-15)

- Hardened both lighting renderers against invalid internal/direct-call inputs: transformed point/spot light positions must be finite; diffuse/specular constants must be finite and non-negative; specular exponent must be finite and in [1, 128].
- Added atomicity regressions for NaN coefficients and NaN/Inf point-light coordinates. This complements parser-level validation and prevents malformed in-memory parameters from silently producing empty or partially written output.
- L5 remains open pending executable Go test results, full-suite/vet/race checks, resource-allocation strategy, and independent SVG renderer comparison.


### Lighting source/destination aliasing follow-up (2026-12-15)

- Added a source snapshot before raster writes in both lighting paths to guarantee stable alpha-height sampling under exact or partial source/destination memory overlap.
- Added diffuse and specular in-place rendering regressions with varying alpha height fields and point lights.
- The correctness-first snapshot introduces an additional surface allocation; evaluate bounded allocation/resource policy and run Go tests before treating this safety item as accepted. Filter Lighting L5 remains open.


### Lighting overlapping-subimage coverage (2026-12-15)

- Added paired diffuse/specular regressions for partially overlapping source and destination subimages sharing a parent pixel buffer, including differing bounds and non-compact row stride.
- Assertions compare the rendered intersection against an independent-source reference; pixels outside the source/destination intersection are intentionally excluded because the renderer does not write them.
- Snapshot allocation/resource policy and runtime test execution remain outstanding; L5 is not yet accepted.


### Lighting snapshot bounds and resource-accounting follow-up (2026-12-15)

- Added direct coverage for cloning a non-zero-origin subimage whose source stride is inherited from a wider parent surface; verify logical bounds and pixel-for-pixel preservation.
- Resource-limit integration remains deliberately unresolved. The filter pipeline already owns a temporary-surface pixel budget, but direct diffuse/specular renderers currently do not receive it. Follow up by threading the existing budget through lighting primitive allocation/dispatch; do not add a second independent hard-coded cap.
- Filter Lighting L5 remains open pending budget integration, executable tests, and independent SVG renderer comparison.


### Lighting snapshot resource accounting (2026-12-15)

- Integrated both lighting primitives' source snapshots with the existing temporary-surface pixel budget rather than introducing a separate cap. The filter execution path uses budget-allocated auxiliary surfaces; standalone renderer entry points continue to snapshot defensively.
- Added DiffuseLighting and SpecularLighting budget-exhaustion tests verifying `ErrTemporaryPixelLimit`, unchanged destination bytes, restored budget accounting, and cleared filter recursion state.
- Go test execution and independent SVG renderer comparison remain outstanding. Filter Lighting L5 is still not accepted.


### Lighting named-result and primitive-region coverage (2026-12-15)

- Added paired end-to-end tests for DiffuseLighting and SpecularLighting using named `feFlood` inputs and explicit primitive subregions.
- The cases verify both input-reference resolution and clipping of the lighting result to the declared primitive region.
- Local Go test execution remains unavailable because the GitHub host could not be resolved from the execution environment; do not treat this coverage addition as a passing test run.


### Lighting fractional kernel-unit sampling (2026-12-15)

- Added coverage for fractional and anisotropic `kernelUnitLength` parsing and sampling, including non-uniform affine transforms.
- The planar height-field regression checks that bilinear neighborhood sampling preserves the analytic gradient across fractional kernel spacings and applies the expected gradient scaling under non-uniform affine transforms.
- Go tests and independent renderer comparison remain outstanding; this milestone is coverage work, not a conformance pass.


### Lighting affine kernel conformance follow-up (2026-12-15)

- Added `filter_lighting_affine_kernel_regression_test.go` to exercise fractional anisotropic `kernelUnitLength` under rotation, non-uniform scale, shear, and reflection in one focused matrix.
- The fixture uses a planar alpha height field with an analytic normal and verifies that transformed kernel sampling plus inverse-transpose conversion recovers the expected device-space normal.
- This is source-level regression coverage only. No local Go test or independent-renderer result is claimed; Filter Lighting L5 acceptance remains open.


### Lighting surface-normal sign correction (2026-12-15)

- Corrected the shared Sobel and singleton-dimension gradient paths so the surface normal points opposite the direction of increasing alpha-derived height, as required by the height-field normal `(-dH/dx, -dH/dy, 1)`.
- The prior implementation negated the sampled gradient and then negated it again when constructing the normal. This made the lighting response invert on rising ramps. Existing analytical tests that had inconsistent positive-slope expectations were corrected; the affine fractional-kernel regression now checks the same normative orientation.
- This is an implementation correction with source-level regression coverage. Runtime Go tests and independent-renderer comparison have not been executed; lighting acceptance remains open.


### Lighting coefficient saturation correction (2026-12-15)

- Corrected both lighting renderers to apply saturation after multiplying by the corresponding lighting-color channel. This preserves the SVG 1.1 equations for legal non-negative diffuse/specular constants greater than 1, especially with non-white lighting colors.
- Added regressions for diffuseConstant=2 with mid-gray light and specularConstant=2 with tinted light; expected values check final opaque saturation and premultiplied specular alpha.
- Runtime Go tests and independent-renderer comparison remain outstanding; this is not an acceptance claim.


### Spotlight cone boundary coverage (2026-12-15)

- Added exact angular boundary tests for zero-degree and 180-degree spotlight limiting cones, including the forward-hemisphere restriction and focus-exponent attenuation.
- The tests isolate the angular factor from raster coverage so boundary semantics can be evaluated analytically.
- The existing 4×4 subpixel cone-edge estimate remains a quality approximation requiring renderer comparison; runtime tests have not been executed.


### Lighting color-space regression extension (2026-12-15)

- Added specular-lighting coverage comparing sRGB and linearRGB with a tinted mid-gray lighting color and a nontrivial half-vector contribution.
- The regression checks the encoded output alpha and premultiplied channel, complementing the existing diffuse-lighting color-space test.
- Runtime Go tests and independent-renderer comparison remain pending.


### Point-light distance semantics coverage (2026-12-15)

- Added diffuse and specular regressions proving that moving a point light along the same ray does not introduce distance falloff into the lighting result.
- This guards against accidentally applying physical inverse-square attenuation to SVG filter lighting. Runtime and reference-renderer verification remain pending.


### Scale-safe lighting vector normalization (2026-12-15)

- Lighting vector length now uses overflow/underflow-resistant `math.Hypot` calculations, and direction normalization no longer discards nonzero vectors solely because their magnitude is below a fixed epsilon.
- Added tiny- and large-coordinate point-light direction regression cases. Runtime verification remains pending.


### Overflow-safe light-direction differences (2026-12-15)

- Added scale-before-subtract direction calculation for PointLight and Spotlight, preserving valid directions for large finite coordinates whose direct subtraction would overflow.
- Added extreme-coordinate regressions for both light types. Runtime test execution remains pending.


### Affine lighting-source coordinate coverage (2026-12-15)

- Added pixel-equivalence tests for PointLight and SpotLight under combined non-uniform scale, shear, and translation, covering both diffuse and specular renderers.
- The reference render uses equivalent device-space light and spotlight target coordinates. Runtime verification remains pending.


### Scale-normalized lighting normal transforms (2026-12-15)

- Lighting normal conversion now evaluates affine invertibility using a scale-normalized determinant instead of a fixed absolute threshold, avoiding false rejection from determinant underflow/overflow.
- The inverse-transpose normal direction is assembled with determinant-aware scaling to avoid overflow for near-singular but invertible matrices.
- Added source regressions for extreme uniform scales and near-singular transforms. Runtime verification remains pending.


### DistantLight direction transform coverage (2026-12-15)

- DiffuseLighting and SpecularLighting now share one DistantLight affine-direction mapping helper, preventing semantic drift between renderers.
- Added geometry tests for rotation, reflection, non-uniform scale with shear, and translation independence. Runtime verification remains pending.


### SVG Filter Lighting — extreme DistantLight transform scales (2026-12-15)

- Made DistantLight affine direction mapping scale-safe across the complete 3D vector. The normalization scale includes the unchanged Z component so that the transformed XY-to-Z ratio remains correct.
- Added regressions for 1e-300 and 1e300 uniform affine scales, including Z-dominance checks. This closes a source-level numeric-range gap; it is not runtime or renderer conformance evidence.
- Continue with affine edge cases, execute focused/full Go tests when a working Go environment is available, and compare canonical lighting fixtures with an independent SVG renderer. Keep GitHub CI infrastructure failures waived as requested.


### Lighting follow-up — DistantLight anisotropic affine matrices (2026-12-15)

- Extended DistantLight transform regression coverage to extreme anisotropic scale, large/small sheared reflection, and near-singular invertible matrices.
- The new tests verify finite normalized direction output. Exact vector expectations and independent-renderer fixtures remain follow-up work; do not mark the lighting feature complete on these tests alone.
- Next: audit PointLight/SpotLight coordinate transforms at extreme ranges, then execute focused/full Go tests and compare canonical fixtures with an independent SVG renderer. CI infrastructure failures remain temporarily waived.


### Lighting follow-up — PointLight/SpotLight coordinate range (2026-12-15)

- Added regression coverage for near-coincident PointLight coordinates at the high end of float64 and SpotLight angular attenuation under extreme uniform coordinate scaling.
- Keep this distinct from affine CTM mapping coverage: transformed light and target positions in the render dispatch still require end-to-end tests under rotation, shear, reflection, and large finite translations.
- Next: add raster-level equivalence tests for PointLight/SpotLight transformed coordinates and explicit Z preservation, then run focused/full Go tests and independent SVG renderer fixtures when available. CI infrastructure failures remain temporarily waived.


### Lighting follow-up — affine PointLight/SpotLight render equivalence (2026-12-15)

- Added diffuse and specular render tests covering PointLight and SpotLight under rotation, reflection, and shear/non-uniform scaling. SpotLight tests transform both the source and target coordinates while preserving Z.
- Next: expand to non-flat alpha height maps and non-zero-origin image bounds, then verify filter-region behavior and compare output with an independent SVG implementation. Do not mark the lighting protocol complete until those checks and the Go test suite are executed.


### Lighting follow-up — non-flat surfaces and offset image bounds (2026-12-15)

- Added PointLight/SpotLight render equivalence checks for both diffuse and specular lighting on a non-flat alpha height field with non-zero, negative-origin image bounds.
- Compared several interior pixels to exercise transformed surface gradients rather than only flat-surface normals.
- Next: target explicit filter primitive subregion clipping and boundary sampling semantics, then run Go tests and compare independent renderer output. Protocol completion remains blocked on those validations.


### Lighting follow-up — destination clipping vs. SVG primitive subregions (2026-12-15)

- Added regression tests confirming lighting renderers write only within the destination/source bounds intersection, including offset SubImages and unchanged surrounding backing pixels.
- Do not treat this as complete SVG filter subregion coverage: the caller-level primitive region x/y/width/height handling, fractional edge conversion, and objectBoundingBox units still require end-to-end verification.
- Next: trace and test primitive subregion application through the filter graph, then compare canonical output with an independent renderer.


### Primitive-region fractional edge follow-up (2026-12-15)

- Added direct tests for outward rounding of fractional primitive-region bounds and clipping of negative/right-overflowing regions.
- Remaining: render-level fractional edge coverage under translation/rotation/shear, and independent renderer comparison. Keep conservative allocation bounds distinct from actual pixel-coverage semantics.


### Sobel edge coverage follow-up (2026-12-15)

- Added full 2D Sobel corner/edge/interior checks using a non-zero, partly negative source origin. This specifically exercises image-coordinate addressing at every edge class.
- Remaining: affine-transformed stencils at source boundaries, fractional primitive-region render edges, and independent SVG renderer comparisons.


### Affine Sobel boundary follow-up (2026-12-15)

- Added non-zero-origin, full-boundary Sobel checks under an affine shear. All corners, edges, and an interior point are compared against the analytic device-space plane normal.
- Remaining: rotation/reflection and anisotropic kernel-unit boundary matrices; end-to-end fractional primitive-region rendering; independent renderer comparison.


### Anisotropic Sobel boundary matrix (2026-12-15)

- Added non-zero-origin Sobel edge/corner coverage for fractional isotropic and anisotropic kernelUnitLength values.
- Next high-risk gap: rotation/reflection can orient stencil axes differently from device-space image edges, while edge coefficient selection currently classifies device-space bounds. Audit and add a regression before changing the implementation; then cover complete fractional primitive-region rendering.


### L27 Transformed Sobel boundary conformance matrix (2026-12-15)

- Added all-nine-position boundary coverage on a non-zero-origin alpha height field for quarter-turn rotation, horizontal/vertical reflection, rotated reflection, and shear.
- Crosses those transforms with fractional isotropic and anisotropic kernelUnitLength values. Each case checks the analytic planar surface normal, not merely finite output.
- Validation status: source-level regression committed; it has not been executed locally. Do not treat it as passing until focused lighting tests and the complete Go suite run.
- Next stage: (1) inspect/fix any transformed edge-stencil classification failures exposed by the matrix; (2) add end-to-end fractional primitive-region fixtures under translation, rotation, and shear, including objectBoundingBox/filterUnits cases; (3) compare canonical DiffuseLighting and SpecularLighting SVGs against an independent renderer; (4) run go test ./..., go vet ./..., and targeted race/fuzz checks when a working Go toolchain is available.
- Keep the GitHub Actions runner-allocation issue waived as requested; do not weaken workflow definitions to mask it. Continue directly on main and keep runtime dependency policy unchanged.


### L28 Arbitrary-angle Sobel transform coverage (2026-12-15)

- Extended the all-boundary transformed-kernel matrix with 30° and 45° rotations, rotated anisotropic scaling, and rotated anisotropic reflection.
- This avoids treating quarter-turn axis swaps as sufficient evidence for general affine orientation.
- Validation remains pending: execute the focused test first and investigate any boundary failures before modifying edge-stencil selection. Then proceed to fractional primitive-region end-to-end tests and independent renderer comparison.


### L29 Fractional lighting primitive-region rendering (2026-12-15)

- Added end-to-end DiffuseLighting and SpecularLighting fixtures with fractional x/y/width/height primitive bounds.
- Verifies the conservative raster rectangle uses floor(minimum) and ceil(maximum), with no output outside the clipped primitive subregion.
- This checks userSpaceOnUse primitiveUnits. Next add objectBoundingBox primitiveUnits, percentage dimensions, and affine transformed fractional bounds; compare pixel output with an independent SVG renderer.
- Tests are committed but not yet executed locally. GitHub Actions runner-allocation failures remain waived; do not alter CI definitions.


### L30 Transformed primitiveUnits and percentage conformance (2026-12-15)

- Added render-level DiffuseLighting and SpecularLighting coverage for objectBoundingBox fractional coordinates, objectBoundingBox percentages, and userSpaceOnUse viewport-relative percentages.
- Next verify the same coordinate modes under target translation, rotation, non-uniform scale, and shear, including omitted x/y/width/height defaults inherited from the input subregion.
- Add cross-renderer pixel fixtures for the resulting clipped primitive regions; distinguish conservative integer allocation bounds from SVG pixel-coverage semantics.
- Run the focused lighting tests and full Go validation when a working runner is available. Do not count unexecuted fixtures as passing and do not alter CI to hide runner allocation failures.


### L31 Affine-transformed Lighting primitive regions (2026-12-15)

- Added DiffuseLighting and SpecularLighting render fixtures for objectBoundingBox primitive regions under translation, quarter-turn rotation, non-uniform scaling, shear, and fractional translation.
- Remaining in this stage: exercise omitted x/y/width/height defaults inherited from named and current input subregions under the same transforms; add independent renderer pixel comparisons; execute focused and full Go tests.
- Keep conservative raster allocation bounds separate from true SVG pixel-coverage semantics. Do not claim conformance from source-only tests.


### L32 Independent Lighting primitive-region conformance (2026-12-15)

- L31 now includes transformed objectBoundingBox lighting regions and omitted x/y/width/height inheritance from both named and implicit current inputs.
- Next establish independent-renderer reference outputs for the canonical fixtures, documenting renderer/version, color profile, and rasterization tolerances. Compare pixels and alpha bounds separately so conservative allocation bounds are not mistaken for pixel coverage.
- Review all primitiveUnits percentage and affine cases for spec ambiguities before changing implementation. Add regression tests for any demonstrated mismatch.
- Execute focused lighting tests, full Go tests, vet, and targeted race checks when the Go toolchain/runner is available. Keep CI workflow definitions unchanged while the runner-allocation issue is waived.


L32 progress update (2026-12-15): added partial-default inheritance cases for Lighting primitives. The matrix covers individually explicit x/y/width/height and paired x+width / y+height, while the remaining components inherit the named input subregion through a translated objectBoundingBox target. The independent renderer reference set and execution evidence are still outstanding; keep L32 open until those are recorded.


L32 progress update (2026-12-15): added an independent-renderer comparison corpus under `testdata/filter-lighting-reference/` and `scripts/compare-filter-lighting-reference.sh`. The harness uses librsvg's `rsvg-convert`, the project CLI, and `cmd/pngdiff`; it records renderer/toolchain versions and preserves PNG and JSON artifacts. Next run it in a provisioned Go+librsvg environment, investigate each difference (especially lighting color-space and alpha behavior), and expand fixtures to cover point/spot and omitted-component inheritance. The corpus is not yet executed and does not constitute conformance evidence.


L32 progress update (2026-12-15): expanded the independent Lighting corpus with a SpotLight fixture. It uses a named `feFlood` input and explicitly sets x/width while inheriting y/height, under a translated target; the reference script now renders all three light-source families across the corpus (distant, point, spot). Next obtain actual librsvg output and inspect channel/alpha differences. Do not mark this stage accepted from fixture presence alone.


L32 progress update (2026-12-15): completed the light-source/primitive reference matrix at fixture level. Added DiffuseLighting PointLight and SpotLight cases; together with the existing DiffuseLighting DistantLight and SpecularLighting Distant/Point/Spot cases, the corpus now has at least one standalone reference input for every combination of the two lighting primitives and three light-source types. This is fixture coverage only: run librsvg comparisons, inspect differences, and verify test execution before acceptance.


### L33 Affine anisotropic Lighting reference fixture (2026-12-15)

- Added a standalone DiffuseLighting reference SVG combining fractional anisotropic `kernelUnitLength`, objectBoundingBox filter/primitive units, a fractional primitive region, PointLight, linearRGB, and a translated/rotated/skewed target.
- Registered the fixture in `scripts/compare-filter-lighting-reference.sh` and documented its coverage in the reference corpus README.
- Validation remains pending: the script has not been executed, so no librsvg pixel agreement is claimed. The fixture is intended to expose transform/kernel sampling and primitive-region edge differences.
- Next: add a matching SpecularLighting fixture, then run the entire corpus with Go and librsvg installed. Analyze alpha bounds and RGBA channel errors separately; execute focused lighting tests and the full Go suite when a working Go environment is available. Continue directly on main; do not alter CI workflows.

### L34 Matching affine anisotropic Lighting reference matrix (2026-12-15)

- Added the SpecularLighting counterpart to L33: SpotLight cone/focus, fractional anisotropic `kernelUnitLength`, objectBoundingBox primitive coordinates, sRGB, and a translated/rotated/skewed target.
- The comparison script now includes both diffuse and specular affine anisotropic fixtures, closing the fixture-presence gap between the two lighting primitives for this transform/sampling combination.
- Acceptance remains blocked on actual librsvg/project rendering, pixel-difference analysis, and executable Go tests. Do not infer a pass from the corpus or script registration.
- Next: run all six reference fixtures with recorded Go/librsvg versions; classify alpha-boundary, color-space, and per-channel differences; add regression tests for demonstrated defects. Then resume the broader SVG 1.1 filter/module conformance inventory.

### SVG protocol coverage — L35 next-stage plan (2026-12-15)

The affine anisotropic lighting reference fixture pair has been authored and registered. This closes fixture creation only; the reference harness and Go tests remain unexecuted, so lighting is still **Implemented — unverified**. The next stage will (1) preserve the lighting validation gate and record real Go/librsvg evidence when a provisioned environment is available; (2) add explicit parser assertions for normative defaults and omitted optional lighting attributes; and (3) start a primitive-by-primitive SVG 1.1 Filter Effects contract matrix covering attributes/defaults, inputs/results, units/subregions, color spaces, errors, and resource bounds. No overall coverage percentage will be stated until the specification denominator and exclusions are fixed.

L35 progress update (2026-12-15): added parser tests asserting SVG lighting primitive defaults and light-source defaults, including the default one-unit kernel spacing and white lighting color. Added a separate optional-attribute regression proving that omitted limitingConeAngle is not equivalent to explicit 0°, and that explicit 0°/180° boundaries are accepted. Tests are committed but not executed. Lighting remains unaccepted pending focused/full Go validation and actual reference-corpus comparison.

L35 progress update (2026-12-15): parser tests now cover kernelUnitLength's one-value expansion to both axes and the two-value comma/whitespace forms, in addition to primitive/light defaults and optional spotlight cone semantics. No test execution is claimed.

## Phase 2 — SVG 1.1 Filter Effects primitive contracts (L36, 2026-12-15)

The next implementation slice is a primitive-by-primitive contract audit, beginning with feBlend's normative default mode. Added a rendering equivalence regression comparing omitted mode with explicit mode="normal". The SVG protocol inventory and conformance plan now track L36 and the remaining primitive queue.

Status: source-level test and plan committed; Go execution and independent-renderer comparison are not claimed. Continue directly on main. The next narrow slices are feComposite and feOffset defaults, then the remaining primitive input/default/region/color-space/resource contracts. Keep GitHub Actions runner-allocation failures waived as requested without changing workflow definitions. Do not publish a global SVG coverage percentage until the S0 denominator and exclusions are fixed.


L36 progress update (2026-12-15): added render-equivalence regressions for feBlend's default normal mode and feOffset's default zero dx/dy. These are authored source-level checks only; no local Go execution or independent-renderer result is claimed. The next contract slice is feComposite's default over operator and zero-valued arithmetic coefficients.


L37 progress update (2026-12-15): added render-equivalence regressions for the SVG 1.1 feComposite defaults: omitted operator versus explicit operator="over", and omitted arithmetic k1/k2/k3/k4 versus explicit zero coefficients. The implementation already applies these defaults in both validation and execution paths; this increment pins the observable rendering contract. Tests are authored but have not been executed locally, and no independent-renderer comparison is claimed. Next audit feComposite input defaulting and validation boundaries, then continue the per-primitive contract matrix. Keep CI runner-allocation failures waived without changing workflow definitions; continue directly on main.

L37 follow-up (2026-12-15): extended feComposite contract coverage with render-equivalence for omitted first-primitive `in` versus explicit `in="SourceGraphic"`, plus a negative rendering test proving the required `in2` attribute is rejected when absent. These are source-level regressions only; execution and independent-renderer comparison remain outstanding. Next cover omitted `in` after a prior primitive (previous-result default), then audit region propagation and arithmetic coefficient validation boundaries.

L37 follow-up (2026-12-15): added a render-equivalence regression proving that omitted `in` on a non-first filter primitive selects the immediately preceding primitive result (the fixture compares omission with the explicit named result). The feComposite default/input matrix now covers the default operator, arithmetic coefficient defaults, first-primitive input default, subsequent-primitive input default, and required `in2`. All remain source-authored and unexecuted locally. Next focus on primitive subregion inheritance and arithmetic coefficient validation/bounds.

L37 continued (2026-12-15): audited feComposite arithmetic coefficient handling against the SVG 1.1 formula and Filter Effects definitions. Removed the implementation's arbitrary absolute-value cap of 16 in both validation and execution; finite numeric coefficients remain parsed and non-finite values remain rejected. Added a regression accepting a finite coefficient of 20 and table-driven rejection tests for NaN/Inf/-Inf. Also corrected the first-primitive default-input fixture so feComposite is genuinely the first primitive and its second input is a valid SourceGraphic reference. This corrects the earlier mislabeled fixture rather than expanding scope. Tests remain unexecuted locally; no renderer parity claim is made. Next continue auditing primitive subregion extent/union semantics and arithmetic channel clamping against the normative model.

L37 continued (2026-12-15): added focused unit coverage for feComposite's default primitive subregion: the output extent unions both named input subregions, and when `in` is omitted the current previous-primitive region is included alongside `in2`; the union is clipped to the filter region. Added `filter_composite_region_test.go`. The test source is committed but has not been run. Arithmetic coefficient handling now accepts any finite parsed value while rejecting non-finite values. Next audit the arithmetic component-clamping/premultiplication contract and run the focused filter tests when a local execution environment is available.

L37 continued (2026-12-15): added direct 1×1 premultiplied-pixel regression tests for all five Porter-Duff feComposite operators (over, in, out, atop, xor), with independently calculated expected RGBA bytes, plus arithmetic output component-clamping coverage. New file: `filter_composite_pixel_test.go`. The formulas are grounded in SVG Filters and SVG Compositing; test execution remains pending, so this is source-level coverage only.

L37 continued (2026-12-15): expanded `filter_composite_pixel_test.go` with a non-overlapping-bounds over case (verifies the output preserves pixels from both input extents) and arithmetic lower-bound clamping. Together with the existing table, direct pixel tests now exercise all five Porter-Duff formulas, disjoint input extents, and arithmetic upper/lower clamp. All tests are committed but still unexecuted; this remains an implementation coverage increment, not conformance sign-off.

L37 continued (2026-12-15): corrected `feComposite` arithmetic output handling. The implementation previously applied an extra RGB<=alpha clamp after every operator. SVG Filter Effects defines arithmetic as component-wise RGBA math with each result component clamped to [0,1]; it does not specify this additional cross-channel clamp. The extra clamp is now limited to Porter-Duff operators, while arithmetic channels are clamped independently by the byte conversion. Added a regression case where arithmetic output RGB legitimately exceeds alpha, plus ten transparent/opaque boundary cases for the five Porter-Duff operators. This follows the published component-wise rule; historical discussion documents interoperability concerns around non-premultiplied intermediate results. Status: authored, unverified pending Go tests and reference-renderer comparison.

L37 continued (2026-12-15): fixed arithmetic component clamping and added transparent/opaque Porter-Duff boundary tests. Also began the next SVG 2 coverage increment: implemented `feComposite operator="lighter"` (component-wise premultiplied source + destination, clamped per channel) in validation and rendering, with direct pixel tests for unsaturated and saturated sums and an SVG-level acceptance test. The SVG 1.1 operator set remains unchanged in conformance scope; `lighter` is tracked as SVG 2 support. All new tests remain unexecuted pending local Go test capability and independent renderer comparison.

L37 correction (2026-12-15): a follow-up source audit found that the previous arithmetic RGB/alpha clamp change had modified a different compositing block, while the actual `compositeFilterSurfaces` helper still clamped all operators. Corrected the actual helper in commit `3d4d248`; the existing independent-channel regression now targets the real rendering pixel path. This is a corrective fix, not a new conformance claim. Go tests and renderer comparison remain pending.

L37 corrective audit (2026-12-15): restored the unrelated `blendFilterSurfaces` premultiplied-alpha clamp after identifying that an earlier overly broad text replacement had touched that helper. The arithmetic-specific guard is now scoped only to `compositeFilterSurfaces`. This avoids an undefined operator reference in feBlend and keeps the two primitives' pixel semantics separate. Still pending Go test execution.

L37 color-space follow-up (2026-12-15): corrected a second arithmetic-channel loss in the actual default linearRGB pipeline. `feComposite` converts its output back to sRGB; the shared conversion helper previously clamped the unassociated channel to 1 and then clamped the premultiplied result to alpha. Arithmetic can legally produce independently clamped RGBA components with RGB greater than alpha, so both clamps changed the arithmetic result. The conversion now preserves above-alpha components through the transfer function while retaining alpha. Added `TestFilterColorSpaceConversionPreservesArithmeticRGBAboveAlpha`, including a round-trip assertion. This change is safe for ordinary premultiplied-valid pixels because their unassociated channels already lie in [0,1]. Test execution and independent renderer comparison remain pending.

L37 zero-alpha follow-up (2026-12-15): arithmetic output can also contain nonzero RGB with zero alpha (for example, subtracting two half-alpha inputs with different colors). The color-space conversion helper previously cleared every such sample, losing RGB that a later arithmetic primitive may consume. For zero-alpha samples, conversion now treats the stored premultiplied component as the unassociated component and applies the transfer function without multiplying by alpha; alpha remains zero. Added `TestFilterColorSpaceConversionPreservesZeroAlphaArithmeticRGB` for sRGB-to-linear conversion and round-trip preservation. This convention is consistent with the zero-alpha unpremultiplication rule described by CSS Color 4; Filter Effects itself specifies premultiplied filter inputs and component-wise arithmetic. This is a semantic edge case and still requires independent renderer comparison. Tests remain unexecuted.

L37 chained arithmetic regression (2026-12-15): added an end-to-end SVG fixture with two consecutive feComposite arithmetic primitives. The first creates nonzero red with zero alpha by subtracting a half-opacity blue flood from a half-opacity red SourceGraphic; the second consumes the named first result and adds a constant to make the preserved red observable in the final rendered pixel. The test asserts the final alpha and that red remains measurably above green. This exercises the complete primitive-result storage, default linearRGB conversion, named-result lookup, second-primitive conversion, arithmetic, and final compositing path. Test is committed but unexecuted; reference-renderer comparison remains pending.

L38 feMerge data-flow regression (2026-12-15): added an end-to-end SVG fixture that routes a nonzero-RGB/zero-alpha feComposite arithmetic result through a one-node feMerge, then consumes the named merge result in a subsequent arithmetic primitive. This covers the merge primitive's color-space conversion and source-over accumulation path. The test is committed but unexecuted; expected output still requires execution and independent-renderer comparison.

L39 feBlend pixel-math regression coverage (2026-12-15): added direct pixel tests for all five Filter Effects 1 feBlend modes (normal, multiply, screen, darken, lighten), a normal-feBlend versus feComposite-over equivalence test, and an output premultiplied RGB/alpha bound test. The test inputs are explicitly valid premultiplied RGBA. This deliberately does not treat feComposite arithmetic's component-wise intermediate values with RGB > alpha as valid premultiplied feBlend inputs; Filter Effects' general primitive-input model assumes premultiplied RGBA. Tests are committed but unexecuted.


L39/L40 filter-contract update (2026-12-15): feBlend's five SVG 1.1 mode formulas and normal/over equivalence now have direct pixel fixtures. The premultiplied-output boundary fixture was corrected to use only valid premultiplied RGBA inputs across all five modes; the earlier out-of-range sample was invalid evidence and is explicitly superseded. Tests remain unexecuted. L40 now targets feBlend input defaults, required in2, result naming, primitive subregion extent, color-interpolation, and independent-renderer comparison. Do not mark feBlend accepted until those checks and local Go execution are complete.


L40 progress (2026-12-15): added feBlend contract regressions for first/subsequent omitted-input defaults, required in2 validation, and default primitive subregion union/clipping (including omitted-in current-result inclusion). Added in `filter_blend_contract_test.go`. Tests remain unexecuted; color-interpolation, rendered disjoint-region behavior, and independent renderer comparisons are still required. Phase 2 remains open.


L41 feComposite default-region integration (2026-12-15): added `filter_composite_default_input_region_render_test.go`. The end-to-end fixture gives the two named inputs disjoint primitive subregions and verifies that the default feComposite output region is their clipped union: both input islands remain visible and pixels outside the union remain transparent. This complements the existing helper-level union/clipping tests and the default operator/input/coefficient regressions. The new test is authored but not executed; next audit feComposite's operator-specific input requirements, arithmetic component behavior, color-interpolation, and invalid operator handling, then compare representative fixtures with an independent renderer. Do not mark feComposite accepted from source-level tests alone.


L41 feComposite operator contract update (2026-12-15): added `filter_composite_operator_contract_test.go`. It exercises acceptance of all six SVG 1.1 operators (over, in, out, atop, xor, arithmetic), separately records the SVG 2 `lighter` extension, rejects an unknown operator, and verifies that arithmetic-only coefficient parsing is not applied to non-arithmetic operators. This is parser/render-entry contract coverage; it does not replace pixel-formula tests or independent renderer comparison. Tests remain unexecuted.

### SVG protocol coverage — L36 follow-up: special filter input defaults (2026-12-15)

- Added first-primitive and subsequent-primitive omitted-`in` equivalence tests for `feTile`, `feDiffuseLighting`, `feSpecularLighting`, and `feDropShadow`.
- Added an `feImage` regression proving that `href`, not a stray `in` attribute, selects its resource content.
- These tests complete the source-level regression gap recorded in protocol inventory L80. They are **Implemented — unverified**; no local Go execution or independent-renderer pass is claimed.
- Next stage: test input-region unions and primitive-subregion clipping for `feTile` and Lighting when implicit SourceGraphic and named-result regions differ; then continue the remaining Filter Effects primitive contract matrix.
- Preserve direct development on `main`, standard-library-only dependencies, bounded resource behavior, and the temporary CI waiver. Do not alter workflows to mask runner allocation failures.

### SVG protocol coverage — L37 follow-up: special input/subregion interactions (2026-12-15)

- Added pixel-equivalence regressions for `feTile` and both lighting primitives when omitted `in` resolves to a preceding named `feFlood` result with a smaller, offset primitive subregion.
- The tile fixture independently offsets/enlarges the tile output region to exercise input reference-region selection versus output clipping.
- Status: **Implemented — unverified**. Tests committed on `main`; Go execution and browser-reference comparison remain pending.
- Next: cover disjoint/partial-overlap/fractional input regions and transformed lighting subregions, then consolidate primitive input-region union and clipping rules into a clause-linked acceptance matrix.

### SVG protocol coverage — L38 follow-up: feTile disjoint and clipped named inputs (2026-12-15)

- Added render regressions for a named input wholly outside the filter region and one partially crossing the filter boundary.
- Assertions cover transparent output for the disjoint input and preservation of the clipped overlap when tiled.
- Complements existing empty/transparent named input, source clipping, tile phase, and output-subregion coverage.
- Status: **Implemented — unverified**; Go execution and browser-reference checks remain outstanding.
- Next: add fractional named-input bounds and verify rasterization/repeat phase against an independent browser, then extend lighting input overlap cases.

### SVG protocol coverage — L39 follow-up: fractional feTile named-input bounds (2026-12-15)

- Added an SVG render regression using fractional flood origins and dimensions, merged into a named source pattern and tiled.
- Pixel assertions cover the rasterized three-pixel repeat period, transparent gap, and repeat phase.
- Status: **Implemented — unverified**; Go execution and independent browser comparison remain pending.
- Next: negative fractional origins, fractional vertical extents, transformed bounds, then lighting input/output overlap.

### SVG protocol coverage — L40 follow-up: lighting disjoint input region (2026-12-15)

- Added a render regression for both diffuse and specular lighting where the named height-map region does not overlap the primitive output subregion.
- Checks the lighting output bounds independently from the input bounds and transparent height-field sampling outside the named source.
- Status: **Implemented — unverified**; Go execution and browser-reference checks remain pending.
- Next: partial overlap, input larger than output, then fractional/transformed lighting input bounds.

### SVG protocol coverage — L41 follow-up: lighting input larger than output (2026-12-15)

- Added diffuse/specular lighting regressions where the named height-map input covers the full filter while the primitive output is a smaller explicit subregion.
- Verifies the input extent does not expand the primitive output.
- Status: **Implemented — unverified**; Go execution and browser comparison remain pending.
- Next: partial overlap and fractional/transformed input boundaries.

### SVG protocol coverage — L42 follow-up: partial lighting input/output overlap (2026-12-15)

- Added a diffuse/specular regression with offset input and output rectangles and a non-empty partial intersection.
- Checks that output alpha follows the primitive output region rather than being reduced to the input/output intersection.
- Status: **Implemented — unverified**; Go execution and browser-reference checks remain pending.
- Next: exercise input extending past individual output edges, then fractional and transformed input boundaries.

### SVG protocol coverage — L43 follow-up: directional lighting overlap (2026-12-15)

- Added two directional overlap cases for both lighting primitives: input extends past the output's left/top edges, and input extends past its right/bottom edges.
- Confirms output alpha remains bounded by the declared primitive region.
- Status: **Implemented — unverified**; focused Go tests and browser comparison remain outstanding.
- Next: negative/fractional input origins and transformed input bounds.

### SVG protocol coverage — L44 follow-up: negative fractional lighting input origins (2026-12-15)

- Added negative fractional x/y origin combinations for named height-map inputs, covering diffuse and specular lighting.
- Keeps the primitive output region independent and verifies output clipping.
- Status: **Implemented — unverified**; execute focused Go tests and compare with a browser renderer.
- Next: fractional input/output overlap and transforms applied to the input-producing primitive.

### SVG protocol coverage — L45 follow-up: fractional lighting overlap edges (2026-12-15)

- Added diffuse/specular cases with fractional named-input origins and extents crossing the output's left/top, right/bottom, and all four edges.
- Keeps the explicit primitive output rectangle as the asserted clip.
- Status: **Implemented — unverified**; focused Go execution and browser-reference checks remain pending.
- Next: transform the input-producing source and verify its resulting raster bounds and lighting edge samples.

### SVG protocol coverage — L46 follow-up: rotated lighting named-input bounds (2026-12-15)

- Added diffuse/specular coverage where a fractional objectBoundingBox named input is transformed by a rotated and translated target.
- Omits the lighting primitive region to exercise inherited transformed input bounds.
- Status: **Implemented — unverified**; run focused tests and browser comparison.
- Next: fractional target transforms and edge-sample comparisons for non-axis-aligned source bounds.

### SVG protocol coverage — L47 follow-up: fractional and scaled lighting input transforms (2026-12-15)

- Added diffuse/specular inherited-input region cases under fractional target translation and non-uniform scaling.
- Verifies transformed output bounds when primitive x/y/width/height are omitted.
- Status: **Implemented — unverified**; focused Go and browser-reference checks remain outstanding.
- Next: sheared bounds and transformed height-field edge sampling.



### SVG protocol coverage — L48 follow-up: sheared inherited Lighting bounds (2026-12-15)

- Added a diffuse/specular regression using a named objectBoundingBox height-map whose bounds are inherited by Lighting.
- Applies a shear to the filtered target and checks the conservative device-space output rectangle, transparency outside, and diffuse/specular alpha invariants.
- Status: **Implemented — unverified**; Go execution and independent browser-reference comparison remain outstanding.
- Next: add non-uniform alpha height samples across sheared fractional boundaries, then compare exact edge behavior with a named/versioned renderer.


### SVG protocol coverage — L49 follow-up: non-uniform sheared fractional Lighting height field (2026-12-15)

- Added diffuse/specular coverage using deterministic turbulence and discrete alpha levels through a named height-map result.
- Applies fractional primitive subregions and a fractional translated shear transform; asserts clipping, alpha invariants, and visible height-field variation.
- Status: **Implemented — unverified**; focused Go tests and independent renderer comparison remain pending.
- Next: hand-authored alpha-step edge fixture and browser-reference pixel comparison.


### SVG protocol coverage — L50 follow-up: deterministic alpha-step interpolation (2026-12-15)

- Added a hand-authored transparent/opaque alpha step with fractional samples spanning the discontinuity.
- Verifies independently calculated bilinear height values at sample positions mapped through a shear.
- Status: **Implemented — unverified**; execute the focused Go test and add a complete transformed SVG/browser-reference fixture next.


### SVG protocol coverage — L51 follow-up: end-to-end sheared alpha-step Lighting (2026-12-15)

- Added an SVG-level alpha step using adjacent opacity levels and applies both diffuse and specular Lighting to the group's SourceGraphic under shear.
- Checks conservative transformed clipping and output alpha/color invariants without assuming exact fractional edge rasterization.
- Status: **Implemented — unverified**; next validate group SourceGraphic alpha, run focused tests, and capture a versioned browser reference.


### SVG protocol coverage — L52 follow-up: Lighting alpha-only input semantics (2026-12-15)

- Added end-to-end checks that diffuse Lighting ignores source RGB and that SourceGraphic and SourceAlpha produce equivalent height fields for identical alpha geometry.
- Compares full output pixel buffers across RGB variants.
- Status: **Implemented — unverified**; run focused tests and extend the equivalence matrix to specular Lighting and named intermediate results.


### SVG protocol coverage — L53 follow-up: Specular Lighting alpha-input semantics (2026-12-15)

- Added specular Lighting tests for RGB independence and equivalence among SourceGraphic, SourceAlpha, and a named identity-alpha intermediate.
- Status: **Implemented — unverified**; run the diffuse/specular input matrix and extend to color-interpolation and additional light-source variants.


### SVG protocol coverage — L54 follow-up: Point/spot Lighting alpha inputs (2026-12-15)

- Added SourceGraphic/SourceAlpha equivalence and RGB-independence fixtures for specular point and spot lights.
- Status: **Implemented — unverified**. Next validate non-empty highlight output, named intermediate inputs, and transformed light coordinates.


### SVG protocol coverage — L55 follow-up: Point/spot Lighting fixture validity (2026-12-15)

- Added visible-highlight assertions to prevent empty-output equivalence false positives.
- Added named identity-alpha intermediate comparisons for point and spot lights.
- Status: **Implemented — unverified**; run focused tests and compare spot cone and point-light output against an independent renderer.


### SVG protocol coverage — L56 follow-up: Diffuse Point/Spot Lighting (2026-12-15)

- Extended point/spot alpha-input coverage from specular to diffuse Lighting.
- Added visible-output checks so input-equivalence assertions cannot silently pass on empty images.
- Status: **Implemented — unverified**; next verify transformed light coordinates and spot-cone boundary semantics.


### SVG protocol coverage — L57 follow-up: Point/spot light transform composition (2026-12-15)

- Added nested-versus-flattened affine transform comparisons for Point and Spot light sources.
- Status: **Implemented — unverified**; execute tests, confirm visible highlights, and add explicit transformed spot-axis/cone-boundary checks.


### SVG protocol coverage — L58: transformed Spotlight axis and cone boundary (2026-12-15)

- Added a render-level DiffuseLighting/SpecularLighting regression comparing nested transforms with an equivalent composed matrix for a narrow-cone SpotLight.
- The fixture checks transformed source/target axis equivalence, visible contribution, and a partially covered/attenuated cone-edge pixel.
- Status: **Implemented — unverified**; tests have not been executed and no independent renderer result is claimed.
- Next: add full-pipeline DistantLight direction coverage under rotation/reflection, then run the Lighting suite and the independent reference corpus when a provisioned environment is available.


### SVG protocol coverage — L59: DistantLight affine transform matrix (2026-12-15)

- Added full-pipeline DiffuseLighting and SpecularLighting cases comparing nested transforms with composed matrices under reflection/shear and rotation/shear.
- The regression requires visible output and byte-for-byte equivalence.
- Status: **Implemented — unverified**; no local Go execution or independent renderer result is claimed.
- Next: add analytical direction-value checks for transformed DistantLight vectors, translation invariance, and preservation of the Z component; then execute the lighting and reference suites.


### SVG protocol coverage — L60: analytical DistantLight direction and translation invariance (2026-12-15)

- Added a diffuse-renderer test with an analytically transformed DistantLight vector under reflected/non-uniform/sheared affine terms.
- Checks the expected pixel intensity from the transformed Z component and proves large translation changes do not affect the directional light.
- Status: **Implemented — unverified**; the test is committed but has not run.
- Next: add the matching SpecularLighting analytic half-vector/alpha check, then run focused and independent-renderer validation.


### SVG protocol coverage — L61: analytical SpecularLighting half-vector (2026-12-15)

- Added an analytical specular renderer test for the affine-transformed DistantLight direction, viewer half-vector, highlight alpha, and premultiplied RGB.
- Verifies full-output invariance under large affine translations.
- Status: **Implemented — unverified**; execution and independent renderer comparison remain outstanding.
- Next: audit DistantLight defaults/angle boundaries and the combined filter input/color-space matrix, then continue the remaining Filter Effects primitives.


### SVG protocol coverage — L62: DistantLight angle semantics (2026-12-15)

- Added parser coverage for negative/multi-turn azimuth and both elevation endpoints.
- Added geometry checks for azimuth periodicity and the vertical directions at -90°/+90° elevation.
- Status: **Implemented — unverified**; execution remains pending.
- Next: finish the combined input/color-interpolation matrix across lighting primitives and light sources, then run the Lighting and independent-renderer suites.


### SVG protocol coverage — L63: Lighting color-space matrix across light sources (2026-12-15)

- Added DiffuseLighting sRGB/linearRGB assertions for DistantLight, PointLight, and SpotLight.
- Added corresponding SpecularLighting coverage, including visible-output and premultiplied-channel assertions.
- Status: **Implemented — unverified**; tests are committed but not executed.
- Next: add end-to-end SourceAlpha/named-result × color-space combinations for PointLight and DistantLight, then run the full Lighting suite and independent reference corpus.


### SVG protocol coverage — L64: end-to-end Lighting input/color-space equivalence (2026-12-15)

- Added full-pipeline DiffuseLighting and SpecularLighting tests crossing SourceGraphic, SourceAlpha, and named intermediate `height-map` with sRGB and linearRGB.
- Each color-space case requires visible output and exact center-pixel equivalence among the three input forms for equivalent alpha fields.
- Status: **Implemented — unverified**; tests are committed but not executed.
- Next: extend to PointLight/SpotLight and non-uniform alpha fields, then run the focused/full Go and independent-renderer suites.


### SVG protocol coverage — L65: full Lighting input matrix (2026-12-15)

- Expanded end-to-end DiffuseLighting and SpecularLighting input equivalence to DistantLight, PointLight, and SpotLight.
- Crosses SourceGraphic, SourceAlpha, and named `feFlood` result inputs with sRGB and linearRGB.
- Requires visible output and exact center-pixel equivalence for equivalent alpha-height fields.
- Status: **Implemented — unverified**; tests are committed but have not been run.
- Next: exercise non-uniform alpha height fields through full filter graphs, then audit filter defaults, named-result resolution, and primitive subregion clipping.


### SVG protocol coverage — L66: non-uniform Lighting height fields (2026-12-15)

- Added end-to-end DiffuseLighting and SpecularLighting tests using an SVG alpha gradient as the height field.
- Covers DistantLight, PointLight, and SpotLight; verifies visible output and spatially varying sampled pixels.
- Status: **Implemented — unverified**; tests have not been executed.
- Next: audit default filter inputs, named-result scope/lookup and invalid references, then cover Lighting subregion/filter-region clipping.


### SVG protocol coverage — L67: Lighting primitive subregion clipping (2026-12-15)

- Added DiffuseLighting and SpecularLighting Render tests with explicit user-space filter and primitive units.
- Verifies visible output inside the primitive subregion and transparent output beyond its edges.
- Status: **Implemented — unverified**; tests have not been run.
- Next: test filter-region intersection, partial overlap, and disjoint subregions; then validate named-result/default-input behavior with non-uniform alpha inputs.


### SVG protocol coverage — L68: Lighting filter-region intersection (2026-12-15)

- Added DiffuseLighting and SpecularLighting cases where the filter region clips a larger primitive output.
- Added a fully disjoint filter-region/primitive-subregion case that must produce no visible output.
- Status: **Implemented — unverified**; test is committed but not executed.
- Next: combine fractional/negative primitive bounds with outer filter clipping, then audit named-result invalid/forward references.


### SVG protocol coverage — L69: fractional/negative Lighting region intersection (2026-12-15)

- Added DiffuseLighting and SpecularLighting tests combining a negative-origin fractional primitive subregion with a separate fractional filter region.
- Verifies visible output within the clipped intersection and transparent output outside.
- Status: **Implemented — unverified**; source committed, not executed.
- Next: audit duplicate/missing/forward named-result references and result reuse in Lighting graphs.


### SVG protocol coverage — L70: Lighting named-result redefinition (2026-12-15)

- Added DiffuseLighting and SpecularLighting tests consuming a result name that is redefined after an intervening primitive.
- Confirms the latest result's spatial region is used rather than the stale earlier result.
- Status: **Implemented — unverified**; test committed, not executed.
- Next: determine and test missing/forward-reference input behavior against SVG semantics and independent renderer evidence.


### SVG protocol coverage — L71: unresolved and forward Lighting references (2026-12-15)

- Added DiffuseLighting and SpecularLighting tests for forward and nonexistent named-result inputs.
- Compares each case with its normative omitted-`in` fallback: SourceGraphic for the first primitive, previous primitive result for subsequent primitives.
- Status: **Implemented — unverified**; test committed but not run.
- Next: audit all six built-in filter inputs, filter-local result scope, and nested-filter isolation.


### SVG protocol coverage — L72: Lighting built-in input alpha matrix (2026-12-15)

- Added DiffuseLighting and SpecularLighting equivalence tests for SourceGraphic/SourceAlpha, BackgroundImage/BackgroundAlpha, FillPaint/SourceGraphic, and StrokePaint/SourceGraphic.
- Corrected unresolved and forward named-result handling: Filter Effects treats them as unspecified input; runtime now falls back to the current default input, including SourceGraphic for the first primitive.
- Updated the existing feTile unknown-input test to reflect the same normative fallback.
- Status: **Implemented — unverified**; tests have not been run.
- Next: Lighting-specific backdrop scope, paint-server alpha, and transform/clip integration.

### SVG protocol coverage — L73: Lighting result name scope (2026-12-15)

- Added DiffuseLighting and SpecularLighting coverage for case-sensitive result identifiers and per-filter-invocation result isolation.
- The tests compare unresolved references with omitted-input defaults rather than asserting a hard-coded pixel color.
- Status: **Implemented — unverified**; tests not run.
- Next: nested feImage-triggered filter isolation and longer mixed-primitive result chains.

### SVG protocol coverage — L74: nested feImage result isolation (2026-12-15)

- Added both Lighting primitives' end-to-end tests for nested filter invocation during feImage rendering.
- Verifies no inner-to-outer or outer-to-inner named-result leakage and confirms outer results survive nested execution.
- Status: **Implemented — unverified**; tests not run.
- Next: nested backdrop scope, deeper feImage nesting, and paint-server alpha integration.

### SVG protocol coverage — L75: Lighting backdrop stability (2026-12-15)

- Added DiffuseLighting and SpecularLighting integration coverage where nested feImage filters read both backdrop built-ins.
- The caller resolves BackgroundImage before nested rendering; subsequent Lighting BackgroundAlpha must remain tied to that same caller frame.
- Full pixel-buffer comparison against a control fixture.
- Status: **Implemented — unverified**; tests not run.
- Next: explicit nested backdrop regions and unavailable/disabled ancestor cases.

### SVG protocol coverage — L76: Lighting backdrop input region equivalence (2026-12-15)

- Added matrix coverage for both Lighting primitives and both backdrop built-ins.
- Explicit `enable-background` region is compared against an equivalent half-opacity `feFlood` height map with the same region.
- Status: **Implemented — unverified**; tests not run.
- Next: unavailable nearest-new scope for Lighting, transformed/fractional scope boundaries, then FillPaint/StrokePaint.


### SVG protocol coverage — L77: Lighting unavailable nearest-new scope (2026-12-15)

- Added an integration regression for DiffuseLighting and SpecularLighting when an `feImage`-referenced target is evaluated beneath an unavailable nearest `enable-background="new"` scope while an ancestor backdrop exists.
- The control fixture omits the referenced target Filter; the filtered fixture must not leak the ancestor backdrop into the nested Lighting inputs.
- Status: **Implemented — unverified**. No Go test, vet, or independent renderer pass is claimed.
- Next: transformed/fractional explicit backdrop-region boundaries (negative origins, partial viewport intersection, and affine transforms), then FillPaint/StrokePaint alpha interactions.


### SVG protocol coverage — L78: fractional/negative Lighting backdrop region (2026-12-15)

- Added a DiffuseLighting/SpecularLighting matrix for BackgroundImage and BackgroundAlpha.
- Compares a fractional, negative-origin explicit enable-background region with an equivalent half-alpha flood height map, including viewport-edge clipping.
- Status: **Implemented — unverified**; Go tests and independent renderer comparison have not been run.
- Next: affine transforms on the enable-background scope owner, then FillPaint/StrokePaint alpha coverage.


### SVG protocol coverage — L79: affine-transformed Lighting backdrop region (2026-12-15)

- Added matrix coverage for translated, non-uniformly scaled, rotated, and sheared enable-background scope owners.
- Both Lighting primitives and both backdrop built-ins are compared against equivalent transformed filter-local height maps.
- Status: **Implemented — unverified**; Go tests and independent renderer comparison have not been run.
- Next: transform-list ordering and nested transformed-scope composition, followed by FillPaint/StrokePaint alpha interactions.


### SVG protocol coverage — L80: Lighting transform order and nested scope composition (2026-12-15)

- Added transform-list versus equivalent matrix comparisons for translate/scale order permutations.
- Added nested translated/scaled scope versus flattened affine-matrix coverage for enable-background ownership.
- Both Lighting primitives and both backdrop built-ins are included.
- Status: **Implemented — unverified**; Go tests and independent renderer comparison have not been run.
- Next: audit FillPaint/StrokePaint alpha semantics, including paint-server alpha and fallback behavior.


### SVG protocol coverage — L81: Lighting FillPaint/StrokePaint alpha (2026-12-15)

- Added both Lighting primitives' alpha-equivalence matrix for FillPaint and StrokePaint against SourceGraphic.
- Covers fill-opacity, stroke-opacity, element opacity, gradient stop opacity, and isolation from the opposite paint component.
- Full pixel-buffer comparisons assert that Lighting height is derived from the selected input alpha.
- Status: **Implemented — unverified**; Go tests and independent renderer comparison have not been run.
- Next: pattern paint-server alpha holes and none/fallback behavior, then clip/mask/transform integration.


### SVG protocol coverage — L82: Lighting pattern alpha holes and none/fallback paints (2026-12-15)

- Added pattern-backed FillPaint/StrokePaint alpha comparisons, including transparent tile holes and opacity.
- Added explicit none-paint transparency checks for both Lighting primitives.
- Added unresolved paint-server fallback alpha equivalence checks.
- Status: **Implemented — unverified**; Go tests and independent renderer comparison have not been run.
- Next: clip-path, mask, and affine transform integration for paint built-ins; verify SVG2 paint fallback parsing.


### SVG protocol coverage — L83: Lighting paint built-ins with clip-path and masks (2026-12-15)

- Added clip-path and alpha/luminance mask cases for FillPaint and StrokePaint Lighting inputs.
- Added combined clip/mask and transformed masked-stroke cases.
- Both Lighting primitives are checked against SourceGraphic using complete pixel buffers.
- Status: **Implemented — unverified**; Go tests and independent renderer comparison have not been run.
- Next: audit SVG2 paint fallback tokenization; then test pattern holes with clip/mask and transformed paint-server coordinate systems.


### SVG protocol coverage — L84: Lighting pattern/clip/mask composition (2026-12-15)

- Added regression coverage for patterned FillPaint/StrokePaint transparency through clip-path, alpha masks, luminance masks, combined clip/mask, and patternTransform.
- Both Lighting primitives are checked against SourceGraphic by full pixel-buffer equality.
- Status: **Implemented — unverified**; no Go test or independent renderer run was performed.
- Next: audit SVG2 paint fallback parsing, including missing paint servers and invalid fallback tokens; broaden patternTransform affine coverage.


### SVG protocol coverage — L85: SVG2 paint-server fallback parsing (2026-12-15)

- Added dedicated parsing of local paint-server URLs with optional color or `none` fallback.
- Covered quoted URL fragments, functional color fallback, `currentColor`, omitted fallback, malformed references, and invalid fallback tokens.
- Corrected fill/stroke style resolution so unresolved servers use explicit fallback and invalid declarations do not overwrite inherited paint.
- Added filtered FillPaint and StrokePaint rendering comparisons against literal-color equivalents; Lighting fallback cases from L82 now exercise the corrected parser.
- Status: **Implemented — unverified**; no Go test or independent renderer execution was performed.
- Next: verify resolved gradients/patterns override fallback, then cover fallback with reference cycles and complete Lighting pixel-buffer comparisons.


- L85 follow-up: added currentColor fallback rendering comparisons for FillPaint/StrokePaint under both DiffuseLighting and SpecularLighting; verified by source inspection only, execution pending.


- L85 follow-up: external/relative paint IRIs are preserved as unresolved references so SVG2 fallback colors remain available when the renderer cannot load the external resource; parser cases cover relative and absolute IRIs.


### SVG protocol coverage — L86: Paint fallback with href inheritance and reference cycles (2026-12-15)

- Added full-render comparisons for multi-level inherited Gradient and Pattern servers with fallback colors; resolved servers must win.
- Added cyclic Gradient and Pattern reference cases; unresolved servers must select their explicit fallback.
- Pixel buffers are compared against equivalent baseline documents.
- Status: **Implemented — unverified**; Go test execution and independent renderer comparison have not been run.
- Next: cover Lighting FillPaint/StrokePaint fallback with inherited and cyclic servers; then nested Use/context-paint and external IRI integration.


- L86 follow-up: added DiffuseLighting/SpecularLighting FillPaint/StrokePaint comparisons for cyclic fallback servers and successfully inherited Gradient/Pattern servers.


### SVG protocol coverage — L87: nested Use and contextual paint integration (2026-12-15)

**Plan first; implementation is the next action.** L86's Lighting paint-server fallback matrix has been extended to inherited and cyclic Gradient/Pattern references. The next focused slice closes the interaction boundary between SVG2 contextual paint and local `use` instances, rather than repeating standalone marker context-paint cases.

Scope:
- Exercise `context-fill` and `context-stroke` inside marker content that instantiates local `use` references, including nested `use` chains.
- Cover literal colors and resolved Gradient/Pattern paints as the marker host's context paint; compare complete output buffers with equivalent direct marker geometry.
- Verify that an instance's own explicit `fill`/`stroke` does not accidentally replace the marker host context paint, while explicit child declarations and inherited declarations retain their specified precedence.
- Cover missing, cyclic, and depth-limited local `use` references without leaking context state into sibling instances or later markers.
- Keep external paint-server IRIs explicitly unresolved: network retrieval remains out of scope. Verify that local fragment references are distinguished from relative/absolute external IRIs and that SVG2 fallback behavior remains deterministic.
- Add resource-boundary coverage for repeated nested instances and ensure reference-depth limits remain enforced.

Acceptance:
- Add focused render-level regression tests with full pixel-buffer comparisons and paired direct-geometry controls.
- Confirm local fragment behavior and explicit external-resource rejection/fallback boundaries against SVG 2 paint and Use semantics.
- Run focused Go tests, the full suite, vet, and independent renderer comparisons when a local Go/runtime environment is available.
- Until those gates run, label the work **Implemented — unverified**; do not publish a global SVG percentage.

Status: **Planned**. Start with a minimal marker → use → referenced path fixture for both contextual channels, then expand to paint-server and nested-instance matrices.


- L87 implementation follow-up: added `marker_context_nested_use_render_test.go` for both `context-fill` and `context-stroke` through a marker → nested `use` → referenced path chain. Added paired Pattern-backed host paint cases for both channels. Status: **Regression-authored — unverified**; Go execution and independent renderer comparison remain pending.
- Next within L87: add gradient-backed context paint, repeated sibling instance isolation, and cyclic/depth-limit cases; then verify external/relative IRI fallback boundaries. Do not infer that all SVG2 context-paint or external resource semantics are complete from these fixtures.


- L87 implementation: `engine.go` now establishes a fresh contextual-paint frame when rendering each local `use` instance, using that `use` element's computed fill/stroke values and paint-server references. Nested `use` elements therefore establish their own context from their computed paints. This follows SVG 2's context-element rule for instantiated subtrees.
- Added direct-use regressions for `context-fill` and nested-use `context-stroke`, alongside the marker → nested-use solid and Pattern paint cases.
- Status: **Implemented — unverified**. No local Go test, vet, race, or independent-renderer run is available in this session. Remaining: Gradient-backed context paints, repeated sibling instance isolation, cyclic/depth-limit behavior, and external/relative IRI fallback matrix.


- L87 conformance caveat: the current implementation carries contextual paint colors and server references through use instances, but `svgStyle` does not yet retain the context element's geometry bounding box and coordinate transform. SVG 2 requires paint-server coordinate space and bounding-box behavior to come from the context element. The present Pattern fixtures use uniform user-space tiles and do **not** prove objectBoundingBox or transformed Gradient/Pattern continuity. This is a known remaining correctness gap, not accepted coverage.


- L87 regression follow-up (2026-12-15): added `TestUseContextPaintIsIsolatedAcrossSiblingInstances` to verify that two sibling `use` instances referencing the same geometry retain independent computed context-fill values (red versus blue). Status: **Regression-authored — unverified**; no Go test execution is claimed. This checks per-instance value isolation only and does not resolve the documented context paint server coordinate-space/bounding-box limitation. Next: Gradient-backed fixtures and explicit propagation of context-element geometry bounds/transforms for objectBoundingBox and transformed userSpaceOnUse paint servers; keep L87 open.


- L87 regression follow-up (2026-12-15): added Gradient-backed `context-fill` and `context-stroke` rendering fixtures for `use` instances using a horizontal `userSpaceOnUse` linear Gradient, with left/right pixel samples checking the paint server is preserved. Status: **Regression-authored — unverified**. These tests do not prove objectBoundingBox or arbitrary transformed-instance coordinate semantics. Next: add objectBoundingBox Gradient cases with distinct context/host bounds and implement context-element geometry/transform propagation; no test execution or independent renderer comparison is claimed.


- L87 regression follow-up (2026-12-15): added `TestUseContextFillObjectBoundingBoxGradientUsesWholeInstanceBounds`, using two separated child rectangles inside one referenced group to distinguish the complete `use` instance bounding box from per-child objectBoundingBox sampling. Status: **Regression-authored — unverified**. Next implementation requirement: carry the context element's full geometry bounds and CTM with context paint references, while retaining each painted child's own bounds for its ordinary paint. Re-run focused context paint and Gradient/Pattern suites before acceptance.

- L87 implementation follow-up (2026-12-15): initial context-paint geometry-frame propagation has been added in `engine.go` and `paint.go`. A `use` instance now supplies its complete referenced geometry bounds and composed root transform to descendant context-fill/context-stroke paint-server sampling; ordinary descendant geometry coverage retains its own bounds. Status: **Implementation-authored — unverified**. Next validate the new objectBoundingBox regression and existing context-paint tests, then expand nested use, transformed roots, context-stroke, and Pattern cases. Do not mark L87 complete before execution and independent semantic review.

- L87 nested-use update (2026-12-15): added a nested-use context-fill regression and preserved the originating paint frame when the nested use's computed fill/stroke is itself context-derived. This prevents blindly rebasing an inherited context paint server to a new nested instance frame. Status remains unverified pending execution and additional nested-inheritance/Pattern coverage.

- L87 follow-up: added a discriminating nested inherited-context Gradient regression. It distinguishes preservation of the outer instance frame from incorrectly rebasing the paint to the nested use geometry. Test remains unexecuted/unverified; Pattern and userSpaceOnUse semantics remain open.

- L87 Pattern follow-up: added an objectBoundingBox Pattern-backed `context-fill` regression with separated shapes and partial tile content to expose incorrect per-child bounds. Test is unexecuted/unverified; userSpaceOnUse CTM semantics and context-stroke Pattern cases remain open.

- L87 context-stroke Pattern regression added for objectBoundingBox tile/content units. SVG 2 requires context paint server coordinate space and bbox to come from the context element; audit the `<use>` CTM separately from referenced-root transforms. Test remains unexecuted/unverified; `userSpaceOnUse` semantics remain open.

- L87: split contextual paint frames for `<use>`: objectBoundingBox retains the referenced instance geometry frame; userSpaceOnUse uses the `<use>` context CTM. Added translated-root gradient regression; authored but not executed. Pattern/userSpace and nested context propagation still require coverage and independent verification.

- L87 follow-up: corrected context-stroke transform propagation after review; added translated-root userSpaceOnUse regressions for context-stroke Gradient and context-fill Pattern. Tests are authored, not executed; Pattern phase and nested inheritance require independent renderer comparison.


- L122 (2026-12-15): added a discriminating `context-stroke` + `userSpaceOnUse` Pattern regression. The referenced root is translated independently of the `<use>` context; the sampled pixel distinguishes the expected Pattern phase from accidental rebasing through the referenced-root transform. Status: **Regression-authored — unverified**; focused/full Go execution and independent renderer comparison remain pending.
- L88 planned: complete the `<use>` shadow-tree context-paint matrix across fill/stroke, Gradient/Pattern, objectBoundingBox/userSpaceOnUse; then validate nested-use inheritance, non-commuting transforms, unresolved local paint-server fallback, and no-context behavior. Keep L87 open until the acceptance evidence is recorded.

- L123 (2026-12-15): added nested-use recursive context-stroke inheritance regression. It checks that an intermediate `stroke=context-stroke` resolves to the outer use's paint for multiple descendant elements. Status: **Regression-authored — unverified**; focused/full execution and independent renderer comparison pending.

- L124 (2026-12-15): added nested-use recursive context-fill inheritance regression, complementing L123's context-stroke case. Status: **Regression-authored — unverified**; focused/full execution and independent renderer comparison pending.

- L125 (2026-12-15): added nested context-fill userSpaceOnUse Gradient and Pattern coordinate regressions, checking that nested-use forwarding preserves the outer context frame. Status: **Regression-authored — unverified**.

- L126 (2026-12-15): added nested context-stroke userSpaceOnUse Gradient and Pattern coordinate regressions, complementing L125's context-fill cases. Status: **Regression-authored — unverified**.

- L127 (2026-12-15): added nested objectBoundingBox Pattern regressions for context-fill and context-stroke, checking shared outer-instance bounds through intermediate `<use>` forwarding. Status: **Regression-authored — unverified**.

- L128 (2026-12-15): added nested objectBoundingBox Gradient regressions for context-fill and context-stroke, checking that paint forwarded through an intermediate `<use>` retains the outer instance frame. Status: **Regression-authored — unverified**.

- L129 (2026-12-15): added context-fill/context-stroke Gradient regressions combining outer `<use>` x/y placement and scaling across nested use forwarding. Status: **Regression-authored — unverified**.

- L130 (2026-12-15): added sibling `<use>` isolation regressions for context-fill and context-stroke, ensuring different sibling instance paints do not leak through nested use forwarding. Status: **Regression-authored — unverified**.

- L131 (2026-12-15): added a no-context-element regression for context-fill and context-stroke, asserting that neither paints when no context element is available. Status: **Regression-authored — unverified**.


### SVG protocol coverage — next focused slice L144 (2026-12-15)

The next planned slice audits href-derived Pattern coordinate frames when the paint is handed from a marker host into marker content. The normative scope and acceptance gates are recorded in docs/SVG_CONFORMANCE_PLAN.md and docs/SVG_PROTOCOL_COVERAGE.md. Cover context-fill/context-stroke, Pattern transform override, both Pattern tile-unit modes, non-degenerate host bounds, and sibling marker instance isolation. Status: **Planned**; implementation, Go execution, and independent renderer comparison are not yet claimed. Continue directly on main and keep GitHub Actions runner-allocation failures non-blocking as requested.


### SVG protocol coverage — L144 implementation progress (2026-12-15)

Added `pattern_marker_context_transform_render_test.go`. The two tests compare complete RGBA pixel buffers for href-derived versus equivalent explicit Pattern definitions when the derived Pattern overrides patternTransform; one exercises marker context-fill and the other context-stroke. This currently covers only userSpaceOnUse transform inheritance. objectBoundingBox context frames, multiple host-instance bounds, Go execution, vet, and independent renderer comparison remain outstanding. Status: **Regression-authored — unverified**; L144 remains OPEN.


L144 follow-up (2026-12-15): added href-derived objectBoundingBox Pattern comparisons for marker context-fill and context-stroke, and changed the shared fixture host to a non-degenerate closed rectangle so object-bounding-box evaluation has a real geometry extent. Multiple distinct host instances, Go execution/vet, and independent renderer comparison remain outstanding; L144 stays OPEN.


L144 multi-instance follow-up (2026-12-15): added paired context-fill/context-stroke tests with two differently sized host rectangles sharing one href-derived objectBoundingBox Pattern. Complete output buffers are compared with the explicit-definition equivalent. These are equivalence regressions, not independent normative pixel oracles; add direct expected-pixel assertions and perform Go/renderer validation before closing L144.


L144 pixel-oracle hardening (2026-12-15): multi-host objectBoundingBox tests now assert the expected opaque Pattern color exists in both derived and explicit outputs before comparing full pixel buffers. This guards against vacuous all-transparent equality. It does not yet prove exact per-instance tile placement; focused Go execution and independent renderer comparison remain outstanding.


L144 next increment (2026-12-15): multi-host objectBoundingBox marker Pattern regressions now combine href inheritance with a base `patternTransform` and a derived transform override for both context-fill and context-stroke. Direct color-presence assertions and full pixel-buffer equivalence are retained. Still required: exact pixel-coordinate oracle, Go test/vet execution, and independent renderer comparison.


L144 follow-up: cover explicit `patternTransform="none"` reset of a non-identity inherited base transform for both Marker context-fill and context-stroke across multiple objectBoundingBox hosts. This complements the existing derived non-identity override case. Keep the stage open pending executable test results, per-host pixel coordinates, and independent renderer comparison.


L144 next validation increment: assert that a derived non-identity transform override and a derived `none` reset each change rendered pixels relative to the inherited base transform, for both marker context-fill and context-stroke. This adds negative controls against silently ignored overrides. Continue with per-instance spatial pixel checks and reference-renderer comparison; tests remain unverified.


L144 next increment (2026-12-15): added userSpaceOnUse href-derived Pattern coverage for both marker context-fill and context-stroke with two distinct host bounds under a transformed ancestor group, non-zero Pattern origin, non-square tile, and derived patternTransform override. Continue toward direct spatial assertions, transform-order controls, Go execution/vet, and named reference-renderer comparison. Keep L144 OPEN.


L144 next increment: verify that href-derived userSpaceOnUse Pattern transform overrides remain observable after a non-identity host CTM, independently for context-fill and context-stroke. The negative controls compare override output with the inherited base transform. Continue with a coordinate-specific oracle and transform-order comparison against a named renderer; keep L144 OPEN until executed and independently validated.


L144 next increment: cover both mixed Pattern coordinate modes in transformed multi-host Marker context paint. New paired tests exercise userSpaceOnUse tile placement with objectBoundingBox content coordinates, and objectBoundingBox tile placement with userSpaceOnUse content coordinates, for both context-fill and context-stroke. Keep the workstream open pending exact spatial assertions, matrix-order oracle, actual Go test/vet runs, and reference-renderer comparison.


Next L144 increment completed: added observable transform-override controls in both mixed coordinate-unit modes and both Marker context paint channels; added forward/reversed host-order pixel comparisons for context-fill and context-stroke. Next work should replace equivalence-only checks with per-host pixel-region expectations and a non-commuting transform-order oracle. Keep L144 open until tests execute and a reference renderer agrees.

### L144 next execution plan — normative spatial oracle and transform order (2026-12-15)

The current L144 matrix has mixed-unit coverage, href-derived transform override/reset controls, and host declaration-order checks. Those checks are useful regression guards but remain equivalence-based; they do not prove that either host receives the correct absolute Pattern phase. Keep L144 **OPEN**.

Next implementation slice:

1. Replace the single global “color exists” guard with per-host marker-region assertions. For each host, assert at least one expected painted sample and at least one expected transparent sample in the marker-only region; also assert the same samples against a nearby tile-gap/control coordinate. Keep host rectangles spatially disjoint and test both declaration orders.
2. Add a non-commuting transform oracle. Use a non-uniform scale plus translation (and, separately, a shear or rotation) so reversing multiplication order changes the expected sample coordinates. A pair of translations is not a sufficient order test.
3. Derive expected sample coordinates from the context element, not the marker child: for objectBoundingBox, use the context element's tight geometric bounds to construct B = translate(minX,minY) × scale(width,height); for userSpaceOnUse, use the context element's user coordinate system. Apply the SVG 2 rule that patternTransform is post-multiplied to the implicit unit-to-user transform. Keep tile placement and content-coordinate transforms distinct in mixed-unit cases.
4. Cover both context-fill and context-stroke and all four patternUnits/patternContentUnits combinations. Retain href-derived versus explicit-equivalent comparisons as secondary checks, not as the oracle.
5. Record the exact SVG 2 clause, test fixture coordinates, expected RGBA samples, renderer name/version, and actual local command results before changing L144 to accepted.

No implementation or runtime pass is implied by this plan update. Continue on main; do not wait for GitHub Actions runner allocation, and do not weaken the workflow.
L144 implementation increment (2026-12-15): added an absolute objectBoundingBox Pattern transform-order fixture using non-uniform scale plus translation in both non-commuting list orders. The fixture checks the expected painted and transparent x-coordinates for each order, rather than only comparing equivalent outputs. It is a paint-server transform regression oracle; it does not yet close the separate per-host Marker context-paint coordinate gap. Test execution remains pending.

### L144 implementation increment — Marker context paint transform-list order (2026-12-15)

Added `pattern_marker_context_transform_order_render_test.go` with non-commuting Pattern transform-list cases (`translate(1 0) scale(2 1)` versus `scale(2 1) translate(1 0)`) for both Marker `context-fill` and `context-stroke`. The fixtures retain the transformed multi-host context and assert both visible paint and differing output between transform orders.

This improves transform-order observability but does not establish the normative absolute tile phase at each marker instance. L144 remains OPEN. Next: add marker-only per-host painted/transparent sample coordinates and tile-gap controls across all four `patternUnits`/`patternContentUnits` combinations; then execute focused/full Go tests and vet and compare with a named independent renderer. Status: **Regression-authored — unverified**.


L144 transform-order extension (2026-12-15): added skewX-plus-translation non-commuting transform-order regressions for both Marker context-fill and context-stroke, alongside the existing non-uniform scale/translation cases. These prove order sensitivity only, not normative per-host tile phase. Next: implement marker-only coordinate samples and tile-gap controls across all four tile/content unit combinations; then run focused/full Go tests, vet, and compare against a named independent renderer. Keep L144 OPEN; status Regression-authored — unverified.


L144 tile-boundary increment (2026-12-15): added negative fractional Pattern-origin phase checks and right-viewport partial-tile clipping checks in `pattern_test.go`, with explicit painted and transparent sample coordinates. Next extend to transformed viewport clipping and fractional tile dimensions, then run focused Go tests/vet and compare with a named independent renderer. This is test coverage only; no runtime pass is claimed. Keep L144 OPEN.


L144 fractional tile-period increment (2026-12-15): added explicit pixel-center samples for a 2.5-unit Pattern period to detect per-tile integer rounding drift; edge pixels are excluded to keep antialiasing separate from phase assertions. Next: transformed fractional periods and rotated/scaled viewport clipping, then focused Go tests/vet and independent renderer comparison. No passing test status is claimed; L144 remains OPEN.


L144 fractional tile-period regression (2026-12-15): added a non-integer 2.5-unit userSpaceOnUse tile period with explicit interior painted/gap samples to detect accumulated integer-rounding drift. Edge samples are intentionally excluded. Next: cover fractional periods under patternTransform and transformed clipping, then execute focused/full Go tests and compare with an independent SVG renderer. No test pass is claimed; L144 remains OPEN.


L144 transformed fractional-period increment (2026-12-15): added a scale(2 1) Pattern transform regression over a fractional 2.5-unit source period, with absolute painted/gap samples across multiple repeats. Next: rotation/shear clipping and per-host Marker absolute coordinates, followed by focused/full Go tests, vet, and named independent-renderer comparison. No runtime pass claimed; L144 remains OPEN.


L144 rotated Pattern lattice increment (2026-12-15): added a quarter-turn `patternTransform` fixture with absolute painted-band and transparent-gap samples over an 8×8 viewport, including tiles intersecting the viewport from outside its left edge. Next: verify arbitrary-angle and fractional-period clipping, then establish Marker per-instance absolute coordinates across all four unit combinations; execute focused/full Go tests, vet, and independent renderer comparison. No runtime pass claimed; L144 remains OPEN.


L144 shear Pattern lattice increment (2026-12-15): added a skewX(45) userSpaceOnUse fixture with row-varying painted/gap coordinates over multiple tile rows. It targets the transformed repeat lattice, not only transformed child geometry. Next: combine shear/rotation with fractional periods and clipping, then finish per-host Marker absolute coordinate assertions across all four unit combinations; run focused/full Go tests, vet, and independent renderer comparison. No test pass claimed; L144 remains OPEN.


L144 fractional-period shear increment (2026-12-15): added a skewX(45) Pattern regression combining a 2.5-unit tile period with a 1.5-unit painted span and row-based absolute pixel samples. This extends shear coverage beyond integral periods. Next: cover combined rotation/shear and viewport clipping, then complete Marker per-host absolute coordinate oracles across all four Pattern unit combinations. Focused/full Go tests, vet, and named independent renderer comparison remain outstanding; no pass claimed.


L144 marker-instance validation increment (2026-12-15): added region-scoped pixel assertions for both host marker instances, separately covering context-fill and context-stroke with objectBoundingBox Pattern paint. This strengthens multi-host coverage beyond global color presence. Remaining: exact expected painted and transparent tile-gap coordinates per marker, all four pattern unit combinations, focused/full Go tests, vet, and named independent renderer comparison. No runtime pass claimed.


L144 validation increment (2026-12-15): added transparent exterior control samples for each of the two marker instances, for both context-fill and context-stroke objectBoundingBox Pattern cases. This guards against paint leaking beyond host/marker geometry; it does not yet prove the internal repeated-tile gap phase. Next: derive and assert exact per-instance painted and transparent samples, then cover the remaining coordinate-unit combinations and run Go tests/vet plus an independent renderer.


### SVG protocol coverage — L144 next increment: absolute marker tile phase matrix (2026-12-15)

The latest L144 regressions now include two-host marker-region paint and transparent-exterior controls for both `context-fill` and `context-stroke`, plus non-commuting Pattern transform-order checks. They still do not prove the absolute repeated-tile phase inside each marker. Keep L144 **OPEN**.

Normative basis: SVG 2 Painting, §13.2 “Specifying paint” (context paint layers use the context element's coordinate space and bounding box) and §13.7 “Markers” (marker-local coordinate system and viewport clipping): https://www.w3.org/TR/SVG2/painting.html

Next implementation/test slice:

1. Replace the full-tile red objectBoundingBox fixture with a deliberately partial tile (painted band plus transparent gap). For each of two spatially disjoint marker hosts, assert one absolute painted sample, one absolute tile-gap sample, and one exterior/viewport-clipping control.
2. Derive expected coordinates independently for the host's geometric bounds and CTM. Do not derive the oracle from the marker child geometry or from equality with an equivalent SVG.
3. Complete the four `patternUnits` × `patternContentUnits` combinations for both context channels: objectBoundingBox/objectBoundingBox, userSpaceOnUse/userSpaceOnUse, and both mixed directions. Include href-derived transform override and explicit `none` reset where applicable.
4. Add at least one nested non-commuting host transform (non-uniform scale plus translation or shear) and reverse host declaration order to detect accidental shared-state/cache contamination.
5. Keep test status **Regression-authored — unverified** until focused tests, `go test ./...`, `go vet ./...`, and a named independent renderer comparison have actually run. Do not infer a global SVG conformance percentage from this work.

No production behavior is declared accepted by this plan entry. Continue directly on `main`; leave the GitHub Actions runner-allocation issue waived without modifying the workflow.


- L144 implementation increment (2026-12-15): added `pattern_marker_context_tile_phase_render_test.go`. The new paired context-fill/context-stroke regressions use an objectBoundingBox Pattern with a deliberately partial painted band and assert absolute per-host marker pixels in both the painted band and the following transparent tile gap. The context-stroke fixture narrows the source stroke so the sampled pixels isolate marker paint. Status: **Regression-authored — unverified**; expected coordinates have been derived from the fixture's host bounds and marker placement but still require focused Go execution and independent renderer confirmation. Next: validate these coordinates, then extend equivalent absolute band/gap oracles to userSpaceOnUse and both mixed coordinate modes, including transformed hosts and clipping.


L144 follow-up (2026-12-15): reviewed the initial tile-phase fixture and widened the marker's context-stroke geometry so the absolute samples lie inside painted stroke geometry rather than the interior of a thin triangular outline. Added userSpaceOnUse/userSpaceOnUse absolute per-host band/gap samples for both context-fill and context-stroke using a 2-unit tile period and 1-unit painted band. These are source-level regressions only; focused execution, full Go tests, vet, and independent renderer comparison remain pending. L144 remains OPEN. Next: add absolute pixel oracles for both mixed patternUnits/patternContentUnits directions, then transformed-host and viewport-clipping cases.


L144 mixed-unit implementation increment (2026-12-15): added marker context-paint regressions for both mixed Pattern coordinate combinations: objectBoundingBox tile with userSpaceOnUse content, and userSpaceOnUse tile with objectBoundingBox content. Each combination is exercised through context-fill and context-stroke on two spatially separated Marker instances; assertions require both visible red Pattern paint and transparent tile gaps within each marker region. These are region-level presence/gap checks, not yet normative absolute tile-phase oracles. Focused/full Go execution, vet, and independent renderer comparison remain pending. L144 stays OPEN. Next: derive absolute mixed-unit sample coordinates, then add transformed hosts and clipping controls.


L144 host-order isolation increment (2026-12-15): added a raster-equivalence regression that reverses two spatially disjoint marker-host paths while preserving their geometry and paint. The matrix covers all four patternUnits/patternContentUnits combinations and both context-fill and context-stroke (8 subtests). This detects order-dependent contextual Pattern/cache contamination but is not a substitute for absolute mixed-unit tile-phase probes. Regression-authored — unverified; focused Go tests, full suite, vet, and independent renderer checks remain pending. Next: add transformed-host absolute band/gap/clipped-exterior samples, then derive exact mixed-unit phase coordinates.


L144 marker viewport clipping increment (2026-12-15): added `pattern_marker_context_viewport_clip_render_test.go`. The fixture paints an oversized Marker child through the host Pattern paint server, clipped by a Marker viewBox. Separate context-fill and context-stroke cases compare default overflow with explicit `overflow="hidden"`, require red Pattern pixels inside the viewport, and sample exterior controls for leakage. This is regression-authored — unverified; verify renderer semantics for marker overflow and execute focused tests before treating the boundary samples as stable. Next: exercise overflow visible behavior where supported, then combine Pattern tile gaps with rotated/non-uniformly transformed hosts and exact mixed-unit phase probes.


L144 overflow-mode follow-up (2026-12-15): refined Marker viewBox clipping samples so all positive probes are strictly inside the viewport and exterior controls are outside its bounds. Added paired context-fill/context-stroke `overflow="visible"` cases: the same oversized Marker child must remain clipped under hidden overflow and paint the expected Pattern band outside the viewBox when overflow is visible. These are authored source regressions only; verify the exact renderer behavior and sample phase with focused execution before acceptance. L144 remains OPEN. Next: combine marker viewport clipping with partial Pattern tile gaps and transformed hosts, then derive absolute mixed-unit phase probes.


L144 transformed-host overflow increment (2026-12-15): added rotated, non-uniformly scaled and translated host fixtures for both context-fill and context-stroke Pattern paints. Each compares default Marker overflow with explicit hidden, then requires visible overflow to produce a different raster. Also corrected the context-stroke clipping test to sample strictly inside the Marker viewBox and use only exterior pixels as leakage controls. The implementation currently composites the full marker layer for `overflow="visible"` and applies the nested viewport clip otherwise; tests remain authored — unverified until Go execution. Next: combine transformed hosts with partial Pattern tile-gap absolute samples and mixed-unit coordinate modes.


L144 Pattern-gap/Marker-viewport interaction (2026-12-15): added context-fill and context-stroke regressions that scan only pixels strictly inside the Marker viewBox and require both opaque Pattern-band pixels and transparent tile-gap pixels to survive Marker viewport clipping. This guards against implementations that clip the Pattern layer correctly but accidentally fill or discard its repeated transparent gaps. Source-only until focused Go tests run; L144 remains OPEN. Next: add transformed-host absolute phase/gap oracles and mixed-unit phase probes.


L144 viewport sample-coordinate audit (2026-12-15): source review of `nestedSVGViewportMatrix` and Marker placement established that the marker viewport is translated to the host endpoint (3,3), spanning user-space [3,7) × [3,7) in the untransformed fixture. Corrected all interior band/gap scans to pixel rows 3–6 and moved exterior alpha controls to rows 2 and 7. Earlier rows 1–4 included pixels outside the viewport and could falsely satisfy the tile-gap assertion; this is now corrected. The test suite remains unexecuted, so color phase and raster behavior are still unverified.


### L144 implementation increment — transformed Marker host isolation (2026-12-15)

Added `pattern_marker_context_transformed_host_render_test.go`. The new render matrix applies a non-uniform affine host transform (translation plus x-scale) to two spatially disjoint Marker hosts and covers all four `patternUnits` × `patternContentUnits` combinations through both `context-fill` and `context-stroke`. For each case it reverses host declaration order, compares the complete raster, and checks each transformed Marker viewport independently for both Pattern paint and transparent tile gaps.

This closes a transformed-host isolation regression slice, but the region scans are not yet an independent absolute tile-phase oracle. L144 remains OPEN. Next: derive per-host absolute painted/gap coordinates for both mixed-unit modes under non-commuting host transforms, include viewport-edge controls, then execute focused Go tests, `go test ./...`, `go vet ./...`, and compare with a named independent SVG renderer. Status: **Regression-authored — unverified**; no test pass or global SVG conformance percentage is claimed.


### L144 implementation increment — absolute affine Pattern phase oracle (2026-12-15)

Added `pattern_marker_context_absolute_phase_test.go` with direct sampling oracles for `userSpaceOnUse` and `objectBoundingBox` Pattern coordinate modes. Each fixture uses a four-pixel tile with a precisely split opaque-red band and transparent gap, then samples known points after composing a rotated/sheared, non-uniform host transform with a non-commuting Pattern transform. The object-bounding-box case additionally maps through a non-origin target bbox. Expected samples are derived by applying the same documented coordinate composition to the test point, so a one-pixel/tile-phase shift is detected instead of merely requiring both colors somewhere in a region.

This is a low-level absolute phase oracle for the Pattern sampler; it does not yet prove end-to-end Marker context paint wiring. L144 remains OPEN. Next: embed equivalent exact band/gap samples in rendered Marker fixtures for both context channels and all mixed-unit combinations, including clipping-edge controls. Then execute focused Go tests, full suite, vet, and an independent SVG renderer comparison. Status: **Regression-authored — unverified**.


### L144 implementation increment — transformed negative fractional Pattern periodicity (2026-12-15)

Added `pattern_marker_context_transformed_negative_phase_render_test.go`. It renders Marker context-fill and context-stroke using a `userSpaceOnUse` Pattern with negative fractional x/y origins and fractional tile dimensions, under a composed translate + rotate + skew + non-uniform scale host transform. For each channel, origins `-1.8` and `0.7` differ by exactly one 2.5-unit tile period and must produce byte-identical output; the fixture also rejects an all-transparent result. This extends the existing negative-periodicity regression from untransformed hosts to composed affine hosts.

L144 remains OPEN: equivalent-period equality does not independently establish the absolute phase, and mixed-unit transformed Marker fixtures still need exact band/gap probes. Focused Go tests, full suite, vet, race checks, and independent renderer comparisons remain pending. Status: **Regression-authored — unverified**.


### L144 implementation increment — transformed mixed-unit Marker Pattern periodicity (2026-12-15)

Added `pattern_marker_context_transformed_mixed_unit_phase_render_test.go`. The end-to-end render matrix covers both mixed coordinate combinations (`objectBoundingBox` tile with `userSpaceOnUse` content, and the inverse), both `context-fill` and `context-stroke`, and a composed translate/rotate/skew/non-uniform-scale host transform. Each case compares complete rasters for Pattern origins separated by exactly one tile period (−0.3 versus 0.2 for the 0.5 object-bbox tile; −1 versus 1 for the 2-unit user-space tile), and verifies the output contains both visible red Pattern paint and transparent pixels.

This adds transformed mixed-unit periodicity and non-empty paint checks, but is not yet a fully independent absolute pixel-coordinate phase oracle: the current paint/gap check scans the full raster, and transparency may include pixels outside the Marker. L144 remains OPEN. Next: derive per-host transformed viewport bounds and assert exact red-band/gap sample coordinates, then run focused tests, full suite, vet, and independent renderer comparison. Status: **Regression-authored — unverified**.


### L144 implementation increment — transformed Marker context paint through mixed-unit Pattern href chains (2026-12-15)

Added `pattern_marker_context_transformed_href_mixed_units_render_test.go`. For both mixed coordinate combinations and both Marker context-paint channels, it compares complete render buffers when the host references the base Pattern directly versus an attribute-free two-level href chain. The Pattern includes a negative fractional origin and is rendered through a composed translate/rotate/skew/non-uniform-scale host transform. This checks that inherited Pattern coordinate/content attributes and child content remain equivalent through the end-to-end Marker context-paint path.

This is an inheritance-equivalence regression, not an independent absolute phase oracle. Exact per-host transformed band/gap samples, clipping-edge controls, focused/full Go execution, vet, race checks, and independent renderer comparison remain pending. L144 remains OPEN. Status: **Regression-authored — unverified**.


### L144 implementation increment — nearest Pattern transform inheritance in transformed Marker context paint (2026-12-15)

Extended `pattern_marker_context_transformed_href_mixed_units_render_test.go` with a second render matrix for nearest-definition `patternTransform` selection. The base Pattern declares `translate(1 0)`; its middle href-derived definition overrides this with `translate(2 0)`; the leaf inherits the middle value. For both mixed coordinate modes and both Marker context-paint channels, the complete raster is compared against a direct Pattern fixture using the effective middle transform.

This specifically tests that `patternTransform` inheritance/override resolution remains correct through the transformed Marker context-paint path. It is still an equivalence oracle rather than an absolute per-host phase oracle. Exact mixed-unit band/gap samples and viewport clipping-edge controls remain next; all Go execution, vet, race, and independent-renderer gates remain pending. L144 remains OPEN. Status: **Regression-authored — unverified**.


### L144 implementation increment — leaf-level Pattern transform override in transformed Marker context paint (2026-12-15)

Extended `pattern_marker_context_transformed_href_mixed_units_render_test.go` to cover the third level of nearest-definition precedence. The base declares `translate(1 0)`, the middle node overrides it with `translate(2 0)`, and the leaf overrides both with `translate(3 0)`. For each mixed coordinate mode and each Marker context-paint channel, the complete transformed render is compared with a direct Pattern using the leaf's effective transform.

Together with the previous middle-level override case, this exercises both intermediate and leaf override precedence through Marker context paint. It remains a render-equivalence regression, not an absolute phase oracle. Exact per-host mixed-unit sample coordinates, viewport clipping-edge controls, and runtime/reference-renderer verification remain pending. L144 remains OPEN. Status: **Regression-authored — unverified**.


### L144 implementation increment — transformed mixed-unit href Pattern Marker viewport overflow (2026-12-15)

Added `TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow` to `pattern_marker_context_viewport_clip_render_test.go`. The matrix combines both mixed Pattern coordinate modes, both Marker context-paint channels, an attribute-free href-derived Pattern, and a host transform containing translation, rotation, skew, and non-uniform scale. For each case, the full raster under default Marker overflow must equal explicit `overflow="hidden"`, while `overflow="visible"` must produce a different raster.

This adds a combined regression for href-resolved mixed-unit Pattern paint under transformed Marker viewport clipping. The visible-vs-hidden difference is a whole-raster control, not yet a coordinate-specific exterior edge oracle. Exact per-host absolute phase samples, focused/full Go execution, vet, race, and independent-renderer comparison remain pending. L144 remains OPEN. Status: **Regression-authored — unverified**.


### L144 implementation increment — Pattern transform href precedence under transformed Marker clipping (2026-12-15)

Added `TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow` to `pattern_marker_context_viewport_clip_render_test.go`. The test combines both mixed Pattern coordinate modes, `context-fill` and `context-stroke`, a three-level href chain with `patternTransform` values at base/middle/leaf, and a transformed Marker host with an oversized child. It compares the direct effective leaf transform with the inherited chain under `overflow="hidden"`, checks default overflow against hidden, and requires visible overflow to change the raster.

This closes a useful integration gap between transform inheritance and viewport overflow behavior, but still does not provide absolute per-host phase samples or exact exterior-edge pixel coordinates. Focused/full Go tests, vet, race, and independent renderer comparison remain pending. L144 remains OPEN. Status: **Regression-authored — unverified**.


### L144 implementation increment — axis-aligned transformed Marker exterior-strip oracle (2026-12-15)

Added `TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips` in `pattern_marker_context_viewport_clip_render_test.go`. The fixture uses a non-uniform x-scale while keeping the Marker viewport axis-aligned in device space. Its expected viewport is `[10,18) × [5,9)`; the oversized child extends into the known exterior strip `x=[8,10)`. Both mixed Pattern coordinate modes and both context-paint channels are covered through a two-level href chain.

The test checks every pixel in that exterior strip for zero alpha under `overflow="hidden"`, requires visible paint in the same strip under `overflow="visible"`, and requires opaque red Pattern paint inside the clipped viewport. This is a coordinate-specific clipping oracle, but it does not yet sample an exact alternating absolute tile band/gap phase at each host. The Go test remains unexecuted; vet, race, and independent-renderer comparison are pending. L144 remains OPEN. Status: **Regression-authored — unverified**.


### L144 implementation increment — independent clipping strips for two transformed Marker hosts (2026-12-15)

Added `pattern_marker_context_two_host_clip_render_test.go`. The regression places two disjoint Marker hosts at distinct device-space locations under the same non-uniform scale and href-derived mixed-unit Pattern. It covers both mixed `patternUnits`/`patternContentUnits` directions and both `context-fill` and `context-stroke`. For each host independently, it requires opaque Pattern paint inside that Marker viewport, zero alpha throughout its known exterior strip with hidden overflow, and visible paint in that same strip with `overflow="visible"`.

This guards against one Marker instance satisfying another instance's clipping assertion or contextual paint state leaking across hosts. It remains a clipping/isolation oracle, not the outstanding absolute alternating Pattern tile-phase oracle. Focused/full Go tests, vet, and independent renderer comparison have not been run; L144 remains OPEN. Status: **Regression-authored — unverified**.


### L144 implementation increment — absolute mixed-unit Pattern phase per transformed Marker host (2026-12-15)

Added `pattern_marker_context_mixed_unit_absolute_phase_test.go`. The direct `sampleWithBounds` oracle now covers both mixed tile/content coordinate directions. For each mode it samples a deliberately split four-pixel tile at one exact painted-band coordinate and one exact transparent-gap coordinate, independently for two host bounding boxes under distinct affine transforms. The expected sample positions are mapped through each host CTM, the appropriate object-bounding-box tile mapping (when selected), and a non-commuting Pattern transform.

The test explicitly isolates the tile-placement/sampling stage: `patternContentUnits` is recorded in the matrix, but the prebuilt tile means this does not yet validate the content raster transform. End-to-end Marker rendering must still connect the same absolute phase oracle to actual context-fill/context-stroke output. Focused/full Go tests, vet, and independent renderer comparison remain pending. L144 remains OPEN. Status: **Regression-authored — unverified**.

Next: add end-to-end rendered Marker absolute band/gap samples for both context channels and both mixed modes, deriving each host's object bounds independently; then validate clipping controls and run the focused suite.


### feBlend no-composite unequal-alpha color-space coverage (2026-12-16)

- Added `filter_blend_no_composite_unequal_alpha_colorspace_test.go` on `main`.
- Covers multiply mixing with unequal source/backdrop alpha in both `sRGB` and `linearRGB`.
- Checks source-only, overlap, and backdrop-only samples; verifies no-composite output alpha follows the source, backdrop-only pixels remain absent, premultiplied channel bounds hold for ordinary inputs, and the two color spaces produce distinct overlap colors.
- Status: regression-authored — unverified. Local Go tests and independent renderer comparison remain outstanding. This does not complete feBlend acceptance or the broader Filter Effects workstream.
- Next: cover transparent/opaque unequal-alpha boundaries in both color spaces, then run focused and full Go validation plus named browser-renderer comparisons. GitHub Actions runner allocation remains temporarily waived; workflow files remain unchanged.


### feBlend no-composite transparent/opaque boundary follow-up (2026-12-16)

Added `filter_blend_no_composite_transparent_opaque_boundary_test.go`. The render matrix exercises transparent-source/opaque-backdrop and opaque-source/transparent-backdrop cases in both sRGB and linearRGB, with source-only, overlap, and backdrop-only samples. This complements the unequal-alpha fixture but does not complete feBlend acceptance. Status: regression-authored — unverified; focused/full Go tests, vet, and named independent-renderer comparison remain pending.


### L56 — Separable feBlend mode expansion (2026-12-16)

Implemented and wired six additional modes into both regular and `no-composite` feBlend paths: color-dodge, color-burn, hard-light, soft-light, difference, and exclusion. Added formula/endpoint and premultiplied-bound regression tests in `filter_blend_separable_modes_test.go`. Mode validation now recognizes these keywords. Status: committed, but unverified because local Go tests and named independent-renderer comparison have not run. Next: execute focused/full test suites; add SVG integration fixtures for both no-composite and normal compositing in sRGB and linearRGB; then implement the four non-separable modes using W3C ClipColor/SetLum/SetSat helpers.


### L57 — Non-separable feBlend modes (2026-12-16)

Implemented hue, saturation, color, and luminosity with W3C Lum/Sat/ClipColor/SetLum/SetSat helpers. Both standard compositing and no-composite pixel paths are wired, and both primitive-time and execution-time validation recognize all four keywords. Added direct formula vectors, achromatic/boundary checks, pixel-path parity, and SVG acceptance tests. Status: committed, unverified pending Go execution and external-renderer comparisons. Next: exercise all ten blend modes through SVG fixtures in sRGB and linearRGB, expand alpha/bounds matrices, and compare against a standards-based renderer.


### L57 follow-up — Overlay keyword closure

Added the missing standard `overlay` mode using the W3C Hard Light role-reversal formula. Both normal and no-composite execution paths plus validation accept it; formula and SVG acceptance tests were added. All standard feBlend mode keywords are now represented in code. Verification is still pending.


### L58 — feBlend matrix coverage and duplicate-source cleanup (2026-12-16)

Removed the duplicated trailing block from `filter.go` that contained 20 repeated helper declarations and an orphaned parseFilterNumber body. Kept the complete implementation block with all 16 standard blend modes. Added `filter_blend_modes_matrix_test.go` to exercise every mode through standard and no-composite pixel paths, transparent/half-transparent/opaque alpha combinations, and SVG integration in both sRGB and linearRGB. Includes output-alpha and premultiplied-channel invariants. Status: committed; Go formatting, compilation, and tests remain unverified.


### L59 — feBlend numerical semantics follow-up (2026-12-16)

Added direct no-composite mixing-formula assertions for normal and multiply with unequal alpha, disjoint input-bounds checks for both compositing paths, and color-interpolation-filters resolution checks for omitted/initial/auto/sRGB/linearRGB. Default is linearRGB; auto deterministically selects linearRGB. The W3C no-composite definition explicitly separates blend mixing from Source Over alpha compositing. Status: committed; Go formatting, compilation, and tests remain unverified.


### L60 — feComposite operator and coefficient regression matrix (2026-12-16)

Added unequal-alpha Porter–Duff reference factors for over/in/out/atop/xor/lighter, arithmetic component formula and clamp vectors, and SVG-number grammar coverage for k1–k4 coefficient parsing. The implementation already supports all seven Filter Effects Level 1 operators; this increment adds focused regression tests rather than claiming new operator support. Status: committed; execution and independent renderer comparison are pending.


### L61 — feComposite arithmetic color-space integration (2026-12-16)

Added an SVG pixel test distinguishing arithmetic interpolation in sRGB (mid-gray plus black at equal weights, expected about 64) from linearRGB (expected about 92), and verifying that an omitted color-interpolation-filters value uses the linearRGB default. This tests the integration path, not just the low-level arithmetic helper. Status: committed; execution and independent renderer comparison remain pending.


### L62 — filter color-space arithmetic edge preservation (2026-12-16)

Added transfer-function tests for nonzero RGB at zero alpha and for arithmetic `feComposite` RGB values above alpha. The checks cover sRGB/linearRGB conversion in both directions, unchanged alpha, and in-place conversion. This protects filter chains where arithmetic results are not constrained by the premultiplied RGB≤alpha invariant. Status: committed; execution and renderer comparison pending.


### L63 — arithmetic transparent RGB through linearRGB feColorMatrix

Added an SVG named-result chain from zero-alpha arithmetic `feComposite`, through an identity `feColorMatrix` in linearRGB, into a downstream arithmetic composite. The regression checks visible downstream output, retained red contribution, and primitive-region clipping. Status: committed; test execution remains pending.

### L64 — arithmetic Filter Effects named-result color-space chain (2026-12-16)

Added `filter_composite_arithmetic_color_space_matrix_chain_test.go`. The SVG-level matrix sends a transparent-RGB result from `feComposite operator="arithmetic"` through a named-result identity `feColorMatrix` and into a downstream arithmetic composite. It exercises explicit `sRGB`, explicit `linearRGB`, and the omitted `color-interpolation-filters` default; the default raster must match `linearRGB`, both explicit paths must preserve visible red-dominant output, output must remain clipped to the primitive region, and the two color spaces must not collapse to the same raster. This extends L63 from a linearRGB-only preservation case to a cross-color-space integration matrix. Status: regression-authored — unverified; no local Go test, vet, or independent-renderer result is claimed. Next: execute focused and full tests, compare this chain against a named independent renderer, then continue the Filter Effects normative matrix with named-result region propagation and arithmetic inputs that have disjoint bounds.

### L65 — feComposite arithmetic with disjoint named-input bounds (2026-12-16)

Added `filter_composite_arithmetic_disjoint_input_bounds_render_test.go`. Two named `feFlood` results occupy disjoint one-pixel-wide regions at opposite sides of the filter region; `feComposite operator="arithmetic"` combines them with `k2=1` and `k3=1`. The SVG-level pixel oracle requires the source-only region to remain opaque red, the second-input-only region to remain opaque blue, and the intervening region to remain transparent. This targets the zero-valued samples outside each input surface and guards against accidentally extending either named result across the other's bounds. Status: regression-authored — unverified; focused/full Go tests, vet, and independent renderer comparison remain pending. Next: add arithmetic `k4` constant-term coverage across disjoint and partially overlapping bounds, then validate named-result primitive subregion propagation.

### L66 — feComposite arithmetic overlap and k4 primitive-subregion behavior (2026-12-16)

Added `filter_composite_arithmetic_overlap_and_constant_render_test.go`. The first SVG fixture uses partially overlapping named red and blue `feFlood` inputs and checks source-only red, overlap magenta, and second-input-only blue pixels for `k2=1, k3=1`. The second fixture uses disjoint inputs and `k4=0.25`, constraining the arithmetic constant term to an explicit primitive subregion; it expects approximately RGBA(64,64,64,64) throughout that subregion and transparency outside it. These are SVG-level regression oracles, not verified implementation claims. Focused/full Go tests, vet, and independent renderer comparison remain pending. Next: validate named-result primitive subregion propagation and default primitive subregion behavior, then run the focused Filter Effects suite.

### L67 — named-result default primitive subregion propagation (2026-12-16)

Added `filter_named_result_default_primitive_region_render_test.go`. A narrow named `feFlood` result is passed through an `feColorMatrix` with no explicit primitive `x/y/width/height`; the SVG pixel oracle requires the opaque red result to remain confined to the producer's one-pixel-wide subregion and all surrounding pixels to remain transparent. This checks default-region propagation across a named-result boundary rather than only clipping an explicitly bounded primitive. Regression-authored — unverified; focused/full Go tests, vet, and independent renderer comparison remain pending. Next: cover default-region unions for two named inputs, explicit-region override, and empty named-result regions.

### L68 — Filter Primitive input-region union, explicit override, and empty named results (2026-12-16)

Added `filter_primitive_region_union_override_empty_render_test.go` with three SVG-level regressions: a two-named-input arithmetic composite whose default region is the union of disjoint inputs; an explicit full-filter primitive subregion whose `k4` constant is expected across that declared region rather than only the input union; and a zero-width named `feFlood` result consumed by `feColorMatrix`, which must retain an empty default region. These assertions are regression oracles only and remain unexecuted. Next: validate region behavior for `feBlend`/`feMerge`, then execute the focused Filter Effects tests and compare representative fixtures with an independent renderer.

### L69 — feBlend and feMerge named-input subregion unions (2026-12-16)

Added `filter_blend_merge_named_input_region_render_test.go`. The `feBlend` fixture combines disjoint named red and blue `feFlood` results using normal blending; the `feMerge` fixture merges the same disjoint named results through separate `feMergeNode` children. Both assert visible output only in the two input subregions and transparency in the gap. These are SVG regression oracles, not executed test results. Next: cover omitted/default `feMergeNode in`, mixed named/current inputs, then run focused Filter Effects tests and independent renderer comparisons.

### L70 — default CURRENT inputs for feMergeNode and feBlend (2026-12-16)

Added `filter_default_current_input_region_render_test.go`. The first fixture feeds `feMerge` with one explicit named input and one `feMergeNode` without `in`, asserting that the omitted input contributes the immediately preceding blue result's region. The second fixture gives `feBlend` only `in2`, asserting that omitted `in` resolves to the current blue result while the named second input contributes the separated red region. Both use pixel assertions for the two disjoint regions and transparent gap. Regression-authored only; tests have not been executed. Next: cover both blend inputs omitted, multiple omitted merge nodes, then execute focused Filter Effects tests and compare with an independent renderer.

### L71 — repeated default CURRENT filter inputs (2026-12-16)

Added `filter_default_current_input_region_unit_test.go` with direct region-calculation tests for `feBlend` when both `in` and `in2` are omitted, `feMerge` with multiple `feMergeNode` children omitting `in`, and a mixed `feMerge` combining a default CURRENT node with a named distant result. The expected rectangles verify current-region retention and union behavior without conflating subregion calculation with pixel compositing. Tests are authored but not executed. Next: inspect and cover input fallback for unresolved/forward result references and verify primitive-region propagation through additional multi-stage chains; then run focused Filter Effects tests.

### L72 — unresolved named-result input region fallback (2026-12-16)

Fixed a mismatch between filter pixel-input resolution and default primitive-subregion resolution. `lookup()` treats missing and forward result references as the current previous-primitive result, but `filterPrimitiveInputRegion()` previously skipped those references when constructing the input-region union. The region resolver now uses `current` for unresolved names while preserving the distinct behavior of a defined named result whose region is empty. Added `filter_unresolved_named_input_region_test.go` for unresolved primary/secondary `feBlend` inputs, unresolved `feMergeNode` inputs, and the defined-empty-result control case. Tests are authored but not executed. Next: add rendered forward-reference fallback cases and audit other input-resolution paths for the same region/pixel consistency invariant.

### L73 — forward-reference blend region rendering (2026-12-16)

Added `filter_unresolved_named_input_region_render_test.go` to compare a `feBlend` whose primary input is a not-yet-defined result name against the same primitive with the primary `in` omitted. The fixture gives the preceding current result and the earlier named secondary result separated primitive subregions, then preserves the blend output across the later result definition. This exercises rendered fallback and region-union behavior together rather than only checking the geometry helper. Existing lighting and tile tests already cover unresolved-input pixel fallback in their respective primitive paths, so this increment targets the two-input blend interaction. Tests are authored but not executed. Next: add equivalent rendered coverage for unresolved `feMergeNode` and `feDisplacementMap`/`feComposite` paths where region union differs, after checking existing fixtures for overlap.


### L74 — forward-reference input fallback for feMergeNode and feComposite (2026-12-16)

Added `filter_unresolved_named_input_region_additional_render_test.go` with two SVG-level metamorphic regressions. The `feMergeNode` case compares a forward-referenced `in` value with an omitted `in`; the `feComposite` case does the same for its primary `in` while retaining a named secondary input. Both fixtures use separated current/named input subregions and preserve the result across a later declaration of the formerly unresolved name. Pixel buffers must match, checking that the raster lookup fallback and default primitive-region union agree.

Status: regression-authored — unverified. No Go execution, vet, race, or independent-renderer result is claimed. Next: add the corresponding forward-reference regression for `feDisplacementMap`, then audit remaining two-input and nested-input primitives for pixel/region fallback parity. After that, execute the focused Filter Effects suite and compare representative cases with a named independent renderer.

### L75 — feDisplacementMap forward-reference input-region parity (2026-12-16)

Added `filter_unresolved_named_input_region_displacement_test.go`. A direct geometry regression requires an unresolved primary `feDisplacementMap in` reference to fall back to CURRENT and union with the named `in2` region. An SVG render-level metamorphic test compares the forward-reference fixture with an otherwise identical omitted-primary-input fixture, preserving the result across the later declaration of the referenced name and requiring complete pixel-buffer equality.

Status: regression-authored — unverified. Next: audit every filter primitive's input-resolution path against `filterPrimitiveInputRegion`, with emphasis on single-input primitives and lighting/tile special paths; add only non-duplicative mismatches. Then run focused Filter Effects tests, full Go tests and vet, and compare representative cases with a named independent renderer. CI runner failures remain waived as requested; do not infer test success from commits.

### L76 — feTile forward-reference and defined-empty input-region parity (2026-12-16)

Audited the dedicated `filterTileInputRegion` path against the shared input-resolution behavior. Unresolved names correctly fall back to CURRENT, while a present named result with an empty rectangle remains empty; these semantics are distinct and must not be collapsed. Added `filter_tile_forward_reference_test.go` with direct unit cases for both states and an SVG-level metamorphic render comparing a forward-referenced `feTile in` with omitted `in`, requiring complete pixel-buffer equality after a later result declaration.

Status: regression-authored — unverified. The source audit found no additional input-resolution mismatch in the inspected shared lookup, primary-input dispatch, displacement-map secondary-input path, merge-node path, and tile-specific region path. Next: audit first-primitive source/backdrop allocation and every standard input keyword, then add protocol-matrix coverage for source inputs and run focused tests plus independent renderer comparisons.

### L77 — built-in filter input and SourceGraphic allocation matrix (2026-12-16)

Audited the shared filter input resolver and the first-primitive source-allocation decision against existing coverage for backdrop snapshots, paint-server inputs, tile regions, lighting inputs, and merge nodes. Added `filter_builtin_input_source_allocation_test.go` to exercise SourceGraphic, SourceAlpha, BackgroundImage, BackgroundAlpha, FillPaint, and StrokePaint as first single inputs, first dual-input primary/secondary inputs, and first merge-node inputs. The matrix also checks that a later explicit SourceGraphic/SourceAlpha still forces source allocation after an earlier paint-only primitive.

Status: regression-authored — unverified. Existing integration suites already cover rendering and scope behavior for backdrop and paint inputs; this increment focuses on the allocation decision boundary rather than duplicating those pixel tests. Next: audit input-slot enumeration against every supported primitive and build a compact table-driven consistency suite spanning input values, primary-input dispatch, and region handling.

### L78 — filter primitive input-slot dispatch matrix (2026-12-16)

Audited all 17 primitive names present in the filter validation/render dispatch. The shared helpers currently classify three input-independent primitives (`feFlood`, `feImage`, `feTurbulence`), `feMerge` as per-node inputs, three dual-input primitives (`feBlend`, `feComposite`, `feDisplacementMap`), and the remaining supported primitives as single-primary-input consumers (including `feDropShadow`). No concrete dispatch mismatch was found. Added `filter_primitive_input_slot_dispatch_test.go` to lock the complete primitive-to-slot matrix, nil behavior, and feMerge child filtering.

Status: regression-authored — unverified. Next: compare the declared SVG Filter Effects primitive inventory with validation, execution, region, and input-slot dispatch independently; identify any primitives accepted by validation but not implemented in execution, then prioritize missing protocol semantics rather than merely increasing test count.

### L79 — SVG 2 feDropShadow default input semantics (2026-12-16)

The validation allowlist and render dispatch were rechecked across their complete switch statements: both contain the same 17 filter primitive names. An earlier partial extraction that saw only the first validation switch was not evidence of missing implementations. Added `filter_dropshadow_default_input_render_test.go` with full pixel-buffer parity checks: a first `feDropShadow` with omitted `in` versus explicit `SourceGraphic`, and a later `feDropShadow` with omitted `in` versus the preceding named `feFlood` result. This targets the SVG 2 shorthand primitive's two distinct default-input contexts.

Status: regression-authored — unverified. Next: inventory the SVG 1.1 and SVG 2 normative attributes and child-content models for each supported primitive, compare them with preflight validation and execution parsing, and prioritize missing attributes/defaults/enum values. Keep implementation coverage separate from test inventory counts.

### L80 — feComponentTransfer empty tableValues identity semantics (2026-12-16)

Found and fixed a Filter Effects conformance gap: an empty `tableValues` list for `type="table"` or `type="discrete"` represents an identity transfer, but the parser previously rejected it and the evaluator had no zero-entry guard. `parseComponentTransferTableValues` now preserves the empty list, and both evaluators return the original channel value when the list is empty. Added parser and pixel-buffer parity tests for omitted and whitespace-only values. Next: audit tableValues numeric domain/clamping and the remaining transfer-function defaults and child content model.

### L81 — duplicate feFunc channel elements use last occurrence (2026-12-16)

Filter Effects specifies that when multiple transfer-function elements of the same channel are present, the last occurrence is used. Updated `parseComponentTransfer` to parse children in document order and overwrite the channel function rather than rejecting duplicates. Added parser and pixel-buffer regression tests, including order reversal. Next: continue the per-primitive content-model and attribute audit, including which child elements are legal and whether repeated child elements are permitted by each specification version.

### L82 — descriptive children in Filter Effects containers (2026-12-16)

The Filter Effects content models allow descriptive elements in `feComponentTransfer`, its `feFunc*` transfer-function children, and `feMerge`. The static renderer now ignores `title`, `desc`, and `metadata` in these positions while continuing to reject dynamic/unsupported children such as `animate` rather than pretending to execute them. `feMerge` validation and execution both skip descriptive children without changing merge-node order or the requirement for at least one `feMergeNode`. Added parser and pixel-equivalence regressions, including rejection of an animation child and an empty descriptive-only merge. Next: audit descriptive/script content models in lighting and other structured filter primitives, then verify SVG 1.1 vs SVG 2 differences.

### L83 — descriptive children inside lighting light sources (2026-12-16)

The Filter Effects light-source content models (`feDistantLight`, `fePointLight`, `feSpotLight`) permit descriptive elements. `parseSVGFilterLighting` already ignored descriptive children of the lighting primitive itself but rejected every child nested in the selected light source. Updated it to ignore `title`, `desc`, and `metadata` (including nested metadata payloads) while continuing to reject unsupported dynamic/other children. Added parser coverage for all three light-source kinds, dynamic-child rejection, and a pixel-equivalence fixture for point lighting. Next: audit SVG 1.1 vs Filter Effects Level 1 content-model differences and check whether the XML layer preserves all legal descriptive content in these positions.


### SVG protocol coverage — L84: descriptive children on filter primitives (2026-12-16)

- Fixed Filter Effects content-model handling: all supported filter primitives now ignore `title`, `desc`, and `metadata` children rather than rejecting them as illegal nested elements. Arbitrary nested XML within `metadata` remains opaque.
- `feMergeNode` accepts descriptive children while retaining rejection of unsupported executable children and preserving merge order.
- Added pixel-equivalence coverage for descriptive children in `feFlood`, `feOffset`, and `feGaussianBlur`, and a negative `animate` child regression. Existing component-transfer, feMerge, and lighting tests cover their structured content models.
- Normative basis: Filter Effects Module Level 1 primitive content models (https://www.w3.org/TR/filter-effects-1/).
- Status: source/tests/docs committed; local Go execution, `go vet`, and independent renderer comparison have not been run. This is not an acceptance claim.
- Next: continue the per-primitive child-content and attribute audit, prioritizing `feImage`, `feMergeNode`, and `feComponentTransfer` version-specific rules; then execute focused/full validation when a Go environment is available.


### SVG protocol coverage — L85: percent-encoded feImage data URIs (2026-12-16)

- `feImage` now accepts RFC 2397 non-Base64 percent-encoded payloads as well as the existing Base64 form, for the supported PNG/JPEG/GIF MIME subset.
- Percent decoding preserves literal `+` characters by using URL path decoding semantics; malformed escapes fail before allocation.
- Encoded URI length and decoded byte limits remain bounded; syntactically valid MIME parameters are accepted, malformed declarations are rejected, and decoded image format/MIME agreement and pixel-budget accounting are unchanged.
- Added a one-pixel PNG pixel-equivalence regression and malformed-escape/no-reservation regression.
- Normative basis: RFC 2397 Sections 2–3 (https://www.rfc-editor.org/rfc/rfc2397/).
- Status: implementation, tests, and docs committed; local Go execution, `go vet`, and independent renderer comparison remain unverified. External resource resolution remains outside the current supported profile.
- Next: audit `feImage` fragment-resource semantics and remaining data-URI grammar edge cases, then `feMergeNode` and `feComponentTransfer` content models and attribute defaults.


### SVG protocol coverage — L86: feImage URI fragment decoding (2026-12-16)

- Same-document `feImage` fragment references now percent-decode the fragment before XML ID lookup, including UTF-8 IDs; literal `+` remains a plus.
- Preflight, rendering, and reference-cycle traversal share the same fragment decoder; malformed escapes are rejected.
- `data:` scheme matching is case-insensitive, consistent with URI scheme rules.
- Added unit regressions for UTF-8 fragments, plus preservation, invalid references, encoded-ID cycle detection, and mixed-case data schemes.
- Normative basis: SVG 2 URL reference processing (https://www.w3.org/TR/SVG2/linking.html) and RFC 3986 (https://www.rfc-editor.org/rfc/rfc3986).
- Status: committed, execution and independent-renderer comparison unverified. External-document loading and advanced fragment selectors remain outside the current profile.
- Next: end-to-end encoded-fragment rendering test, then `feMergeNode` and `feComponentTransfer` content-model/attribute audit.


### SVG protocol coverage — L87: feImage encoded-fragment rendering (2026-12-16)

- Added public `Render` integration regressions for a UTF-8 percent-encoded fragment ID and a literal-plus fragment ID; assertions inspect rendered pixels and transparent exterior pixels.
- Audited the empty-filter-region fast path and replaced its last case-sensitive `data:` prefix check with the shared case-insensitive URI-scheme predicate.
- Updated the corrupt-data/empty-region regression to use uppercase `DATA:` to exercise that fast path.
- Status: committed, but Go execution, vet, and independent renderer comparison remain unverified.
- Next: broaden feImage URI/fragment negative and target-category coverage, then move to `feMergeNode` and `feComponentTransfer` normative audits.


### SVG protocol coverage — L88: inert script children in filter primitives (2026-12-16)

- Filter primitive content validation now accepts `script` nodes as permitted non-rendering children, including under `feMerge`, `feMergeNode`, `feComponentTransfer`, and `feFunc*`.
- The static renderer never executes script text; dynamic script-driven DOM mutation remains unsupported by design.
- Added Render regressions for both structured filter containers and a parser regression preserving rejection of unrelated invalid children.
- Normative reference: https://www.w3.org/TR/filter-effects-1/ (feComponentTransfer / feMerge content models).
- Status: committed; Go execution, vet, and independent renderer comparison remain unverified.
- Next: `feMergeNode` default/invalid input resolution and compositing order, then remaining `feComponentTransfer` numerical and color-space boundaries.


### SVG protocol coverage — L89: feMerge input resolution regressions (2026-12-16)

- Added end-to-end checks for unresolved first-node input falling back to SourceGraphic, forward result references falling back to the preceding primitive output, and duplicate `result` names selecting the closest preceding definition.
- Existing tests cover bottom-to-top ordered compositing, omitted node input, input subregions, and linearRGB/sRGB behavior; this round adds missing named-reference cases.
- No implementation change was needed based on source inspection; test execution remains unverified.
- Next: inspect `feMergeNode` child content model (`animate`, `set`, `script`, descriptive nodes), then continue `feComponentTransfer` numerical and alpha coverage.


### SVG protocol coverage — L90: filter animation child content models (2026-12-16)

- Accept `animate` and `set` as inert children of `feMergeNode` and `feFunc*`, as required by Filter Effects Level 1; `script` and descriptive children remain accepted.
- Static attributes continue to determine rendering. Animation timelines and script execution are intentionally not evaluated.
- Added Render regressions for `feMergeNode`, `feFuncR`, and rejection of an unrelated unsupported nested filter primitive.
- Status: committed, Go tests/vet and independent renderer comparison unverified.
- Next: audit permitted nested content for remaining filter primitives, then `feComponentTransfer` numeric overflow/clamping and transparent-pixel cases.


### SVG protocol coverage — L91: simple filter primitive animation children (2026-12-16)

- Accept `animate` and `set` as inert children on ordinary/simple filter primitives, as specified by Filter Effects Level 1.
- Keep structured primitive content models constrained: direct animation children remain rejected on `feMerge` and `feComponentTransfer`; lighting retains its light-source structure.
- Added Render regressions for `feFlood` and negative cases for `feMerge` / `feComponentTransfer`.
- Status: committed; Go tests/vet and independent renderer comparison unverified.
- Next: finish structured primitive child-model audit, then test `feComponentTransfer` numeric edge cases.


### SVG protocol coverage — L92: lighting light-source child content (2026-12-16)

- Accept descriptive, `animate`, `script`, and `set` children inside `feDistantLight`, `fePointLight`, and `feSpotLight`.
- Preserve the lighting primitive's separate model: descriptive/script plus exactly one light source; direct animation children remain rejected.
- Added parser tests across all three light-source types and negative nested/direct-child cases.
- Status: committed; Go tests/vet and independent renderer comparison unverified.
- Next: continue structured primitive audit and `feComponentTransfer` numeric edge cases.


### SVG protocol coverage — L93: component-transfer clamping and numeric containment (2026-12-16)

- Added regression coverage for linear, table, and gamma transfer outputs outside [0,1], verifying final clipping.
- Added a defensive non-finite intermediate regression; `filterByte` already contains NaN at byte conversion.
- No production code change required in this slice; existing unpremultiply/transfer/re-premultiply path remains unchanged.
- Status: committed, unverified (Go tests/vet and renderer comparison not run).
- Next: test exact rounding/clipping thresholds, transparent/near-transparent alpha, and table/discrete endpoint equations.


### L94 — component-transfer endpoint, alpha, and byte-rounding regressions (2026-12-16)

- Added focused coverage for linear table interpolation at both endpoints and interior samples; discrete transfer bin boundaries, including the exact upper endpoint; empty and single-entry table behavior; and near-transparent premultiplied RGBA inputs.
- Added direct filterByte boundary assertions at half-byte values, saturation limits, NaN, and positive/negative infinity. The expected conversion uses round-to-nearest with half values rounded upward for non-negative channels, followed by endpoint saturation.
- Added a non-zero-origin image-bounds fixture to exercise PixOffset while verifying identity transfer and alpha re-premultiplication.
- No production change was justified by source inspection in this increment; this is regression coverage, not a conformance acceptance claim.
- Status: committed source/tests/docs; Go execution, vet, and independent-renderer comparison remain unverified.
- Next: audit feComponentTransfer defaults and duplicate channel functions against SVG 1.1 Filter Effects, then add end-to-end Render fixtures for table/discrete and alpha transfer, including color-interpolation-filters behavior.


### L95 — end-to-end component-transfer render oracles (2026-12-16)

- Added public Render pixel assertions for table interpolation and discrete-bin selection using explicit sRGB filter interpolation and analytically derived byte expectations.
- Added integration coverage for omitted transfer types and unspecified channels defaulting to identity, plus repeated same-channel function elements where the final occurrence must win (SVG 1.1 Second Edition, feComponentTransfer processing rules).
- Added an alpha-channel integration oracle verifying that transfer is evaluated on non-premultiplied color and the output is premultiplied once using the transferred alpha.
- Status: committed regression tests only; no Go test/vet execution or independent renderer run is available here. The exact pixel expectations remain unverified until executed.
- Next: run focused tests when a Go toolchain is available; continue the primitive-by-primitive SVG 1.1 Filter Effects audit, starting with feImage URI/resource rules and feMerge child/input behavior, then reconcile supported filter modes and limits against the normative module.


### L96 — feImage URI precedence and permitted child content (2026-12-16)

- Normative audit against SVG 1.1 Second Edition §15.18 and Filter Effects Level 1 §9.15 found two gaps in the static content/URL handling.
- `feImage` permits `animateTransform` children in addition to `animate` and `set`. The preflight validator now accepts `animateTransform` as inert content only for `feImage`; its timeline is not evaluated. A Render regression verifies the static referenced pixels remain unchanged, and an unrelated `animateMotion` child remains rejected.
- When both `href` and `xlink:href` are present, `href` takes precedence based on attribute presence, not whether its value is non-empty. Centralized href selection now preserves that rule in preflight validation, empty-region payload validation, raster execution, and reference-cycle traversal. An explicitly empty `href` therefore cannot silently fall back to `xlink:href`; a regression verifies fail-closed behavior under this renderer's supported-resource profile.
- Normative references: SVG 1.1 Second Edition §15.18 (https://www.w3.org/TR/SVG11/filters.html#feImage) and Filter Effects Level 1 §9.15 (https://www.w3.org/TR/filter-effects-1/#feImageElement).
- Status: implementation, tests, and documentation committed to main; local Go tests/vet and independent-renderer comparison remain unverified. External URI fetching remains intentionally unsupported.
- Next: audit same-document target rendering against use-element semantics (especially referenced elements with inherited styles, display/visibility, and nested viewport behavior), then check feImage's SVG 2 content-model additions without weakening the SVG 1.1 profile.


### L97 — feImage same-document use-style inheritance (2026-12-16)

- SVG Filter Effects §9.15 specifies that a same-document SVG fragment referenced by feImage is rendered according to use-element behavior. SVG 1.1's use model makes referenced content inherit from the use host rather than the referenced element's original DOM parent; the feImage host therefore supplies the inherited presentation style for the fragment render.
- Fixed the same-document fragment render path to pass `styleFor(feImage, parent)` as the referenced target's parent style. Explicit presentation attributes on the referenced subtree still override inherited values through the normal style cascade.
- Added public Render pixel regressions: a source rect with no explicit fill inherits red from feImage rather than blue from the filtered element; `visibility="hidden"` on feImage suppresses the referenced fragment output.
- Normative references: Filter Effects Level 1 §9.15 (https://www.w3.org/TR/filter-effects-1/#feImageElement), SVG 1.1 Second Edition use-element style inheritance (https://www.w3.org/TR/SVG11/struct.html#UseElement), and SVG 2 rendering rules for referenced elements (https://www.w3.org/TR/SVG/render.html#VisibilityAndDisplayProperties).
- Status: implementation/tests/docs committed to main; Go tests/vet and independent renderer comparison remain unverified. This increment addresses inherited presentation properties, not full CSS cascade/shadow-tree semantics.
- Next: add tests for referenced target's own explicit style overriding feImage inherited style, visibility visible override, display:none reference behavior, and inherited currentColor; then review use instance transforms and symbol/nested viewport semantics before moving to feMerge.


### L98 — feImage fragment style cascade and visibility (2026-12-16)

- Extended the public Render regression suite for same-document fragment references.
- Verified the target element's explicit fill overrides the inherited fill from feImage.
- Verified a referenced descendant with visibility="visible" can override inherited visibility="hidden" from feImage.
- Verified a referenced target with display="none" produces no pixels, while the feImage reference remains valid.
- Verified currentColor on the referenced element resolves using the inherited color from feImage.
- No production change was needed in this increment: the L97 inherited-style handoff and existing styleFor / renderNode behavior cover these cases.
- Status: four additional public Render tests and this roadmap update committed to main. Go tests/vet and independent renderer comparison have not been run.
- Next: audit feImage host-level display handling and inherited properties beyond paint/visibility, then validate symbol/use-like instancing, nested SVG viewport behavior, and reference-cycle/budget boundaries. Do not infer complete CSS/shadow-tree conformance from these focused tests.


### L99 — feImage inherited paint-property coverage (2026-12-16)

- Extended same-document fragment Render regressions to cover inherited `fill-opacity`, `stroke`, and `stroke-width` from the referencing feImage host.
- The test expectations distinguish paint inheritance from the target's own explicit declarations already covered in L98.
- No production change was made: `styleFor` already carries these inherited presentation properties into the fragment render context.
- Normative basis: Filter Effects Level 1 §9.15 identifies feImage presentation attributes, including fill-opacity, stroke, and stroke-width, and specifies use-element behavior for same-document referenced resources (https://www.w3.org/TR/filter-effects-1/#feImageElement).
- Status: two public Render regression tests and roadmap update committed to main. Go test/vet and independent renderer comparison remain unexecuted.
- Next: determine the exact processing behavior for `display:none` on a filter primitive from the SVG/CSS rendering model before changing the primitive graph; then continue with host opacity/group compositing, symbol references, nested viewport behavior, and recursive resource budgets. Do not conflate display:none on the referenced target (covered in L98) with display:none on the feImage primitive itself.

 
### L100 — feImage display processing and disabled filter primitives (2026-12-16)

- SVG 2 rendering model states that `display:none` removes normally-rendered elements and descendants from the rendering tree, while display:none does not prevent a resource from being referenced. Filter Effects Level 1 lists `display` among feImage presentation attributes.
- Applied this to filter-primitive execution: a primitive with computed `display:none` is skipped, contributes no result, and leaves the preceding filter input as the current result. Its resource is not rendered.
- Added a public Render regression: a blue `feFlood` result remains the filter output when a following same-document `feImage` has `display:none`.
- Validation remains strict for the primitive's syntax and references; this change only affects execution-tree participation.
- Normative references: SVG 2 Rendering Model §3.2.3 (https://www.w3.org/TR/SVG/render.html) and Filter Effects Level 1 §9.15 (https://www.w3.org/TR/filter-effects-1/#feImageElement).
- Status: implementation and regression test committed to main; Go tests/vet and independent renderer comparison remain unexecuted.
- Next: distinguish feImage's non-inherited `opacity` from inherited paint properties during referenced-subtree compositing; then test symbol and nested viewport instancing.


### L101 — feImage opacity compositing (2026-12-16)

- Corrected the distinction between inherited paint properties and the non-inherited `opacity` property on feImage.
- Same-document referenced content continues to inherit fill/stroke/visibility properties from the feImage host, but its render context now resets opacity to 1. The feImage opacity is applied once to the completed primitive surface, avoiding per-child opacity multiplication for referenced groups.
- The opacity adjustment is applied after either raster data decoding or same-document fragment rendering, so the primitive-level compositing rule is shared by both source paths.
- Added a public Render regression with two overlapping opaque rectangles inside a referenced group. At the overlap, the expected alpha is approximately 50%, proving opacity is applied once to the group result rather than independently to each child.
- Status: implementation, regression, and documentation committed to main. Tests/vet and independent renderer comparison remain unexecuted.
- Next: audit symbol references. SVG use-element shadow-tree instancing and symbol viewport behavior require careful distinction from simply calling renderNode on the referenced DOM node. Then revisit nested SVG viewport edge cases and reference-budget limits.


### L102 — feImage symbol instancing (2026-12-16)

- Added use-like instancing for same-document feImage references targeting `symbol`.
- A referenced symbol is represented as a temporary SVG viewport; feImage x/y/width/height provide the instance viewport geometry while symbol viewBox and preserveAspectRatio remain in effect.
- Added a public Render regression covering symbol viewBox scaling and clipping to the instance viewport.
- Existing `use` rendering already contains symbol-to-svg viewport instancing; this change brings feImage fragment references onto the same viewport model without changing ordinary use behavior.
- Status: code, regression, and docs committed to main. Go tests/vet and independent renderer comparison have not been run.
- Next: compare feImage symbol sizing and preserveAspectRatio behavior against SVG 1.1/Filter Effects text; audit inherited style and x/y coordinate mapping. Also test nested use inside a referenced symbol and ensure reference-cycle depth accounting covers the combined feImage/use chain.


### L103 — symbol nested use and reference-cycle audit (2026-12-16)

- Audited the shared render path: feImage's symbol instance is converted to an SVG viewport, so its descendants use the ordinary `renderNode` traversal and existing `use` instancing path. This preserves the symbol viewport while allowing nested use references to resolve through the document ID map.
- Added public Render coverage for a symbol containing a use reference to a sibling shape.
- Added a bounded-cycle regression for a symbol whose subtree uses itself. The current static renderer suppresses the recursive use edge rather than recursing indefinitely; the resulting feImage pixels remain transparent.
- The combined active-reference depth accounting already includes the feImage stack entry and use stack entries. Per-kind keys are retained for diagnostics/cycle handling; runtime recursion is bounded by the existing use-stack guard.
- Status: regression and documentation committed to main. Go tests/vet and independent renderer comparison have not been run.
- Next: audit exact feImage symbol viewport sizing and preserveAspectRatio semantics against SVG 1.1; then test inherited context paints, nested SVG transforms, and combined feImage/use/filter depth limits.


### L104 — symbol preserveAspectRatio viewport regression (2026-12-16)

- Added a focused Render regression for a feImage reference to a symbol with a 2:1 viewBox instantiated into a square 4×4 viewport.
- The fixture explicitly uses symbol-level `preserveAspectRatio="xMidYMid meet"`; it checks centered content and transparent letterbox bands, distinguishing symbol viewBox fitting from feImage raster-image fitting.
- Code audit confirms the current symbol clone retains the symbol's viewBox and preserveAspectRatio while the feImage primitive supplies the viewport geometry. The primitive's own preserveAspectRatio is separately validated and remains the raster-image fitting input; this pass does not claim all fragment-reference sizing rules are fully conformant.
- Status: regression and roadmap committed. Go tests/vet and independent renderer comparison have not been run.
- Next: verify the normative distinction between feImage's image viewport and referenced SVG fragment viewport, then add tests for context-fill/context-stroke, nested SVG transforms, and reference-depth boundary behavior before changing production mapping.


### L105 — feImage context paint, nested viewport, and reference-budget audit plan (2026-12-16)

This increment closes the L104 planning checkpoint and defines the next implementation slice. It deliberately separates normative behavior from the current renderer's use-like shortcut; no support claim is made until the following evidence is committed.

- **Context paint:** trace context-fill / context-stroke from the feImage referencing element through the referenced fragment and any nested use instances. Verify which context element supplies the paint, whether paint opacity participates, and how unresolved context paint is handled. Add positive and negative pixel fixtures before changing the paint resolver.
- **Nested SVG viewport:** cover referenced svg and symbol roots with x/y, explicit and omitted width/height, viewBox, preserveAspectRatio, overflow clipping, and nested transforms. Keep feImage's outer primitive subregion separate from the referenced fragment's own viewport.
- **Reference accounting:** exercise mixed feImage → use → feImage chains at the configured depth boundary, direct and indirect cycles, and repeated non-cyclic references. Confirm every acquired reference-stack entry is released on errors and early returns.
- **Host presentation:** check inherited color, fill/stroke, visibility, and paint opacity against the host's own non-inherited opacity; retain the L101 rule that group opacity is applied once to the completed referenced surface.
- **Validation order:** add malformed viewport and wrong-target-type cases to prove preflight and execution agree and fail closed without leaking temporary-surface budget.

**Acceptance sequence:** cite the exact SVG 1.1 / SVG 2 / Filter Effects clauses for each behavior; add focused helper tests and public Render pixel oracles; run focused and full Go tests plus go vet; then compare representative fixtures against a named independent renderer. Keep all evidence states distinct. The current environment has not executed these gates, so this plan does not promote earlier work beyond its recorded status.

Next after L105: use the audit results to implement only confirmed mismatches, then resume the broader primitive-by-primitive Filter Effects inventory.

### L105 progress — feImage context paint regression pair (2026-12-16)

- Added a public `Render` pixel regression for `context-fill` crossing a same-document feImage fragment reference from a nested `use` instance.
- Added the paired `context-stroke` regression using a stroked referenced fragment and blue context stroke.
- Both cases are committed on `main`; neither has been executed here, so they remain unverified and do not increase the verified conformance percentage.
- Next: verify both pixel oracles in the Go test environment, then add nested SVG viewport/overflow coverage before modifying renderer behavior.

### L105 progress — nested SVG fragment viewport oracle (2026-12-16)

- Added a public Render regression for feImage referencing a nested SVG fragment with explicit viewport dimensions, a 2:1 viewBox, and xMidYMid meet alignment.
- The oracle checks both the painted center and transparent letterbox rows, separating SVG viewport fitting from raster feImage fitting.
- Test committed on main; execution and independent renderer comparison remain unverified.
- Next: cover overflow clipping and omitted/percentage dimensions, then exercise nested transforms and mixed reference-depth limits.

### L105 progress — feImage nested SVG overflow cases (2026-12-16)

- Added paired regression fixtures for default nested-SVG overflow clipping and explicit `overflow="visible"` when the fragment is rendered by feImage.
- The assertions distinguish nested viewport clipping from the outer feImage/filter surface boundary.
- Tests are committed on `main`, but remain unexecuted/unverified; no conformance percentage is claimed from them.
- Next: verify these fixtures with the existing nested SVG viewport suite, then cover omitted and percentage viewport dimensions and nested transforms in feImage fragment references.

### L105 progress — percentage-sized nested SVG in feImage (2026-12-16)

- Added a public Render regression for a referenced nested SVG with width/height at 50% of its containing SVG viewport and a matching viewBox.
- This isolates percentage dimension resolution from the feImage primitive's own x/y/width/height placement.
- Test committed on `main`; execution remains unverified.
- Next: test omitted nested-SVG dimensions, percentage origins under a non-zero parent viewBox, and nested transform composition. Keep viewport defaults and overflow behavior grounded in the applicable SVG rules and existing renderer architecture.

### L105 progress — nested SVG transform through feImage (2026-12-16)

- Added a public Render pixel regression for a translated referenced nested SVG rendered through feImage.
- The fixture checks that fragment-local transform content survives the feImage reference boundary.
- Test committed on `main`; execution and transform-order conformance remain unverified.
- Next: strengthen the oracle with transformed edge/bounds assertions, then cover omitted nested-SVG dimensions and mixed use/feImage reference depth and cycles.

### L105 progress — strengthen nested transform oracle (2026-12-16)

Refined the feImage nested-SVG transform regression to assert both painted interior pixels and a transparent pre-translation edge pixel. This makes the test sensitive to loss of the nested SVG transform rather than only confirming that the fragment paints. Committed on `main`; test execution remains unverified.

### L105 progress — omitted nested SVG dimensions

Added a public Render regression for a feImage-referenced nested SVG with omitted width/height and an explicit viewBox. Pixel samples cover the full expected viewport. Committed on `main`; test execution remains unverified. Next, focus on reference-cycle/depth coverage and viewport-origin cases.

### L105 progress — mixed feImage/use cycle coverage

Added a regression for a cyclic reference graph that crosses `<use>` and `feImage`, complementing the direct recursive-feImage case. The validation path is expected to reject the graph before raster rendering. Committed on `main`; execution remains unverified.


### L105 progress — repeated acyclic feImage fragment reuse (2026-12-16)

Added a public `Render` regression in `filter_feimage_repeated_fragment_render_test.go`: sibling `feImage` primitives reference the same fragment, then `feMerge` combines their differently placed outputs. The pixel oracle checks both placements, so a stale active-reference entry after the first successful render is observable.

Committed directly to `main`. Execution remains unverified; next continue mixed `feImage`/ `use` depth-boundary and error-unwind coverage, then test percentage viewport origins under a non-zero parent `viewBox`.


### L105 progress — feImage reference-chain depth boundary (2026-12-16)

Added `filter_feimage_reference_depth_test.go`, which generates a same-document feImage chain exceeding `maxSVGReferenceDepth` by one and checks that public `Render` returns `ErrDocumentTooComplex`. This moves depth coverage from a helper-only assertion to the filter preflight traversal.

Committed directly to `main`; execution remains unverified. Next verify the exact boundary and mixed `feImage`/ `use` accounting, then exercise cleanup when nested fragment rendering fails.


### L105 progress — feImage reference-stack error unwind (2026-12-16)

Added `filter_feimage_reference_stack_test.go` to cover active-key cleanup after a returned render error, cleanup during panic unwinding, and temporary-surface release when a fragment render fails. The tests target the shared reference-scope and feImage cleanup helpers.

Committed directly to `main`; tests remain unverified. Next extend coverage from helper-level behavior to an observable public `Render` failure/recovery path, then verify the exact mixed-reference depth boundary.


### L105 progress — mixed feImage/use depth accounting (2026-12-16)

Extended `filter_feimage_reference_depth_test.go` with an alternating same-document `feImage`/ `<use>` chain that exceeds the shared reference-depth limit. The public `Render` assertion expects `ErrDocumentTooComplex`, exercising the combined preflight accounting rather than isolated stack counts.

Committed directly to `main`; execution remains unverified. Next verify exact-limit behavior and public-render recovery after nested fragment errors, then move to non-zero parent `viewBox` percentage origins.

 
### L105 progress — exact mixed-reference depth boundary (2026-12-16)

Added a direct preflight-validator regression proving that an alternating same-document `feImage`/`<use>` chain at exactly `maxSVGReferenceDepth` is accepted. Together with the public-`Render` over-limit case, this defines both sides of the shared depth boundary.

The test is committed directly to `main`, but remains unverified until Go tests can be executed. Next: add public-render recovery coverage and extend non-zero parent-`viewBox` percentage cases.

 
### L105 progress — nested SVG percentage dimensions (2026-12-16)

Added a pixel-level regression for percentage-based nested SVG position and size inside a parent whose `viewBox` has non-zero x/y minima. It verifies the nested viewport's interior and right/bottom clipping boundaries, complementing the existing origin-only case.

Committed directly to `main`; execution and renderer parity remain outstanding.

 
### L105 progress — public-render exact mixed-reference boundary (2026-12-16)

Added a public-`Render` regression for an alternating same-document `feImage`/`<use>` chain at exactly `maxSVGReferenceDepth`. This now pairs with the over-limit public-render rejection and direct preflight exact-boundary acceptance, checking both sides of the depth budget at the validator and rendering layers.

Committed directly to `main`; tests remain unverified pending local Go execution. Next continue with render-error recovery and nested SVG viewport/viewBox transform combinations.

 
### L105 progress — public Render recovery after nested feImage failure (2026-12-16)

Added a public API regression that forces a nested same-document `feImage` render error, then verifies a subsequent independent `Render` call still produces the expected pixels. Existing helper tests continue to cover reference-key cleanup on error and panic.

Committed directly to `main`; execution remains unverified. Next focus: nested SVG viewport/viewBox/transform combinations and same-render sibling recovery where a deterministic fragment-local failure can be isolated.

 
### L105 progress — nested viewport transform composition (2026-12-16)

Added an exact affine-matrix regression combining parent translation/non-uniform scale with nested SVG placement and non-zero-origin `viewBox` mapping using `preserveAspectRatio="none"`. This complements existing pixel-level clipping and alignment cases.

Committed directly to `main`; execution remains unverified. Next: add full-render coverage for the nested SVG element's own transform combined with viewBox mapping, then revisit same-render sibling recovery for failed feImage fragments.

 
### L105 progress — nested SVG transform plus viewBox public rendering (2026-12-16)

Added a public-`Render` pixel regression combining nested SVG `transform="translate(...)"`, x/y placement, non-zero-origin `viewBox`, `preserveAspectRatio="none"`, and clipping at the nested viewport boundaries. This extends the prior exact affine-matrix helper test to the complete rendering path.

Committed directly to `main`; execution and reference-renderer parity remain unverified. Next: cover the nested transform with `meet`/`slice` alignment and continue investigating same-render sibling `feImage` recovery.

 
### L105 progress — nested transform with meet/slice alignment (2026-12-16)

Added public-render pixel cases for nested SVG `transform` combined with centered `meet` and `slice` viewBox alignment. The cases target letterboxing, oversized-content cropping, and transformed viewport clipping.

Committed directly to `main`; execution and renderer parity remain unverified. Next: examine error isolation and reference-stack lifetime for sibling `feImage` primitives, then continue viewport edge coverage.

 
### L105 progress — nested transform with meet/slice alignment (2026-12-16)

Added public-render pixel cases for nested SVG `transform` combined with centered `meet` and `slice` viewBox alignment. The cases target letterboxing, oversized-content cropping, and transformed viewport clipping.

Committed directly to `main`; execution and renderer parity remain unverified. Next: continue auditing SVG viewport edge semantics and reference-stack/resource cleanup around `feImage`.

 
### L105 progress — full nested preserveAspectRatio alignment matrix (2026-12-16)

Added matrix-level coverage for all nine `preserveAspectRatio` alignments in both `meet` and `slice` modes, including non-zero viewBox origins. This complements the public-render tests for centered meet/slice combined with nested transforms.

The test and documentation changes are committed directly to `main`; execution remains unverified. Next: add public-render pixel coverage for edge alignments and continue SVG feature-gap review.


## Nested SVG viewport coverage — L105 public-render alignment matrix (2026-12-16)

Added `nested_svg_preserve_aspect_ratio_render_test.go`. Public-render pixel checks cover all nine `preserveAspectRatio` alignments for both `meet` and `slice`, using a non-zero viewBox origin and a non-square nested viewport. The `meet` cases assert horizontal alignment and letterbox boundaries; the `slice` cases assert vertical alignment and crop boundaries.

The regression is committed directly to `main`. It is authored but unverified: local Go execution and independent SVG renderer comparison remain outstanding. This is targeted nested-viewport evidence only; it does not establish global SVG conformance or a coverage percentage.


## Nested SVG viewport coverage — default and degenerate cases (2026-12-16)

The L105 regression file now also checks default `xMidYMid meet` equivalence, `none` ignoring the optional `meet`/`slice` token, `preserveAspectRatio` being ignored without a `viewBox`, and zero-width/zero-height nested viewports producing no painted pixels.

These are authored regression cases, not executed results. The implementation still requires local Go validation and comparison with an independent SVG renderer before acceptance.


## Nested SVG viewport coverage — viewBox extent validity (2026-12-16)

Added negative and zero `viewBox` extent cases for both width and height. The SVG 2 rule is distinct: negative extents invalidate the `viewBox` and it is treated as absent; zero extents disable rendering of the element. These cases are authored regressions and remain unverified pending local Go tests and independent renderer comparison.

Normative reference: [SVG 2 Coordinate Systems, §8.6](https://www.w3.org/TR/SVG/coords.html#ViewBoxAttribute).


## L105 — viewBox negative/zero extent implementation (2026-12-16)

Implemented the SVG 2 distinction between negative and zero viewBox extents in the shared parser and rendering paths. Negative extents are treated as an absent viewBox; zero extents disable painting for the affected root or nested SVG. Added root-level regression tests; nested regressions are retained in `nested_svg_preserve_aspect_ratio_render_test.go`.

Status: committed to `main`, but unverified because the Go suite has not run. Follow-up validation must include malformed syntax behavior and independent-renderer comparison.


## L105 — preserveAspectRatio none token handling (2026-12-16)

Updated parsing so `none meet` and `none slice` are accepted and behave identically to `none`; invalid optional tokens are still rejected. This follows SVG 2 §8.7, which says the optional meetOrSlice value is ignored when alignment is `none`. Existing public-render equivalence tests cover the three forms.

Implementation committed to `main`; test execution remains pending.


## L105 — preserveAspectRatio consistency across rendering contexts (2026-12-16)

Aligned image and feImage handling with the SVG 2 rule for `align=none`: optional `meet`/`slice` tokens are accepted and ignored. Pattern valid-form coverage now includes `none meet` and `none slice`; image and feImage have pixel-buffer equivalence regressions proving both forms match `none`.

Status: committed to `main`; execution and independent renderer comparison pending. Separate audit item: legacy SVG 1.1 `defer` semantics for image references versus SVG 2's removal of the keyword.


## L105 — legacy preserveAspectRatio defer scope (2026-12-16)

Recorded the compatibility boundary: SVG 2 removes `defer`; SVG 1.1 defines special inheritance only for an `image` referencing SVG content with its own `preserveAspectRatio`. The current image decoder only supports embedded PNG/JPEG/GIF data URIs, so that SVG-reference inheritance case remains unsupported. Raster image and feImage behavior is tested for pixel equivalence between prefixed and unprefixed forms; SVG 1.1 requires the prefix to be ignored for raster fallback and non-image contexts.

Status: regression tests committed, execution pending. Do not count SVG-reference `defer` inheritance as covered.


## L105 — embedded SVG resource pipeline (next implementation slice)

Added an explicit `image/svg+xml` rejection message and a regression ensuring unsupported embedded SVG references do not reserve temporary pixels. This does not claim support.

Next implementation slice is a shared render-scoped resource context before enabling SVG-in-SVG: cumulative byte/pixel/surface/depth limits, recursion/cycle detection, isolated child-document IDs, and correct SVG 2 root `preserveAspectRatio` override plus referencing-image viewport fitting. Legacy SVG 1.1 `defer` must be a separately gated compatibility behavior, not silently mixed into SVG 2 semantics.

Status: boundary and tests committed; test execution pending.


### L105 progress — embedded SVG resource cleanup (2026-12-16)

Added `embedded_svg_resource_cleanup_test.go` for the secure embedded-SVG decoder's failure and success lifecycles. The matrix checks cleanup after malformed XML, nested `image`/`feImage` rejection, and temporary-pixel-budget exhaustion; it also verifies that successful decode releases source-byte and reference-stack state immediately but retains raster pixels until the returned release callback is invoked.

Committed directly to `main`. Tests are authored but not executed. Next: exercise MIME parameter and malformed-base64 boundaries for `image/svg+xml`, then audit the separate filter `feImage` data-URI path and document any intentionally unsupported resource forms.


### L105 progress — embedded SVG data-URI MIME boundaries (2026-12-16)

Added cases for parameterized/case-insensitive SVG MIME types, malformed base64, and rejection of percent-encoded SVG data URIs. Rejection tests assert that resource accounting and active-reference state are fully unwound. The secure profile continues to accept only base64 SVG data URIs and does not enable network or filesystem loading.

Committed directly to `main`; tests remain unexecuted.


### L105 progress — SVG data-URI support in feImage (2026-12-16)

Extended the `feImage` data-URI path to accept `image/svg+xml` through the shared secure embedded-SVG decoder. Existing PNG/JPEG/GIF decoding remains unchanged. Embedded SVG continues to use isolated document state and shared resource budgets, and nested image references/external resource loading remain disabled. Added decoder, validator, rejection, cleanup, and full-render integration tests in `filter_feimage_embedded_svg_test.go`.

Committed directly to `main`; tests have not been executed. Next: pass the actual primitive subregion dimensions into the embedded SVG decoder for no-intrinsic-ratio sizing, and test invalid XML and region-specific sizing.


### L105 progress — feImage SVG primitive-region sizing (2026-12-16)

The embedded SVG decoder now receives the actual `feImage` primitive subregion width/height for fallback aspect-ratio selection. Intrinsic width/height and viewBox ratios still take precedence. Added direct sizing and full-render tests for both ratio-less and intrinsically sized SVG documents. The standalone decoder wrapper retains its prior neutral fallback for non-render call sites.

Committed directly to `main`; test execution remains pending.

### L105 progress — feImage preserveAspectRatio coverage (2026-12-16)

Expanded feImage regression coverage across `meet`, `slice`, `none`, explicit alignment, transparent letterboxing, and malformed preserveAspectRatio values. Existing drawing logic was retained; this increment adds conformance-focused tests rather than claiming full SVG image semantics. Tests are committed but have not been executed.

### L105 progress — feImage offset and clipping cases (2026-12-16)

Expanded regression coverage for offset primitive subregions, viewport clipping at right/bottom edges, clearing only the effective subregion, and empty/out-of-bounds regions. No production behavior was changed in this increment; the current clipping behavior is now covered by targeted tests. Tests have not been executed.

### L106 progress — objectBoundingBox feImage percentages (2026-12-16)

Added an end-to-end regression test for embedded SVG `feImage` using percentage primitive bounds in objectBoundingBox units. It checks the subregion's expected colored pixels and transparent exterior. No production code changed; test execution is pending.

### L107 progress — negative feImage subregions (2026-12-16)

Added `svgFilterPrimitiveRegion` regression cases for negative integer offsets, negative fractional edges, filter-region intersection, and negative viewport coordinates. This increment adds tests only; no implementation behavior is claimed to have changed. Execution is pending.

### L108 progress — fractional percentage bounds

Added a regression case for non-integer percentage `x/y/width/height` values in `userSpaceOnUse`, validating viewport-axis resolution and outward integer rounding. No renderer implementation changed in this increment; tests remain unexecuted.

### L109 progress — transformed objectBoundingBox regions

Added coverage for an object-relative `feImage` subregion transformed by non-uniform scale, skew, and translation. This is a direct geometry test; end-to-end transform combinations and rotation-specific cases remain follow-up work. Tests have not yet been executed.

### L110 progress — rotation and corner-bound validation

Corrected the prior combined-transform test's expected maximum bounds and added a quarter-turn rotation regression test. The cases now explicitly exercise all four transformed rectangle corners. Test execution is pending.


### L111 progress — feImage objectBoundingBox range semantics (2026-12-16)

Added an end-to-end public-render regression for primitiveUnits="objectBoundingBox" values outside the unit interval: negative x/y offsets and width/height greater than 100%. The test checks the resulting expanded image placement and clipping against the filter region. SVG 2 explicitly permits objectBoundingBox fractions below zero and above one.

Committed directly to main. Execution and independent renderer parity remain unverified. Next: combine out-of-range objectBoundingBox values with rotation/skew in a public-render fixture, then continue auditing primitive default-region propagation and cross-primitive interactions.


### L112 progress — transformed out-of-range primitive regions (2026-12-16)

Added a geometry-level regression for objectBoundingBox primitive regions with negative offsets and dimensions above 100%, composed with exact quarter-turn and skew target matrices. Expected device-space rectangles check the transformed expanded bounds. The test is committed directly to `main`; execution remains pending.

Next: add full public-Render pixel fixtures for rotated/skewed out-of-range feImage regions, then cover partial primitive-region defaults inherited from transformed input subregions. GitHub Actions failures remain non-blocking for development, but local test execution and renderer parity must be recorded separately.


### L113 progress — transformed primitive input defaults (2026-12-16)

Extended the transformed objectBoundingBox regression suite to cover partial primitive attributes. With only x specified, omitted y/width/height inherit an input subregion mapped back from device space through the target's quarter-turn transform and objectBoundingBox coordinates. The input region extends beyond the target box. The test is committed to `main`; execution remains pending.

Next: add public-Render pixel fixtures for transformed out-of-range feImage regions, then verify default propagation across named filter results and multi-primitive chains.


### L114 progress — rotated feImage public rendering (2026-12-16)

Added a full public-Render regression for an embedded SVG feImage with negative and greater-than-100% objectBoundingBox region values on a quarter-turn transformed target. Pixel assertions verify source-color placement and transparent clipping outside the expanded primitive region. Test is committed to `main`; execution and renderer parity remain pending.

Next: extend the public-render matrix to skew and non-uniform scale, then verify named result and multi-primitive region propagation.


### L115 progress — skewed feImage public rendering (2026-12-16)

Added a public-`Render` regression for out-of-range objectBoundingBox feImage coordinates on a skewed target. The test checks the two embedded source colors and transparent samples beyond the transformed primitive region. Test execution and independent-renderer comparison remain pending; the next geometry case is non-uniform scaling.


### L116 progress — non-uniform feImage public rendering (2026-12-16)

Added a public-`Render` regression for out-of-range objectBoundingBox feImage coordinates on a target scaled independently along x and y. The fixture checks both embedded source colors and transparent samples beyond the transformed primitive region. Test execution and independent-renderer comparison remain pending.

Next: move from isolated primitive-region transforms to filter graph semantics: named `result` propagation, subregion inheritance/redefinition, and chained multi-primitive bounds.


### L117 progress — named result redefinition (2026-12-16)

Added a public-`Render` regression that reuses one named result across two `feFlood` primitives with disjoint subregions, then consumes the name from `feColorMatrix`. It checks that only the latest definition's pixels and bounds survive. Test execution and independent-renderer comparison remain pending.

Next: validate that multi-input primitives resolve named result surfaces and their subregions consistently, then add chained region-propagation cases.


### L118 progress — multi-input region union

Added a public-`Render` regression for `feComposite` consuming two named results with disjoint primitive subregions. It verifies that the output region covers both inputs and does not leak pixels outside their union. Execution and reference-renderer comparison remain pending.

Next: cover the same region-union behavior for `feBlend`, then verify `feTile` uses the selected named result's own subregion as its tile source.


### L119/L120 progress — blend input union and tile source bounds

Added public-`Render` regressions for `feBlend` consuming two disjoint named input regions and for `feTile` repeating a specifically selected named result despite a later, unrelated result. The blend test checks union coverage; the tile test checks source-result selection. Both are committed on `main`; Go execution and reference-renderer comparison remain pending.

Next: validate `feMerge` region union and multi-step primitive-region propagation.


### L121/L122 progress — merge union and chained propagation

Added public-render regressions for `feMerge` with two disjoint named inputs and for a named subregion propagated through two single-input `feColorMatrix` stages before a final `feComposite`. Both verify the final region using pixel and transparency assertions. Test execution and independent-renderer comparison remain pending.

Next: cover the semantic distinction between an explicitly defined empty named result and an unresolved result name, then examine `feDisplacementMap` input-region handling.


### L123 progress — empty named result versus CURRENT fallback

Added a public-render regression that defines an empty named result, advances the current result to a distinct region, and then combines the empty result with another named input. The test asserts that the empty result contributes no region and does not fall back to CURRENT. Execution and independent-renderer comparison remain pending.

Next: inspect and test dual-input region propagation for `feDisplacementMap`, followed by mixed empty/non-empty input unions.


### L124 progress — displacement-map dual input bounds

Added direct tests for `feDisplacementMap` default-region resolution: disjoint named input regions must be unioned, and an empty defined input must not suppress a non-empty peer input. This isolates region calculation; an end-to-end displacement sampling fixture remains outstanding. Test execution and independent-renderer comparison remain pending.

Next: L125 targets mixed empty/non-empty inputs across multi-input filter primitives and adds observable public-render coverage where feasible.


### L125 progress — mixed empty and non-empty input regions

Added table-driven resolver coverage for `feBlend`, `feComposite`, `feDisplacementMap`, and `feMerge`, confirming that an empty named input does not erase a non-empty peer's region. Also covered unresolved-name fallback to `CURRENT`. The next step is an end-to-end displacement-map sampling fixture with deterministic pixel expectations; test execution and independent-renderer comparison remain pending.



### L126 progress — displacement-map zero-scale public rendering (2026-12-16)

Added a public-`Render` regression for named source/map inputs with `feDisplacementMap scale="0"`. It verifies source pixel preservation and transparent output outside the source result, providing an end-to-end baseline for displacement sampling. Execution and independent-renderer comparison remain pending.

Next: L127 targets controlled non-zero displacement offsets and channel-selector behavior with deterministic pixel expectations.



### L127 progress — signed displacement sampling and alpha selector (2026-12-16)

Added direct pixel tests for positive/negative red-channel displacement and alpha-channel selection, including transparent samples beyond source bounds. The tests isolate sampling direction from filter-region geometry. Execution and independent-renderer comparison remain pending.

Next: cover G/B selectors and partially transparent displacement-map pixels, then promote the deterministic case to public-render coverage.



### L127 follow-up — preserve displacement source color space (2026-12-16)

Corrected `feDisplacementMap` so `color-interpolation-filters="linearRGB"` converts only `in2`, not the displaced source `in`. Added a public-render regression for sRGB midpoint interpolation to prevent source-color conversion. Test execution and independent-renderer comparison remain pending.

Next: L128 expands R/G/B/A channel-selector and partial-alpha map coverage.



### L128 progress — displacement channel matrix and map alpha handling (2026-12-16)

Added coverage for all four channel selectors and partial-alpha unpremultiplication in the displacement map. The tests isolate channel selection from the orthogonal axis and sampling bounds. Execution and independent-renderer comparison remain pending.

Next: L129 adds end-to-end public-render coverage for non-zero displacement and partial-alpha maps.



### L129 progress — partial-alpha map public rendering (2026-12-16)

Added a public-`Render` regression proving partially transparent displacement-map colors are interpreted as unpremultiplied channel values, while the alpha selector remains the stored alpha value. Go execution and independent-renderer comparison remain pending.

Next: L130 expands end-to-end signed displacement and named input/result coverage.



### L130 progress — signed displacement with named inputs (2026-12-16)

Added end-to-end positive/negative displacement tests using explicitly named source and map results. Center-pixel assertions distinguish sampling direction and verify both named input references. Execution and independent-renderer comparison remain pending.

Next: L131 examines map subregion edges, transparent map samples, and vertical displacement.



### L131 progress — vertical alpha-channel displacement (2026-12-16)

Added a public-render regression for positive vertical displacement selected from the alpha channel while the horizontal channel remains neutral. The test checks the sampled source row rather than only the internal raster helper. Map-subregion clipping is still open; test execution and renderer comparison are pending.

Next: L132 targets displacement-map primitive subregion edges and transparent samples.



### L132 progress — displacement map subregion sampling (2026-12-16)

Added a public-render test with a one-column `feFlood` result region feeding a wider `feDisplacementMap`. The regression checks transparent map samples outside the map's primitive region, their zero-valued selected channels, and sampling outside the source image. No test execution or external renderer comparison is claimed.

Next: L133 covers the displacement primitive's own subregion, combined X/Y offsets, and fully transparent map pixels.


### L133 progress — displacement primitive region and transparent map pixels (2026-12-16)

Added two public-render tests. One verifies that a one-pixel `feDisplacementMap` primitive subregion clips output even when its inputs span the full filter region, while the selected R/G channels produce a diagonal positive offset. The other verifies that a fully transparent map pixel selected through R and A produces zero-valued channels and a negative diagonal offset. Test execution and independent-renderer comparison remain pending.

Next: L134 covers fractional diagonal displacement, half-pixel interpolation, transparent edges, and inputs with differing bounds/origins.


### L134 progress — fractional displacement interpolation (2026-12-16)

Added public-render tests for approximately half-pixel horizontal displacement. One asserts a 50/50 bilinear blend between adjacent opaque source colors; the other asserts that a fractional sample beyond the source edge blends the last opaque pixel with transparent space, reducing premultiplied color and alpha together. Test execution and independent-renderer comparison remain pending.

Next: L135 covers inputs with differing bounds/origins and mismatched source/map extents.


### L135 progress — independent displacement input bounds (2026-12-16)

Added helper-level tests for source and displacement-map images with non-zero, differing origins and extents. They verify absolute-coordinate map lookup, displaced source sampling, and transparent behavior outside each input's independent bounds. Inspection found no production-code change necessary. Test execution and external renderer comparison remain pending.

Next: L136 covers fractional diagonal offsets, four-neighbor interpolation, transparent corners, and exact channel rounding.


### L136 progress — diagonal fractional displacement (2026-12-16)

Added tests for simultaneous half-pixel X/Y displacement. They assert equal four-neighbor bilinear blending with exact 8-bit rounding, and one-quarter color/alpha contribution when the other three neighbors are outside the source bounds. Test execution and independent-renderer comparison remain pending.

Next: L137 investigates channel extraction and unpremultiplication precision for partially transparent displacement-map pixels, including 8-bit rounding boundaries.


### L137 progress — displacement channel precision (2026-12-16)

Added precision-focused tests and removed premature 8-bit rounding from RGB unpremultiplication in `displacementMapRGBA`. Recovered RGB values now remain float64 through displacement calculation; the A selector still uses the stored alpha value. This prevents low-alpha channel values such as 127.5 from being rounded to 128 before calculating the offset. Execution and conformance comparison remain pending.

Next: L138 audits map interpolation/color-interpolation precision and source sampling color-space behavior.


### L138 progress — displacement map channel color-space matrix (2026-12-16)

Added `TestDisplacementMapLinearRGBConvertsMapChannelsBeforeSelection` to the displacement precision test file. It verifies that an encoded mid-gray map channel remains near-neutral in sRGB but becomes a lower channel value in linearRGB before displacement calculation; opaque and half-alpha maps must produce equivalent RGB-channel displacement after unpremultiplication. The implementation path already converts only `in2`; this regression protects that behavior and the alpha boundary. Go execution and independent-renderer comparison remain pending.

Next: test fractional source sampling and output encoding under linearRGB, then review related filter sampling primitives for precision loss.


### L139 progress — displacement source color-space preservation (2026-12-16)

Added `filter_displacement_map_source_color_space_test.go`. It compares sRGB and linearRGB displacement maps that generate equivalent half-pixel offsets, and verifies that sampling an opaque red/blue source edge yields the same sRGB midpoint in both cases. This protects the SVG Filter Effects rule that color-interpolation-filters affects `in2` only; `in` remains premultiplied and in its existing color space. No production change was required by this audit.

Next: continue auditing bilinear source sampling at exact centers and fractional boundaries, with transparent neighbors and non-zero source origins. Test execution and independent-renderer comparison remain pending.


### L140 progress — bilinear sampling coordinate and edge precision (2026-12-16)

Added `filter_bilinear_sampling_precision_test.go` for exact pixel centers, adjacent float64 coordinates around a center, negative/non-zero source origins, and a half-pixel sample outside a source edge. The edge assertion verifies premultiplied color and alpha are reduced together by the transparent neighbor. No production change was needed.

Next: test transparent colored texels, rectangular/non-zero source bounds, and extreme finite sample coordinates for safe coordinate conversion and bounded memory access. Go execution and independent-renderer comparison remain pending.


### L141 progress — bilinear sampling coordinate guards (2026-12-16)

Added `filter_bilinear_sampling_bounds_test.go` for NaN, infinities, and extreme finite sample coordinates. The destination must be cleared to transparent black and no unsafe integer conversion or out-of-bounds access may occur. The production sampler already contains the required early guards; this test protects that contract.

Next: audit scale bounds and coordinate generation at the `feDisplacementMap` primitive boundary, including maximum accepted displacement and just-over-limit rejection. Test execution remains pending.


### L142 progress — displacement scale validation (2026-12-16)

Added `filter_displacement_map_scale_validation_test.go` for positive/negative accepted scale limits, just-over-limit and non-finite rejection, default scale zero, default A/A selectors, and invalid X/Y selector values. The tests protect both SVG defaults and the implementation's viewport-derived resource limit.

Next: exercise accepted extreme and negative scales through public rendering, including displacement direction and clipping, then move to the next Filter Effects primitive family. Test execution and independent-renderer comparison remain pending.


### L143 progress — displacement scale direction and clipping

Added `filter_displacement_map_scale_render_test.go` for positive/negative scale direction reversal and maximum accepted scale clipping. The tests are committed but not yet executed. The fixture repeats rows to isolate the X-axis displacement despite 8-bit map-channel quantization.

Next: close remaining displacement-map cases (zero scale, differing map/source bounds, transparent maps), then audit `feGaussianBlur` parsing, edge handling, and color-space behavior.


### L144 progress — displacement-map bounds and transparent-input closure

Extended `filter_displacement_map_bounds_test.go` for zero-scale identity, map/source extent mismatch, and fully transparent displacement maps. Combined with L143's positive/negative scale direction and maximum-scale clipping, the planned `feDisplacementMap` helper/parser audit is now covered by authored regressions. Execution and independent-renderer validation are still pending.

Next: L145 starts the `feGaussianBlur` conformance audit: deviation parsing/defaults, X/Y axis behavior, zero deviation, resource limits, normalized kernels, edge clipping, premultiplied alpha, color-interpolation-filters, and non-zero bounds.


### L145 progress — Gaussian blur parsing, kernel, and alpha baseline

Started the next Filter Effects family with `filter_gaussian_blur_conformance_test.go` and `filter_gaussian_blur_sampling_test.go`. Coverage now includes stdDeviation grammar/defaults and rejection cases, kernel normalization/symmetry/zero sigma, non-zero-origin identity, clipped support, and premultiplied-alpha invariants. Execution and independent-renderer comparison remain pending.

Next: audit Gaussian blur color interpolation and intermediate precision (sRGB versus linearRGB), then add two-axis and transparent-edge render comparisons.


### L146 progress — Gaussian blur color-space behavior

Added `filter_gaussian_blur_color_space_test.go` to compare a black/white edge blurred in sRGB versus linearRGB. It checks the expected brighter linear-light midpoint, neutral RGB channels, and unchanged opacity. The existing filter pipeline already performs the required color-space conversion around Gaussian convolution, so this phase adds regression coverage without an unnecessary production rewrite. Tests and browser-reference comparisons have not yet been run.

Next: L147 audits two-axis convolution precision and intermediate quantization; then cover transparent colored edges and public-render filter-region clipping.


### L147 progress — two-axis Gaussian precision

Added `filter_gaussian_blur_2d_precision_test.go` to compare anisotropic two-axis impulse output against the separable normalized kernel product across a non-zero-origin surface. The test allows a one-level byte quantization tolerance and checks premultiplied-channel invariants. No production changes are justified without executing the regression and comparing against an independent renderer; both checks remain pending.

Next: L148 transparent/semi-transparent edge cases; L149 public-render filter primitive subregion clipping.


### L148 progress — transparent Gaussian blur edges

Added `filter_gaussian_blur_transparent_edge_test.go` for semi-transparent red impulse behavior, no transparent-color fringes, and premultiplied channel bounds. A separate defensive fixture checks that zero-alpha storage cannot leak hidden RGB values; it is documented as hardening coverage for invalid storage, not normative SVG input. Tests remain unexecuted.

### L149 progress — public-render primitive clipping

Added `filter_gaussian_blur_primitive_region_render_test.go` using the public `Render` API. It constrains a blur primitive to a single-pixel subregion and checks that no output escapes that region. Tests and independent-renderer comparison remain pending.

Next: L150 filter-region/primitive-region interactions, fractional and negative bounds, then L151 deviation/resource-limit audit.


### L150 progress — fractional and negative primitive clipping

Added `filter_gaussian_blur_fractional_region_render_test.go`, covering negative/fractional user-space bounds and the floor/ceil rasterization clipped to the viewport via public `Render`.

### L151 progress — deviation resource boundary

Added `filter_gaussian_blur_deviation_limit_test.go`: the current implementation accepts sigma 64 and rejects larger per-axis values, including a large finite input. This 64 cap is an implementation resource guard, not a normative SVG limit. Execution is pending.

L148–L151 Gaussian edge, region, and resource-boundary fixtures are authored; none are reported as executed. Next L152 consolidates the conformance matrix and prioritizes the next filter primitive based on remaining normative gaps.


### L152 progress — Gaussian Blur conformance matrix

Consolidated the authored Gaussian Blur dimensions: deviation grammar, kernel invariants, sampling precision, alpha behavior, color interpolation, primitive subregions, and the implementation-only sigma cap. The matrix explicitly separates authored coverage from executed tests and reference-renderer comparisons; neither execution nor independent comparison is claimed.

Next: close the Gaussian filter-region × primitive-region intersection gap, then start L153 on `feConvolveMatrix` edgeMode, kernelUnitLength, and preserveAlpha interactions.


### L153 progress — Gaussian region intersection

Added `filter_gaussian_blur_filter_region_intersection_render_test.go` for partial overlap and disjoint filter-level/primitive-level regions through public `Render`. The effective area must be the intersection; tests remain unexecuted.

### L154 progress — convolution edgeMode × preserveAlpha

Added `filter_convolve_edge_mode_preserve_alpha_matrix_test.go` to cover `duplicate`, `wrap`, and `none` with `preserveAlpha=false/true`, asserting that preserveAlpha keeps source alpha while RGB convolution is unchanged. Execution pending.

Next: L155 public-render kernelUnitLength × edgeMode interactions, then L156 non-square kernels, explicit targets, and divisor behavior.


### L155 progress — fractional kernel spacing at edges

Added sampling-level and public-render fixtures for fractional `kernelUnitLength=1.5` with `duplicate`, `wrap`, and `none` edge behavior, including a negative non-zero image origin and viewport-boundary assertions. Execution pending.

### L156 progress — non-square convolution target/divisor

Added unit and public-render coverage for a 3×2 kernel with explicit target coordinates and divisor 1.5. Execution pending.

Next: L157 convolution input/resource-boundary audit; L158 preserveAlpha combinations with non-square kernels and explicit target/divisor.


### L157 progress — convolution parser and resource limits

Added boundary coverage for 9×9 and 9×8 kernels, order and coefficient limits, coefficient count, and extreme finite divisor/bias parsing. Current resource caps are recorded as implementation policy, not SVG normative limits. Tests are authored but not executed.

### L158 progress — preserveAlpha interaction matrix

Added a non-square 3×2 kernel case with explicit target coordinates, divisor 2, semi-transparent source pixels, and non-zero image bounds. The assertion distinguishes convolved RGB from preserved destination alpha. Execution pending.

Next: L159 convolution primitive/filter region intersection through public rendering; L160 primitive input/output chaining and next filter-family coverage.


### L159 progress — convolution primitive/filter clipping

Added public-render coverage for partial and disjoint intersections between explicit filter-level and convolution primitive-level regions. Identity convolution keeps the test focused on region clipping. Tests are authored, not executed.

### L160 progress — convolution named-result chain

Added a public-render case where a named `feConvolveMatrix` result is followed by an intervening flood, then explicitly consumed by a second convolution. The expected red output distinguishes the named result from the current blue result. Execution pending.

Next: L161 cross-primitive audit of input defaults, `in`/`in2`, named result redefinition, and empty subregions; then address remaining filter primitive coverage.


### L161 progress — duplicate filter result names resolve to the closest preceding primitive (2026-12-16)

Added `filter_result_redefinition_render_test.go`. The public-`Render` fixture assigns the same `result` name to two different primitives, retains an earlier output under a second name, then combines the latest duplicate-name result with that earlier alias. The expected cyan pixel proves both rules simultaneously: lookup selects the closest preceding primitive for a repeated result name, while a separately named earlier result remains reusable after the name is redefined.

Normative basis: Filter Effects defines repeated result names as legal; a reference resolves to the closest preceding processing node with that result. Forward references remain invalid/unresolved and are handled by the renderer's documented fallback policy. Source review found the sequential result map already implements closest-preceding resolution, so this slice adds a public regression rather than changing production code. Test execution and independent-renderer comparison remain pending.

Next L162: audit single-input primitives' treatment of irrelevant `in2`, omitted `in` defaults, and unresolved/forward references across representative primitive families. L163: cover explicitly named empty result subregions end-to-end, ensuring downstream primitives do not widen them to the current input region.


### L161 audit correction — repeated result names already covered

A repository-history audit found that L89 already added end-to-end coverage for duplicate `result` names selecting the closest preceding definition. The extra L161 test initially drafted for that same behavior was therefore removed rather than retaining duplicate coverage. No new conformance claim is based on that removed fixture. L161 is treated as an audit checkpoint; subsequent work moves to a distinct uncovered input-region contract.

### L162 progress — single-input primitives ignore irrelevant in2

Added `filter_primitive_input_region_in2_test.go`. The helper-level regression gives a single-input `feOffset` a narrow named `in` region plus an irrelevant `in2="SourceGraphic"`; the resolved region must remain narrow. A two-input `feBlend` control verifies that both declared input regions are still unioned. Source inspection confirms the resolver distinguishes actual two-input primitives from single-input primitives. Tests are authored, not executed; no production change was necessary.

Next L163: public-render coverage for an explicitly named empty result passed to a downstream single-input primitive, including a distracting irrelevant `in2`, to prove the empty region remains empty end-to-end. Then resume the remaining per-primitive Filter Effects audit.


### L163 progress — empty named input remains empty through single-input rendering

Added `filter_single_input_empty_region_in2_render_test.go` using public `Render`. The filter first publishes an empty named `feFlood` region, advances the implicit current result to a separate non-empty blue region, and then feeds the empty name to `feOffset` while setting irrelevant `in2="SourceGraphic"`. Every output pixel must remain transparent. This checks pixel-input selection and primitive-region derivation together, rather than only testing the helper. Execution and independent-renderer comparison remain pending.

Next L164: compare omitted `in`, unresolved names, and forward references across representative single-input primitives, confirming both raster fallback and region fallback remain aligned. Then proceed to remaining Filter Effects primitive contracts.


### L164 progress — single-input omitted, unresolved, and forward-reference equivalence

Added `filter_single_input_missing_forward_reference_render_test.go`. Three public-`Render` fixtures compare a single-input `feOffset` with omitted `in`, an unresolved result name, and a forward reference whose result is defined only by a later primitive. Each offset output is retained under a separate name before the later definition changes the current result; a final primitive consumes that snapshot. Pixel buffers must match the omitted-input baseline, checking runtime lookup and named-result retention together. Execution and independent-renderer comparison remain pending.

Next L165: audit whether every supported single-input primitive shares this fallback consistently, then select the next uncovered normative Filter Effects contract rather than adding duplicate input-resolution fixtures.


### L165 progress — single-input primitive region classification matrix

Audited the renderer's supported filter dispatch against `filterPrimitiveInputRegion`. Added `filter_single_input_primitive_region_matrix_test.go` to cover the nine supported single-input families (`feGaussianBlur`, `feColorMatrix`, `feComponentTransfer`, `feConvolveMatrix`, `feMorphology`, `feOffset`, `feDropShadow`, `feDiffuseLighting`, and `feSpecularLighting`). Each family is checked both for ignoring an irrelevant `in2="SourceGraphic"` when a narrow named `in` is supplied and for defaulting an omitted `in` to CURRENT. The two-input classification remains separately guarded by the existing `feBlend` region-union control.

This is an audit/regression increment; source inspection found the existing resolver already classifies these primitives as single-input, so no production change was justified. Tests are committed but not executed; independent renderer comparison remains outstanding.

Next L166: extend the same region-model matrix to input-independent primitives (`feFlood`, `feImage`, `feTurbulence`, `feTile`) and dual-input primitives (`feBlend`, `feComposite`, `feDisplacementMap`), including omitted/explicit input combinations. Then select the next normative Filter Effects gap based on any mismatch found.


### L166 progress — input-independent and dual-input region family matrix

Added `filter_primitive_region_family_matrix_test.go`. Input-independent `feFlood`, `feImage`, `feTurbulence`, and `feTile` are asserted to use the complete filter region even when `in` and `in2` attributes are present. The dual-input families `feBlend`, `feComposite`, and `feDisplacementMap` are each checked for both explicit inputs, either omitted input independently, and both omitted (CURRENT/CURRENT). Expected rectangles are constructed from the input subregions and remain within the filter region.

Source inspection confirms the resolver's primitive-family split matches these expectations; this increment adds regression protection without changing production code. Test execution and independent renderer comparison remain pending.

Next L167: inspect `feMerge` region aggregation against its actual child-node input list, including empty merge-node references, omitted node inputs, unresolved/forward references, and descriptive/animation children that are ignored by static rendering. Add a compact matrix of region tests before choosing the next protocol gap.


### L167 progress — feMerge child-input region aggregation

Added `filter_merge_input_region_matrix_test.go` to pin `feMerge`'s region aggregation to its `feMergeNode` children, not attributes on the parent or unrelated descriptive children. Cases cover union of two named inputs, omitted node input falling back to CURRENT, unresolved/forward node references falling back to CURRENT, a defined empty named result remaining empty, and union of an empty result with a non-empty node. A `title` child is deliberately interleaved to ensure it does not contribute an input region.

This increment adds helper-level regression coverage; Go execution and independent-renderer comparison remain pending. The next step is a public-`Render` oracle for merge-node region aggregation and empty-input behavior, followed by an audit of the next Filter Effects primitive contract.


### L168 progress — public-render feMerge empty-node region oracle

Added `filter_merge_empty_named_node_region_render_test.go`. The fixture publishes an explicitly empty named flood result, publishes a separate non-empty blue result, then merges both named inputs. Pixel assertions require transparency outside the non-empty node's bounds and opaque blue inside. This exercises `feMergeNode` lookup, empty-region preservation, union bounds, and actual merge compositing through public `Render`; it complements the earlier disjoint non-empty merge-region test without duplicating it.

Status: committed regression test; execution and independent renderer comparison remain pending.

Next L169: audit filter primitive subregion defaults against the normative rules for primitives with multiple input surfaces and explicit x/y/width/height overrides, prioritizing blur, convolution, morphology, and displacement map where output may extend beyond input bounds. Add boundary-focused public-render tests where the current renderer's region clipping is most likely to diverge.


### L169 progress — explicit primitive subregion overrides and zero-area disablement

Normative audit against Filter Effects Module Level 1 §9.4 confirms that the filter region hard-clips primitive inputs, while each primitive subregion hard-clips its result; omitted x/y/width/height components default from the union of referenced input subregions, except the standard-input/no-input and feTile special cases. A blur may spread beyond its input but cannot escape its own primitive subregion.

Added `filter_primitive_subregion_override_render_test.go` with two public-`Render` checks. The first sets only `x` and `width` on an input-independent `feFlood`, verifying the omitted y/height retain the full default region while output is clipped to the explicit vertical strip. The second gives `feFlood` a zero width and verifies the disabled primitive produces no visible output. These tests cover independent-axis defaults and the normative non-positive extent behavior without changing production code.

Status: committed; Go execution and independent browser comparison remain pending.

Next L170: exercise a spatial primitive whose natural output extends beyond its input (Gaussian blur) while an explicit primitive subregion clips that spread. Check both the blur's expected interior contribution and strict transparency outside the subregion. Then audit convolution and morphology boundary handling.


### L170 progress — Gaussian blur spread is clipped by primitive subregion

Added `filter_gaussian_blur_primitive_subregion_render_test.go`. A narrow SourceGraphic stripe is blurred with a nonzero standard deviation while the primitive subregion is restricted to a separate two-pixel-wide strip. The public-`Render` assertions require some blur contribution inside that strip and strict transparency everywhere outside it, checking both that the blur actually spreads and that its result cannot escape the primitive hard clip.

This is a regression-only increment; no production change was justified. Test execution and independent browser comparison remain pending.

Next L171: inspect `feConvolveMatrix` edge modes and target offsets at primitive-subregion boundaries, including the rule that input sampling is clipped by the filter region while output is clipped by the primitive subregion. Add public-render cases for edgeMode=none/duplicate/wrap and a non-central target cell.


### L171 progress — feConvolveMatrix edge sampling and target-cell semantics

Source audit of `convolveMatrixRGBA` and its unit-length variant confirmed that edge handling is performed against the input surface bounds: `none` contributes transparent/zero samples outside, `duplicate` clamps to the nearest edge pixel, and `wrap` samples from the opposite edge. The kernel target cell determines the sample origin independently of the output primitive subregion; final result clipping is applied after convolution.

Added `filter_convolve_matrix_edge_mode_test.go`. The left-edge matrix checks all three edge modes using distinct red/blue source pixels and a non-central target cell. A second test verifies that `targetX=0` selects the specified kernel cell rather than implicitly centering it. This is helper-level regression coverage; existing public-render subregion tests cover result clipping separately. No production change was warranted by source inspection.

Status: committed; Go execution and independent browser comparison remain pending.

Next L172: add public-`Render` coverage for convolution where the kernel samples across a filter-region edge but the result is clipped by an explicit primitive subregion; then inspect morphology's neighborhood sampling and primitive-result clipping at the same boundary.


### L172 progress — convolution result hard-clipped to primitive subregion

Added `filter_convolve_matrix_primitive_subregion_render_test.go`. The public-`Render` fixture runs a two-cell convolution over SourceGraphic while constraining the primitive result to a one-pixel-wide strip. It verifies that convolution output is visible inside the strip and fully transparent outside, combining kernel sampling with the primitive result clip. No production change was made.

### L173–L174 progress — morphology neighborhood behavior at image edges

Added `filter_morphology_edge_behavior_test.go`. Horizontal and vertical scanline cases verify the implementation's finite-surface neighborhood behavior: dilation takes the maximum of available samples at an edge, while erosion treats a kernel extending beyond the input surface as transparent black. The fixture checks all RGBA channels on a fully opaque source, including both image boundaries and interior pixels.

This is a behavior-focused regression increment based on the morphology neighborhood definition and premultiplied component-wise extrema. It does not claim that finite-surface edge behavior exhausts all SVG infinite-extent input semantics (for example FillPaint and periodic feTile inputs). No production change was justified by this source audit.

Status for L172–L174: committed; Go execution and independent browser comparison remain pending.

Next L175: add displacement-map boundary tests for displaced source samples outside the input surface and map pixels outside the map surface. Then audit fractional offsets and channel unpremultiplication around low alpha.


### L175 progress — feDisplacementMap source/map boundary sampling

Added `filter_displacement_map_boundary_test.go`. The first case uses a positive horizontal displacement to move source pixels across the output surface and verifies that samples beyond the source surface become transparent. The second gives the displacement-map surface a smaller extent than the destination; missing map pixels are treated as transparent black channel values, and the resulting displaced source lookup is checked for transparency.

The implementation audit confirms that map-channel values are read only inside map bounds, absent map pixels default to zero, and source sampling is performed by the bilinear sampler which clears output before rejecting coordinates outside the source surface. No production change was made.

Status: committed; Go execution and independent browser comparison remain pending.

Next L176: test fractional displacement interpolation and low-alpha map channel unpremultiplication, then add combined filter/primitive region cases to validate map/source input bounds and output clipping together.


### L176 progress — fractional displacement and low-alpha map channels

Added `filter_displacement_map_interpolation_test.go`. The fractional-offset case verifies that a half-pixel displacement produces a bilinear blend of adjacent source colors. The low-alpha case supplies premultiplied map channels whose unpremultiplied values are neutral 0.5, then checks that displacement leaves the source effectively unchanged; this guards against computing channel selectors directly from premultiplied bytes.

The production helper already retains fractional coordinates and unpremultiplies RGB map channels before displacement math, so this increment adds regression coverage without a production change.

Status: L172–L176 tests and docs committed; execution and independent browser comparison remain pending.

Next L177: combine displacement-map input boundaries with explicit primitive output clipping through public Render. Then expand morphology cases for alpha-only SourceAlpha and infinite-extent/periodic input handling where supported.


### L177 progress — displacement map output clipping

Added `filter_displacement_map_primitive_subregion_render_test.go`. The public-`Render` fixture applies `feDisplacementMap` to SourceGraphic and constrains the primitive subregion to a narrow rectangle. It asserts that the primitive produces visible content inside the rectangle and that every pixel outside remains transparent, combining displacement sampling with the final primitive-result clip.

### L178 progress — morphology on SourceAlpha

Repository audit found an existing public-`Render` regression test in `filter_morphology_source_alpha_test.go`. It dilates SourceAlpha and verifies that the expanded result remains black with the expected alpha coverage, rather than leaking the original painted RGB channels. This existing test is reused rather than duplicated.

### L179 progress — periodic feTile input region

Extended `filter_tile_input_region_test.go` with pixel-level checks for periodic repetition of a named/non-origin input subregion and for clearing the destination when the resolved tile input region is empty. Sentinel pixels outside the selected tile region ensure that unrelated source pixels do not leak into the repeated pattern.

Status L177–L179: committed; Go execution and independent browser comparison remain pending. The morphology SourceAlpha test was pre-existing and is recorded as audited/reused, not newly authored in this increment.

Next L180: combine multiple primitives with distinct named results and non-identical subregions, then verify each consumer's resolved input region and the final filter-region clip. Follow with a filter conformance gap inventory rather than treating these focused tests as complete protocol coverage.


### L180 progress — multi-primitive named-result region propagation

Added `filter_named_result_distinct_subregions_render_test.go`. Two `feFlood` primitives emit separately named results in disjoint explicit subregions; a downstream `feMerge` consumes both names. Public-`Render` assertions verify that each named result retains its own spatial extent, both are composited, and the gap and surrounding filter area remain transparent. This complements the earlier empty-result merge tests with two non-empty, disjoint named regions.

Status L177–L180: committed; Go execution and independent browser comparison remain pending.

Next L181: create a focused Filter Effects conformance gap inventory from the implementation dispatch and tests: classify each primitive's syntax/attributes, input resolution, subregion behavior, color-interpolation, error handling, and rendering semantics. Prioritize untested normative behavior rather than adding repetitive fixtures.


### L181 — Filter Effects conformance gap inventory (2026-12-16)

Created [FILTER_EFFECTS_GAP_MATRIX.md](FILTER_EFFECTS_GAP_MATRIX.md), a primitive-by-primitive inventory covering the implemented Filter Effects set and cross-cutting contracts. It separates authored tests from verified conformance, identifies open areas for feBlend, feColorMatrix, feComponentTransfer, feComposite, feConvolveMatrix, lighting, feDisplacementMap, feDropShadow, feFlood, feGaussianBlur, feImage, feMerge, feMorphology, feOffset, feTile, and feTurbulence, and records the distinct SVG 1.1 background-input compatibility slice.

The matrix deliberately does not publish a percentage: the normative denominator/profile, unsupported-feature policy, executed Go evidence, and independent-renderer comparisons are not yet complete.

Next L182: start with the highest-risk cross-cutting gap: build a per-primitive color-interpolation-filters matrix, identifying which primitives convert inputs, which convert outputs, and how multi-input primitives treat each input. Add focused tests only where the current test inventory leaves a real gap.


### L182 — color-interpolation-filters applicability audit: feOffset (2026-12-16)

Normative reference: Filter Effects Module Level 1 §10 states that color-interpolation-filters does not affect feOffset, feImage, feTile, or feFlood. See https://www.w3.org/TR/filter-effects-1/#ColorInterpolationFiltersProperty and the current draft https://drafts.csswg.org/filter-effects/#ColorInterpolationFiltersProperty.

Source inspection found a concrete feOffset deviation: fractional offsets converted the input to linearRGB before bilinear sampling and converted the result back. This incorrectly made a geometric offset depend on color-interpolation-filters. Updated the feOffset branch to retain direct channel-space sampling, while keeping attribute validation. Added `filter_offset_ignores_color_interpolation_test.go`, a public-`Render` regression requiring byte-identical output for fractional feOffset under explicit sRGB and linearRGB.

This is a source-level correction backed by a new test, not yet verified by execution or independent renderer comparison. feImage, feTile, and feFlood were also checked in the dispatch: no color-space conversion is performed in their execution branches.

Next L183: build the per-primitive applicability matrix for color-sensitive operations, with particular attention to feDisplacementMap (only in2), multi-input operations (each input independently), and primitives whose output is generated in the selected interpolation space.


### L183 — per-primitive color-interpolation-filters applicability matrix (2026-12-16)

Created [FILTER_COLOR_SPACE_MATRIX.md](FILTER_COLOR_SPACE_MATRIX.md). The matrix distinguishes primitives that convert one or more inputs and convert their outputs back, primitives that generate output in the selected space, and explicit no-effect exceptions. It records the critical feDisplacementMap rule (only in2 is affected) and the per-node conversion requirement for feMerge.

The matrix is based on source inspection and Filter Effects Module Level 1 §10. It does not claim complete pixel-level conformance: explicit displacement-map input-isolation and feMerge partial-alpha cases remain planned, and tests have not been executed.

Next L184: add focused public-render cases for the feDisplacementMap in2-only rule and feMerge per-input color-space handling; audit feDropShadow and both lighting primitives against independent pixel calculations.


### L184 — feDisplacementMap in2-only color-space regression (2026-12-16)

Audited the execution path: for linearRGB, the implementation allocates a converted copy of in2, leaves in1 untouched, and passes both to displacement sampling. Added `filter_displacement_map_color_space_test.go`, a public-`Render` comparison using a mid-gray named feFlood map under sRGB and linearRGB. The differing displacement output exercises the map channel conversion. Test execution and independent renderer comparison pending.

### L185 — feMerge per-input color-space regression (2026-12-16)

Added `filter_merge_color_space_inputs_test.go`. Two overlapping translucent named feFlood results are consumed by separate feMergeNode elements. The public-`Render` test compares sRGB and linearRGB output to exercise conversion of each node input before ordered compositing. Test execution and independent renderer comparison pending.

### L186 — feDropShadow source/shadow color-space regression (2026-12-16)

Added `filter_drop_shadow_color_space_test.go`. The fixture combines a colored source with a translucent colored shadow and compares public-`Render` output under sRGB and linearRGB. Source inspection confirms the implementation converts the generated shadow and source independently before compositing, then converts the result back. Test execution and independent renderer comparison pending.

Next L187: build focused lighting color-space acceptance for feDiffuseLighting and feSpecularLighting using deterministic height maps and light parameters; distinguish lighting equation behavior from output color conversion. L188: complete explicit no-effect exception checks and publish the updated cross-primitive matrix.


### L187 — lighting color-space pixel coverage (2026-12-16)

Audited both lighting renderers: lighting-color RGB is decoded to linear values when selected, the diffuse/specular lighting equations operate on those values, and the generated color is encoded for renderer storage. Height-derived surface normals and light geometry are calculated from alpha/coordinates, not from source RGB. Strengthened `filter_lighting_color_interpolation_pipeline_test.go` with non-gray `#804020` public-Render fixtures for both feDiffuseLighting and feSpecularLighting. The assertions preserve channel ordering and separately check diffuse opacity and specular premultiplied-alpha semantics.

Status: tests authored; not executed; independent renderer comparison pending.

### L188 — no-effect color-interpolation exceptions (2026-12-16)

Added `filter_color_interpolation_no_effect_exceptions_test.go` with public-Render sRGB/linearRGB byte-equality cases for feFlood, feImage (same-document fragment), and feTile. L182 already adds the equivalent feOffset regression. This guards against applying a generic conversion wrapper to primitives that the specification explicitly exempts.

Status: tests authored; not executed; independent renderer comparison pending.

Next L189: audit color-space conversion boundaries and temporary surface ownership across every primitive; L190: reconcile the matrix against Filter Effects §10 and publish a measured coverage status without treating unexecuted tests as passing.


### L189 — color-space conversion boundary and scratch-lifecycle audit (2026-12-16)

Audited the per-primitive conversion branches in `filter.go` and the diffuse/specular lighting renderers. Single-input operations use separate converted surfaces and convert results back; multi-input operations convert each participating input; feMerge reuses scratch storage per node; displacement converts in2 only; drop shadow converts source and generated shadow for composition; lighting-color conversion is isolated from alpha-derived height/normal calculations. The four normative no-effect primitives have no selected-space conversion in their execution branches.

Found and fixed one resource-lifecycle defect during the audit: feMerge now releases its output surface if allocation of the linearRGB per-node scratch surface fails. This is a source-level cleanup fix; allocation-failure execution, focused Go tests, and independent renderer comparison remain outstanding.

Next L190: reconcile the applicability matrix with Filter Effects §10, remove stale acceptance bullets, and publish only evidence-backed status.


### L190 — Filter Effects §10 matrix reconciliation (2026-12-16)

Reconciled `docs/FILTER_COLOR_SPACE_MATRIX.md` against Filter Effects Module Level 1 §10 and the primitive-specific rules. Removed stale acceptance bullets that requested tests already authored in L184–L188. The matrix now separates source-audited behavior from authored-but-unexecuted regressions and records remaining gaps for mode/type boundary coverage and independent renderer comparisons.

No protocol coverage percentage is claimed: the full SVG conformance denominator is not yet established and the new tests have not been executed. Status labels are source-audited, authored, executed, and reference-verified; the new regressions currently reach authored only.

Next L191: focus on the highest-risk uncovered filter branches—feBlend blend modes, feComposite Porter-Duff/arithmetic operators, and feColorMatrix/feComponentTransfer transfer boundaries—adding small public-Render cases with independent expected pixels. Keep the CI issue deferred as requested.


### L191 — feBlend all-mode public-Render pixel matrix (2026-12-16)

Audited existing coverage: all 16 modes already had formula-level or acceptance tests, with additional separable/non-separable equation tests, alpha bounds, no-composite paths, color-space selection, and input/region cases. The remaining weakness was that the full mode list lacked a single public-`Render` expected-pixel oracle; many existing end-to-end cases only asserted successful rendering.

Added `filter_blend_public_render_pixel_matrix_test.go`. It renders each of the 16 modes with named opaque source/backdrop results in sRGB and checks fixed expected RGBA values derived from the W3C blend equations. This exercises SVG parsing, input/result resolution, primitive dispatch, blend/composite execution, and final output in one test.

Status: authored and committed; not executed; independent renderer comparison pending. No feBlend conformance claim is promoted to verified.

Next L192: add public-Render expected-pixel coverage for every feComposite operator (over, in, out, atop, xor, lighter, arithmetic), including translucent overlap, disjoint regions, and arithmetic coefficients. Continue directly on main and leave unrelated CI failures deferred.


### L192 — feComposite all-operator public-Render pixel matrix (2026-12-16)

Added `filter_composite_public_render_pixel_matrix_test.go`. It renders all six Porter-Duff operators (over, in, out, atop, xor, lighter) plus arithmetic through the public API using two half-transparent named flood inputs. Fixed RGBA expectations cover Porter-Duff factors and a nontrivial arithmetic combination of k1–k4. Existing focused tests cover transparent/opaque boundaries, disjoint inputs, channel clamping, and arithmetic constants.

Status: authored and committed; not executed; independent renderer comparison pending.

Next L193: add public-Render pixel cases for feColorMatrix values, saturate, hueRotate, and luminanceToAlpha, including alpha behavior and matrix value-list grammar. Keep the existing SVG 1.1/SVG 2 distinction explicit where features differ.



### L193 — feColorMatrix all-type public-Render pixel matrix (2026-12-16)

Added `filter_color_matrix_public_render_pixel_matrix_test.go`. The public API now has fixed-pixel fixtures for `matrix`, `saturate`, `hueRotate`, and `luminanceToAlpha`, plus an alpha-matrix fixture checking RGB re-premultiplication. The matrix fixture uses comma and whitespace separators; the existing number-list tests continue to cover malformed grammar and type-specific value counts. No production behavior change was justified by this test-authoring slice.

Status: authored and committed; not executed; independent renderer comparison pending. This does not establish feColorMatrix conformance acceptance.

Next L194: add fixed public-Render pixel oracles for feComponentTransfer identity, table, discrete, linear, and gamma functions, including channel-specific functions, boundary values, and alpha premultiplication. Then update the primitive gap matrix and continue the Filter Effects audit. Keep GitHub CI runner failures deferred as requested.



### L194 — feComponentTransfer all-function public-Render pixel matrix (2026-12-16)

Added `filter_component_transfer_public_render_pixel_matrix_test.go`. The public API now has fixed sRGB pixel cases for identity, table, discrete, linear, and gamma transfer functions, plus an alpha-transfer case that checks RGB re-premultiplication. Existing conformance tests retain responsibility for detailed table endpoints, discrete bins, malformed/empty values, duplicate channels, clamping, and near-transparent inputs.

Status: authored and committed; not executed; independent renderer comparison pending. No feComponentTransfer conformance acceptance is claimed.

Next L195: audit feColorMatrix and feComponentTransfer interactions across color-interpolation-filters, named-result chains, transparent/partial-alpha inputs, and primitive subregions. Add targeted public-Render regressions only for source-audited gaps, then reconcile the primitive matrix. Continue to defer unrelated GitHub CI runner errors.



### L195 — feColorMatrix / feComponentTransfer named-chain subregion intersection (2026-12-16)

Reviewed existing tests before extending coverage: the linearRGB color-matrix chain tests already exercise named-result conversion; component-transfer integration covers all four channel functions; and generic primitive-subregion tests cover clipping. Added `filter_color_matrix_component_transfer_subregion_render_test.go` for the missing combined case. The first primitive writes a named color-matrix result within an explicit subregion; the second consumes that result through feComponentTransfer with a different overlapping subregion. A fixed public-Render oracle checks the single-pixel intersection and requires transparent output everywhere else, under linearRGB.

Status: authored and committed; not executed; independent renderer comparison pending. Existing tests and this new case together improve cross-primitive coverage but do not establish complete Filter Effects conformance.

Next L196: audit feConvolveMatrix against the normative kernel algorithm, preserveAlpha, targetX/targetY, divisor/bias defaults, edge modes, and kernelUnitLength. Add missing public-Render expected-pixel cases only after reconciling existing tests. Continue directly on main; unrelated GitHub CI failures remain deferred.



### L196 — feConvolveMatrix 2D edge-mode public-Render matrix (2026-12-16)

Reviewed the existing convolve suite: defaults, order/kernel grammar, target bounds, divisor/bias, preserveAlpha, non-square kernels, all three edge modes, fractional kernelUnitLength, named-result chains, and primitive subregions already have focused tests. Direct-function tests also cover two-axis wrap with non-zero image bounds. Added `filter_convolve_2d_edge_modes_public_render_test.go` to close the end-to-end gap: a 2×2 four-color image and a 2D kernel sample across both boundaries, with fixed expected pixels for duplicate, wrap, and none.

Status: authored and committed; not executed; independent renderer comparison pending. This adds public-pipeline coverage but does not establish complete feConvolveMatrix conformance.

Next L197: audit feMorphology operator/default/radius semantics, fractional and zero radii, channel/alpha processing, edge behavior, and primitive-subregion clipping; add missing public-Render expected-pixel cases only where the current suite lacks normative evidence. Continue directly on main and defer unrelated GitHub CI failures.



### L197 — feMorphology explicit primitive-subregion public-Render regression (2026-12-16)

Reviewed the morphology test inventory: default operator, independent radii, 2D rendering, transparent gaps, SourceAlpha, edge behavior, reference comparisons, color-space handling, and scratch allocation failure already have focused coverage. Added `filter_morphology_primitive_subregion_render_test.go` for the missing case where dilation expands the source but an explicit 1×1 primitive subregion must clip the result back to that region. The fixed public-Render oracle checks the single allowed pixel and transparency outside it.

Status: authored and committed; not executed; independent renderer comparison pending.

Next L198: audit feTurbulence seed, stitchTiles, fractalNoise/turbulence, octave accumulation, baseFrequency, tile seams, and selected color-space semantics against Filter Effects. Add missing deterministic public-Render pixel cases. Keep GitHub CI runner failures deferred.



### L198 — feTurbulence ninth-octave support (2026-12-16)

Compared implementation limits with Filter Effects Level 1 §9.21. The spec notes that a UA may clamp numOctaves to 9 for 8-bit-per-channel output; the code previously rejected values above 8 and had only eight octave slots. Updated `filter.go` to accept and process nine octaves, and added `filter_turbulence_nine_octaves_render_test.go` for parser acceptance, public-Render output difference from eight octaves, and deterministic repeat rendering.

Status: source and tests committed; not executed; independent renderer comparison pending.

Next L199: audit baseFrequency and seed numeric ranges. Replace undocumented hard rejections only where safe deterministic processing can be guaranteed, with explicit resource guards distinct from protocol parsing. Add overflow/boundary tests and public-Render fixtures. Continue deferring unrelated GitHub CI failures.



### L199 — feTurbulence numeric-domain compatibility (2026-12-16)

The normative attribute definitions do not specify the previous hard upper bounds of 4 for baseFrequency or 1e9 for absolute seed. Updated `filter.go` to accept finite positive frequencies above 4 when their maximum coordinate across the primitive bounds and octave count remains representable by the lattice lookup. Added a bounds-/octave-aware overflow guard instead of a fixed protocol-level cap. Added safe seed normalization that truncates toward zero, clamps large positive seeds at the PRNG modulus ceiling, and normalizes large negative seeds using the modulus remainder before int64 conversion.

Added `filter_turbulence_numeric_domain_test.go` and `filter_turbulence_numeric_domain_render_test.go` for parser boundaries, huge finite seeds, coordinate overflow rejection, and public-Render behavior.

Status: source and tests committed; not executed; independent renderer comparison pending.

Next L200: verify feTurbulence omitted-attribute defaults and parsed stitchTiles behavior through public Render, including a non-square primitive subregion with a non-zero origin. Then proceed to SVG 1.1 compatibility and remaining Filter Effects coverage. Keep GitHub CI runner failures deferred.



### L200 — feTurbulence defaults and parsed stitchTiles integration

Added `filter_turbulence_defaults_stitch_render_test.go`. Public-Render tests compare omitted attributes with the SVG initial values (baseFrequency 0, numOctaves 1, seed 0, type turbulence, stitchTiles noStitch), and exercise stitchTiles through the actual filter parser using a non-square, non-origin primitive region. The stitched result must be deterministic, differ from noStitch for non-integral frequencies, and remain transparent outside the primitive region.

Status: authored and committed; not executed; independent renderer comparison pending.

Next L201: independently audit the turbulence random generator initialization and shuffle, four channel gradient tables, Perlin interpolation, octave sum, alpha premultiplication, and color-interpolation-filters against the SVG 1.1 / Filter Effects reference algorithm. Prioritize independent reference vectors rather than expected values copied from current implementation output.



### L201 — independent W3C turbulence algorithm oracle

Reviewed the production feTurbulence algorithm against the C reference in Filter Effects Level 1 §9.21. Added `filter_turbulence_w3c_reference_test.go`, which separately implements the Park–Miller generator with direct multiplication/modulus, reconstructs the four channel gradient tables and shared permutation, and computes reference Perlin noise. It compares the complete extended tables and multiple samples for all four channels across five seeds. Source review found no production divergence in PRNG sequence, channel order, shuffle, or interpolation, so this slice adds an independent test oracle rather than speculative production changes.

Status: test committed; not executed; browser/reference-renderer comparison pending.

Next L202: independent stitched sampling and octave accumulation reference checks, including non-zero origins, adjusted frequencies, wrap thresholds, and final premultiplied RGBA mapping.



### L202 — independent stitchTiles reference checks

Extended `filter_turbulence_w3c_reference_test.go` to independently calculate nearest-relative base-frequency adjustment, stitch lattice wrapping, and octave-by-octave wrap recurrence. The test compares four channels over five octaves using a non-square tile, non-zero origin, and non-integral axis frequencies.

Status: test committed; not executed; final RGBA/browser comparison pending.

Next L203: independent octave accumulation and final output mapping for turbulence/fractalNoise, including alpha and premultiplied RGBA storage, plus public-Render color-space checks.



### L203 — independent final feTurbulence output oracle

Added `filter_turbulence_output_reference_test.go`. It independently accumulates five octaves for four channels using the W3C reference noise function, applies turbulence/fractalNoise mapping, 8-bit clamping and rounding, and RGB premultiplication by generated alpha. It compares every output pixel for both types on a non-origin image rectangle. Existing public-Render tests already cover color-interpolation-filters defaults, explicit modes, inheritance and overrides; this slice adds exact independent validation of the generated RGBA surface before subsequent filter-pipeline color-space handling.

Status: test committed; not executed; independent browser/reference-renderer comparison pending.

Next L204: add fixed-pixel public-Render fixtures for both noise types and partial alpha in sRGB/linearRGB. Derive expectations from the independent oracle and inspect the filter color-space pipeline for duplicate or missing conversion and premultiplication errors.



### L204 — feTurbulence linearRGB/partial-alpha conversion oracle

Added `filter_turbulence_colorspace_reference_test.go`. Both turbulence and fractalNoise outputs are checked against the independent W3C pixel oracle, then the production linear-to-sRGB surface conversion is compared pixel by pixel with a separately implemented transfer curve and premultiplied-alpha calculation. Generated alpha is preserved, and partial-alpha pixels are included. Existing public Render tests cover sRGB/linearRGB selection, defaults and inheritance.

Status: test committed; not executed; independent browser/reference-renderer comparison pending.

Next L205: independent public-Render output checks with primitive subregion clipping and final compositing; only change production code if a reproducible mismatch is found.



### L205 — public Render feTurbulence independent pixel oracle

Added `filter_turbulence_public_render_reference_test.go`. Both turbulence and fractalNoise are rendered through the public `Render` API and every pixel is compared with the independent W3C reference for fixed seed, four octaves and non-integral X/Y frequencies. Both sRGB and linearRGB modes are covered, including independent conversion of the linearRGB result into the renderer's sRGB output representation with premultiplied-alpha handling.

Status: test committed; not executed; independent browser/reference-renderer comparison pending.

Next L206: cover non-origin primitive subregions, transparent clipping and downstream filter compositing using independently derived pixel expectations.



### L206 — feTurbulence subregion clipping and downstream result

Added `filter_turbulence_subregion_composite_render_test.go`: a public-Render fixture checks a non-origin, non-square primitive subregion against the independent fractalNoise pixel oracle and checks transparent pixels outside it. A second fixture checks that a named turbulence result remains byte-identical after an identity arithmetic feComposite.

Status: committed, not executed; independent browser/reference-renderer comparison pending.

Next L207: test filter-region × primitive-subregion intersection (including partial and empty intersections) and turbulence named-result resolution/fallback behavior.



### L207 — feTurbulence filter and primitive region intersection

Added `filter_turbulence_filter_region_intersection_render_test.go`: one public-Render fixture verifies exact pixel output within the intersection of non-origin filter and primitive regions against the independent oracle, and transparency outside it; another verifies a disjoint intersection yields a fully transparent result.

Status: committed, not executed; browser/reference-renderer comparison pending.

Next L208: verify turbulence named-result references, forward/unresolved names, empty named results, and input-subregion propagation.



### L208 — feTurbulence named-result reference and empty region

Added `filter_turbulence_named_result_reference_render_test.go`: verifies forward/unresolved result references fall back to the current preceding turbulence output, and an explicitly empty named result remains empty when consumed by feGaussianBlur.

Status: committed, not executed; independent browser/reference-renderer comparison pending.

Next L209: exercise multi-input subregion union semantics, mixed empty/non-empty inputs, result-name token handling, and display:none result propagation.


## SVG protocol increment — CSS Color 4 additional predefined spaces (L219, 2026-12-16)

Extended the shared `color()` parser to support linear Display-P3, ProPhoto RGB, XYZ D50, XYZ D65, and the XYZ (D65) alias. Added ProPhoto transfer decoding and D50/D65 connection-space conversions. Added dedicated parser tests for reference colors, white points, alpha, clipping, invalid values, and the ProPhoto transfer toe.

This is syntax/conversion coverage only within the current concrete 8-bit sRGB renderer. Full CSS gamut mapping, wide-gamut intermediate precision, missing-component preservation, and system-color resolution are not claimed.

Status: code, regression tests, and conformance/coverage documentation committed to `main`; local Go test/vet execution and independent renderer comparison remain outstanding. GitHub CI runner failures remain deferred per the development validation policy.

Next: L220 audits CSS Color 4 missing-component (`none`) semantics and system colors. Then continue remaining Filter Effects and SVG 1.1/SVG 2 static-rendering gaps using normative references and focused pixel-level tests.


## SVG protocol increment — CSS Color 4 missing-component rendering (L220, 2026-12-16)

Aligned concrete color parsing with CSS Color 4 missing-component rendering: `none` RGB/XYZ components and modern slash alpha resolve to zero when rendered directly, while legacy comma-separated alpha does not accept `none`. Added focused parser regressions.

Status: source, tests, and documentation committed directly to `main`; tests and WPT/browser comparison remain unexecuted. Missing-component metadata for interpolation/serialization and system-color resolution remain unsupported.

Next: L221 audits system color keywords and the absence of an explicit color-scheme context. Continue SVG 1.1/SVG 2 static-rendering coverage after that audit.


## SVG protocol increment — CSS system-color fail-closed policy (L221, 2026-12-16)

Audited CSS Color 4 system colors and legacy CSS system-color keywords. Their values depend on user-agent/system color-scheme context, which this renderer does not currently expose. Rather than hard-code platform palette values or infer a light/dark scheme, retained deterministic rejection.

Added `color_css4_system_colors_test.go` to assert that modern and legacy system-color keywords (including ASCII case variants) are rejected by the concrete color parser. No production change was necessary: the existing parser already rejects unknown environment-dependent identifiers.

Status: test and documentation committed directly to `main`; Go tests and browser/WPT comparison remain unexecuted. System-color resolution is not claimed as supported.

Next L222: trace invalid system-color values through computed `color`, `fill`, `stroke`, SVG2 paint-server fallback, filter flood colors, and lighting colors; add public-render tests to ensure unsupported values follow the correct CSS/SVG invalid-value and inheritance behavior without hard-coded palette substitution.


## SVG protocol increment — system-color invalid-value propagation (L222, 2026-12-16)

Added `color_css4_system_color_style_test.go` after tracing the unsupported system-color path through computed style and SVG2 paint parsing. Tests pin inherited-value behavior for `color`, `fill`, and `stroke`, and ensure a system-color fallback is not accepted as a concrete paint-server fallback. No production change was indicated by this source audit.

Status: tests and documentation committed directly to `main`; Go execution and browser/WPT comparison remain pending. System-color resolution remains unsupported without an explicit color-scheme environment.

Next L223: audit `currentColor` across SVG paint, filter flood colors, lighting, SVG2 paint-server fallbacks, and nested/inherited style contexts; add end-to-end expected-pixel regressions for any uncovered consumers.


## SVG protocol increment — currentColor in SVG 2 paint-server fallbacks (L223, 2026-12-16)

Added `filter_paint_current_color_fallback_render_test.go` to verify unresolved SVG2 paint-server fallbacks using `currentColor` through both `FillPaint` and `StrokePaint` filter inputs. Each public-Render result is compared byte-for-byte with the equivalent explicit inherited color fallback. Existing currentColor tests for ordinary geometry, flood/drop-shadow, lighting, and lighting paint fallbacks were reviewed to avoid duplicate coverage.

Status: committed to `main`; tests and independent renderer comparison have not been executed. No production code change in this slice.

Next L224: audit currentColor inheritance through gradients, patterns, markers, masks, clip paths, `use` instance trees, and nested SVG viewports; add only uncovered cross-boundary pixel tests and make source-backed fixes where needed.


## SVG protocol increment — currentColor in gradient, pattern, and marker trees (L224, 2026-12-16)

Fixed a concrete gradient gap: `gradient.go` previously parsed stop colors directly and silently replaced `currentColor` with black. Gradient definition ancestor style and stop-local color are now resolved before parsing `stop-color`; the winning presentation/CSS declaration is passed through the shared paint-color resolver.

Added `gradient_current_color_render_test.go` for inherited and stop-local currentColor and `paint_server_current_color_tree_render_test.go` for pattern and marker content. The latter pins currentColor against literal-color public-Render baselines. Existing pattern and marker style paths already route definition-tree styles through `styleFor`.

Status: implementation, tests, and docs committed to `main`; test execution and independent renderer comparison remain pending.

Next L225: audit currentColor across `use` instance/shadow trees and nested SVG viewport boundaries, distinguishing referenced-definition ancestry from instance ancestry; add focused pixel tests and fix any verified inheritance mismatch.


## SVG protocol increment — currentColor across use and nested SVG (L225, 2026-12-16)

Added `use_nested_svg_current_color_render_test.go`. It compares public-Render output against explicit-color baselines for (1) a `use` instance whose definition ancestor color differs from the `use` element color, and (2) a child crossing a nested SVG viewport boundary. Source inspection confirms that the use element's computed style is passed as the instance subtree's inherited context and nested SVG continues the normal style inheritance path.

Status: committed to `main`; Go execution and independent renderer comparison remain pending.

Next L226: test currentColor and computed `color` through gradient/pattern href template inheritance with paint hosts using different colors, establishing definition-tree versus paint-host resolution and stable multi-host behavior.


## SVG protocol increment — currentColor in gradient/pattern href templates (L226, 2026-12-16)

Added `paint_server_current_color_href_hosts_render_test.go` to pin the distinct template rules: inherited gradient stops retain the source definition tree's computed currentColor, while inherited pattern content uses the referencing pattern's computed color. Both are checked against explicit-color public-Render baselines across multiple paint hosts with different colors.

Status: tests and documentation committed to `main`; Go execution and independent renderer comparison remain pending.

Next L227: audit CSS-wide keywords, declaration precedence, and `!important` for gradient stop and pattern content color properties after the currentColor implementation change; protect stop-opacity and existing cascade behavior.


## SVG protocol increment — gradient currentColor cascade safeguards (L227, 2026-12-16)

Added `gradient_current_color_cascade_render_test.go` to protect the currentColor fix against CSS cascade regressions: important declaration precedence, initial/unset behavior for non-inherited stop-color, and independent stop-opacity cascade. Source inspection found no additional production change necessary in this slice.

Status: tests and docs committed directly to `main`; execution and independent renderer comparison remain pending.

Next L228: reconcile CSS Color 4 syntax/value support and rendering semantics across named colors, rgb/hsl/hwb, color(), Lab/LCH/OKLab/OKLCH, missing components, relative colors, device-CMYK, and system colors. Track parsing, computed values, gamut mapping, and rendered output separately; implement the next concrete end-to-end gap.


## SVG protocol increment — CSS Color 4 modern missing components (L228, 2026-12-16)

Fixed a concrete parser gap in `engine.go`: modern space-separated `rgb()`, `hsl()`, and `hwb()` now accept `none` for channel/hue/percentage components and resolve it to zero for direct static rendering, as CSS Color 4 requires. Legacy comma-separated RGB/HSL forms continue to reject `none`. Existing modern slash-alpha `none` remains zero alpha.

Added `color_css4_missing_components_render_test.go` with parser expectations, legacy-syntax rejection, and public-`Render` pixel equivalence against explicit zero values. This slice does not retain missing-component metadata for interpolation or serialization.

Status: production code, regression tests, and docs committed directly to `main`; Go execution and browser/WPT comparison remain pending.

Next L229: broaden modern/legacy RGB/HSL/HWB grammar audit, especially mixed comma/space/slash forms, alpha placement, and channel-type constraints, against CSS Color 4 and WPT valid/invalid tests.


## SVG protocol increment — strict CSS Color 4 function grammar (L229, 2026-12-16)

Refactored `parseColor` so legacy comma-separated rgb[a]/hsl[a] grammar is parsed separately from modern space/slash syntax. The parser now enforces function-specific legacy argument counts, rejects comma-plus-slash and mixed comma/space forms, rejects a fourth bare modern channel, rejects comma syntax for newer color functions, and enforces uniform number-or-percentage RGB channels in legacy syntax. Modern RGB retains mixed number/percentage channels and slash-alpha `none`.

Added `color_css4_function_grammar_test.go` covering valid legacy and modern forms plus invalid mixed grammar and arity cases. The L228 modern missing-component behavior remains supported, including modern alpha `none`.

Status: production parser and regression tests committed directly to `main`; Go tests and independent WPT/browser comparison remain pending.

Next L230: audit hue and numeric grammar boundaries across HSL/HWB and Lab-family colors: angle units, unitless degrees, negative/wrapped hue, scientific notation, percentage forms, non-finite values, and parse-time clamping.


## SVG protocol increment — CSS Color 4 numeric boundaries and Lab chroma preservation (L230, 2026-12-16)

Fixed a real Lab-family rendering bug: the parser previously short-circuited L=0 to black and maximum L to white before evaluating chromatic axes. It now performs the full Lab/OKLab conversion, preserving non-zero a/b or chroma/hue at both lightness endpoints; neutral endpoints still resolve to black/white.

Added `color_css4_numeric_boundary_test.go` for HSL hue unit equivalence and wrapping, chromatic Lab/LCH and OKLab/OKLCH endpoint equivalence, and neutral endpoint baselines. The hue parser's existing unitless-degree, deg/grad/rad/turn, negative-wrap, and scientific-notation behavior is now covered.

Status: implementation, tests, and docs committed directly to `main`; Go execution and independent WPT/browser comparison remain pending.

Next L231: audit Lab/LCH/OKLab/OKLCH percentage scaling, negative chroma, lightness clamping, powerless/missing hue, finite-number rejection, and gamut clipping versus mapping against CSS Color 4 reference vectors.


## SVG protocol increment — Lab-family numeric semantics (L231, 2026-12-16)

Added `color_css4_lab_numeric_semantics_test.go` to pin Lab/LCH/OKLab/OKLCH percentage scaling, lower/upper lightness clamping, negative chroma clamping, missing/powerless hue handling, and non-finite rejection. Source audit found the component scales and boundary handling already aligned with the intended static-color semantics; no further production change was made in this slice.

Status: tests and documentation committed directly to `main`; Go execution and independent CSS Color 4/WPT comparison remain pending.

Next L232: verify Lab-family conversion and out-of-sRGB behavior with independently grounded reference vectors, distinguishing required conversion/clipping from perceptual gamut mapping, and add public-Render pixel regressions.


## SVG protocol increment — CSS Color 4 Lab/XYZ reference vectors (L232, 2026-12-16)

Added `color_css4_lab_xyz_reference_render_test.go` using CSS Color 4's published equivalent representations of `#7654CD`: hex, RGB percentages, Lab, XYZ D50, and XYZ D65. Public-`Render` assertions require the expected sRGB pixel and matching full pixel buffers. Added the specification's D50 and D65 XYZ white reference vectors as white-pixel tests.

This confirms a normative in-gamut conversion baseline without claiming wide-gamut preservation. The current 8-bit NRGBA output necessarily clips channels outside sRGB; perceptual gamut mapping and wide-gamut output are separate future capabilities.

Status: reference tests and docs committed directly to `main`; Go test execution remains pending. No production code change was needed for this reference vector.

Next L233: audit wide-gamut conversion and clipping boundaries across display-p3, A98-RGB, Rec.2020, ProPhoto RGB, and XYZ, with independent matrix/transfer-function checks and final sRGB clipping tests.


## SVG protocol increment — Display-P3 conversion reference (L233, 2026-12-16)

Added `color_css4_display_p3_reference_render_test.go` using CSS Color 4's equivalent encoded and linear Display-P3 coordinates. Both are required to render the same full pixel buffer, with the reference sRGB pixel (165, 5, 66, 255); Display-P3 D65 white is also compared with sRGB white.

The implementation's transfer-function and D65 matrix paths were source-audited against the specification; this reference vector did not justify a production change.

Status: tests and docs committed directly to `main`; Go tests and WPT/browser comparison remain pending. No claim is made for perceptual mapping of out-of-sRGB colors.

Next L234: independently validate A98-RGB, Rec.2020, and ProPhoto RGB transfer functions and RGB-to-XYZ matrices, including neutral white and encoded/linear equivalence vectors; verify ProPhoto's D50 adaptation separately.


## SVG protocol increment — A98/Rec.2020/ProPhoto transfer references (L234, 2026-12-16)

Added `color_css4_wide_gamut_transfer_reference_test.go` with independently calculated neutral-axis sRGB outputs for A98-RGB, Rec.2020, and ProPhoto RGB, plus the ProPhoto and Rec.2020 near-black linear toe boundaries. Source audit found their existing transfer functions and neutral white-point transforms consistent with CSS Color 4 for these vectors; no production code change was warranted.

Status: tests and docs committed directly to `main`; Go execution and WPT/browser comparison remain pending. Chromatic matrix vectors and perceptual out-of-gamut mapping are not covered by this slice.

Next L235: validate chromatic A98/Rec.2020/ProPhoto conversion vectors and matrix coefficients against CSS Color 4 reference data, separately from gamut mapping.


## SVG protocol increment — chromatic wide-gamut conversion references (L235, 2026-12-16)

Added `color_css4_wide_gamut_matrix_reference_test.go` with chromatic A98-RGB, Rec.2020, and ProPhoto RGB samples and independently calculated sRGB pixels. Together with L234 neutral-axis/toe checks, these tests cover transfer behavior, RGB-to-XYZ matrix behavior, and ProPhoto D50 adaptation on in-sRGB output vectors.

No production change was justified by this reference audit. The 8-bit sRGB NRGBA output remains a limitation for wide-gamut preservation and perceptual mapping.

Status: tests and docs committed directly to `main`; Go execution and WPT/browser comparison remain pending.

Next L236: define and test the renderer's out-of-sRGB gamut-mapping policy against CSS Color 4 requirements, separating valid color parsing from device/output gamut conversion.


## SVG protocol increment — initial OKLCH gamut mapping for sRGB output (L236, 2026-12-16)

Added linear-sRGB/OKLab conversion and a constant-lightness, constant-hue OKLCH chroma-reduction search in `engine.go`. Lab-family and `color()` color-space values now pass through this mapping immediately before 8-bit sRGB quantization. Already-in-gamut colors bypass the mapper unchanged, and alpha is preserved.

Added `color_css4_gamut_mapping_render_test.go` for the CSS Color 4 Display-P3 yellow example, an in-gamut Display-P3 unchanged-color baseline, and public-Render smoke cases for other out-of-gamut color spaces.

Conformance qualification: this is the initial chroma-reduction path, not the complete CSS Color 4 Binary Search with Local MINDE algorithm. The per-iteration deltaEOK/JND branch and exact termination rules remain for L237. Do not claim full CSS gamut-mapping conformance yet. Output remains 8-bit sRGB, not wide gamut.

Status: implementation, tests, and docs committed directly to `main`; Go tests and WPT/browser comparison remain pending.

Next L237: complete and validate Binary Search with Local MINDE, including deltaEOK, JND 0.02, clipped-candidate handling, termination/epsilon, and boundary cases.


## SVG protocol increment — Binary Search with Local MINDE (L237, 2026-12-16)

Completed the L236 OKLCH mapper with CSS Color 4's Local-MINDE algorithm: OKLab Euclidean ΔEOK, JND 0.02, epsilon 0.0001, per-candidate clipped-color comparison, constant-lightness/constant-hue chroma search, and black/white lightness endpoints. In-gamut colors bypass mapping; alpha is retained by the existing color conversion path.

Added `color_css4_local_minde_boundary_test.go` for alpha/endpoints, in-gamut identity, and ΔEOK boundary behavior. The Display-P3 yellow reference test remains the end-to-end conformance vector.

Status: implementation, tests, and docs committed directly to `main`; Go test execution and WPT/browser comparison remain pending. L238 will focus on executing/validating reference vectors and probing numerical thresholds.

Next L238: validate against CSS Color 4 examples and WPT, including just-below/at/above JND and epsilon, near-neutral values, extreme valid channels, and alpha compositing.


## SVG protocol increment — Local-MINDE numerical robustness tests (L238, 2026-12-16)

Expanded `color_css4_gamut_mapping_render_test.go` with a 729-point out-of-range RGB cube sweep, bounded-output checks, exact idempotence checks, near-neutral inputs, and extreme finite values. Also hardened the in-gamut reference assertion against short buffers.

The CSS Color 4 Local-MINDE algorithm's initial and iterative clipped-color comparisons use ΔEOK, JND 0.02, and epsilon 0.0001. Normative source: [CSS Color 4 §14.2](https://www.w3.org/TR/2026/CRD-css-color-4-20261020/#binary-search-gamut-mapping).

Status: tests and docs committed directly to `main`; not executed in this environment. No passing-test claim is made. L239 will prioritize executable Go validation and independent reference comparison.

Next L239: run Go tests, compare color.js/Coloraide reference outputs, add SVG-level alpha-compositing vectors, and address observed discrepancies.


## SVG protocol increment — wide-gamut paint-server and compositing integration (L239, 2026-12-16)

Added `svg_wide_gamut_color_mapping_render_test.go` with full-pixel-buffer comparisons through public `Render`: translucent Display-P3 solid fill over a background, Display-P3 gradient stop with opacity/interpolation, and Display-P3 pattern tile content. Each is compared with the explicit mapped sRGB equivalent.

This expands coverage from CSS color conversion into SVG's actual paint-server and compositing paths. Reference mapping is based on CSS Color 4's Display-P3 yellow example and Local-MINDE algorithm.

Status: tests and docs committed directly to `main`; not run locally. A previous commit's GitHub Actions run was failed, but CI remains non-blocking per project instruction and the failure was not diagnosed. No passing-test claim is made.

Next L240: audit opacity/compositing order across groups, fills, gradients, masks, and filters; add reference pixel tests and correct any color-mapping stage inconsistencies. Continue broad CSS Color 4 grammar and numeric-boundary coverage.


## SVG protocol increment — opacity inheritance and compositing distinction (L240, 2026-12-16)

Added `opacity_inheritance_compositing_render_test.go`. Public Render tests verify group-level inherited `fill-opacity` matches per-child application, overlapping half-opacity paint operations accumulate to about 75% alpha, and container `opacity` applies once to the completed group (about 50% alpha). This complements existing group-opacity and nested-opacity tests by asserting the inherited paint-property distinction directly.

Status: tests committed directly to `main`; not executed locally. No production code change was indicated by source inspection. GitHub Actions remains non-blocking under the current development waiver.

Next L241: add stroke-opacity inheritance and override vectors, then exercise opacity with mask/filter/clip and mask luminance alpha edge cases. Continue normative SVG/CSS Color coverage rather than treating parser acceptance as conformance.


## SVG protocol increment — stroke opacity inheritance and independent paint channels (L241, 2026-12-16)

Added `stroke_opacity_inheritance_render_test.go` with full-pixel-buffer public Render comparisons. It checks group-inherited `stroke-opacity`, child override to full opacity, and independent application of `fill-opacity` versus `stroke-opacity` by comparing combined fill/stroke output against each isolated paint component.

Status: tests and docs committed directly to `main`; not executed locally. No production code change in this increment. The next work moves to opacity interaction with masks, filters, and clipping, including luminance/alpha mask edge cases.

Next L242: add partial-alpha mask reference vectors, group opacity with mask/filter/clip, and filter interpolation-space checks.


## SVG protocol increment — mask luminance and group opacity composition (L242, 2026-12-16)

Added `mask_luminance_opacity_compositing_render_test.go` with Render pixel checks for alpha-mask independence from color luminance, black luminance yielding zero coverage, half-opacity sRGB gray luminance linearization, and group opacity combined with half-alpha masking. The group overlap case expects children to be composited first, followed by one-time group opacity and mask coverage (about 25% final alpha).

Source audit found the current mask path unpremultiplies mask RGB, linearizes sRGB channels, computes Rec.709 luminance, multiplies by mask alpha, and applies the resulting coverage to the isolated target layer. Group opacity is applied through a separate completed group surface. No production change was made without an observed discrepancy.

Status: tests and docs committed directly to `main`; Go tests have not been run locally. Values remain unverified. CI remains non-blocking under the project instruction.

Next L243: test Filter + Mask + ClipPath combinations with partial alpha and inspect filter interpolation space (linearRGB versus sRGB) against independent reference output.




## Active SVG conformance increment — L243 completed at source level; L244 next

L243 adds public-render tests for filter output combined with alpha masking and ClipPath clipping, plus a default linearRGB versus explicit sRGB Gaussian-blur edge comparison. The assertions cover partial alpha, transparent exterior pixels, and color-space-dependent encoded channels. The test file is `filter_mask_clip_color_interpolation_render_test.go`.

L243 is **implemented but unverified**: no local Go test result or independent renderer comparison is claimed. Continue directly on `main`; GitHub Actions runner-allocation failures remain waived as requested and must not be represented as passing checks.

Next L244 focuses on the CSS `mask-type` presentation property: parser and cascade behavior, inherited alpha/luminance mode, attribute/style precedence, and public-render override vectors. In parallel, audit mask region defaults, negative/oversized regions, and mask content units. Preserve explicit unsupported status for features that cannot be implemented or verified.




## Active SVG conformance increment — L244 source coverage added; L245 next

L244 adds `mask_type_presentation_style_cascade_render_test.go` with public-render checks for the `mask-type` presentation attribute and inline-style precedence in both alpha/luminance directions. This is source-level coverage only; Go execution and independent renderer parity are pending.

Scope is deliberately narrow: the current style resolver checks inline declarations before presentation attributes. Do not describe this as full CSS stylesheet cascade support.

Next L245 covers mask-type inheritance/CSS-wide keyword behavior and mask region boundaries, including negative offsets and oversized extents for both objectBoundingBox and userSpaceOnUse. Continue direct commits on `main`; GitHub Actions infrastructure failures remain non-blocking and must not be reported as passing validation.




## Active SVG conformance increment — L245 source coverage added; L246 next

L245 adds `mask_region_negative_oversized_bounds_render_test.go` for negative and greater-than-100% objectBoundingBox mask region values, plus a userSpaceOnUse region that clips part of a target at its explicit boundary. This is public-render test source, not a verified pass.

Next L246 broadens region geometry to percentage bases on non-square viewports, transformed targets, fractional boundaries, and defaulted region attributes. Continue documenting test execution and external renderer comparison as pending until actually performed.




## Active SVG conformance increment — L246 source coverage added; L247 next

L246 adds `mask_region_user_space_percentage_viewport_test.go`, checking percentage resolution against the separate horizontal and vertical dimensions of a non-square viewport and clipping beyond all four region edges. The test is committed but not executed here.

Next L247 covers userSpaceOnUse mask regions under translated, scaled, and rotated target transforms, with device-space pixel checks.




## Active SVG conformance increment — L247 source coverage added; L248 next

L247 adds `mask_region_user_space_target_translation_render_test.go` to exercise a finite userSpaceOnUse mask region with a translated target. Pixel assertions distinguish transformed output from the original source position and check the region boundary.

L247 is committed test source only; runtime execution and external renderer parity remain pending. Next L248 adds non-uniform scaling and rotation, nested transforms, and fractional device-space region boundaries.




## Active SVG conformance increment — L248 source coverage added; L249 next

L248 adds `mask_region_user_space_nonuniform_scale_render_test.go`, checking a finite userSpaceOnUse mask region on a translated, non-uniformly scaled target. Source inspection identified a rotation risk: the current transformed region is reduced to an axis-aligned device-space rectangle.

Next L249 adds a rotation-specific regression to determine whether that approximation exposes pixels outside the actual transformed region; if so, correct the geometry using inverse-transform point inclusion and keep the AABB only as a raster iteration bound. Runtime tests and independent renderer parity remain pending.




## SVG protocol increment — L249 rotated mask region geometry fix

L249 adds a rotated userSpaceOnUse mask-region regression and fixes the AABB widening defect in `engine.go`. Region membership is now determined by inverse-transforming each pixel center into the normalized region rectangle; the transformed AABB is only a candidate bound. Singular/non-finite region transforms do not produce coverage.

The source and regression are committed directly to `main`; Go execution and external renderer comparison remain pending. Next L250 addresses fractional edge coverage, nested transforms, rotated non-square regions, and skew.




## SVG protocol increment — L250 fractional mask-region edge coverage

L250 adds fractional-boundary public-render coverage and updates `engine.go` to estimate mask-region pixel coverage using a deterministic 4×4 subpixel grid in inverse-transformed region coordinates. This extends the rotated quadrilateral fix so boundary pixels receive partial alpha rather than binary center inclusion.

The implementation is an approximation; no test or external-renderer pass is claimed. Next L251 covers nested transforms and rotated non-square regions, followed by renderer parity and sampling-quality/performance evaluation.




## SVG protocol increment — L251 nested transforms and rotated non-square masks

L251 adds nested ancestor/target transform coverage and a rotated non-square mask-region quadrilateral regression. The mask sampler now uses the shared robust affine inverse helper for checked subpixel point mapping.

The 4×4 sampler remains an approximation. Runtime tests and reference-renderer comparison are pending; skew, non-commuting transform order, near-singular transforms, and performance evaluation move to L252.




## SVG protocol increment — L252 skew and affine inverse stability

L252 adds public-render coverage for a skewed userSpaceOnUse mask quadrilateral and numerical inverse-round-trip cases for highly anisotropic and nearly singular invertible affine matrices. No production change was needed in this source-level increment.

Test execution and independent renderer comparison remain pending. L253 will focus on non-commuting transform composition, skew-plus-rotation, reference-renderer parity, and reducing unnecessary full-surface work in mask compositing.




## SVG protocol increment — L253 non-commuting transforms and bounded mask work

L253 adds a public-render equivalence test for non-commuting nested translate/rotate/skew transforms and restricts mask coverage plus final compositing loops to the clipped transformed mask-region rectangle. This reduces CPU pixel-loop work but does not yet reduce full-size intermediate surface allocation.

Go test execution, external renderer parity, and benchmarks remain pending. L254 will cover mixed rotate/skew with nested viewports, investigate safe bounded intermediate surfaces, and add reproducible performance measurements.




## SVG protocol increment — L254 bounded mask intermediates

L254 reduces temporary Mask target/mask surfaces from full destination bounds to the clipped transformed mask-region rectangle, retaining non-zero image origins. Added a public-render regression for a small non-zero-origin region and a reproducible large-canvas/small-mask benchmark with allocation reporting.

Benchmark execution, Go test execution, and reference-renderer parity remain pending. L255 will stress fractional rotated/skewed origins and nested clip/filter descendants against bounded surfaces, then capture baseline-versus-current allocations and latency.




## SVG protocol increment — L255 nested viewport on bounded Mask

Added a Render-level equivalence test for rotated/skewed target transforms and a nested SVG viewport inside Mask content. This extends non-zero-origin bounded-surface coverage to nested viewport and group-opacity rendering. L256 will exercise nested ClipPath and Filter descendants, with particular attention to filter expansion and clipping at the bounded region boundary. Tests remain unexecuted.




## SVG protocol increment — L256 nested ClipPath + Filter in bounded Mask

Added a public Render test for an feOffset-filtered rectangle inside a ClipPath group within a non-zero-origin bounded Mask. This validates the interaction of reduced intermediate surfaces with nested clipping and filter rendering at the source level. L257 will extend this to rotated/fractional region edges and filter expansion at Mask boundaries. Tests remain unexecuted.


## SVG protocol increment — L257 fractional transformed bounded Mask with ClipPath + Filter

Added `mask_region_user_space_bounded_fractional_clip_filter_render_test.go`. The Render-level fixture compares nested translate/rotate and skew with an equivalent composed matrix while exercising a fractional userSpaceOnUse Mask region containing a ClipPath and feOffset Filter. It asserts both partial-alpha transformed edge coverage and opaque interior output.

Status: test source committed directly to `main`; execution and independent renderer parity remain pending. L258 will audit filter input/output extents at bounded Mask edges, including source content just outside the final Mask region that may be shifted or blurred into it. Do not reduce the bounded intermediate further until this ordering is verified.


## SVG protocol increment — L258 Filter expansion across bounded Mask edges

A source audit identified that allocating Mask intermediates only to the final Mask region can truncate Filter SourceGraphic before Filter Effects run. This is incorrect when a primitive shifts or spreads source pixels from outside the Mask region into the visible region.

Added `mask_region_user_space_bounded_filter_expansion_render_test.go`, which shifts a clipped source pixel from immediately outside a userSpaceOnUse Mask into the Mask region. Updated `engine.go` to detect Filter descendants on the target or Mask content and conservatively allocate destination-sized intermediates for those cases. Filter-free Mask subtrees retain the bounded-region allocation optimization.

Status: source and test committed directly to `main`; Go execution and independent renderer parity remain pending. The Filter fallback is intentionally conservative and may use more memory; L259 will investigate calculating safe Filter influence bounds for offsets, blur, morphology, and nested Filter chains before reintroducing bounded intermediates for filtered Masks.


## SVG protocol increment — L259 Filter influence coverage and safe-bound audit

Added `mask_region_user_space_bounded_filter_influence_render_test.go` covering GaussianBlur, Morphology dilation, and nested feOffset Filter chains that move/spread clipped source pixels from outside a bounded Mask region into its visible interior. The tests also assert no output escapes the final Mask region.

The L258 destination-sized intermediate fallback remains in place for Filter-containing Mask subtrees. Audit conclusion: deriving a smaller safe surface requires backward dependency analysis across primitive inputs, named results, explicit subregions, multi-input unions, and nested Filter references; a simple blur-radius/offset estimate is not sound for arbitrary filter graphs. No unsafe allocation optimization was introduced.

Status: tests and documentation committed directly to `main`; execution and independent renderer parity are pending. L260 will define primitive-by-primitive dependency expansion and implement conservative backward region propagation only for cases whose bounds can be proven safe.


## SVG protocol increment — L260 conservative Filter input-bound analysis

Added a conservative backward-bound helper for feOffset, feGaussianBlur, and feMorphology. Offset analysis handles signed/fractional vectors and affine transforms; blur support matches the renderer's finite `ceil(3σ)` kernel; morphology support rounds radii outward. Unit tests cover positive/negative/fractional offsets, rotation, blur, morphology, invalid values, and explicit unsupported results for primitives not yet analyzed.

This is analysis groundwork only: it is not connected to Mask allocation. Unsupported primitives return `ok=false`, and the destination-sized Filter fallback from L258 remains the correctness baseline until named-result graphs, multi-input dependencies, primitive subregions, and filter-region clipping are modeled.

Status: source and tests committed directly to `main`; Go test execution remains pending. L261 will extend analysis to convolution/displacement and dependency graph traversal.


## SVG protocol increment — L261 convolution and displacement bounds

Added conservative input-bound analysis for feConvolveMatrix and feDisplacementMap. Convolution handles kernel order, target point, kernelUnitLength, and affine transforms; fractional sampling gets an additional pixel fringe. Its wrap/duplicate edge modes intentionally return unsupported because they may depend on the full source surface. Displacement separately reports its expanded SourceGraphic input and exact output-sized displacement-map input.

Tests cover kernel geometry, transformed fractional kernel steps, non-local edge modes, signed/fractional displacement, invalid scale, and the second input. This is not connected to Mask allocation; the destination-sized fallback remains in place pending complete filter graph/subregion analysis.

Status: committed to `main`; Go test execution is pending. L262 will analyze feDropShadow and begin reverse dependency traversal for primitive inputs and named results.


## SVG protocol increment — L262 feDropShadow bounds

Added primary-input bounds for feDropShadow. Because this primitive composites the original input over a generated shadow, its required input is the union of the direct output rectangle and the inverse-offset/blur-expanded source-alpha dependency. The analysis covers default offsets, signed offsets, anisotropic blur, affine rotation, and the renderer's Gaussian support radius. Invalid or excessive geometry is rejected rather than narrowed unsafely.

Added focused unit tests. This is still analysis-only; destination-sized intermediate allocations remain unchanged. L263 will model reverse dependency traversal for named results, default inputs, secondary inputs, and feMerge nodes before any allocation optimization.


## SVG protocol increment — L263 filter dependency graph

Introduced a pure dependency planner for the renderer's existing execution-order input semantics. It tracks named result producers, omitted/default inputs, forward and unresolved reference fallback, built-in source inputs, independent primitives, multi-input primitives, and feMergeNode edges. A reverse traversal now returns the transitive dependency edges for a selected output primitive.

The planner skips non-rendering metadata and display:none primitives and does not alter pixel rendering or allocations. Tests cover named chains, fallback semantics, multi-input merge, independent nodes, reverse traversal, and invalid output indices.

Status: committed to `main`; Go test execution is pending. Next: propagate requested output rectangles backward over this graph, using primitive-specific influence bounds and unioning each input's requirements. Keep full-size allocations until subregion/filter clipping is proven correct.


## SVG protocol increment — L264 reverse input-region propagation

Dependency edges now preserve their input slot. Added analysis-only reverse region propagation from a requested output primitive through named-result producers. Supported primitive influence bounds are reused; pointwise blend/composite and merge inputs retain output coordinates; displacement-map secondary inputs use their dedicated bounds; shared upstream requirements are unioned. Built-in source requirements are aggregated at index `-1`. Unsupported primitives force a conservative fallback.

Tests cover an offset/blur/blend chain, SourceGraphic dependency bounds, unsupported fallback, and input-independent flood. The renderer still uses full destination-sized intermediate surfaces: primitive/filter subregion clipping and nested transform safety are not yet part of the analysis. Next: model those clipping stages independently and add integration coverage before any allocation optimization.


## SVG protocol increment — L265 composed filter/primitive clipping

Added an analysis-only wrapper that resolves the filter region and selected primitive subregion using the existing transform-aware helpers, intersects the requested output with both regions and the viewport, then passes the bounded output into L264 reverse dependency propagation. Empty intersections are valid no-work results. The caller explicitly supplies the already-resolved input-derived default subregion, preserving partial primitive attribute inheritance.

Tests cover combined filter/primitive clipping and empty output; existing suites cover coordinate units, partial attributes, percentages, transforms, and fractional bounds. Rendering allocations remain unchanged. Next: connect per-primitive input-derived default subregions, expand graph-level named/merge/multi-input clipping tests, and audit nested filter transforms.


## SVG protocol increment — L266 producer subregion propagation

The reverse region-analysis path now resolves every primitive's default output subregion in execution order using the same current/named-result region model as the renderer. Reverse dependency propagation clips each intermediate producer request to that producer's subregion; built-in inputs remain bounded by the Filter Region. Added named-result/offset, multi-producer `feMerge`, and `feBlend` graph tests. Corrected omitted two-input slot region defaults (`in` → CURRENT; `in2` → SourceGraphic) and added focused regression tests. Production surface allocation and raster behavior remain unchanged; Go tests have not been run.

Next L267: audit nested Filter, Group, `use`, nested SVG viewport transforms/clips and unsupported primitive fallbacks before any production allocation integration.


## SVG protocol increment — L267 nested transform and clipping audit

Audited the Filter execution boundary against the renderer's Group, `use`, and nested-SVG traversal:

- Filter application clones the target without its own `filter` and `opacity` declarations, then renders SourceGraphic through the normal node traversal. This keeps target transforms and inherited container state on the normal rendering path rather than applying the target transform twice.
- Filter-region and primitive-subregion resolution independently compose the parent matrix with the target's local transform. Nested `svg` targets additionally resolve their physical viewport, optional `viewBox` mapping, and viewport clipping; `overflow="visible"` intentionally disables that viewport clip.
- Nested SVG filter clipping is tested for translation, rotation, non-uniform scale, skew, and `preserveAspectRatio` meet/slice. The existing renderer also carries use/clip/mask/filter reference-depth guards through recursive rendering.
- Backward input-bound analysis must receive the complete target-to-device affine transform, including the nested viewport mapping where applicable. The planner must not infer this matrix from an axis-aligned transformed bounding box.
- Unsupported or non-local primitive dependencies must continue to return an explicit conservative fallback. In particular, `feTile`, `feImage`, and edge modes that can sample a distant part of the input cannot justify a smaller intermediate surface from a local influence estimate.

Added `filter_nested_transform_analysis_test.go` with rotated-offset, sheared/non-uniform Gaussian-blur, and unsupported-primitive fallback cases. These tests exercise the analysis helper's full-transform contract; they do not yet prove that production allocation can safely use the calculated rectangles.

Status: source audit and focused test source committed directly to `main`. Go execution and independent-renderer comparisons remain pending. No production allocation behavior was changed; destination-sized Filter surfaces remain the correctness baseline.

Next L268: add public-`Render` regressions for Filter on transformed Groups and `use` instances, including non-commuting parent/target transforms, nested SVG `viewBox` mapping, rotated/skewed viewport clips, and Filter output that expands across a viewport or Mask boundary. Then define and test one explicit target-to-device transform contract for the reverse planner. Keep allocation integration deferred until every primitive dependency and every nested clipping boundary is either proven bounded or forces the full-surface fallback.


## SVG protocol increment — L268 transformed Group Filter regression

Added `filter_group_transform_render_test.go` with a public-`Render` fixture for a Filter attached directly to a translated Group. The test checks that the Filter Region follows the target's local transform, that the interior is painted by `feFlood`, and that pixels immediately outside the translated region remain transparent.

This is the first L268 integration fixture; it does not yet cover non-commuting transforms, `use` instances, nested SVG viewBox mapping, or Filter expansion across Mask/viewport boundaries. The test source is committed but has not been executed. No production rendering or allocation code was changed.

Next: extend L268 with transformed `use` and nested viewport cases, then compare equivalent composed transforms and audit clip ordering. Keep destination-sized Filter intermediates until all supported and unsupported dependency paths have explicit conservative behavior.


## SVG protocol increment — L268 transformed `use` Filter regression

Added `filter_use_transform_render_test.go` with a public-`Render` fixture for a Filter applied to a `use` instance. The referenced geometry is placed through both the `use` x/y instance translation and a non-identity transform on the `use` element. The regression checks an interior output pixel and transparent pixels outside the translated Filter Region.

The existing Filter suite already contains nested-SVG viewport regressions for viewBox mapping, viewport clipping, `overflow="visible"`, transformed viewports, `preserveAspectRatio`, rotation, non-uniform scaling, and skew. This increment therefore adds the missing transformed-`use` integration case rather than duplicating those nested-viewport fixtures.

Status: test source committed to `main`; Go test execution remains pending. No production behavior or intermediate-surface allocation strategy was changed. Next: inspect and extend cross-feature tests where Filter is nested under Mask/ClipPath and where referenced content itself contains nested SVG viewports; then validate the full test suite before considering any reverse-planner allocation integration.


## SVG protocol increment — L268 Filter composition with Mask

Added `filter_mask_composition_render_test.go` to cover a target that has both `mask` and `filter`. The Filter replaces the target paint with a flood result, while a luminance Mask keeps only one half of that output. Assertions check that the filtered result remains constrained by the target Mask and does not leak outside the target geometry.

The fixture deliberately uses a luminance mask (white/black) rather than an alpha mask: black is transparent only under luminance interpretation when both mask shapes are fully opaque. This guards against a misleading test that would accidentally expect black opaque pixels to disappear under alpha masking.

L268 now has focused public-render fixtures for translated Groups, transformed `use` instances, nested SVG viewport clipping variants already present in `filter_test.go`, and Filter-plus-Mask composition. Test sources are committed, but execution and pixel-level comparison against a reference renderer remain pending. No production rendering code or Filter allocation behavior was changed.

Next: add the analogous Filter-plus-ClipPath composition regression, including a transformed clip geometry; then audit nested `use` references containing nested SVG viewports and filter targets. Only after these cross-feature cases pass should the reverse dependency planner be considered for production surface allocation.


## SVG protocol increment — L268 Filter + transformed ClipPath

Added `filter_transformed_clippath_composition_render_test.go` as a public-`Render` regression. A Filter flood replaces the target's paint, while a user-space ClipPath applies its own translation to the clip geometry. Pixel assertions require the filtered output to remain visible only inside the transformed clip shape, including transparent pixels in portions of the target geometry that lie outside the clip.

Source audit confirms the current rendering order is implemented by wrapper recursion: ClipPath removes its own declaration before rendering the target; Mask then removes its own declaration; Filter then renders the filtered target. This makes ClipPath the outer compositing constraint for the Filter result. The new fixture records that observable contract rather than changing production order.

Status: regression source committed directly to `main`; no Go test execution or independent-renderer comparison is claimed. No production behavior changed. L268 now has direct Filter composition fixtures for transformed Group, transformed `use`, Mask, and transformed ClipPath, plus existing nested SVG viewport clipping fixtures.

Next L269: audit nested `use` instances whose referenced subtree contains nested SVG viewports and Filter targets, then add a single composed fixture combining transformed `use`, nested viewport, Filter, and ClipPath. After that, run focused/full Go tests and resolve any fixture failures before integrating reverse dependency bounds into temporary surface allocation.


## SVG protocol increment — L269 `use` symbol viewport with nested SVG Filter and ClipPath

Added `use_nested_svg_filter_clip_render_test.go` as a public-`Render` integration regression. A `use` instance instantiates a `symbol` with an explicit viewBox and non-default viewport dimensions; the symbol contains a nested `svg` viewport whose rectangle is replaced by an `feFlood` Filter and constrained by a user-space ClipPath. Pixel assertions check the scaled visible half, the clipped half, the viewport boundary, and the exterior of the use instance.

Source audit of the `use` renderer confirms that symbol instances are converted to an SVG viewport using the `use` width/height, that x/y placement is composed into the instance matrix, and that nested SVG viewport dimensions are installed in the render-scoped viewport context while descendants are rendered. The new fixture exercises these mechanisms together with Filter and ClipPath wrappers; it does not assert that all SVG2 use-shadow-tree semantics are complete.

Status: test source committed directly to `main`; Go execution and independent-renderer comparison remain pending. No production behavior or allocation strategy changed. L269 remains open pending additional use-reference cases (including transforms and inherited context), plus actual execution of the focused tests.

Next: add transformed `use` and nested viewport variants with explicit pixel oracles, then audit referenced subtree style/context inheritance and reference cycles across nested SVG resources. Keep full-size Filter intermediate surfaces as the correctness baseline until these cases are executed and validated.


## SVG protocol increment — L269 transformed use and nested context paints

Added `use_transformed_nested_svg_filter_clip_render_test.go` to exercise the existing Symbol/nested-SVG/Filter/ClipPath composition with a translation on the `use` instance itself. The expected pixel region is shifted by the combined instance x/y and element transform; assertions cover both visible and clipped/outside pixels.

Added `use_nested_context_paint_render_test.go` for sibling outer `use` instances that reference a subtree containing another `use`. The referenced leaf uses `context-fill` and `context-stroke`; the test asserts each outer instance supplies its own paint context rather than leaking paint between sibling instances. Fill and stroke have separate interior/edge pixel checks.

Source audit in `engine.go` shows the renderer captures computed fill/stroke on each use instance and propagates the context paint frame through nested instances. Geometry bounds and the instance transform are also computed for the referenced subtree. These tests are intended to lock down observable instance isolation, not to claim full SVG2 shadow-tree conformance.

Status: both regression sources are committed to `main`; no Go tests were executed and no pixel results are claimed. The context-paint fixture may need adjustment after the first actual run if raster edge sampling differs from the authored pixel oracle. No production code or Filter allocation behavior changed.

Next: validate all L268/L269 fixtures with focused Go test execution; then add nested-use cycle/depth cases that include viewport/filter resources and compare output against a standards-conformant renderer. Do not integrate reverse dependency surface allocation until these composed fixtures pass.


## SVG protocol increment — L269 nested reference cycle and mixed-depth coverage

Added `use_nested_reference_cycle_depth_render_test.go`.

- The cycle fixture combines a Symbol instance, a nested SVG viewport, a Filter flood, a ClipPath, and a cycle crossing from the Symbol subtree through a referenced Group back to the Symbol. It asserts that rendering terminates safely while preserving the non-cyclic filtered/clipped content.
- The depth fixture uses a chain of Symbol instances, each establishing a nested SVG viewport, and targets the existing `maxSVGReferenceDepth` boundary. This extends the existing Group/use depth tests to a mixed Symbol/viewport shape.

The fixture imports and boundary count were reviewed against the current `renderNode` reference-stack guard: the terminal Symbol is reached at the accepted depth rather than adding an accidental extra reference. This is a source-level review only.

Status: regression source committed directly to `main`; no Go execution or pixel output is claimed. No production code changed. Reference-cycle and depth tests now cover ordinary Group chains and a composed Symbol/nested-viewport scenario, but cross-resource cycles involving external SVG image documents and all Filter/Mask/ClipPath reference graphs still require separate audit.

Next: inspect and test the SVG reference graph boundaries for gradients, patterns, masks, clip paths, filters, and embedded SVG images; distinguish same-resource cycles (which may be safely empty) from over-depth or unsupported external-resource cases. Then execute the focused L268/L269 suite before any Filter surface-allocation optimization.


## SVG protocol increment — Gradient href depth boundaries

Added `gradient_reference_depth_test.go`.

- Builds a local `linearGradient` href chain and verifies that a chain containing exactly `maxSVGReferenceDepth` definitions resolves and inherits the terminal stops.
- Verifies that a chain one definition deeper is rejected by the existing bounded resolver.
- Verifies that an unrelated valid Gradient still resolves when another pair of Gradient definitions forms a cycle.

Source review of `gradient.go` confirms that Gradient resolution uses a per-call visiting set, a depth guard, and a resolved-definition cache. The new tests exercise the public parser-level resolution result; they do not establish rendered pixel conformance.

Status: test source committed directly to `main`; Go tests were not executed in this environment. No production implementation changed. This closes a missing explicit depth-boundary test for Gradient href inheritance, not the complete Gradient specification surface.

Next: audit Gradient href type/URI handling and rendering inheritance semantics against SVG 1.1/SVG 2, then cover remaining reference-bearing resources (Mask, ClipPath, Filter, Marker, and embedded SVG image) with exact-boundary, cycle-isolation, and wrong-target-type cases.


## SVG protocol increment — Gradient SVG 2 href precedence

Source comparison with the existing Pattern resolver exposed an inconsistency in Gradient template resolution: `gradient.go` previously fell back to `xlink:href` whenever the SVG 2 `href` value was empty. The Pattern resolver already distinguishes an absent `href` attribute from a present-but-empty one.

Updated Gradient resolution to use `xlink:href` only when the `href` attribute is absent. A present empty `href` is now authoritative and does not inherit stops from the XLink target.

Added `gradient_href_precedence_test.go`:
- SVG 2 `href` wins when both `href` and `xlink:href` are present and point to different gradients.
- An explicitly empty SVG 2 `href` does not fall back to XLink stops, while the referencing Gradient definition itself remains valid.

Status: production fix and regression tests committed directly to `main`. Tests have not been executed here. This is a targeted href precedence correction, not a claim of complete Gradient URI processing or full SVG 2 conformance.

Next: inspect Gradient reference target typing and invalid/external URI handling; then audit the corresponding href precedence rules for other SVG reference-bearing elements and resource elements.


## SVG protocol increment — Gradient href target-type isolation

Added `gradient_href_target_type_test.go`.

- A Gradient href pointing to an existing non-Gradient element must not inherit that element's descendants as Gradient stops; the referencing Gradient's own stops remain available.
- A missing local fragment target must not discard the referencing Gradient's own stop list.

Reviewed the existing Gradient collector: only `linearGradient` and `radialGradient` definitions enter the Gradient template lookup, so a non-Gradient element cannot become a template source. The tests lock down that target-type isolation and preservation of local content.

Related resource audit: `feImage` already has explicit same-document fragment URI parsing (including UTF-8 percent decoding and literal plus handling), malformed/external URI rejection, combined `use`/`feImage` depth-boundary tests, and reference-stack cleanup tests. These existing tests were inspected but not executed in this session.

Status: new Gradient target-type tests committed directly to `main`; no production code changed and Go execution remains pending. Gradient URI support still does not claim external-document fetching; current `feImage` handling intentionally limits references to same-document fragments or supported data URIs.

Next: continue auditing SVG resource URL handling against the actual supported resource model, particularly Marker (which uses marker-* URL-valued properties rather than href inheritance), Mask and ClipPath reference behavior, and CSS URL parsing. Prefer explicit unsupported/external-reference tests over silently implying full external-resource support.


## SVG protocol increment — Marker invalid URL reference coverage

Extended `marker_invalid_reference_test.go` with cases for:
- external-document marker URLs (not fetched/resolved by the current renderer);
- an empty local fragment;
- an unterminated `url(` function.

These complement the existing missing-ID and wrong-resource-type cases. The expected behavior for unsupported/unresolved Marker references is to ignore the marker decoration rather than fail the entire document, consistent with the renderer's existing invalid-marker handling path.

Source audit in `engine.go` also confirmed that ClipPath and Mask references are resolved against the document ID map and checked for the expected element type. Mask recursion is guarded by a dedicated stack and the shared SVG reference-depth budget; ClipPath recursion uses the clip reference stack. Existing Mask tests cover recursive self-reference and combined ClipPath/Mask rendering. This increment adds targeted Marker URL edge cases rather than claiming comprehensive CSS URL tokenization.

Status: Marker regression tests and this roadmap entry are committed directly to `main`. Go tests were not run in this environment; behavior remains pending execution.

Next: inspect the shared URL-reference extraction helper and CSS value tokenizer for quoting, escaped characters, whitespace, and malformed function boundaries; then add a cross-resource matrix covering Marker, ClipPath, Mask, Filter, and paint-server URL properties without duplicating existing recursion tests.


## SVG protocol increment — shared CSS URL tokenizer (2026-12-16)

Implemented a shared tokenizer for CSS `url()` functions and routed both local resource-reference extraction and SVG 2 paint-server fallback parsing through it.

- Function names are matched case-insensitively.
- Quoted and unquoted URL targets are parsed separately.
- CSS escapes, including hexadecimal escapes and escaped closing parentheses, are decoded.
- Malformed functions, invalid unquoted whitespace, empty local fragments, and external URLs in local-resource resolution are rejected.
- Paint-server parsing continues to preserve unresolved external IRIs so an explicit SVG 2 fallback paint can be applied without fetching external resources.

Added `url_reference_tokenizer_test.go` for valid token forms, malformed/external local references, and SVG 2 paint fallback behavior.

Status: source and regression tests are committed directly to `main`; no Go tests were executed in this environment. This is a focused tokenizer increment, not complete CSS Syntax or URL Standard conformance.

Next: add a cross-resource integration matrix that exercises the shared tokenizer through Marker, ClipPath, Mask, Filter, Gradient/Pattern paint servers, and SVG 2 paint fallback. Cover quoted/escaped IDs, malformed functions, wrong target types, and external-resource rejection without duplicating existing cycle/depth tests. Then continue the separately tracked L267 Filter dependency audit and execute the focused Go suite when a local Go environment is available.


### Shared URL tokenizer — cross-resource test slice

Extended `url_reference_tokenizer_test.go` with public-render fixtures for Marker, ClipPath, Mask, and Filter consumers:

- Marker: quoted, case-insensitive URL and a hexadecimal escape in the fragment identifier.
- ClipPath: quoted, case-insensitive URL and a hexadecimal escape in the fragment identifier.
- Mask and Filter: quoted, case-insensitive URL forms with pixel-level output assertions.

These tests are committed directly to `main`. They are not reported as passing because no local Go test execution or independent-renderer comparison has occurred. Gradient/Pattern paint-server integration and the remaining malformed/escaped URL cross-product are still open.


### Shared CSS URL tokenizer — Gradient and Pattern integration

Added `url_reference_gradient_render_test.go` and `url_reference_pattern_render_test.go`. Each uses public `Render` and checks both a quoted/case-insensitive URL function and a hexadecimal CSS escape in the local fragment ID. Gradient assertions check red/blue endpoint sampling; Pattern assertions check tile content, transparent gaps, and repetition.

The initial integration slice now exercises Marker, ClipPath, Mask, Filter, Gradient, and Pattern. This is source-level regression coverage only: no Go test execution or independent renderer comparison is claimed.

Next: extend render-level cases to SVG 2 paint fallback when a paint server is unresolved; cover malformed URL functions and invalid/wrong resource targets at each reference-bearing property; audit percent-encoded fragment identifiers separately from CSS escapes; then continue the L267 Filter dependency work and the normative SVG 1.1/SVG 2 coverage matrix.


### SVG 2 paint fallback — public rendering coverage

Added `url_reference_paint_fallback_render_test.go`. The test checks visible fallback output for missing local and unsupported external paint servers, plus a quoted/case-insensitive URL with a green fallback. This complements the parser-level fallback cases and the Gradient/Pattern URL integration fixtures.

The implementation intentionally does not fetch external documents; an explicit fallback is used when the referenced paint server cannot be resolved. These tests are committed but not executed. Next: cover fallback token grammar boundaries (including `none`, malformed trailing paint, and CSS-wide keywords where applicable), then expand malformed and wrong-target reference tests for all resource-bearing attributes.


### CSS URL tokenizer — escaped newline edge cases

Refined the shared CSS URL tokenizer for CSS string continuations and hexadecimal escape terminators:

- Quoted URL strings remove escaped LF, CR, CRLF, and form-feed newlines.
- A CRLF sequence following a hexadecimal escape is consumed as one optional whitespace terminator.
- Added focused parser regressions for LF and CRLF continuations and a CRLF-terminated hex escape.

The change is committed directly to `main`. It is a targeted CSS Syntax correction, not full CSS tokenizer conformance. Tests remain unexecuted locally. Next: validate the new cases against browser/CSS Syntax reference behavior and continue malformed URL plus SVG 2 fallback boundary coverage.


### SVG 2 paint fallback grammar — boundary regression slice

Extended `url_reference_tokenizer_test.go` to pin down valid omitted/none/color/currentColor fallbacks and reject CSS-wide keywords as nested fallback paints, multiple color tokens, and trailing declaration syntax. Whitespace after the URL with no fallback is explicitly treated as the omitted-fallback form. Added `url_reference_paint_none_fallback_render_test.go` to verify an unresolved paint server with `none` fallback renders transparent pixels.

Next increment: audit fragment URI percent-encoding separately from CSS escapes; establish the normative decoding behavior and malformed-percent policy before changing identifier lookup. Then add wrong-target resource tests (for example, a gradient ID used as a ClipPath, or a ClipPath ID used as a paint server) and assert safe unresolved behavior. Continue to keep local-fragment resolution separate from external-resource fetching.


### URI fragment decoding — first implementation slice complete

Implemented `decodeSVGFragmentIdentifier` in the shared URL-reference layer. CSS escapes are decoded by the CSS URL tokenizer first; URI percent-encoded octets are then decoded as UTF-8. Literal plus signs are preserved (no form/query decoding), and malformed percent escapes or invalid UTF-8 are rejected. Wired the helper into gradient URL references and SVG 2 paint-server references, with parser and public-render regressions.

Next: audit every other local URL-reference consumer (clipPath, mask, filter, marker, pattern, use, and gradient/pattern href chains) and route them through the same fragment decoder without changing external-IRI policy. Add wrong-target-type matrices after the lookup normalization is consistent. Validate percent-encoded reserved characters against the SVG/URL normative model before broadening the helper to additional attribute syntaxes.


### Same-document href normalization — implementation slice

Implemented a dedicated URI-attribute parser instead of reusing CSS `url()` grammar. The parser is now used by SVG `use` references, Gradient href inheritance, and Pattern href templating; both `use` geometry analysis and filter-background dependency traversal share the normalized ID. Added unit and render/inheritance regressions covering encoded hyphens, whitespace, quotes, literal plus, malformed percent sequences, and percent-encoded references.

Next audit URI-bearing attributes by grammar: `feImage` `href`/ `xlink:href`, image `href`, and any other resource-bearing XML attributes. Keep external document URLs and fragment-only local references separate. Then complete wrong-target-type tests across paint servers, ClipPath, Mask, Filter, Marker, Pattern, and `use`, checking each element's defined invalid-reference behavior rather than imposing one generic failure policy.


### feImage URI decoding consolidation

Reused the shared strict percent-decoder in `svgSameDocumentFragmentID`, so `feImage` fragment references now reject invalid UTF-8 consistently with Gradient/Pattern/`use`/paint-server references. Added an end-to-end render test for `feImage href="#source%2Dshape"` and expanded malformed-reference tests. Tightened the XML href parser so it does not remove quote characters from already-parsed attribute values.

The regular `image` element remains on its dedicated embedded-image resource path; do not treat arbitrary image href values as same-document element references. Next: inspect SVG image fragment semantics and external resource policy separately, then proceed to wrong-target-type behavior matrices and run targeted Go tests when an execution environment is available.


### Wrong-target-type matrix — first slice

Added `reference_wrong_target_type_matrix_test.go` with actual Render-level assertions for ClipPath, Mask, and Filter type mismatches. Expected outcomes are deliberately feature-specific: ClipPath mismatch is ignored, while Mask and Filter mismatches are reported as unsupported elements. Existing tests cover Gradient inheritance from a non-Gradient target, Pattern href mismatch/failure behavior, and Marker references to non-Marker elements.

Next: extend the matrix to paint-server fill/stroke, feImage, use, and cross-target combinations; check whether the current policies align with SVG error handling and fallback semantics. Run focused Go tests before treating these behaviors as validated. Then audit ID lookup/duplicate-ID handling and external fragment policy.


### Wrong-target-type matrix — second slice

Added Render-level regressions for a paint URL targeting an ordinary shape (explicit SVG 2 fallback color must be used) and for `use` targeting a non-renderable Gradient resource (no pixels, no crash). These tests are committed directly to `main`; local execution remains outstanding.

Next extend the matrix to `feImage` targets that exist but are not valid standalone graphics sources, and verify the distinction between missing IDs, wrong element types, and supported external/data resources.


### feImage target-type matrix — third slice

Added `feimage_reference_target_type_test.go` with Render-level cases for a same-document `feImage` reference to a Gradient and a ClipPath. These resource elements are not standalone graphics sources and are expected to yield a transparent primitive image rather than rendering their definition children as ordinary graphics.

Added a positive-control case for a Symbol target. The implementation adapts a referenced Symbol to an SVG viewport sized by the `feImage` primitive, then renders its children.

Source audit: `filter.go` resolves the local fragment ID, applies the shared reference-depth/cycle guard, and renders the referenced node using use-like host style context. The wrong-type cases are observable behavior tests, not an assertion that all SVG nodes are rejected.

The tests are committed to `main`; they have not been executed locally. No passing test result is claimed.

Next:
1. Execute the focused `feImage` target-type tests when a local Go toolchain is available; correct any pixel oracle that does not match actual renderer behavior.
2. Extend the target matrix to container/structural elements and invalid/missing references, distinguishing a non-renderable but valid same-document target from an unresolved URI.
3. Audit duplicate-ID lookup semantics and the boundary between same-document fragments, supported `data:` image resources, and unsupported external documents.
4. Continue the cross-resource matrix for SVG 1.1/SVG 2 reference-bearing attributes, then perform standards-based and independent-renderer comparisons. Do not claim 100% protocol coverage until the complete matrix has been executed and reviewed.

### feImage fragment target matrix — fourth slice

Expanded `feimage_reference_target_type_test.go` with three additional Render-level distinctions:

- A referenced `g` graphics container should render its child graphics.
- An unresolved same-document fragment should return an error, distinct from an existing but non-renderable resource target.
- An external-document URL is rejected under the current no-network resource policy, rather than being silently treated as a local fragment.

These are regression expectations committed to `main`; execution remains pending and must not be described as passing.

Next:
1. Run the focused `TestSVGFilterFeImage` suite and correct any assumptions exposed by execution.
2. Add equivalent `xlink:href` coverage and verify href precedence when both `href` and `xlink:href` are present.
3. Review SVG 2 `feImage` input/source semantics against the current fragment rendering path, including viewport, inherited style, opacity, and resource restrictions.
4. Resume the broader ID/URI matrix across `use`, paint servers, Marker, ClipPath, Mask, Filter, Gradient, and Pattern.

### feImage href compatibility matrix — fifth slice

Added two further regression cases:

- When both unprefixed `href` and legacy `xlink:href` are present, the unprefixed `href` is selected.
- When only `xlink:href` is present, the legacy reference remains usable.

The source audit confirms the current `filterImageHref` helper implements this precedence. The tests are committed but remain unexecuted locally.

Next:
1. Run the focused feImage tests and full Go suite when a local Go environment is available.
2. Check equivalent href precedence in other SVG reference-bearing elements; avoid assuming every element shares the same parsing helper.
3. Add malformed and percent-encoded fragment coverage to feImage's href matrix.
4. Continue protocol coverage from URI/reference semantics into SVG filter primitive attributes and value grammar.

### feImage fragment encoding and validation — sixth slice

Added Render-level coverage for URI fragment decoding:

- Percent-encoded hyphens resolve to the matching XML ID.
- Literal plus remains a literal plus; it is not decoded as form-urlencoded whitespace.
- Percent-encoded plus resolves to an ID containing plus.
- Percent-encoded UTF-8 resolves to a non-ASCII ID.
- Truncated and malformed percent escapes, plus percent-encoded invalid UTF-8, are rejected.

These tests exercise the end-to-end `feImage` path and the shared strict same-document fragment decoder. They are committed to `main`; execution has not yet been performed.

Next:
1. Run the focused `TestSVGFilterFeImage` tests and fix any discrepancies between test expectations and implementation.
2. Audit XML namespace-aware handling of `xlink:href` and ensure the parser's normalized attribute keys match these tests.
3. Apply the same encoded-fragment matrix to `use`, paint servers, Gradient, Pattern, Marker, ClipPath, Mask, and Filter.
4. Continue the filter primitive attribute/value grammar matrix, then compare behavior against SVG 1.1/SVG 2 specifications and independent renderers.

### feImage XLink namespace edge cases — seventh slice

Added two additional Render-level regression cases:

- An alternate namespace prefix bound to the XLink namespace (`legacy:href`) is normalized and accepted as the legacy `xlink:href` fallback.
- A present but empty SVG 2 `href` does not silently fall back to a valid `xlink:href`; attribute presence preserves SVG 2 precedence and the invalid reference is rejected.

This slice follows the source audit of `filterImageHref`: it checks key presence rather than non-empty value, then trims the selected value. The parser's namespace normalization is separately exercised by the alternate-prefix case.

Next:
1. Run the focused feImage test group when a Go runtime is available; the new cases are committed but not yet executed here.
2. Audit namespace handling for all href-bearing elements, especially external namespace attributes that must not be mistaken for XLink.
3. Extend precedence/fallback cases to Gradient, Pattern, `use`, and other reference-bearing SVG elements, distinguishing shared parser behavior from element-specific resolution.
4. Continue systematic SVG 1.1/SVG 2 coverage for filter primitive attributes, URI references, and invalid-value handling. Do not report protocol coverage as complete until the feature matrix and executable tests support that claim.

### Gradient and Pattern href namespace matrix — eighth slice

Added `reference_href_namespace_matrix_test.go` with four focused cases:

- Gradient accepts an XLink `href` using an alternate namespace prefix and inherits the referenced stops.
- Gradient ignores an `href` attribute from an unrelated namespace and retains its own stop content.
- Pattern accepts an alternate-prefix XLink `href` and inherits the referenced template content.
- Pattern ignores an unrelated namespace's `href` and does not inherit the referenced Pattern content.

The existing suites already cover SVG 2 `href` precedence, empty-`href` behavior for Gradient/Pattern, and alternate-prefix XLink handling for `use`. This slice closes a specific cross-element namespace gap rather than duplicating those cases.

Next:
1. Run the new namespace matrix and the existing Gradient/Pattern/use href suites when Go execution is available; fix any mismatches found.
2. Add the equivalent wrong-namespace and alternate-prefix matrix to Marker, ClipPath, Mask, and Filter reference consumers.
3. Verify namespace normalization against XML namespace URI semantics, including undeclared prefixes and prefix rebinding scopes.
4. Expand cross-element fragment decoding, malformed URI, external-document, missing-target, duplicate-ID, and cyclic-reference matrices.
5. Continue SVG 1.1/SVG 2 feature-by-feature coverage; the current tests are targeted regression slices, not evidence of 100% protocol coverage.

### SVG 2 empty href precedence in use — ninth slice

A source audit found a real consistency defect in both `use` reference consumers:

- `renderNode` selected `xlink:href` whenever the trimmed SVG 2 `href` value was empty.
- `nodeGeometryBounds` used the same value-based fallback.

This contradicted SVG 2 precedence semantics already enforced for Gradient, Pattern, and feImage: attribute presence is authoritative, including an explicitly empty value. Both consumers now select `xlink:href` only when the unprefixed `href` attribute is absent.

Added `use_href_empty_precedence_test.go` with two regressions:
- Render-level proof that `<use href="" xlink:href="#legacy-target"/>` does not instantiate the XLink target.
- Geometry-bounds proof that the same element does not inherit the legacy target's bounds (important for objectBoundingBox and clipping calculations).

Next:
1. Run the focused use href and geometry tests plus the complete Go suite when execution is available.
2. Audit other value-based href fallback sites; attribute-presence precedence must be consistent across every consumer.
3. Add percent-encoded and malformed fragment cases for Marker, ClipPath, Mask, and Filter URL references.
4. Continue the SVG 1.1/SVG 2 reference and value grammar matrix; do not infer full protocol coverage from these targeted fixes.

### feImage href attribute-presence regression matrix — tenth slice

The cross-consumer audit confirmed that Gradient, Pattern, and feImage already use attribute-presence precedence, while the recent use fix brought both rendering and geometry-bound calculation into line. The feImage helper filterImageHref explicitly documents this contract; this slice adds a focused table-driven regression suite so the behavior cannot silently regress.

Added filter_href_attribute_precedence_test.go covering:
- Non-empty SVG 2 href overriding XLink.
- Explicitly empty href suppressing XLink fallback.
- Whitespace-only href suppressing XLink fallback after trimming.
- XLink fallback only when SVG 2 href is absent.
- Both attributes absent.

Audit status:
- use: fixed in render and geometry-bound consumers; render/bounds regressions added.
- Gradient: attribute-presence precedence already implemented.
- Pattern: attribute-presence precedence already implemented.
- feImage: centralized helper already implements attribute-presence precedence; regression matrix added.
- Marker uses CSS marker references rather than href inheritance; continue with CSS URL grammar and fragment decoding coverage.
- ClipPath and Mask are resolved through the shared URL-reference pipeline; continue validating namespace and malformed-reference behavior at their consumer boundaries.

Next:
1. Add consumer-level rendering tests proving feImage explicit empty href does not load a valid XLink fallback target.
2. Inspect shared URL reference parsing for malformed escapes, whitespace, quoting, and CSS escapes across fill/stroke, clip-path, mask, filter, and marker properties.
3. Continue protocol coverage inventory against SVG 1.1 and SVG 2; no percentage-complete claim until measured by a traceable feature matrix.

### feImage empty href rendering and CSS URL escape conformance — eleventh slice

Added a consumer-level feImage rendering regression: when SVG 2 href is explicitly empty and xlink:href points to a valid red fragment, the filter output must remain transparent rather than loading the XLink target. This complements the helper-level attribute-precedence table from the previous slice.

Extended the shared CSS URL tokenizer matrix with:
- A hexadecimal CSS escape producing a non-ASCII Latin-1 identifier character.
- A six-digit CSS escape producing a supplementary Unicode code point.
- A simple CSS escape preserving punctuation.
- A layered CSS-escape then URI-percent-decoding case, exercising the required tokenization order.
- Invalid trailing backslash, escaped newline, surrogate, and out-of-range Unicode code points.

The shared parser already implements CSS escape tokenization before URI fragment decoding; this slice adds conformance regressions rather than changing that implementation. Marker, ClipPath, Mask, Filter, and paint properties still need consumer-level coverage for the common tokenizer. No protocol-wide coverage percentage is asserted.

Next:
1. Run the focused feImage empty-href render test and CSS URL tokenizer tests; correct any fixture or implementation mismatch.
2. Add equivalent escaped-fragment consumer tests for marker, clip-path, mask, filter, and paint-server references.
3. Continue the XML namespace URI and CSS URL syntax matrices, then inventory remaining SVG 1.1/SVG 2 feature gaps.

### CSS Unicode-escaped fragment consumer matrix — twelfth slice

Added `url_reference_css_unicode_consumer_render_test.go`, a rendering-level matrix using a non-ASCII XML ID (`café`) and a CSS hexadecimal escape (`\\E9`) in the URL fragment. The cases exercise Marker, ClipPath, Mask, Filter, and paint-server resolution through their real rendering consumers.

This complements the earlier tokenizer-level Unicode escape tests and the existing consumer smoke tests for quoted URLs and basic escaped identifiers. It is intended to detect consumers that bypass or inconsistently apply the shared CSS URL tokenizer. The test asserts visible red output at representative pixels; it does not claim exhaustive coverage of each element's full SVG grammar.

Next:
1. Execute the new consumer matrix together with the existing URL tokenizer and consumer render suites; adjust any renderer-specific fixture assumptions exposed by execution.
2. Add negative consumer cases for malformed CSS escapes and malformed percent-encoded fragments, verifying invalid references do not resolve unintended IDs.
3. Audit XML namespace handling for XLink by namespace URI, including prefix rebinding and undeclared prefixes.
4. Start a traceable SVG 1.1/SVG 2 feature inventory with explicit supported/partial/unsupported status and linked tests.

### Malformed URL consumer regressions and initial feature inventory — thirteenth slice

Added `url_reference_malformed_consumer_render_test.go`. Its ClipPath rendering cases use malformed percent encoding, surrogate/out-of-range CSS escapes, and escaped-newline input alongside decoy IDs. The expected behavior is that invalid references do not resolve those IDs and therefore do not clip the painted rectangle.

Started `docs/SVG_FEATURE_COVERAGE.md` as a traceable inventory. The first bounded section records XML namespace/QName behavior, XLink identity and href precedence, CSS URL tokenization/consumer resolution, URI fragment decoding, and feImage reference behavior, each with named test evidence. Broader SVG feature families are explicitly marked not yet inventoried. The inventory distinguishes targeted test coverage from full specification conformance and deliberately makes no percentage-complete claim.

Next:
1. Run the malformed ClipPath cases and all reference consumer/tokenizer tests; resolve any fixture or behavior failures.
2. Extend malformed-reference rendering coverage to Marker, Mask, Filter, and paint-server consumers.
3. Expand XLink prefix-rebinding and undeclared-prefix cases through use and feImage rendering consumers.
4. Grow the feature inventory into bounded SVG 1.1/SVG 2 feature checklists, beginning with paths, shapes, coordinate systems, and painting.


### Filter dependency analysis — L267 (2026-12-16)

Added source-level regressions for composed enclosing/target transforms and conservative fallback when an unsupported global-dependency producer (`feTile`) feeds a downstream multi-input primitive. The tests are authored but not executed. No renderer allocation behavior changed.

Next: L268 validates nested SVG viewport clipping and transform propagation through nested `svg`, `g`, and `use`, with paired analysis/Render fixtures. Keep destination-sized filter intermediates until the nested-transform and unsupported-dependency audit is complete.


### SVG protocol increment — L268 nested viewport Filter boundary

Added a public-`Render` regression for Filter output that extends outside a nested `svg` viewport. It checks default overflow clipping and the explicit `overflow="visible"` control. This is a targeted axis-aligned case; transformed viewport/use composition and Mask/clip ordering remain open. Test source is committed, not executed. Production rendering and intermediate allocation remain unchanged.

Next: cover transformed nested viewports and transformed `use` instances, then verify Filter output against Mask and clipPath boundaries before considering any allocation optimization.


### SVG protocol increment — L269 transformed nested viewport Filter

Extended the nested SVG Filter overflow regression to cover a translated nested viewport in both default-clipped and `overflow="visible"` modes. This adds a transformed public-`Render` case without changing production rendering. Translation is covered only; rotated/skewed and non-commuting transforms, `use` viewport integration, and combined nested-viewport/Mask/clipPath cases remain outstanding. Test source is committed, not executed.

Next: rotated nested viewport with non-commuting parent/child transforms, then Filter + Mask + clipPath composition at that boundary.


### SVG protocol increment — L270 rotated nested viewport Filter

Added a public-`Render` regression for Filter output crossing a 90-degree-rotated, non-square nested SVG viewport. It checks default viewport clipping and the explicit `overflow="visible"` control. Rotation coverage is targeted; arbitrary-angle, skew, non-uniform scale, transformed ancestor composition, and `use` viewport integration remain open. Test source is committed, not executed.

Next: combine a rotated nested viewport with a transformed parent, then add Filter + Mask + clipPath boundary composition coverage.


### SVG protocol increment — L271 transformed parent + rotated nested viewport

Added a public-`Render` regression composing a translated parent group and a rotated nested SVG viewport around Filter output. It checks the transformed viewport interior, the clipped exterior, and the `overflow="visible"` control. This covers one composed affine case only; non-commuting parent rotation/child translation, skew, non-uniform scale, and Mask/clipPath composition remain open. Test source is committed, not executed.

Next: exercise non-commuting parent/child transforms, then combine the nested viewport boundary with Mask and clipPath.


### SVG protocol increment — L272 non-commuting nested viewport transforms

Added a public-`Render` regression composing a parent-group rotation and child nested-SVG translation, with Filter output crossing the resulting viewport boundary. It checks default clipping and the `overflow="visible"` control. This is a targeted transform-order case; arbitrary affine stacks, skew, non-uniform scaling, and transformed `use` integration remain open. Test source is committed, not executed.

Next: combine Filter, Mask, and clipPath at a transformed nested viewport boundary, then test direct-versus-`use` rendering parity.


### SVG protocol increment — L273 Filter + Mask + clipPath at nested viewport

Added a Render-level composition fixture with Filter output constrained by a user-space Mask, a user-space clipPath, and the nested SVG viewport. Assertions target the visible intersection and representative excluded pixels. This is axis-aligned and targeted; transformed Mask/clip mapping and direct-versus-`use` parity remain open. Test source is committed but not executed.

Next: cover transformed ancestor/nested viewport composition, then test direct and `use`-instantiated rendering parity.


### SVG protocol increment — L274 translated ancestor effect composition

Added a Render-level Filter + Mask + clipPath + nested SVG fixture under a translated parent group. It checks the translated visible intersection and excluded pixels. This is translation-only coverage; rotated ancestor mapping and direct-versus-`use` parity remain open. Test source is committed but not executed.

Next: exercise the same effect stack under a rotated ancestor, then compare direct and `use`-instantiated nested SVG rendering.


### SVG protocol increment — L275 rotated ancestor effect composition

Added a Render-level Filter + user-space Mask + user-space clipPath + nested SVG fixture beneath a 90-degree rotated ancestor. It checks the transformed visible intersection, a clipPath-excluded point, and a point outside the rotated nested viewport. This is targeted right-angle coverage; arbitrary affine transforms and direct-versus-`use` parity remain open. Test source is committed but not executed.

Next: compare direct nested SVG rendering with equivalent `use`-instantiated content while retaining the same effect stack.


### SVG protocol increment — L276 direct/`use` nested SVG parity

Added a pixel-by-pixel comparison between direct nested SVG rendering and the same nested SVG effect stack instantiated from a symbol using `<use>`. The fixture combines Filter, user-space Mask, and user-space clipPath and compares the corresponding viewport pixels. Current coverage is 1:1 mapping only; transformed `<use>` and alternate viewBox scaling remain open. Test source is committed but not executed.

Next: exercise transformed `<use>` and non-default symbol/viewBox mappings while retaining the same effect stack.


### SVG protocol increment — L277 transformed `use` with non-default symbol viewBox

Added `TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects`. It compares direct nested-SVG rendering with a transformed `<use>` instance whose symbol has a non-1:1 `viewBox` to viewport mapping and `preserveAspectRatio="xMidYMid meet"`. The compared pixels include letterboxed viewport space and the existing Filter + user-space Mask + user-space clipPath stack.

This is a targeted affine-translation and meet-alignment parity case. It does not establish arbitrary rotation/skew of the `use` instance, `slice`/edge alignment, symbol geometry overrides, or all mask/clip unit combinations. Test source is committed but not executed; no production behavior change is claimed.

Next: add a non-commuting affine transform on the `use` instance and compare against the equivalent direct nested SVG, then cover `preserveAspectRatio="slice"` and symbol width/height overrides. Keep Filter intermediate allocation conservative until the parity matrix is executed and reviewed.


### SVG protocol increment — L278 non-commuting affine transforms on use

Extended `use_nested_svg_nondefault_viewbox_effect_parity_render_test.go` with `TestNonCommutingAffineUseMatchesDirectNestedSVGEffects`. The fixture applies a transform list containing rotation, skew, and translation to direct nested SVG content and its symbol-`use` counterpart, retaining the non-1:1 symbol viewBox mapping and Filter + user-space Mask + user-space clipPath stack. It compares corresponding viewport pixels.

This is an authored regression fixture, not an executed conformance result. The exact transform-list ordering, transformed viewport clipping, and pixel correspondence still require execution and review. It does not cover arbitrary transform origins, reflection, non-uniform scaling, `slice`, or symbol width/height override semantics.

Next: add `preserveAspectRatio="slice"` direct/use parity with edge alignments, then symbol width/height override cases. Execute the accumulated nested SVG/use test subset before changing renderer or Filter allocation behavior.


### SVG protocol increment — L279 symbol/use slice viewBox parity

Added `TestUseSymbolViewBoxSliceAlignmentMatchesDirectNestedSVGEffects` to `use_nested_svg_nondefault_viewbox_effect_parity_render_test.go`. It compares direct nested SVG rendering with a symbol-`use` instance using `preserveAspectRatio="xMaxYMax slice"`, retaining Filter + user-space Mask + user-space clipPath and comparing the complete nominal viewport including cropped regions.

The fixture is authored but not executed. It covers one edge-aligned slice case only; the remaining eight alignments, meet/none modes, transform-origin combinations, and symbol width/height overrides remain open.

Next: cover symbol/use viewport width and height override combinations, then run the focused nested SVG/use regression suite and fix any confirmed renderer discrepancies.


### SVG protocol increment — L280 symbol geometry size defaults and use overrides

Added `use_symbol_geometry_size_override_test.go` with `TestUseSymbolGeometrySizeDefaultsAndUseOverrides`. A symbol declares default `width="4" height="2"`; one `<use>` instance omits dimensions and another supplies `width="6" height="4"`. Pixel assertions check the default symbol viewport, the explicit use-size override, and representative exterior pixels.

This is authored targeted coverage and has not been executed. It does not yet cover one-axis-only overrides, percentages, zero/negative dimensions, CSS-versus-XML geometry handling, or viewBox alignment variants. No implementation conformance is claimed.

Next: add independent width-only and height-only override cases, then inspect and update the symbol/use sizing path to match SVG 2 geometry-property precedence. Run the focused tests before marking behavior covered.


### SVG protocol increment — L281 single-axis symbol size overrides

Extended `use_symbol_geometry_size_override_test.go` with `TestUseSymbolGeometrySingleAxisOverridesPreserveOtherSymbolDimension`. The symbol declares default dimensions 4×2; one use instance overrides only width (6×2 expected), while another overrides only height (4×4 expected). Pixel assertions check the expected blue regions and representative exterior points.

The fixture is authored but unexecuted. It does not establish percentage resolution, zero/negative sizing behavior, CSS geometry-property interaction, or all viewBox alignment combinations. No production behavior change or conformance pass is claimed.

Next: inspect the symbol instantiation sizing path and add percentage and zero-size cases, then execute the focused symbol/use suite when a runnable environment is available.


### SVG protocol increment — L282 percentage symbol geometry defaults

Added `TestUseSymbolPercentageGeometryDefaultsResolveAgainstContainingViewport` to `use_symbol_geometry_size_override_test.go`. The symbol declares 50% width and height, is instantiated without explicit use dimensions, and is expected to occupy half of the containing SVG viewport in each axis. Pixel checks cover the expected green region and representative outside points.

This is authored but unexecuted. Percentage reference-basis behavior still needs validation against the engine's viewport propagation and the SVG 2 geometry rules; no conformance pass is claimed. Percentage use overrides, nested viewport percentage bases, and zero/negative dimensions remain open.

Next: add zero-size and percentage override cases, then execute the focused symbol geometry suite and fix any confirmed implementation mismatch.


### SVG protocol increment — L283 zero-sized symbol/use viewport suppression

Added `TestUseSymbolZeroWidthOrHeightDisablesInstanceRendering` to `use_symbol_geometry_size_override_test.go`. The fixture checks independent zero-width and zero-height use instances, both of which must render no pixels, alongside a default-sized control instance that must remain visible.

The test is authored but unexecuted. Negative use dimensions are intentionally excluded from this increment because SVG 2 specifies that negative width/height values are invalid and ignored, whereas zero disables rendering. Next: add explicit negative-value fallback tests and correct the instance sizing path if they expose suppression instead of ignoring the invalid value.


### SVG protocol increment — L284 negative use dimension override fallback

Updated the symbol instantiation path so negative or malformed use-level width/height values are not copied onto the referenced symbol viewport; the symbol's own geometry dimension remains in effect. Added `TestUseSymbolNegativeDimensionsAreIgnoredAndSymbolDefaultsRemain` to check independent negative width and height overrides against visible symbol-default-sized instances.

This follows SVG 2's rule that negative use width/height values are invalid and ignored, unlike zero values which disable rendering. The implementation and regression test are committed but not executed. Unit parsing beyond the engine's currently supported numeric/percentage forms remains an open compatibility item.


### SVG protocol increment — L285 percentage use dimensions and single-pass resolution

Updated nested SVG viewport sizing to consume the already-resolved viewport dimensions rather than parsing percentage width/height a second time. This prevents percentage dimensions on a symbol instance from being scaled twice. Added `TestUseSymbolPercentageOverridesResolveOnceAndNegativePercentagesAreIgnored`, covering 50% use-level width/height overrides and negative percentage values falling back to the symbol's declared 4×2 dimensions.

The production change and test are committed but unexecuted. This sizing path is shared by nested SVG viewports, so regression execution must include existing nested-SVG percentage tests as well as the new symbol/use fixture. CSS geometry properties and additional length units remain open.


### SVG protocol increment — L286 percentage positioning on `<use>`

Fixed `<use>` instance positioning so percentage `x` and `y` are resolved against the current containing SVG viewport rather than being parsed as plain numbers (which silently treated percentages as zero). The renderer now uses the active viewport dimensions, with the existing destination-derived fallback when no viewport scope is available. Added `TestUseSymbolPercentageXAndYResolveAgainstContainingViewport` for 25% and 50% positions in a 16×8 viewBox.

Implementation and regression source are committed but unexecuted. The current change covers presentation-attribute values parsed by the renderer; CSS geometry-property cascade and nested viewport reference-basis cases remain open. Next: test `<use>` percentage positioning inside a nested SVG with a non-default viewBox and verify x/y are resolved in the nearest ancestral viewport's user coordinate system.


### SVG protocol increment — L287 nested viewport percentage reference

Added `TestUsePercentagePositionUsesNearestNestedSVGViewBox` to cover a symbol use instance positioned at 50%/50% inside a nested SVG with a non-default 16×8 viewBox mapped into an 8×4 viewport. The fixture checks the expected transformed lime pixels and representative transparent exterior pixels.

This test is authored but unexecuted. It specifically targets propagation of the nearest viewport's user-space dimensions through the nested SVG scope; it does not yet cover nested viewBox origins, rotated/skewed parent transforms, or percentage positions with CSS geometry properties. Next: cover non-zero viewBox origins and transformed nested viewport coordinate propagation.


### SVG protocol increment — L288 non-zero nested viewBox origin

Added `TestUsePercentagePositionWithNonZeroNestedViewBoxOrigin`. The nested viewport uses `viewBox="10 20 16 8"`; the referenced symbol is positioned with percentage x/y values chosen to exercise the viewBox width/height basis while the viewBox translation is non-zero. Assertions check the expected yellow instance region and transparent exterior points.

This is a regression fixture only and remains unexecuted. It distinguishes percentage distance (based on viewBox width/height) from the viewBox min-x/min-y translation. Next: exercise the same path with transforms on the nested SVG and its ancestors, then check ordinary referenced SVG width/height semantics.


### SVG protocol increment — L289 transformed nested viewport positioning

Added `TestUsePercentagePositionComposesWithNestedSVGTransform`. It combines a non-zero nested viewBox origin, percentage `<use>` x/y, a translate on the nested SVG viewport, and a translate on an ancestor group. The expected red instance region checks that percentage resolution occurs in the nested viewport user coordinate system and the resulting geometry composes with ancestor and viewport transforms.

The test is authored and committed but unexecuted. Rotation/skew, clipping boundaries, and CSS geometry-property cascade are still open. Next: cover rotation/skew and clipping, then verify width/height have no viewport effect when `<use>` references an ordinary graphics element.


### SVG protocol increment — L290 rotate/skew composition for percentage `<use>` positions

Added `TestUsePercentagePositionComposesWithRotateAndSkewTransforms`. The fixture exercises percentage x/y inside two transformed ancestor groups: one combines translate+rotate(90), the other translate+skewX(10). It checks representative interior blue pixels and transparent exterior points, ensuring use-position translation participates in the ancestor CTM rather than being applied in an unrelated coordinate space.

The test is committed but unexecuted. Exact transform-order and edge rasterization remain runtime verification items. Next: cover nested SVG viewport clipping at the transformed edges and then verify that width/height on `<use>` do not create a viewport when the referenced node is an ordinary graphics element.


### SVG protocol increment — L291 nested SVG viewport overflow clipping

Added `TestNestedSVGViewportClipsOverflowByDefaultAndHonorsVisible`. The fixture paints a child rectangle extending beyond a 4×3 nested SVG viewport. It asserts that the default nested viewport clips the excess on all four edges, while explicit `overflow="visible"` preserves the outside pixels. Inspection confirmed that the renderer already has a `compositeNestedSVGViewport` clipping path; this increment adds focused regression coverage rather than changing production behavior.

The test is committed but unexecuted. Transformed viewport clip edges, explicit `overflow="hidden"`/`scroll`, and root-vs-nested SVG distinctions remain to be tested. Next: test clipping after viewport transforms and continue with `<use>` references to ordinary graphics elements.


### SVG protocol increment — L292 use dimensions on ordinary graphics targets

Added `TestUseWidthAndHeightDoNotResizeReferencedGraphicsElement`. A referenced `<rect>` has a native 2×2 geometry while its `<use>` instance supplies width=6 and height=4. Assertions verify that only the x/y translation is applied and that the referenced rectangle retains its native dimensions. The renderer currently applies use width/height overrides only when cloning a referenced `<symbol>` into an SVG viewport, so no production change was required.

The test is committed but unexecuted. CSS geometry-property cascade, explicit zero/negative dimensions on ordinary targets, and nested use chains remain open. Next: test nested `<use>` inheritance and dimension overrides.


### SVG protocol increment — L293 nested use and symbol viewport inheritance

Added `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`. The outer `<use>` references an inner `<use>`; the inner instance references a `<symbol>` and supplies its own x/y and 3×2 viewport override. Assertions verify that the two translations compose, the inner symbol viewport controls the rendered size, and width/height on the outer use do not resize its referenced `<use>` (which does not itself establish a viewport).

This is a regression-coverage increment; no production change was made. The test is committed but unexecuted. Remaining work includes percentage dimensions through nested use chains, transform composition, and style/context inheritance.


### SVG protocol increment — L294 percentage geometry through nested use

Added `TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport`. Both outer and inner `<use>` positions use percentages, and the inner use supplies percentage width/height for the referenced symbol. Pixel assertions cover the expected combined position and 8×4 symbol viewport, and verify that outer width/height do not resize the referenced `<use>` element.

No production change was made. The test is committed but unexecuted; next coverage targets transform composition and context-style inheritance through the same nested reference chain.


### SVG protocol increment — L295 nested use transform composition

Added `TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder`. The outer use contributes its own translation and x/y placement; the referenced inner use contributes a rotate transform and its own x/y placement; the symbol contributes a 2×1 rectangle. Pixel assertions verify the resulting rotated footprint and nearby transparent pixels. Inspection shows transforms are accumulated through the use instance matrix before the referenced node's own transform and nested use translation; this increment adds a focused regression test without changing production code.

The test is committed but unexecuted. Next: cover context-fill/context-stroke and inherited style through nested use instances.

### SVG protocol increment — L296 nested-use context paint inheritance

Added `TestNestedUseInheritsComputedPaintForContextFillAndContextStroke`. The outer `<use>` supplies blue fill and red stroke, references an inner `<use>`, and the inner instance renders a symbol rectangle using `context-fill` and `context-stroke`. Pixel assertions cover the inherited blue interior, red outline, and transparent exterior.

The fixture is authored and committed but not executed. It is one nested-use inheritance case only; explicit inner-use paint overrides, paint-server inheritance, broader computed-style properties, and renderer parity remain open. Next: test nearest-use context override behavior and explicit inner paint values, then run the focused nested-use/context-paint tests.

### SVG protocol increment — L297 nearest nested-use context override

Added `TestNestedUseContextPaintUsesNearestExplicitUsePaint`. The inner `<use>` explicitly supplies green fill and yellow stroke, while the outer `<use>` supplies blue/red. The symbol uses `context-fill` and `context-stroke`; assertions target the nearest inner use's paints.

The test is authored and committed but not executed. It covers solid-color nearest-context selection only. Next: cover context paint-server references and invalid/cyclic references through nested use, then execute the accumulated context-paint subset.

### SVG protocol increment — L298 context-fill gradient paint server

Added `TestNestedUseContextFillPreservesGradientPaintServer`. The use instance supplies a linear-gradient fill, while the referenced symbol paints its geometry with `context-fill`. Pixel samples check the red and blue ends of the gradient, guarding against losing the paint-server reference during context propagation.

The test is authored and committed but not executed. Next: cover context-stroke gradients and userSpaceOnUse paint-server coordinate frames.

### SVG protocol increment — L299 context-stroke gradient paint server

Added `TestNestedUseContextStrokePreservesGradientPaintServer`, complementing L298's context-fill gradient fixture. A use-provided linear gradient is consumed through `context-stroke` in the referenced symbol, with pixel checks at opposite ends of the stroke.

Committed but not executed. Next: verify userSpaceOnUse gradient coordinates through transformed use instances.

### SVG protocol increment — L300 userSpaceOnUse context gradient frame

Added `TestUseContextFillUserSpaceGradientTracksUseTranslation` to exercise a userSpaceOnUse gradient passed through `context-fill` into a symbol instantiated at a translated use position. The test checks gradient direction at both ends of the translated instance. Committed, not executed. Next: nested use and additional transform composition.

### SVG protocol increment — L301 nested use transform inheritance

Added `TestNestedUseContextFillUserSpaceGradientPreservesOuterTransform`, covering a translated/scaled outer use, an intermediate wrapper symbol with a nested use, and a final `context-fill` consumer of a userSpaceOnUse gradient. Three horizontal samples assert the gradient progression. Committed, not executed; next cover context-stroke and rotation.

### SVG protocol increment — L302 rotated context gradient

Added `TestUseContextFillUserSpaceGradientFollowsRotation`, exercising a userSpaceOnUse gradient passed through context-fill to a symbol instantiated by a translated 90-degree-rotated use. Top/bottom pixel samples assert the transformed gradient direction. Committed, not executed; next cover rotated context-stroke and Pattern context paints.

### SVG protocol increment — L303 rotated context-stroke

Added `TestUseContextStrokeUserSpaceGradientFollowsRotation`, complementing L302's context-fill rotation case. The fixture applies a userSpaceOnUse gradient to a horizontal symbol path via context-stroke, then rotates the use instance and samples the resulting vertical stroke. Committed, not executed; next cover Pattern context paints.

### SVG protocol increment — L304 nested Pattern context-fill

Added `TestNestedUseContextFillPreservesPatternPaintServer`, exercising a Pattern paint server supplied by an outer use and consumed as context-fill after a wrapper's nested use. Red tile stripes and transparent gaps assert preservation of Pattern semantics. Committed, not executed. Next: nested context-stroke Pattern, then transformed Pattern coordinate frames.

### SVG protocol increment — L305 nested Pattern context-stroke

Added `TestNestedUseContextStrokePreservesPatternPaintServer`, the stroke counterpart to L304. A nested use leaf path receives a userSpaceOnUse Pattern through context-stroke; blue stripes and transparent gaps assert paint-server preservation. Committed, not executed. Next: transformed nested Pattern coordinate frames.

### SVG protocol increment — L306 translated Pattern context frame

Added `TestNestedUseContextFillPatternTracksTranslatedInstance`, covering a userSpaceOnUse Pattern inherited through context-fill across a nested use chain with an outer translation. Painted stripes and transparent gaps assert the expected tile phase. Committed, not executed. Next: rotated context-stroke Pattern and transform composition.

### SVG protocol increment — L307 rotated Pattern context-stroke

Added `TestNestedUseContextStrokePatternTracksRotatedInstance`, covering a Pattern stroke inherited through context-stroke by a nested-use leaf after a 90-degree outer rotation. Blue stripe and transparent-gap samples assert the transformed Pattern phase. Committed, not executed. Next: non-commuting Pattern/instance transform composition.

### SVG protocol increment — L308 Pattern/use transform composition

Added `TestNestedUseContextFillPatternComposesPatternAndUseTransforms`, combining Pattern `patternTransform`, nested-use scale, and outer-use translation while the leaf consumes the paint through context-fill. Pixel samples target stripe coverage and gaps. Committed, not executed; next cover non-commuting transforms and context-stroke.


### SVG protocol increment — L309 non-commuting Pattern and nested-use transforms

Added two exact image-parity regressions in `use_context_paint_pattern_transform_nested_href_render_test.go`:
- `TestNestedUseContextFillPatternNonCommutingTransformsMatchDirectPaint`
- `TestNestedUseContextStrokePatternNonCommutingTransformsMatchDirectPaint`

Each compares a direct Pattern-painted target against an equivalent nested-`<use>` target consuming the same paint server through `context-fill` or `context-stroke`. The fixtures combine Pattern `patternTransform` translation/rotation/non-uniform scaling with a separately composed nested-use skew and outer translation/rotation. Whole-image pixel equality avoids relying on a few hand-picked samples.

Status: regression source committed; not executed. This does not establish implementation correctness or independent renderer parity. Next: execute these tests and the accumulated Pattern/context-paint suite; investigate any mismatch before expanding to nested SVG viewport boundaries and inherited Pattern transforms.


### SVG protocol increment — L310 Pattern transform inheritance through href

Added two whole-image pixel-parity regressions in `use_context_paint_pattern_transform_nested_href_render_test.go`:
- `TestPatternHrefInheritsPatternTransformFromReferencedPattern` checks that a derived Pattern with no local `patternTransform` renders equivalently to its referenced base Pattern.
- `TestPatternHrefLocalPatternTransformOverridesReferencedValue` checks that a locally specified transform takes precedence over the referenced Pattern's transform while inherited content and units remain available.

Both compare rendered output against an explicit equivalent Pattern definition, rather than sampling a few selected pixels.

Status: authored and committed; not executed. No claim of complete Pattern href conformance or renderer parity. Next: execute L309–L310 and the existing Pattern href suite; then audit multi-hop Pattern href chains, cycle handling, and transform-list parsing/ordering.


### SVG protocol increment — L311 multi-hop Pattern href and cycle boundary

Added two focused Pattern-reference regressions in `use_context_paint_pattern_transform_nested_href_render_test.go`:

- `TestPatternHrefMultiHopInheritsTransformGeometryAndChildren` compares a directly referenced Pattern with an equivalent two-hop href chain. It exercises inherited user-space tile geometry, content, and a non-commuting Pattern transform as one rendered image.
- `TestPatternHrefCycleTerminatesWithoutPainting` checks that a mutual Pattern href cycle terminates and fails closed to transparent output instead of recursing or producing partial paint.

Status: regression source and this record are committed together; execution and independent renderer comparison remain outstanding. Next: inspect SVG 2 Pattern template rules for which attributes and children inherit at each hop, add local-override cases at intermediate and leaf nodes, then run the focused Pattern href/context-paint suite when a local Go environment is available.


### L312 — Pattern href 属性覆盖优先级与内容替换（2026-12-16）

新增四项逐像素对照回归：

- `TestPatternHrefIntermediateNodeOverridesInheritedAttributes`：中间 Pattern 节点覆盖 `width` 与 `patternTransform`，末端节点继续继承。
- `TestPatternHrefLeafOverridesIntermediatePatternTransform`：叶节点的 `patternTransform` 覆盖中间节点与基础节点。
- `TestPatternHrefLeafChildrenReplaceInheritedPatternContent`：叶节点提供子元素时使用叶节点内容，而不是叠加基础内容。
- `TestPatternHrefMiddleChildrenReplaceBasePatternContent`：中间节点提供内容后，末端空节点沿链继承该内容。

每项均与等价的显式 Pattern 定义比较整张图像。测试源已提交，尚未执行；不能据此宣称当前实现通过。下一步覆盖 `patternUnits`、`patternContentUnits`、`x/y/width/height` 的独立继承与覆盖，并审查无效及外部 href。


### SVG protocol increment — L313 Pattern units and geometry inheritance

Added six whole-image parity regressions for independent `patternUnits` and `patternContentUnits` overrides, and independent overrides of `x`, `y`, `width`, and `height`. Each derived Pattern is compared with an explicit equivalent definition to ensure unrelated attributes continue to inherit through `href`.

Status: tests and tracking docs committed but not executed. Production resolver currently copies the enumerated template attributes independently; this increment is intended to validate behavior, not claim a discovered implementation fix. Next: mixed-depth combinations, percentage coordinates, and invalid-value/default handling.


### SVG protocol increment — L314 Pattern multi-hop, viewBox, percentages, and external href

Added four end-to-end image parity regressions:
- mixed overrides distributed across a three-node Pattern href chain;
- inherited viewBox remaining authoritative when the leaf overrides patternContentUnits;
- userSpaceOnUse percentage geometry inherited and resolved against the active viewport;
- a self-contained Pattern retaining its own content when its optional href is external.

These tests are authored but unexecuted. They do not establish passing conformance or change the measured coverage percentage. Next: execute focused tests when a local Go runtime is available; add invalid/missing href and malformed geometry cases only after verifying expected SVG 2 fallback behavior.


### SVG protocol increment — L315 Pattern href fallback and failure boundaries

Added four pixel-parity regressions for a missing local target, a self-reference, legacy XLink fallback when SVG 2 href is absent, and the rule that an explicitly present empty SVG 2 href does not fall back to XLink. Existing mutual-cycle coverage remains in L311.

All four new tests are authored but unexecuted. Code inspection confirms the resolver currently distinguishes href-attribute presence from its value and only uses xlink:href when href is absent; this increment locks that behavior down without claiming execution or a production fix. Next: verify malformed fragment parsing and invalid geometry/default handling against SVG 2 before extending assertions.


### SVG protocol increment — L316 Pattern geometry boundaries

Added four image-parity regressions covering objectBoundingBox percentage/fraction equivalence, negative objectBoundingBox offsets, zero tile width disabling paint, and negative tile height invalidating the Pattern. SVG 2 specifies that objectBoundingBox percentages correspond to fractions (50% = 0.5), permits numeric offsets outside [0,1], and defines zero width/height as disabling rendering while negative width/height is an error. No production change was made in this increment; tests remain unexecuted.


### SVG protocol increment — L317 inherited Pattern percentages across nested viewports

Added a whole-image parity regression that reuses one href-inherited Pattern definition in two nested SVG viewports with different viewBox extents. The inherited percentage-based x/y/width/height must resolve against each active viewport independently and match equivalent explicit per-viewport definitions. Existing focused tests already cover non-zero viewBox origins, meet/slice alignment, transformed nested viewports, and multi-level viewBox/preserveAspectRatio inheritance; this increment composes those behaviors with href reuse. The new regression is authored but unexecuted.


### SVG protocol increment — L318 reverse-order viewBox / preserveAspectRatio inheritance

Added a pixel-parity regression for the reverse attribute-provider order: the base Pattern supplies content and an initial viewBox, the middle href node overrides viewBox, and the leaf overrides preserveAspectRatio. The inherited chain is compared with a fully explicit Pattern carrying the effective attributes. This complements the existing test where the middle node overrides preserveAspectRatio while viewBox comes from the base. The new regression is authored but unexecuted; no production defect has yet been confirmed.


### SVG protocol increment — L319 negative Pattern viewBox fallback

SVG 2 states that a negative viewBox width or height invalidates the viewBox and it must be treated as if it were not specified; zero width or height instead disables rendering. Fixed both ordinary and contextual Pattern rendering paths so negative extents fall back to the no-viewBox content coordinate behavior, while zero extents remain non-rendering. Added whole-image parity regressions for negative width, negative height, and the contextual patternContentUnits path. Tests are authored but unexecuted; CI remains intentionally out of scope.


### SVG protocol increment — L320 preserveAspectRatio grammar and invalid-value fallback

Updated Pattern preserveAspectRatio parsing to follow SVG 2 grammar: removed the legacy `defer` token, accept the optional meetOrSlice token with `none` (where it has no effect), and use the initial value `xMidYMid meet` for invalid values rather than suppressing the entire Pattern. Added pixel-parity regressions for removed defer syntax, an invalid mode, excess tokens, and `none slice`. Tests are authored but unexecuted.


### Test suite organization — Pattern href consolidation (2026-12-16)

Consolidated the previously fragmented Pattern href test files by behavior rather than keeping one-file-per-case:
- `pattern_href_inheritance_test.go`: template attribute inheritance, child replacement, style context, and coordinate-unit combinations (7 former files).
- `pattern_href_references_test.go`: href precedence/fallback, invalid targets, cycles, depth limits, and initial values (9 former files).
- `pattern_href_transforms_test.go`: CSS and multi-level transform inheritance (3 former files).
- `pattern_href_multilevel_viewbox_render_test.go`: multi-level viewBox, preserveAspectRatio, negative viewBox extents, and content-units interactions (absorbed the separate viewBox/content-units file).

This is a test-file organization-only change: test functions and their coverage intent are preserved; no test logic is intentionally removed. Test execution and gofmt have not been run in this environment. Follow-up consolidation will target other genuinely cohesive families (for example, Pattern viewBox geometry and Pattern context-cache lifecycle) rather than indiscriminately combining unrelated tests.


### Test suite organization — Pattern viewBox slice consolidation (2026-12-16)

Grouped 16 previously one-case Pattern viewBox slice files into two cohesive files:
- `pattern_viewbox_slice_geometry_test.go`: alignment, clipping, clipPath/filter/mask composition, and nested content transforms (8 former files).
- `pattern_viewbox_slice_render_test.go`: tile aspect/scale, nested group transform, vertical/horizontal alignment, and rotated/skewed target rendering (8 former files including the existing render file).

Together with the Pattern href cleanup, 37 small files have been reduced to 6 cohesive files across these two related conformance families. Test functions were moved, not intentionally removed. Tests and gofmt have not been run; compilation verification remains pending.

## L321 — feImage data URI scheme normalization (2026-12-16)

Fixed a validation/execution mismatch: feImage validation accepted the case-insensitive data: URI scheme, while execution recognized only lowercase data:. Execution now uses the shared isSVGDataURI helper. Added a public-render regression in the existing filter_image_test.go for lowercase, uppercase, and mixed-case scheme spellings.

Evidence status: implementation and test source committed, not executed. Independent renderer comparison remains pending. This is a narrow URI-scheme correction, not complete feImage or image-resource URI conformance. Next audit scheme normalization and URI decoding consistently across ordinary image, feImage, and same-document references.

### L321 follow-up — all duplicated feImage execution branches

A whole-file audit found seven additional copies of the case-sensitive data: check in filter.go beyond the first L321 execution site. All seven now use isSVGDataURI, so the duplicated Filter execution variants share case-insensitive scheme handling. Regression coverage remains in filter_image_test.go. Source committed; Go tests not run and per-variant execution not independently verified. Continue with href/xlink precedence and local-fragment parsing across Gradient, Pattern, use, Marker, ClipPath, and Mask.

### SVG protocol increment — L322 use href presence precedence

Aligned background dependency traversal for use with SVG 2 href-over-XLink precedence: an explicitly present empty href no longer falls back to xlink:href. Added paired direct tests in background_filter_inputs_test.go for empty href and absent href. Code and tests committed; Go execution remains pending.

### SVG protocol increment — L323 ordinary image href precedence

Aligned ordinary SVG image href selection with SVG 2: an explicitly present empty href suppresses xlink:href fallback. Added a public-render regression in image_element_test.go; existing XLink-only coverage remains in the same module test file. Source and tests committed; execution pending.

### L324 — data URI metadata case matrix

Added a consolidated decoder regression covering case-insensitive RFC 2397 scheme, image MIME, and base64 marker handling. Parser already normalizes the header; no production change was needed. Execution remains pending.


### L325 — strict feImage Base64 validation

Reject non-canonical Base64 payloads, including embedded line breaks and non-zero trailing pad bits. Add focused regression cases to the existing data-URI decoder test module. Go test execution remains pending.


### L326 — ordinary image Base64 strictness

Apply the same strict Base64 and line-break rejection policy to embedded ordinary image resources and embedded SVG documents, with regression coverage consolidated in image_element_test.go. Runtime verification remains pending.


### L327 — feImage MIME parameter coverage

Add focused MIME parameter and metadata-casing regression cases to the existing filter image validation test module. Runtime verification remains pending.


### L328 — feImage URI plus-sign semantics

Preserve literal plus signs in non-Base64 feImage data URIs using URI path-unescaping semantics; keep malformed percent-escape regression coverage consolidated in the existing test file. Runtime verification pending.


### SVG protocol increment — L329 ordinary image percent-encoded Data URI payloads (2026-12-16)

Aligned ordinary raster `image` Data URI decoding with the non-Base64 RFC 2397 payload form already supported by `feImage`. PNG/JPEG/GIF payloads are decoded with URI path semantics (literal plus preserved), with encoded and decoded byte bounds, malformed-percent rejection, and unchanged MIME/format validation. Embedded SVG documents remain on their budgeted Base64-only path for now. Regression coverage is consolidated in `image_element_test.go`; no new test file was created.

Status: source and regression commits are present on main. Go tests, gofmt, and independent renderer comparison have not been run. Next: inspect embedded SVG document percent-decoding and byte-budget design, then test shared size boundaries across ordinary image and feImage.


### SVG protocol increment — L330 embedded SVG percent-encoded Data URI payloads

Extend the ordinary `image` resource decoder so `image/svg+xml` accepts RFC 2397 percent-encoded payloads as well as strict Base64. Preserve pre-decode size bounds and reserve decoded source bytes against the embedded-SVG render budget before parsing. Keep nested image rejection, reference-cycle checks, and pixel accounting. Regression cases remain in `image_element_test.go`.

Status: implementation and test source committed on main; execution, gofmt, and independent renderer comparison pending. Next: audit default Data URI media type and MIME parameter parsing, then add shared boundary tests for image/feImage.


### SVG protocol increment — L331 Data URI MIME metadata

Lock MIME parameter handling, media-type case normalization, Base64 marker case-insensitivity, and RFC 2397 omitted-media-type behavior with regressions in the existing image test module. No production change in this increment. Runtime verification pending.


### SVG protocol increment — L332 feImage Data URI MIME parity

Cover RFC 2397 default text media type rejection and MIME parameters for feImage in the existing filter image test module. Preserve separate byte/pixel budgets; assess a shared MIME metadata parser as the next refactor. Runtime verification pending.


### SVG protocol increment — L333 shared Data URI metadata parsing

Centralize Data URI header parsing while preserving distinct resource budgets and decode paths. Next audit: fragment URI percent-decoding and external-resource rejection consistency. Runtime verification pending.


### SVG protocol increment — L334 fragment identifiers and href precedence

Test same-document fragment decoding and SVG2 href-over-xlink:href precedence. Next inspect call sites to ensure the helper's semantics are applied consistently to all applicable reference-bearing elements, not just filter image handling.


### SVG protocol increment — L335

Added integration coverage proving that `<use>` resolves percent-encoded punctuation and UTF-8 fragment identifiers to actual rendered elements. Next audit inconsistent empty-`href` fallback behavior across reference-bearing elements before broadening URI resolution.


### SVG protocol increment — L336

Corrected a contradictory <use> test expectation and documented the cross-element audit. Keep SVG2 href authoritative whenever present; use xlink:href only when href is absent. Next add integration tests for Gradient and Pattern inheritance with empty and missing href, then audit <image> and <feImage> attribute edge cases.


### SVG protocol increment — L337

Added empty-href versus xlink:href regression coverage for Gradient and Pattern. Next audit <image> and <feImage> for the same attribute-presence semantics, malformed/empty fragments, and resource-budget cleanup. Runtime execution remains pending.


### SVG protocol increment — L338

Added an `feImage` integration test for empty SVG2 href versus valid XLink fallback, including temporary-pixel-budget stability on rejection. Existing `<image>` tests already cover the same attribute precedence. Next: inspect fragment validation and malformed URI handling across both resource paths, then audit nested SVG image budget release. Go execution remains pending.


### SVG protocol increment — L339 feImage Data URI case normalization

Added an end-to-end regression in the existing `feimage_reference_target_type_test.go` for uppercase `DATA:` and `IMAGE/SVG+XML` metadata with a percent-encoded embedded SVG payload. The fixture verifies the rendered pixel, covering case-insensitive scheme and MIME handling through the complete feImage path. No new test file was created.

Status: test and conformance-plan commits are present on `main`. Local Go tests, gofmt, and independent renderer comparison remain unverified. Continue with feImage fragment target categories and nested reference-stack/cycle behavior; consolidate related cases in the existing feImage test files. GitHub Actions runner allocation remains waived and is not a passing result.


### SVG protocol increment — L340 feImage fragment target categories and cycle safety

Added end-to-end coverage in the existing feimage_reference_target_type_test.go for rendering a fragment that targets a use instance and for safely terminating a nested feImage/filter cycle. Related target-type, URI, and reference-stack regressions remain grouped in the existing feImage test module; no new test file was created.

Status: test source and conformance-plan entry committed on main. Go tests and independent renderer comparison remain unverified. Next inspect nested feImage/use references and successful reuse after nested rendering, with particular attention to reference-stack and temporary-surface cleanup. CI runner allocation remains waived, not passed.


### SVG protocol increment — L341 feImage nested-render lifecycle

Added regression coverage in the existing feimage_reference_target_type_test.go proving that failed nested rendering releases its temporary surface and active reference-stack entry, and that a successfully rendered fragment can be reused by a later feImage primitive in the same filter. The tests stay with the existing feImage target/URI test module; no new file was created.

Status: tests and conformance-plan entry committed on main. Go tests, gofmt, and independent renderer comparison remain unverified. Continue auditing nested feImage/use/embedded-SVG resource interactions and budget cleanup. CI runner allocation remains waived, not passed.


### Test suite file consolidation — 2026-12-16

Reduced root-level Go test files by merging related cases into module-level files, without changing test bodies or creating one-file-per-case tests. Consolidated modules include filter, background, pattern, path, clip, mask, marker, XML, URL references, color, use, nested SVG/use, gradient, and paint. Source files were removed only after their test declarations and imports were incorporated into the destination module file. A duplicate-name audit found three already-present filter cases repeated by earlier consolidation; identical duplicate declarations were removed, leaving one copy of each.

Repository tree after consolidation: 997 entries total, 955 root-level entries, and 928 root-level *_test.go files (down from 1,111). The directory now fits below the 1,000-entry listing cap. Go test execution and gofmt remain unverified in this workflow; no CI result is claimed. Continue consolidating remaining same-module tests carefully, checking for tests already embedded in aggregate files before moving source files.


Follow-up audit: the paint fallback grammar test that had been placed in the URL-reference aggregate was moved into paint_test.go, where it belongs. The aggregate-file scan now reports no duplicate Test/Benchmark/Fuzz function names across the 14 consolidated module files. This is a first consolidation pass, not a claim that every remaining filter/background/pattern test file has already been merged; further same-module batches remain planned.

### Test suite consolidation — Filter input-region bounds (L343, 2026-12-16)

Merged three focused Filter input-bounds test files into the existing `filter_test.go` suite, covering offset/blur/morphology, convolution/displacement primary and secondary inputs, and drop-shadow bounds. Updated the old unsupported-dependency test so it no longer expects the now-analyzed `feConvolveMatrix` and `feDisplacementMap` primitives to fall back. The aggregate now has 210 test functions; no new test file was added. The three original files were removed after their test bodies were incorporated. GitHub source changes are confirmed; local gofmt, Go tests, and renderer comparisons remain unrun and are not claimed as passing.

### Test suite consolidation — Filter dependency graph and displacement (L344, 2026-12-16)

Merged `filter_dependency_plan_test.go`, `filter_primitive_input_region_in2_test.go`, and `filter_displacement_map_bounds_test.go` into the existing `filter_test.go`. The 26 test functions were preserved without duplicate declarations. The Filter aggregate now contains 236 test functions. Repository tree is 991 entries total, 949 root entries, with 922 root-level Go test files. Go formatting, local tests, and renderer comparison remain unrun; no passing status is asserted.

### Test suite consolidation — Filter primitive-region families (L345, 2026-12-16)

Merged four related test files into `filter_test.go`: input-independent/dual-input and single-input region families, named/default input subregions, and public rendering regressions for merge, tile, and displacement-map subregions. All 29 test functions were retained without duplicate declarations. The Filter aggregate now contains 265 test functions. Repository tree: 987 entries total, 945 root entries, 918 root-level Go test files. gofmt, Go tests, and reference-renderer comparisons remain unrun and are not claimed as passing.

### Test suite consolidation — SVG arc and turbulence (L346, 2026-12-16)

Merged eight arc-focused files into `path_bounds_test.go` (18 test functions added; 51 total), and fifteen turbulence-focused files into `filter_turbulence_test.go` (39 test functions added; 49 total). The merges cover numerical arc precision/bounds/flags/radii and turbulence alpha, color-space, numeric-domain, region, stitch, and W3C-reference behavior. All 23 original files were deleted after incorporation; no duplicate function names were found in either aggregate and no new files were added. Repository tree: 964 entries total, 922 root entries, 895 root-level Go test files. Formatting, Go tests, and renderer comparisons remain unrun.

### Test suite consolidation — feConvolveMatrix (L347, 2026-12-16)

Created `filter_convolve_test.go` and consolidated all eighteen `filter_convolve_*_test.go` files into it, preserving 31 test/benchmark/helper function declarations with no duplicate function names. Retained coverage includes parsing/defaults, kernel order/list, target/divisor bounds, kernelUnitLength, edge modes, preserveAlpha, color space, region clipping, and public rendering. All 18 source files were deleted after aggregation. Repository tree: 947 entries total, 905 root entries, 878 root-level Go test files. Aggregate sizes by test count: path bounds 51, turbulence 49, convolve 31. Formatting and test execution remain unverified.


## Phase L44 — Radial gradient focal radius and invalid-value matrix (planned 2026-12-16)

The next protocol-focused slice is documented in [`SVG_CONFORMANCE_PHASE_L44.md`](SVG_CONFORMANCE_PHASE_L44.md). The renderer currently resolves `cx/cy/r/fx/fy` but does not model SVG 2 `fr`; this leaves the focal-circle start geometry and its template inheritance unsupported. L44 will implement `fr` (default zero), href inheritance/override, and bounded focal-circle interpolation, with all new regressions kept in the existing `gradient_test.go`. The negative `r/fr` matrix will preserve the SVG Working Group's radial-gradient-specific resolution and distinguish direct values from template-inherited values rather than applying a generic fallback rule.

Acceptance requires pixel regressions, unchanged `fr=0` behavior, bounded numeric handling, gofmt, focused/full Go tests, vet, and independent-renderer comparison when available. None of those checks is claimed as passing until actually run. Following L44, continue the remaining paint-server reference matrix and then Filter merge/tile/Gaussian-blur families. No global SVG percentage is published until the S0 clause denominator and static-rendering exclusions are fixed.


### L348 implementation progress — radial-gradient focal radius (2026-12-16)

Implemented SVG 2 `radialGradient fr` storage, its zero initial value, local Gradient-template inheritance and explicit override, and focal-circle interpolation in the existing gradient paint path. The solver uses normalized relative coordinates and stable quadratic roots; it returns no paint for points outside the focal-circle cone and for a start circle that fully contains the end circle. The legacy zero-radius case remains the final-stop solid when `fr=0`; a positive focal radius with a zero end radius paints nothing. Added grouped direct and pixel-level regressions to the existing `gradient_test.go` for concentric/offset circles, interpolation, template inheritance/override, malformed inherited values, negative `fr`, transparent cone regions, containment, and non-finite inputs. No new test file was created.

Source/test commits: `aae46f2`, `7758577`, `d6ee66b`, `adcb59c`, `0a42cf0`, `1b2c046`, `f963599`, `d9cbe89`, `9f6045f`, `0c2e5f9`, `94478dc`. Evidence status: implementation and regression source committed on `main`; gofmt, focused/full Go tests, vet, and independent-renderer comparison have not been run and are not claimed as passing. Continue auditing negative `r/fr` behavior through multi-level templates and focal-point-on-edge `spreadMethod="repeat"` weighted-average semantics before accepting the full radial-gradient clause.


## L349 — Radial-gradient focal-point repeat boundary (2026-12-16)

Implemented the SVG 2 Working Group resolution for a zero-radius focal point on the end-circle perimeter with `spreadMethod="repeat"`: outward-half-plane samples use the offset-weighted average of the piecewise-linear stop ramp, while inward samples retain normal radial interpolation. Added grouped regressions to `gradient_test.go` for outward and inward samples plus multi-level negative `r/fr` template inheritance and valid derived overrides. No new test file was created.

Status: source and test changes are committed on `main`, but gofmt, focused/full Go tests, go vet, and independent-renderer comparison have not been run. This is implementation progress, not accepted conformance. Next: validate non-uniform offsets/alpha and exact boundary tolerance, then continue radial-gradient coordinate/template parity before moving to the next paint-server family.

### SVG protocol increment — L350 radial repeat-boundary averaging and tolerance

Added grouped regressions to the existing `gradient_test.go` for the SVG 2 radial-gradient repeat-boundary weighted average using non-uniform stop offsets and distinct alpha values, plus ULP-scaled focal-point/end-circle tolerance. The test checks both the integrated RGBA result and multiple outward samples. No new test file was created.

Status: test source and L350 progress documentation are committed on `main`. gofmt, focused/full Go tests, go vet, and independent renderer comparison remain unrun; no passing result is claimed. Continue with radial-gradient coordinate/template parity before moving to other paint-server families. Keep SVG 1.1 and SVG 2 distinctions explicit and do not report a global percentage without a fixed clause-level denominator.

### L351 — radial-gradient coordinate-system parity

Added grouped cases to `gradient_test.go` for non-square objectBoundingBox focal-circle mapping, userSpaceOnUse coordinates, gradientTransform translation, and template inheritance/override of gradientUnits and gradientTransform. No new test file was added. Commit is on `main`; formatting, Go tests, vet, and independent-renderer validation remain pending. Next: add public-SVG end-to-end cases for non-zero bounds and viewport percentages before closing the radial-gradient template matrix.

L351 was extended with public-rendering regressions for non-zero/non-square objectBoundingBox targets and userSpaceOnUse radial gradients shifted by gradientTransform. Tests remain in `gradient_test.go`; no new test file. These are authored but unexecuted cases; do not treat them as passed until local or remote test execution and renderer comparison are available.

### L352 — radial objectBoundingBox percentage coordinates

Added grouped coverage in `gradient_test.go` for percentage/unitless equivalence of all radial geometry values in objectBoundingBox mode and for href inheritance/derived percentage overrides. Tests include pixel sampling on non-square, non-zero-origin bounds. No new test file. userSpaceOnUse percentages remain a known gap because they require viewport-aware resolution; next work is tracing viewport/viewBox context into paint-server sampling. Runtime and reference validation remain pending.

### L353 — userSpaceOnUse radial viewport percentages

Implemented viewport-aware userSpaceOnUse percentages for both linear and radial gradients. Linear endpoints resolve by axis (x against viewport width, y against viewport height); radial centers/foci resolve by axis and radial radii use the normalized viewport diagonal. Raw percentages survive href inheritance and are resolved in the final gradientUnits context. Added five tests to existing `gradient_test.go`, including radial end-to-end rendering with a non-zero viewBox origin; no new test file. Nested viewport behavior and browser-reference validation remain open. Runtime validation is pending.

### L354 — nested SVG gradient viewport scoping

Nested SVG elements now establish a local gradient percentage-resolution scope for gradient definitions declared within their subtree. Local definitions shadow outer same-ID entries for descendants; outer paint servers remain available when no local definitions exist. Added two end-to-end tests in existing `gradient_test.go`; no new test file. Cross-viewport href inheritance remains a known gap. Runtime and browser-reference validation remain pending.

### L355 — nested gradient href templates

Nested SVG gradient scopes can now resolve href templates declared outside the nested subtree. The scoped map overlays only locally declared gradients, keeping outer paint servers intact. Added a regression in the existing gradient test file; no new test file. Multi-level/cycle cases and runtime/browser validation remain outstanding.

### L356 — nested gradient template-chain coverage

Expanded existing gradient tests for multi-level outer-to-inner href inheritance, local coordinate overrides, and cycle rejection. No new test file. Full render/browser comparison and Go runtime validation remain pending.

### L357 — cross-type gradient href inheritance

Fixed cross-type linear/radial gradient template inheritance to copy only type-appropriate coordinates while retaining shared attributes and stops. Added two tests to the existing gradient test file; no new test file. External-document URL support and runtime/browser validation remain outstanding.

L357 follow-up: cross-type references now ignore unsupported coordinate attributes on the template itself; only shared attributes/stops cross the type boundary, and type-specific coordinates come from same-type templates or initial values.

### L358 — gradientTransform template chains

Added tests for multi-level gradientTransform inheritance, local transform replacement, and nested-SVG end-to-end rendering. All tests remain in the existing gradient test file. External-document URL resolution and runtime/browser validation remain outstanding.

### L359 — descriptive children and gradient stop templates

Fixed gradient stop inheritance for descriptive-only children (title/desc/metadata), non-descriptive child content, and local stop replacement. Added parser and end-to-end rendering regressions in the existing gradient test file. Full shadow-tree style semantics and runtime/browser validation remain outstanding.


### L360 — Gradient stop CSS-wide values and cascade

- Added computed-value resolution for stop-color / stop-opacity in gradient.go, including explicit parent inheritance and the correct initial/unset values.
- Routed stop opacity through the shared inline-style declaration parser, so presentation attributes, duplicate declarations, and !important follow the same precedence rules as other supported inline styles.
- Added three grouped parser/render regressions to the existing gradient_test.go; no new test file.
- Source and tests are committed on main. Formatting, Go test execution, vet, and independent renderer comparison remain unverified; no passing status is claimed.

## Phase L45 — Gradient color-interpolation semantics (planned 2026-12-16)

Audit and implement the color-interpolation property for linear and radial gradient paint servers. Establish the normative inheritance boundary (ancestor → gradient → stop), initial/default interpolation space, and the alpha model from SVG 1.1 / SVG 2 before changing sampling. Add independent reference vectors for sRGB versus linearRGB, including translucent stops and edge cases where alpha approaches zero. Preserve the renderer's existing output encoding contract and explicitly document any precision limitation caused by 8-bit sRGB output.

Keep the entire phase's regression suite in gradient_test.go. Acceptance requires computed-style tests, direct sampler vectors, public Render pixel tests, gofmt, focused/full Go tests, vet, and an independent renderer comparison. Do not report a gradient coverage percentage until the clause-level denominator is fixed.


### L361 — Gradient color-interpolation

- Added computed inherited color-interpolation handling for gradient definitions, with sRGB default, linearRGB conversion/interpolation, and deterministic sRGB selection for auto.
- Preserved the SVG 2 href rule: the directly referenced gradient's computed property controls stop interpolation; the property is not copied from an href template.
- Added four public-Render regression functions to the existing gradient_test.go, including partial-alpha midpoint vectors and inheritance/reference-boundary cases. No new test file.
- Source and tests are committed on main. Formatting, Go test execution, vet, and independent renderer comparison remain unverified.

## Phase L46 — Gradient stop boundary and spread semantics (planned 2026-12-16)

Audit equal/duplicate stop offsets, zero-length interpolation intervals, exact stop-boundary sampling, and repeat/reflect spread transitions for both linear and radial gradients. Include partially transparent stops and zero-alpha endpoints in both sRGB and linearRGB. Build expected values independently from the production sampler, then add parser/direct-sampler/public-Render cases to gradient_test.go. Verify that the current repeat-boundary radial special case remains consistent with the SVG Working Group resolution. Acceptance requires focused/full Go tests, vet, gofmt, and independent browser/reference-renderer comparisons; do not mark the broader Gradient module accepted from these tests alone.


L361 follow-up: added a radial-gradient public-Render linearRGB midpoint case to gradient_test.go; the gradient interpolation regression set now exercises both linear and radial paint servers. Test execution and independent renderer parity remain outstanding.


### L362 — Duplicate gradient stop offsets

- Corrected exact stop-boundary sampling so the last stop in an equal-offset group owns the overlap point; this produces the SVG-defined hard transition.
- Added two grouped regressions to the existing gradient_test.go for interior/first/last duplicate offsets and samples immediately before/after the transition. No new test file.
- Source and tests are committed on main; gofmt, Go tests, vet, and independent renderer comparison remain unverified.

## Phase L47 — Gradient spread boundaries and transparent-stop interpolation (planned 2026-12-16)

Continue the Gradient module audit with repeat/reflect boundary sampling, decreasing-offset normalization, and duplicate offsets that coincide with spread wrap/reflection points. Add transparent and partially transparent stop cases in both sRGB and linearRGB, including the distinction between interpolating straight RGBA components and compositing the resulting gradient. Derive expected values independently and keep the tests in gradient_test.go. Acceptance requires focused/full Go tests, vet, formatting, and independent renderer comparison.


### L363 — Gradient spread and offset boundaries

- Audited existing repeat/reflect period mapping and added tests for exact positive/negative boundaries.
- Added decreasing-offset normalization coverage and verified the later stop wins at the normalized duplicate boundary.
- All tests remain grouped in gradient_test.go; no production change and no new test file.
- Runtime execution, formatting, vet, and independent renderer parity remain outstanding.

## Phase L48 — Transparent gradient stop interpolation and compositing (planned 2026-12-16)

Add independent reference vectors for gradients with fully transparent colored stops, partially transparent stops, and differing stop alpha. Exercise both sRGB and linearRGB and distinguish stop-channel interpolation from the later compositing of the resulting paint onto a destination. Include exact/near stop boundaries and repeat/reflect transitions where they interact with alpha. Keep all cases in gradient_test.go. Do not assume premultiplication or alter interpolation semantics without normative SVG evidence; verify with the SVG 1.1 / SVG 2 text and an independent renderer.


### L364 — Transparent stop interpolation and compositing

- Confirmed SVG's non-premultiplied per-channel gradient interpolation semantics from SVG 2 Paint Servers; CSS Images' premultiplied gradient model must not be copied into SVG.
- Added four regressions in the existing gradient_test.go for transparent colored endpoints in sRGB/linearRGB, zero-alpha RGB retention, transparent keyword, and source-over composition. No production code change or new test file.
- Tests are committed on main but not executed; formatting, focused/full tests, vet, and independent renderer parity remain unverified.

## Phase L49 — Alpha-bearing stop color syntax and computed values (planned 2026-12-16)

Extend gradient tests to CSS Color alpha-bearing color syntaxes supported by parseColor: legacy rgba(), modern rgb() with slash alpha, and 4/8-digit hex. Verify stop-opacity multiplies color alpha rather than replacing it, then verify independent interpolation of resulting alpha and RGB in both sRGB and linearRGB. Include currentColor and explicit CSS-wide values on stop-color where the computed color itself has alpha. Keep all tests in gradient_test.go; do not add a separate test file. Acceptance requires gofmt, focused/full Go tests, vet, and independent SVG renderer comparison.


### L365 — Alpha-bearing stop-color syntax and computed alpha

- Added grouped tests for rgba(), modern rgb() slash alpha, 4/8-digit hex, stop-opacity multiplication, independent alpha interpolation in sRGB/linearRGB, currentColor alpha, and explicit inherit.
- All cases remain in gradient_test.go; no production code change and no new test file.
- Tests are committed on main but not executed; the push workflow file exists, but no run is visible for this commit.

## Phase L50 — Gradient stop color-space syntax and gamut handling (planned 2026-12-16)

Audit all color syntaxes currently accepted by parseColor that can appear in stop-color, including color(srgb ...), color(srgb-linear ...), display-p3, Lab/OKLab families, HWB, and named/currentColor values. Determine the SVG 1.1/SVG 2 conformance boundary for each, then add tests for the conversion into the renderer's interpolation space, out-of-gamut clipping, and 8-bit sRGB output quantization. Explicitly distinguish unsupported CSS Color 4 extensions from SVG 2 required behavior. Keep all gradient tests in gradient_test.go. Acceptance requires focused/full Go tests, vet, formatting, and independent reference-renderer comparisons.


### L366 — Stop color() spaces and sRGB gamut mapping

- Added sRGB versus linear-sRGB CSS color() conversion vectors and a Display-P3-to-sRGB gamut mapping regression in gradient_test.go.
- No production change or new test file. Existing stop storage quantizes to 8-bit NRGBA; precision preservation remains a known limitation.
- Tests are committed on main but not executed; gofmt, tests, vet, and independent renderer parity remain outstanding.

## Phase L51 — Advanced CSS color stop functions and gamut boundaries (planned 2026-12-16)

Add grouped gradient tests for Lab/LCH, OKLab/OKLCH, HWB, XYZ and additional RGB color() spaces already accepted by parseColor. Use neutral and saturated reference vectors, alpha-bearing forms, and values near/outside sRGB gamut boundaries. Confirm that gamut mapping is applied exactly once and that color-interpolation then converts the mapped sRGB stop into its selected interpolation space. Record 8-bit quantization and any CSS Color 4 extensions separately from SVG 2 baseline requirements. Keep tests in gradient_test.go. Acceptance requires focused/full tests, vet, formatting, and independent reference-renderer checks.


### L367 — Lab-family and HWB stop-color syntax

- Added grouped tests for Lab/LCH, OKLab/OKLCH neutral vectors and HWB red with alpha.
- All tests remain in gradient_test.go; no production code change or new test file.
- Test execution, formatting, vet, and independent renderer parity remain outstanding.

## Phase L52 — Wide-gamut stop conversion reference vectors (planned 2026-12-16)

Add reference vectors for Display-P3, Display-P3-linear, A98 RGB, Rec.2020, ProPhoto RGB, XYZ D50 and XYZ D65 conversion into sRGB, including neutral-axis and primary colors. Check out-of-gamut mapping and clipping at the 8-bit boundary, and ensure stop alpha remains independent of color-space conversion. Where the implementation uses CSS Color 4 extensions, document them as extensions rather than conflating them with SVG 2 core requirements. Keep the regression suite in gradient_test.go. Acceptance requires focused/full Go tests, vet, gofmt, and independent color-reference/browser comparison.


### L368 — Wide RGB/XYZ source-space endpoints and alpha

- Added black and reference-white endpoint vectors for sRGB, linear-sRGB, Display-P3, A98 RGB, Rec.2020, ProPhoto RGB, XYZ D50, and XYZ D65.
- Added independent alpha preservation coverage for wide-gamut RGB/XYZ stops.
- Correctly used D50/D65 reference-white tristimulus coordinates; no new test file or production change.
- Tests are committed on main but unexecuted; formatting, Go tests, vet, and independent reference comparison remain outstanding.

## Phase L53 — Gradient interpolation precision architecture (planned 2026-12-16)

Investigate early 8-bit sRGB quantization in the gradient stop representation. Build float64 reference vectors for source-space conversion, selected sRGB/linearRGB interpolation, alpha interpolation, and final output quantization. Compare current behavior with an internal high-precision representation before implementation. If beneficial, preserve unassociated RGBA precision through stop parsing, href inheritance, spread mapping, and sampling, and quantize only at the final paint/composite boundary. Ensure the change does not alter established SVG per-channel interpolation, duplicate-offset, or spread-boundary semantics. Keep regressions grouped in gradient_test.go; acceptance requires focused/full tests, vet, formatting, and independent browser/reference-renderer comparison.


### L369 — preserve gradient stop precision through sampling

- Added normalized float64 RGBA storage while retaining the legacy NRGBA stop view.
- Deferred stop-opacity alpha rounding and interpolation output quantization; samples now use NRGBA64, including solid endpoints and radial repeat-boundary averages.
- Added fractional-alpha and linearRGB midpoint precision regressions in gradient_test.go.
- Limitation: stop RGB still enters through the current 8-bit color parser; this change does not yet preserve full CSS Color 4 source precision.
- Tests are committed but unexecuted; formatting, Go tests, vet, and independent reference comparisons remain outstanding.

## Phase L54 — Preserve source color precision before gradient stop storage (planned 2026-12-16)

Audit the CSS/SVG color parsing pipeline so wide-gamut `color()` and Lab-family inputs can produce normalized float64 channels without first passing through `color.NRGBA`. Preserve unassociated alpha separately, apply stop-opacity once, and carry the source color-space conversion into the gradient's selected interpolation space. Keep ordinary solid paints behavior-compatible and quantize only at the final raster/compositing boundary. Add reference vectors for fractional CSS components, out-of-gamut colors, alpha, href inheritance, and sRGB/linearRGB interpolation. Keep gradient regressions grouped in gradient_test.go. Acceptance requires focused/full tests, vet, gofmt, and independent browser/reference-renderer comparisons.


### L369 validation environment note

GitHub Actions push run #7573 for commit `274f93fc738a40b482d0a547572daf0fffb28ec6` completed with failure before assigning a runner (`runner_id: 0`, empty runner name, and no job steps). This is the same runner-allocation infrastructure failure covered by the temporary waiver above; it does not provide a test result. No local Go toolchain execution was available through the repository connector in this session.


### L370 — fractional CSS Color 4 color() gradient stops

- Added a float64 parser for CSS `color()` stop values, preserving fractional channels through source-space conversion and sRGB gamut mapping.
- Applied stop-opacity once to the independent alpha channel and retained the 8-bit NRGBA compatibility view.
- Added fractional sRGB/Display-P3 and alpha regressions in gradient_test.go.
- Limitation: Lab/LCH/OKLab/OKLCH, HWB, rgb()/hsl(), and named/hex source colors still enter through the legacy 8-bit path.
- Tests are committed but unexecuted; gofmt, Go tests, vet, and independent reference comparisons remain outstanding.

## Phase L55 — Float-precision Lab-family and functional color stop parsing (planned 2026-12-16)

Extend the float stop parser to Lab, LCH, OKLab, OKLCH, HWB, rgb()/rgba(), and hsl()/hsla(), without converting through `color.NRGBA`. Keep hue handling, missing components, CSS alpha syntax, and gamut mapping consistent with the current parser. Then make computed stop-color resolution carry both the computed color and precise representation through inherited values and currentColor. Add reference vectors for fractional components, alpha, achromatic axes, and out-of-gamut colors. Keep all gradient regressions in gradient_test.go. Acceptance requires gofmt, focused/full tests, vet, and independent browser/reference-renderer comparisons.


### L371 — Lab-family gradient stop precision

- Refactored Lab/LCH/OKLab/OKLCH conversion to expose normalized float64 sRGB and alpha before legacy NRGBA quantization.
- Extended the gradient stop precision path to these four functional color syntaxes.
- Added consolidated fractional-channel and alpha regressions in gradient_test.go.
- Remaining L55 work: HWB, rgb()/rgba(), hsl()/hsla(), plus precision propagation for CSS-wide/inherited values and currentColor.
- Validation remains pending: gofmt, focused/full Go tests, vet, and independent browser/reference comparison.


### L372–L373 — RGB/HSL/HWB and inherited stop precision

- Added float64 RGB(A), HSL(A), and HWB parsing for gradient stops, including slash alpha and legacy comma-separated RGB(A).
- Added float HSL conversion and HWB mixing to avoid 8-bit intermediate channels.
- Added explicit inherited `stop-color` precision resolution and consolidated tests in gradient_test.go.
- Remaining gaps include currentColor precision, CSS variable substitution precision, and other computed-style/inheritance paths.
- Validation remains pending: gofmt, focused/full Go tests, vet, and independent reference-browser comparison.

## Phase L56 — computed color propagation for currentColor and CSS variables (planned 2026-12-16)

Carry a structured float64 color value through computed SVG/CSS style resolution, including inherited `color`, `currentColor`, `stop-color`, CSS custom properties and `var()` fallback resolution. Avoid reparsing or quantizing at intermediate style boundaries. Preserve existing paint-server and fallback semantics. Add focused tests for inherited currentColor, variable substitution, nested fallback, alpha, and gradient href/template inheritance. Keep gradient-specific cases in gradient_test.go and validate with Go tests plus an independent browser renderer.


### L374 — currentColor and CSS variable precision

- Gradient stops resolve `currentColor` from the inherited `color` chain without quantizing functional colors.
- Added gradient-specific custom-property lookup and nested `var()` / fallback substitution with cycle-depth protection.
- Added consolidated regressions for precise currentColor, inherited variables, and nested fallback.
- This is not yet a complete CSS cascade implementation; stylesheet selectors and shared computed-style precision propagation remain open.

## Phase L57 — unify precise computed SVG color values (planned 2026-12-16)

Replace gradient-only precision resolution with a shared computed-color representation carrying normalized float64 RGBA and a compatibility `color.Color`. Integrate inherited `color`/`currentColor`, custom properties and `var()` fallback into the same cascade used by presentation attributes, inline styles, and stylesheet rules. Preserve CSS-wide keywords, invalid-at-computed-value fallback, stop-opacity ordering, and paint-server fallback behavior. Add tests for selector specificity/important ordering, custom-property case sensitivity, cycles, nested fallbacks, currentColor on descendants, and href-inherited gradient stops. Keep gradient-specific cases in gradient_test.go. Verify with focused/full Go tests and browser/reference comparisons when an executable environment is available.


### L375–L376 — CSS variable identity and inherited stop-color

- Fixed case-sensitive custom-property lookup and added a cycle/fallback regression.
- Corrected omitted `stop-color` and `stop-color: unset` to inherit the parent value while preserving float precision; `initial` remains black.
- Added consolidated cases in gradient_test.go.
- Validation remains pending because no local Go toolchain was available and GitHub Actions failed before runner allocation.

## Phase L58 — stylesheet-backed computed color cascade (planned 2026-12-16)

Integrate SVG `<style>` stylesheet declarations into computed color resolution for `color`, `stop-color`, and custom properties. Implement the applicable selector subset with specificity, source order, and `!important` precedence consistent with existing inline/presentation-attribute handling. Ensure custom properties inherit with case-sensitive names and resolve after cascade selection, including nested `var()` fallback and invalid/cyclic computed values. Carry float64 color values through stylesheet-derived currentColor and stop-color. Add grouped regressions in gradient_test.go and shared CSS tests in the existing CSS test module; do not create one-file-per-case tests. Validate parsing, cascade precedence, inherited values, and paint output.


## 2026-12-16 — SVG CSS selector increment L388

The stylesheet matcher now includes the :lang() pseudo-class with inherited XML/HTML language attributes and bounded language-range matching. Regression cases are grouped in color_test.go. The implementation remains unverified at runtime; CI runner failures are not treated as passing validation.

Next: continue CSS selector edge coverage (directionality only where derivable from computed SVG values), harden selector tokenization and nested-function limits, then proceed to namespace-aware selector semantics and broader stylesheet grammar.

## 2026-12-16 — SVG CSS selector increment L389

Selector-list splitting and functional pseudo-class argument scanning now preserve escaped commas/parentheses, quoted delimiters, and nested function boundaries, with a bounded nesting depth. Regression cases remain grouped in color_test.go. Changes are source-only pending Go execution and independent renderer comparison.

Next: namespace-aware CSS type/attribute selectors, then a focused audit of stylesheet at-rule handling and declaration-tokenization boundaries.

## 2026-12-16 — SVG CSS selector and stylesheet increments L390–L391

L390 adds @namespace parsing and namespace-aware selectors (prefix/default/wildcard/empty namespace) while preserving foreign XML namespace identity. L391 replaces naive brace slicing with balanced, escape- and quote-aware rule block scanning; unsupported block at-rules are skipped as complete blocks. Regressions remain grouped in color_test.go.

Next: validate @namespace ordering/grammar and audit stylesheet at-rule handling so unsupported @import/@media/@supports/@layer constructs cannot be misapplied.

## 2026-12-16 — SVG stylesheet at-rule handling L392

Added safe statement/block at-rule skipping, including leading @import/@charset before @namespace declarations and whole-block skipping for unsupported conditional/layer rules. Added grouped tests in color_test.go to ensure later rules survive and nested media declarations are not applied.

Next: harden declaration tokenization around quoted/function delimiters and top-level !important handling.

## 2026-12-16 — SVG CSS declaration parser L393

Added malformed-delimiter recovery and regression coverage for quoted/function-contained separators, escaped property names, custom-property text containing !important, and subsequent valid declarations after malformed input. Tests remain grouped in color_test.go.

Next: implement static :dir() matching only where direction is explicitly available through inherited dir attributes.

## 2026-12-16 — CSS direction selector L394

Added bounded :dir(ltr)/:dir(rtl) matching from inherited explicit dir attributes. The nearest declaration wins; auto/invalid values are not guessed. Tests remain grouped in color_test.go.

Next: tighten functional pseudo-class argument validation and nested specificity behavior.

## 2026-12-16 — CSS functional pseudo-class semantics L395

Separated forgiving and strict selector-list validation for :is(), :where(), :not(), and nth-child(... of ...). Corrected :where() validation while preserving zero argument specificity. Tests remain grouped in color_test.go.

Next: audit CSS attribute selector namespace handling, flags, escaping, and operator boundaries.

## 2026-12-16 — CSS attribute selector semantics L396

Added empty-value handling, explicit `i`/`s` case behavior, namespace-specific wildcard local names, and deterministic wildcard namespace candidate evaluation. Added grouped tests to color_test.go.

Next: audit namespace-aware type selectors and structural pseudo-class sibling filtering.

## 2026-12-16 — CSS structural pseudo-class parsing L397

Hardened An+B whitespace parsing and escaped/balanced `nth-child(... of ...)` clause scanning. Added grouped regressions for filtered selector-list sibling positions and namespace-aware `:nth-of-type()` behavior.

Next: audit namespace-qualified universal selectors and escaped names.

## 2026-12-16 — CSS namespace universal selectors L398

Added tests for namespace-qualified universal type selectors and preserved escaped pipe characters in identifiers during namespace preprocessing.

Next: audit escaped namespace prefixes and nested functional pseudo-class namespace resolution.

## 2026-12-16 — nested CSS namespace resolution L399

Extended default namespace processing into functional selector lists and nth-child filters. Added grouped tests for nested pseudo selectors, attribute selector preservation, escaped namespace names, and malformed escapes.

Next: audit namespace declaration parsing and selector-list error isolation.

L399 follow-up: retained strict `:not()` and forgiving `:is()` / `:where()` semantics during nested default namespace processing.

## 2026-12-16 — CSS namespace declarations L400

Improved `@namespace` tokenization, URI parsing, escaped prefix decoding, prefix redeclaration, reserved-prefix handling, and invalid-declaration isolation. Added grouped regressions in color_test.go.

Next: audit namespace declaration ordering and stylesheet scope.

## 2026-12-16 — CSS namespace scope L401

Added escaped URL whitespace decoding and tests for style-element scope, declaration ordering, and empty default namespace behavior.

Next: validate namespace selectors against XML expanded names end-to-end.

## 2026-12-16 — wildcard namespace matching L402

Fixed compound-selector short-circuiting and universal namespace attribute value matching. Added positive/negative grouped regression tests.

Next: audit XML expanded-name matching and reserved namespace attributes.
## 2026-12-16 — SVG CSS namespace conformance L403–L404

L403 audited XML expanded-name consistency through stylesheet matching and added grouped end-to-end tests for SVG element namespaces, the reserved XML namespace (`xml:lang` / `xml:space`), alias prefixes, wildcard namespaces, and no-namespace attributes/elements. A public Render pixel assertion confirms stylesheet matching reaches raster output.

L404 extended namespace resolution recursively into `:is()`, `:where()`, `:not()`, and `:nth-child(... of ...)`. Forgiving `:is()` / `:where()` lists discard only unresolved members; strict `:not()` and filtered structural selector lists reject unresolved members. Explicit `|name` now selects the no-namespace name without requiring a default namespace declaration. Regressions remain grouped in `color_test.go`.

Both increments are committed on `main`. Go formatting, focused/full Go tests, vet, and independent browser comparison remain unexecuted and are not considered passing. Next: L405 audits XML language/space metadata and CSS `:lang()` / `[xml|lang]` interactions.

## 2026-12-16 — XML language metadata L405

Audited CSS `:lang()` against per-element XML expanded-name attributes. Added regression coverage for inherited `xml:lang` through SVG and foreign-namespace elements, same-element precedence of `xml:lang` over unqualified `lang`, empty-value inheritance stops, `[xml|lang]` matching, and exact/hyphen-boundary language ranges (`en` does not match `eng`). Tests remain grouped in `color_test.go`; existing XML attribute retention coverage remains in `xml_test.go`.

Commit is on `main`. No formatting, Go test, vet, or browser conformance result is claimed. Next increment L406: effective inherited `xml:space` behavior and its effect on rendered text whitespace.

## 2026-12-16 — `xml:space` support boundary L406

Audited `xml:space`: XML parsing retains the per-element expanded-name attribute and existing `xml_test.go` covers `preserve` / `default` retention without synthesizing inherited values. The renderer currently does not consume this attribute and SVG text layout is not implemented, so effective whitespace behavior remains unsupported. Updated `TEXT_LAYOUT_PLAN.md` to make inherited `xml:space` handling an explicit text compatibility requirement. No unused production helper was introduced.

Next: L407 continues the non-text SVG protocol audit with an explicit normative clause inventory; text rendering remains gated by Pattern acceptance and the existing text-layout entry conditions.

## 2026-12-16 — Normative inventory seed L407

Started S0 with a bounded SVG 1.1 Second Edition Chapter 8 / Chapter 9 inventory, while tracking SVG 2 Geometry Properties separately. Added clause-linked rows for path command families and the seven basic shape elements, with source/test traceability and explicit partial gaps. Source audit identified silent dropping of malformed/non-finite `points` pairs in `parseFloatPoints`; this requires normative behavior review before changing runtime semantics. Rounded-rectangle `rx`/`ry` coupling is also queued.

Next: continue S0 with coordinate systems, lengths, transforms, viewBox, and nested SVG viewport clauses; then implement the smallest confirmed shape/path gaps with tests grouped in existing geometry files.

### L407 follow-up — source-audit corrections (2026-12-16)

Further source inspection confirms `rect` already couples a lone `rx` / `ry` to the omitted counterpart and rejects negative corner radii in `renderNodeContent`; this behavior must be removed from the open-gap list before adding duplicate tests. The remaining rounded-rectangle audit is radius clamping to half the corresponding width/height, plus percentage-length resolution and geometry-bound parity.

Also confirmed `parseFloatPoints` currently drops malformed or non-finite coordinate pairs rather than surfacing a parse error. The normative behavior and renderer compatibility implications remain open; do not change this fail-closed/lenient boundary without a clause-linked regression.


## 2026-12-16 — L408 viewport and transform coverage

Added a bounded SVG 1.1 §7 inventory and expanded `viewbox_parser_test.go` with grouped matrix cases for every preserveAspectRatio alignment in meet and slice modes, plus none's non-uniform scaling behavior. Source audit confirms root and nested viewport mapping, finite transform composition, and percentage nested viewport helpers already exist; remaining work is integration-level conformance, length units, defer applicability, and transformed containing-block percentage behavior. Tests have not been executed.



## 2026-12-16 — L409 absolute units and compatibility audit

Added grouped nested viewport tests for absolute CSS/SVG units and percentage reference resolution. Source inspection confirmed absolute unit conversion already exists in `number()`; this round adds evidence and integration checks rather than duplicating production code. Recorded context-dependent units as unsupported in the nested viewport helper. Also documented the SVG 2 removal of `preserveAspectRatio=defer` while retaining current legacy parser acceptance pending a strict-mode policy. Tests remain unexecuted.



## 2026-12-16 — L410 transformed nested SVG clipping

Added a single grouped rendering test to `engine_viewport_test.go` covering transformed viewport clipping and `overflow="visible"`. Audited the affine inverse clipping path and recorded the remaining risk in `nestedSVGParentViewportSize` when viewport context is absent under rotation/skew. Tests have not been executed; continue with viewport-context propagation and nested/use integration.



## 2026-12-16 — L411 `<use>` viewport coordinates

Audited the existing `<use>` rendering path and added a grouped render-level regression for percentage and absolute-unit x/y coordinates, including a use-node transform. No production code change was made because the current path already delegates to `nestedSVGLength`. Next: test nested symbol viewports and replace the missing-context affine-size estimate with explicit viewport-context propagation. Tests remain unexecuted.



## 2026-12-16 — L412 symbol viewport integration

Added a consolidated viewport regression for `<use>`-instantiated symbols, covering absolute and percentage width/height overrides and `viewBox` meet alignment. No production change was made because the current symbol clone path already forwards valid overrides into the nested SVG viewport machinery; this pass adds a concrete regression target before changing semantics. Next: verify SVG 2 symbol dimension defaults and invalid override rules, then cover nested symbol/use viewport restoration and affine context propagation. Tests remain unexecuted.



## 2026-12-16 — L413 nested use viewport context

Added consolidated tests for nested `<use>` percentage resolution within a symbol `viewBox`, restoration to the root viewport for a following sibling, and dimension override validation (zero, positive, percentage, absolute-unit, negative, malformed, non-finite). No production change was made: the current scoped viewport restore and helper behavior are now covered by explicit regression targets pending execution and standards cross-check. Next: inspect error-path restoration, then tackle explicit viewport-context propagation for temporary render surfaces and the skew fallback. Tests remain unexecuted.



## 2026-12-16 — L414 explicit viewport-context fallback and affine skew audit

Phase plan (written before implementation):

1. Keep the render-scoped viewport stack as the authoritative source. Audit temporary render-surface paths for accidental loss of the active viewport before changing any surface allocation semantics.
2. Harden the no-context fallback in `nestedSVGParentViewportSize`: solve the axis-aligned transformed-extent equations for non-singular affine transforms, including skew and non-uniform scale; retain a finite, conservative fallback for singular/near-singular transforms where the two viewport dimensions cannot be uniquely recovered from the destination bounds.
3. Add table-driven unit tests to the existing `engine_viewport_test.go` for skew, combined skew/non-uniform scale, reflection, and singular fallback. Keep all viewport regressions in this module.
4. Add a render-level regression only if the audit identifies a reproducible temporary-surface context loss; do not add speculative production plumbing.
5. Run focused and full Go tests, gofmt, vet, and independent renderer comparisons when an execution environment is available. Record actual results separately from authored test evidence.

Acceptance: finite positive dimensions for recoverable transforms; exact recovered dimensions within floating-point tolerance for non-singular test matrices; deterministic finite fallback for singular transforms; no change to paths where the viewport stack is already populated. SVG-wide conformance remains Partial and no percentage claim is made until the normative inventory and executable evidence are complete.


L414 implementation update (2026-12-16): `nestedSVGParentViewportSize` now solves the two transformed axis-aligned extent equations using absolute affine coefficients, correctly accounting for skew and non-uniform scale when the system is non-singular and yields positive finite dimensions. Singular/near-singular or invalid solutions retain the deterministic column-scale fallback. Added table-driven cases for horizontal skew, combined skew/non-uniform scale, reflected axes, and a finite singular fallback in the existing `engine_viewport_test.go`; no new test file was created. The background-capture path passes the same render-scoped budget through nested rendering, so no speculative viewport-stack changes were made. Go tests, gofmt, vet, and independent renderer comparison have not been executed; treat this as authored source/test evidence only.


## 2026-12-16 — L415 nested SVG default viewport and clipping conformance

Plan before implementation:

1. Audit the nested `<svg>` wrapper's clipping dimensions against the viewport dimensions resolved by `renderNodeContent`. A `viewBox` defines the user coordinate system, not the nested SVG viewport's CSS-pixel width/height.
2. Remove any fallback that substitutes viewBox extents for omitted nested viewport dimensions when computing the clip rectangle. Omitted nested SVG width/height already resolve through `nestedSVGViewportSizeInParent` to the containing viewport dimensions.
3. Audit the clipping predicate: nested SVG elements establish a viewport even when width/height and viewBox are omitted; default overflow behavior must still clip unless explicitly visible.
4. Add grouped render regressions in existing `engine_viewport_test.go` for viewBox-only defaults and omitted-dimension default clipping, including visible overflow as a control where practical.
5. Update the protocol matrix with precise Partial evidence. Keep tests in the existing module and do not add a new file.

Acceptance: viewport clipping uses the same resolved width/height as the viewport transform; viewBox dimensions affect user-space mapping only; omitted nested dimensions use the containing viewport; `overflow=visible` continues to bypass clipping. Runtime tests and cross-renderer checks remain separately tracked.


L415 implementation update (2026-12-16): corrected the nested `<svg>` wrapper so its clipping rectangle uses the same resolved viewport width/height as `nestedSVGViewportMatrix`. Removed the incorrect substitution of `viewBox` extents for omitted CSS-pixel viewport dimensions; the viewBox now affects only the user-coordinate mapping and descendant percentage context. Also corrected the clipping predicate so every nested SVG establishes its default containing-viewport-sized clip unless `overflow="visible"`, even when width/height and viewBox are omitted. Added two grouped render regressions to the existing `engine_viewport_test.go`: viewBox-only default viewport sizing/alignment, and default viewport clipping with an overflow-visible control. No new test file was created. Runtime execution and independent renderer comparison remain pending.


## 2026-12-16 — L416 root SVG viewport sizing audit

Plan:

1. Trace how `Render` chooses output surface dimensions versus the root `<svg>` element's intrinsic `width` / `height`, including absent values and absolute units.
2. Audit percentage root dimensions against the renderer's available containing viewport. Do not silently treat an unsupported percentage as the full output size without first establishing the intended viewport contract.
3. Separate three concepts in the protocol notes: output raster dimensions, root SVG viewport dimensions, and root viewBox user-coordinate dimensions.
4. Add grouped tests in the existing `length_units_test.go` or `engine_viewport_test.go` after the expected sizing contract is confirmed. Prefer the existing length-unit module for scalar conversion and viewport integration tests in the existing viewport module.
5. Implement only behavior that can be grounded in the public SVG/CSS sizing rules and current API contract; retain explicit unsupported behavior where no containing viewport exists.
6. Record exact tests and remaining limitations. Do not report chapter-wide coverage percentages from this bounded audit.

Acceptance: deterministic distinction between output surface and root viewport; explicit, tested behavior for absolute, absent, and percentage root dimensions; no regression to existing physical-unit sizing.


L416 implementation update (2026-12-16): the public `Render` API derives an omitted output dimension from a root intrinsic-size pair. Added `rootSVGIntrinsicSize` so a complete pair of positive absolute root `width` / `height` lengths (including physical units resolved at 96 CSS px/in) supplies that ratio ahead of a conflicting square/non-square `viewBox`. If either root dimension is context-dependent or unavailable, a usable `viewBox` remains the aspect-ratio fallback; percentages are not misclassified as absolute lengths because this API has no external containing viewport. With no usable viewBox, existing output-size fallbacks remain. Added grouped public-API regressions in the existing `svg2image_test.go` for absolute dimensions overriding viewBox ratio, physical units, and percentage fallback. No new test file was created. Runtime Go tests, gofmt, vet, and external renderer comparison have not been executed.


## 2026-12-16 — L417 root SVG zero, negative, and percentage dimensions

Plan:

1. Audit root `width` / `height` as viewport dimensions separately from intrinsic aspect-ratio inference. L416 only changes output-dimension inference and must not be mistaken for full root viewport sizing.
2. Establish normative handling for zero and negative root dimensions when explicit output raster dimensions are supplied: distinguish a valid zero-size viewport (non-rendering) from invalid negative lengths and from a missing/context-dependent value.
3. Audit percentage root dimensions against the Render API: `Options.Width` / `Height` specify output raster dimensions, but do not necessarily define an external containing block for resolving root percentage lengths. Avoid silently conflating these contracts.
4. Trace root `width` / `height` handling in both `Render` and `renderTreeWithBudget`; identify whether a single shared resolver can prevent output sizing and rendering from disagreeing.
5. Add grouped public-API tests to existing `svg2image_test.go` and scalar-resolution tests to existing `length_units_test.go` only after the expected behavior is established.
6. Record unsupported or context-dependent cases explicitly. Keep protocol status Partial until runtime and standards-based conformance evidence is available.

Acceptance: no contradictory behavior between inferred output size and root viewport rendering; explicit tests for zero, negative, missing, absolute, and percentage dimensions; no new test file.


L417 implementation update (2026-12-16): added a shared root-dimension fallback used by both public output-size inference and root render viewport setup. A zero absolute root width/height (including CSS px and absolute-unit zero) or zero percentage disables painting even when a viewBox exists. Negative root dimensions are treated as invalid CSS sizes and fall back rather than becoming negative viewport extents. Percentage values are not used as intrinsic dimensions; the viewBox remains the ratio fallback when available. Added grouped public-API regressions to the existing `svg2image_test.go` for zero width, zero height, zero percent, and negative dimensions with/without viewBox. No new test file. Runtime tests, gofmt, vet, and independent renderer comparison remain unexecuted.

## 2026-12-16 — L418 root SVG CSS sizing cascade

Plan:

1. Audit whether root `width` / `height` presentation attributes are overridden by CSS declarations from stylesheets and inline `style`, as required by SVG/CSS presentation attribute cascade.
2. Reuse the existing CSS cascade resolver where safe; do not create a second independent parser for width/height values.
3. Define how invalid CSS width/height declarations fall back to presentation attributes, and how absolute lengths, percentages, `auto`, and unsupported functions behave without an external containing block.
4. Add grouped public-API regressions in existing `svg2image_test.go` for inline style, stylesheet specificity/order, presentation-attribute fallback, and zero-sized computed dimensions.
5. Update coverage evidence precisely; keep runtime validation status separate from authored tests.

Acceptance: root intrinsic sizing and root render suppression consume the same resolved CSS width/height values; stylesheet and inline declarations follow the existing cascade rules; unsupported computed values do not silently become arbitrary dimensions.


L418 implementation update (2026-12-16): root width/height lookup now goes through the existing `styleProperty` CSS cascade resolver, so presentation attributes, stylesheet declarations, and inline style participate in the same precedence model already used elsewhere in the renderer. Negative numeric CSS dimensions are discarded and fall back to the presentation attribute; zero absolute and zero-percent computed dimensions continue to disable rendering. The same resolved values feed intrinsic output sizing and root zero-viewport suppression. Added grouped public API tests in existing `svg2image_test.go` for inline style ratio, stylesheet ratio, invalid negative CSS fallback, and zero CSS width. No new test file. Runtime Go tests, gofmt, vet, and independent renderer comparison remain unexecuted.

## 2026-12-16 — L419 root percentage sizing contract

Plan:

1. Audit the root SVG percentage width/height behavior for standalone rendering versus embedded SVG sizing. Distinguish an external CSS containing block from the concrete raster dimensions supplied through `Options`.
2. Verify whether the current renderer's fallback-to-viewBox ratio is consistent with SVG 2 intrinsic sizing, and whether percentage dimensions should affect painting or only the embedding context.
3. Inspect `auto`, percentages, absolute dimensions, and missing dimensions as separate computed-value cases. Do not invent a containing block for the byte-to-raster API.
4. Add grouped tests only for behaviors that can be specified by the current API contract; keep cases in `svg2image_test.go` and `length_units_test.go`.
5. Document any intentionally unsupported host-layout behavior rather than claiming full CSS replaced-element sizing.

Acceptance: standalone rendering has deterministic behavior without fabricating a containing block; intrinsic ratio rules follow SVG 2; unsupported host-layout percentage resolution is explicit.


L419 implementation update (2026-12-16): documented the public `Options` contract explicitly: `Width` / `Height` are output raster pixel dimensions and are not an external CSS containing block. Root percentage dimensions are excluded from intrinsic width/height and therefore do not override the `viewBox` intrinsic ratio when one dimension of the output is inferred. When both raster dimensions are explicit, the supplied surface remains authoritative; with no viewBox and no absolute root dimension pair, the renderer retains its deterministic output-surface fallback rather than fabricating host layout. Root `auto` similarly uses the standalone raster fallback. Added grouped tests in the existing `svg2image_test.go` for percentage intrinsic-ratio fallback, explicit output surface, and auto fallback. No new test file. Go tests, gofmt, vet, and external renderer comparison remain unexecuted.

## 2026-12-16 — L420 root SVG intrinsic dimension edge matrix

Plan:

1. Consolidate the root sizing behavior into an explicit matrix covering absolute length pairs, one absolute plus one percentage, two percentages, auto, omitted values, zero, negative, and viewBox absent/present.
2. Check precedence between CSS-computed values and presentation attributes for each matrix row; distinguish invalid declaration fallback from unsupported units/functions.
3. Audit non-finite and malformed numeric strings so they cannot be accepted as absolute intrinsic dimensions.
4. Add table-driven tests in the existing `svg2image_test.go`; keep all root intrinsic sizing tests together and avoid another test file.
5. Correct any mismatch between documented behavior and code, and mark only cases with deterministic assertions as covered.

Acceptance: one readable table-driven matrix captures the current standalone API contract; malformed/unsupported values never become bogus intrinsic ratios; test-file count remains unchanged.


L420 implementation update (2026-12-16): added one table-driven root intrinsic-sizing edge matrix to the existing `svg2image_test.go`. It covers absolute width/height pairs with and without viewBox, mixed absolute/percentage dimensions, two percentages, `auto`, omitted dimensions, malformed lengths, and unsupported relative units. The matrix asserts that only a complete absolute pair overrides the viewBox ratio; malformed and unsupported lengths do not become accidental intrinsic values. No production behavior was changed in this audit slice because the existing standalone fallback is intentional and documented by L419. Runtime Go tests, gofmt, vet, and external renderer comparison remain unexecuted.

## 2026-12-16 — L421 root sizing cascade edge cases

Plan:

1. Verify root width/height CSS cascade handling for `!important`, selector specificity, source order, and inline declarations against the shared style resolver.
2. Check invalid stylesheet declarations and unsupported computed values against presentation-attribute fallback behavior.
3. Verify zero dimensions supplied through stylesheet rules disable painting, while overridden zero presentation attributes do not.
4. Add table-driven cascade tests in the existing `svg2image_test.go`; do not add test files.
5. Fix only discrepancies demonstrated against CSS cascade rules and record any unsupported CSS sizing syntax.

Acceptance: root intrinsic sizing and zero viewport suppression observe the same winning CSS declaration, with focused regression coverage for importance, specificity, and source order.


L421 implementation update (2026-12-16): added grouped public API regressions to the existing `svg2image_test.go` for stylesheet `!important` versus inline normal declarations, ID specificity over a later class rule, later source order for equal specificity, and a stylesheet override of a zero presentation attribute. These tests exercise the same `styleProperty` winner consumed by both intrinsic-size inference and zero-viewport suppression. No production change was needed in this slice; the existing cascade resolver already expresses the expected precedence. No new test file. Runtime Go tests, gofmt, vet, and external renderer comparison remain unexecuted.

## 2026-12-16 — L422 root SVG viewBox and computed viewport interaction

Plan:

1. Audit the interaction between the computed root width/height, the output raster surface, and a valid root viewBox. Confirm which dimensions determine the viewport transform and which determine only intrinsic sizing.
2. Verify `preserveAspectRatio` meet/slice/none behavior against non-square output surfaces after intrinsic dimensions have been inferred.
3. Cover zero viewBox extents independently from zero root viewport dimensions, including malformed viewBox syntax and valid positive dimensions.
4. Add grouped viewport integration cases to the existing `engine_viewport_test.go` or `svg2image_test.go`; do not add a test file.
5. Keep host-document percentage layout outside the standalone renderer contract unless an explicit containing-viewport API is introduced.

Acceptance: root sizing inference does not leak into viewBox user-coordinate mapping; viewport transforms are deterministic across meet, slice, and none; invalid viewBox and zero extents remain distinct.


L422 implementation update (2026-12-16): confirmed that root `viewBox` supplies the user-coordinate rectangle while the requested raster surface supplies the destination viewport. Added grouped integration tests to the existing `engine_viewport_test.go` for `preserveAspectRatio` `meet`, `slice`, and `none` on a non-square output surface, asserting both painted regions and alignment gutters/crops. Added cases distinguishing zero viewBox extents (render suppressed), malformed viewBox syntax (error), and negative extents (viewBox invalidated and root dimensions used as fallback). No production change was justified by this audit; existing mapping behavior is exercised directly. No new test file. Runtime Go tests, gofmt, vet, and external renderer comparison remain unexecuted.

## 2026-12-16 — L423 root viewBox and CSS preserveAspectRatio cascade

Plan:

1. Audit whether root `preserveAspectRatio` is resolved through the CSS cascade or only read from the XML attribute, and distinguish the SVG attribute from the CSS property where supported.
2. Verify that the same computed alignment/mode is used for the root viewport mapping, including stylesheet and inline declarations.
3. Test the default value, explicit presentation attribute, stylesheet override, inline override, and invalid computed values using the existing viewport test file.
4. Confirm whether `defer` behavior is relevant to root SVG rendering and avoid applying referenced-image semantics incorrectly.
5. Implement only cascade behavior supported by the renderer's existing CSS property model; document unsupported CSS syntax explicitly.

Acceptance: root aspect-ratio mapping consumes the effective supported declaration consistently; tests remain grouped in `engine_viewport_test.go`.


L423 implementation update (2026-12-16): root and nested SVG viewport mapping now resolve `preserveAspectRatio` through the shared `styleProperty` cascade instead of reading only the raw XML attribute. This makes presentation attributes, stylesheet declarations, and inline styles use the same cascade machinery as other supported SVG presentation properties. Added grouped root integration tests for presentation-attribute alignment, stylesheet override, inline override, and the accepted `defer` prefix (which does not alter standalone root alignment). No new test file. Runtime Go tests, gofmt, vet, and external renderer comparison remain unexecuted.

## 2026-12-16 — L424 preserveAspectRatio invalid values and nested SVG cascade

Plan:

1. Verify invalid stylesheet declarations do not unexpectedly poison an otherwise valid presentation attribute or initial value.
2. Cover nested SVG `preserveAspectRatio` stylesheet and inline cascade, since L423 switched both root and nested mapping to the shared resolver.
3. Confirm `defer` parsing boundaries, missing alignment, unsupported mode, and invalid alignment behavior.
4. Add cases to existing `engine_viewport_test.go`; avoid new test files.
5. Fix only demonstrable parser/cascade inconsistencies and document any remaining CSS grammar limitations.

Acceptance: root and nested viewport mappings resolve effective values consistently, and invalid values have deterministic behavior.


L424 implementation update (2026-12-16): extended the existing viewport test module with parser boundary cases for missing/invalid alignment, unsupported meetOrSlice tokens, extra tokens, and the `defer` prefix; verified that `none meet` and `none slice` are accepted. Added nested SVG integration cases proving stylesheet alignment and inline override use the same CSS cascade as root SVG. Added public API error assertions for invalid effective root values. The L423 resolver change already covered nested SVG production behavior, so no additional production change was necessary. Invalid effective values remain explicit render errors rather than being silently replaced. No new test file. Runtime Go tests, gofmt, vet, and external renderer comparison remain unexecuted.

## 2026-12-16 — L425 viewport property inheritance and cascade precedence

Plan:

1. Verify root and nested `preserveAspectRatio` behavior when declarations use `!important`, selector specificity, and equal-specificity source order.
2. Confirm that a nested SVG's viewport property is not accidentally inherited from its parent when omitted, and that its initial alignment remains centered meet.
3. Test root and nested style isolation across sibling nested SVG elements.
4. Keep cases in `engine_viewport_test.go`; do not add test files.
5. Correct any mismatch between the generic CSS cascade resolver and the property-specific initial/inheritance behavior.

Acceptance: explicit declarations obey cascade precedence; omitted nested values use the defined initial behavior; sibling viewport mappings do not leak state.


L425 implementation update (2026-12-16): added cascade precedence coverage for root `preserveAspectRatio`: stylesheet `!important` versus normal inline style, ID specificity versus a later class selector, and later source order for equal-specificity rules. Added a nested SVG regression covering the initial centered-`meet` behavior when the property is omitted and verifying that sibling SVG viewport mappings do not leak alignment state. No production change was needed: the shared `styleProperty` resolver supplies the expected precedence and the mapping reads each node independently. Tests remain in `engine_viewport_test.go`; no new test file. Runtime Go tests, gofmt, vet, and external renderer comparison remain unexecuted.

## 2026-12-16 — L426 root/nested viewport style semantics audit

Plan:

1. Audit `preserveAspectRatio` property initial-value behavior when an empty declaration, `inherit`, `initial`, `unset`, or `revert` is supplied.
2. Confirm presentation attribute fallback and CSS-wide keyword handling against the renderer's existing generic style resolver.
3. Check whether root and nested viewport mapping should share a property-specific computed-value helper rather than relying on raw generic cascade output.
4. Add grouped regression cases to `engine_viewport_test.go` and implement only clearly defined behavior.
5. Record unsupported cascade keywords if the stylesheet parser cannot represent their full CSS semantics.

Acceptance: CSS-wide keywords and omitted values have deterministic, documented viewport mapping behavior without breaking the common cascade path.


L426 implementation update (2026-12-16): added `computedPreserveAspectRatio` to resolve CSS-wide values before root and nested viewport mapping. Omitted/empty, `initial`, and `unset` use the initial centered-`meet` value; explicit `inherit` follows the parent computed value (root falls back to initial). `revert` currently resolves to the initial value because this renderer does not model separate CSS origins/layers; this is a documented limitation, not a complete browser cascade implementation. Added root and nested regression cases in the existing `engine_viewport_test.go`; test-file count unchanged. Runtime Go tests, gofmt, vet, and renderer comparison remain unexecuted.

## 2026-12-16 — L427 nested viewport CSS inheritance and invalid-value audit

Plan:

1. Verify explicit `inherit` follows the nearest element's computed value, including a parent with no own declaration.
2. Verify invalid child declarations fail rather than silently inheriting or using the initial value.
3. Audit whether stylesheet declarations and inline declarations preserve CSS-wide keywords through tokenization.
4. Test root keyword behavior when no presentation attribute exists and nested sibling isolation after explicit inheritance.
5. Keep `revert` limitation explicit until cascade origins/layers are represented; do not claim full CSS cascade conformance.


L427 implementation update (2026-12-16): extended the existing viewport test suite with stylesheet-driven `inherit`, `initial`, and `unset` cases; explicit inheritance is verified through an intermediate `g` with no declaration. Added rejection coverage for an invalid nested effective value and confirmed root-level `inherit` falls back to the initial value. No production change was needed: the L426 recursive computed-value helper already resolves the parent chain, while the existing parser rejects invalid alignment tokens. Test files remain at 40. Runtime Go tests, gofmt, vet, and external renderer comparison remain unexecuted.

## 2026-12-16 — L428 viewport property computed-value and CSS parser audit

Plan:

1. Inspect CSS declaration tokenization for escaped/case-varied CSS-wide keywords and duplicate declarations with `!important`.
2. Verify that a later normal declaration cannot erase an earlier important declaration for the same property.
3. Check `inherit` chains when intermediate ancestors have stylesheet rules, and confirm each nested SVG resolves its own computed value.
4. Add focused tests in `engine_viewport_test.go`; change the generic cascade only if a demonstrated defect affects other presentation properties consistently.
5. Keep `revert` behavior explicitly partial until cascade origins and layers are modeled.

L428 implementation evidence (2026-12-16): expanded the consolidated `engine_viewport_test.go` matrix for ASCII-case-insensitive CSS property names, duplicate declarations with mixed `!important` priority, later equal-priority declarations, and explicit inheritance from a styled intermediate group. Added a sibling viewport assertion to ensure the inherited computed value does not leak into an undeclared sibling. No new test file was created. Runtime validation remains pending; status Partial / unverified.

L428 follow-up (2026-12-16): extended the same viewport regression table to exercise ASCII-uppercase property names in stylesheet declarations and CSS-escaped property identifiers in inline style. This closes the integration gap between the generic CSS identifier decoder and the viewport property cascade. Test source is committed but still unexecuted; do not claim runtime conformance.

## 2026-12-16 — L428 CSS-wide keyword token decoding

Reuse the shared CSS identifier escape decoder when interpreting single-token CSS-wide keywords for `preserveAspectRatio`; retain multi-token alignment values unchanged. Add grouped render regressions for uppercase `INITIAL`/`UNSET` and escaped `inherit`. Cascade-origin-dependent `revert` remains partial. Implementation committed in `engine.go`; regression coverage stays in `engine_viewport_test.go` with no new file. Runtime tests remain unexecuted.


L428 correction: normalize decoded CSS-wide keywords with ASCII-only case folding before dispatch, and cover uppercase `INHERIT` as well as `INITIAL` and `UNSET`.

Escaped-keyword regression refinement: the escaped `inherit` fixture now inherits a non-initial `xMaxYMax meet` value from its parent viewport style, so the pixel assertions distinguish successful keyword decoding from an initial-value fallback.

L428 stylesheet keyword follow-up: add render-level cases for uppercase `INITIAL` overriding a presentation attribute and uppercase `INHERIT` inheriting a non-initial value from a stylesheet-matched ancestor. Keep both cases in the consolidated viewport test file; runtime validation remains pending.

## 2026-12-16 — CSS escaped important priority

The shared declaration-priority parser decodes the trailing CSS identifier before recognizing `!important`, including hexadecimal escapes such as `!impor\74 ant`. Added a viewport cascade regression proving an escaped important declaration cannot be overridden by a later normal duplicate. Keep coverage in the existing consolidated viewport test file. Runtime tests remain pending.
Additional cascade cases cover a comment between the bang and escaped `important` identifier, and reject a longer near-match identifier. Runtime tests remain pending.

### Filter binary-primitive secondary input defaults (2026-12-16)

- Corrected `feBlend`, `feComposite`, and `feDisplacementMap`: an omitted `in2` now resolves to `SourceGraphic` even when the primitive follows an input-independent primitive such as `feFlood`. The source-allocation preflight now accounts for this default on every primitive, not only the first one.
- Corrected the consolidated render comparison so post-`feFlood` cases compare omitted `in2` with explicit `in2="SourceGraphic"`, while omitted `in` still resolves to the preceding result. This aligns execution with the existing dependency and primitive-region analysis.
- Regression source is in the existing `filter_test.go`; no new test file. Runtime Go execution and independent-renderer comparison remain pending.


## 2026-12-16 — L414 SVG path arc degeneracy

Added one render-level conformance regression to the consolidated path_parser_test.go: all four SVG arc flag combinations are checked for zero-radius line fallback and coincident-endpoint no-op behavior by pixel-equivalence against canonical path fixtures. No new test file was created. This is authored evidence only; local Go execution and independent-renderer comparison remain pending. Continue S1 with arc endpoint-to-center numeric boundaries and path fill/stroke/marker interactions. Do not publish a global coverage percentage until the S0 denominator and exclusions are stable.


## 2026-12-16 — L415 compact SVG arc flags

Added compact arc syntax regressions in the existing path_parser_test.go. The tests compare compact and expanded path geometry for adjacent large-arc/sweep flags, a directly adjacent signed coordinate, relative arc commands, and repeated arc parameter groups. No new test file. Runtime execution remains pending; these authored cases are not counted as verified conformance.


## 2026-12-16 — L416 negative SVG arc radii

Corrected a normative mismatch: negative elliptical-arc radii are now accepted and interpreted by absolute value, matching SVG 1.1 Appendix F.6.2 and SVG 2 §9.5.1. Added grouped parse-geometry and pixel-equivalence regressions for negative rx, negative ry, and both negative in path_parser_test.go. Tests are authored but not executed; no conformance percentage is claimed.


## 2026-12-16 — L417 zero-length subpath linecaps

Fixed a rendering gap in affineStrokeSolid: wholly zero-length subpaths now paint a centered round disk or square for stroke-linecap round/square, while butt remains invisible. The square uses SVG 2's positive-X effective tangent when the entire subpath has zero length. Added grouped pixel regressions in path_parser_test.go. Tests remain unexecuted; partial tangent handling for zero-length segments adjoining non-zero segments and closed-path/marker cases remain open.


## 2026-12-16 — L418 closed single-point zero-length subpaths

Fixed the `M x y Z` closed-subpath path through the stroke pipeline: one-point closed paths now pass renderStrokePaint, affineStrokePaintPolygon, and affineStrokeSolid, allowing the existing zero-length round/square cap geometry to render. Open one-point paths remain skipped. Added grouped pixel tests for butt/round/square. Not executed; dashed zero-length closed paths and tangent propagation through adjacent non-zero segments remain open.


## 2026-12-16 — L419 zero-length segment marker direction

Added marker orientation regressions in marker_test.go for leading/trailing zero segments, zero segments between perpendicular segments, multiple consecutive zero segments, and an entirely zero-length path (positive-X fallback). Existing markerOrientation nearest-tangent logic is now covered more broadly; no production change in this slice. Tests not executed. Next validate rendered marker presence/count for repeated moveto and zero-length vertices.


## 2026-12-16 — L420 rendered markers on zero-length and moveto vertices

Added two end-to-end marker rendering tests in marker_test.go: marker-mid at a repeated vertex from a zero-length line segment, and marker-mid at an intermediate moveto-only subpath in a sequence of consecutive moveto commands. No production code change; existing marker index enumeration appears to cover both. Tests not executed. Next cover marker-start/end on single-point first/last subpaths and closed-path edge cases.


## 2026-12-16 — L421 boundary markers on single-point subpaths

Added a combined pixel-rendering test for marker-start and marker-end on the first and last single-point subpaths in consecutive moveto path data. Distinct colors make placement independently observable. No production change; current enumeration appears to select the complete path-data extremes. Tests not executed. Next test repeated-coordinate marker multiplicity and closed-path zero-length closing vertices.


## 2026-12-16 — L422 markers around zero-length closepath

Added a table-driven rendering regression for marker-mid on the repeated vertex immediately before Z and marker-end on the explicit closing vertex introduced by Z. Both vertices occupy the same coordinate, so the test verifies that vertex identity/position in path data is not collapsed merely because coordinates coincide. Tests not executed; no production change in this slice.


## 2026-12-16 — L423 coincident marker paint order

Added a rendering regression for marker-start, marker-mid, and marker-end at the same coordinate. Distinct colors assert that marker-end is painted last and remains visible. Current renderer ordering matches this expected sequence; no production code change in this slice. Test execution remains pending.


## 2026-12-16 — L424 closed-path marker orientation

Added markerOrientation tests for closed-path start/end vertices with a zero-length closing segment, auto-start-reverse, and a regular closed corner. The tests assert wrapped tangent lookup and corner bisecting. No production change; tests remain unexecuted.


## 2026-12-16 — L425 all-zero closed path orientation

Added orientation regression cases for an all-zero closed line path and a closed path containing a fully degenerate cubic curve. All vertices use the positive-X fallback for auto, while auto-start-reverse at the start uses 180 degrees. Tests not executed.


## 2026-12-16 — L426 closed-path marker tangent wrap across leading zero-length segments

Added a grouped table-driven regression in the existing `marker_test.go`. It covers a closed path whose first segment is zero-length, ensuring the start and leading repeated-coordinate vertex inherit the nearest non-zero closing tangent across the subpath boundary. It also checks `auto-start-reverse` against the reversed wrapped angle. No new test file and no production change in this slice; the existing nearest-tangent logic is the behavior under test.

Validation remains pending: execute the focused marker test and full Go test suite, run gofmt/vet, and compare marker angles with an independent SVG renderer. Next extend the same marker test module with trailing and consecutive zero-length segments in closed paths, then audit marker placement and orientation for degenerate quadratic/arc segments and multi-subpath closed paths. GitHub Actions failures remain outside this work slice as requested.


## 2026-12-16 — L427 consecutive leading zero-length segments in closed marker paths

Extended the existing `marker_test.go` marker-orientation matrix with a closed path containing two consecutive zero-length segments at its start. The test checks that each repeated-coordinate vertex remains independently addressable and inherits the same non-zero closing tangent when orientation wraps across the closed subpath boundary. No new test file or production change.

Validation remains pending. Next extend this same module to trailing and interior consecutive zero-length runs, then cover degenerate quadratic and arc segments and verify marker pixel placement (not only computed angles) against a reference renderer. Keep the SVG marker work grouped in `marker_test.go`.


## 2026-12-16 — L428 trailing and interior zero-length runs in closed marker paths

Added three cases to the existing `marker_test.go` table-driven orientation coverage: a trailing zero-length vertex whose outgoing direction wraps through closepath, and two distinct vertices within an interior run of consecutive zero-length segments. The cases assert that repeated-coordinate vertices retain their individual marker positions while inheriting adjacent non-zero tangent directions. No production change and no new test file.

Validation remains pending. Next inspect parser tangent vectors for degenerate quadratic and arc commands, then add focused orientation and rendered-pixel checks in `marker_test.go`. Continue to keep SVG marker tests grouped in this file.


## 2026-12-16 — L429 degenerate quadratic and arc marker tangent fallback

Expanded the existing all-zero closed-path marker orientation test cases in `marker_test.go` to include a fully degenerate quadratic Bézier segment and a zero-radius arc whose endpoint coincides with its start. Both are expected to follow the existing no-defined-tangent positive-X fallback. This is a test-only conformance slice; no new test file or production change.

Validation remains pending, especially parser acceptance and normalization of the zero-radius arc. Next execute focused parser/marker tests, inspect any failures before changing implementation, and add rendered marker-pixel assertions for the confirmed cases. Keep the marker coverage grouped in `marker_test.go`.

## 2026-12-16 — L430 implicit post-close marker tangent continuation

Fixed a closed-path marker direction gap for path data that continues drawing after closepath without an intervening moveto. The parser now distinguishes explicit moveto subpaths from implicit continuation subpaths and propagates the first non-zero outgoing tangent from the continuation to both closed-boundary marker vertices. Zero-length initial continuation segments are skipped; an explicit moveto prevents propagation. Added a grouped regression matrix and render-level pixel-parity cases to the existing marker_test.go. The raster cases compare auto orientation with equivalent explicit angles for implicit continuation, zero-length continuation, and explicit-moveto isolation. No new test file. Runtime Go tests and independent renderer comparison remain pending.

## 2026-12-16 — L431 implicit continuation curve tangents

Extended the Marker regression matrix to cover cubic and quadratic continuation segments after closepath, including a zero-length quadratic before a usable cubic tangent. Added a chained-closed-subpath test to ensure each closed boundary inherits the first segment of its immediate continuation rather than a later subpath. Tests remain grouped in marker_test.go; no new test file or production-code change. Runtime Go tests and independent renderer comparison remain pending.

## 2026-12-16 — L432 near-reversal Marker angle bisector

Changed markerOrientation so the incoming-direction fallback is used only when the normalized incoming/outgoing vector sum is exactly zero, matching the SVG marker rule. The previous 1e-12 magnitude threshold incorrectly treated sufficiently small but non-zero bisectors as exact reversals. Added grouped positive/negative near-reversal cases, an exact-reversal control, and a parsed-path near-reversal geometry check in marker_test.go. Runtime Go tests and reference-renderer comparisons remain pending.

## 2026-12-16 — L433 marker-mid mixed-subpath placement

Added a render-level regression for marker-mid over a path containing an open first subpath, an intermediate closed subpath, and a final open subpath. The test checks interior vertices at subpath boundaries and confirms marker-mid is excluded only from the first and final vertices of the complete path data. Tests remain consolidated in marker_test.go. Execution and external renderer comparison remain pending.

## 2026-12-16 — L434 auto-start-reverse continuation

Added a render-level regression that compares `auto-start-reverse` marker-start output against the explicit angle obtained by adding 180 degrees to the inherited automatic orientation. Cases cover implicit line continuation, zero-length continuation skipping, quadratic continuation, and explicit moveto isolation. Tests remain consolidated in marker_test.go. Execution and external conformance comparison remain pending.

## 2026-12-16 — L435 analytic arc marker tangents

Fixed marker direction metadata for SVG elliptical arcs. The parser previously inferred endpoint tangents from the first and last flattened chords; it now derives start/end directions from the SVG endpoint-to-center arc geometry and ellipse derivatives. Degenerate same-endpoint arcs yield zero tangents; zero-radius arcs use the straight-line direction; radii are normalized by absolute value. Added focused tests and an implicit closed-subpath arc-continuation regression in the existing marker_test.go. Execution remains pending; reverse-sweep coverage is now included; next add rotated ellipse and large-arc fixtures.

## 2026-12-16 — L436 rotated and large-arc tangent coverage

Added consolidated marker regressions for rotated elliptical arcs, large-arc selection, reverse sweep, and rotation-sensitive endpoint derivatives. The test rejects invalid/zero tangent vectors and checks that parameter changes which select different arc geometry do not collapse to the same tangent direction. Tests remain in marker_test.go. Execution and independent reference-vector comparison are pending.

## 2026-12-16 — L437 independent Arc tangent references

Added reference checks derived directly from ellipse parameterization and its analytic derivative for rotated small arcs, rotated large arcs, and reverse sweep. Added a radii-correction fixture whose endpoint chord forces the SVG radii scaling step, with expected tangent directions from the corrected ellipse. All cases remain consolidated in marker_test.go. Execution is pending; do not treat these regressions as passing until run in a Go environment.


## 2026-12-16 — L447 rotated arc marker reverse-sweep endpoint symmetry

Extended the existing independent ellipse-derivative matrix in `marker_test.go` with the complementary traversal of the same rotated small-arc endpoints (`start=20°`, `end=100°`, `sweep=false`). The existing case traverses the endpoints in the opposite order; this addition ensures both endpoint orderings exercise reverse-sweep tangent direction while keeping the expected vectors derived from the analytic ellipse derivative. Tests remain consolidated in `marker_test.go`; no new test file or production-code change.

Validation remains pending because no local Go execution has been performed in this session. Next continue SVG path/marker conformance in the same test module: verify parsed SVG arc flags and rendered marker pixels for the four large-arc/sweep combinations, then address any demonstrated implementation mismatch. Do not report source-level cases as passing until focused and full Go tests run. GitHub Actions runner-allocation failures remain temporarily waived as requested.

## 2026-12-16 — L448 rendered Marker coverage for all elliptical-arc flag pairs

Added `TestArcMarkerRenderingCoversAllLargeArcAndSweepFlagPairs` to the existing consolidated `marker_test.go`. The fixture renders an `orient="auto"` end marker on a rotated elliptical arc for all four combinations of `large-arc-flag` and `sweep-flag`. Since the path itself is unpainted, the resulting raster isolates Marker endpoint orientation; each case must paint visible marker pixels near the endpoint and every pair must produce a distinct raster.

No production change or new test file was needed. This complements L414–L416 path grammar/degeneracy coverage and L435–L447 analytic tangent-vector coverage with an end-to-end marker-rendering check. Status: authored, not executed. Local focused/full Go tests, `go vet ./...`, and independent renderer comparison remain outstanding. Next: add a grouped rendering equivalence matrix for compact versus separated arc flags with Marker output, then audit zero-radius and coincident-endpoint arc marker placement against the normative no-segment rules. Keep these cases in `marker_test.go` and `path_parser_test.go`.

## 2026-12-16 — L449 compact arc-flag grammar through Marker rendering

Added `TestArcMarkerCompactFlagsRenderLikeSeparatedFlags` to the existing `marker_test.go`. The table covers all four large-arc/sweep combinations where the two one-character flags and the following positive endpoint coordinate are adjacent. Each compact path is rendered with an automatic end Marker and compared byte-for-byte with its whitespace-separated equivalent, extending the parser-only compact-flag tests in `path_parser_test.go` through the renderer.

No production change or new test file was needed. Status: authored, not executed; focused/full Go tests, vet, and independent renderer comparison remain outstanding. Next: verify Marker placement/orientation for zero-radius arcs against an equivalent line and for coincident-endpoint arcs against the SVG no-segment behavior, keeping rendering cases in `marker_test.go` and parser cases in `path_parser_test.go`.

## 2026-12-16 — L450 degenerate arc Marker rendering

Added two grouped render-equivalence regressions to the existing `marker_test.go`:
- A zero-radius elliptical arc with both start and end Markers must render byte-for-byte like the equivalent straight-line path, covering the required line-direction fallback.
- A coincident-endpoint arc with start/end Markers must render like a move-only path, ensuring the degenerate arc contributes no additional geometry or tangent.

The cases reuse the consolidated Marker test module; no new test file or production change was introduced. Status: authored, not executed. Local Go tests, vet, and independent renderer comparison remain outstanding. Next audit zero-length arc segments embedded between non-degenerate path segments and verify Marker-mid placement/tangent inheritance at those repeated vertices.

## 2026-12-16 — L451 degenerate arcs embedded between Marker vertices

Added two render-equivalence cases to the consolidated `marker_test.go`:
- A zero-radius arc between ordinary line segments must preserve the same `marker-mid` vertices as its equivalent sequence of straight segments.
- A coincident-endpoint arc inserted between two line segments must not add or alter a `marker-mid` vertex compared with the path that omits the arc.

These cases exercise interior path vertices rather than only isolated start/end markers, extending L450's degenerate-arc checks. No new test file or production change. Status: authored, not executed; focused/full Go tests and independent SVG renderer comparison remain pending. Next: cover closed-subpath joins where a degenerate arc sits immediately before/after `Z`, including start/end marker direction and the closing-segment mid marker.

## 2026-12-16 — L452 degenerate arcs at closed-subpath joins

Added two closed-path rendering comparisons in `marker_test.go`:
- A coincident-endpoint arc immediately before `Z` must not change start, mid, or end Marker output.
- A zero-radius arc immediately before `Z` must match the equivalent explicit line segment, including the closing join's Marker directions.

The fixtures use distinct start/mid/end marker colors so differences in marker placement or orientation affect the raster. Tests remain grouped in the existing Marker module. Status: authored, not executed. Next: cover the same degenerate-arc cases immediately after a closepath followed by a new moveto/subpath, ensuring no tangent or marker vertex leaks across subpath boundaries.

## 2026-12-16 — L453 post-closepath subpath tangent isolation

Added a table-driven regression in the existing `marker_test.go` for zero-radius and coincident-endpoint arcs placed in a new subpath after `Z`. Each rendering is compared with an equivalent path that omits the degenerate arc. Distinct start/mid/end marker shapes make the comparison sensitive to accidental tangent or vertex inheritance from the preceding closed subpath.

No new test file or production change. Status: authored, not executed. Next: broaden Path/Marker interaction coverage to quadratic and cubic segments adjacent to degenerate arcs, checking incoming/outgoing tangent selection for `marker-mid` without adding duplicate fixtures outside the existing test module.

## 2026-12-16 — L454 Bezier/arc Marker-mid joins

Added grouped cases to the existing `marker_test.go`:
- Four render-equivalence cases place a zero-radius arc between quadratic and cubic segments (quadratic/cubic in both orders and like-curve pairs). Each must match the same path with the degenerate arc represented as its equivalent line segment.
- A non-degenerate elliptical arc between quadratic and cubic segments must render a visible `marker-mid`, exercising a real curve/arc/curve junction.

No new test file or production implementation change. Status: authored, not executed; verify the fixture's expected Marker-mid geometry when Go tests can run. Next: add tangent-sensitive comparisons for quadratic/cubic endpoint derivatives adjacent to elliptical arcs, then cover smooth `T`/`S` command reflection at those joins.

## 2026-12-16 — L455 smooth Bezier tangent reflection in Marker rendering

Added a four-case raster-equivalence table to the consolidated `marker_test.go`. It compares smooth quadratic `T` and smooth cubic `S` commands with explicit `Q`/`C` control points, both after their matching curve command and after an elliptical arc (where the smooth command must not inherit an unrelated prior curve control point).

No new test file or production change. Status: authored, not executed. The explicit-control fixtures should be reviewed alongside the renderer's smooth-command parser before treating them as conformance evidence. Next: extend smooth-command equivalence to repeated relative commands and multiple subpaths, then resume arc endpoint tangent comparisons against analytically equivalent curve fixtures.

## 2026-12-16 — L456 relative/repeated smooth commands and subpath reset

Added two table-driven rendering tests to the existing `marker_test.go`:
- Relative `t`/`s` and repeated implicit `T`/`S` coordinate groups are compared against equivalent explicit `Q`/`C` paths.
- A new `M` subpath resets smooth quadratic/cubic control-point reflection; `T`/`S` at the start of that subpath are compared against explicit curves whose first control point is the current point.

No new test file or production change. Status: authored, not executed. Next: add tangent-sensitive Marker checks for smooth commands after arcs and for repeated relative smooth segments, then audit arc-to-Bezier endpoint direction cases with independently calculated fixtures.

## 2026-12-16 — L457 arc-to-smooth-Bezier Marker direction equivalence

Added a four-case raster comparison in the existing `marker_test.go`. Absolute and relative smooth quadratic/cubic commands (`T`, `S`, `t`, `s`) immediately following elliptical arcs are compared with explicit `Q`/`C` control-point forms. Fixtures include distinct start, mid, and end markers with automatic orientation, making tangent-direction differences observable across the entire subpath.

No new test file or production change. Status: authored, not executed. Next: verify the path parser's repeated relative smooth-command grouping and add arc endpoint tangent cases where the first/last Bezier control points are deliberately non-coincident with their endpoints.

## 2026-12-16 — L458 compact relative smooth-command grammar

Added `TestSVGRepeatedRelativeSmoothCommandsCompactGrammar` to the existing consolidated `path_parser_test.go`. It compares compact and expanded path parsing for relative `t`/`s`, comma-separated parameters, repeated implicit coordinate groups, and adjacent signed coordinates.

No new test file or production change. Status: authored, not executed. Parser cases should be validated against the actual SVG path-data grammar when Go tests can run; in particular, preserve strict handling of malformed comma placement and incomplete parameter groups. Next: add Marker-render equivalence for compact repeated relative smooth commands and explicit-curve forms, then cover subpath reset after relative moveto.

## 2026-12-16 — L459 compact smooth-command Marker rendering

Added `TestCompactRepeatedRelativeSmoothMarkersMatchExplicitCurves` to the existing `marker_test.go`. It compares rendered `marker-mid` output for comma-separated repeated relative `t`/`s` groups and adjacent signed numeric arguments against equivalent explicit quadratic/cubic segments.

No new test file or production change. Status: authored, not executed. Next: cover relative `m` subpath starts followed by `t`/`s`, ensuring both the current point and smooth-control state are reset correctly; add malformed compact smooth-command parser cases only where required by the SVG grammar.

## 2026-12-16 — L460 relative moveto smooth-state reset

Added matching parser and rendering regressions in the existing consolidated test files:
- `path_parser_test.go`: relative `m` after `Z` followed by `t` or `s` is compared with an explicit absolute `M` and a curve whose first control point is the current point.
- `marker_test.go`: the same paths compare Start/Mid/End Marker rasters, checking that smooth tangent state from the closed prior subpath does not leak into the new subpath.

No new test file or production change. Status: authored, not executed. Next: review and tighten compact-number grammar edge cases (sign-delimited values, comma-wsp, and invalid repeated separators) in the existing path parser tests, then add end-to-end Marker comparisons for the valid compact forms.

## 2026-12-16 — L461 malformed compact smooth-command arguments

Added `TestSVGCompactSmoothCommandRejectsMalformedArguments` to the existing `path_parser_test.go`. It checks that `T` and `S` reject doubled commas, commas immediately after command letters, trailing commas, and incomplete coordinate/control-point groups.

No new test file or production change. Status: authored, not executed; confirm that each rejection matches SVG path-data grammar and that parser errors remain deterministic. Next: run focused parser/Marker tests when repository access is available, then use any failures to correct implementation rather than weakening conformance assertions.

## 2026-12-16 — L462 compact numeric separators and Marker equivalence

Added focused coverage to the existing consolidated test files:
- `path_parser_test.go`: adjacent signed coordinates, fractional values, exponent notation, comma-wsp, and mixed absolute/relative smooth commands are compared with equivalent spaced paths.
- `marker_test.go`: compact signed/fractional/exponent path data is compared against spaced equivalents with automatic Start/Mid/End Marker orientation.

No new test file or production change. Status: authored, not executed. Next: cover mixed absolute/relative `T` and `S` sequences with repeated parameter groups, then test command-family transitions that must clear the previous smooth-control point.

## 2026-12-16 — L463 smooth-control reset across command families

Added paired parser and Marker tests in the existing module files. Quadratic `T` and cubic `S` commands are checked after switching from the other curve family and after arc/line commands. Each shorthand path is compared with an explicit curve whose first control point is the current point, verifying that unrelated stale reflection state is not reused.

No new test file or production change. Status: authored, not executed. Next: test mixed absolute/relative repeated `T`/`S` sequences and transitions through closepath, horizontal/vertical lines, and move commands, including Marker endpoint direction.

## 2026-12-16 — L464 smooth-state reset after non-curve commands

Added paired parser and Marker comparisons for `T`/`S` after horizontal/vertical lines, closepath, and a new moveto. The shorthand forms are compared with explicit curves starting with their first control point at the current point, including automatic Marker orientation.

No new test file or production change. Status: authored, not executed. Next: inspect repeated mixed absolute/relative smooth-command groups and curve endpoint tangent handling, then attempt focused test execution if a working repository checkout is available.

## 2026-12-16 — L465 mixed absolute/relative smooth commands

Added parser comparisons for alternating `T`/`t` and `S`/`s` command sequences, including implicit repeated groups, against equivalent explicit `Q`/`C` segments. Added Marker raster comparisons for alternating quadratic and cubic smooth commands with automatic orientation.

No new test file or production change. Status: authored, not executed. Next: cover endpoint-degenerate smooth curves and Marker tangent fallback, then test closepath joins and first/last vertex Marker behavior.

## 2026-12-16 — L466 malformed SVG numeric tokens

Added `TestSVGPathRejectsMalformedNumericExponentsAndFractions` to the existing `path_parser_test.go`. It covers missing exponent digits, malformed exponent signs, repeated decimal points, fractional suffixes after exponents, bare decimal points, and malformed numeric tokens inside smooth quadratic commands.

No new test file or production change. Status: authored, not executed. Next: verify parser rejection behavior and inspect finite-number/range handling, then add closed-curve Marker tangent cases only with explicit geometric expectations.

## 2026-12-16 — L467 finite coordinate boundaries

Added `TestSVGPathFiniteCoordinateBoundaries` to the consolidated `path_parser_test.go`. It checks acceptance of the largest finite float64 coordinate and rejection of out-of-range exponents plus overflow from relative line and moveto coordinate addition.

No new test file or production change. Status: authored, not executed. The tokenizer and parser already contain explicit finite-number and post-command coordinate checks; these tests lock down those boundaries. Next: cover finite but extreme curve controls and closed-curve marker tangent behavior with explicit geometric comparisons.

## 2026-12-16 — L468 closed-subpath Marker tangent wrapping

Added `TestClosedSubpathStartEndMarkerOrientationsUseWrappedTangents` to the existing `marker_test.go`. It checks the exact bisector angle at a closed subpath's initial/closing vertex for `auto`, and the 180-degree reversal for `auto-start-reverse`.

No new test file or production change. Status: authored, not executed. The test supplies explicit incoming/outgoing vectors at the closure seam to isolate marker orientation semantics. Next: add degenerate closed-curve and zero-length segment cases, then inspect whether extreme finite curve flattening stays within point budgets.

## 2026-12-16 — L469 zero-length closed-seam Marker tangents

Added `TestClosedSubpathZeroLengthSeamInheritsMarkerTangents` to the existing `marker_test.go`. It checks Start, Mid at a duplicate seam vertex, and End orientation when a zero-length segment borders the closure seam; each must inherit the nearest non-zero incoming/outgoing directions.

No new test file or production change. Status: authored, not executed. Next: inspect extreme finite curve flattening and aggregate point-budget enforcement, then attempt focused Go tests if an executable checkout is available.


## 2026-12-16 — L470 extreme finite curve flattening and point-budget boundaries

Next Path/Marker conformance increment. Keep all parser regressions in the existing `path_parser_test.go`; do not create a standalone test file.

- Add direct quadratic and cubic flattening checks for very large but finite coordinates, including collinear control points that should terminate without producing non-finite samples.
- Exercise strongly curved finite inputs with deliberately small point budgets and require `ErrDocumentTooComplex` before the output slice exceeds its limit.
- Verify the parser propagates the same bounded-failure behavior for curve commands and does not return partially accepted geometry on budget exhaustion.
- Follow with focused review of the flattening depth cap, extreme-coordinate distance arithmetic, and aggregate accounting across multiple curve commands/subpaths. Only change production behavior when a concrete mismatch is demonstrated.

Status: source-level regressions added to the existing `path_parser_test.go` for extreme finite collinear quadratic/cubic curves, non-finite output prevention, and strict point-budget exhaustion in both flatteners. The parser-level cases also verify finite extreme curves remain accepted. No production mismatch has yet been demonstrated, so implementation code was left unchanged. Go tests, `go vet ./...`, and independent SVG reference-renderer comparisons remain unverified and must not be reported as passing until actually run. GitHub Actions runner-allocation failures remain temporarily waived as requested. Next: inspect aggregate point accounting across multiple curve commands/subpaths and validate the depth-18 fallback semantics.


## 2026-12-16 — L471 extreme-distance arithmetic and curve subdivision depth

Continue in the existing Path conformance files; no new test file.

- Lock down pointLineDistance for finite coordinates spanning opposite float64 extremes, including small perpendicular offsets that must remain measurable after normalization.
- Verify both quadratic and cubic flatteners honor the recursion-depth cap while still respecting the output point budget.
- Exercise parser-level aggregate accounting across consecutive curve segments and independent subpaths where practical, asserting ErrDocumentTooComplex and no successful partial result.
- Review the interaction between normalized distance, multiplication back by coordinate scale, midpoint arithmetic, and the depth-18 fallback. Fix production code only for a reproducible geometric or resource-bound violation.

Status: source-level regressions added to the existing path_parser_test.go. New cases cover perpendicular distance preservation for horizontal/vertical lines spanning opposite float64 extremes, degenerate extreme-coordinate lines, and quadratic/cubic depth-limited subdivision under a strict 32-point budget. No production mismatch was demonstrated in this inspection, so production code remains unchanged. Tests have not been executed; run focused Go tests and the full suite when an executable checkout is available. Do not infer test success from successful GitHub file commits. Next: add aggregate-budget parser cases across multiple curves/subpaths and inspect whether SVG bounds calculations remain finite for the same extreme geometries.


## 2026-12-16 — L472 aggregate Path point-budget accounting

Keep the work in the existing path_parser_test.go; do not add another test file.

- Add table-driven boundary coverage for pathPointBudgetExceeded at zero, exact-limit, one-over-limit, negative, and invalid-additional-count cases.
- Verify the same aggregate budget semantics used by move, line, arc, and curve parsing; review each command's reservation and accounting path for off-by-one errors.
- Inspect repository bounds implementation and add finite-extreme-coordinate regression coverage in its existing test file if a concrete behavior is exposed.
- Avoid constructing million-point parser fixtures when the budget helper can be tested directly and deterministically. Only change production code when a reproducible mismatch is found.

Status: source-level regressions added to the existing path_parser_test.go. New table-driven cases cover empty, exact-limit, one-over-limit, negative, and invalid aggregate counts; a separate test verifies that moveto consumes exactly one point and a rejected moveto does not mutate accounting. Review found the helper's subtraction guarded by the valid point-count range, and the move reservation rejects before mutation. Existing geometry_bounds_test.go already covers finite geometry, non-finite rejection, transformed overflow, and cubic extrema; no additional bounds change was justified from this pass. Tests have not been executed. Next: audit arc and implicit-subpath accounting with focused command-level tests, then inspect the bounds implementation for finite-but-extreme values.


## 2026-12-16 — L473 arc and implicit-subpath budget conformance

Continue in path_parser_test.go; keep arc and Path parser cases grouped with the existing Path tests.

- Reconcile existing arc tessellator budget tests with parser-level accounting, including same-endpoint arcs (zero emitted points), zero-radius arcs (one endpoint), and arcs that need more points than the remaining allowance.
- Cover implicit subpath starts after closepath for line, quadratic/cubic, and arc commands, checking that the restored current point is counted once and geometry is equivalent to an explicit moveto form.
- Audit parser point-count deltas against generated points for every command family, including repeated parameter groups and relative commands.
- Inspect finite extreme-coordinate bounds behavior in the existing geometry tests; change production code only for a reproducible discrepancy.

Status: added TestParsePathArcAfterClosePathMatchesExplicitSubpathStart to the existing path_parser_test.go. It compares implicit versus explicit post-closepath arc subpaths for ordinary arcs, zero-radius arcs, and same-endpoint arcs, including the restored initial point. Existing direct arc tessellation tests already cover zero/insufficient point budgets; existing parser tests cover implicit line and curve starts, so those were not duplicated. No production defect was demonstrated. Tests have not been executed in this workflow. Next: inspect finite-but-extreme path bounds and add only missing regression cases to geometry_bounds_test.go.


## 2026-12-16 — L474 finite-coordinate bounds span safety

Keep bounds regressions in geometry_bounds_test.go; do not create a new test file.

- Test local geometry bounds containing finite coordinates near opposite float64 extremes.
- Verify that coordinate finiteness is distinguished from a representable finite width/height; downstream layout must not treat an infinite span as usable geometry.
- Exercise exact cubic extrema with extreme finite control points and confirm all reported extrema remain finite and enclosed.
- Inspect floatBounds.usable and its callers. Make the smallest production change only if a finite-coordinate range with overflowing extent is currently accepted as usable.

Status: reproduced a bounds usability gap: floatBounds.finite validated each endpoint but floatBounds.usable accepted a finite-coordinate rectangle whose width or height overflowed to infinity. Updated engine.go so usable additionally requires finite width and height. Added two cases to the existing geometry_bounds_test.go: opposite-MaxFloat64 endpoints remain valid finite coordinates but are not usable layout bounds, and cubic extrema with extreme finite controls remain finite and are likewise not usable when their span is unrepresentable. Changes are committed; tests have not been executed in this workflow. Next: inspect callers of usable and width/height to ensure rejected bounds consistently trigger safe fallback/error handling, then extend Path+Marker extreme-coordinate interaction coverage.


## 2026-12-16 — L475 Marker orientation finite-arithmetic safety

Keep Marker regressions in marker_test.go.

- Audit fallback tangent construction when incoming/outgoing vectors are absent and points use opposite extreme finite coordinates.
- Ensure SVG angle unit conversion cannot return NaN or infinity after parsing a finite numeric value (notably very large rad/turn values).
- Add direct markerOrientation and parseMarkerAngle boundary tests; preserve existing normal-angle behavior.
- Change production code only for reproducible non-finite orientation results.

Status: reproduced and fixed both arithmetic edges in marker.go. Fallback tangent construction now uses direct differences when representable and scales coordinates before subtraction when opposite finite extremes would overflow. parseMarkerAngle now rejects non-finite converted degree values with the existing safe zero fallback. Added two regressions to the existing marker_test.go: extreme finite fallback tangent direction and rad/turn conversion overflow. Changes are committed; tests have not been executed in this workflow. Next: audit Marker transform composition and marker viewport/reference arithmetic for overflow from finite inputs, then add render-level Path+Marker cases.


## 2026-12-16 — L476 Marker reference and transformed tangent safety

Keep regressions in marker_test.go.

- Guard percentage refX/refY arithmetic against overflow while retaining finite valid percentages.
- Keep transformed Marker tangent vectors finite for large but finite transform coefficients and input vectors; these vectors affect orientation, not geometry position.
- Add direct boundary tests for reference coordinates and transformed tangent direction.
- Inspect marker viewport transform composition and ensure existing checked matrix multiplication continues to reject unsupported overflow.

Status: reproduced and fixed both arithmetic edges in marker.go. Percentage refX/refY now computes the percentage factor before multiplying and falls back when the result is non-finite; non-finite numeric references also use the supplied fallback. transformMarkerVectors now independently scales the matrix linear coefficients and tangent vector before multiplication, preserving direction while avoiding intermediate overflow. Added two cases to the existing marker_test.go for overflowing/large finite percentage references and extreme finite transformed tangent vectors. Marker viewport placement still uses checked matrix composition and returns ErrUnsupportedTransform on overflow. Changes are committed; tests have not been executed in this workflow. Next: add render-level Path+Marker regressions for strokeWidth units, non-scaling-stroke, and marker viewport clipping under nested transforms.


## 2026-12-16 — L477 Path + Marker render integration

Keep Marker rendering regressions grouped in marker_test.go.

- Add Render-level fixtures for markerUnits="strokeWidth" versus userSpaceOnUse and assert the rendered marker footprint responds to stroke width as specified.
- Cover non-scaling-stroke under a non-uniform parent transform and verify marker geometry remains visible and bounded in the target viewport.
- Cover marker viewport clipping versus overflow="visible" using pixel-level assertions.
- Keep each fixture small and deterministic; do not create another test file.

Status: added four Render-level regressions to the existing marker_test.go, plus shared fixture/pixel-count helpers. Coverage now compares strokeWidth marker footprint at stroke widths 1 and 4, verifies userSpaceOnUse footprint is invariant to stroke width, exercises non-scaling-stroke under scale(2 1), and compares hidden versus visible marker overflow. Changes are committed. Tests have not been executed in this workflow, so pixel expectations remain unverified. Next: run focused Go tests where execution is available; then tighten any failing fixture expectations and add marker viewBox/refX/refY viewport clipping combinations.


## 2026-12-16 — L478 Marker viewBox and nested transform conformance

Keep all Marker render tests in marker_test.go; reuse existing fixtures rather than duplicating already-covered basics.

- Extend Marker viewBox mapping coverage with preserveAspectRatio meet/slice alignment and non-zero viewBox origins.
- Verify refX/refY are applied in the viewBox coordinate system after aspect-ratio mapping.
- Add Path + Marker integration cases under nested translate/scale transforms, including viewport clipping boundaries.
- Add multi-subpath start/mid/end placement equivalence checks only where existing tests do not already cover the case.

Status: added two Render-level Path + Marker regressions to the existing marker_test.go. One combines a non-zero viewBox origin, xMidYMid meet mapping, viewBox-space refX/refY, and nested translate/scale transforms; the other checks marker viewport clipping after nested transforms. Existing coverage for basic viewBox clipping, reference coordinates, percentage dimensions, and multi-subpath placement was reused rather than duplicated. Changes are committed. Tests have not been executed in this workflow, so pixel coordinates and clipping assertions remain unverified. Next: validate these fixtures in a Go test environment, then audit preserveAspectRatio slice/none and marker overflow behavior under rotated/skewed ancestors.


## 2026-12-16 — L479 Marker preserveAspectRatio and affine clipping

Keep additions in marker_test.go and build on the existing Render-level pixel helpers.

- Compare Marker viewBox preserveAspectRatio="slice" and "none" against meet using deliberately asymmetric marker geometry.
- Exercise Marker viewport clipping under rotated and skewed ancestor transforms.
- Compare overflow="hidden" and overflow="visible" with the same transformed fixture and verify visible paint extends beyond the viewport clip.
- Reuse existing meet/reference and nested translate/scale tests; do not duplicate those cases.

Status: added two Render-level regressions to marker_test.go. The first compares asymmetric marker content under preserveAspectRatio="xMidYMid slice" and "none", asserting the slice footprint is larger. The second compares overflow="hidden" and "visible" under combined rotate and skew ancestor transforms, asserting visible overflow paints beyond the viewport clip. Existing meet and nested translate/scale tests were reused. Changes are committed. Tests have not been executed in this workflow, so the pixel-count expectations remain unverified. Next: inspect Marker overflow defaults and transform composition for non-uniform scale plus rotation; add focused regressions for nested marker viewports and marker-start/mid/end placement where gaps remain.


## 2026-12-16 — L480 Nested Marker viewports and rotated non-scaling geometry

Keep Marker regressions grouped in the existing `marker_test.go`; do not add a new test file.

- Verify a marker rendered inside another marker is clipped by the containing marker's viewport, even when the nested marker paints beyond that viewport.
- Exercise `vector-effect="non-scaling-stroke"` marker placement under a composed non-uniform scale plus rotation, comparing it pixel-for-pixel with the equivalent geometry authored directly in world coordinates.
- Reuse the existing marker pixel helpers and keep the fixtures deterministic.
- Inspect marker-start/mid/end placement under the same affine composition; add cases only if the existing consolidated tests leave a real gap.

Status: added two Render-level regressions to `marker_test.go`: nested marker paint must remain clipped by the outer marker viewport, and a non-scaling marker under `translate + rotate + non-uniform scale` must match an equivalent world-space path. No production change was indicated by source inspection. The tests are committed on `main` but have not been executed; pixel expectations remain unverified. GitHub Actions failures remain deferred as requested. Next: inspect marker overflow default semantics and marker transform composition for nested viewports under non-uniform scale plus rotation, then close any demonstrated marker-start/mid/end placement gaps without duplicating existing tests.


## 2026-12-16 — L490 marker properties on SVG basic shapes

Continue Marker protocol coverage in the existing `marker_test.go`; do not create a new test file.

- Verify that `marker-start` and `marker-end` are applied to the equivalent paths of `line`, `polyline`, `polygon`, `rect`, `circle`, and `ellipse`.
- Assert marker placement at each shape's spec-defined first/final vertex; for closed basic shapes, start and end coincide at the closure vertex.
- Reuse the existing Render and red-pixel helpers, with small deterministic fixtures and no duplicate Path-only tests.
- If a mismatch is demonstrated, trace the shape-to-path conversion and marker dispatch before making the smallest production correction. Otherwise, record the regression coverage and keep implementation unchanged.

Status: planned. Next: add the table-driven shape coverage to `marker_test.go`, update `SVG_FEATURE_COVERAGE.md`, and proceed to automatic tangent/orientation checks for the same shape families. Go tests and independent-renderer comparisons must remain explicitly unverified until actually executed. GitHub Actions runner failures remain deferred as requested.


## 2026-12-16 — L491 Basic-shape marker orientation parity

Keep Marker protocol tests grouped in `marker_test.go`. Added full-raster equivalence cases for all six SVG basic shape families, comparing `marker-start`, `marker-mid`, and `marker-end` with equivalent Path geometry under `orient="auto"` and asymmetric marker artwork. No production change was made. The tests are authored but have not been executed; do not treat the comparisons as passing until focused and full Go tests run. Next: add `auto-start-reverse` and explicit-angle equivalence for basic shapes, then cover zero/degenerate dimensions. Continue to defer GitHub Actions runner-allocation failures as requested.


## 2026-12-16 — L492 Basic-shape marker orientation modes

Extended `marker_test.go` with full-raster comparisons for the six basic SVG shapes against equivalent Path geometry. The cases cover `auto-start-reverse`, fixed `90deg`, and equivalent `0.25turn` angle syntax across marker-start/mid/end. No production code was changed. Tests are authored but unexecuted, so no pass is claimed. Next: zero-size and zero-radius basic shapes, retaining the single consolidated Marker test file.


## 2026-12-16 — L493 Degenerate basic-shape marker semantics

Added differential render coverage in the existing `marker_test.go` for zero-length and degenerate basic shapes, comparing each with equivalent Path data for marker-start/mid/end under `auto-start-reverse`. The fixtures deliberately assert equivalence rather than assuming degenerate shapes paint markers. No production change was made. Tests remain unexecuted and unverified. Next: audit negative dimensions and rounded-rectangle marker equivalence, adding cases only where SVG shape-to-path semantics leave a real gap.


## 2026-12-16 — L494 Rounded-rectangle Marker endpoints

Added rounded-rectangle endpoint comparisons in the existing `marker_test.go`, covering independent corner radii, `rx` inheritance, and radii clamping against equivalent cubic Path outlines. No production implementation was changed. Tests are authored but not executed; their cubic fixtures must be verified by Go tests and an independent renderer. Next: inspect negative dimensions and invalid basic-shape geometry against SVG normative behavior before adding assertions.


## 2026-12-16 — L495 Rounded-rectangle Marker intermediate vertices

Added `TestRenderRoundedRectMarkerMidMatchesEquivalentCubicPath` in `marker_test.go`. The test compares marker-mid rendering for rounded rectangles against cubic Path equivalents, covering inherited, independent, and clamped radii with automatic, auto-start-reverse, and fixed-angle orientation. No production code was changed. Tests are authored but unexecuted. Next: audit negative rectangle dimensions and invalid basic-shape values against SVG semantics before deciding whether they should be ignored, rejected, or rendered as degenerate geometry.


## 2026-12-16 — L496 Negative basic-shape geometry

Added a focused Marker regression for negative rectangle dimensions and negative circle/ellipse radii when marker properties are present. Existing renderer branches return explicit geometry errors before marker placement; the test records that contract and makes no production-code change. Test authored, not executed. Next: valid marker geometry under nested/group transforms and marker viewport transforms.


## 2026-12-16 — L497 Basic-shape Marker rendering

Fixed a missing Marker dispatch in the `rect`, `circle`, and `ellipse` rendering branches. Each now invokes `renderMarkers` with its generated closed outline after fill/stroke painting. Added a differential regression comparing rect marker-start/mid/end with equivalent Path geometry under nested group transforms and element skew. This audit also means earlier basic-shape Marker parity tests must be re-run: before this fix, those branches could produce matching images without painting markers. Tests remain unexecuted. Next: verify actual Marker placement on all six SVG basic shapes, then expand transform and clipping interactions.


## 2026-12-16 — L498 Basic-shape Marker visibility regression

Added a non-parity-based regression requiring red marker pixels and a changed raster when marker attributes are enabled for all six SVG basic shapes. This prevents empty-output false positives in equivalent-Path comparisons. No production code changed in this slice. Tests are authored but not executed. Next: add location/orientation assertions for closed shapes and validate marker placement at their closure seams.




## 2026-12-16 — L499 Marker overflow default under affine transforms

Keep Marker cases in `marker_test.go`.

- Compare omitted `overflow` with explicit `overflow="hidden"` using pixel-identical output.
- Verify `overflow="visible"` paints beyond the marker viewport.
- Exercise the same fixture beneath composed rotation, non-uniform scale, and shear so clipping is tested in transformed viewport space.
- Reuse the existing image equality helper and keep the test in the consolidated Marker file.

Status: added `TestRenderMarkerOverflowDefaultsToHiddenUnderAffineTransforms` to `marker_test.go`. It compares omitted and explicit hidden overflow and checks that visible overflow paints a larger red region under composed affine transforms. Updated the Marker feature inventory. No production change was made because the current marker viewport path already clips every value except explicit visible. Tests remain unexecuted; verify the expected SVG default against the normative specification and run the focused Marker suite before treating this behavior as accepted. Next: audit marker placement and viewport clipping when the marker host has non-uniform scale composed with rotation and shear, including start/mid/end on a closed basic shape.


## 2026-12-16 — L500 Explicit marker overflow values

SVG's marker user-agent stylesheet makes omitted overflow hidden by default. An explicitly specified `overflow="auto"` is different: SVG overflow semantics make auto render all content, while hidden and scroll clip the viewport.

- Updated marker compositing so explicit visible and auto bypass marker viewport clipping; omitted, hidden, and scroll retain clipping.
- Extended the L499 affine-transform regression to assert auto equals visible and scroll equals hidden.
- Kept all Marker tests in `marker_test.go`; no additional test file was created.

Status: production behavior and regression assertions updated in `marker.go` and `marker_test.go`. Normative basis: SVG 2 marker overflow user-agent stylesheet and overflow semantics. Tests remain unexecuted in this workflow. Next: verify CSS cascade/presentation-attribute precedence for marker overflow and run the focused Marker suite.

## 2026-12-16 — L501 Marker paint location on basic shapes

Added a focused location regression to complement the existing all-shapes non-empty-paint test. It checks marker-start/end near the expected initial/final vertices for line, polyline, polygon, rect, circle, and ellipse, plus marker-mid at known vertices for polyline, polygon, and rect. All cases remain grouped in `marker_test.go`. Tests remain unexecuted; expected endpoint behavior for closed shapes and generated curve vertices must be confirmed against SVG 2/reference rendering.


## 2026-12-16 — L502 Correct nested-transform Marker fixture

Repaired the L497 regression so its SVG is well-formed and the comparison genuinely exercises marker-start, marker-mid, and marker-end. Removed the duplicate weaker non-empty-pixel test; retained the stronger per-vertex location regression. No production code changed. Tests remain unexecuted. Next: add orientation-sensitive assertions at the closed seam of rect, polygon, circle, and ellipse, then review marker overflow CSS cascade.


## 2026-12-16 — L503 Closed basic-shape Marker seam

Fixed rect, circle, and ellipse marker point sequences to include the repeated closing vertex, matching SVG closed-subpath marker semantics. This affects only the geometry passed to Marker placement; fill and stroke outlines are unchanged. Added one consolidated regression covering rect, polygon, circle, and ellipse, comparing marker-start/end output under fixed and auto orientation. Tests remain unexecuted. Next: cover auto-start-reverse seam direction, rounded-rectangle seam tangents, and marker overflow CSS cascade.


## 2026-12-16 — L504 Marker cascade and seam direction

Expanded closed-shape seam comparisons to include `auto-start-reverse` start markers against `auto` end markers, preserving fixed-angle and auto cases. Expanded marker overflow tests to check inline CSS precedence over presentation attributes in both directions. No production code changed. Tests remain unexecuted. Next: cover stylesheet rules, rounded-rectangle seam tangents, and marker-mid behavior at flattened curve subdivisions.


## 2026-12-16 — L505 rounded-rectangle seam and stylesheet cascade

Normalized closed rectangle Marker points: append the first coordinate only when the generated outline does not already end there. This avoids a duplicate seam vertex for rounded rectangles, whose final flattened cubic already emits the first point, while preserving closure for square-corner rectangles. Added stylesheet-selector overflow precedence regressions in both directions. Tests remain unexecuted. Next: test curve-subdivision marker-mid parity, selector specificity, and `!important` handling.


## 2026-12-16 — L506 Marker curve subdivision and overflow cascade priority

Keep all Marker regressions in `marker_test.go`; do not add a new test file.

- Compare `marker-mid` placement on rounded-rectangle cubic subdivisions with an equivalent explicit Path, but distinguish SVG path vertices from renderer flattening samples: do not assume every flattening point is a marker vertex.
- Extend the existing marker overflow cascade fixture with competing stylesheet selectors (element, class, ID), source order at equal specificity, and `!important` versus normal declarations.
- Confirm the renderer's CSS cascade behavior before changing production code; only fix a demonstrated mismatch.
- Keep SVG protocol coverage evidence explicit: authored regressions are not passing until Go tests and reference-renderer checks actually run.

Status: phase plan recorded before implementation. Next: inspect marker-mid vertex construction and computed-style cascade, then add the smallest consolidated regression set. GitHub Actions runner failures remain deferred as requested.


L506 implementation update: audited the marker pipeline and confirmed path rendering passes authored `pathSubpath.vertices` (not cubic flattening samples) to Marker placement. Added a regression proving a single cubic segment has no interior `marker-mid` vertex. Extended the existing overflow cascade regression with element/class/ID specificity, equal-specificity source order, and `!important` priority cases. All cases remain in `marker_test.go`; no new test file or production change was needed. Tests are authored but unexecuted. Next: validate rounded-rectangle marker-mid semantic vertices against its generated path representation and run the focused Marker suite when local execution is available.


L506 follow-up implementation: the rounded-rectangle renderer previously passed every flattened cubic sample to Marker placement, incorrectly treating rasterization subdivisions as semantic SVG vertices. Added `roundedRectMarkerVertices` and changed the `rect` branch to pass only the authored-equivalent segment endpoints (including the closed seam), while retaining the flattened outline for fill/stroke. Existing L495 cubic-Path marker-mid parity cases now exercise this correction. The single-cubic and CSS cascade tests remain grouped in `marker_test.go`. No new test file was added. Runtime tests are still unexecuted. Next: audit equivalent semantic marker vertices for circle/ellipse and run the consolidated Marker suite.


## L507 — Circle and ellipse marker semantic vertices

- Audit SVG 2 equivalent-path semantics for circle/ellipse and how markers are positioned on their implicit curved segments.
- Compare circle/ellipse marker-start, marker-mid, and marker-end against explicitly authored equivalent paths using the same arc segmentation, `orient=auto`, and `auto-start-reverse`.
- Avoid treating adaptive raster tessellation points as semantic Marker vertices; keep raster geometry unchanged.
- Consolidate all regressions in `marker_test.go`; do not add test files.
- Execute focused tests and an independent SVG reference renderer when available; do not claim unexecuted tests pass.

Status: planned before implementation. GitHub CI runner errors remain deferred.


L507 implementation update: SVG 2 specifies circle and ellipse equivalent paths as four quarter-ellipse arc segments, starting at 3 o'clock and proceeding clockwise. Replaced the adaptive ellipse polygon used for Marker placement with four semantic arc vertices plus the closing seam and analytic incoming/outgoing tangents. Raster fill/stroke still uses the adaptive polygon. Added `TestRenderCircleEllipseMarkersMatchEquivalentArcPaths` to the existing `marker_test.go`, comparing circle and ellipse against explicit four-arc Paths for marker-start/mid/end and `auto`, `auto-start-reverse`, and fixed-angle orientation. No new test file. Runtime tests remain unexecuted; reference-renderer comparison remains outstanding.

## L508 — Basic-shape semantic vertices and marker shorthand/cascade

- Audit rect/circle/ellipse/polygon/polyline/line against SVG 2 equivalent paths, including zero radii, clamped rounded corners, closure seam, and zero-length segments.
- Add compact parity tests for `marker` shorthand expansion and inherited marker properties, including CSS overrides and `!important` where supported by the style resolver.
- Verify marker painting order at coincident start/mid/end vertices and preserve semantic tangent vectors under affine and non-scaling-stroke transforms.
- Keep all tests in `marker_test.go`; only add production code for demonstrated mismatches.
- Execute focused and full Go tests, then compare key cases with a browser/reference SVG renderer.

Status: planned before next implementation. CI runner errors remain deferred.


L508 implementation update: added inherited `markerProperty` resolution in `marker.go`. It resolves marker-start/mid/end on the current element, falls back to the SVG 2 `marker` shorthand, and walks ancestors for inherited values; `inherit`/`unset` continue up the tree and `initial` resolves to `none`. Added `TestRenderMarkerShorthandAndInheritance` in `marker_test.go` for presentation shorthand, stylesheet shorthand on an ancestor, child longhand override, and child shorthand override. No new test file. Remaining L508 work: verify shorthand/longhand cascade ordering when both are declared on the same element, coincident marker paint order, and tangent behavior under transforms. Runtime tests remain unexecuted.

## L509 — Marker declaration cascade and coincident vertex ordering

- Resolve shorthand versus longhand cascade precedence across presentation attributes, stylesheet specificity/source order/`!important`, and inline declarations.
- Add explicit pixel-level overlap tests for marker-start, marker-mid, and marker-end painting order at a shared closed-path seam and repeated vertices.
- Verify inherited marker values across nested groups and `<use>` shadow instances.
- Keep tests consolidated in `marker_test.go`; production changes only for reproduced mismatches.
- Run focused/full Go tests and browser/reference-renderer comparisons.

Status: planned before next implementation; CI runner errors remain deferred.


L509 implementation update: added pixel-level overlap coverage proving SVG marker painting order at coincident vertices: marker-start first, marker-mid next, marker-end last. Also moved marker shorthand/inheritance into computed `svgStyle` (`markerStart`, `markerMid`, `markerEnd`) so inherited values flow through render contexts, including `<use>` instances; `renderMarkers` now consumes computed values rather than walking source-tree parents. Added `TestRenderMarkerInheritanceThroughUseInstance` to `marker_test.go`. Remaining: shorthand/longhand precedence when both appear on the same element and expanded tests for `!important`/inline cascade. Tests authored, not executed.

## L510 — Marker shorthand cascade precedence and degenerate shapes

- Correct shorthand-versus-longhand cascade order for same-element declarations, including stylesheet source order, selector specificity, `!important`, and inline declarations.
- Verify marker properties inherited through nested `<use>` and nested SVG/group boundaries.
- Audit zero-radius/zero-size basic shapes: disabled rendering must not emit marker artwork.
- Add compact regression matrices in `marker_test.go` only; avoid new test files.
- Run focused and full Go tests plus browser/reference-renderer comparisons.

Status: planned before implementation. CI runner failures remain deferred.


L510 implementation update: zero-width/zero-height rectangles and zero-radius circles/ellipses now exit before paint and Marker placement, matching SVG's disabled-geometry behavior. Added `TestRenderZeroSizeBasicShapesDoNotRenderMarkers` in `marker_test.go` for all five cases. Moved `ellipseMarkerGeometry` from `rounded_rect.go` into `marker.go` to keep marker-specific geometry together. Same-element shorthand/longhand cascade ordering remains open; the current computed-property helper prioritizes a present longhand over shorthand, so declaration-order parity still needs work. Tests authored but unexecuted.

## L511 — Same-element marker cascade ordering and marker reference edge cases

- Implement declaration-order-aware expansion of `marker` shorthand into marker-start/mid/end for stylesheet and inline declarations.
- Verify shorthand/longhand conflicts across specificity, source order, `!important`, and presentation attributes.
- Audit unresolved/invalid marker references, `none`, inherited values, and cyclic marker references.
- Add a compact regression matrix to `marker_test.go`; do not create a new test file.
- Run focused/full Go tests and independent browser/reference-renderer comparisons.

Status: planned before implementation; CI runner failures remain deferred.


L511 implementation update: unified marker shorthand and longhand selection in `markerCascadeProperty`. The resolver now compares presentation attributes, stylesheet declarations, and inline declarations in one cascade, preserving stylesheet and inline declaration order. `cssStyleRule` retains per-property declaration order so `marker` and `marker-start/mid/end` in the same rule resolve correctly; `!important`, selector specificity, source order, and inline origin are considered. Added `TestRenderMarkerShorthandLonghandCascadeOrder` with inline, same-rule stylesheet, importance, and specificity cases. Added `TestRenderInvalidAndRecursiveMarkerReferences` for missing references, `none`, quoted unresolved fragments, and recursive marker content. All tests remain in `marker_test.go`. Runtime tests are still unexecuted.

## L512 — Marker viewport, clipping, and reference-instance edge cases

- Audit marker viewport overflow defaults and `overflow` inheritance against SVG 2 marker rules.
- Cover marker `viewBox`, `preserveAspectRatio`, refX/refY units, and zero/negative viewport dimensions.
- Verify marker content inheritance/context properties and nested `<use>` reference cycles.
- Add only focused cases to `marker_test.go`; preserve consolidated test organization.
- Run focused and full Go tests plus independent browser/reference-renderer comparisons.

Status: planned before implementation; CI runner errors remain deferred.


L512 implementation update: audited marker viewport setup, viewBox mapping, preserveAspectRatio mapping, clipping, and reference-coordinate resolution. Existing coverage already exercises percentage viewport dimensions, viewBox meet/slice/none, nested affine transforms, overflow visibility/default clipping, and descendant filter/mask/clip composition. Fixed a concrete gap in `markerReferenceCoordinate`: absolute CSS length units are now converted to CSS reference pixels before viewBox mapping (`px`, `in`, `cm`, `mm`, `pt`, `pc`). Extended the existing keyword/reference-coordinate test table; no new test file. Font-relative `em`/`ex` values still require a proper computed font-size model and remain open. Runtime tests are unexecuted.

## L513 — Marker computed lengths and inherited context

- Trace SVG2 computed-value behavior for `refX`/`refY`, including font-relative units and CSS-wide keywords.
- Audit `markerWidth`/`markerHeight` and `markerUnits` invalid-value handling without silently changing established error behavior.
- Verify context-fill/context-stroke, currentColor, and inherited style through nested marker/use instances.
- Add regressions to `marker_test.go` only.
- Run focused/full Go tests and browser/reference-renderer comparisons; keep CI runner failures non-blocking.


L513 implementation update: added computed `fontSize` to `svgStyle` with inherited defaults and parsing for absolute CSS font-size units, `em`, `ex`, percentages, `larger`, and `smaller`. Marker reference-coordinate resolution now supports `em`, `ex`, and `rem` in addition to the absolute units from L512; `renderMarkers` resolves `refX`/`refY` through computed marker style rather than raw XML attributes. Added direct unit tests for relative font sizing and a rendered equivalence regression (`1em` at 10px equals `10`). All tests remain in `marker_test.go`. Important limitations: `ex` currently uses a 0.5em approximation rather than actual font x-height, and `rem` currently assumes a 16px root size; these are explicitly not full CSS font metric/root-style conformance. Runtime tests remain unexecuted.

## L514 — Marker CSS property semantics and font metric correctness

- Replace fixed `ex` approximation with font-metric-aware x-height if the renderer's text/font subsystem exposes metrics; otherwise document a deliberate unsupported fallback.
- Resolve `rem` against the computed root font size rather than a hard-coded 16px.
- Audit whether `refX`/`refY` CSS properties are read consistently from computed style and validate CSS-wide values.
- Check markerUnits, markerWidth/markerHeight invalid and negative values against SVG2 parsing behavior.
- Verify context-fill/context-stroke/currentColor propagation through nested marker and `<use>` contexts.
- Keep regressions in `marker_test.go`; run Go tests and reference-renderer comparisons when execution is available.


L514 implementation update: corrected the earlier `rem` limitation. Computed font-size now resolves `rem` against the computed root element font size, and marker `refX`/`refY` coordinate conversion uses that same root size. Added CSS-wide handling for marker reference properties: `inherit` recursively resolves the parent computed value (including the parent's font-relative units), while `initial` and non-inherited `unset` use the initial coordinate fallback. Invalid `markerUnits` now follows the SVG default (`strokeWidth`) instead of aborting the render; the consolidated marker tests compare invalid values with explicit `strokeWidth`. Added root `rem` rendering equivalence and CSS-wide regressions to `marker_test.go`. The `ex` metric remains a documented 0.5em approximation because this renderer has no font x-height metrics. Runtime tests remain unexecuted.

## L515 — Marker viewport value validation and context paint

- Verify markerWidth/markerHeight parsing for malformed, negative, zero, percentage, and absolute-unit values against SVG2 invalid-value/default behavior.
- Audit `markerUnits` case sensitivity and invalid-value fallback, including stroke-width edge cases.
- Trace context-fill/context-stroke/currentColor through nested markers and `<use>` instances; add regressions where gaps remain.
- Revisit `ex` only if a real font metric source is introduced; do not silently treat a fixed approximation as full conformance.
- Keep all marker regressions in `marker_test.go`; run focused/full Go tests and reference-renderer comparisons when possible.


## 2026-12-16 — L515 Marker viewport dimensions

Implemented markerWidth/markerHeight default, malformed-value fallback, numeric, percentage, and absolute CSS unit handling. Zero dimensions suppress marker rendering; negative dimensions are treated as an SVG rendering error. Added consolidated regressions in `marker_test.go`; no new test file. Verification remains pending: no local Go execution or independent renderer comparison is claimed.

## L516 — Marker content style isolation and context paint

Audit the boundary between the referencing element's computed style and marker descendants. Context-fill/context-stroke must be passed only through their explicit paint semantics; marker descendants should otherwise resolve inherited properties through the marker's own ancestry. Cover solid/none/URL context paints, currentColor, nested `<use>`, and nested marker content. Keep tests consolidated in `marker_test.go` and `context_paint_test.go`. Run focused/full Go tests and browser comparison when available.


## 2026-12-16 — L516 Marker content style isolation

Corrected the marker style boundary: marker descendants now inherit from the marker's own document ancestry, not the referencing shape. The host's context-fill/context-stroke paint and paint-server coordinate context are transferred explicitly. Added a consolidated regression showing host currentColor does not leak into marker content while marker-local currentColor remains effective. No new test file. Tests and independent browser comparison have not been run.

## L517 — Marker context paint reference and resource semantics

Audit context-fill/context-stroke with solid, none, gradient and pattern paints; nested `<use>`; affine transforms and paint coordinate systems; nested marker cycles/depth; and temporary-surface cleanup. Keep marker cases in `marker_test.go` and shared paint cases in `context_paint_test.go`. Execute focused/full Go checks and named browser comparison before acceptance.


L516 follow-up: ensured host context paint is injected into the marker's own parent-style context before computing the marker root. This covers `fill="context-fill"` on the marker element itself, not only on its descendants; added a rendered red/blue host-paint regression to `marker_test.go`. Runtime verification remains pending.


L517 implementation update (2026-12-16): added a consolidated Marker regression in `marker_test.go` for `context-fill` and `context-stroke` crossing the marker boundary into nested `<use>` content. The matrix changes host fill/stroke independently and verifies that `none` suppresses only the corresponding context paint. No production change and no new test file. Source-level fixture is committed; Go execution and independent renderer comparison remain outstanding.

## L518 — Marker paint-server context and reference isolation

- Extend the L517 context-paint audit from solid/none values to host Gradient and Pattern paints, preserving their coordinate systems, target bounds, and transforms when consumed inside Marker content.
- Cover nested `<use>` content and a nested Marker reference without allowing host paint state to leak into unrelated marker-local styles.
- Verify missing, wrong-type, cyclic, and over-depth paint references retain deterministic fallback/error behavior and do not leak temporary surfaces or reference-stack entries.
- Keep Marker regressions in `marker_test.go` and shared paint-server cases in `context_paint_test.go`; do not add one-off test files.
- Change production code only for a demonstrated mismatch. Run focused/full Go checks and compare representative pixels with a named browser/reference renderer when execution is available.

Status: planned before implementation. GitHub Actions runner-allocation failures remain deferred as requested. Do not claim L517/L518 acceptance until local execution and reference-renderer evidence exist.


L518 implementation update (2026-12-16): added a consolidated regression matrix to `marker_test.go` proving that Marker `context-fill` responds to changes in the referencing element's Gradient and Pattern paint servers. The fixtures use bounded local definitions and sample marker content rather than external resources. No production code change and no new test file. These source-level tests are committed but not executed; coordinate-system parity and independent browser comparison remain outstanding. Next: extend coverage to context-stroke paint servers, nested marker/use reference isolation, and cycle/depth cleanup before considering any production change.


L518 follow-up (2026-12-16): extended the same consolidated `marker_test.go` coverage to host Gradient and Pattern paints consumed through `context-stroke`, complementing the `context-fill` cases. The tests assert that marker samples remain painted and change when the host paint server changes. No production code or new test file. Both suites remain unexecuted; coordinate-system parity, reference-cycle/depth cleanup, and named reference-renderer comparison are still open.


## Phase L519 — Marker reference-stack isolation and cycle cleanup (2026-12-16)

**Status: focused regression authored; runtime execution and reference-renderer comparison pending.** Continue in the existing Marker module and marker_test.go; do not split these cases into new test files.

Scope:
- Verify self-referential Marker content terminates without recursive rendering or a leaked reference-stack entry.
- Verify a two-Marker cycle terminates and a later independent host can still instantiate either Marker.
- Verify nested Marker content using context-fill / context-stroke retains the correct immediate host paint and does not leak paint context between sibling host instances.
- Exercise Marker references nested under <use> and ensure the shared reference-depth budget fails deterministically at the boundary, with cleanup on every error return.
- Review whether sharing the existing useStack between <use> and Marker references matches the renderer's intended common reference-depth budget; change production code only if a focused regression demonstrates a defect.

Acceptance:
- Pixel-level tests distinguish both host instances and prove cycle termination.
- Reference-stack state is clean after a cycle and after a failed/depth-limited nested render.
- Focused Marker tests, go test ./..., and go vet ./... run locally when a Go environment is available; report unavailable checks as unverified.
- Compare representative self-cycle, mutual-cycle, and nested-use fixtures with a named independent SVG renderer before claiming conformance.
- Keep tests consolidated in marker_test.go; update this roadmap and the SVG conformance phase inventory with results.


L519 implementation update (2026-12-16): Marker reference admission now uses the renderer's shared activeSVGReferenceDepth counter rather than counting only useStack. This includes active clipPath, mask, and filter references, preventing cross-kind nesting from bypassing the global SVG reference-depth limit. Added a consolidated marker_test.go regression that nests a Marker chain under clipPath and checks ErrDocumentTooComplex plus temporary-surface and reference-stack cleanup. Runtime execution and independent renderer comparison remain pending.


L519 follow-up (2026-12-16): Added `TestMarkerNestedUseReferencesRespectCombinedDepthLimit` to exercise a Marker whose content enters a chain of `<use>` instances. The fixture is sized so the Marker reference plus nested use references cross the shared `maxSVGReferenceDepth` boundary; it expects `ErrDocumentTooComplex` and verifies temporary-surface and mask/filter cleanup. This complements the Marker + clipPath chain regression. Runtime execution remains pending.


L519 additional depth coverage (2026-12-16): Added a Marker → nested `<use>` chain regression and direct Marker-admission boundary tests with fully active Mask and Filter stacks. The tests assert `ErrDocumentTooComplex` and that pre-existing Mask/Filter entries remain unchanged. Together with the Marker + ClipPath chain, this covers all currently counted cross-kind reference stacks at Marker admission. Runtime Go tests and independent renderer comparison remain pending.


L519 error-unwind regression (2026-12-16): Added `TestMarkerReferenceStackIsRestoredAfterEarlyErrors` in `marker_test.go`. It drives two distinct post-admission failures—malformed Marker viewBox parsing and temporary-surface allocation exhaustion—and asserts the Marker ID is removed from `useStack` and the pixel budget remains at its original value. This verifies stack cleanup on early error exits without changing production behavior. Runtime test execution remains pending.


L519 follow-up: added `TestMarkerReferenceStackAndSurfaceAreRestoredAfterChildRenderError`. It forces a Marker descendant to fail transform parsing after the Marker viewport surface has been allocated, then checks `ErrUnsupportedTransform`, an empty active Marker reference stack, and zero outstanding temporary pixels. This covers cleanup after child rendering begins, complementing the earlier viewBox and allocation-failure cases. Runtime execution remains pending.


L520 context-paint isolation: added `TestMarkerContextPaintIsolatedAcrossMultipleNestedUses`. A Marker now exercises two successive `<use>` instantiation levels before painting a rectangle with `context-fill` and `context-stroke`; two sibling hosts supply distinct fill/stroke colors. Pixel assertions target each host's marker fill and stroke independently to detect context loss or cross-host leakage. Runtime execution and pixel-coordinate confirmation remain pending.


L520 paint-server follow-up: added `TestMarkerNestedUseContextFillPreservesHostGradient`. The Marker delegates through two nested `<use>` instances to a rectangle using `context-fill`; two sibling host paths supply distinct userSpaceOnUse gradients. The regression checks that both marker samples are opaque and differ, detecting loss of the host paint server or cross-host context leakage. Runtime rendering remains unverified.


L520 transform follow-up: added `TestMarkerNestedUseTransformsPreserveHostContextFill`. The Marker content passes through nested `<use>` instances with translation and scaling before painting via `context-fill`; separate red and blue host paths are checked in independent marker regions. The test requires each transformed instance to retain its own host paint. Runtime verification remains pending.


L520 nested-use edge cases: added `TestMarkerNestedUseTransformsPreserveHostContextStroke` to check red/blue host stroke paints through translated and scaled nested `<use>` instances. Added `TestMarkerNestedUseErrorRestoresReferenceStacksAndSurface` to force an unsupported descendant transform reached through a Marker child `<use>` and assert both the shared SVG reference stack and temporary pixel allocation unwind. Runtime execution and pixel verification remain pending.


L520 Pattern and cleanup-stack follow-up: added `TestMarkerNestedUseContextFillPreservesHostPattern`, which routes distinct red/blue host Patterns through a two-level `<use>` chain in Marker content. Also tightened `TestMarkerNestedUseErrorRestoresReferenceStacksAndSurface` to name and inspect the actual shared `<use>` reference stack separately from the clip stack (Marker and nested `<use>` references share the former). Runtime rendering remains pending.


## Phase L521 — Marker nested-use Pattern context-stroke parity (2026-12-16)

- Extend the L520 Pattern context-fill coverage with the complementary context-stroke path through two nested `<use>` instances inside Marker content.
- Use sibling hosts with distinct Pattern paint servers and assert host-specific rendered pixels in disjoint marker regions; this catches context loss and cross-instance leakage.
- Keep the regression in `marker_test.go`; do not add a new test file.
- If the new fixture exposes a production mismatch, fix the narrow paint-context transfer boundary and add a regression to the same module file.
- Follow with Pattern coordinate-phase cases for transformed hosts, clipping/tile gaps, and failure/depth cleanup; compare with a named browser/reference renderer.
- Acceptance remains blocked on local Go execution and independent renderer evidence. GitHub Actions runner allocation remains waived as requested.

L521 implementation update (2026-12-16): added `TestMarkerNestedUseContextStrokePreservesHostPattern` in the existing `marker_test.go`. Two sibling path hosts provide red and blue userSpaceOnUse Pattern strokes; Marker content passes context-stroke through two nested `<use>` instances to a stroked rectangle. Pixel-region assertions require each marker instance to retain its own host Pattern color. No new test file and no production change were made because source inspection did not establish a production defect. Runtime tests and browser comparison remain unexecuted; the fixture is authored, not accepted.

 
## L522 — Marker Pattern coordinate context under transformed hosts (2026-12-16)

- Add the transformed-host context-fill Pattern regression to the existing marker_test.go, including nested <use> and a non-identity Pattern transform.
- Keep Marker tests consolidated; no new test file.
- Next cover the matching context-stroke path, Pattern tile/clipping edges, and error/depth cleanup.
- Do not claim acceptance until focused/full Go execution and independent browser/reference-renderer comparison have been recorded.

Status: source-level regression authored; runtime and renderer parity are unverified. GitHub Actions runner-allocation errors remain deferred as requested.

 
L522 follow-up: added the transformed-host Pattern context-stroke counterpart alongside context-fill in marker_test.go. Both cases remain unverified until Go tests and independent renderer comparisons run.


## L523 — Marker context-paint Pattern tile-edge clipping (2026-12-16)

- Add a consolidated Marker regression for Pattern content extending past its tile when used through context-fill.
- Verify tile-edge clipping and repetition without creating a new test file.
- Next cover context-stroke, transformed tile phase, and Marker viewport clipping.
- Runtime Go tests and independent renderer comparison are required before acceptance.

Status: regression authored; unverified. CI runner-allocation failures remain deferred.


## L524 — Marker context-stroke Pattern tile clipping (2026-12-16)

- Add the context-stroke Pattern transfer counterpart to L523 in marker_test.go.
- Continue with transformed Pattern phase and Marker viewport overflow clipping.
- Treat current test as paint-transfer coverage only; tile-edge isolation requires dedicated boundary assertions.
- No acceptance claim until Go tests and independent renderer comparison are recorded.

Status: regression authored; unverified.


## L525 — Marker overflow viewport clipping (2026-12-16)

- Add paired Marker fixtures for overflow hidden and visible.
- Verify that the Marker viewport clips overflow by default/explicit hidden, while visible permits content outside the viewport.
- Continue with Pattern tile phase under transformed Marker and host coordinate systems.
- Status: regression authored; unverified pending Go and independent renderer runs.


## L526 — Marker and Pattern transform composition (2026-12-16)

- Cover a shared Marker with a non-identity Pattern transform on differently oriented host paths.
- Retain separate phase-sensitive tests as follow-up; color presence alone does not prove exact tile-origin alignment.
- Status: regression authored; Go and independent renderer verification pending.


## L527 — Marker Pattern tile phase stability (2026-12-16)

- Add phase-sensitive pixel samples for two Marker instances separated by an integer number of Pattern periods.
- Keep this distinct from L526's broad Pattern transform color-presence test.
- Follow with combined Marker viewport and Pattern tile clipping coverage.
- Status: regression authored; Go and independent renderer verification pending.


## L528 — Marker overflow × Pattern tile clipping (2026-12-16)

- Cover Pattern child geometry crossing tile boundaries inside Marker content.
- Compare overflow hidden/visible while asserting tile clipping both within and beyond the Marker viewport.
- Correct L527 pixel samples to target painted Marker bounds.
- Status: tests authored; Go execution and independent renderer comparison pending.


## L529 — Non-period-aligned Marker Pattern phase (2026-12-16)

- Add a paired-instance regression with a six-unit host translation against a four-unit Pattern period.
- Assert corresponding Marker-local red/blue samples remain stable across instances.
- Follow with rotated Marker placement and contextual paint-server coverage.
- Status: regression authored; Go and independent renderer verification pending.


## L530 — Rotated Marker Pattern phase (2026-12-16)

- Add horizontal and vertical host segments sharing an auto-oriented Marker and Pattern.
- Assert Pattern color phase in Marker-local coordinates after the 90-degree orientation change.
- Follow with contextual paint-server inheritance and rotated clipping combinations.
- Status: regression authored; sample coordinates, Go tests, and independent renderer comparison remain unverified.


## L531 — Contextual Pattern paints under rotated Markers (2026-12-16)

- Add paired context-fill/context-stroke regressions using Pattern-backed host paints and a vertical host segment with orient="auto".
- Keep related cases grouped in marker_test.go.
- Status: source authored; pixel oracle and runtime behavior remain unverified pending Go test execution.
- Follow-up: rotated Pattern tile clipping, including content at Marker viewport corners, then independent renderer comparison.

## L532 — Rotated Marker Pattern tile clipping at viewport corners (2026-12-16)

- Extend L531's auto-orientation coverage with a Pattern whose child geometry crosses tile edges, then render it inside a Marker rotated by `orient="auto"`.
- Assert both tile-period clipping and Marker viewport clipping at the transformed viewport corners; include samples on the retained tile intersection and on the transparent side of each tile edge.
- Cover context-fill and context-stroke transfer where practical, but keep the fixture focused enough that failures identify the transform/clipping boundary rather than paint-server setup.
- Consolidate all cases in `marker_test.go`; do not create a new test file.
- Change production code only when a focused regression demonstrates a defect. Compare representative pixels with a named independent renderer before claiming conformance.
- Acceptance requires focused Marker tests, `go test ./...`, and `go vet ./...` when a local Go environment is available. Until then, label source fixtures unverified; GitHub Actions runner-allocation failures remain deferred as requested.

Status: plan recorded before implementation. L531's source-level fixtures remain unverified; this phase does not imply full Marker or SVG protocol conformance.

L532 implementation update (2026-12-16): added `TestMarkerAutoOrientationClipsPatternTilesAtViewportCorners` to the existing `marker_test.go`. The fixture reuses one userSpaceOnUse Pattern across horizontal and vertical auto-oriented Marker instances, with Pattern child geometry extending across a tile edge and Marker content extending beyond the viewport. Pixel assertions cover the retained tile segment, the adjacent transparent tile gap, and samples outside both rotated Marker viewports. No production change and no new test file. Runtime Go execution and independent renderer comparison remain outstanding; this is authored source-level coverage, not accepted conformance.

## L533 — Marker viewBox preserveAspectRatio under auto orientation (2026-12-16)

- Audit the Marker viewport mapping for `preserveAspectRatio`: default `xMidYMid meet`, explicit `none`, and `slice` must map marker content into markerWidth/markerHeight consistently.
- Exercise both horizontal and vertical hosts with `orient="auto"`; rotation must apply to the already-resolved Marker viewport mapping without changing meet/none/slice semantics.
- Include pixel assertions for letterbox/overflow regions and for content retained by the viewport clip. Avoid relying only on non-transparent pixel counts.
- Keep all regressions in the existing `marker_test.go`; no new test file. Change production mapping only if the fixture exposes a specific mismatch.
- Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and comparison with a named independent renderer. Do not claim conformance while runtime checks remain unavailable; continue to defer GitHub Actions runner-allocation failures.

Status: in progress. L532 remains source-authored and unverified; L533 starts a separate viewport mapping audit rather than assuming L532 passed.

L533 implementation update (2026-12-16): added `TestMarkerViewBoxPreserveAspectRatioModes` to the existing `marker_test.go`. The consolidated table-driven regression covers the default meet behavior, explicit `none`, and `xMidYMid slice` for a non-square Marker viewport, checking the left viewport band and central painted content. No production change and no new test file. This is an initial horizontal-host mapping fixture; vertical auto-orientation parity remains follow-up work. Go execution and independent renderer comparison remain outstanding, so the fixture is not accepted conformance.


L533 follow-up update (2026-12-16): corrected the horizontal letterbox sample so it lies inside the Marker viewport (the prior x-coordinate was outside the viewport and therefore could not distinguish preserveAspectRatio modes). The fixture now uses `orient="auto"` with both horizontal and vertical host paths and checks the corresponding letterbox/content samples after 0° and 90° orientation. This correction improves the test's ability to detect mapping regressions, but expected pixels are still source-authored and require runtime plus independent-renderer verification. L533 remains in progress.

L533 fixture correction (2026-12-16): the vertical host now uses an actual `orient="auto"` marker (the prior edit had changed an earlier matching fixture instead), and the test canvas was enlarged so the vertical sample coordinates are inside the raster bounds. This is a source inspection correction only; pixel expectations still require execution before being treated as verified.

L533 geometry audit (2026-12-16): inspected `nestedSVGViewportMatrix` and the Marker composition order. For the vertical host, the 90° rotation places the viewport to the left of the path endpoint; the previous x=28 samples sat on/outside its right boundary. Moved both vertical samples to x=27, inside the rotated viewport. The horizontal samples remain inside their viewport. This is still unexecuted source-level coverage; no production mapping change is justified by inspection alone.

L533 slice-clipping regression (2026-12-16): added `TestMarkerSlicePreservesViewportClipping` to the existing `marker_test.go`. The fixture uses a `slice` viewBox mapping and deliberately overhanging Marker child geometry, then checks one retained pixel at the viewport edge and transparent pixels immediately outside the right and top viewport boundaries. This isolates viewport clipping from the horizontal/vertical parity fixture. No production code or new test file was added. Runtime execution and independent-renderer comparison remain outstanding; the test is not yet accepted as conformance.

L533 overflow behavior coverage (2026-12-16): added `TestMarkerOverflowVisibleBypassesViewportClipping` to the existing Marker test file. It compares default Marker overflow clipping with explicit `overflow="visible"`, asserting that default overflow remains clipped while visible overflow paints outside the left viewport edge. Also corrected the slice-clipping test's top-outside sample from y=7 (inside the viewport) to y=5 (outside the viewport); the viewport begins at y=8 for that fixture. These are source-level test additions only; pixel results remain unexecuted and must not be treated as conformance evidence.

L533 meet-alignment coverage (2026-12-16): added `TestMarkerViewBoxMeetAlignmentModes` to the existing `marker_test.go`. The square `viewBox="0 0 4 4"` in a 12×8 viewport distinguishes `xMinYMin meet` from `xMaxYMax meet` through the horizontal letterbox offsets. The meet scale is 2, producing 8 units of content width and 4 units of horizontal surplus; the leading/trailing band assertions verify the opposite alignment edges. The test was subsequently corrected to sample both horizontal bands rather than sampling a shared painted region. No production code changed. Tests and independent-renderer comparison remain unexecuted; L533 is still in progress.

L533 Marker reference-coordinate coverage (2026-12-16): added `TestMarkerViewBoxReferenceCoordinates` to the existing `marker_test.go`. It compares equivalent center references expressed as percentage (`50%`), numeric user units (`2`), and the `center` keyword against a 4×4 viewBox rendered into a 12×8 Marker viewport. The fixture places a 1×1 content rectangle at the reference point and checks that its painted area begins at the host path endpoint, with no painted content immediately before that point. This is intended to exercise reference-coordinate mapping through viewBox scaling and meet alignment. Source-level expectations have not been executed or compared with an independent renderer; no production change was made.

L533 alignment assertion correction (2026-12-16): corrected `TestMarkerViewBoxMeetAlignmentModes` to use a square 4×4 viewBox in the 12×8 viewport, which actually creates horizontal letterboxing (scale 2, 8 units of content width, 4 units of horizontal surplus). The test now samples the leading and trailing horizontal bands to distinguish `xMinYMin` from `xMaxYMax`. This replaces the earlier inaccurate fixture/description that had no horizontal surplus. Runtime verification remains pending.

L533 nine-way `preserveAspectRatio` meet alignment coverage (2026-12-16): expanded `TestMarkerViewBoxMeetAlignmentModes` from the two diagonal cases to all nine SVG alignment combinations (`xMin/xMid/xMax` × `YMin/YMid/YMax`). The test uses a 4×4 viewBox, 12×8 viewport, and 4×2 painted rectangle; it samples leading, center, and trailing positions on both axes to distinguish each alignment. Pixel expectations are bounded against the rectangle's actual 8×4 mapped footprint, including both lower and upper bounds. This is source-level test coverage only: runtime execution and independent-renderer comparison remain pending.


L533 test-oracle correction (2026-12-16): the nine-way meet test originally used a 12×8 viewport with a square 4×4 viewBox while expecting vertical alignment offsets. Uniform meet produces horizontal surplus only in that geometry, so YMin/YMid/YMax cannot be distinguished there. Reworked the existing consolidated test to render paired 12×8 and 8×12 viewports for each of the nine combinations: the wide fixture asserts x alignment and the tall fixture asserts y alignment. Both use pixel-level leading/middle/trailing/outside samples. This is a test-oracle correction, not a renderer behavior change; focused Go execution and independent-renderer comparison remain required.

## L534 — Marker viewBox slice alignment and auto-orientation parity (2026-12-16)

- Extend L533's preserveAspectRatio matrix to slice, checking the three horizontal and three vertical alignment offsets in viewports where the corresponding axis actually overflows.
- Keep none, meet, and slice behavior distinct: none must stretch independently on both axes; meet must retain letterboxing; slice must clip overflow at the Marker viewport.
- Reuse table-driven helpers and the existing marker_test.go; do not add another Marker test file.
- Include both horizontal and vertical orient="auto" hosts to verify the completed viewport mapping rotates as a unit, without changing local alignment or clipping.
- Change production code only when pixel regressions expose a specific mapping defect.
- Acceptance: focused Marker tests, go test ./..., go vet ./..., and pixel comparison with a named independent SVG renderer. Keep runtime and reference-renderer status explicitly pending until executed; continue to defer GitHub Actions runner-allocation failures.

Status: planned after the L533 meet-oracle correction. No claim of full Marker or SVG protocol conformance is implied.


L534 implementation update (2026-12-16): added TestMarkerViewBoxSliceAlignmentAndAutoOrientation to the existing marker_test.go. The table covers all nine xMin/xMid/xMax × YMin/YMid/YMax slice alignments with separate wide and tall viewBox fixtures so horizontal and vertical overflow are independently observable. Pixel assertions cover every pixel in the 12×8 Marker viewport, including transparent clipped regions. Each fixture also compares the vertical orient=auto instance against the corresponding 90-degree-rotated horizontal raster. No production mapping change or new test file was introduced. This is source-authored coverage only; focused Go execution and independent-renderer parity remain pending.


## L535 — Marker viewport dimensions and markerUnits sizing semantics (2026-12-16)

- Cover markerWidth/markerHeight defaults, absolute lengths, percentages resolved against the referencing SVG viewport, and zero-size suppression.
- Verify negative viewport dimensions are rejected consistently, while malformed dimensions follow the renderer's documented fallback behavior.
- Compare omitted markerUnits and explicit strokeWidth against equivalent userSpaceOnUse geometry scaled by the host stroke width.
- Exercise non-uniform host transforms and vector-effect="non-scaling-stroke" only where the expected viewport dimensions can be isolated from orientation and clipping.
- Keep all cases in marker_test.go with table-driven fixtures; do not add a new Marker test file.
- Change production behavior only for demonstrated SVG-spec mismatches.
- Acceptance: focused Marker dimension tests, go test ./..., go vet ./..., and independent-renderer pixel comparison. GitHub Actions runner-allocation failures remain deferred.

Status: planned after L534 source coverage. L534 runtime and reference-renderer verification are still pending; this phase does not imply accepted Marker or full SVG conformance.


L535 implementation update (2026-12-16): extended the existing marker_test.go with consolidated pixel-equivalence checks for percentage viewport dimensions (25% of a 40-unit SVG width and 50% of a 20-unit SVG height) versus equivalent absolute 10×10 dimensions; verified zero markerWidth suppresses all marker painting and negative markerWidth returns an error. Added a full-raster comparison proving omitted markerUnits and an invalid markerUnits value both follow the strokeWidth default. No production code change and no new test file. Focused Go execution, full suite, vet, and independent-renderer comparison remain pending; this is authored test coverage, not verified conformance.


L535 implementation update (2026-12-16, continued): added consolidated cases to marker_test.go for the SVG default 3×3 viewport, pixel equivalence of strokeWidth units (4×4 at stroke width 2) and userSpaceOnUse (8×8), and a non-scaling-stroke host-transform fixture. No production code was changed because runtime evidence is not yet available. The newly added transform fixture is an assertion candidate and must be validated against the implementation and an independent renderer before acceptance. Focused tests, full suite, vet, and reference-renderer comparison remain pending.


L535 test-oracle refinement (2026-12-16): corrected the markerUnits equivalence fixture so userSpaceOnUse uses an 8×8 content rectangle when comparing against a 4×4 marker under strokeWidth=2; this makes both the viewport and painted content geometrically equivalent. Corrected the non-scaling-stroke fixture so both host paths terminate at the same device-space point, then extended the host transform to non-uniform scale(2 3). These changes improve the validity of the source-level pixel assertions; they have not been executed, so expected parity remains unverified.


L535 implementation update (2026-12-16, dimension edge cases): expanded the existing percentage/zero-dimension test with zero markerHeight suppression, malformed markerWidth fallback equivalence to the default 3-unit width, and negative markerHeight rejection. Tests remain source-authored and unexecuted; no production behavior change is claimed.


## L536 — Marker overflow and reference-coordinate semantics (2026-12-16)

- Verify default/hidden overflow clips Marker descendants to the viewport while overflow="visible" paints beyond it.
- Verify percentage refX/refY values resolve in Marker viewBox coordinate space and match equivalent absolute coordinates.
- Extend coverage to marker viewport clipping with viewBox preserveAspectRatio and non-zero reference coordinates where a stable pixel oracle can be constructed.
- Keep all tests in marker_test.go; avoid additional Marker test files.
- Inspect production behavior and change it only when a reproducible test demonstrates a mismatch.
- Acceptance: focused Marker tests, go test ./..., go vet ./..., and independent SVG renderer pixel comparison. Record unexecuted tests as pending; defer CI runner-allocation issues.

Status: planned after L535 dimension/markerUnits source coverage. L535 and L536 do not imply full Marker or SVG protocol conformance.


L536 implementation update (2026-12-16): added two consolidated tests in marker_test.go. TestMarkerOverflowVisibleVersusHidden checks pixels beyond a 4×4 Marker viewport for hidden versus visible overflow. TestMarkerReferencePercentagesUseViewBoxCoordinates compares refX/refY=50% against the equivalent absolute 8/8 coordinates in a 16×16 viewBox. No production code change and no new test file. Focused Go execution, full suite, vet, and independent-renderer comparison remain pending.


L536 implementation update (2026-12-16, continued): added TestMarkerReferencePercentagesWithViewBoxOriginAndNone to marker_test.go. It compares percentage refX/refY against absolute coordinates in a non-zero-origin viewBox under preserveAspectRatio="none", supplementing the centered 16×16 viewBox case. No production code changed. All L536 assertions remain unexecuted; focused tests, full suite, vet, and independent renderer comparison are pending.


L536 implementation update (2026-12-16, alignment matrix): added TestMarkerReferencePercentagesWithMeetAndSlice, exercising percentage refX/refY against equivalent absolute viewBox coordinates under both preserveAspectRatio meet and slice, with a non-zero viewBox origin. Production inspection confirms reference percentage extents are selected from viewBox dimensions when a valid viewBox is present. This is code-path inspection only; the new and prior L536 pixel assertions remain unexecuted and independent-renderer comparison is pending.


L536 implementation update (2026-12-16, alignment and out-of-range references): added TestMarkerReferencePercentagesWithViewBoxAlignments to the consolidated marker_test.go. It compares 125%/-25% refX/refY with equivalent absolute coordinates (30/16) across xMinYMin meet, xMaxYMax meet, xMinYMax slice, and xMaxYMin slice. This probes alignment independence and reference coordinates outside the viewBox extent. No production changes or new test files. Tests remain unexecuted; focused/full Go tests, vet, and independent renderer comparison are pending.


L536 implementation update (2026-12-16, markerUnits interaction): added TestMarkerReferencePercentagesAcrossMarkerUnits in marker_test.go. It compares a strokeWidth-scaled 4×4 marker at host stroke-width 2 with an equivalent 8×8 userSpaceOnUse marker, both using 50% refX/refY and the same 8×8 viewBox. This is a differential pixel oracle for reference-coordinate consistency across equivalent unit scales. No production changes or new test files. Execution and independent-renderer validation remain pending.


L536 implementation update (2026-12-16, non-scaling host transform): added TestMarkerNonScalingStrokeReferenceAndViewportUnderNonUniformScale to marker_test.go. It compares a baseline marker with a non-uniformly scaled host path whose endpoint maps to the same device-space coordinate, then checks the complete raster for equality. This targets marker viewport size and ref-point placement in device space, not merely one sampled pixel. No production changes or new test files. The oracle has not been executed; focused/full tests, vet, and independent renderer comparison remain pending.


## L537 — SVG 2 auto-start-reverse Marker orientation (2026-12-16)

- Verify that `orient="auto-start-reverse"` reverses the automatically computed angle for `marker-start` by 180 degrees.
- Verify that the same value does not reverse `marker-mid` or `marker-end`; retain the ordinary auto angle for those positions.
- Keep the focused orientation regression in the existing `marker_test.go`; do not create another test file.
- Production changes require a demonstrated mismatch; this slice currently adds a direct geometry-level regression only.
- Acceptance still requires focused Marker tests, `go test ./...`, `go vet ./...`, and independent-renderer comparison of representative rendered fixtures. GitHub Actions runner-allocation failures remain deferred.

Status: regression authored on `main`; runtime execution and independent-renderer comparison are pending. L535/L536 remain unverified and this increment does not imply complete Marker or SVG conformance.


## L538 — Rendered SVG 2 auto-start-reverse Marker geometry (2026-12-16)

- Extend L537's helper-level contract with end-to-end SVG rendering comparisons.
- For `marker-start`, compare `orient="auto-start-reverse"` against the equivalent explicit 180-degree orientation on a rightward host segment.
- For `marker-mid` and `marker-end`, compare it against ordinary `orient="auto"`; the reversal must not leak to those positions.
- Use one table-driven regression in the existing `marker_test.go`; do not create another test file.
- Acceptance remains gated on focused/full Go execution, vet, and independent-renderer pixel comparison. CI runner-allocation errors remain deferred.

Status: rendered regression authored on `main`; no production change. Runtime and reference-renderer evidence remain pending.


## L539 — Complex path tangents for SVG 2 auto-start-reverse (2026-12-16)

- Extend rendered orientation checks beyond axis-aligned paths: a diagonal open start must match the explicit reversed tangent angle.
- Cover a closed-subpath seam where the incoming and outgoing unit tangents form a bisector; validate the reversed bisector.
- Verify a leading zero-length segment does not change the resolved start-marker orientation relative to the equivalent simplified path.
- Keep all cases grouped in the existing `marker_test.go`; no new test file.
- Do not change production code without a reproducible failure. Acceptance requires focused/full Go tests, vet, and independent SVG renderer comparisons; defer GitHub Actions runner-allocation errors.

Status: source regressions committed on `main`; execution and independent-renderer validation remain pending.


## L540 — SVG 2 auto-start-reverse on Bezier endpoint tangents (2026-12-16)

- Verify actual rendered marker-start orientation on cubic and quadratic Bezier paths.
- Include a cubic whose first control point equals the start point, requiring the first usable derivative/control direction to determine the tangent.
- Compare `orient="auto-start-reverse"` with the equivalent explicit reversed angle on the same geometry.
- Keep the cases grouped in `marker_test.go`; no new test file.
- Production changes require a reproducible mismatch. Runtime, full-suite, vet, and independent-renderer acceptance remain mandatory; defer GitHub CI runner-allocation errors.

Status: rendered source regressions committed on `main`; execution and reference-renderer validation pending.


## L541 — SVG 2 auto-start-reverse on elliptical-arc endpoints (2026-12-16)

- Add rendered marker-start comparisons for both sweep directions, rotated ellipses, and large-arc selection.
- Derive the expected explicit orientation from the parsed analytic start tangent, then compare complete rendered rasters with `auto-start-reverse`.
- Keep the regression in the existing `marker_test.go`; no new test file.
- Preserve separation between helper-derived expectation and end-to-end rendering evidence; runtime and independent renderer validation remain required.

Status: source regression committed on `main`; execution and reference-renderer validation pending.


## L542 — SVG 2 arc marker position semantics (2026-12-16)

- Verify that `auto-start-reverse` reverses the analytic arc tangent only for `marker-start`.
- Compare `marker-end` and an intermediate `marker-mid` at an arc-to-arc join against ordinary `auto` orientation.
- Keep rendered raster comparisons in the existing `marker_test.go`; no new test file.
- Preserve the distinction between source-authored regression coverage and runtime/independent-renderer conformance.

Status: rendered regression source committed on `main`; execution and reference-renderer validation pending.


## L543 — SVG 2 marker orientation under path transforms (2026-12-16)

- Add rendered comparisons for rotation, uniform and non-uniform scaling, skewX, skewY, and a nested transform list.
- Compare `auto-start-reverse` with the equivalent explicit local tangent angle on identical transformed path geometry.
- Use an oblique path tangent so transform handling cannot pass solely through horizontal/vertical symmetry.
- Keep all cases in the existing `marker_test.go`; no new test file.

Status: source regression committed on `main`; execution and independent renderer validation pending.


## L544 — non-scaling-stroke marker orientation vectors (2026-12-16)

- Exercise `auto-start-reverse` on a path with `vector-effect="non-scaling-stroke"` and a non-uniform host transform.
- Compare against the explicit reversed angle of the transformed device-space tangent, not the untransformed path tangent.
- Use asymmetric marker artwork and complete raster equality.
- Keep the regression in the existing `marker_test.go`.

Status: source regression committed on `main`; execution and independent renderer validation pending.


## L545 — non-scaling marker skew and position semantics (2026-12-16)

- Cover `skewX` and `skewY` on an oblique path with `vector-effect="non-scaling-stroke"`.
- Compare `marker-start` auto-start-reverse against the explicitly calculated reversed device-space tangent.
- Verify `marker-mid` and `marker-end` are not reversed by auto-start-reverse.
- Keep the cases grouped in the existing `marker_test.go`.

Status: source regression committed on `main`; execution and independent renderer validation pending.


## L546 — closed-path non-scaling marker seam semantics (2026-12-16)

- Cover a closed path with `vector-effect="non-scaling-stroke"` under an affine matrix containing both skew terms.
- Calculate the seam's incoming and outgoing device-space vectors, normalize them, and compare `marker-start` against the explicit reversed bisector angle.
- Compare `marker-mid` and `marker-end` with ordinary `auto` to ensure start reversal does not leak to other positions.
- Keep all cases in the existing `marker_test.go`.

Status: source regression committed on `main`; execution and independent renderer validation pending.


## L547 — zero-length segments at closed non-scaling marker seams (2026-12-16)

- Compare a closed path's start marker with equivalent paths containing leading, trailing, and repeated seam vertices that introduce zero-length segments.
- Exercise the cases under a nested affine transform and `vector-effect="non-scaling-stroke"`.
- Ensure degenerate segments do not perturb the inherited seam tangent or start-marker placement.
- Keep all regressions grouped in `marker_test.go`.

Status: source regression committed on `main`; execution and independent renderer validation pending.


## L548 — zero-length closed marker seam segments with strokeWidth units (2026-12-16)

- Mirror the L547 closed-seam degeneracy matrix with the default `markerUnits="strokeWidth"` behavior.
- Compare a baseline closed path against leading, trailing, repeated-seam, and combined zero-length segment variants.
- Use an affine transform and `orient="auto-start-reverse"` so the seam tangent and start-only reversal remain observable after marker scaling.
- Keep the regression in the existing `marker_test.go`; do not create another test file.

Status: source regression committed on `main`; Go execution and independent-renderer validation remain pending. This increment does not claim runtime conformance or increase a measured protocol-coverage percentage.


## L559 — Pattern href invalid-target and optional-reference semantics (2026-12-16)

- Add grouped Pattern render regressions for missing local fragment IDs, non-Pattern targets, external URI references, and self-reference.
- Confirm invalid template targets do not borrow unrelated content, while complete local Pattern content remains usable when href is optional and invalid.
- Keep all cases in the existing `pattern_test.go`; no new test file.

Status: source regressions and conformance notes committed on `main`; runtime and independent-renderer validation pending. Next: L560 — cross-module same-document fragment reference grammar and invalid-target consistency for Gradient, Pattern, and `use`, retaining module-local test grouping.


## L560 — shared same-document fragment href grammar (2026-12-16)

- Lock down the common href / xlink:href fragment parser used by Gradient, Pattern, and use: trim surrounding whitespace, decode percent escapes once, preserve literal plus, accept UTF-8 identifiers, and reject empty, malformed, invalid-UTF-8, CSS-wrapped, and external-document references.
- Add module-local integration regressions for percent-encoded UTF-8 IDs across Gradient inheritance, Pattern templating, and use instantiation.
- Verify malformed percent escapes fail closed consistently: Gradient and Pattern retain their own valid content; use does not resolve a different ID.
- Keep tests in the existing gradient_test.go, pattern_test.go, and use_test.go; do not add test files.

Status: shared parser behavior is covered by source-level unit and render regressions committed on main. Runtime execution and independent-renderer validation remain pending. Next: L561 — audit same-document fragment reference handling in ClipPath, Mask, Marker, and embedded SVG image references; unify only where their normative URI grammar is identical, preserving each resource's target-type and failure semantics.


## L561 — CSS URL fragment references across SVG resources (2026-12-16)

- Audit the shared CSS url() fragment parser used by ClipPath, Mask, Marker, and Filter references; cover quoted/unquoted local fragments, percent-encoded UTF-8, literal plus preservation, malformed escapes, and external-document rejection.
- Add rendered regressions for percent-encoded local IDs in ClipPath, Mask, and Marker, grouped in their existing module test files.
- Confirm embedded SVG image data URIs remain isolated documents: external image URLs and nested image / feImage references stay rejected; do not reinterpret an image href as a same-document resource fragment.
- Keep tests in existing gradient_test.go, clip_test.go, mask_test.go, marker_test.go, and image_element_test.go; no new test files.

Status: parser matrix and ClipPath / Mask / Marker render regressions committed on main. Existing image-element regressions already cover external URLs, empty href precedence, secure embedded SVG, and nested image / feImage rejection. Runtime tests and independent-renderer comparisons remain pending. Next: L562 — audit fragment-reference decoding and failure behavior for filter primitives and feImage separately, then cross-check all SVG resource URL consumers against SVG 1.1 URI/CSS syntax requirements.

 
## L562 — feImage SVG Data URI metadata and payload encodings (2026-12-16)

- Extend the existing feImage URI regression group with SVG data URIs carrying a charset media-type parameter.
- Verify both percent-encoded and Base64 payload forms render the same embedded SVG content.
- Keep tests in feimage_reference_target_type_test.go; do not create a new test file.
- Preserve the existing security boundary: embedded SVG remains an isolated document and nested image / feImage resource loading stays rejected.
- Runtime Go tests and independent-renderer comparisons remain required before claiming conformance.

Status: source-level regressions committed on main; execution and independent-renderer validation pending. Next: L563 — complete the feImage data URI negative matrix (invalid media-type parameters, malformed percent escapes, malformed Base64, MIME/payload mismatch, and size-budget boundaries), then consolidate the SVG 1.1/SVG 2 reference syntax matrix for href, xlink:href, CSS url(), and data URIs.


## L563 — feImage Data URI malformed metadata and payload rejection (2026-12-16)

- Add a grouped negative integration matrix for missing separators, malformed MIME parameters, empty/unsupported media types, malformed percent escapes, invalid/truncated Base64, non-SVG XML payloads, and MIME/payload mismatches.
- Add direct parser regressions for malformed RFC 2397 metadata in parseSVGDataURIHeader.
- Keep all cases in feimage_reference_target_type_test.go; do not add another test file.
- Preserve bounded decoding and fail-closed behavior. The existing implementation enforces embedded SVG byte budgets and strict Base64 decoding; this increment adds regression coverage rather than changing production code.
- Runtime Go tests, size-budget boundary execution, and independent-renderer comparison remain pending.

Status: negative source-level regression matrix committed on main. Next: L564 — exercise embedded SVG byte-budget boundaries at maxEmbeddedSVGResourceBytes (exact limit, one byte over, Base64 and percent-encoded forms), and verify resource-budget release after malformed payloads and nested-render failures.


## L564 — embedded SVG Data URI byte-ceiling regressions (2026-12-16)

- Exercise early rejection above the encoded-input ceiling for percent-encoded and Base64 SVG Data URI payloads.
- Assert ErrInputTooLarge is returned before source-byte, raster-pixel, or embedded-reference accounting is retained.
- Keep tests in existing embedded_svg_resource_cleanup_test.go and temporary_surface_budget_test.go; no new test file.
- The exact aggregate reservation limit and one-byte-over aggregate case are already covered by the existing temporary-surface budget suite; this increment adds decoder-entry boundary coverage for both payload encodings.
- Runtime Go tests and independent-renderer comparisons remain pending.

Status: source-level byte-ceiling regressions committed on main. Next: L565 — audit SVG filter primitive input/result graph validation and invalid in/result references, then add grouped protocol cases in filter_test.go.


## L565 — SVG Filter Primitive dependency graph input/result semantics (2026-12-16)

- Audit the shared dependency planner against filter execution order, implicit primary input, default secondary input, named result references, forward/unresolved fallback, merge-node inputs, and display:none primitives.
- Add a focused regression proving all six built-in inputs (SourceGraphic, SourceAlpha, BackgroundImage, BackgroundAlpha, FillPaint, StrokePaint) are terminal graph sources rather than named-result edges.
- Verify a redefined result name resolves to the most recently preceding producer in the dependency graph.
- Keep tests in the existing filter_test.go; no new test file. Existing dependency-plan and rendered integration tests remain grouped in this file.
- No production change was needed: the dependency planner already implements the audited semantics and existing execution/render tests cover the default and fallback behavior.

Status: source-level dependency graph regression committed on main. Runtime Go tests and independent-renderer validation remain pending.

Next: L566 — audit feComponentTransfer and its feFuncR/G/B/A children against SVG 1.1/SVG 2 attribute grammar, component selection, defaults, and transfer-function type-specific parameters; add grouped parser/render regressions in filter_test.go.


## L566 — feComponentTransfer channel mapping and type defaults (2026-12-16)

- Add direct parser coverage mapping feFuncR, feFuncG, feFuncB, and feFuncA to their independent channels.
- Verify omitted linear parameters default to slope=1/intercept=0 and omitted gamma parameters default to amplitude=1/exponent=1/offset=0; verify identity and table function selection.
- Keep the regression in the existing filter_test.go; no new test file and no production change unless the audit finds a normative mismatch.
- Existing tests already cover table/discrete interpolation and bins, alpha premultiplication, clamping, duplicate channel precedence, malformed numeric lists, invalid function types, and public rendering.

Status: source-level channel/default regression committed on main. Runtime Go tests and independent-renderer validation remain pending.

Next: L567 — audit feMorphology radius/operator grammar and edge behavior, including one/two-value radius parsing, omitted defaults, zero-radius identity, and anisotropic radii; consolidate protocol tests in filter_test.go.


## L567 — feMorphology radius grammar and zero-radius behavior (2026-12-16)

- Add direct grammar coverage for one-value and two-value radii, comma and whitespace separators, zero, and fractional values.
- Reject trailing/repeated separators, extra values, negative values, non-finite values, and malformed numeric suffixes.
- Add a public Render regression proving zero radius is an identity operation for both pixel values and the transparent neighborhood.
- Existing tests already cover erode/dilate, default operator, anisotropic integer radii, alpha/color propagation, image edges, transparent gaps, linearRGB, primitive subregions, and allocation cleanup.
- Keep all regressions in filter_test.go; no new test file and no production change in this increment.

Status: source-level parser/render regressions committed on main. Runtime Go tests and independent-renderer validation remain pending.

Next: L568 — audit feConvolveMatrix order, kernelMatrix list grammar, targetX/targetY defaults, divisor/bias, preserveAlpha, and edgeMode interactions; add focused missing cases to filter_test.go.


## L568 — feConvolveMatrix defaults and kernel-list grammar audit (2026-12-16)

- Audit `order` number-optional-number parsing, including sign-delimited values, comma-wsp forms, bounds, and malformed separators.
- Extend grouped `filter_test.go` coverage for kernelMatrix comma-wsp and sign-delimited numeric tokens, exponent signs, malformed/trailing/repeated separators, and exact coefficient counts.
- Verify the SVG defaults and interactions for divisor (kernel sum, with zero-sum fallback to 1), bias (0), targetX/targetY (integer kernel center), edgeMode (duplicate), and preserveAlpha (false); verify explicit values and invalid tokens.
- Keep the existing edge-mode, target-bound, preserve-alpha, numeric-boundary, and kernel-resource tests together in `filter_test.go`; do not create a new test file.
- Audit `kernelUnitLength` as a related convolution attribute, but keep its dedicated fractional sampling and transform tests grouped with the existing convolution tests.
- Make a production change only if the SVG 1.1/SVG 2 audit finds a concrete mismatch; retain bounded kernel dimensions/coefficient limits as renderer safety constraints.
- Runtime Go tests and independent-renderer comparison remain pending and must not be represented as passing until actually executed.

Status: L568 plan recorded on main; implementation and source-level regressions are next.


## L568 — feConvolveMatrix defaults and kernel-list grammar (2026-12-16)

- Added grouped parser regressions in the existing `filter_test.go` for comma-wsp kernel lists, sign-delimited values, exponent signs, malformed separators, unsigned adjacency, and malformed numeric suffixes.
- Added a defaults/override matrix for omitted `order`, kernel-sum divisor, zero-sum and explicit-zero divisor fallback, zero bias, integer-center target defaults, duplicate edge mode, and explicit edge/preserve-alpha values.
- Added `order` grammar coverage for sign-delimited dimensions and malformed, out-of-range, and non-integer forms.
- Existing convolution tests remain together in `filter_test.go`; no new test file was created.
- The parser audit found the current implementation already handles the covered rules; no production change was necessary.

Status: source-level regression tests committed on main. Runtime Go test execution and independent-renderer comparison remain pending; this stage is not marked runtime-verified.

Next: L569 — audit `feConvolveMatrix` raster semantics for `kernelUnitLength` transformed offsets, fractional bilinear sampling, premultiplied color behavior, `edgeMode` boundaries, and `preserveAlpha` interaction; add only missing focused cases to the existing `filter_test.go`.


## L569 — SVG 2 feConvolveMatrix mirror edge mode (2026-12-16)

- Extend `feConvolveMatrix` edge-mode parsing and sampling with the SVG 2 Filter Effects editor-draft `mirror` value, retaining SVG 1.1 `duplicate`, `wrap`, and `none` behavior.
- Match the specified edge-inclusive reflection: the first sample beyond an edge repeats the edge pixel, the next sample reflects the adjacent pixel, and the pattern repeats safely for kernels wider than the input.
- Apply the same boundary mapping to integer and fractional `kernelUnitLength` sampling, including non-zero image bounds and one-pixel dimensions.
- Add grouped parser, low-level raster, and public Render regressions in the existing `filter_test.go`; do not create a new test file.
- Ensure dependency-region analysis remains conservative for mirror sampling, because reflected samples may depend on the far side of the complete input surface.
- Treat `mirror` as SVG 2 Filter Effects editor-draft coverage; do not misrepresent it as an SVG 1.1 value or as a finalized Recommendation requirement.
- Run local Go tests/vet when possible and keep independent-renderer comparison pending if no compatible reference implementation is available.

Status: planned after L568. Production implementation and regression coverage are next.


## L569 — SVG 2 feConvolveMatrix mirror edge mode (2026-12-16)

- Added `mirror` to `feConvolveMatrix` edge-mode validation while retaining `duplicate`, `wrap`, and `none`.
- Implemented edge-inclusive reflection for integer sampling and fractional `kernelUnitLength` bilinear sampling. The mapping handles negative/non-zero image origins, repeated reflections beyond multiple image widths, and one-pixel dimensions.
- Kept mirror input-region analysis conservative: the full filter input remains available because reflected taps can depend on distant pixels.
- Added grouped parser, index-mapping, integer raster, fractional sampler, one-pixel, and public `Render` regressions in the existing `filter_test.go`; no new test file.
- Updated README's filter support summary to distinguish the SVG 2 editor-draft extension from SVG 1.1's three edge modes.
- Normative scope: the current Filter Effects editor's draft lists `mirror` for `feConvolveMatrix`; it is not claimed as an SVG 1.1 value or a finalized Recommendation requirement.

Status: production and source-level regression changes committed on main. Local Go tests could not be run because this environment could not resolve github.com to obtain a checkout. GitHub Actions remains intentionally ignored per the development policy. Independent-renderer comparison remains pending.

Next: L571 — cross-primitive filter edge conformance audit, including filter input-region/dependency calculations and transformed/subregion sampling.


## L570 — feGaussianBlur edgeMode (2026-12-16)

- Added validation for `feGaussianBlur edgeMode`: `duplicate`, `wrap`, `mirror`, and `none`; omitted values retain the SVG default `none`.
- Added shared edge-index mapping and separable Gaussian sampling for all four modes. Both horizontal/vertical one-axis and two-axis blur paths use the same mapping; `none` remains transparent-zero extension.
- Added mirror edge-inclusive reflection for negative/non-zero origins, repeated taps, and one-pixel axes. Premultiplied channel writes and existing sRGB/linearRGB conversion paths are preserved.
- Invalid edge modes are rejected during primitive validation, including empty primitive regions.
- Added six grouped regression tests to existing `filter_test.go` for edge-index mapping, horizontal/vertical sampling, one-pixel dimensions, two-dimensional blur, and public Render/invalid-value behavior. No new test file.
- Kept existing auxiliary-surface allocations and temporary-pixel budget/release flow unchanged.
- Specification status: the 14 December 2026 Filter Effects Level 1 editor's draft includes `mirror`; the published 2018 Recommendation lists `duplicate | wrap | none`. This implementation labels mirror as draft coverage.

Status: production code, tests, README, and protocol documentation committed on main. Runtime Go tests and independent-renderer comparison remain pending; no CI failure was used as a development blocker.

## L571 — cross-primitive filter edge conformance audit (2026-12-16)

- Reconciled the edge-extension contract for `feGaussianBlur` and `feConvolveMatrix`: SVG 1.1 published values (`none`, `duplicate`, `wrap`) remain distinct from the SVG 2 Filter Effects editor-draft `mirror` extension.
- Added a grouped table-driven regression in the existing `filter_test.go` proving Gaussian-blur and convolution mirror index mapping are identical for negative/non-zero origins, repeated reflections beyond multiple image widths, positive origins, and one-pixel dimensions.
- Existing grouped tests continue to cover transparent-zero `none`, `duplicate`, and `wrap` behavior, plus actual blur/convolution sampling. No new test file was created and no production change was indicated by this mapping audit.
- The reverse input-region analysis remains conservative for edge-extended sampling; this increment does not enable or broaden allocation cropping.

Status: source-level regression committed on main. Runtime Go tests, `go vet ./...`, and reference-renderer comparisons remain pending; this stage is not runtime-verified.

## L572 — filter primitive percentage transforms and clipping (2026-12-16)

- Audited the existing `svgFilterPrimitiveRegion` percentage basis: `userSpaceOnUse` percentages resolve against active viewport extents, while `objectBoundingBox` percentages remain target-relative.
- Added grouped `filter_test.go` coverage proving `userSpaceOnUse` percentage rectangles are transformed through all four corners for quarter-turn and skew/non-uniform-scale transforms.
- Added a transformed-region clipping case proving the resolved device-space bounds are intersected with the filter region.
- Existing tests continue to cover non-zero viewBox origins, fractional percentages, negative coordinates, objectBoundingBox percentages, and partial-attribute defaults from input subregions. No production change was justified by this audit; no new test file was created.

Status: source-level regressions committed on main. Runtime Go tests, `go vet ./...`, and reference-renderer comparisons remain pending; this stage is not runtime-verified.

## L573 — partial primitive subregion defaults under transforms (2026-12-16)

- Added a grouped table-driven regression in the existing `filter_test.go` for independently omitted `x`, `y`, `width`, and `height`, plus the all-omitted case.
- The cases use a quarter-turn transform and a non-origin input subregion, verifying that each omitted component is inherited from the inverse-mapped input bounds while explicit components replace only their corresponding defaults.
- Existing grouped coverage already exercises skew, non-uniform target transforms, transformed render output, named-result input unions, empty/disjoint regions, and rejection of non-invertible transforms. No production behavior change was justified by this increment.
- Kept all new cases in `filter_test.go`; no additional test file was created.

Status: source-level regression committed on main. Runtime Go tests, `go vet ./...`, and reference-renderer comparisons remain pending; this stage is not runtime-verified.

## L574 — filter primitive subregion attribute matrix (2026-12-16)

- Added a table-driven matrix covering all 16 explicit/omitted combinations of `x`, `y`, `width`, and `height` under both `userSpaceOnUse` and `objectBoundingBox` (32 cases).
- The matrix verifies explicit user-space values, objectBoundingBox percentages, and independent inheritance of omitted components from the input subregion.
- Existing grouped tests continue to cover fractional/negative coordinates, clipping, transformed targets, named-input unions, and empty/disjoint producer subregions.
- Kept the matrix in `filter_test.go`; no new test file or production change was needed in this audit.

Status: source-level regression committed on main. Runtime Go tests, `go vet ./...`, and reference-renderer comparisons remain pending; this stage is not runtime-verified.

## L575 — filter primitive subregion numeric edge cases (2026-12-16)

- Added grouped `filter_test.go` cases for negative percentages, percentages above 100%, zero width, negative height, and very large finite coordinates/dimensions.
- Verified expected region semantics at the source-test level: non-positive dimensions produce an empty region, while out-of-range and very large finite regions are clipped to the active viewport/filter bounds.
- Existing tests already cover malformed numeric strings and empty-target validation. No production change was made because this audit did not establish a concrete implementation defect.
- Kept all coverage in `filter_test.go`; no new test file was created.

Status: source-level regression committed on main. Runtime Go tests, `go vet ./...`, and reference-renderer comparisons remain pending; this stage is not runtime-verified.

## L576 — filter subregion compositing and failure isolation (2026-12-16)

- Audited the existing primitive execution lifecycle: every primitive output is clipped to its computed subregion before becoming the current/named result; named results retain their own region metadata, and redefinition replaces both surface and region.
- Existing grouped tests already cover clearing pixels outside primitive subregions, empty and transparent named results, result redefinition, Merge input unions/order, temporary-surface release on errors, and subimage-safe clipping.
- Added `TestSVGFilterLaterPrimitiveFailureLeavesDestinationUnchanged` to `filter_test.go`: a valid first primitive creates an intermediate result, a later unsupported primitive fails, and the test verifies the caller-owned destination bytes remain unchanged and temporary pixel budget is fully released.
- No production change was warranted: `applySVGFilter` commits to the destination only after all filter primitives have completed successfully.
- No new test file was created.

Status: source-level regression committed on main. Runtime Go tests, `go vet ./...`, and reference-renderer comparisons remain pending; this stage is not runtime-verified.

Next: L577 — filter graph result lifetime and aliasing audit. Verify that redefined result names cannot mutate previously consumed inputs, that multiple downstream consumers can safely reuse a named result, and that auxiliary surfaces do not alias live result surfaces after release/reallocation. Exercise nested filter references and allocation-budget rollback. Keep coverage in `filter_test.go`; change surface ownership only if a reproducible aliasing defect is found.

## L576 — Filter subregion compositing and surface isolation audit (2026-12-16)

- Audited the end-to-end filter execution path in `applySVGFilter`: each primitive receives a newly budget-allocated surface, the computed primitive subregion is clipped before it becomes the current/named result, and named-result replacement updates both the surface and its declared region.
- Confirmed grouped render regressions already cover transparent pixels outside explicit/empty primitive regions, named-result region propagation and redefinition, transparent named results, multi-input region unions, and later-primitive failure cleanup.
- Confirmed the surface-isolation helpers already have focused coverage for clearing outside a clip, disjoint/empty clips, non-zero-origin subimages, and preserving pixels outside a subimage's backing view. Tile output also has regressions for transparent and empty source regions clearing the destination.
- No additional test or production change was justified: the targeted cases are already consolidated in `filter_test.go`, and the source audit did not reveal a reproducible leak or caller-visible partial mutation. Avoid duplicating equivalent tests.

Status: L576 source/test audit complete; existing regression coverage identified. Runtime Go tests, `go vet ./...`, and reference-renderer comparisons remain pending and are not claimed as passing. GitHub CI remains intentionally out of scope for this pass.

Next: L577 — filter primitive output isolation matrix. Audit each primitive family (single-input, generated-output, multi-input, lighting, and image/tile) against a shared invariant: every allocated output is fully initialized before clipping and publication, including error/empty-input paths. Add only missing cases to `filter_test.go`; fix implementation only when a concrete stale-pixel or partial-publication regression is demonstrated.

## L577 — Filter graph result lifetime and aliasing audit (2026-12-16)

- Added grouped public-`Render` regressions to `filter_test.go` for two previously unasserted lifetime contracts: two downstream primitives can independently consume the same named result, and redefining a result name does not mutate an earlier result snapshot already referenced by another result.
- The multi-consumer fixture branches one `feFlood` result into two `feOffset` operations and merges both outputs; the pixel oracle checks both destinations and ensures the unconsumed source does not leak into the final image.
- The redefinition fixture snapshots a red named result through `feOffset`, redefines the original name with a blue `feFlood`, and merges both. Its pixel oracle requires the earlier derived result to remain red while the redefined name resolves to blue.
- Kept both cases in the existing consolidated Filter test file; no new test file was created.
- Source ownership remains unchanged unless these regressions expose aliasing. Runtime execution is not available through the GitHub source-edit workflow; do not mark the tests as passed until local `go test ./...` and `go vet ./...` run in a Go environment.

Status: L577 regression coverage authored on main; runtime and independent-renderer verification remain pending. GitHub Actions remains temporarily waived per user direction.

Next: L578 — audit filter input/output alias boundaries for auxiliary scratch surfaces. Trace in-place color-space conversion, blur scratch reuse, and multi-input primitive allocation failure; add only a missing observable regression to `filter_test.go` and change production ownership only if an aliasing defect is demonstrated.


## L578 — Filter auxiliary-surface alias and reuse boundaries (2026-12-16)

- Traced filter-local allocation and cleanup for color-space conversion, Gaussian blur, DropShadow, Blend, Composite, and Merge scratch surfaces.
- Confirmed that the conversion and blur intermediates are distinct from live upstream inputs; the blur horizontal pass initializes its complete scratch extent before the vertical pass reads it.
- Confirmed the temporary-pixel release callbacks are idempotent, allowing a primitive to release a scratch surface early while the primitive-level deferred cleanup safely runs afterward.
- Added `TestSVGFilterAuxiliaryScratchReusePreservesInputs` to the existing `filter_test.go`. The test reuses conversion and blur scratch surfaces across two unrelated non-origin source images, compares against fresh-scratch output, and verifies that source pixels remain unchanged.
- No production change and no new test file were needed.

Status: L578 source-level regression committed on main. Go tests, `go vet ./...`, and independent-renderer comparison remain pending; GitHub Actions runner-allocation failures remain waived per the development policy.

## L579 — Filter input dependency and default-input conformance audit (2026-12-16)

- Reconciled the dependency planner, execution lookup, and SourceGraphic preallocation rules for single-input primitives, `feBlend`, `feComposite`, `feDisplacementMap`, `feMergeNode`, and built-in inputs.
- Confirmed existing grouped tests cover omitted/explicit inputs, forward and unresolved references, result redefinition, repeated consumers, and the independent secondary input slot.
- Found and fixed a mismatch in `filterNeedsSourceGraphic`: a leading `display:none` primitive incorrectly counted as the first rendered primitive. The source-preallocation scan now skips hidden primitives, matching filter execution and dependency planning.
- Added `TestSVGFilterHiddenPrimitiveDoesNotSuppressSourceGraphic` to the existing `filter_test.go`, covering both the allocation decision and public Render output after a hidden leading `feFlood`.
- No new test file was created; reverse input-region analysis remains conservative and is not used to crop allocations.

Status: source-level fix and regression committed on main. Go tests, `go vet ./...`, and independent-renderer comparison remain pending; GitHub Actions runner-allocation failures remain waived per the development policy.

## L580 — Filter input-region propagation with edge-extended sampling (2026-12-16)

- Audited reverse dependency bounds for `feGaussianBlur` and `feConvolveMatrix` across `none`, `duplicate`, `wrap`, and `mirror` edge modes.
- Kept `wrap` on the conservative full-input path because it can read from the opposite edge of the source.
- Corrected Gaussian blur analysis, which previously treated every edge mode as local: `wrap` now reports no finite local bound; `none`, `duplicate`, and `mirror` use transformed kernel support. Invalid Gaussian edge-mode tokens are rejected by the analyzer.
- Corrected convolution analysis to permit local support for `duplicate` and `mirror`; `wrap` remains unsupported for local bounds. Transparent `none` behavior is unchanged.
- Expanded the existing `filter_test.go` convolution table and added `TestSVGFilterGaussianBlurRequiredInputBoundsByEdgeMode`. Follow-up cases cover rotated fractional `kernelUnitLength` under convolution `duplicate`/`mirror` and non-uniformly scaled Gaussian blur bounds. No new test file was created.
- Kept analyzer results disconnected from allocation cropping; the change improves analysis correctness without changing current surface allocation behavior.

Status: source-level implementation and regressions committed on main. Go tests, `go vet ./...`, and independent-renderer comparison remain pending; GitHub Actions runner-allocation failures remain waived per the development policy.

## L581 — Transformed filter dependency bounds at subregion boundaries (planned)

- Audit fractional `kernelUnitLength`, transformed blur/convolution support, and rounding at primitive-subregion boundaries.
- Include negative and non-zero origins, one-pixel source axes, kernels wider than the source, and quarter-turn/skew/non-uniform transforms.
- Verify that inverse/forward transform rounding cannot exclude a bilinear sample or an edge-reflected source pixel.
- Add only missing grouped cases to the existing `filter_test.go`; no new test file.
- Keep allocation cropping disabled until independent evidence proves the analyzer conservative for every supported combination.

Status: planned; no coverage percentage is inferred from source-only tests.


## L581 — Filter source integrity and duplicate-definition repair (completed 2026-12-16)

- Compared the repeated implementation regions in filter.go by function body and preserved the newest canonical region rather than deleting by fixed line count.
- Consolidated filter.go from 31,120 lines to 4,229 lines. Removed 26,891 repeated/orphaned lines while retaining the first region's newer SourceGraphic visibility handling, filter input-region logic, strict data-URI handling, mirror convolution sampling, and local edge-mode dependency analysis.
- Preserved the later-only blurEdgeIndex and gaussianBlurRGBAWithEdgeMode helpers from the final appended region.
- Removed the stale second filterPrimitiveRequiredInputBounds declaration from the canonical region. A fresh scan found 104 top-level functions in filter.go and no duplicate function declarations.
- A further scan of filter_test.go found five repeated test function names (three color-interpolation tests and two preserveAspectRatio tests). Renamed the declarations descriptively without deleting their distinct assertions; the file now has 1,229 test functions and no duplicate Test function names.
- Kept all filter regressions in filter_test.go; no test file was added.

Validation status: GitHub Actions run 49815258736 for the consolidation commit failed. The job steps endpoint returned no steps and the log artifact returned BlobNotFound, so the failure cause cannot be determined. The subsequent test-name cleanup is committed separately; its CI run and local go test/go vet results are not yet verified. Source-level duplicate checks passed for filter.go and filter_test.go only; a repository-wide duplicate declaration scan remains pending. Do not treat the CI failure as a runner-allocation issue without evidence.

## L582 — Transformed filter dependency bounds and repository-wide compile validation (in progress)

Completed during this continuation:

- Targeted declaration scans found additional duplicate test symbols across background_test.go, filter_test.go, pattern_test.go, and feimage_reference_target_type_test.go. Renamed the repeated declarations while preserving the different test bodies: BackgroundAlpha outside-scope pixel checks, two morphology fuzz input models, primitive-level and Render-level empty feImage href checks, and two pattern href precedence render cases.
- Rechecked the four affected test files together: no duplicate Test/Fuzz/Example names remain among those files.
- Rechecked filter.go after consolidation: 104 top-level function declarations, no duplicate names.

Still required:

- Complete the repository-wide scan for duplicate top-level declarations across all production and test Go files, accounting for package directories and build tags.
- Format the consolidated filter implementation and grouped filter tests with gofmt.
- Execute go test ./... and go vet ./... in an environment with Go tooling; resolve actual compiler/test failures separately from CI infrastructure failures.
- Continue fractional kernelUnitLength and Gaussian support-bound tests for negative/non-zero origins, one-pixel axes, kernels wider than source, quarter-turn/skew/non-uniform transforms, and primitive-subregion clipping.
- Compare reverse dependency bounds with actual sampling footprints. Keep allocation cropping disabled until the analyzer is proven conservative.
- Keep filter regression cases in filter_test.go and avoid adding test files for individual cases.
- Added transformed dependency-bound cases to the existing convolve/blur tables: a 5×3 fractional-kernel mirror convolution under skew at a negative one-pixel output origin, and a Gaussian mirror blur under the same skew/negative-origin condition. Expected bounds include the bilinear sampling fringe; no allocation cropping is enabled.

Validation status: latest push workflow run 49817682271 failed; its job-steps endpoint returned an empty list and logs remain unavailable. The cause is unknown and is not classified as runner-allocation failure. Local go test/go vet have not been run. SVG protocol coverage percentage remains unclaimed.

## L582 follow-up — fractional transformed Gaussian support (2026-12-16)

- Added `TestSVGFilterGaussianBlurFractionalTransformedInputBounds` to the existing `filter_test.go` table-driven regression area.
- The matrix covers fractional anisotropic `stdDeviation` under quarter-turn, skew, and non-uniform scale; negative/non-zero origins; one-pixel requested output rectangles; and zero-axis/zero-deviation boundaries.
- Expected bounds use the transformed support radii and outward rounding. No production change was made because this increment adds missing source-level assertions rather than demonstrating an implementation defect.
- No new test file was created. Reverse-bound analysis is still not connected to allocation cropping.
- Validation remains pending: repository-wide duplicate declaration scan, gofmt, local `go test ./...` and `go vet ./...`, and independent-renderer comparisons. GitHub Actions remains temporarily waived, but its failure is not treated as test evidence.

L582 follow-up — fractional transformed convolution support (2026-12-16): added `TestSVGFilterConvolveFractionalTransformedInputBounds` to the existing `filter_test.go`. The table covers a 5×3 mirror convolution kernel with fractional anisotropic `kernelUnitLength` under quarter-turn, skew, and non-uniform-scale transforms. Each request is a one-pixel output rectangle, including a negative origin; expected bounds include the bilinear sampling fringe. No new test file or production change was needed. Allocation cropping remains disabled. Repository-wide declaration checks, gofmt, local Go tests/vet, and independent-renderer comparison remain open.

L582 follow-up — blur dependency after primitive-subregion clipping (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedExpandsBlurAfterSubregionClip` in the existing `filter_test.go`. It checks the ordering of operations: clip requested output to the explicit primitive subregion, then expand the reverse SourceGraphic dependency by the fractional anisotropic Gaussian support. The matrix includes a full-viewport request and a narrow partial intersection. No new test file or production change was added. Go execution and independent renderer comparison remain pending.

L582 follow-up — convolution dependency after primitive-subregion clipping (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedExpandsConvolveAfterSubregionClip` in the existing `filter_test.go`. It checks clipping-before-expansion for a 3×3 mirror kernel with fractional anisotropic `kernelUnitLength`, including the bilinear sampling fringe. The table includes a full-viewport request and a narrow partial intersection. No new test file or production change was added. Go execution and independent renderer comparison remain pending.

L582 follow-up — dual-input displacement dependency after primitive clipping (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedTracksBothDisplacementInputs` in the existing `filter_test.go`. The regression distinguishes the expanded primary source bounds from the output-sized secondary map bounds, and checks both against named producer subregions after explicit primitive-subregion clipping. No production change or new test file was needed. Runtime validation and independent renderer comparison remain pending.

L582 follow-up — chained Gaussian Blur to DisplacementMap dependencies (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesBlurIntoDisplacementSource` in the existing `filter_test.go`. The regression follows the primary dependency through a named blurred intermediate and confirms that the secondary displacement map stays independently bounded by output. This extends coverage from isolated primitives to a multi-stage reverse dependency chain. Runtime validation and renderer comparison remain pending.


L582 follow-up — aliased displacement input dependency union (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedUnionsAliasedDisplacementInputs` to the existing `filter_test.go`. The fixture resolves both `feDisplacementMap` inputs to one named producer and verifies that reverse analysis unions the expanded primary sampling footprint with the output-sized secondary map footprint, then clips the union to the producer subregion. No production change or new test file was needed. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain pending; allocation cropping remains disabled.


L582 follow-up — Gaussian Blur dependency propagated through feMerge (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesBlurThroughMerge` to the existing `filter_test.go`. The clipped merge request is independently propagated to two named inputs: the second flood producer remains output-sized and clipped to its own subregion, while the blurred producer propagates the request through the Gaussian kernel to its raw source. This exercises a multi-input merge whose one branch is itself a filtered dependency chain. No production change or new test file was needed. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain pending; allocation cropping remains disabled.


L582 follow-up — DisplacementMap dependency propagated through feMerge (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesDisplacementThroughMerge` to the existing `filter_test.go`. A merge consumes a named displacement result alongside an independent flood result; reverse analysis must propagate the merge request to both branches, then expand only the displacement primary source by the displacement sampling footprint while keeping the secondary map output-sized. This closes the mixed multi-input case after the Gaussian Blur/feMerge path. No production change or new test file was needed. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain pending; allocation cropping remains disabled.


L582 follow-up — reverse propagation across nested feMerge levels (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesAcrossNestedMerges` to the existing `filter_test.go`. The outer merge consumes an inner merge result and an independent sibling; the test verifies that the requested region reaches the inner merge and both of its leaf producers without being lost or widened. This covers multi-level merge fan-out in the reverse dependency walk. No production change or new test file was needed. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain pending; allocation cropping remains disabled.


L582 follow-up — feMerge CURRENT plus named-result reverse dependencies (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedMergeCurrentAndNamedInputs` to the existing `filter_test.go`. One merge node omits `in` and must resolve to the immediately preceding primitive, while another node explicitly selects an earlier named result. The test verifies that the requested output rectangle reaches both distinct producers after each producer's subregion clipping. No production change or new test file was needed. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain pending; allocation cropping remains disabled.


L582 follow-up — built-in SourceGraphic/SourceAlpha dependency union (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedUnionsSourceGraphicAndAlpha` to the existing `filter_test.go`. A first-primitive `feDisplacementMap` reads `SourceGraphic` as its primary image and `SourceAlpha` as its secondary displacement map. Both built-in edges share the internal source sentinel, so the test verifies their distinct requirements are unioned: the primary sampling footprint is expanded while the secondary map remains output-sized. No production change or new test file was needed. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain pending; allocation cropping remains disabled.


## L583 — Filter Effects DropShadow reverse-input boundary audit (planned, 2026-12-16)

- Extend the reverse dependency-region matrix to cover the two distinct input contributions of `feDropShadow`: the unfiltered source composited over the shadow and the offset/blurred source used to generate the shadow.
- Verify the union under positive and negative offsets, anisotropic blur support, and non-identity target transforms; preserve outward rounding and fail closed when derived coordinates are non-finite or exceed integer bounds.
- Verify producer-subregion clipping occurs after the DropShadow dependency union, including non-zero and negative origins and partial intersections.
- Keep regressions in the existing `filter_test.go`; do not add a one-off test file. Change implementation only if a reproducible missing dependency or under-sized region is demonstrated.
- Keep reverse analysis advisory: do not enable allocation cropping as part of this stage.

Status: planned. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain required before acceptance. GitHub Actions remains temporarily waived per user direction; this is not a passing test result.


## L583 — Filter Effects DropShadow reverse-input boundary audit (completed 2026-12-16)

- Added `TestSVGFilterRequiredPrimitiveInputRegionsClippedDropShadowUnionsDirectAndShadowInputs` to the existing `filter_test.go`.
- The grouped table covers positive-X/negative-Y and negative-X/positive-Y offsets with anisotropic Gaussian support (`stdDeviation="1 2"`).
- The expected upstream region includes both the direct source composited over the shadow and the offset/blurred source footprint, then clips the union to a non-zero producer primitive subregion.
- No production change was justified: the existing reverse-bound calculation already unions the direct and shadow paths and applies producer clipping in the graph walk.
- No new test file was created. Reverse dependency analysis remains advisory; allocation cropping is still disabled.

Status: source-level regression authored on `main`; local Go tests, `go vet ./...`, and independent-renderer comparison remain unverified. GitHub Actions remains temporarily waived per user direction.

## L584 — SVG Filter Effects non-local sampling dependencies (planned, 2026-12-16)

- Audit `feTile` input dependency semantics: unlike local kernels, a requested output pixel may sample any part of the tiled source region. Determine the exact source region from the resolved producer subregion, not from the requested output rectangle.
- Add grouped reverse-dependency tests for named, CURRENT/default, and built-in source inputs; include partially clipped and empty producer regions, non-zero origins, and multiple downstream consumers.
- Keep image-generating primitives (`feImage`, `feTurbulence`) distinct from source-sampling primitives; do not invent finite local bounds for primitives whose output is independent of their input.
- Keep all cases in `filter_test.go`; do not create a separate test file for this increment.
- Implement a graph-specific dependency only when its source region is proven by the Filter Effects processing model. Keep unknown or cyclic cases on the conservative fallback path.
- Do not enable allocation cropping until the dependency analysis is validated against actual rendering and an independent reference renderer.

Status: planned. Runtime Go tests, `go vet ./...`, SVG specification review, and reference-renderer comparisons are required before acceptance.


## L584 — SVG Filter Effects non-local feTile sampling dependency (completed 2026-12-16)

- Confirmed the renderer's `filterTileInputRegion` contract: a named input uses the producer's declared subregion, CURRENT uses the immediately preceding primitive's subregion, and built-in inputs use the full filter region.
- Extended `svgFilterRequiredPrimitiveInputRegionsWithSubregions` with a graph-specific `feTile` dependency. It now requests the complete resolved producer region rather than incorrectly treating the requested output rectangle as a local sampling bound; built-in inputs retain the filter-region bound.
- Added `TestSVGFilterRequiredPrimitiveInputRegionsClippedUsesFullFeTileSourceRegion` to the existing `filter_test.go`, covering named, CURRENT, built-in SourceGraphic, and explicitly empty named-result inputs at non-zero origins.
- No new test file was created. The change only improves reverse dependency analysis; it does not enable allocation cropping or alter rendered output.

Status: source-level implementation and regression authored on `main`. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain pending; no SVG conformance percentage is inferred.

## L585 — SVG Filter Effects wrapped-edge sampling dependencies (planned, 2026-12-16)

- Extend non-local dependency analysis to `feGaussianBlur edgeMode="wrap"` and `feConvolveMatrix edgeMode="wrap"`. Wrapped sampling may read from the opposite edge of the complete input image, so a requested output rectangle cannot be treated as a finite local kernel expansion.
- For a known named/CURRENT producer, use its complete resolved primitive subregion as the required input; for built-in inputs, use the complete filter region. Preserve empty producer regions and clip only at the producer boundary.
- Add grouped tests for Gaussian and convolution wrap modes, positive and negative/non-zero origins, partial producer subregions, and built-in inputs. Keep them in `filter_test.go`.
- Retain conservative fallback for invalid parameters, unsupported transforms, and unresolved dependency graphs. Keep allocation cropping disabled until reference-renderer comparison validates every supported path.

Status: planned. Runtime Go tests, `go vet ./...`, SVG specification review, and independent-renderer comparison are required before acceptance.


## L585 — SVG Filter Effects wrapped-edge sampling dependencies (completed 2026-12-16)

- Added a shared complete-input-region resolver for non-local filter sampling dependencies. Named and CURRENT inputs use the resolved producer primitive subregion; built-in inputs use the full filter region; explicitly empty producer regions remain empty.
- Extended reverse dependency propagation for `feGaussianBlur edgeMode="wrap"` and `feConvolveMatrix edgeMode="wrap"`. Both now retain the complete input region because wrapped samples can reach the opposite edge of the source image.
- Added `TestSVGFilterRequiredPrimitiveInputRegionsClippedUsesFullWrappedSamplingInput` to the existing `filter_test.go`, covering named and CURRENT Gaussian inputs plus named and built-in ConvolveMatrix inputs at non-zero origins.
- Existing local-support behavior for `none`, `duplicate`, and `mirror` is unchanged. Allocation cropping remains disabled.
- No new test file was created.

Status: source-level implementation and regression authored on `main`. Runtime Go tests, `go vet ./...`, and independent-renderer comparisons remain pending.

## L586 — Filter Effects edge-extension and reverse-bound conformance matrix (planned, 2026-12-16)

- Build a consolidated matrix comparing reverse dependency rectangles with actual sampling footprints for Gaussian Blur, ConvolveMatrix, Morphology, DisplacementMap, Offset, and DropShadow.
- Include `none`, `duplicate`, `mirror`, and `wrap` where defined; verify bilinear fringes, negative/non-zero origins, one-pixel axes, degenerate inputs, and transformed targets.
- Exercise chains and fan-out (named results, CURRENT, Merge, Blend, Composite) so dependency unions cannot drop a source branch.
- Keep the matrix in `filter_test.go`; do not add per-primitive test files. Add an implementation fix only when a concrete mismatch is exposed.
- Continue to keep reverse analysis advisory until Go tests and independent reference-renderer comparisons establish conservative bounds. Do not enable allocation cropping in this phase.

Status: planned. Runtime Go tests, `go vet ./...`, SVG specification review, and reference-renderer comparisons are required before acceptance.


L586 progress (2026-12-16): added `TestSVGFilterPrimitiveRequiredInputBoundsDropShadowShearedNegativeOrigin` to the existing `filter_test.go`. This extends the DropShadow reverse-bound matrix with a negative-origin output, non-zero offset, anisotropic blur, and sheared affine transform. The expected rectangle includes the direct source plus the transformed offset/blur footprint with outward rounding. The broader L586 matrix remains in progress; this single source-level regression is not runtime or reference-renderer acceptance.


L586 progress (2026-12-16): added `TestSVGFilterPrimitiveRequiredInputBoundsShearedLocalFootprints` to the existing `filter_test.go`. Its grouped cases cover fractional `feMorphology` radii, `feDisplacementMap` scale plus bilinear fringe, and fractional `feOffset` inverse translation under a sheared transform at negative coordinates. This is source-level regression coverage only; the full edge-extension matrix and runtime/reference validation remain open.


L586 progress (2026-12-16): added `TestSVGFilterGaussianEdgeModesOnePixelAxisMatchSamplingAndBounds` to the existing `filter_test.go`. It exercises the two-pass Gaussian path on a one-pixel-wide source at a negative/non-zero origin for `none`, `duplicate`, `wrap`, and `mirror`, and checks reverse-bound behavior alongside sampled output. The wrapped case must conservatively request the full input region. This is source-level test coverage only; runtime execution and independent renderer comparison remain pending.


## 2026-12-16 — SVG conformance L522

The active viewport/overflow audit remains open. Added a consolidated table-driven regression in engine_viewport_test.go for nested SVG initial overflow, hidden, clip, scroll, and visible, with a translated viewport and non-zero viewBox origin. The fixture is source-authored only; local execution and independent renderer comparison remain outstanding. The next slice (L523) covers symbol viewport clipping through use and viewport/clip/mask/opacity composition. Continue directly on main, preserve the single-file-per-module test grouping, and do not claim a global SVG percentage until S0 defines its clause denominator and static-rendering exclusions.


## 2026-12-16 — SVG conformance L523

Added a consolidated symbol/use viewport regression to the existing use_test.go. It compares direct nested SVG and symbol instances across preserveAspectRatio meet/slice/none and checks overflow hidden/visible/clip/scroll, including pixels outside the viewport. Runtime and independent reference-renderer validation remain pending. L524 will focus on symbol viewport dimension overrides and style/sibling isolation.

## 2026-12-16 — SVG conformance L524

Added a consolidated symbol/use viewport dimension matrix in the existing use_test.go. It covers invalid negative/malformed overrides falling back to symbol dimensions, zero-sized viewports, absolute overrides, and percentage overrides. Tests are authored but not executed; L525 will examine nearest-viewport percentage resolution and sibling-instance isolation.

## 2026-12-16 — SVG conformance L525

Added two consolidated use-module regressions: sibling symbol instances with different viewport sizes remain isolated, and percentage dimensions resolve against the nearest nested SVG viewport. Source inspection confirms per-instance symbol cloning; test execution and reference-renderer evidence remain pending. Next: L526 cross-feature clipping/compositing and transformed percentage viewport coverage.

## 2026-12-16 — SVG conformance L526

Added a combined symbol/use regression for symbol overflow clipping composed with ancestor clipPath, mask, and group opacity. The overlap alpha assertion distinguishes one-time group compositing from per-child opacity. Test execution and independent renderer comparison remain pending; L527 targets transformed percentage viewports and dimension-unit auditing.

## 2026-12-16 — SVG conformance L527

Added a transformed nested-viewBox percentage parity regression: a non-zero viewBox origin with skew and rotation is rendered using percentage dimensions and equivalent absolute dimensions, then compared pixel-for-pixel. Execution/reference-renderer evidence remains pending. L528 continues with isolated transform cases and length-unit/cascade auditing.

## 2026-12-16 — SVG conformance L528

Nested SVG and use viewport lengths now delegate non-percentage values to the shared SVG length parser, adding the parser's physical-unit conversions (px/in/cm/mm/q/pt/pc). Added a pixel-parity regression for six physical-unit forms. Font-relative units remain pending because they require computed-font context. Test execution/reference-renderer evidence remains pending; L529 tracks the remaining work.

## 2026-12-16 — SVG conformance L529

Added computed-font-aware em/ex/rem resolution for nested SVG viewport geometry and use x/y/width/height. Added font-relative viewport parity regression coverage. The ex path currently uses a 0.5-em approximation, so exact font-metric conformance remains open. Test execution/reference-renderer evidence remains pending.

## 2026-12-16 — SVG conformance L530

Added separate rotation-only and skew-only percentage viewport parity cases, plus use presentation-attribute, inline-style, and stylesheet fill inheritance tests for symbol descendants. Test execution and independent renderer validation remain pending.

## 2026-12-16 — SVG conformance L531

Expanded the existing use/symbol viewport override matrix with NaN, infinities, and floating-point overflow values. Invalid values are expected to be ignored in favor of the symbol template dimensions. Existing overflow/default and zero/negative-dimension coverage was audited to avoid redundant test files.


## L587 — Filter Effects multi-input dependency and region-union audit (planned, 2026-12-16)

- Continue after the L586 local-footprint matrix by auditing the dependency graph for multi-input primitives: `feBlend`, `feComposite`, and `feMerge`. Each input must be traced independently through named results, CURRENT/default input resolution, and built-in inputs; shared producers must receive the union of all required regions.
- Cover disjoint and partially overlapping producer subregions, explicit primitive subregion clipping, empty inputs, repeated aliases, and chains that combine local-footprint and multi-input primitives.
- Keep tests grouped in the existing `filter_test.go`; do not create per-primitive test files.
- Implement graph-specific bounds only where the Filter Effects model proves the dependency. Keep unsupported, ambiguous, or cyclic analysis on the conservative full-region fallback. Do not enable allocation cropping.
- Validate dependency rectangles against actual filter sampling/rendering and an independent reference renderer before claiming conformance. Runtime Go tests, `go vet ./...`, and the repository-wide declaration audit remain required.

Status: planned; L586 remains in progress. The existing merge/displacement/drop-shadow regressions provide partial graph coverage but do not complete this multi-input audit.
