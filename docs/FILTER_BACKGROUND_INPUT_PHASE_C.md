# SVG Filter Background Inputs — Phase C Plan

Status: C1-C4 have source-level implementation paths and extensive grouped regression coverage. C3 integration and C4 BackgroundImage/BackgroundAlpha resolution are implemented in the current source tree; C5 acceptance remains OPEN. Runtime Go execution, full-suite/vet/race validation, and independent-renderer comparison remain outstanding. Do not treat source presence or queued CI runs as acceptance.

## Goal

Capture the already-painted backdrop for active enable-background: new scopes at the renderer's real compositing boundary, then make that snapshot available to SVG filter primitives as BackgroundImage. BackgroundAlpha must be derived from the same snapshot. No foreground surface, current destination alias, or SourceGraphic surface may be exposed as a backdrop.

Phase B's computed-value and structural scope work is a prerequisite. Its focused and full Go regression suites must still be executed in a complete Go checkout before Phase C is considered release-ready; CI failures remain separately tracked.

## Core invariants

1. A backdrop snapshot contains only pixels painted before the current scope's target content begins. The target itself must never appear in its own BackgroundImage.
2. Each active new scope owns a transparent accumulation surface with the correct transformed and clipped region. A nested new scope must not alias its ancestor's surface.
3. accumulate contributes to the active ancestor scope; it does not create or own a new snapshot surface.
4. Isolated intermediate surfaces (group opacity, filter source, mask content, and clip geometry) are not automatically backdrop destinations. Only their final composited contribution reaches the appropriate active ancestor backdrop.
5. Backdrop updates follow painter's order and the same effective clipping, opacity, and compositing rules as visible output.
6. Every allocated surface is charged to temporarySurfaceBudget and released on all success and error paths.
7. Filter evaluation must retain the target's computed background context across source rendering and primitive evaluation. Filter source clones must not enter the same target scope twice.
8. Unsupported or unavailable backdrop input remains an explicit error; never silently substitute the destination or SourceGraphic.

## Architecture sequence

### C1 — Define backdrop ownership and compositing hooks

- Audit all writes/compositing sites: direct geometry painting, group opacity, nested SVG viewport compositing, ClipPath, Mask, Filter output, and pattern/use rendering.
- Define one internal compositing API that receives the completed foreground contribution and updates active backdrop scopes only after the contribution is composited into the visible destination.
- Keep clipping and alpha semantics centralized; avoid adding independent ad hoc backdrop copies at individual paint primitives.
- Add unit tests for scope ownership, transparent initialization, bounds intersection, and budget accounting.

### C2 — Capture prior siblings

- At entry to a new container, initialize its backdrop surface to transparent.
- As preceding siblings are composited, accumulate their final visible contributions into the active scope surface.
- Do not copy the destination wholesale at scope entry: it may include unrelated pixels outside the active scope region and would make scope ownership ambiguous.
- Verify painter's order with overlapping siblings and distinguish pixels before and after the target.

### C3 — Integrate isolated compositing boundaries

- Group opacity: add the group's final opacity-composited contribution to the ancestor backdrop, not its uncomposited temporary layer.
- Nested SVG: respect viewport clipping, transforms, and overflow when updating parent scopes.
- ClipPath and Mask: update the backdrop only with the final clipped/masked target contribution, never their geometry/mask intermediate surfaces.
- Filter: update backdrop with final filter output; filter source rendering must not recursively contribute itself as prior backdrop.
- use and patterns: verify instance traversal and caching do not leak or duplicate contributions.

### C4 — Expose filter inputs

- Pass a stable background context/snapshot handle from the filtered target into applySVGFilter for the entire filter evaluation.
- Add BackgroundImage to the filter input resolver only when an active, valid snapshot exists.
- Implement BackgroundAlpha by deriving alpha from the exact same snapshot and region.
- Ensure repeated primitive references reuse a lazily materialized surface rather than allocating duplicates.
- Charge materialization and derived alpha surfaces to the shared temporary-surface pixel budget.

### C5 — Acceptance and documentation

- Add pixel-level tests for prior sibling capture, nested new isolation, accumulate, region clipping/transforms, opacity, viewport clipping, ClipPath, Mask, Filter, use, and error cleanup.
- Verify no target self-inclusion and no foreground/SourceGraphic aliasing.
- Run focused tests and the full Go suite in a complete checkout.
- Update feature support documentation and roadmap only after the acceptance matrix passes.

## Explicit non-goals

- Do not expose BackgroundImage or BackgroundAlpha before C4.
- Do not use the current destination or SourceGraphic as a fallback backdrop.
- Do not bypass the shared surface budget.
- Do not change public APIs merely to thread internal backdrop context.
## C1 architecture audit (2026-12-15)

### Existing render paths

- Ordinary geometry is rasterized directly into the current destination. Fill and stroke helpers eventually call the shared `blend`/coverage path; SVG raster images have a separate `drawSVGImage` path.
- A `g`/`svg` with group opacity or an active nested viewport clip renders `renderNodeContent` into a budgeted intermediate surface, then uses `compositeOpacity` or `compositeNestedSVGViewport`.
- ClipPath renders a target clone and a geometry mask into separate intermediate surfaces, then calls `compositeMasked`.
- Mask renders target and mask content separately, applies mask alpha to the target layer, and currently blends the result into the destination in an inline pixel loop.
- Filter renders SourceGraphic and primitive results into intermediate surfaces; its final output is composited separately from ordinary geometry. The source clone enters the target container scope, but that scope is restored before primitive evaluation.
- `temporarySurfaceBudget.allocate` already provides the shared pixel cap and idempotent release closures. The current background scope stack tracks computed values and ownership topology only; it has no backdrop surface.

### Architectural decision

Do not make `blend` itself update backdrop state. It is called while rendering both final visible content and isolated/intermediate content (clip geometry, mask content, filter source and primitive surfaces, opacity layers, patterns). A global side effect there would contaminate backdrop snapshots with non-final pixels and would capture content that has not yet crossed its visible compositing boundary.

Instead, use a container-child compositing boundary when a live `new` backdrop scope exists:

1. Render each child node into a transparent, budgeted foreground surface while the current scope's backdrop snapshot remains unchanged. This preserves the backdrop seen by filters on that child.
2. If child rendering succeeds, composite that completed foreground surface onto the ordinary destination using source-over semantics, then composite the same completed contribution onto the active backdrop snapshot. If rendering fails, do not publish a partial child contribution to the parent's backdrop.
3. Nested `new` containers maintain their own snapshot while their descendants are traversed. Once the nested container has completed and is composited as a child, only its final contribution is added to the enclosing scope.
4. Apply the same boundary to root SVG children. `accumulate` frames reuse the active ancestor snapshot; they do not allocate another one.
5. Refactor the inline Mask final blend and the opacity/viewport/ClipPath/Filter final compositors to share a well-defined source-over surface primitive where practical, but never feed intermediate surfaces to the backdrop updater.

### Constraints and follow-up

- The per-child foreground surface is allocated only when a valid backdrop snapshot is active; the no-background rendering path remains unchanged.
- New-scope snapshot allocation and child foreground allocations must use `temporarySurfaceBudget`; allocation failure must abort before partially publishing the child.
- Snapshot bounds and `enable-background` region clipping require a separate coordinate-space design before C2; retain the parsed region in user space and do not approximate it with untransformed device bounds.
- Filter evaluation needs an explicit immutable snapshot handle captured before target source rendering and retained through primitive evaluation. It must not query a mutable current traversal frame after the source clone unwinds.
- The architecture is intentionally staged: C1 records the boundary design; C2 implements ownership and prior-sibling accumulation with pixel tests; C3 integrates all isolated final compositors; C4 enables filter input lookup.

### C1 status

C1 source-path audit and compositing-boundary decision are complete. Added `compositeSurfaceOver` as the shared source-over operation for completed foreground surfaces and routed group-opacity compositing through it without changing its pixel math. Added focused tests for partial opacity, transparent no-op, and offset surface bounds. ClipPath, Mask, nested viewport, and Filter retain their specialized final-compositing paths for C3 integration. No backdrop surface is allocated and no filter input support changed. C2 implementation is the next task.
### C2 implementation progress — surface ownership foundation

- Added lazy `temporarySurfaceBudget.ensureBackgroundSurface` allocation for a valid active `new` frame. The surface is transparent, allocated through the shared pixel budget, and owned/released by that exact frame.
- Scope restoration now releases a surface owned by the frame before restoring its parent. Accumulate frames continue to share the nearest ancestor surface without taking ownership.
- Added `accumulateBackgroundSurface` to composite a completed contribution into the nearest active `new` owner. It uses the shared source-over helper and does not allocate or alias surfaces.
- Added tests for transparent initialization, budget accounting, owner cleanup, accumulate-frame sharing, actual pixel accumulation, and invalid-region non-allocation.
- This is the ownership primitive only: renderer child traversal is not wired to allocate/capture snapshots yet. Region-to-device clipping and per-child final-composition publication remain required before C2 can be considered complete.
### C2 implementation progress — transactional child capture

- Root SVG and container child loops now route through `renderNodeWithBackgroundCapture`.
- When the nearest active `new` scope has no explicit region, each child is rendered into a budgeted transparent foreground layer. Only after successful rendering is that completed layer composited into the visible destination and the scope's backdrop surface.
- Failed child rendering discards its partial foreground layer, so it cannot publish partial pixels to either destination or backdrop.
- Added capture-owner tracking to prevent nested ordinary/accumulate containers from publishing the same descendants multiple times. A nested regionless `new` scope captures its own children independently; its final completed contribution is then published once to its ancestor.
- Added renderer-helper pixel tests for sibling painter's order, visible/backdrop agreement, failed-child atomicity, and nested `new` publication.
- Explicit-region scopes are intentionally not captured yet. User-space region to device-space mapping, transformed bounds, and clipping must be implemented before region-bearing scopes can allocate/use backdrop snapshots. Specialized ClipPath/Mask/Filter final compositors also still require C3 integration.

### C2 remaining

1. Implement transformed region mapping and clipping, including invalid/empty region behavior.
2. Verify allocation-failure and error cleanup through actual renderer traversal.
3. Integrate and test the final contribution semantics of nested viewport, ClipPath, Mask, Filter, and other isolated render paths.
4. Run focused and full Go suites in a complete checkout before declaring the phase accepted.


### C2 completion review (2026-12-15)

- The child-capture boundary now handles both regionless and region-bearing `enable-background:new` owners. Region-bearing owners use the configured transformed device-space region to clip only the backdrop contribution; visible child painting remains unchanged.
- Region configuration includes nested SVG viewBox mapping, transformed-corner validation, destination clipping, and inverse-mapped pixel-center membership. Existing tests cover rotation, shear, overflow, clipping, and nested viewBox behavior.
- Transactional child publication, nested owner isolation, allocation rollback, and painter-order behavior have focused regressions. C2 implementation is considered complete; formal acceptance still requires local Go execution and reference-renderer comparison.

### C3 implementation progress — isolated compositor capture (2026-12-15)

- Added end-to-end regressions proving the parent backdrop receives only the final visible contribution from ClipPath, Mask, and nested SVG viewport clipping.
- Each fixture paints a clipped/masked blue sibling, then applies `feBlend` with `BackgroundImage` to a lime sibling. Pixels inside the isolated contribution must blend to black; pixels outside must remain lime, proving that intermediate geometry or unclipped source pixels do not leak into the backdrop.
- The existing child-capture boundary wraps the complete `renderNode` operation, so specialized ClipPath/Mask/viewport compositors publish only after they finish. The new tests lock this behavior at the renderer boundary.
- Added further C3 pixel regressions for final Filter output, `<use>` instance output, and Pattern-painted output. Together with the ClipPath/Mask/nested-viewport fixtures, these assert that the backdrop sees completed visible contributions rather than intermediate source or geometry surfaces.
- Group-opacity boundary coverage already exists in the background alpha regression suite: child opacity is included in the ancestor backdrop, while the `new` container's own opacity is applied only to its visible completed result.
- Added a nested-`new` alpha-sensitive regression: a half-transparent inner contribution is followed by a `BackgroundAlpha` consumer in the ancestor. The expected final alpha distinguishes a single publication from accidental duplicate publication.
- Added a chained-filter regression in which `feComposite` first consumes `BackgroundAlpha`, then `feBlend` consumes `BackgroundImage` and the named intermediate result.
- Added a filter-reference rollback regression that deliberately fails primitive validation, invokes the same filter again, and asserts the second attempt reports the original validation error rather than a stale cyclic-reference error. Both attempts must leave `filterStack` empty.
- Added a nested `enable-background:new` regression where an inner filter reads `BackgroundAlpha` inherited from a half-transparent ancestor backdrop. The expected final red/blue composite checks that the nested scope preserves ancestor alpha rather than starting from an empty alpha surface. This checks both backdrop inputs remain available across consecutive primitives in one filter.
- Added a combined compositor regression applying Filter, Mask, and ClipPath to the same painted element. The mask admits the first two columns while the clip admits the first three; the following sibling consumes `BackgroundImage` and verifies that only the intersection is published, with no leakage into either excluded region.
- Added a nested group-filter `BackgroundAlpha` regression: a filtered child group masks its source with the active ancestor backdrop alpha, exercising the alpha-only input through the isolated container compositor.
- Added a nested group-filter integration regression: the group's filter reads `BackgroundImage`, combines it with an intermediate `feFlood` result, and the ancestor then consumes the group's completed output through its own `BackgroundImage`. This covers a filter attached to an isolated container rather than only a primitive graphics element.
- Added transactional failure regressions at two levels: a failed primitive capture must leave both the visible destination and backdrop unchanged, release its temporary layer, and restore the capture-owner pointer; a failure inside a nested opacity-isolated `enable-background:new` group must additionally restore the outer scope and release the nested backdrop surface.
- These tests target the existing deferred cleanup boundaries in `renderNodeWithBackgroundCapture` and `pushBackgroundScope`. They are authored but not runtime-verified.
- Remaining C3 work: add transformed-viewport and nested-filter interaction cases where a concrete gap is identified, then perform full local test execution and normative/reference-renderer comparison. Do not expand BackgroundImage/BackgroundAlpha support beyond the current SVG 1.1 compatibility scope.

- Added a background-scope release regression: allocate a child backdrop, restore its scope, and verify the parent pointer is reinstated, the child surface is cleared, and temporary-pixel accounting returns to zero. Calling the restore closure a second time must remain harmless.


### Nested SVG viewport + BackgroundAlpha filter regression (2026-12-15)

- Added `background_nested_svg_filter_test.go` to exercise a nested `svg` viewport that owns its own `enable-background:new` scope, captures a half-transparent prior sibling, and feeds that snapshot to an inner `BackgroundAlpha` filter.
- A following ancestor-level filter consumes the completed nested SVG contribution through the ancestor `BackgroundAlpha` input. The pixel assertion checks the expected alpha after both compositing boundaries; a second assertion checks that pixels outside the nested viewport remain transparent.
- This closes a concrete integration gap between nested SVG viewport clipping, nested background-scope ownership, and filter evaluation across both inner and ancestor scopes. The test is committed but has not been executed; its expected alpha must be confirmed with the local Go suite and an independent renderer.
- Remaining C3 work: extend this interaction to explicit transformed nested viewports (non-zero origin plus scale/rotation or shear), verify region-bearing nested `enable-background:new` scopes, and audit repeated nested filter evaluation for stable snapshot identity and budget release. Then run focused background/filter/viewport tests, `go test ./...`, and `go vet ./...`, followed by normative SVG 1.1 and independent-renderer comparison.


### Transformed nested SVG viewport backdrop regression (2026-12-15)

- Added `background_transformed_nested_svg_viewport_test.go` for a nested SVG viewport with a non-zero origin and an explicit translation transform. Its overflowing child paints beyond the viewport, while a following ancestor filter reads `BackgroundImage`.
- The fixture checks pixels inside the translated viewport (where the blue backdrop must affect the lime observer) and on all four excluded sides (where lime must remain unchanged). This specifically exercises publication of the final transformed viewport contribution, not merely the standalone viewport clip helper.
- The regression is committed but not runtime-verified. Confirm transform composition and pixel expectations with focused Go tests before relying on it as normative coverage.
- Next: combine transformed nested viewports with explicit `enable-background:new x y width height` regions and `BackgroundAlpha`, then add repeated nested-filter evaluation checks for stable snapshot contents and temporary-surface budget restoration.


### Transformed nested SVG explicit background-region regression (2026-12-15)

- Added `background_transformed_nested_svg_region_test.go` to combine a non-zero nested viewport origin, a translation transform, an explicit `enable-background:new 0 0 1 2` region, and a subsequent `BackgroundImage` blend.
- The expected backdrop region maps to a single device-space column. Assertions distinguish pixels inside the mapped region from pixels inside the viewport but outside the region, and from pixels outside the viewport. This checks that the scope's transformed region constrains filter backdrop access without changing ordinary source painting.
- The regression is committed but not runtime-verified. Validate region mapping, filter output, and exact pixel expectations using focused Go tests and an independent renderer.
- Remaining C3 work: add `BackgroundAlpha` coverage for the same transformed explicit region, test repeated nested-filter snapshot stability and temporary-surface budget restoration, then complete focused/full validation and normative comparison.


### Transformed nested SVG BackgroundAlpha region regression (2026-12-15)

- Added `background_transformed_nested_svg_alpha_test.go` to combine a non-zero nested viewport origin, translation, explicit `enable-background:new 0 0 1 2`, and an `feComposite` that consumes `BackgroundAlpha`.
- The first sibling contributes half alpha. Assertions check that the transformed one-unit region exposes that alpha (expected output alpha 192), while pixels inside the viewport but outside the explicit background region and pixels outside the viewport remain transparent to the filter input.
- Added `background_alpha_snapshot_lifecycle_test.go` to materialize the same frame's alpha input twice, with the first temporary surface released before the second evaluation. It checks byte-for-byte stable alpha content, source backdrop immutability, and budget returning to zero after each release.
- Both regressions are committed but not runtime-verified. Their exact pixel expectations and lifecycle assertions require focused Go test execution.
- Remaining C3 work: verify repeated nested Filter graph evaluation (not only repeated alpha-input materialization), add rotation/shear interactions, then run focused and full validation plus normative SVG 1.1 comparison.


### Rotated and sheared background-region filter regressions (2026-12-15)

- Added `background_rotated_sheared_region_test.go` with end-to-end filter fixtures for a 90-degree affine rotation and a shear transform.
- The rotation fixture checks that `BackgroundImage` is visible only within the transformed explicit region. The shear fixture additionally checks a pixel inside the region's axis-aligned bounding box but outside its actual parallelogram, ensuring inverse mapping—not only bounding-box clipping—controls access.
- The regressions are committed but not runtime-verified. Confirm exact raster sample expectations with focused Go tests before treating them as passing.
- Remaining C3 work: exercise repeated BackgroundAlpha references within one filter graph and confirm temporary input reuse/cleanup; then complete broader transform combinations, full validation, and normative comparison.


### Repeated BackgroundAlpha filter-graph input reuse (2026-12-15)

- Updated the filter input resolver to lazily materialize one `BackgroundAlpha` surface per `applySVGFilter` invocation and reuse it for subsequent primitive lookups. The allocation remains registered in the invocation's release list, so the derived surface is released with the other filter temporaries.
- Added `background_alpha_filter_graph_test.go` with two sequential `feComposite` primitives that both consume `BackgroundAlpha`, checking that both stages observe the same half-alpha backdrop semantics.
- The code and regression are committed but not runtime-verified. Focused tests must confirm the expected composited alpha and that no filter error path retains the cached allocation.


### BackgroundAlpha cache budget and failure-lifecycle verification (2026-12-15)

- Added `background_alpha_filter_budget_reuse_test.go`. It executes two sequential `feComposite` primitives that both read `BackgroundAlpha` under a deliberately tight temporary-pixel budget sized for two primitive outputs plus only one alpha snapshot. This distinguishes per-filter reuse from rematerializing alpha for every primitive.
- The test also checks that all temporary reservations return to the pre-filter baseline after successful evaluation and checks the expected twice-masked alpha.
- Existing generic filter failure/retry coverage verifies cleanup of primitive allocations and the filter recursion stack. BackgroundAlpha-specific budget-exhaustion after cache creation remains a separate follow-up if a deterministic primitive failure point can be introduced without coupling the test to implementation details.
- The new budget-constrained test is committed but not runtime-verified.


### Composed nested-viewport affine region mapping (2026-12-15)

- Added `background_composed_rotation_shear_region_test.go` to exercise one composed affine mapping containing rotation, shear, and translation rather than testing each transform in isolation.
- The test checks inverse-mapped pixel-center membership and explicitly rejects samples that fall within the transformed axis-aligned bounds but outside the actual parallelogram.
- This is a focused mapping regression, not a full nested-SVG raster integration fixture. Runtime verification remains pending.


### BackgroundAlpha failure-path cleanup (2026-12-15)

- Added `background_alpha_failure_cleanup_test.go`. The first primitive materializes the cached BackgroundAlpha surface and completes; a later primitive then fails because the temporary-pixel budget is exhausted.
- The test asserts that the cached alpha snapshot, completed primitive output, source surface, and filter recursion entry are all cleaned up, restoring the exact pre-filter budget baseline.
- It then retries the same filter reference with the failing primitive removed, verifying the budget reservation and recursion state remain reusable.
- This is a committed regression test; runtime verification remains pending.


### Composed affine Nested SVG integration (2026-12-15)

- Added `background_composed_affine_nested_svg_integration_test.go` to exercise the real renderer path with a Nested SVG viewport, a composed rotation/shear/translation matrix, an explicit `enable-background:new` region, and a subsequent `BackgroundImage` filter.
- The fixture probes one pixel inside the transformed parallelogram and two pixels that remain inside the transformed viewport but fall outside the explicit backdrop region. This joins the previously separate matrix-membership and nested-viewport tests at the rendering/compositing boundary.
- The regression is authored and committed; runtime verification and reference-renderer comparison remain outstanding.


### Composed affine Nested SVG BackgroundAlpha integration (2026-12-15)

- Added `background_composed_affine_nested_svg_alpha_integration_test.go` as the alpha-channel counterpart to the composed-affine BackgroundImage integration fixture.
- The test uses the same rotation/shear/translation matrix and explicit 2x2 backdrop region. It checks that the half-alpha prior sibling masks the target only at an interior sample, while samples inside the viewport but outside the explicit region remain transparent to BackgroundAlpha.
- Both composed-affine integration tests are authored and committed. Runtime execution and reference-renderer comparison are still required.


### Sequential filtered-sibling backdrop snapshot regression (2026-12-15)

- Added `background_sequential_filtered_siblings_snapshot_test.go` with two adjacent filtered siblings in one active `enable-background:new` scope.
- The first filter consumes the original half-alpha backdrop. Its final composited contribution must then be visible to the second sibling's `BackgroundAlpha` lookup. The expected final alpha (~220) distinguishes a refreshed painter-order snapshot from incorrectly reusing the earlier ~128-alpha backdrop.
- This covers snapshot progression between separate filter invocations. It does not yet exercise recursive Filter evaluation through `feImage`; that remains a separate nested-call case. Runtime execution and reference-renderer comparison remain pending.


### Nested feImage Filter caller-snapshot isolation regression (2026-12-15)

- Added `background_nested_feimage_filter_snapshot_test.go`. An outer Filter evaluates an internal-fragment `feImage` whose referenced element has its own Filter; both nested and outer filters read `BackgroundAlpha`.
- The referenced element is rendered into the `feImage` intermediate surface. Its filtered contribution must remain isolated and must not mutate/publish into the caller's active backdrop snapshot. The outer Filter's later BackgroundAlpha composite therefore still observes only the original half-alpha preceding sibling.
- Together with the sequential filtered-sibling regression, this distinguishes correct painter-order updates at actual sibling compositing boundaries from accidental mutation by an isolated nested Filter evaluation. Both tests are authored/committed; runtime execution and reference-renderer comparison remain pending.


### BackgroundAlpha named-result subregion propagation (2026-12-15)

- Added `background_alpha_named_result_subregion_test.go`. The first primitive consumes `BackgroundAlpha` and stores a named result in an explicit 2x2 primitive subregion; the following primitive consumes that named result.
- The fixture checks that the named result remains constrained to its producing primitive's subregion: the interior is composited over the half-alpha backdrop, while samples outside the subregion preserve the backdrop unchanged.
- Added an evidence-oriented SVG 1.1 acceptance matrix to `docs/ENABLE_BACKGROUND_ACCEPTANCE.md`; it distinguishes source-level fixtures from executed validation and independent-renderer parity.
- Runtime execution and reference-renderer comparison remain pending.


### Fractional region pixel-center edge semantics (2026-12-15)

- Added `background_region_pixel_center_boundary_test.go` for a fractional user-space region whose left and right boundaries pass exactly through pixel centers.
- The test codifies the current half-open region rule: left/top edges are inclusive and right/bottom edges are exclusive. It also checks a row immediately outside the region.
- This is source-level boundary evidence only; exact parity with an independent renderer and runtime execution remain open.


### C3 next increment — composed-affine fractional region boundary integration (2026-12-15)

- Add one end-to-end nested-SVG fixture that combines rotation, shear, and translation in a single affine matrix with a fractional explicit `enable-background:new x y width height` region.
- Drive the region through `BackgroundAlpha` at the real Filter compositing boundary. Choose device pixel centers that inverse-map exactly to each user-space edge so the fixture distinguishes inclusive left/top edges from exclusive right/bottom edges after the composed transform.
- Assert both the alpha-masked interior contribution and the unchanged prior-sibling backdrop outside the region. Keep the viewport larger than the explicit region so region clipping is independently observable.
- This is source-level acceptance coverage only until focused Go tests, the full suite, `go vet`, and an independent SVG renderer comparison are actually run. It does not close C3 or Phase C.


### C3 follow-up — shared BackgroundImage / BackgroundAlpha edge parity (2026-12-15)

- Add a paired composed-affine nested-SVG integration case that consumes both `BackgroundAlpha` and `BackgroundImage` in one Filter graph under the same fractional explicit background region.
- Reuse pixel centers that land on the inclusive and exclusive edges after inverse mapping. Check both alpha gating and backdrop color contribution so the two inputs cannot silently disagree about region membership.
- Keep this as a regression-only increment unless the test exposes a concrete implementation defect. Runtime execution and independent-renderer comparison remain acceptance gates.


### C3 next increment — BackgroundAlpha with post-filter clip composition (2026-12-15)

- Add an SVG-level integration fixture where a filtered sibling consumes `BackgroundAlpha` inside an explicit `enable-background:new` region and also has a `clipPath` applied to its final filtered output.
- Sample four distinct classes: inside both the background region and clip; inside the background region but outside the clip; inside the clip but outside the background region; and outside both. This separates backdrop-input region membership from post-filter clip coverage.
- Assert the earlier sibling backdrop remains visible wherever the filtered contribution is excluded. Keep this as a rendering/compositing regression, not a claim about independent-renderer parity. Runtime execution remains an acceptance gate.


### C3 next increment — BackgroundAlpha region with post-filter alpha Mask (2026-12-15)

- Add an SVG-level fixture in which a filtered sibling reads `BackgroundAlpha` from an explicit `enable-background:new` region and the same filtered output is restricted by an alpha Mask using `maskUnits="userSpaceOnUse"`.
- Sample the intersection, the background-only area excluded by the mask, the mask-only area outside the background region, and the area outside both. The three excluded classes must retain the preceding sibling backdrop.
- Keep the mask geometry independent of the background region so the fixture detects accidental coupling or incorrect ordering. This is source-level integration coverage until focused Go tests and reference-renderer parity are run.


### C3 next increment — BackgroundImage with post-filter alpha Mask (2026-12-15)

- Add an SVG-level integration fixture where a Filter uses `BackgroundImage` as a blend input inside an explicit `enable-background:new` region, while an independent user-space alpha Mask restricts the final filtered output.
- Assert the blended contribution only in the intersection. Check the background-only, mask-only, and outside-both samples retain the prior sibling backdrop, including its color and alpha rather than alpha alone.
- This complements the BackgroundAlpha/Mask fixture by exercising the full-color backdrop surface. Runtime execution and independent-renderer parity remain acceptance gates.


### C3 next increment — combined BackgroundAlpha / BackgroundImage with Mask and ClipPath (2026-12-15)

- Add one SVG-level fixture whose Filter graph consumes both BackgroundAlpha and BackgroundImage, while independent user-space alpha Mask and ClipPath geometries constrain the final output.
- Arrange the explicit background region, Mask, and ClipPath with distinct boundaries so samples distinguish the four-way intersection and each singly/doubly excluded region. Verify excluded samples retain the preceding sibling's original color and alpha.
- This closes a composition-coverage gap across the existing pairwise tests, but remains source-level evidence until focused Go execution and independent-renderer comparison are completed.


### C3 next increment — nested SVG Mask evaluation must isolate ancestor Background snapshots (2026-12-15)

- Add an SVG-level regression where a nested SVG establishes its own `enable-background:new` scope, renders a masked child, and is followed by an ancestor-scope Filter that consumes `BackgroundAlpha`.
- Verify the ancestor observes only the completed nested SVG's masked composited contribution: mask-definition painting and the nested scope's temporary backdrop must not leak into or replace the caller's snapshot.
- Sample both the visible masked area and the nested viewport area excluded by the Mask, checking the ancestor Filter receives the expected alpha in each. This extends the existing low-level mask-clone scope-restoration test with end-to-end nested-SVG snapshot evidence. Runtime execution remains an acceptance gate.


### C3 next increment — three-stage sibling Filters must consume refreshed BackgroundAlpha and BackgroundImage (2026-12-15)

- Add an SVG-level three-sibling chain under one `enable-background:new` scope: the first Filter consumes `BackgroundAlpha`, the second distinct Filter consumes `BackgroundImage`, and the third Filter consumes `BackgroundAlpha` again.
- Each filtered sibling must publish its completed composited result before the next sibling captures its backdrop. Assert the final accumulated alpha so a stale snapshot at either transition produces a distinguishable result.
- Keep the Filter primitives and source opacities simple and deterministic. This extends existing two-stage sequential coverage to alternating inputs across three updates; runtime execution remains an acceptance gate.


### C3 next increment — nested SVG Filter output refreshes both ancestor Background inputs (2026-12-15)

- Add a paired SVG-level fixture with a nested SVG that owns an `enable-background:new` scope and an inner Filter reading BackgroundAlpha. A later Filter in the ancestor scope consumes both BackgroundAlpha and BackgroundImage.
- Compare the nested-filtered case with a control where the inner Filter is absent. The ancestor result must change only because the nested SVG's completed output is published to the parent; the inner Filter's private backdrop must not replace or contaminate the ancestor snapshot.
- Assert representative pixels inside and outside the nested viewport and verify the ancestor's two background inputs produce a stable combined result. Runtime execution remains an acceptance gate.


### C3 next increment — Mask and ClipPath clone failures restore nested Background scopes for retry (2026-12-15)

- Add focused render-node regressions for targets that combine `enable-background="new"` with Mask or ClipPath evaluation.
- Force temporary-surface allocation failure after the target's cloned background scope is entered. Require the original ancestor Background context and pixel-budget baseline to be restored despite the error.
- Retry the same target with an available budget and verify rendering succeeds and the ancestor scope remains active. This complements the existing successful-path clone restoration tests and nested Filter/feImage failure cleanup coverage. Runtime execution remains an acceptance gate.


### C3 next increment — chained Filter + Mask + ClipPath failure unwinds every render scope for retry (2026-12-15)

- Add a render-node regression whose target combines a Filter, alpha Mask, ClipPath, and `enable-background="new"`. Exercise the actual wrapper order so ClipPath and Mask temporary layers are active before the nested Filter reports an unsupported primitive.
- After the injected Filter error, assert the original Background context, temporary-pixel baseline, clip recursion map, mask recursion map, and Filter reference stack are all restored. Repair the Filter primitive and retry the same target with the same maps and budget; require visible output and no retained reservations or recursion markers.
- This complements the isolated Mask/ClipPath allocation-failure checks by covering cross-effect unwinding after several nested surfaces have been acquired. Runtime execution remains an acceptance gate.

### C3 next increment — nested feImage + feMerge failure cleanup and retry (2026-12-15)

- Extend the current nested-fragment `feImage` / `feMerge` coverage with an error-path fixture. The outer Filter must first materialize a named nested-image result whose referenced element evaluates an inner Filter that consumes `BackgroundAlpha`; the outer merge must then combine that named result with `BackgroundImage` in a deterministic order.
- Trigger a later unsupported primitive after the nested image and merge temporaries have been created. Assert that the failure releases every temporary-pixel reservation and restores the caller's Background context plus Filter, Mask, ClipPath, and feImage recursion state that is active in the fixture.
- Repair the failing primitive and retry the same render with the same node graph, references, recursion maps, and budget. Require visible merged output and zero retained reservations or recursion markers.
- Keep the fixture focused on lifecycle semantics; do not infer independent-renderer parity from source-level assertions. Focused/full Go execution, `go vet`, and SVG 1.1 reference-renderer comparison remain acceptance gates.

### C3 nested feImage + feMerge failure cleanup and retry (2026-12-15)

- Added `background_feMerge_nested_feimage_failure_retry_test.go`. The outer Filter materializes a named internal-fragment feImage result; the referenced element runs an inner Filter that consumes BackgroundAlpha. The outer Filter then merges the named image with BackgroundImage before an injected unsupported primitive fails.
- The regression checks that the failure restores the caller's Background context, temporary-pixel accounting, and Filter/feImage/ClipPath recursion maps. It removes only the injected failing primitive and retries with the same node graph, references, maps, and budget, requiring visible output and clean state afterward.
- This is committed source-level regression coverage. Go execution and independent SVG 1.1 renderer comparison remain pending; it does not close C3 or Phase C.

### C3 next increment — nested feImage feMerge primitive-subregion propagation (2026-12-15)

- Add an SVG-level integration fixture where an outer Filter renders an internal-fragment feImage target whose own Filter consumes BackgroundAlpha, then merges the named nested-image result with BackgroundImage.
- Give the feMerge primitive an explicit user-space subregion smaller than the filter and viewport. Assert that the merged nested contribution appears inside the subregion while pixels outside it retain the prior sibling backdrop, proving nested-image and background inputs share the same primitive-region clipping semantics.
- Keep this as a rendering regression only. Focused/full Go execution and independent SVG 1.1 renderer comparison remain required before acceptance.

### C3 nested feImage feMerge primitive-subregion propagation (2026-12-15)

- Added `background_feMerge_nested_feimage_subregion_test.go`. The nested target runs an inner BackgroundAlpha Filter; the outer Filter merges its named feImage result with BackgroundImage inside an explicit 2x2 user-space primitive subregion of a 4x4 filter/viewport.
- Pixel assertions require the nested lime contribution inside the merge subregion and the original red sibling backdrop at representative pixels outside it. This is source-level integration evidence only; Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 BackgroundAlpha region with independent post-filter alpha Mask (2026-12-15)

- Added `background_alpha_region_mask_intersection_test.go`. A half-alpha red sibling is captured by a 2x2 `enable-background="new"` region; a later full-viewport blue sibling consumes BackgroundAlpha and is independently restricted by a user-space alpha Mask covering the adjacent 2x2 region.
- The fixture samples the four spatial classes: region-only, region/Mask intersection, Mask-only, and outside both. Only the intersection may add the filtered blue contribution; all excluded classes must preserve the preceding half-alpha red pixel including color and alpha.
- This is source-level SVG integration coverage. Focused/full Go execution and independent SVG 1.1 renderer parity remain pending.

### C3 BackgroundImage region with independent post-filter alpha Mask (2026-12-15)

- Added `background_image_region_mask_intersection_test.go`. A half-alpha red sibling is captured by a 2x2 `enable-background="new"` region; a later blue sibling uses BackgroundImage in a multiply blend. The Filter output region matches the capture region, while an independent user-space alpha Mask covers the adjacent 2x2 area.
- The fixture samples region-only, intersection, Mask-only, and outside-both areas. Only the overlap may receive the filtered contribution; excluded samples must preserve the prior red backdrop's color and alpha.
- This is source-level coverage; focused/full Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 three-stage sibling Filter BackgroundAlpha refresh (2026-12-15)

- Added `background_three_stage_refreshed_alpha_filters_test.go`. Three distinct sibling Filters each use `feComposite` with `in2="BackgroundAlpha"` under one `enable-background="new"` scope, following an initial half-alpha red sibling.
- The expected accumulated alpha progresses approximately 128 → 192 → 240 → 255. The final pixel must reach at least 253, detecting stale backdrop snapshots between any of the three filtered siblings.
- This is source-level SVG integration coverage. Focused/full Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 three-stage alternating BackgroundAlpha / BackgroundImage refresh (2026-12-15)

- Added `background_three_stage_alternating_alpha_image_filters_test.go`. Three distinct sibling Filters alternate BackgroundAlpha composite → BackgroundImage multiply blend → BackgroundAlpha composite under one new background scope.
- The final alpha must reach at least 253 after the sequence. This checks that the second Filter receives the completed first-stage backdrop as BackgroundImage and that the third Filter observes the composited second-stage result as BackgroundAlpha.
- Source-level integration coverage only; focused/full Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 combined BackgroundAlpha + BackgroundImage + Mask + ClipPath intersection (2026-12-15)

- Added `background_alpha_image_mask_clip_intersection_test.go`. One Filter first blends SourceGraphic with BackgroundImage, then composites that named intermediate against BackgroundAlpha. The filtered sibling is independently constrained by a user-space alpha Mask and ClipPath; the enable-background capture and Filter output region provide a fourth spatial constraint.
- The fixture samples the full 8x8 surface. Only the common intersection of the background/filter region, Mask, and ClipPath may receive the filtered contribution; all other pixels must preserve the original half-alpha red sibling. Both Background input channels are consumed in the same Filter graph.
- Source-level integration coverage only. Focused/full Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 next increment — nested SVG Mask background snapshot isolation

- Add a nested SVG integration fixture in which a parent `enable-background="new"` scope paints a backdrop, then a nested SVG subtree applies a Mask whose content includes an element filtered through BackgroundAlpha or BackgroundImage.
- Verify that the nested Mask's offscreen rendering sees the intended nested/parent background snapshot without leaking its temporary pixels or replacing the parent's snapshot for a later sibling Filter. Sample pixels inside and outside the nested viewport/Mask intersection.
- Add a failure-and-retry variant if the existing Mask renderer exposes a deterministic unsupported primitive injection point; verify Background context and temporary-surface accounting are restored. Runtime Go tests and independent SVG 1.1 reference-renderer comparison remain acceptance gates.

### C3 nested SVG Mask content consuming BackgroundAlpha / BackgroundImage (2026-12-15)

- Added `background_nested_svg_mask_background_alpha_filter_test.go` and `background_nested_svg_mask_background_image_filter_test.go`. Each fixture paints a half-alpha parent backdrop, renders a nested SVG viewport whose content is masked, and optionally applies a Filter to the Mask's own content. The Mask-content Filter consumes BackgroundAlpha in one case and BackgroundImage in the other.
- Each test compares the nested viewport with and without the Mask-content Filter. Pixels inside the nested viewport must reflect the changed Mask coverage, while pixels outside it must remain identical. A later ancestor sibling Filter consumes BackgroundAlpha, exercising publication of the completed nested SVG contribution without publishing the Mask's temporary content surface.
- The fixtures provide source-level integration coverage for both background input channels during Mask evaluation. Focused/full Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending; expected pixel behavior has not yet been runtime-validated.

### C3 Mask-content BackgroundAlpha Filter failure and retry cleanup (2026-12-15)

- Added `background_mask_content_filter_failure_retry_test.go`. A Mask child Filter first consumes BackgroundAlpha through `feComposite`, then encounters an injected unsupported primitive. The test requires the failure to restore the caller's Background context, temporary-surface pixel budget, Mask recursion stack, Filter recursion stack, and reference stacks.
- The test removes only the injected failing primitive and retries the same target, Mask, Filter graph, recursion maps, and budget. The retry must succeed, leave all temporary accounting and recursion state clean, and produce visible output.
- This is source-level failure/retry coverage; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 Mask-content combined BackgroundAlpha + BackgroundImage failure/retry (2026-12-15)

- Added `background_mask_content_combined_background_failure_retry_test.go`. The Mask child Filter consumes BackgroundAlpha through `feComposite`, then BackgroundImage through `feBlend`, before an injected unsupported primitive forces failure.
- The test checks restoration of the caller's Background context, temporary pixel accounting, Mask and Filter recursion stacks, and reference stacks. It then removes only the injected fault and retries the same Mask/Filter graph and state, requiring successful visible output and clean resource accounting.
- This extends the earlier single-channel Mask failure/retry test to the combined two-channel Filter graph. Source-level coverage only; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 Mask-content combined Background inputs: temporary-pixel exhaustion and retry (2026-12-15)

- Added `background_mask_content_combined_background_budget_retry_test.go`. The fixture uses a 2x2 target and a Mask child Filter that consumes BackgroundAlpha through `feComposite` and BackgroundImage through `feBlend`.
- The temporary-pixel baseline leaves capacity for exactly the two full-destination surfaces allocated by Mask evaluation. The next temporary allocation, made while entering the Mask child's Filter, must fail with `ErrTemporaryPixelLimit`; the test checks the caller's Background context, pixel accounting, and Mask/Filter/reference stacks.
- After restoring capacity, the same target, Mask, Filter graph, recursion maps, and budget are retried. The test requires successful visible output and zero outstanding temporary pixels. This is source-level coverage; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 combined Filter + Mask + ClipPath failure/retry scope cleanup (2026-12-15)

- Added `background_combined_filter_mask_clip_failure_retry_test.go`. A target is wrapped by both a user-space ClipPath and an alpha Mask; its Filter consumes BackgroundAlpha through `feComposite`, then BackgroundImage through `feBlend`, before an injected unsupported primitive interrupts rendering.
- The failure assertions cover the original Background context, temporary-surface pixel accounting, Mask and Filter recursion stacks, and use/ClipPath reference stacks. The test removes only the injected failure and retries the same target and effect graph, requiring visible output and complete cleanup.
- This adds a nested effect-stack failure/retry case complementing the existing successful Mask+ClipPath spatial-intersection test. Source-level coverage only; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 Background Filter budget exhaustion inside nested Mask + ClipPath scopes (2026-12-15)

- Added `background_filter_mask_clip_budget_retry_test.go`. A target combines a BackgroundAlpha-consuming Filter, alpha Mask, and user-space ClipPath. The 1x1 fixture reserves all but three temporary pixels: the ClipPath target layer and the Mask target/content layers consume those three, so the Filter's SourceGraphic allocation is the first allocation that must fail.
- The test requires `ErrTemporaryPixelLimit`, restoration of the caller's Background context, baseline pixel accounting, and cleanup of Mask, Filter, use, and ClipPath recursion state. It releases the reservation and retries the exact same graph, requiring visible output and zero retained temporary pixels.
- This isolates budget failure while both Mask and ClipPath scopes are active, complementing the prior unsupported-primitive unwind/retry case. Source-level coverage only; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 nested Mask + ClipPath + Background Filter budget-failure atomicity (2026-12-15)

- Strengthened `background_filter_mask_clip_budget_retry_test.go` so the deterministic SourceGraphic allocation failure is also required to leave the caller's destination pixel fully transparent.
- This verifies publication atomicity in addition to the existing checks for Background context restoration, temporary-pixel accounting, recursion-stack cleanup, and successful retry. A failed child must not leak a partially rendered target through either isolated wrapper.
- The regression is committed directly to `main`. Runtime Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending; this source-level assertion is not reported as a passing runtime test.


### C3 combined Filter + Mask + ClipPath unsupported-primitive failure atomicity (2026-12-15)

- Strengthened `background_combined_filter_mask_clip_failure_retry_test.go` to inspect every destination pixel after the injected unsupported Filter primitive fails. The destination must remain fully transparent; no partially rendered Filter source or intermediate Mask/ClipPath content may escape.
- The existing retry then removes only the injected primitive and reruns the same graph, preserving the checks for Background context, temporary-pixel accounting, and recursion-stack cleanup.
- Source-level regression committed directly to `main`; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 Mask-content Background Filter failure atomicity (2026-12-15)

- Strengthened three Mask-content regressions: single-channel BackgroundAlpha failure, combined BackgroundAlpha + BackgroundImage failure, and temporary-pixel budget exhaustion while entering the Mask child's Filter.
- Each failure now checks every pixel in the caller's destination remains transparent before the same graph is repaired/retried. This complements existing assertions for caller Background context restoration, temporary-surface accounting, and Mask/Filter/reference-stack cleanup.
- The changes are committed directly to `main`. They remain source-level assertions until focused/full Go execution, `go vet`, and independent SVG 1.1 renderer comparison are performed.


### C3 nested feImage Background Filter failure atomicity (2026-12-15)

- Strengthened the nested feImage failure-cleanup regressions for both BackgroundImage-only and combined BackgroundAlpha + BackgroundImage inputs.
- When the nested Filter exhausts the temporary-surface budget, every pixel in the caller's destination must remain transparent. Existing assertions continue to verify reservation baselines, Background context restoration, Filter recursion cleanup, and feImage reference-stack cleanup before retrying the same graph.
- Source-level checks committed directly to `main`; focused/full Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 multi-level feImage and feMerge nested failure atomicity (2026-12-15)

- Strengthened `background_multilevel_feimage_alpha_failure_cleanup_test.go` to require a fully transparent caller destination when the innermost BackgroundAlpha Filter exhausts the temporary-pixel budget across multiple feImage levels.
- Strengthened `background_feMerge_nested_feimage_failure_retry_test.go` to require the same destination atomicity when an outer feMerge graph fails after evaluating a nested feImage Filter.
- Existing retry and cleanup assertions remain in place for temporary-surface accounting, Background context, Filter recursion, and feImage/reference stacks. These are source-level checks until Go tests, `go vet`, and independent SVG 1.1 renderer comparisons are run.


### C3 nested Filter destination preservation (2026-12-15)

- Strengthened `background_multilevel_feimage_alpha_failure_cleanup_test.go` with a pre-populated destination containing distinct RGBA sentinel pixels. When the innermost nested BackgroundAlpha Filter exhausts the temporary-pixel budget, the caller's existing pixels must remain byte-for-byte unchanged (replacing the earlier transparent-destination-only assertion).
- This distinguishes true transactional failure behavior from the weaker property of leaving a newly allocated transparent destination untouched. The same graph is still retried after removing only the injected failing primitive.
- Source-level regression committed directly to `main`; runtime Go tests and `go vet` remain pending.


### C3 caller backdrop snapshot immutability across nested failure and retry (2026-12-15)

- Extended `background_multilevel_feimage_alpha_failure_cleanup_test.go` to seed the caller's active BackgroundImage surface with four distinct RGBA sentinel pixels.
- The test now checks both the caller destination and the backdrop snapshot byte-for-byte after the injected nested BackgroundAlpha budget failure, then checks the same backdrop pixels again after a successful retry.
- This closes a gap in the prior scope-pointer assertion: retaining the same `backgroundContext` pointer alone did not prove that its captured surface contents were unchanged.
- Runtime Go tests and `go vet` remain pending.


### C3 nested feImage BackgroundImage read isolation (2026-12-15)

- Added `background_nested_feimage_background_image_snapshot_test.go`. A referenced target now exercises an inner `feBlend` that reads `BackgroundImage`, while the outer filter subsequently reads `BackgroundAlpha` from its caller scope.
- The integration test compares the nested-read render against a control render without the inner BackgroundImage read and verifies that the caller's final backdrop alpha remains unchanged. This complements the existing nested BackgroundAlpha isolation case and exercises the color-bearing background input path.
- Runtime Go tests and `go vet` remain pending.


### C3 nested feImage combined BackgroundImage / BackgroundAlpha snapshot isolation (2026-12-15)

- Added `background_nested_feimage_combined_background_inputs_snapshot_test.go`. The referenced element's own Filter consumes BackgroundImage through `feBlend`, then derives its output through BackgroundAlpha using `feComposite`.
- The outer Filter subsequently composites the nested feImage result against its BackgroundAlpha. The nested-read case must produce the expected approximately 160-alpha result, while the control without the inner Filter produces approximately 192; this detects accidental publication of nested Filter output into the caller's backdrop snapshot.
- This complements the separate nested BackgroundImage-only and BackgroundAlpha-only isolation fixtures. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 Mask-content combined-background caller snapshot pixel immutability (2026-12-15)

- Strengthened `background_mask_content_combined_background_failure_retry_test.go` and `background_mask_content_combined_background_budget_retry_test.go` with four distinct RGBA sentinel pixels in the caller-owned BackgroundImage surface.
- Both tests now compare the complete backdrop pixel buffer after the injected unsupported-primitive failure / temporary-pixel-budget failure and again after a successful retry. This supplements the existing Background context pointer, destination atomicity, temporary-pixel accounting, and recursion-stack checks.
- The assertions verify that nested Mask-content Filter evaluation cannot mutate the caller's captured backdrop even when both BackgroundAlpha and BackgroundImage are consumed. Go runtime execution remains pending.


### C3 nested feImage combined-background failure/retry caller snapshot pixel immutability (2026-12-15)

- Strengthened `background_nested_feimage_combined_background_inputs_failure_cleanup_test.go` with four distinct RGBA sentinel pixels in the caller-owned BackgroundImage surface.
- The nested feImage target Filter consumes both BackgroundAlpha and BackgroundImage before a later primitive hits the injected temporary-pixel-budget failure. The test now compares the complete caller backdrop buffer after failure and again after the same graph is retried successfully.
- The caller backdrop is now generated by `buildPatterns` and `renderNode` from a mixed-coordinate contextual Pattern (`patternUnits=userSpaceOnUse`, `patternContentUnits=objectBoundingBox`), rather than manually seeded pixels. The test explicitly closes the Pattern build reservations and contextual cache before entering the nested feImage budget scenario.
- This supplements the existing destination atomicity, temporary-pixel baseline, Filter stack, feImage reference stack, and Background-context pointer assertions. Runtime Go execution remains pending.


### C3 combined Filter + Mask + ClipPath caller snapshot pixel immutability (2026-12-15)

- Strengthened `background_combined_filter_mask_clip_failure_retry_test.go` with four distinct RGBA sentinel pixels in the caller-owned BackgroundImage surface.
- The combined Filter consumes BackgroundAlpha and BackgroundImage while the target is wrapped by both Mask and ClipPath. The test now verifies byte-for-byte backdrop immutability after the injected unsupported-primitive failure and after a successful retry of the same effect graph.
- This extends the existing destination atomicity and scope/resource cleanup checks from context-pointer identity to actual snapshot contents. Runtime Go execution remains pending.


### C3 nested SVG Mask-content combined BackgroundAlpha + BackgroundImage success isolation (2026-12-15)

- Added `background_nested_svg_mask_combined_background_inputs_filter_test.go`. The Mask's offscreen content Filter first consumes BackgroundAlpha with `feComposite`, then consumes BackgroundImage with `feBlend`; the nested SVG is followed by an ancestor Filter that reads BackgroundAlpha.
- The test compares the combined-read Mask render with a control lacking the Mask-content Filter. Pixels inside the nested viewport must reflect the Mask Filter, while pixels outside it must remain identical and retain the alpha derived from the original ancestor backdrop.
- This closes the success-path combination gap between the existing separate BackgroundAlpha and BackgroundImage Mask-content integration tests. Runtime Go execution remains pending.


### C3 transformed <use> instance backdrop publication (2026-12-15)

- Added `background_use_transformed_instance_snapshot_test.go` with `TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`.
- The fixture references a half-transparent rectangle through `<use>`, combines the instance `x` offset with a `transform`, and then consumes the resulting backdrop through `BackgroundAlpha`.
- Exact premultiplied RGBA assertions check the transformed instance footprint and transparent pixels immediately outside it. The alpha value distinguishes one completed instance publication from accidental duplicate publication.
- This extends the earlier opaque, untransformed `<use>` contribution fixture. It remains source-level evidence until focused/full Go execution and independent SVG 1.1 renderer comparison are completed.

### C3 translucent Pattern tile backdrop publication (2026-12-15)

- Added `background_pattern_translucent_contribution_snapshot_test.go` with `TestBackgroundCapturePublishesTranslucentPatternTilesOnce`.
- The Pattern repeats a half-transparent mark in every other tile column. A later Filter consumes BackgroundAlpha and checks the premultiplied result inside each mark and transparent gaps between marks.
- This complements the existing opaque Pattern backdrop fixture by covering tile transparency, repeated sampling, and alpha publication through the actual child-compositing boundary. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 symbol-backed <use> through nested accumulate publication (2026-12-15)

- Added `background_symbol_use_accumulate_snapshot_test.go` with `TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`.
- The fixture instantiates a `symbol` with a non-trivial `viewBox` through `<use>` inside an `enable-background="accumulate"` group nested under a `new` owner. A later Filter reads BackgroundAlpha.
- Pixel assertions check the viewBox-scaled instance footprint and transparent exterior, while the half-alpha result distinguishes a single completed publication from duplicate contribution through the nested accumulate boundary.
- Source-level regression only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 rotated nested-viewBox Pattern backdrop publication (2026-12-15)

- Added `background_rotated_nested_viewport_pattern_snapshot_test.go` with `TestBackgroundCapturePublishesRotatedPatternInNestedViewBox`.
- A rotated 2x4 target maps onto a 4x2 nested viewport; its percentage-based Pattern paint is then observed by a following BackgroundAlpha Filter.
- Interior and exterior pixel assertions check that the rotated Pattern mark is captured at its final transformed location and does not leak outside the painted region.
- Source-level regression only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 translucent Pattern BackgroundImage snapshot (2026-12-15)

- Added `background_pattern_translucent_background_image_snapshot_test.go` with `TestBackgroundImageReadsTranslucentPatternTilesAndGaps`.
- The fixture paints repeated half-transparent Pattern marks, then uses `feComposite` with `in2="BackgroundImage"` and operator `in` to consume the captured backdrop.
- Exact pixel checks cover the resulting premultiplied color/alpha at painted tile columns and transparent gaps. This complements the existing BackgroundAlpha Pattern fixtures by explicitly exercising BackgroundImage.
- Source-level regression only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 sheared nested-viewBox Pattern backdrop publication (2026-12-15)

- Added `background_sheared_nested_viewport_pattern_snapshot_test.go` with `TestBackgroundCapturePublishesShearedPatternInNestedViewBox`.
- The Pattern uses percentage tile geometry in a non-zero-origin nested viewBox; its painted target is sheared while a following Filter consumes BackgroundAlpha.
- Pixel assertions sample well inside the expected sheared Pattern marks and transparent tile gaps, checking that the transformed paint contribution—not an untransformed intermediate—is published to the backdrop.
- Source-level regression only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 nested-viewBox percentage Pattern backdrop publication (2026-12-15)

- Added `background_nested_viewport_pattern_percentage_snapshot_test.go` with `TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`.
- A root-defined user-space Pattern is referenced inside a nested SVG with a non-zero-origin `viewBox`. Its percentage tile width/height resolve against the active nested viewport, and its half-transparent marks are captured by the nested `enable-background="new"` scope.
- A following Filter consumes BackgroundAlpha; exact pixel assertions distinguish repeated painted columns from transparent Pattern tile gaps after viewBox scaling.
- This joins Pattern percentage resolution and C3 backdrop publication in one renderer integration fixture. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 Pattern with combined BackgroundAlpha and BackgroundImage (2026-12-15)

- Added `background_pattern_dual_background_inputs_snapshot_test.go` with `TestPatternBackdropSupportsCombinedBackgroundAlphaAndImageInputs`.
- One Filter graph consumes BackgroundAlpha in an `feComposite`, then consumes BackgroundImage in an `feBlend`, over a repeated half-transparent Pattern with transparent tile gaps.
- Paired single-input control renders ensure the combined result is not equivalent to either control; gap samples ensure no backdrop contribution leaks through transparent Pattern columns.
- These are source-level assertions; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 rotated nested-viewBox Pattern BackgroundImage snapshot (2026-12-15)

- Added `background_rotated_pattern_background_image_snapshot_test.go` with `TestBackgroundImageReadsRotatedPatternInNestedViewBox`.
- The rotated Pattern-painted target is rendered inside a non-zero-origin nested viewBox; a following Filter consumes the final transformed backdrop through BackgroundImage.
- Exact pixel assertions check half-alpha Pattern marks at their rotated destination and transparent exterior samples. This complements the existing rotated BackgroundAlpha fixture with full-color BackgroundImage coverage.
- Source-level assertions only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 sheared nested-viewBox Pattern BackgroundImage snapshot (2026-12-15)

- Added `background_sheared_pattern_background_image_snapshot_test.go` with `TestBackgroundImageReadsShearedPatternInNestedViewBox`.
- A Pattern-painted target is sheared inside a non-zero-origin nested viewBox; a following Filter reads the transformed backdrop through BackgroundImage.
- Exact pixel assertions cover half-alpha marks at their sheared device locations and transparent gaps. This complements the existing sheared BackgroundAlpha fixture.
- Source-level assertions only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 Pattern BackgroundImage with Mask / ClipPath intersection (2026-12-15)

- Added `background_pattern_background_image_mask_clip_intersection_test.go` with `TestPatternBackgroundImageFilterRespectsMaskClipIntersection`.
- A translucent Pattern is painted into the enabled backdrop; a following Filter reads BackgroundImage through `feBlend` and is constrained by independently defined alpha Mask and ClipPath regions.
- The fixture renders a no-Filter baseline and compares the full destination. It requires at least one changed pixel in the shared Mask/ClipPath/filter-region intersection and exact pixel stability everywhere outside it.
- Source-level assertions only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 Pattern dual-input Mask / ClipPath intersection (2026-12-15)

- Added `background_pattern_dual_inputs_mask_clip_intersection_test.go` with `TestPatternCombinedBackgroundInputsRespectMaskClipIntersection`.
- A translucent Pattern backdrop feeds both BackgroundImage (`feBlend`) and BackgroundAlpha (`feComposite`) in one Filter graph. An explicit user-space Filter region, alpha Mask and ClipPath constrain the result.
- The fixture compares filtered output with a no-Filter baseline over the full destination: pixels outside the common Background/Filter/Mask/ClipPath intersection must remain identical, and at least one pixel inside must change.
- Source-level assertions only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 Pattern dual-input temporary-budget failure and retry (2026-12-15)

- Added `background_pattern_dual_inputs_budget_retry_test.go` with `TestPatternDualBackgroundInputsBudgetFailureRestoresScopesForRetry`.
- The fixture now builds a real Pattern definition through `buildPatterns`, paints its translucent mark / transparent tile gap into the backdrop with `renderNode`, and then evaluates a Mask-content Filter that consumes BackgroundAlpha and BackgroundImage together. The Pattern uses mixed `patternUnits="userSpaceOnUse"` and `patternContentUnits="objectBoundingBox"`, so the backdrop path exercises contextual Pattern tile construction and cache ownership before the controlled Filter failure/retry.
- The temporary-pixel budget is positioned so Mask setup succeeds but the nested Filter's SourceGraphic allocation fails. Assertions require destination atomicity, unchanged actual Pattern-painted backdrop pixels and Background context, restored Mask/Filter/use/ClipPath stacks, and exact reservation rollback.
- The same node graph is retried after capacity recovery; the test requires visible output and zero leaked temporary pixels or recursion state. Pattern construction reservations and the render-scoped contextual Pattern cache are explicitly released before the controlled failure so the test isolates the nested Mask/Filter budget boundary without resetting live cache accounting.
- This closes the previous fixture limitation: the failure/retry case now exercises Pattern tile construction and paint publication rather than seeding a Pattern-equivalent bitmap. Source assertions are committed; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 use / Pattern contribution audit (2026-12-15)

Current explicit renderer-boundary fixtures:
- `background_filter_compositor_test.go`: opaque direct `<use>` instance and opaque Pattern paint contributions.
- `background_use_transformed_instance_snapshot_test.go`: transformed `<use>` with a half-transparent referenced target; exact pixels distinguish single from duplicate backdrop publication.
- `background_pattern_translucent_contribution_snapshot_test.go`: repeated translucent Pattern marks with transparent tile gaps; the following Filter reads the captured alpha.
- `background_pattern_translucent_background_image_snapshot_test.go`: repeated half-alpha Pattern marks and gaps are consumed through the BackgroundImage filter input.
- `background_symbol_use_accumulate_snapshot_test.go`: symbol `viewBox` instantiated through `<use>` inside nested `accumulate` and published once to the outer backdrop.
- `background_nested_viewport_pattern_percentage_snapshot_test.go`: percentage-based Pattern geometry resolved in a non-zero-origin nested viewBox and consumed through BackgroundAlpha.

Coverage boundaries still open:
- The C3 contribution fixtures use local in-document references. External document/resource fetching is not part of the current implementation contract.
- A `<use>` that instantiates a `symbol` with a non-trivial `viewBox` inside a nested `accumulate` group is now covered by `background_symbol_use_accumulate_snapshot_test.go`; runtime and renderer parity remain pending.
- Nested-viewBox percentage Pattern contribution is covered by `background_nested_viewport_pattern_percentage_snapshot_test.go`; the sheared-target combination is now covered by `background_sheared_nested_viewport_pattern_snapshot_test.go`. Both sheared and rotated Pattern-painted targets inside a nested viewport now have dedicated BackgroundAlpha publication fixtures; runtime and independent-renderer parity remain pending.
- These are explicit integration-coverage gaps, not claims that the renderer supports or rejects every corresponding SVG combination.

## C3 integration acceptance matrix (2026-12-15)

This matrix records source-level fixture coverage, not runtime acceptance. A listed fixture is evidence that a regression scenario has been authored; it is not evidence that the test currently passes.

| Boundary / invariant | Current source-level coverage | Acceptance state |
|---|---|---|
| Prior-sibling capture and painter order | `background_alpha_filter_graph_test.go`, `background_three_stage_refreshed_alpha_filters_test.go`, `background_three_stage_alternating_alpha_image_filters_test.go` | Fixtures present; runtime pending |
| BackgroundAlpha and BackgroundImage lookup, shared region/cache | `background_alpha_repeated_lookup_cache_test.go`, `background_alpha_filter_budget_reuse_test.go`, `background_image_region_mask_intersection_test.go`, `background_alpha_region_mask_intersection_test.go` | Fixtures present; runtime pending |
| accumulate publication through group opacity, Mask and ClipPath | `background_accumulate_group_mask_clip_snapshot_test.go` | Fixture present; runtime pending |
| Independent and combined Mask / ClipPath / filter-region intersection | `background_alpha_image_mask_clip_intersection_test.go`, `background_inputs_filter_mask_clip_composition_test.go` | Fixtures present; runtime pending |
| Pattern BackgroundImage with Mask / ClipPath intersection | `background_pattern_background_image_mask_clip_intersection_test.go` (`TestPatternBackgroundImageFilterRespectsMaskClipIntersection`) | Pattern backdrop consumed by Filter; output changes only inside shared Mask/ClipPath/filter-region intersection; runtime pending |
| Pattern dual BackgroundAlpha + BackgroundImage with Mask / ClipPath | `background_pattern_dual_inputs_mask_clip_intersection_test.go` (`TestPatternCombinedBackgroundInputsRespectMaskClipIntersection`) | Both backdrop inputs consumed by one Filter; explicit Filter region, Mask and ClipPath checked against no-Filter baseline; runtime pending |
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage, multi-level feImage and `background_pattern_dual_inputs_budget_retry_test.go` (`TestPatternDualBackgroundInputsBudgetFailureRestoresScopesForRetry`, using a real Pattern-painted backdrop) | Source assertions present; runtime pending |
| Contextual Pattern cache failed-build publication | `pattern_context_cache_test.go` (`TestPatternContextCacheBuildPublishesOnlyCompletedTiles`) | Failed builder's partial pixel must not appear in the retried published tile; runtime pending |
| Contextual Pattern cache panic cleanup/retry | `pattern_context_cache_test.go` (`TestPatternContextCacheBuilderPanicReleasesReservationAndCanRetry`) | Builder panic must release temporary pixels, publish no entry, preserve retryability, and not leak partial pixels into the retry; runtime pending |
| Contextual Pattern cache entry-limit preservation | `pattern_context_cache_test.go` (`TestPatternContextCacheEntryLimitPreservesCompletedTiles`) | At the configured entry ceiling, reject the next tile without evicting or mutating completed tiles, changing pixel accounting, or leaking reservations; runtime pending |
| Contextual Pattern cache pixel-limit preservation | `pattern_context_cache_test.go` (`TestPatternContextCachePixelLimitPreservesCompletedTile`) | At the exact aggregate pixel ceiling, reject an additional allocation while preserving the completed tile, pixel accounting, and reservation ownership; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Translucent Pattern BackgroundImage snapshot | `background_pattern_translucent_background_image_snapshot_test.go` (`TestBackgroundImageReadsTranslucentPatternTilesAndGaps`) | BackgroundImage consumption of half-alpha Pattern marks and transparent gaps; runtime pending |
| Pattern combined BackgroundAlpha + BackgroundImage | `background_pattern_dual_background_inputs_snapshot_test.go` (`TestPatternBackdropSupportsCombinedBackgroundAlphaAndImageInputs`) | Both backdrop inputs consumed in one Filter graph; single-input controls and transparent gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |
| Sheared nested-viewBox Pattern backdrop | `background_sheared_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesShearedPatternInNestedViewBox`) | Sheared target, percentage tile geometry and BackgroundAlpha marks/gaps; runtime pending |
| Sheared nested-viewBox Pattern BackgroundImage | `background_sheared_pattern_background_image_snapshot_test.go` (`TestBackgroundImageReadsShearedPatternInNestedViewBox`) | Full-color BackgroundImage reads at sheared half-alpha marks and transparent gaps; runtime pending |
| Rotated nested-viewBox Pattern backdrop | `background_rotated_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesRotatedPatternInNestedViewBox`) | Rotated target, percentage tile geometry and final-location BackgroundAlpha samples; runtime pending |
| Rotated nested-viewBox Pattern BackgroundImage | `background_rotated_pattern_background_image_snapshot_test.go` (`TestBackgroundImageReadsRotatedPatternInNestedViewBox`) | Full-color BackgroundImage reads at transformed half-alpha marks and transparent exterior; runtime pending |



| Cyclic Pattern paint-server dependency | `pattern_test.go` (`TestPatternPaintServerCycleTerminatesWithoutBlockingIndependentPatterns`) | Mutually dependent Pattern fill references terminate as transparent paint while an unrelated Pattern still renders; runtime pending |
### C3 exit criteria — not yet met

- [x] Source-level integration fixtures exist for the major Filter / Mask / ClipPath / nested SVG / feImage / feMerge boundaries listed above.
- [x] Failure-path fixtures assert destination atomicity and cleanup across several nested effect combinations.
- [x] Caller-owned backdrop pixel immutability is asserted for Mask-content combined-input failure/retry, nested feImage combined-input failure/retry, and combined Filter + Mask + ClipPath failure/retry.
- [x] A successful nested SVG Mask-content case now consumes both BackgroundAlpha and BackgroundImage and checks that its offscreen mask surface does not leak outside the nested viewport.
- [ ] Execute the focused Background/Filter test set in a complete Go checkout; fix any compile or behavioral failures.
- [ ] Execute the full `go test ./...` suite and `go vet ./...`.
- [ ] Compare representative output fixtures against an independent SVG 1.1 renderer, documenting intentional implementation differences.
- [x] Audit and record explicit use/pattern instance contribution coverage and remaining integration gaps.
- [ ] Re-run failure/retry cases under the real runtime to verify temporary pixel accounting and stack restoration.

C3 remains **implementation/source-coverage in progress** until the runtime and independent-renderer criteria are completed. GitHub Actions runner failures are tracked separately and are not treated as a substitute for local Go test results.


### C3 multi-level feImage contextual Pattern backdrop isolation (2026-12-15)

- Updated `background_multilevel_feimage_background_image_snapshot_test.go` and `background_multilevel_feimage_snapshot_isolation_test.go` so the outer sibling backdrop is painted through a mixed-coordinate contextual Pattern (`patternUnits=userSpaceOnUse`, `patternContentUnits=objectBoundingBox`) instead of a directly painted translucent rectangle.
- The existing multi-level feImage BackgroundImage and BackgroundAlpha snapshot comparisons retain their expected alpha outcomes. This now exercises contextual Pattern tile creation in the same integration graph as nested feImage reads, checking that isolated nested renders do not replace or contaminate the outer backdrop snapshot.
- Runtime Go tests, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 contextual Pattern cache-key precision (2026-12-15)

- Added `pattern_context_key_test.go` with one-ULP perturbations for fractional object bounds, target transform, viewport origin/dimensions, and raster scale. Every changed input must produce a distinct key rather than aliasing the base context.
- Added invalid-input cases for missing definition IDs, nil budgets, unusable/non-finite bounds, non-finite transforms or viewport values, and zero/negative/non-finite raster scales.
- This is source-level regression coverage for the exact-bit cache-key contract; runtime Go execution, the full suite, `go vet`, and independent SVG 1.1 renderer parity remain pending under the C3 exit criteria.

### C3 contextual Pattern raster-bound geometry (2026-12-15)

- Added `pattern_context_raster_bounds_test.go` for affine sheared targets where transformed extrema must be computed from all four object-bound corners.
- Added outward integer rounding and clipping coverage, including partially off-canvas geometry.
- Added rejection cases for invalid bounds, non-finite transforms, empty clips, and targets fully outside the active clip.
- These tests exercise source-level geometry contracts only; runtime Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 contextual Pattern cache bounds-mismatch isolation (2026-12-15)

- Added `pattern_context_cache_bounds_test.go` to verify that a cache hit whose key matches but raster bounds differ is rejected safely.
- The regression test asserts the replacement builder is never called, the original immutable tile and its pixels remain intact, entry/pixel/release accounting does not change, and the original bounds still reuse the original tile.
- Cache close must release the retained reservation after the rejected mismatch. Runtime Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 contextual Pattern raster-dimension validation (2026-12-15)

- Added `patternContextTileBounds` so contextual Pattern raster extents are checked before float-to-int conversion and cache allocation.
- Rejects non-finite/non-positive inputs, overflowed products, dimensions beyond the integer range, and per-tile pixel counts above `maxPatternContextCachePixels`; valid fractional extents are rounded outward with `ceil`.
- Added `pattern_context_tile_bounds_test.go` for fractional rounding, the exact pixel ceiling, aggregate overflow, NaN/Inf, invalid scales, and ensuring rejected raster geometry does not allocate or publish cache entries.
- Runtime Go tests, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 nested contextual Pattern cache failure recovery (2026-12-15)

- Added `pattern_context_cache_nested_failure_test.go` to model a parent contextual Pattern tile that builds and uses a nested child tile, then fails before publishing its own tile.
- Verifies the completed child remains immutable and accounted for, while the failed parent's reservation is released and no partial parent entry is published.
- A subsequent parent retry must reuse the existing child without invoking its builder or reserving its pixels again; successful publication accounts for both entries exactly once, and cache close releases all reservations.
- Runtime Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 Pattern cache close/reuse lifecycle (2026-12-15)

- Added `pattern_context_cache_reuse_test.go` to exercise lifecycle transitions on the same `patternContextCache` instance.
- Verifies the first close clears entries, pixel accounting, release callbacks, and active-definition state; a second close does not double-release the prior reservation.
- Reuses the closed cache object for a distinct key and verifies the new tile has independent content and accounting, then confirms final close returns the budget to zero.
- Runtime Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 nested Pattern failure propagation (2026-12-15)

- Added `pattern_context_nested_failure_propagation_test.go` using the actual contextual Pattern renderer rather than a synthetic cache builder.
- A parent Pattern references a self-recursive child definition. The nested cycle must increment the render failure generation, prevent both incomplete child and parent tiles from being published, and release all temporary pixel reservations.
- The test then repairs the child definition and retries in the same render-scoped cache, expecting both tiles to publish with exact accounting and clean shutdown.
- Runtime Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 contextual Pattern with BackgroundImage Filter and Mask/ClipPath (2026-12-15)

- Added `background_contextual_pattern_filter_mask_clip_test.go` as an end-to-end composition regression.
- The backdrop uses mixed `patternUnits="userSpaceOnUse"` and `patternContentUnits="objectBoundingBox"`, forcing target-specific contextual Pattern content rasterization.
- A foreground Filter samples `BackgroundImage` while Mask and ClipPath constrain the output. The test compares filtered and unfiltered renders pixel-by-pixel, requiring all changes to remain inside the common Mask/ClipPath intersection.
- Runtime Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 contextual Pattern inside nested feImage SVG (2026-12-15)

- Added `background_feimage_contextual_pattern_snapshot_test.go`.
- The test references a nested SVG through `feImage`; the nested SVG paints a target-specific Pattern with `patternUnits="userSpaceOnUse"` and `patternContentUnits="objectBoundingBox"`.
- It checks that the contextual Pattern's repeated marks and transparent tile gaps are preserved after the nested SVG is rasterized and scaled into the feImage result.
- Runtime Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.

### C3 nested feImage contextual Pattern with combined background inputs (2026-12-15)

- Added `background_feimage_contextual_pattern_background_inputs_test.go`.
- The referenced nested SVG paints a mixed-unit contextual Pattern as its backdrop and applies a nested Filter to a foreground object.
- The nested Filter consumes both `BackgroundImage` and `BackgroundAlpha`. The test compares renders with and without those background reads, requiring the Pattern marks to change while transparent tile gaps remain unchanged after feImage scaling.
- Runtime Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 rotated nested SVG viewport backdrop regression (2026-12-15)

- Added `background_rotated_nested_svg_viewport_test.go` to complement the translated-viewport fixture with a non-axis-aligned compositing boundary.
- The fixture paints an oversized blue child through a 3×1 nested SVG viewport rotated by 90 degrees, then samples the published parent backdrop through a following `BackgroundImage` Filter.
- Interior pixels must blend to black while pixels outside the rotated viewport remain lime, checking that the parent snapshot receives the transformed viewport contribution rather than the unclipped child surface.
- This is source-level regression coverage only. Local Go execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next C3 gap: combine a transformed nested viewport with a nested Filter that consumes its own prior-sibling backdrop, then verify the completed nested contribution is published exactly once to the ancestor scope.


### C3 transformed nested viewport with nested BackgroundAlpha Filter (2026-12-15)

- Added `background_transformed_nested_svg_filter_test.go` to combine a transformed nested SVG viewport with a Filter running inside that viewport.
- A half-transparent prior sibling is captured by the nested `enable-background:new` scope; the nested Filter consumes that scope's `BackgroundAlpha`, and a following ancestor Filter consumes the completed nested contribution through the ancestor scope.
- Pixel assertions cover both transformed viewport interior samples and transparent exterior samples, guarding nested-scope isolation and single publication to the ancestor.
- This fixture is source-level only. Runtime Go tests, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 transformed nested SVG dual-background Filter publication (2026-12-15)

- Added `background_transformed_nested_svg_dual_inputs_test.go` to exercise a nested Filter that consumes both `BackgroundImage` and `BackgroundAlpha` inside a translated nested SVG `enable-background:new` scope.
- The completed nested viewport is then consumed by an ancestor-level `BackgroundImage` Filter. Paired renders with and without the nested background reads compare every destination pixel: changes must occur inside the transformed viewport and remain absent outside it.
- This is source-level regression coverage only. Runtime Go tests, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 nested SVG Mask-content Background Filter constrained by ClipPath (2026-12-15)

- Added `background_nested_svg_mask_clip_background_filter_test.go` to combine a nested SVG's isolated background scope, Mask-content Filter reads of both `BackgroundAlpha` and `BackgroundImage`, and a ClipPath constraining the masked foreground.
- A paired render without the Mask-content Filter is used as the pixel oracle. The Filter must change pixels inside the ClipPath, leave pixels outside that clipped region unchanged (including the remainder of the nested viewport), and preserve the original ancestor backdrop outside the nested viewport.
- This is source-level coverage only. Runtime Go tests, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 ClipPath on nested SVG Mask content with combined Background inputs (2026-12-15)

- Added `background_nested_svg_mask_content_clip_background_filter_test.go`. Unlike the existing target-level ClipPath fixture, this places the ClipPath directly on the Mask's content element, which also owns a Filter that consumes both `BackgroundAlpha` and `BackgroundImage`.
- The paired-render pixel oracle requires the Mask-content Filter to change only the clipped Mask-content pixel. Pixels elsewhere in the nested viewport must remain unchanged, and pixels outside the nested viewport must continue to reflect the original ancestor backdrop.
- This is source-level coverage only; Go runtime execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 Mask-content ClipPath + dual-background Filter failure/retry (2026-12-15)

- Added `background_mask_content_clip_combined_background_failure_retry_test.go`. The Mask content element owns both a ClipPath and a Filter that reads `BackgroundAlpha` and `BackgroundImage`; an injected unsupported primitive forces failure after those scopes have been entered.
- The test asserts that failed rendering publishes no partial destination pixels, mutates neither the caller backdrop nor its context, releases all temporary pixels, and unwinds Mask/Filter/use/ClipPath recursion state. It then removes only the injected failure and retries the same node graph, checking successful clipped output and complete resource/scope cleanup.
- Source-level only; Go runtime execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 nested Mask-inside-Mask dual-background snapshot isolation (2026-12-15)

- Added `background_nested_svg_nested_masks_dual_background_isolation_test.go`. An inner Mask is applied to content inside an outer Mask; each Mask-content element has its own Filter that consumes both `BackgroundAlpha` and `BackgroundImage`, using distinct blend modes.
- The paired-render oracle checks that the nested Filter chain changes the nested SVG contribution while no intermediate Mask/Filter surface is published outside the nested viewport. A following ancestor BackgroundAlpha Filter must continue to observe the original ancestor backdrop outside that viewport.
- Source-level only; Go runtime execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 nested Mask failure unwind and retry (2026-12-15)

- Added `background_nested_masks_dual_background_failure_retry_test.go`. An outer Mask contains an element using an inner Mask; both Mask-content elements run Filters that consume `BackgroundAlpha` and `BackgroundImage`.
- The inner Filter injects an unsupported primitive after consuming both background channels. The regression checks that the failure unwinds both Mask scopes and all Filter/reference recursion state, leaves the destination and caller backdrop unchanged, and releases all temporary pixels.
- The same nested graph and renderer state are retried after removing only the injected unsupported primitive; the test checks successful output and complete scope/resource cleanup.
- Source-level only; Go runtime execution, full-suite validation, `go vet`, and independent SVG renderer comparison remain pending.


### C3 nested Mask surface-allocation budget failure and retry (2026-12-15)

- Added `background_nested_mask_surface_budget_failure_retry_test.go`. The outer Mask reserves its two full-canvas surfaces; the synthetic pixel-budget pressure then permits exactly one of the inner Mask's two surfaces, forcing the inner Mask's second allocation to fail.
- The regression checks transactional destination behavior, exact restoration to the caller's pre-existing pixel-budget reservation, preservation of the caller Background context and backdrop pixels, and complete Mask/Filter/reference-scope unwind.
- After releasing the synthetic reservation, the same nested Mask graph and renderer state are retried; successful output and zero remaining temporary pixels are asserted.
- Source-level only; Go runtime execution, full-suite validation, `go vet`, and independent SVG renderer comparison remain pending.


### C3 repeated nested Mask budget failures and successful renders (2026-12-15)

- Extended `background_nested_mask_surface_budget_failure_retry_test.go` to repeat the forced inner-Mask second-Surface allocation failure four times under the same synthetic reservation. Every attempt must restore the exact pre-render pixel-budget baseline and unwind all reference stacks without changing the caller Background context or backdrop.
- After capacity recovery, the same nested graph is rendered four times into fresh destinations. Each output must match the first successful render byte-for-byte, with zero retained temporary pixels and empty recursion stacks after every pass.
- Runtime execution remains pending; this is a source-level regression assertion only.


### C3 nested Mask dual-background retry with contextual Pattern cache (2026-12-15)

- Added `background_nested_mask_pattern_cache_failure_retry_test.go`. It paints the real backdrop from a contextual Pattern, then renders a two-level Mask whose inner Mask content Filter consumes both BackgroundAlpha and BackgroundImage.
- An injected unsupported Filter primitive forces failure after the Pattern tile has been cached. The regression checks that Mask/Filter scopes unwind, the caller backdrop and Background context remain unchanged, and the completed render-scoped Pattern cache entry remains owned and reusable rather than being prematurely discarded.
- After removing only the injected primitive, the same nested Mask graph retries against the exact same cached Pattern tile. The test then closes the render cache and verifies all tile reservations and cache entries are released.
- Runtime execution remains pending; this is a source-level regression assertion only.


### C3 transformed nested SVG Filter allocation rollback (2026-12-15)

- Added `background_transformed_nested_svg_filter_budget_failure_retry_test.go`. The fixture applies translation and 90-degree rotation to a nested SVG viewport whose Filter consumes BackgroundAlpha.
- Synthetic temporary-pixel pressure permits SourceGraphic and the derived BackgroundAlpha snapshot, then forces the Filter primitive output allocation to fail. Three repeated failures assert that destination pixels remain atomic, temporary-pixel usage returns to the exact pre-render reservation, caller Background context/backdrop bytes remain unchanged, and the Filter/use/clip recursion maps remain empty.
- After releasing the synthetic pressure, the same node graph and renderer state must succeed and release all temporary pixels. Runtime execution, full-suite validation, vet, and independent SVG 1.1 renderer comparison remain pending.


### C3 transformed nested SVG Filter rollback with retained contextual Pattern cache (2026-12-15)

- Added `background_transformed_nested_svg_pattern_cache_budget_failure_retry_test.go`. A contextual Pattern is rasterized first and its completed tile is retained as a render-scoped cache entry and caller backdrop.
- A translated + rotated nested SVG Filter consumes BackgroundAlpha. Synthetic pixel-budget pressure allows SourceGraphic and the derived BackgroundAlpha snapshot, then rejects the primitive output allocation. Three consecutive failures assert destination atomicity, exact budget restoration, immutable caller backdrop/context, empty recursion maps, and preservation of the exact Pattern cache/tile identity.
- After pressure is released, the same transformed node graph must render successfully while retaining the cache entry; closing the render cache must release all remaining tile reservations.
- Runtime execution, full-suite validation, vet, and independent SVG 1.1 renderer comparison remain pending.


### C3 transformed nested SVG Pattern cache hit under Filter allocation failure (2026-12-15)

- Expanded `background_transformed_nested_svg_pattern_cache_budget_failure_retry_test.go`: the transformed nested SVG's SourceGraphic now paints the contextual Pattern itself, rather than only retaining a Pattern cache entry created by a prior sibling.
- The budget allows SourceGraphic, the additional nested 8x8 contextual Pattern tile, and BackgroundAlpha to be allocated, then rejects the Filter primitive output. The initial failure therefore leaves a completed nested Pattern tile available for later attempts.
- Repeated failures and the successful retry assert that both the original backdrop tile and nested-target tile retain their cache keys and exact tile identities; render close must release both.
- Runtime execution, full-suite validation, vet, and independent SVG 1.1 renderer comparison remain pending.


### C3 contextual Pattern cache isolation across mutable Background snapshots (2026-12-15)

- Added `backgroundContext.generation`; it advances when a new Background surface is seeded or created and whenever a completed layer is accumulated into the active Background surface.
- Extended `patternContextKey` with the active nearest available Background frame identity and its generation. Identical geometry under distinct Background scopes, or after the same scope's pixels change, now produces a distinct contextual tile.
- Updated `svgPattern`'s last-context fast path to compare the Background frame and generation as well, preventing it from bypassing the full cache-key isolation.
- Added tests for key isolation across Background frame identities and generation changes, unavailable nearest scopes, and fast-cache invalidation after backdrop accumulation.
- Runtime execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: add end-to-end Pattern-content Filter coverage across sequential backdrop updates, then audit generation behavior through nested viewport/scope restoration and failure/retry paths.


### C3 end-to-end Pattern-content BackgroundImage refresh (2026-12-15)

- Added `background_pattern_filter_background_snapshot_refresh_test.go` with a real SVG fixture: a contextual Pattern contains a Filter that reads BackgroundImage; the same target geometry is rendered again after an opaque backdrop mutation.
- The test compares against a no-mutation control and checks that the refreshed result reflects the changed backdrop, covering actual Pattern-content Filter rendering and cache-key invalidation together.
- Runtime execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: add equivalent BackgroundAlpha coverage and verify nested viewport restoration plus budget-failure retry for this Pattern-content Filter path.


### C3 end-to-end Pattern-content BackgroundAlpha refresh (2026-12-15)

- Added `background_pattern_filter_background_alpha_refresh_test.go` using a real SVG Pattern child Filter with `feComposite in2="BackgroundAlpha" operator="in"`.
- The same Pattern target is rendered after the backdrop changes from translucent to opaque; the output is compared with a no-mutation control to exercise BackgroundAlpha snapshot refresh through Pattern-content rendering.
- Runtime execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: verify nested viewport restoration and budget-failure retry for Pattern-content BackgroundImage/Alpha filters, then audit cache and temporary-surface release.


### C3 contextual Pattern cache restoration across nested Background scopes (2026-12-15)

- Added `TestContextualPatternFastCacheRestoresOuterBackgroundAfterNestedScope` to cover outer frame → nested frame → restored outer frame transitions.
- The test asserts nested scope isolation, reuse of the original outer tile after restoration, invalidation after a subsequent outer-scope Background accumulation, and release of all cache reservations on close.
- Audited the known Background surface mutation points: lazy surface creation and seed initialization advance the frame generation, while completed foreground accumulation advances it after compositing. No additional direct mutation site was identified in the inspected Background input and surface code.
- Runtime execution, full-suite validation, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: exercise Pattern-content BackgroundImage/Alpha through nested viewport rendering and temporary-surface failure/retry.


### C3 Pattern dual-input budget-failure destination preservation (2026-12-15)

- Strengthened `background_pattern_dual_inputs_budget_retry_test.go` with a pre-populated destination containing four distinct RGBA sentinel pixels.
- When the nested Mask-content Filter exhausts its temporary-pixel budget after the real mixed-coordinate Pattern backdrop has been built, the test now requires the caller's destination to remain byte-for-byte unchanged, in addition to preserving the caller Background snapshot, budget baseline, and recursion stacks.
- The same render graph is still retried after capacity recovery. This closes the destination-atomicity gap for the Pattern-backed dual-input budget path; it is source-level coverage only until focused/full Go execution and independent SVG 1.1 renderer comparison are completed.


### C3 nested-viewport dual-background Pattern cache tile immutability (2026-12-15)

- Strengthened `background_nested_viewport_dual_background_pattern_cache_budget_failure_retry_test.go` to snapshot the pixel buffers of both the pre-existing outer contextual Pattern tile and the nested viewport's newly materialized contextual tile.
- Every deterministic temporary-pixel-budget failure attempt now checks that neither retained cache tile's pixel content changes, in addition to preserving tile identity, caller Background snapshot, destination bytes, cache reservations, and recursion state.
- The successful retry also verifies both cached tile buffers remain byte-for-byte unchanged. This distinguishes cache-entry identity stability from actual cached-image immutability. Source-level regression only; focused/full Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 cross-render contextual Pattern tile pixel isolation (2026-12-15)

- Strengthened `pattern_context_cache_lifetime_test.go` to retain a byte-for-byte snapshot of the completed tile from the first render, close that render's cache, then change the Pattern content while keeping its definition identity and render bounds unchanged.
- The subsequent render must build a distinct tile with different pixels, while the old tile's pixel buffer must remain byte-for-byte unchanged both during and after the new render.
- This covers stale fast-cache reuse and cross-render backing-image mutation, beyond cache-object identity and budget-release assertions. Source-level regression only; Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 Pattern cache isolation across nested Background scope seeding (2026-12-15)

- Strengthened `background_scope_seed_pattern_cache_identity_test.go` to build and retain a Pattern cache tile using the nested Background scope's pre-seed key, seed that scope from its ancestor plus the current destination, and then build another tile using the post-seed key.
- The regression now requires distinct cache entries and tile objects across the generation transition, checks the expected cache/surface pixel reservations, and verifies that creating the post-seed tile leaves the pre-seed tile's pixel buffer unchanged.
- This connects Background generation identity to actual cache-entry isolation rather than checking key inequality alone. Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 render-cache close clears Pattern fast-path image references (2026-12-15)

- Added render-cache ownership tracking for Pattern objects that publish a contextual tile into the per-Pattern fast path.
- `patternContextCache.close` now clears each registered Pattern's cached tile pointer, validity flag, cache pointer, and Background frame pointer before releasing tile reservations. This prevents a long-lived Pattern object from retaining the backing image of a closed render after the budget has been returned.
- Extended `pattern_context_cache_lifetime_test.go` to assert that the fast-path references and cache owner registry are empty after both render-cache closes, while preserving the existing cross-render rebuild and pixel-immutability checks. Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 shared render-cache fast-path owner cleanup (2026-12-15)

- Added a regression with two distinct contextual Pattern definitions publishing tiles into the same render-scoped cache.
- Closing that cache must clear the fast-path tile, validity, cache-owner, Background-frame, and generation references on both Pattern objects; it must also empty the cache owner registry and entries and return all 32 reserved pixels.
- The test invokes cache close a second time to cover deferred cleanup idempotency after the shared cache has already been released. Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 stale cache close preserves newer Pattern fast-path owner (2026-12-15)

- Added a lifecycle regression that keeps an older render cache alive while the same long-lived Pattern publishes a distinct tile into a newer render cache.
- Closing the older cache must release only its own 16-pixel reservation and must not clear the Pattern's newer tile, validity flag, or cache-owner pointer.
- Closing the current cache must then clear the newer fast path and return the remaining reservation. This verifies the owner-identity guard against out-of-order deferred cache cleanup. Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 Background scope exit invalidates dependent Pattern cache entries (2026-12-15)

- Added patternContextCache.invalidateBackgroundFrame to remove and release cached tiles whose keys reference a Background frame as soon as that scope exits, and to clear matching Pattern fast-path references.
- pushBackgroundScope now invalidates those entries before releasing the scope-owned Background surface. This prevents cache keys and long-lived Pattern objects from retaining an ended Background frame and its ancestor chain for the remainder of the render.
- Added a lifecycle regression that allocates a 16-pixel Background surface and a 16-pixel Pattern tile, exits the scope while leaving the render cache open, and requires both reservations, the cache entry, and all matching fast-path references to be released immediately. A later render-cache close must remain safe. Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 released Pattern entries no longer accumulate in render-cache cleanup tracking (2026-12-15)

- Audited Background-scope invalidation and found that although each tile reservation was released, its release closure remained in a render-cache-wide slice until final cache close. Repeated short-lived Background scopes could therefore grow cleanup metadata without bound even while live entry count and pixel usage returned to zero.
- Removed the redundant release-closure slice. The cache now owns release closures only through live entries; scope invalidation removes the entry and its closure together, while final cache close releases the remaining entries directly.
- Added a 32-cycle regression that repeatedly creates a Background surface and contextual Pattern tile, exits the scope while keeping the render cache open, and checks that entries, fast-path owners, cache pixels, and total reserved pixels return to zero on every cycle. Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 nested Background scope exit preserves ancestor Pattern cache entries (2026-12-15)

- Added a nested-scope lifecycle regression using the same long-lived contextual Pattern in an outer and inner `enable-background="new"` scope. Each scope owns an independent Background surface and cache key/tile.
- On inner-scope exit, only the inner surface and tile reservation must be released. The outer cache entry and its pixel reservation remain live, even though the Pattern's single fast-path slot is cleared because it referenced the ended inner frame.
- Sampling the Pattern again after returning to the outer scope must recover the exact outer cached tile without allocating another tile or changing the outer reservation. Exiting the outer scope then releases the final entry and surface. Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending.


### C3 multi-owner invalidation for one exited Background scope (2026-12-15)

- Added `pattern_context_cache_nested_invalidation_test.go` with two contextual Pattern definitions owned by the same nested `enable-background="new"` frame and a third definition owned by the outer frame.
- The regression requires scope exit to release every inner-frame cache entry and reservation, clear both inner Pattern fast-path owners, and preserve the outer tile, reservation, and fast-path owner.
- Final render-cache close must then clear the remaining outer owner and release all pixels. This extends the single-Pattern nested-scope lifecycle coverage to multiple cache owners sharing one frame.
- Source-level regression only; focused/full Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: continue auditing multi-owner cache invalidation through nested viewport restoration and failure/retry paths; do not close C3 or declare Phase C accepted until runtime and reference-renderer gates are completed.


### C3 multi-owner cleanup through real nested Pattern rendering (2026-12-15)

- Extended `background_nested_scope_render_error_cleanup_test.go` with an integration-level regression using three real contextual `svgPattern` instances: one cached in the outer Background frame and two cached in the nested frame.
- The test exercises actual `contextualTile` cache registration and the real scope restore closure, rather than manually constructing cache entries or fast-path owner maps.
- It verifies both inner Pattern tiles and the nested Background surface are released together, the outer Pattern fast path and tile remain reusable, and final outer-scope cleanup returns all reservations and references to zero.
- Source-level coverage only; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: add failure/retry coverage around a nested viewport that owns multiple contextual Pattern tiles, then verify scope cleanup remains correct on both successful and error exits.


### C3 multi-Pattern cache failure and recovery under nested Background scope (2026-12-15)

- Added `pattern_context_cache_multi_pattern_budget_retry_test.go` using two real contextual `svgPattern` objects inside one active nested `enable-background="new"` frame.
- The first Pattern completes and publishes its immutable tile. The shared temporary-surface budget is then exhausted deliberately before the second Pattern build.
- The failed second build must not publish a partial tile or owner reference, and must not evict or invalidate the first Pattern's completed tile.
- After releasing pressure, the second Pattern must build an independent tile while the first continues to reuse its original tile.
- Exiting the nested Background frame must invalidate both owners and release all tile reservations; closing the still-open render cache afterward must remain safe.
- Source-level regression only; focused/full Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: combine this multi-Pattern budget-recovery invariant with the real nested viewport/filter rendering path, including repeated failure attempts and final render-cache cleanup.


### C3 real nested Viewport Filter retry with two contextual Pattern definitions (2026-12-15)

- Extended `background_nested_viewport_dual_background_pattern_cache_budget_failure_retry_test.go` so the nested SVG SourceGraphic samples two distinct contextual Pattern definitions rather than repeatedly sampling one definition.
- The outer backdrop retains its original Pattern tile; the nested viewport builds and retains one tile for each Pattern definition before the later dual-background Filter allocation is rejected by deterministic pixel-budget pressure.
- Three consecutive failed Filter attempts must preserve all three immutable cache entries, both nested Pattern tile identities and pixels, the outer backdrop, the caller Background context, and clean filter/mask/use/clip stacks.
- After releasing pressure, the Filter must retry successfully using the same three tiles; final render-cache close must release all reservations.
- Removed an obsolete test assertion against the deleted cache-wide release-closure slice; live cache entries and pixel accounting are the ownership contract.
- Source-level review only; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: exercise a late Filter failure and recovery while the two Pattern definitions are reached through nested viewport scope entry/exit, then verify scope-owned cache invalidation and ancestor cache preservation together.


### C3 nested Pattern source failure cleanup preserves ancestor cache (2026-12-15)

- Added `background_nested_pattern_scope_error_retry_test.go` using the real `renderNodeWithBackgroundCapture` traversal path. An ancestor `enable-background="new"` frame owns a completed contextual Pattern tile and Background surface; a child `enable-background="new"` group renders two distinct contextual Pattern definitions before a deliberately invalid rectangle aborts traversal.
- Each failed child traversal must restore the exact ancestor frame, release the child Background surface and both child Pattern cache entries/fast-path owners, and release the capture layer without changing the ancestor tile or surface.
- The test repeats the failure, repairs the malformed child, and verifies successful retry still leaves only the original ancestor cache entry and reuses the exact ancestor tile. Final ancestor exit and render-cache close must return all reservations to zero.
- This covers nested source traversal error cleanup and retry; the preceding dual-background viewport test separately covers late Filter allocation failure/retry with two Pattern definitions. The two tests together exercise both failure boundaries without conflating their ownership lifetimes.
- Source-level review only; Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.
- Next: combine nested child-scope invalidation with a late Filter primitive allocation failure in one fixture, then compare successful output pixels against an independent SVG 1.1 renderer.


### C3 nested viewport late Filter allocation failure releases child Pattern cache (2026-12-15)

- Added `background_nested_viewport_filter_scope_cleanup_budget_failure_retry_test.go`, combining a real nested SVG viewport, `enable-background="new"`, two distinct contextual Pattern definitions, and a dual-background Filter.
- An ancestor Background frame owns a completed contextual Pattern tile. The nested viewport's SourceGraphic builds two deliberately tiny Pattern tiles; the shared budget is arranged so this transient source-render peak fits, but the later Filter primitive output allocation fails after the nested viewport scope has exited.
- Three repeated late Filter failures must leave only the ancestor cache entry/fast-path owner, preserve the exact ancestor Background surface and Pattern tile pixels, keep the destination transactional, and restore filter/mask/use/clip stacks.
- After pressure is released, the same Filter must complete successfully while still preserving the ancestor cache. Exiting the ancestor scope then releases its final tile; final cache close must be idempotent.
- This is source-level coverage only. The deterministic budget threshold and one-pixel tile sizing have not yet been confirmed by Go execution in this environment. Run the focused test and adjust the threshold if runtime accounting differs; then run the full suite, `go vet`, and independent SVG 1.1 pixel comparison. Phase C remains OPEN.


#### Follow-up source review: budget retry and owner isolation

- Corrected the pressure lifecycle: the test now explicitly releases the synthetic reservation before the successful retry and defers the idempotent release for failure cleanup.
- The ancestor backdrop now uses its own contextual Pattern definition, distinct from the two child definitions. This avoids conflating one `svgPattern` object's last-context fast path with two different Background owners.
- Added a successful no-Filter warm-up through the same nested viewport. It verifies that the child Patterns actually paint visible pixels, then checks that scope exit evicts their cache entries/fast-path owners while preserving the separate ancestor entry and its reserved Background surface.
- Budget ordering follows the actual Filter input sequence: SourceGraphic, the first primitive output, and BackgroundAlpha for the second primitive fit; allocation of the second primitive output exceeds the deliberately constrained budget after the child scope has exited. The nested viewport uses overflow=visible to avoid an unrelated viewport-clipping layer, keeping the source-render peak below the failure threshold.
- Still requires focused Go execution to validate actual allocation accounting and output; no runtime pass is claimed.


#### Follow-up assertion correction: warm-up under held budget pressure

- The no-Filter warm-up intentionally runs while the synthetic reservation is still held. Its postcondition must therefore remain the pressure baseline, not the unpressured ancestor-only reservation total. Corrected the accounting assertion accordingly; the explicit release immediately before retry is still checked against the ancestor-only total.
- Strengthened the warm-up pixel check to require both red-dominant and blue-dominant output, so a single painted Pattern can no longer satisfy the assertion for the two child definitions.
- The reservation release callback is explicitly idempotent in the existing budget contract, allowing both the immediate release before retry and deferred failure cleanup.
- These are source-level corrections; focused Go execution remains pending.


#### Follow-up budget accounting: static Pattern tiles

- The nested-viewport regression now snapshots the budget already reserved by `buildPatterns` for the three static Pattern base tiles.
- After releasing synthetic pressure and after successful Filter retry, expected retained pixels include those base tiles, the ancestor Background surface, and the ancestor contextual cache tile. The previous assertion omitted the static base-tile reservations.
- Final teardown explicitly releases the `buildPatterns` reservations after closing the contextual cache before asserting the shared budget returns to zero.
- This corrects the test's aggregate accounting; execution is still required to validate the actual renderer path and exact peak allocations.


#### BackgroundAlpha materialization failure boundary

- Added a focused Filter regression that leaves capacity for SourceGraphic but not the subsequent BackgroundAlpha derived surface. This pins the failure specifically to BackgroundAlpha materialization, after BackgroundImage/SourceGraphic input resolution and before the first primitive output allocation.
- The test checks that the destination remains unchanged, the immutable caller backdrop is untouched, the SourceGraphic reservation is released back to the synthetic baseline, and Filter stack state is restored.
- It then retries the same Filter after restoring capacity and checks successful publication plus zero remaining temporary-surface reservations.
- Runtime execution is still pending; source-level allocation ordering is not a substitute for running the Go test.


### C3 nested accumulate container descendant-filter snapshot isolation (2026-12-15)

- SVG 1.1 §15.6 defines a filter's background from the nearest ancestor with `enable-background:new`, including preceding siblings inside intermediate containers. Effects belonging to an intermediate container (such as its group opacity) are post-render effects and do not alter the child-level backdrop snapshot. Reference: [W3C SVG 1.1, Accessing the background image](https://www.w3.org/TR/SVG11/filters.html#AccessingBackgroundImage).
- Source review found that the capture-owner fast path bypassed incremental child capture while rendering a nested `accumulate` container. A filter on a later child could therefore miss an earlier sibling in that same container.
- Added descendant-filter detection for `BackgroundImage` / `BackgroundAlpha` inputs. Only containers whose descendants actually consume the backdrop allocate a private snapshot, seeded from the enclosing snapshot and charged to the shared temporary-surface budget. Child contributions update that private snapshot in painter order; the completed container is published to the enclosing snapshot once, after successful rendering.
- Added `background_accumulate_nested_group_sibling_filter_snapshot_test.go`, which checks that a child filter inside an opacity-isolated `accumulate` group sees the preceding sibling's alpha while the group opacity remains a post-render effect.
- This is a source-level implementation and regression addition. Focused Go execution, full tests, vet, race checks, and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


- Follow-up hardening: descendant-filter discovery also follows local `use` / `xlink:href` references with cycle protection, so a container that instantiates referenced content containing a BackgroundImage/BackgroundAlpha filter receives the same private snapshot treatment.


- Backdrop-consumer discovery now skips uninstantiated `defs` subtrees and follows only actual local `use` instances. This avoids allocating private snapshots merely because a container happens to contain an unused filter definition. Added a unit regression for the unused-definition case.


- Follow-up: the descendant scan also excludes uninstantiated SVG resource subtrees (symbol, filters, gradients, patterns, masks, clip paths, and markers). Local use references still traverse their referenced symbol/resource content. Added paired regressions for unused symbols and symbols instantiated through use.


- Additional detection coverage: added table-driven regression cases for BackgroundImage in a primitive `in`, BackgroundAlpha in `in2`, BackgroundImage in `feMergeNode in`, whitespace-trimmed inputs, and ordinary named intermediate results that must not trigger backdrop snapshots.


- Snapshot lifecycle regression: added coverage proving an accumulate container's private Background snapshot owns an independent surface and Pattern cache identity, does not mutate its ancestor backdrop, invalidates/releases only snapshot-owned Pattern tiles on restore, and leaves the ancestor tile reusable with correct temporary-pixel accounting.



### C3 source-path audit: nested accumulate snapshot publication (2026-12-15)

- Re-traced the current `main` implementation from `renderNodeWithBackgroundCapture` through `renderNodeContent`, `pushBackgroundSnapshot`, child capture, `accumulateBackgroundSurface`, and deferred snapshot restoration.
- The source path confirms that a descendant-consuming accumulate container is captured transactionally; its private snapshot is selected as the nearest Background frame while children render, so later child filters can observe earlier child contributions. The private frame is restored before the completed container layer is published to the enclosing frame.
- Audited `containerHasDescendantBackgroundFilter`: direct primitive `in` / `in2` slots and `feMergeNode in` are considered; local `use` references are followed with cycle protection; uninstantiated resource subtrees are skipped.
- Review limitation: this is control-flow/source inspection, not runtime evidence. The current pixel regression checks nonzero red/blue thresholds, but does not pin the exact expected RGBA result or compare isolated-group output against a separately constructed reference composition. Strengthen that assertion once a Go 1.23.2 checkout-capable execution environment is available.
- Next: obtain an executable checkout of the exact HEAD, run the nested accumulate regression first, strengthen its pixel expectation from observed/reference output, then run the focused Background/Pattern suite before full tests, vet, race, and independent SVG 1.1 renderer comparison. Phase C remains OPEN.


### C3 backdrop-consumer detection follows primitive input semantics (2026-12-15)

- Fixed `containerHasDescendantBackgroundFilter` so snapshot allocation follows the actual SVG filter input slots: `feFlood`, `feImage`, and `feTurbulence` are input-independent; `feBlend`, `feComposite`, and `feDisplacementMap` inspect both `in` and `in2`; `feMerge` inspects only `feMergeNode in`; other supported input-consuming primitives inspect only `in`.
- This prevents irrelevant attributes from triggering a private Background snapshot and consuming temporary-pixel budget. Added table-driven regressions for input-independent primitives, ignored `in2` on a single-input primitive, and ignored primitive-level inputs on `feMerge`.
- Committed directly to `main`: [cc7524c](https://github.com/jilieryuyi/svg2image/commit/cc7524c2f9bbedebeae5cfc0d655412d4066f513).
- Static diff review completed. Runtime Go tests remain unexecuted: Go 1.23.2 is installed, but `git ls-remote` still fails because this execution environment cannot resolve `github.com`. Phase C remains OPEN.


### C3 unify filter input-slot semantics across discovery and execution (2026-12-15)

- Follow-up review found that backdrop discovery had been corrected to ignore irrelevant `in` / `in2` attributes, but the filter evaluator still resolved `in` for every primitive before dispatch. That could materialize `BackgroundAlpha` for an input-independent primitive such as `feFlood`, despite that primitive not consuming the slot. SourceGraphic detection and input validation also inspected irrelevant attributes.
- Added shared `filterPrimitiveInputValues` / `filterPrimitiveUsesPrimaryInput` rules and reused them for descendant backdrop detection, SourceGraphic allocation, input validation, and primary-input lookup. `feMerge` now uses only `feMergeNode in`; two-input primitives use both slots; input-independent primitives use neither.
- Added table-driven slot coverage and a temporary-pixel-budget regression proving a `feFlood in="BackgroundAlpha"` does not allocate the unused BackgroundAlpha surface. Added a corresponding `feMerge` scanner regression.
- Static diff review completed. Runtime Go execution remains pending; do not treat source review as test success. Phase C remains OPEN.


- Follow-up hardening: the primary-input lookup now skips primitives without a primary input slot, preventing the evaluator from materializing an unused BackgroundAlpha surface after the shared-slot refactor. A first-primitive `feMerge` also checks every `feMergeNode` default independently, since any omitted node input defaults to the preceding filter result. Added regressions for this multi-node default case. Follow-up commits: [e51105a](https://github.com/jilieryuyi/svg2image/commit/e51105ae0a0996f1786ceac156e5dea902a712d0) and [56e0ecc](https://github.com/jilieryuyi/svg2image/commit/56e0ecc07fa515b1223b53fa1fa82e3b9df40f23).


### C3 Filter input-region cross-check (2026-12-15)

- Re-reviewed intermediate-region propagation against the shared primitive input-slot rules. Single-input primitives ignore stray `in2`; blend/composite/displacement-map union both consumed inputs; a missing primary input on a two-input primitive adds the current previous-result region; `feMerge` unions each node input and its current-result default; `feTile` produces across the filter region while sampling its selected input subregion.
- Added direct rectangle-level regression coverage for these five cases. This supplements pixel tests by pinning the region propagation contract independently of raster output.
- Resource-lifetime review confirmed that lazily materialized SourceAlpha, BackgroundAlpha, transparent-background, and paint surfaces are registered with the per-filter deferred release list; per-primitive temporary linearRGB buffers have explicit success/error cleanup. No additional lifecycle defect was established in this pass.
- Runtime tests remain unexecuted in this environment; Phase C remains OPEN.


### C3 nested accumulate exact-pixel reference (2026-12-15)

- Strengthened `TestAccumulateNestedGroupChildFilterSeesEarlierSiblingBackdrop`: instead of checking only nonzero red/blue thresholds, it now compares every destination pixel byte against an equivalent fixture where the child Filter's BackgroundAlpha result is represented by an explicit 0.5 child opacity.
- This differential assertion checks both that the preceding sibling contributes to the private accumulate snapshot and that the nested group's opacity remains a post-render group effect. It is a deterministic reference comparison rather than an inferred channel threshold.
- Runtime execution remains pending in this environment; this source change is not a test-pass claim. Phase C remains OPEN.


### C3 nested accumulate dual backdrop exact-pixel reference (2026-12-15)

- Extended the nested accumulate differential fixture to cover both `BackgroundAlpha` and `BackgroundImage`.
- The BackgroundImage variant uses `feComposite in="BackgroundImage" in2="SourceGraphic" operator="in"`, so the filtered blue child must reproduce the preceding half-alpha red sibling's color and alpha. Each actual variant is compared byte-for-byte against a color-matched explicit-opacity reference.
- This is source-level test coverage only until run under Go 1.23; Phase C remains OPEN.


### C3 displacement-map input-slot coverage (2026-12-15)

- Added explicit input-slot coverage for `feDisplacementMap`: its primary `in` and displacement-map `in2` are both consumed inputs, and a BackgroundAlpha value in `in2` must be detected as a descendant backdrop consumer.
- This guards the shared input-slot contract used by filter validation/execution and backdrop snapshot discovery. It does not claim end-to-end displacement rendering correctness.
- Runtime execution remains pending in a complete Go 1.23 checkout; Phase C remains OPEN.


### C4 end-to-end BackgroundAlpha displacement input (2026-12-15)

- Added an SVG render regression that feeds `BackgroundAlpha` into `feDisplacementMap in2` and selects the alpha channel with `xChannelSelector="A"`.
- The output is compared against a `SourceAlpha` control render. The fixture paints spatially varying backdrop alpha (half-transparent and opaque regions), so the two map inputs should drive different displacement vectors and produce different output pixels.
- This exercises input resolution through the real Filter graph, not just the shared input-slot scanner. Runtime execution remains pending under Go 1.23; Phase C remains OPEN.


### C4 end-to-end BackgroundImage displacement input (2026-12-15)

- Added a pixel-level SVG regression that feeds `BackgroundImage` into `feDisplacementMap in2`, selecting the backdrop red and green channels for the displacement vectors.
- The fixture paints spatially distinct red and lime backdrop regions before a blue filtered target, then compares the rendered output byte-for-byte against a `SourceGraphic` displacement-map control. This complements the existing `BackgroundAlpha` / alpha-channel displacement test and exercises color-channel lookup through the real filter graph.
- Corrected the shared test file's missing standard-library `bytes` import, required by the existing BackgroundAlpha differential assertion and the new BackgroundImage comparison.
- These are source-level regression additions only. Runtime Go execution, full-suite/vet/race checks, and independent SVG 1.1 renderer comparison remain outstanding; Phase C remains OPEN.


### C4 displacement map default primary input with BackgroundImage (2026-12-15)

- Added an end-to-end SVG regression where the first `feDisplacementMap` omits `in` but explicitly uses `BackgroundImage` as `in2`.
- The output is compared byte-for-byte with an otherwise identical render that explicitly sets `in="SourceGraphic"`. This verifies that the first primitive's omitted primary input retains the SVG default while the secondary input resolves to the active backdrop.
- This is source-level coverage only; Go runtime tests remain unexecuted in this environment. Phase C remains OPEN.


### C3 BackgroundImage named-result subregion preservation (2026-12-15)

- Added a render-level counterpart to the existing BackgroundAlpha named-result subregion regression. The first `feComposite` consumes `BackgroundImage`, writes a named result, and explicitly restricts its primitive region; a second primitive consumes that named result.
- Pixel assertions verify that the backdrop image contributes only inside the declared primitive subregion and that pixels outside it retain the original half-alpha backdrop. This covers both BackgroundImage materialization and named-result region propagation through a subsequent primitive.
- Source-level regression added; runtime execution remains pending in this environment. Phase C remains OPEN.


### C3 combined BackgroundImage/BackgroundAlpha primitive subregion (2026-12-15)

- Added an end-to-end SVG regression that consumes `BackgroundImage` and `BackgroundAlpha` together in one `feComposite` (`operator="in"`) while explicitly constraining the primitive subregion.
- The expected pixels check the combined backdrop color/alpha contribution inside the primitive region and verify that pixels outside the region retain the original half-alpha backdrop. This covers dual backdrop input resolution and primitive-region clipping in the same render path.
- Source-level regression added; runtime execution remains pending in this environment. Phase C remains OPEN.


### C4 BackgroundImage failure/retry snapshot refresh (2026-12-15)

- Added a resource-budget failure regression for a Filter that first consumes `BackgroundImage` and then fails while allocating a later primitive output.
- The test verifies temporary-pixel accounting and filter-reference stack cleanup after failure, mutates the backdrop within the same scope, retries the Filter, and asserts the retry renders the new backdrop color rather than stale invocation state.
- This complements the existing BackgroundAlpha failure/retry refresh test. Source-level coverage only; runtime execution remains pending. Phase C remains OPEN.


### C4 BackgroundImage failure transaction assertions (2026-12-15)

- Strengthened the BackgroundImage failure/retry regression to snapshot the destination and caller backdrop before the injected temporary-surface budget failure.
- The test now asserts that failure leaves destination pixels, immutable backdrop pixels, and the active background-context pointer unchanged; the successful retry must preserve the same caller-owned backdrop/context while rendering the refreshed color.
- This adds explicit transaction-boundary assertions alongside the existing temporary-pixel and recursion-stack cleanup checks. Runtime execution remains pending; Phase C remains OPEN.


### C4 Combined BackgroundImage/BackgroundAlpha failure-retry refresh (2026-12-15)

- Added a direct Filter regression whose first `feComposite` consumes `BackgroundImage` and `BackgroundAlpha` together, then injects a temporary-surface budget failure in a later primitive.
- The failure path checks destination transactionality, immutable caller backdrop pixels, background-context identity, temporary-pixel accounting, and Filter recursion cleanup.
- The retry mutates both backdrop color and opacity before re-running the same Filter graph. Its expected opaque-green output proves that the retry refreshes both the direct BackgroundImage reference and the per-invocation derived BackgroundAlpha surface rather than reusing stale materialization.
- Source-level coverage only; runtime execution remains pending. Phase C remains OPEN.


### C4 Repeated BackgroundImage primitive lookup reuse (2026-12-15)

- Added a three-stage Filter graph that reads `BackgroundImage`, passes through a named intermediate using `BackgroundAlpha`, then reads `BackgroundImage` again.
- The test uses an exact temporary-pixel budget for SourceGraphic, one per-invocation BackgroundAlpha materialization, and three primitive outputs. It therefore guards against accidentally allocating/copying BackgroundImage on repeated primitive lookups while also exercising interleaved dual-input use.
- It checks the expected twice-alpha-gated output, caller backdrop immutability, background-context identity, and complete temporary-budget restoration.
- Runtime execution remains pending; Phase C remains OPEN.


### C4 Unavailable nested new-scope dual-input isolation (2026-12-15)

- Added an integration regression with an available outer `enable-background="new"` backdrop and a nearer nested `enable-background="new"` scope whose region is invalid/unavailable.
- Separate child Filters read `BackgroundAlpha` and `BackgroundImage`. Both must receive transparent black from the nearest unavailable scope rather than falling through to the outer red backdrop.
- The final pixels must remain the untouched outer backdrop, proving that both input types honor nearest-scope isolation at the renderer integration level (beyond the existing active-frame unit test).
- Runtime execution remains pending; Phase C remains OPEN.


### C4 Invalid nested scope publication for BackgroundImage (2026-12-15)

- Added a sibling-order integration regression complementing the existing `BackgroundAlpha` case: an invalid-region nested `enable-background="new"` group still completes and publishes its painted contribution to the valid outer new scope.
- A following sibling Filter reads `BackgroundImage` through `feComposite`; its resulting alpha verifies that the captured image includes the completed nested group, rather than only the earlier half-alpha red sibling.
- Runtime execution remains pending; Phase C remains OPEN.


### C3 BackgroundImage feTile source-region isolation (2026-12-15)

- Added `background_image_tile_input_region_test.go` to cover a Filter whose first primitive narrows the current intermediate region with `feFlood`, followed by `feTile in="BackgroundImage"`.
- The fixture verifies that the built-in BackgroundImage input uses the complete filter region as its tile source, rather than inheriting the preceding named intermediate's smaller subregion. It checks both the original backdrop mark and transparent positions that would become incorrectly repeated if the narrow region leaked into tile lookup.
- This closes a focused source-level coverage gap in the C3 input-region matrix. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


- Follow-up coverage: added `background_alpha_tile_input_region_test.go` for the paired `feTile in="BackgroundAlpha"` path. It uses the same narrow-prior-intermediate setup and verifies that the alpha-only backdrop source also retains the full filter region rather than repeating the previous primitive's subregion. Both BackgroundImage and BackgroundAlpha tile cases now have dedicated pixel assertions; runtime and independent-renderer validation remain pending.


### C3 feTile input-region selection centralization (2026-12-15)

- Extracted `filterTileInputRegion` from the `feTile` execution branch so source-region selection has one directly testable rule.
- Built-in inputs (`SourceGraphic`, `SourceAlpha`, `BackgroundImage`, `BackgroundAlpha`, `FillPaint`, and `StrokePaint`) resolve against the full filter region; named results preserve their producing primitive's subregion; omitted inputs retain the current-result region.
- Added `filter_tile_input_region_test.go` covering all six built-ins, omitted/whitespace inputs, named-result lookup and trimming, and the fallback for an unresolved name. This complements the BackgroundImage/BackgroundAlpha pixel-level feTile integration fixtures.
- Runtime Go execution remains pending; Phase C remains OPEN.


### C3 feTile surface bounds and empty-source coverage (2026-12-15)

- Added `filter_tile_surface_bounds_test.go` for non-zero source bounds tiled across a destination with negative coordinates. Pixel expectations verify that horizontal and vertical modulo phases remain anchored to the source-region origin.
- Added an empty-source-region case proving that `feTile` clears every destination pixel to transparent instead of retaining stale surface contents.
- These tests complement the source-region selection matrix and the BackgroundImage/BackgroundAlpha integration cases. Runtime execution remains pending; Phase C remains OPEN.


### C3 feTile partially clipped source-region coverage (2026-12-15)

- Added `filter_tile_clipped_source_region_test.go` for source regions extending beyond the allocated source surface on all sides, including negative-coordinate bounds.
- The tests assert that tiling uses only the intersection with the available source image, keeps a stable modulo phase from the clipped region origin, and never samples outside the source bounds.
- This extends the earlier non-zero-origin/negative-destination and empty-source tests. Runtime execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C3 first-primitive feMerge default SourceGraphic with backdrop inputs (2026-12-15)

- Added `background_feMerge_default_source_input_test.go` to cover a first-primitive `feMerge` that mixes an explicit `BackgroundAlpha` node with an omitted `in` node.
- The omitted node must resolve to `SourceGraphic` when there is no preceding primitive. The integration assertion checks the exact composited pixel, while helper-level cases verify that source rendering is required for this mixed graph but can be skipped when every first-primitive merge node explicitly consumes backdrop inputs.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C3 dual-backdrop feBlend input coverage (2026-12-15)

- Added `background_blend_two_input_regression_test.go` for a first-primitive `feBlend` consuming `BackgroundImage` and `BackgroundAlpha` together.
- The render fixture verifies a non-transparent, red-dominant result derived from the backdrop inputs. Helper-level cases assert that backdrop-only blend graphs do not allocate/render SourceGraphic, while an explicit SourceGraphic in either input slot does.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### C3 dual-backdrop feDisplacementMap input coverage (2026-12-15)

- Added `background_displacement_two_input_regression_test.go` for `feDisplacementMap in="BackgroundImage" in2="BackgroundAlpha"`.
- The render fixture uses a neutral displacement scale and verifies the output is derived from the backdrop image rather than the filtered element's blue SourceGraphic. Source-planning cases cover backdrop-only inputs and explicit SourceGraphic in either input slot.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### C3 dual-backdrop feComposite input coverage (2026-12-15)

- Added `background_composite_two_input_regression_test.go` for a first-primitive `feComposite` consuming `BackgroundImage` and `BackgroundAlpha` together with the Porter-Duff `over` operator.
- The render fixture asserts that output comes from the red backdrop rather than the filtered element's blue SourceGraphic. Helper-level cases cover backdrop-only source planning and explicit SourceGraphic in either input slot.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### C3 arithmetic feComposite backdrop-input coverage (2026-12-15)

- Added `background_composite_arithmetic_regression_test.go` for arithmetic `feComposite` with `BackgroundImage` and `BackgroundAlpha`, using the identity coefficient set `k2=1` to copy the first input.
- The render fixture checks that the copied result is the red backdrop, not the filtered element's blue SourceGraphic. A helper-level assertion confirms that this backdrop-only arithmetic graph does not require SourceGraphic.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### C3 backdrop input-region union regression coverage (2026-12-15)

- Added `filter_primitive_background_input_region_test.go` to exercise BackgroundImage/BackgroundAlpha region semantics across feBlend, feComposite, feDisplacementMap, and feMerge.
- The cases combine a full-filter backdrop input with a small or explicitly empty named-result subregion and assert that the primitive input union still covers the filter region. This protects against accidentally narrowing backdrop reads to the named result's bounds.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### C3 nested backdrop snapshot copy-on-write coverage (2026-12-15)

- Added `background_nested_snapshot_copy_on_write_test.go` to exercise nested `pushBackgroundSnapshot` lifetimes directly.
- The regression checks that each nested snapshot owns an independent surface, copies the currently active parent snapshot (not a stale ancestor), and does not mutate its parent or original owner.
- It also checks strict LIFO restoration, one-shot restore behavior, and temporary-pixel-budget recovery after both nested snapshots are released.
- Runtime Go execution remains pending; Phase C remains OPEN.

### C4 backdrop-only filter without an active new scope (2026-12-15)

- Added `background_filter_inputs_unavailable_scope_test.go` with an end-to-end filter that consumes only `BackgroundImage` and `BackgroundAlpha` when no `enable-background:new` scope is active.
- The rendered target must remain fully transparent, pinning the SVG 1.1 transparent-black fallback and ensuring backdrop-only input planning does not allocate or expose SourceGraphic.
- Added a direct source-planning assertion for the same backdrop-only graph. Runtime Go execution and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.
 
### C4 unavailable nested new scope through accumulate (2026-12-15)

- Added `background_unavailable_nested_accumulate_filter_isolation_test.go` with an end-to-end fixture: an available outer `new` backdrop, an unavailable inner `new` region, and an intervening `accumulate` group whose Filter reads both BackgroundImage and BackgroundAlpha.
- The outer red backdrop must remain unchanged. This verifies that accumulate traversal does not bypass the nearest unavailable new scope and expose an ancestor snapshot.
- Added a scope-selection unit assertion for the same topology. Runtime Go execution and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.

 
### C4 shared Filter dual-input refresh across sibling scopes (2026-12-15)

- Added `background_shared_filter_dual_inputs_sibling_scopes_test.go` using one shared Filter definition that consumes both BackgroundAlpha and BackgroundImage.
- Rendered two independent sibling `new` scopes with different backdrop alpha values, and repeated with reversed traversal order. Pixel assertions require each scope to observe its own backdrop rather than a cached snapshot from the other invocation.
- Runtime Go execution and independent SVG renderer comparison remain outstanding; Phase C remains OPEN.

 
### C4 pin paired backdrop inputs to one Filter invocation snapshot (2026-12-15)

- Updated Filter input lookup to resolve the active `enable-background:new` frame once per Filter invocation and reuse that frame for both BackgroundImage and BackgroundAlpha.
- This prevents a nested `feImage` render that temporarily changes the background-context stack from making later primitives in the caller's Filter resolve against a different frame. BackgroundAlpha remains lazily materialized from the pinned frame and is released with the invocation.
- Existing nested feImage caller-snapshot, combined-input, and failure/retry regressions cover the surrounding behavior. Runtime Go execution and independent renderer comparison remain outstanding; Phase C remains OPEN.

### C5 pin the actual backdrop surface for paired inputs (2026-12-15)

- Tightened C4: the first BackgroundImage/BackgroundAlpha lookup now captures the actual `*image.RGBA` surface, rather than retaining only a mutable background-context pointer.
- BackgroundImage returns that pinned surface, and BackgroundAlpha is materialized from the exact same surface. Later context-field changes cannot make the two inputs diverge within one Filter invocation.
- The alpha surface remains lazily allocated and invocation-scoped. Phase C remains OPEN pending Go runtime tests and independent renderer comparison.


### C5 late Filter failure releases the paired BackgroundAlpha snapshot (2026-12-15)

- Added `background_alpha_filter_late_failure_cleanup_test.go`: the first primitive materializes and consumes BackgroundAlpha, then a later primitive fails on an unresolved input.
- The regression asserts that the failed invocation leaves the destination unchanged, returns the temporary-surface budget to its baseline, preserves the caller's backdrop frame and pixels, and permits a successful retry after repairing the later input.
- This specifically exercises the invocation-level deferred release path after lazy BackgroundAlpha allocation has succeeded. Runtime Go tests and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### C5 partial Filter input allocation rollback (2026-12-15)

- Added `background_alpha_partial_input_allocation_rollback_test.go`: the first primitive successfully materializes `SourceAlpha` and publishes an intermediate result, while a later primitive fails when lazily allocating `BackgroundAlpha` because the shared temporary-pixel budget is exhausted.
- The regression checks that the Filter destination remains transactional, all earlier invocation-owned allocations return to the original budget baseline, the pinned backdrop and caller context remain unchanged, and the same graph succeeds after capacity is restored.
- This complements the existing BackgroundAlpha-first allocation failure and late-primitive failure cases by exercising rollback after a different lazily allocated input has already succeeded. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 reverse-order partial Filter input allocation rollback (2026-12-15)

- Added `background_alpha_source_input_allocation_rollback_test.go`: the first primitive successfully materializes and consumes `BackgroundAlpha`; a later primitive then fails while lazily allocating `SourceAlpha` because the temporary-pixel budget is exhausted.
- The regression verifies that the earlier cached BackgroundAlpha snapshot is released together with the other invocation-owned surfaces, the destination remains transactional, the caller backdrop and Filter scope remain unchanged, and the unchanged graph succeeds after budget recovery.
- This covers the reverse allocation order of the preceding partial-input rollback regression. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 paired BackgroundImage/BackgroundAlpha unavailable nested-scope isolation (2026-12-15)

- Added `background_invalid_nested_new_combined_inputs_no_fallback_test.go` with an end-to-end SVG fixture containing an available outer `enable-background:new` scope and an inner zero-width `new` region.
- The nested Filter consumes both `BackgroundImage` and `BackgroundAlpha` in one primitive. Pixel assertions require both inputs to resolve as transparent black at the nearest unavailable scope; neither input may fall through to the valid outer backdrop.
- This complements the existing BackgroundAlpha-only no-fallback regression by covering the paired-input path. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 feMerge partial backdrop-input allocation rollback (2026-12-15)

- Added `background_feMerge_partial_background_input_allocation_rollback_test.go`: a single `feMerge` first resolves and consumes `BackgroundAlpha`, then fails while resolving `SourceAlpha` in a later `feMergeNode` under a constrained temporary-surface budget.
- The regression checks that the earlier lazy alpha snapshot and the merge output are released, the destination remains unchanged, caller backdrop/scope state is preserved, and the unchanged merge graph succeeds after budget recovery.
- This extends the partial-input rollback matrix into the `feMergeNode` iteration path rather than only the two-input primitive lookup path. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 linearRGB feMerge scratch-allocation rollback (2026-12-15)

- Added `background_feMerge_linear_rgb_scratch_allocation_rollback_test.go` to force the `feMerge` linearRGB per-node conversion scratch allocation to fail after SourceGraphic, BackgroundAlpha, and the merge output have already been allocated.
- The test asserts invocation-owned allocations are all released, the destination remains transactional, caller backdrop/filter state is unchanged, and retry succeeds after restoring the temporary-surface budget.
- This specifically exercises the auxiliary-surface allocation immediately after the merge output allocation, complementing failures during later feMergeNode input lookup. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 linearRGB feMerge node-limit rollback (2026-12-15)

- Added `background_feMerge_linear_rgb_node_limit_rollback_test.go` to exercise the 33rd-node complexity rejection after the linearRGB merge output and reusable conversion scratch have been allocated.
- The regression checks that the merge output, SourceGraphic, and auxiliary conversion surface are released, the destination and recursion state remain unchanged, and the same graph succeeds when reduced to the supported 32-node limit.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 linearRGB feMerge mixed BackgroundImage/BackgroundAlpha reuse (2026-12-15)

- Added `background_feMerge_linear_rgb_mixed_background_lookup_reuse_test.go` with four merge nodes alternating `BackgroundImage`, `BackgroundAlpha`, `BackgroundImage`, and `BackgroundAlpha` under linearRGB interpolation.
- An exact temporary-pixel budget permits only the merge output, one lazy BackgroundAlpha snapshot, and one reusable linearRGB conversion scratch surface. Success therefore guards against repeated alpha materialization and per-node scratch allocation while BackgroundImage remains a borrowed immutable backdrop.
- The regression also checks caller backdrop immutability, filter recursion cleanup, and budget restoration. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 linearRGB feMerge named-result/backdrop reuse (2026-12-15)

- Added `background_feMerge_linear_rgb_named_result_backdrop_chain_test.go`. A preceding `feComposite` materializes a named result from `SourceGraphic` and `BackgroundAlpha`; a following linearRGB `feMerge` alternates that named result with `BackgroundImage` and `BackgroundAlpha`.
- The exact seven-surface budget accounts for SourceGraphic, the two feComposite linearRGB conversion inputs, the composite output, one lazy BackgroundAlpha snapshot, the merge output, and one reusable merge conversion scratch. It guards against re-materializing the backdrop alpha snapshot or allocating per-node merge scratch, while checking caller backdrop immutability and budget/recursion cleanup.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 linearRGB feMerge named-result lifetime across later primitives (2026-12-15)

- Added `background_feMerge_named_results_survive_linear_rgb_followup_test.go`. The graph creates `alpha-derived` from `SourceGraphic` and `BackgroundAlpha`, stores a linearRGB `feMerge` output as `merged-backdrop`, then reads both named results in a later `feComposite`.
- The regression exercises named-result lifetime across the merge color-space conversion boundary: the later primitive must still resolve both the pre-merge alpha-derived surface and the merge output. It checks nontransparent/nonblack output and confirms linearRGB changes the rendered chain relative to sRGB.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 late allocation rollback after named-result feMerge chain (2026-12-15)

- Added `background_feMerge_named_result_late_allocation_failure_retry_test.go`. A linearRGB graph first creates `alpha-derived` from SourceGraphic/BackgroundAlpha, creates `merged-backdrop` from a feMerge that reads the named result and both backdrop inputs, then consumes both named results in a later feComposite.
- The exact 36-pixel budget permits all earlier surfaces and the final composite's two color-conversion inputs, but rejects its output allocation. The test verifies the destination remains transactional, all invocation-owned named-result/merge/background-alpha surfaces are released back to the caller's baseline, caller backdrop and filter recursion state are unchanged, and the unchanged graph succeeds after budget recovery.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 named-result redefinition and subregion replacement (2026-12-15)

- Added `background_feMerge_named_result_redefinition_region_test.go`. Two consecutive `feFlood` primitives deliberately publish different one-pixel subregions under the same `result` name; a following `feMerge` consumes that name.
- The pixel assertions require the second result to replace both the stored surface and its subregion metadata: only the second (blue) pixel may reach the final output, while the first (red) pixel remains transparent.
- This protects named-result lookup and default primitive-region propagation from retaining stale data when an SVG reuses a result identifier. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 named-result replacement with an empty subregion (2026-12-15)

- Added `background_feMerge_named_result_empty_region_redefinition_test.go`. A non-empty red result is followed by a same-name result whose explicit width is zero; a subsequent `feMerge` reads the redefined name.
- The regression asserts that the empty result replaces both the earlier surface content and its non-empty subregion metadata. No red pixel from the shadowed result may survive.
- This covers the important distinction between an absent named result and a valid named result with an empty subregion. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 feComposite union with an explicitly empty named input (2026-12-15)

- Added `background_feComposite_named_empty_input_region_test.go`. The filter creates one narrow named result and a second named result with an explicitly empty subregion, then combines them with `feComposite` using both named inputs.
- The expected output is confined to the non-empty input's one-pixel subregion. The empty named input must not widen the primitive's default subregion to the filter's full current region.
- This exercises the named-input union rule in `filterPrimitiveInputRegion` for a two-input primitive, complementing the prior feMerge-only empty-result coverage. Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 feComposite operator-independent input-region union (2026-12-15)

- Extended `background_feComposite_named_empty_input_region_test.go` with a table-driven unit regression covering `over`, `in`, `out`, `atop`, `xor`, and `arithmetic`.
- Each operator must derive the same input-region union from its two referenced named results: the non-empty one-pixel region plus an explicitly empty region remains the one-pixel region. Operator pixel math must not alter input-region dependency tracking.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 two-input blend/displacement empty and unresolved references (2026-12-15)

- Extended `background_feComposite_named_empty_input_region_test.go` with direct input-region coverage for `feBlend` and `feDisplacementMap`: a narrow named input combined with an explicitly empty named input must remain narrow.
- The cases distinguish a known empty named result from an unresolved name. A known empty reference is still a resolved dependency and can produce an empty union; when every reference is unresolved, the existing current-region fallback is retained.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 backdrop inputs in feBlend/feDisplacementMap region unions (2026-12-15)

- Extended `background_feComposite_named_empty_input_region_test.go` with four dependency cases: `feBlend` and `feDisplacementMap` each combine a narrow named first input with `BackgroundImage` or `BackgroundAlpha` as the second input.
- The expected input region is the full filter region because the backdrop inputs are modeled as available across that region; the narrow named input must not incorrectly clip away backdrop dependencies.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 unavailable BackgroundAlpha outside an enabled new scope (2026-12-15)

- Added `TestFilterBackgroundAlphaOutsideNewScopeIsTransparent` to `background_filter_inputs_test.go`.
- The integration regression applies `feComposite` with `operator="in"` and `BackgroundAlpha` outside any enabled `enable-background="new"` scope. Every output pixel must remain transparent, confirming the unavailable backdrop-alpha input behaves as transparent black/zero alpha rather than borrowing the current destination.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 unavailable nested BackgroundImage in feBlend (2026-12-15)

- Added `TestUnavailableNestedNewScopeBlendDoesNotReadAncestorBackgroundImage` to `background_filter_inputs_test.go`.
- The fixture paints an opaque red outer backdrop, enters a nested `enable-background="new"` scope with an empty region (therefore unavailable), and applies `feBlend mode="screen"` using `BackgroundImage` to a blue source.
- The expected blue output distinguishes transparent-black fallback from an incorrect read of the outer red backdrop (which would produce a red/blue screen blend).
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 unavailable nested BackgroundImage in feDisplacementMap (2026-12-15)

- Added `TestUnavailableNestedNewScopeDisplacementMapDoesNotReadAncestorBackgroundImage` to `background_filter_inputs_test.go`.
- The fixture reads `BackgroundImage` as the displacement primitive's primary input inside an unavailable nested new scope, then uses a color matrix to make any leaked red ancestor backdrop observable as blue output. The expected result remains the untouched outer red backdrop at every pixel.
- This specifically exercises the runtime input resolver for `feDisplacementMap`, rather than only testing scope selection or primitive-region calculation.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.


### C5 unavailable nested BackgroundAlpha in feDisplacementMap (2026-12-15)

- Added `TestUnavailableNestedNewScopeDisplacementMapDoesNotReadAncestorBackgroundAlpha` to `background_filter_inputs_test.go`.
- The test uses `BackgroundAlpha` as `feDisplacementMap`'s primary input in an unavailable nested new scope, then maps the resulting alpha channel into blue with `feColorMatrix`. If the renderer incorrectly reads the opaque outer backdrop alpha, blue appears; the expected result remains the untouched outer red backdrop.
- Runtime Go execution and independent renderer comparison remain pending; Phase C remains OPEN.

### C5 unavailable nested BackgroundAlpha in feBlend (2026-12-15)

- Added `TestUnavailableNestedNewScopeBlendDoesNotReadAncestorBackgroundAlpha` to `background_filter_inputs_test.go`.
- The fixture enters an empty-region nested `enable-background="new"` scope and blends a blue SourceGraphic with `BackgroundAlpha` using multiply. Transparent-black fallback must preserve blue; incorrectly reading the opaque ancestor's alpha-only surface would turn the result black.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 unavailable nested BackgroundAlpha in feComposite (2026-12-15)

- Added `TestUnavailableNestedNewScopeCompositeDoesNotReadAncestorBackgroundAlpha` to `background_filter_inputs_test.go`.
- The SVG-level fixture applies `feComposite operator="in"` with `BackgroundAlpha` as the second input inside an empty-region nested `enable-background="new"` scope. The expected output is the untouched outer red backdrop; any blue contribution would indicate an incorrect fallback to the opaque ancestor alpha.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 unavailable nested BackgroundAlpha in feMerge (2026-12-15)

- Added `TestUnavailableNestedNewScopeMergeDoesNotReadAncestorBackgroundAlpha` to `background_filter_inputs_test.go`.
- The filter merges the blue SourceGraphic followed by a `feMergeNode` that explicitly reads BackgroundAlpha inside an empty-region nested `enable-background="new"` scope. The expected output remains blue; an incorrectly borrowed opaque ancestor alpha surface would visibly replace/tint it.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 mixed unavailable BackgroundImage and BackgroundAlpha nodes in feMerge (2026-12-15)

- Added `TestUnavailableNestedNewScopeMergeDoesNotReadAncestorBackgroundImageOrAlpha` to `background_filter_inputs_test.go`.
- A single `feMerge` consumes SourceGraphic followed by both backdrop inputs inside an empty-region nested new scope. The output must remain the original blue source; neither backdrop input may fall through to the opaque red ancestor.
- This checks the combined multi-node path and ordering, complementing the isolated BackgroundAlpha merge regression. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 unavailable nested BackgroundAlpha inside an feImage-referenced SVG target (2026-12-15)

- Added `TestNestedFeImageUnavailableNewScopeDoesNotReadCallerBackgroundAlpha` to `background_filter_inputs_test.go`.
- The caller filter's `feImage` references an SVG group whose own filter reads BackgroundAlpha inside an explicitly empty nested `enable-background="new"` scope. The caller has an available opaque red backdrop.
- The expected final image remains red: the nested target's nearest unavailable new scope must yield transparent BackgroundAlpha rather than falling through to the caller's available backdrop. This tests scope isolation across the SVG-fragment rendering boundary, not an `in` input on `feImage` itself.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 unavailable nested BackgroundImage and BackgroundAlpha inside an feImage target (2026-12-15)

- Added `TestNestedFeImageUnavailableNewScopeDoesNotReadCallerBackgroundImageOrAlpha` to `background_filter_inputs_test.go`.
- The referenced SVG target applies two sequential `feComposite operator="in"` operations, first reading BackgroundImage and then BackgroundAlpha, while its nearest `enable-background="new"` region is explicitly empty.
- The caller has an available opaque red backdrop. The final output must remain red, proving the nested target cannot borrow either caller backdrop input across the feImage SVG-fragment boundary.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 caller backdrop snapshot after nested feImage and subsequent primitives (2026-12-15)

- Added `TestNestedFeImageFollowupPrimitivesKeepCallerBackdropSnapshot` to `background_filter_inputs_test.go`.
- The caller filter evaluates a nested `feImage` target whose own filter reads BackgroundAlpha, then continues with two caller-side `feComposite` primitives that read BackgroundImage and BackgroundAlpha in sequence.
- The expected final alpha is approximately 144, derived from the nested half-alpha image and the caller's original half-alpha backdrop inputs. This verifies that nested fragment evaluation does not replace the caller's pinned backdrop snapshot before later primitives execute.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 nested feImage BackgroundAlpha snapshot allocation failure and retry (2026-12-15)

- Added `TestNestedFeImageBackgroundAlphaSnapshotAllocationFailureReleasesOuterAndNestedSurfacesForRetry`.
- The budget boundary permits the outer `feImage` output and nested `SourceGraphic`, but rejects allocation of the nested Filter's `BackgroundAlpha` snapshot itself. This isolates an earlier failure point than the existing late-primitive cleanup cases.
- The regression checks destination transactionality, release of outer and nested temporary surfaces, restoration of the caller background and reference stacks, and a successful retry after restoring capacity.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 nested feImage BackgroundImage-first partial input allocation rollback (2026-12-15)

- Added `TestNestedFeImageBackgroundImageThenAlphaAllocationFailureReleasesScopesForRetry`.
- The nested Filter first consumes the caller's pinned `BackgroundImage` in an `feBlend`, successfully producing its first primitive output. The following `feComposite` requests `BackgroundAlpha`; the temporary-pixel budget is set so this alpha snapshot allocation fails at that point.
- The regression verifies transactional destination behavior, release of the outer feImage/nested Filter reservations, restoration of the caller background and reference stacks, backdrop immutability, and successful retry using the same graph after restoring capacity.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.

### C5 nested feImage dual-input cache refresh after a late failure (2026-12-15)

- Added `TestNestedFeImageDualBackdropCacheRefreshesAfterLateFailure`.
- The nested Filter reads `BackgroundImage`, derives and reads `BackgroundAlpha`, and successfully produces both intermediate primitive results before a later `feFlood` output allocation fails.
- After confirming rollback and cleanup, the test mutates both the caller backdrop color and alpha, removes the failing primitive, and retries the same nested feImage graph. The expected opaque green result proves the retry does not reuse the previous invocation's borrowed BackgroundImage or derived BackgroundAlpha snapshot.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Snapshot restore across a nested new scope (2026-12-15)

- Added `background_snapshot_restore_nested_scope_test.go` to exercise the snapshot stack when a normal `enable-background:new` frame is pushed above a private snapshot.
- An out-of-order snapshot restore must leave the nested frame active and preserve the owner, snapshot, and child surfaces plus their shared-budget reservations. After the child exits, retrying the same closure must release only the snapshot and reinstate the original owner.
- This complements the existing nested-snapshot restore test and guards deferred cleanup across mixed frame types. Runtime Go validation and independent renderer comparison remain outstanding; Phase C remains OPEN.


### Snapshot restore across a nested accumulate scope (2026-12-15)

- Added `background_snapshot_restore_accumulate_scope_test.go` to cover deferred cleanup when `enable-background:accumulate` shares the private snapshot's surface.
- An out-of-order snapshot restore must leave the accumulate frame active, preserve its aliased surface, and keep the original owner isolated. Once the child frame exits, retrying the restore closure releases the snapshot allocation and restores the original owner.
- This complements the nested `enable-background:new` mixed-frame regression. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.


### Snapshot restore across mixed accumulate/new descendants (2026-12-15)

- Added `background_snapshot_restore_mixed_descendants_test.go` to exercise a private snapshot with two different descendant frame types: a sharing `accumulate` frame and an independently allocated `new` frame.
- The regression retries the snapshot restore at each stack depth, proving it remains deferred until all descendants have unwound and that the shared snapshot surface is not released prematurely.
- It verifies private versus aliased surfaces, reservation counts after each unwind, and complete cleanup. Runtime Go validation and independent renderer comparison remain pending; Phase C remains OPEN.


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


### Transformed region survives private snapshot publication (2026-12-15)

- Added `background_snapshot_transformed_region_test.go` with `TestBackgroundSnapshotPreservesTransformedRegionAndPublishedPixels`.
- The fixture configures a rotated, translated explicit `enable-background:new` region, publishes a full-surface foreground layer, and verifies that only pixel centers inside the transformed user-space region enter the owner backdrop.
- It then pushes a private snapshot and checks that the snapshot retains the exact region transform, inverse, clipped device bounds, and pixel-membership behavior, while preserving the already-published alpha pixels.
- The test also verifies snapshot restoration and complete temporary-surface budget cleanup. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Transformed nested feImage with explicit Background region (2026-12-15)

- Added `background_transformed_nested_feimage_explicit_region_snapshot_test.go` with `TestTransformedNestedFeImageExplicitBackgroundRegionPreservesCallerSnapshot`.
- The fixture references a rotated nested SVG viewport through `feImage`; that target owns an explicit `enable-background:new` region and an inner Filter that reads BackgroundImage.
- A caller-side Filter then consumes the nested image together with its own BackgroundAlpha. The regression compares the nested-read and control renders: caller snapshot alpha must remain identical at every pixel, while the nested explicit-region read must visibly affect the referenced image.
- Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Snapshot copy enforces explicit Background region (2026-12-15)

- Source audit found that `pushBackgroundSnapshot` copied the entire owner surface even when the owner had an explicit `enable-background:new` region. Snapshot metadata retained the region transform, but pixels outside that region were still physically present in the private surface. This relied on every downstream consumer reapplying the region predicate and weakened the isolation boundary.
- Updated snapshot copying to skip owner pixels for which `backgroundPixelInRegion` is false. Regionless snapshots retain the existing full-surface copy behavior.
- Added `background_snapshot_explicit_region_copy_test.go` with `TestBackgroundSnapshotCopiesOnlyPixelsInsideExplicitRegion`. The test deliberately poisons the owner surface outside the declared region and verifies the snapshot contains only in-region pixels, then checks restoration and complete temporary-pixel cleanup.
- The source change and regression are committed; local Go execution and independent SVG renderer comparison remain pending. Phase C remains OPEN.


### Nested snapshots reapply transformed explicit-region clipping (2026-12-15)

- Added `background_nested_snapshot_transformed_region_isolation_test.go` with `TestNestedBackgroundSnapshotsReapplyTransformedExplicitRegion`.
- The regression configures a rotated explicit Background region, creates an outer private snapshot, then deliberately poisons the outer snapshot outside that region before creating a second nested snapshot. The inner snapshot must still contain only pixels accepted by the inherited transformed region.
- It also checks region transform/inverse/device-bound metadata at both snapshot levels, stack restoration order, and complete temporary-surface cleanup. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Transformed-region snapshot isolation through accumulate descendants (2026-12-15)

- Added `background_accumulate_child_transformed_snapshot_isolation_test.go` with `TestNestedSnapshotFromAccumulateChildRetainsTransformedRegionIsolation`.
- The regression creates an owner with a rotated explicit Background region, snapshots it, enters a sharing `accumulate` descendant, and deliberately writes an out-of-region pixel through the shared surface alias. A further nested snapshot created from that descendant must resolve the nearest `new` frame, preserve its transformed region metadata, and exclude the injected pixel.
- It verifies stack restoration through inner snapshot, accumulate child, outer snapshot, and owner, with all temporary surface reservations released. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Nested snapshot captures completed accumulate publication (2026-12-15)

- Added `background_accumulate_publication_nested_snapshot_test.go` with `TestNestedSnapshotFromAccumulateChildCapturesPublishedRegionContribution`.
- The regression starts from a transformed explicit-region owner, creates an outer private snapshot, publishes an in-region foreground contribution through a sharing `accumulate` child, and then creates another nested snapshot from that child.
- It verifies publication advances the owning frame generation, the nested snapshot captures the completed in-region contribution at that generation, out-of-region contribution pixels remain excluded, and restoring the nested scopes does not publish the private contribution into the original owner. All temporary surface reservations must return to zero. Runtime Go execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Allocation failure after accumulate publication preserves retry state (2026-12-15)

- Added `background_nested_snapshot_published_accumulate_failure_retry_test.go` with `TestNestedSnapshotAllocationFailurePreservesPublishedAccumulateGenerationForRetry`.
- The test publishes a contribution through an `accumulate` child of an outer private snapshot, records the updated generation and Pattern cache entries, then forces a nested snapshot allocation failure by exhausting the temporary-pixel budget.
- It verifies the failure leaves the active stack, published pixels, generation, and existing Pattern cache tiles intact. After restoring the reservation baseline, retry must create a nested snapshot containing the same published contribution and generation; unwinding must not leak that private contribution into the original owner. Runtime Go execution remains pending; Phase C remains OPEN.


### Accumulate generation invalidates stale Pattern fast paths (2026-12-15)

- Added `background_accumulate_pattern_cache_generation_invalidation_test.go` with `TestAccumulatePublicationInvalidatesOnlyStalePatternGeneration`.
- The test creates a Pattern tile and fast-path owner for the original Background generation, publishes a contribution through an `accumulate` scope, and requests the corresponding tile for the new generation.
- It verifies the old entry and fast-path reference are released, the new-generation tile remains cached, the replaced tile's temporary-pixel reservation is reclaimed, and leaving the accumulate scope preserves the ancestor's current-generation entry. Final cleanup must release all resources. Phase C remains OPEN; runtime Go validation is pending.


### Repeated accumulate publications reclaim every prior Pattern generation (2026-12-15)

- Added `background_repeated_accumulate_pattern_generation_reclamation_test.go` with `TestRepeatedAccumulatePublicationsReclaimEachPriorPatternGeneration`.
- The test performs three consecutive `accumulate` publications against one ancestor Background frame. After each generation advance, it requests the same contextual Pattern definition and verifies the preceding cache entry and fast-path owner are invalidated, the replacement tile is distinct, and cache/reservation accounting remains bounded to one live tile.
- Each scope restore must retain the ancestor's latest generation. Final cache and Background cleanup must return all temporary pixels to zero. Phase C remains OPEN; runtime Go validation is pending.


### Sibling Background scopes retain isolated Pattern cache identities (2026-12-15)

- Added `background_sibling_scope_pattern_cache_isolation_test.go` with `TestSiblingBackgroundScopesKeepPatternCacheIdentityIsolated`.
- Two sequential sibling `new` scopes deliberately begin at the same generation and request the same Pattern definition and raster bounds. Their frame identity must still produce distinct cache entries and tiles.
- Leaving either sibling must release only that sibling's tile and fast-path owner. The root frame's cache entry, tile, generation, and fast path must remain reusable across both sibling traversals. Final cleanup verifies all reservations are released.
- This adds sibling-scope coverage alongside the existing nested-scope and repeated-generation tests. Phase C remains OPEN; runtime Go validation is pending.


### C3 static Pattern definition ownership across nested feImage Filter failure and retry (2026-12-15)

- Added `background_feimage_static_pattern_definition_lifecycle_test.go` with `TestNestedFeImageFailureAndRetryRetainStaticPatternDefinition`.
- Builds a pre-rasterized static Pattern definition, then renders an internal-fragment `feImage` target whose source uses that Pattern and whose nested Filter first fails on an injected unsupported primitive. The same target graph is repaired and retried without rebuilding or releasing the Pattern definitions.
- Asserts the static tile and its pixel reservation remain owned across the nested failure and successful retry, recursion stacks unwind, contextual-cache close does not release static Pattern pixels, and the Pattern definition release finally returns the budget to zero.
- Source-level regression coverage only. Go execution, `go vet`, and independent SVG 1.1 renderer comparison remain pending.


### C3 resource rollback — linearRGB feDisplacementMap (2026-12-15)

- Added filter_displacement_map_linear_rgb_allocation_failure_test.go.
- The first test constrains the temporary-surface budget so SourceGraphic and the first converted input fit, but allocation of the second converted input fails. It verifies the first conversion is released, accounting returns to baseline, the Filter recursion stack is cleared, and the destination is unchanged.
- The second test permits SourceGraphic and both converted inputs, then rejects the primitive output allocation. It verifies both conversions are released and the same atomicity/accounting invariants hold.
- Both tests retry the same filter in sRGB using the remaining budget and assert a successful opaque result. This covers both cleanup edges in the feDisplacementMap linearRGB path; runtime Go execution and independent SVG renderer comparison remain pending.


### C3 resource rollback — linearRGB feDropShadow promoted output (2026-12-15)

- Added filter_dropshadow_linear_rgb_input_allocation_failure_test.go.
- The 2×2 budget allows SourceGraphic, the initial DropShadow output, and its alpha surface (which is promoted to the primitive output), then rejects allocation of the additional linearRGB source-conversion surface.
- The test checks that the promoted output is released on this failure path, all temporary-pixel reservations return to baseline, the Filter recursion stack unwinds, and the destination is byte-for-byte unchanged.
- A same-budget sRGB retry must succeed and produce opaque output. Runtime Go execution and independent SVG renderer comparison remain pending.


### C3 resource rollback — linearRGB feMerge scratch allocation (2026-12-15)

- Added filter_merge_linear_rgb_scratch_allocation_failure_test.go.
- The 2×2 fixture allows SourceGraphic and the feMerge output allocation, then exhausts the remaining temporary-pixel budget before allocation of the reusable linearRGB input scratch surface.
- The regression checks that the pending output is released despite the scratch allocation failing after it, temporary-pixel accounting returns to baseline, the Filter recursion stack is cleared, and the destination is byte-for-byte unchanged.
- A same-budget sRGB retry must succeed without a conversion scratch surface. Runtime Go execution and independent SVG renderer comparison remain pending.


### C3 resource rollback — linearRGB feGaussianBlur scratch allocation (2026-12-15)

- Added filter_gaussian_blur_linear_rgb_scratch_allocation_failure_test.go.
- The 2×2 fixture permits SourceGraphic, the linearRGB converted input, and the primitive output, then exhausts the budget before allocation of the extra scratch surface required for a two-axis blur.
- The regression verifies the output and converted input reservations are released, the budget returns to baseline, Filter recursion state is cleared, and the destination is unchanged. A same-budget sRGB retry must succeed because it does not require the converted input surface.
- Runtime Go execution and independent SVG renderer comparison remain pending.


### C3 resource rollback — single-input color primitives and morphology scratch (2026-12-15)

- Added filter_linear_rgb_single_input_allocation_failure_test.go. Its shared fixture covers feColorMatrix (saturate), feComponentTransfer, and feConvolveMatrix (identity kernel) with a budget that admits SourceGraphic and the linearRGB converted input but rejects the primitive output. It verifies input scratch release, budget baseline restoration, Filter stack cleanup, destination atomicity, and successful same-budget sRGB retries.
- Added filter_morphology_linear_rgb_scratch_allocation_failure_test.go. The 2×2 fixture admits SourceGraphic, converted input, and output but rejects the additional two-axis morphology scratch surface. It verifies all reservations are rolled back and the destination remains unchanged; an sRGB retry succeeds because it does not need the converted input surface.
- Runtime Go execution and independent SVG renderer comparison remain pending.


### C3 resource rollback — fractional feOffset output allocation (2026-12-15)

- Extended filter_linear_rgb_single_input_allocation_failure_test.go with fractional feOffset coverage. Fractional translation activates the linearRGB conversion Surface; the constrained budget then rejects the primitive output allocation.
- The test checks rollback of the converted input, budget baseline restoration, Filter recursion stack cleanup, unchanged destination pixels, and a successful sRGB retry under the same budget.
- Runtime Go execution and independent SVG renderer comparison remain pending.


### C5 descriptive metadata before first feMerge (2026-12-15)

- Extended `filter_metadata_content_test.go` with `TestSVGFilterMetadataBeforeFirstMergePreservesDefaultSourceGraphic`.
- The regression compares a first-primitive `feMerge` containing an `feMergeNode` with omitted `in` against the same graph prefixed by nested descriptive `metadata`. It checks exact pixel equality and the expected opaque source color.
- This specifically protects the special first-`feMerge` default-input path: descriptive metadata must not consume the first-primitive position, and the omitted merge-node input must still resolve to `SourceGraphic`.
- This is source-level coverage only. Runtime Go tests, `go vet`, full-suite validation, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Next implementation slice — nested feImage + feMerge primitive-region propagation (2026-12-16)

Status: planned; Phase C remains OPEN.

The next code increment is a focused SVG-level regression for the interaction between an internal-fragment `feImage`, a nested Filter that reads `BackgroundAlpha`, an outer `feMerge` that also reads `BackgroundImage`, and the merge primitive's explicit subregion.

Implementation sequence:

1. Start from the existing nested-fragment Filter/feMerge fixture rather than creating a parallel test harness.
2. Constrain the outer `feMerge` with explicit user-space `x`, `y`, `width`, and `height` smaller than the filter region.
3. Verify the nested named-image contribution is present inside the merge subregion and absent outside it.
4. Verify pixels outside the subregion retain the prior sibling backdrop, including both color and alpha; do not accept a result that merely clips the final visible target while allowing the named result to leak.
5. Add a failure/retry variant only if the new path allocates a previously untested surface or exposes a cleanup gap. Preserve the shared temporary-surface budget and caller snapshot invariants.
6. Record exact focused test commands and independent-renderer parity status. Source additions alone do not close C3.

Acceptance gate: focused nested-feImage/feMerge/background tests, `go test ./...`, `go vet ./...`, and comparison against an independent SVG 1.1 renderer. GitHub Actions runner-allocation failures remain waived for feature progress only; they are not test-pass evidence.


### Nested feImage + feMerge primitive-subregion regression authored (2026-12-16)

- Added `background_nested_feimage_femerge_primitive_subregion_test.go`.
- The SVG fixture evaluates a referenced nested target whose Filter consumes `BackgroundAlpha`, then merges that named `feImage` result with the outer `BackgroundImage`.
- The outer `feMerge` declares a user-space subregion smaller than the filter region. Pixel assertions require the nested merge contribution to appear only inside that subregion; all excluded pixels must retain the preceding half-alpha red sibling backdrop.
- This is authored source-level regression coverage only. The test has not been executed, so compile status, exact pixel expectations, focused/full Go results, and independent-renderer parity remain unverified. Phase C remains OPEN.


### First-primitive feMerge default input + BackgroundImage subregion regression (2026-12-16)

- Added `filter_first_merge_implicit_source_background_subregion_render_test.go`.
- Covers a first-primitive `feMerge` whose first `feMergeNode` omits `in` (therefore defaults to `SourceGraphic`) and whose second node explicitly reads `BackgroundImage`.
- The merge declares a strict user-space subregion. Pixels inside must show the opaque blend of the source graphic and the half-alpha backdrop; pixels outside must remain the unchanged half-alpha backdrop.
- This complements the nested-fragment case by exercising first-primitive default input resolution and backdrop discovery together. The test is authored but not executed; compile/runtime behavior and renderer parity remain unverified. Phase C remains OPEN.


### feMerge node ordering + transparent final input within explicit subregion (2026-12-16)

- Added `filter_merge_ordered_alpha_subregion_render_test.go`.
- Combines ordered alpha compositing of three named inputs (half-alpha red, half-alpha blue, fully transparent lime) with an explicit user-space primitive subregion.
- The in-region expected premultiplied pixel remains approximately (64, 0, 128, 191): the final transparent node must not erase earlier contributions, and node order must remain observable.
- Every pixel outside the declared merge subregion must remain transparent. This joins previously separate alpha-order and region-clipping coverage.
- Source-level regression only; runtime Go execution and independent SVG renderer parity are pending. Phase C remains OPEN.


### feMerge omitted node input defaults to previous result under subregion (2026-12-16)

- Added `filter_merge_omitted_node_current_subregion_render_test.go`.
- The first primitive creates a named half-alpha blue result. A subsequent `feMergeNode` omits `in`, so it must consume the immediately preceding result (the current primitive result), then composites an explicit `BackgroundAlpha` node.
- The merge is constrained to a smaller explicit user-space subregion. The test checks the expected alpha accumulation and blue-dominant composite inside, with transparent pixels outside.
- This distinguishes the first-primitive omitted-node default (`SourceGraphic`) from the later-primitive omitted-node default (previous result/current).
- Source-level test only; execution and independent renderer parity are not yet verified. Phase C remains OPEN.


- Follow-up maintenance: aligned the new regression with the repository's established `renderDocument(strings.NewReader(...), dst)` test harness rather than assuming an exported byte-slice `Render` API. Runtime execution is still pending.


- Follow-up assertion correction: the omitted-node subregion fixture has a half-alpha red sibling backdrop in an `enable-background` scope. Pixels outside the merge subregion must therefore preserve that backdrop (rather than be transparent); the regression now asserts the unchanged red/alpha backdrop outside and the blue-dominant accumulated result inside. Runtime execution remains pending.


### feMerge fractional negative primitive subregion clipping (2026-12-16)

- Added `filter_merge_fractional_negative_subregion_render_test.go`.
- Exercises an explicit user-space `feMerge` primitive region with a negative fractional x origin and fractional y/width/height, intersected with a separately fractional filter region.
- The regression asserts that visible output is confined to the conservative raster bounds of the intersection and that no pixels leak beyond the clipped region.
- This extends the existing fractional/negative clipping coverage from lighting primitives to the merge primitive specifically. Source-level only; runtime execution and independent renderer parity remain pending. Phase C remains OPEN.


### Chained feComposite + feBlend named subregions (2026-12-16)

- Added `filter_composite_blend_chained_named_subregions_render_test.go`.
- The fixture creates separated left/right named inputs, combines them with `feComposite operator="over"`, then consumes the named composite result and the right input in `feBlend`.
- Pixel assertions verify both separated contributions survive the chain and the gap between their input regions remains transparent. This exercises multi-input region propagation across consecutive primitives rather than testing each primitive in isolation.
- Source-level regression only; runtime Go execution and independent renderer parity remain pending. Phase C remains OPEN.


### feComposite arithmetic constant with fractional primitive bounds (2026-12-16)

- Added `filter_composite_arithmetic_fractional_subregion_render_test.go`.
- Uses disjoint named input bounds with arithmetic `k4=0.25`, proving the constant term remains visible throughout the explicit primitive subregion even where neither input contributes.
- The primitive region has fractional x/y/width/height. Pixel assertions check the conservative rasterized subregion and ensure no output leaks outside it.
- This complements the existing integer-bound arithmetic constant and disjoint-input tests. Source-level regression only; runtime Go execution and independent renderer parity remain pending. Phase C remains OPEN.
