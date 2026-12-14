# SVG Filter Background Inputs — Phase C Plan

Status: implementation in progress. C1 and C2 implementation are present; C3 compositor-boundary regression coverage has started. Runtime Go execution and independent-renderer comparison remain outstanding.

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
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage and multi-level feImage failure/retry fixtures listed in the C3 entries above | Source assertions present; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Translucent Pattern BackgroundImage snapshot | `background_pattern_translucent_background_image_snapshot_test.go` (`TestBackgroundImageReadsTranslucentPatternTilesAndGaps`) | BackgroundImage consumption of half-alpha Pattern marks and transparent gaps; runtime pending |
| Pattern combined BackgroundAlpha + BackgroundImage | `background_pattern_dual_background_inputs_snapshot_test.go` (`TestPatternBackdropSupportsCombinedBackgroundAlphaAndImageInputs`) | Both backdrop inputs consumed in one Filter graph; single-input controls and transparent gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |
| Sheared nested-viewBox Pattern backdrop | `background_sheared_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesShearedPatternInNestedViewBox`) | Sheared target, percentage tile geometry and BackgroundAlpha marks/gaps; runtime pending |
| Rotated nested-viewBox Pattern backdrop | `background_rotated_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesRotatedPatternInNestedViewBox`) | Rotated target, percentage tile geometry and final-location BackgroundAlpha samples; runtime pending |
| Sheared nested-viewBox Pattern backdrop | `background_sheared_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesShearedPatternInNestedViewBox`) | Sheared target, percentage tile geometry, BackgroundAlpha marks/gaps covered; runtime pending |
| Rotated nested-viewBox Pattern backdrop | `background_rotated_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesRotatedPatternInNestedViewBox`) | Rotated target, percentage tile geometry, final-location BackgroundAlpha samples covered; runtime pending |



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


- Added `background_nested_viewport_pattern_percentage_snapshot_test.go` with `TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`.
- A root-defined user-space Pattern is referenced inside a nested SVG with a non-zero-origin `viewBox`. Its percentage tile width/height resolve against the active nested viewport, and its half-transparent marks are captured by the nested `enable-background="new"` scope.
- A following Filter consumes BackgroundAlpha; exact pixel assertions distinguish repeated painted columns from transparent Pattern tile gaps after viewBox scaling.
- This joins Pattern percentage resolution and C3 backdrop publication in one renderer integration fixture. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 use / Pattern contribution audit (2026-12-15)

Current explicit renderer-boundary fixtures:
- `background_filter_compositor_test.go`: opaque direct `<use>` instance and opaque Pattern paint contributions.
- `background_use_transformed_instance_snapshot_test.go`: transformed `<use>` with a half-transparent referenced target; exact pixels distinguish single from duplicate backdrop publication.
- `background_pattern_translucent_contribution_snapshot_test.go`: repeated translucent Pattern marks with transparent tile gaps; the following Filter reads the captured alpha.
- `background_symbol_use_accumulate_snapshot_test.go`: symbol `viewBox` instantiated through `<use>` inside nested `accumulate` and published once to the outer backdrop.
- `background_nested_viewport_pattern_percentage_snapshot_test.go`: percentage-based Pattern geometry resolved in a non-zero-origin nested viewBox and consumed through BackgroundAlpha.

Coverage boundaries still open:
- The C3 contribution fixtures use local in-document references. External document/resource fetching is not part of the current implementation contract.
- A `<use>` that instantiates a `symbol` with a non-trivial `viewBox` inside a nested `accumulate` group is now covered by `background_symbol_use_accumulate_snapshot_test.go`; runtime and renderer parity remain pending.
- Nested-viewBox percentage Pattern contribution is covered by `background_nested_viewport_pattern_percentage_snapshot_test.go`; sheared and rotated targets are covered by `background_sheared_nested_viewport_pattern_snapshot_test.go` and `background_rotated_nested_viewport_pattern_snapshot_test.go`. These remain source-level fixtures pending runtime and renderer parity.
- These are explicit integration-coverage gaps, not claims that the renderer supports or rejects every corresponding SVG combination.

## C3 integration acceptance matrix (2026-12-15)

This matrix records source-level fixture coverage, not runtime acceptance. A listed fixture is evidence that a regression scenario has been authored; it is not evidence that the test currently passes.

| Boundary / invariant | Current source-level coverage | Acceptance state |
|---|---|---|
| Prior-sibling capture and painter order | `background_alpha_filter_graph_test.go`, `background_three_stage_refreshed_alpha_filters_test.go`, `background_three_stage_alternating_alpha_image_filters_test.go` | Fixtures present; runtime pending |
| BackgroundAlpha and BackgroundImage lookup, shared region/cache | `background_alpha_repeated_lookup_cache_test.go`, `background_alpha_filter_budget_reuse_test.go`, `background_image_region_mask_intersection_test.go`, `background_alpha_region_mask_intersection_test.go` | Fixtures present; runtime pending |
| accumulate publication through group opacity, Mask and ClipPath | `background_accumulate_group_mask_clip_snapshot_test.go` | Fixture present; runtime pending |
| Independent and combined Mask / ClipPath / filter-region intersection | `background_alpha_image_mask_clip_intersection_test.go`, `background_inputs_filter_mask_clip_composition_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage and multi-level feImage failure/retry fixtures listed in the C3 entries above | Source assertions present; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |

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


- Added `background_sheared_nested_viewport_pattern_snapshot_test.go` with `TestBackgroundCapturePublishesShearedPatternInNestedViewBox`.
- The Pattern uses percentage tile geometry in a non-zero-origin nested viewBox; its painted target is sheared while a following Filter consumes BackgroundAlpha.
- Pixel assertions sample well inside the expected sheared Pattern marks and transparent tile gaps, checking that the transformed paint contribution—not an untransformed intermediate—is published to the backdrop.
- Source-level regression only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 nested-viewBox percentage Pattern backdrop publication (2026-12-15)

- Added `background_nested_viewport_pattern_percentage_snapshot_test.go` with `TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`.
- A root-defined user-space Pattern is referenced inside a nested SVG with a non-zero-origin `viewBox`. Its percentage tile width/height resolve against the active nested viewport, and its half-transparent marks are captured by the nested `enable-background="new"` scope.
- A following Filter consumes BackgroundAlpha; exact pixel assertions distinguish repeated painted columns from transparent Pattern tile gaps after viewBox scaling.
- This joins Pattern percentage resolution and C3 backdrop publication in one renderer integration fixture. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 use / Pattern contribution audit (2026-12-15)

Current explicit renderer-boundary fixtures:
- `background_filter_compositor_test.go`: opaque direct `<use>` instance and opaque Pattern paint contributions.
- `background_use_transformed_instance_snapshot_test.go`: transformed `<use>` with a half-transparent referenced target; exact pixels distinguish single from duplicate backdrop publication.
- `background_pattern_translucent_contribution_snapshot_test.go`: repeated translucent Pattern marks with transparent tile gaps; the following Filter reads the captured alpha.
- `background_symbol_use_accumulate_snapshot_test.go`: symbol `viewBox` instantiated through `<use>` inside nested `accumulate` and published once to the outer backdrop.
- `background_nested_viewport_pattern_percentage_snapshot_test.go`: percentage-based Pattern geometry resolved in a non-zero-origin nested viewBox and consumed through BackgroundAlpha.

Coverage boundaries still open:
- The C3 contribution fixtures use local in-document references. External document/resource fetching is not part of the current implementation contract.
- A `<use>` that instantiates a `symbol` with a non-trivial `viewBox` inside a nested `accumulate` group is now covered by `background_symbol_use_accumulate_snapshot_test.go`; runtime and renderer parity remain pending.
- Nested-viewBox percentage Pattern contribution is covered by `background_nested_viewport_pattern_percentage_snapshot_test.go`; sheared and rotated targets are covered by `background_sheared_nested_viewport_pattern_snapshot_test.go` and `background_rotated_nested_viewport_pattern_snapshot_test.go`. Both remain source-level fixtures pending runtime and independent-renderer parity.
- These are explicit integration-coverage gaps, not claims that the renderer supports or rejects every corresponding SVG combination.

## C3 integration acceptance matrix (2026-12-15)

This matrix records source-level fixture coverage, not runtime acceptance. A listed fixture is evidence that a regression scenario has been authored; it is not evidence that the test currently passes.

| Boundary / invariant | Current source-level coverage | Acceptance state |
|---|---|---|
| Prior-sibling capture and painter order | `background_alpha_filter_graph_test.go`, `background_three_stage_refreshed_alpha_filters_test.go`, `background_three_stage_alternating_alpha_image_filters_test.go` | Fixtures present; runtime pending |
| BackgroundAlpha and BackgroundImage lookup, shared region/cache | `background_alpha_repeated_lookup_cache_test.go`, `background_alpha_filter_budget_reuse_test.go`, `background_image_region_mask_intersection_test.go`, `background_alpha_region_mask_intersection_test.go` | Fixtures present; runtime pending |
| accumulate publication through group opacity, Mask and ClipPath | `background_accumulate_group_mask_clip_snapshot_test.go` | Fixture present; runtime pending |
| Independent and combined Mask / ClipPath / filter-region intersection | `background_alpha_image_mask_clip_intersection_test.go`, `background_inputs_filter_mask_clip_composition_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage and multi-level feImage failure/retry fixtures listed in the C3 entries above | Source assertions present; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |
| Sheared nested-viewBox Pattern backdrop | `background_sheared_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesShearedPatternInNestedViewBox`) | Sheared target, percentage tile geometry, BackgroundAlpha marks/gaps covered; runtime pending |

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


- Added `background_nested_viewport_pattern_percentage_snapshot_test.go` with `TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`.
- A root-defined user-space Pattern is referenced inside a nested SVG with a non-zero-origin `viewBox`. Its percentage tile width/height resolve against the active nested viewport, and its half-transparent marks are captured by the nested `enable-background="new"` scope.
- A following Filter consumes BackgroundAlpha; exact pixel assertions distinguish repeated painted columns from transparent Pattern tile gaps after viewBox scaling.
- This joins Pattern percentage resolution and C3 backdrop publication in one renderer integration fixture. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 use / Pattern contribution audit (2026-12-15)

Current explicit renderer-boundary fixtures:
- `background_filter_compositor_test.go`: opaque direct `<use>` instance and opaque Pattern paint contributions.
- `background_use_transformed_instance_snapshot_test.go`: transformed `<use>` with a half-transparent referenced target; exact pixels distinguish single from duplicate backdrop publication.
- `background_pattern_translucent_contribution_snapshot_test.go`: repeated translucent Pattern marks with transparent tile gaps; the following Filter reads the captured alpha.
- `background_symbol_use_accumulate_snapshot_test.go`: symbol `viewBox` instantiated through `<use>` inside nested `accumulate` and published once to the outer backdrop.
- `background_nested_viewport_pattern_percentage_snapshot_test.go`: percentage-based Pattern geometry resolved in a non-zero-origin nested viewBox and consumed through BackgroundAlpha.

Coverage boundaries still open:
- The C3 contribution fixtures use local in-document references. External document/resource fetching is not part of the current implementation contract.
- A `<use>` that instantiates a `symbol` with a non-trivial `viewBox` inside a nested `accumulate` group is now covered by `background_symbol_use_accumulate_snapshot_test.go`; runtime and renderer parity remain pending.
- Nested-viewBox percentage Pattern contribution is covered by `background_nested_viewport_pattern_percentage_snapshot_test.go`; sheared and rotated targets are covered by `background_sheared_nested_viewport_pattern_snapshot_test.go` and `background_rotated_nested_viewport_pattern_snapshot_test.go`. Both remain source-level fixtures pending runtime and independent-renderer parity.
- These are explicit integration-coverage gaps, not claims that the renderer supports or rejects every corresponding SVG combination.

## C3 integration acceptance matrix (2026-12-15)

This matrix records source-level fixture coverage, not runtime acceptance. A listed fixture is evidence that a regression scenario has been authored; it is not evidence that the test currently passes.

| Boundary / invariant | Current source-level coverage | Acceptance state |
|---|---|---|
| Prior-sibling capture and painter order | `background_alpha_filter_graph_test.go`, `background_three_stage_refreshed_alpha_filters_test.go`, `background_three_stage_alternating_alpha_image_filters_test.go` | Fixtures present; runtime pending |
| BackgroundAlpha and BackgroundImage lookup, shared region/cache | `background_alpha_repeated_lookup_cache_test.go`, `background_alpha_filter_budget_reuse_test.go`, `background_image_region_mask_intersection_test.go`, `background_alpha_region_mask_intersection_test.go` | Fixtures present; runtime pending |
| accumulate publication through group opacity, Mask and ClipPath | `background_accumulate_group_mask_clip_snapshot_test.go` | Fixture present; runtime pending |
| Independent and combined Mask / ClipPath / filter-region intersection | `background_alpha_image_mask_clip_intersection_test.go`, `background_inputs_filter_mask_clip_composition_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage and multi-level feImage failure/retry fixtures listed in the C3 entries above | Source assertions present; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |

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


- Added `background_sheared_nested_viewport_pattern_snapshot_test.go` with `TestBackgroundCapturePublishesShearedPatternInNestedViewBox`.
- The Pattern uses percentage tile geometry in a non-zero-origin nested viewBox; its painted target is sheared while a following Filter consumes BackgroundAlpha.
- Pixel assertions sample well inside the expected sheared Pattern marks and transparent tile gaps, checking that the transformed paint contribution—not an untransformed intermediate—is published to the backdrop.
- Source-level regression only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 nested-viewBox percentage Pattern backdrop publication (2026-12-15)

- Added `background_nested_viewport_pattern_percentage_snapshot_test.go` with `TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`.
- A root-defined user-space Pattern is referenced inside a nested SVG with a non-zero-origin `viewBox`. Its percentage tile width/height resolve against the active nested viewport, and its half-transparent marks are captured by the nested `enable-background="new"` scope.
- A following Filter consumes BackgroundAlpha; exact pixel assertions distinguish repeated painted columns from transparent Pattern tile gaps after viewBox scaling.
- This joins Pattern percentage resolution and C3 backdrop publication in one renderer integration fixture. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 use / Pattern contribution audit (2026-12-15)

Current explicit renderer-boundary fixtures:
- `background_filter_compositor_test.go`: opaque direct `<use>` instance and opaque Pattern paint contributions.
- `background_use_transformed_instance_snapshot_test.go`: transformed `<use>` with a half-transparent referenced target; exact pixels distinguish single from duplicate backdrop publication.
- `background_pattern_translucent_contribution_snapshot_test.go`: repeated translucent Pattern marks with transparent tile gaps; the following Filter reads the captured alpha.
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
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage and multi-level feImage failure/retry fixtures listed in the C3 entries above | Source assertions present; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |
| Sheared nested-viewBox Pattern backdrop | `background_sheared_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesShearedPatternInNestedViewBox`) | Sheared target, percentage tile geometry, BackgroundAlpha marks/gaps covered; runtime pending |
| Rotated nested-viewBox Pattern backdrop | `background_rotated_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesRotatedPatternInNestedViewBox`) | Rotated target, percentage tile geometry, final-location BackgroundAlpha samples covered; runtime pending |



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


- Added `background_nested_viewport_pattern_percentage_snapshot_test.go` with `TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`.
- A root-defined user-space Pattern is referenced inside a nested SVG with a non-zero-origin `viewBox`. Its percentage tile width/height resolve against the active nested viewport, and its half-transparent marks are captured by the nested `enable-background="new"` scope.
- A following Filter consumes BackgroundAlpha; exact pixel assertions distinguish repeated painted columns from transparent Pattern tile gaps after viewBox scaling.
- This joins Pattern percentage resolution and C3 backdrop publication in one renderer integration fixture. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 use / Pattern contribution audit (2026-12-15)

Current explicit renderer-boundary fixtures:
- `background_filter_compositor_test.go`: opaque direct `<use>` instance and opaque Pattern paint contributions.
- `background_use_transformed_instance_snapshot_test.go`: transformed `<use>` with a half-transparent referenced target; exact pixels distinguish single from duplicate backdrop publication.
- `background_pattern_translucent_contribution_snapshot_test.go`: repeated translucent Pattern marks with transparent tile gaps; the following Filter reads the captured alpha.
- `background_symbol_use_accumulate_snapshot_test.go`: symbol `viewBox` instantiated through `<use>` inside nested `accumulate` and published once to the outer backdrop.
- `background_nested_viewport_pattern_percentage_snapshot_test.go`: percentage-based Pattern geometry resolved in a non-zero-origin nested viewBox and consumed through BackgroundAlpha.

Coverage boundaries still open:
- The C3 contribution fixtures use local in-document references. External document/resource fetching is not part of the current implementation contract.
- A `<use>` that instantiates a `symbol` with a non-trivial `viewBox` inside a nested `accumulate` group is now covered by `background_symbol_use_accumulate_snapshot_test.go`; runtime and renderer parity remain pending.
- Nested-viewBox percentage Pattern contribution is covered by `background_nested_viewport_pattern_percentage_snapshot_test.go`; sheared and rotated targets are covered by `background_sheared_nested_viewport_pattern_snapshot_test.go` and `background_rotated_nested_viewport_pattern_snapshot_test.go`. Both remain source-level fixtures pending runtime and independent-renderer parity.
- These are explicit integration-coverage gaps, not claims that the renderer supports or rejects every corresponding SVG combination.

## C3 integration acceptance matrix (2026-12-15)

This matrix records source-level fixture coverage, not runtime acceptance. A listed fixture is evidence that a regression scenario has been authored; it is not evidence that the test currently passes.

| Boundary / invariant | Current source-level coverage | Acceptance state |
|---|---|---|
| Prior-sibling capture and painter order | `background_alpha_filter_graph_test.go`, `background_three_stage_refreshed_alpha_filters_test.go`, `background_three_stage_alternating_alpha_image_filters_test.go` | Fixtures present; runtime pending |
| BackgroundAlpha and BackgroundImage lookup, shared region/cache | `background_alpha_repeated_lookup_cache_test.go`, `background_alpha_filter_budget_reuse_test.go`, `background_image_region_mask_intersection_test.go`, `background_alpha_region_mask_intersection_test.go` | Fixtures present; runtime pending |
| accumulate publication through group opacity, Mask and ClipPath | `background_accumulate_group_mask_clip_snapshot_test.go` | Fixture present; runtime pending |
| Independent and combined Mask / ClipPath / filter-region intersection | `background_alpha_image_mask_clip_intersection_test.go`, `background_inputs_filter_mask_clip_composition_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage and multi-level feImage failure/retry fixtures listed in the C3 entries above | Source assertions present; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |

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


- Added `background_sheared_nested_viewport_pattern_snapshot_test.go` with `TestBackgroundCapturePublishesShearedPatternInNestedViewBox`.
- The Pattern uses percentage tile geometry in a non-zero-origin nested viewBox; its painted target is sheared while a following Filter consumes BackgroundAlpha.
- Pixel assertions sample well inside the expected sheared Pattern marks and transparent tile gaps, checking that the transformed paint contribution—not an untransformed intermediate—is published to the backdrop.
- Source-level regression only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 nested-viewBox percentage Pattern backdrop publication (2026-12-15)

- Added `background_nested_viewport_pattern_percentage_snapshot_test.go` with `TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`.
- A root-defined user-space Pattern is referenced inside a nested SVG with a non-zero-origin `viewBox`. Its percentage tile width/height resolve against the active nested viewport, and its half-transparent marks are captured by the nested `enable-background="new"` scope.
- A following Filter consumes BackgroundAlpha; exact pixel assertions distinguish repeated painted columns from transparent Pattern tile gaps after viewBox scaling.
- This joins Pattern percentage resolution and C3 backdrop publication in one renderer integration fixture. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 use / Pattern contribution audit (2026-12-15)

Current explicit renderer-boundary fixtures:
- `background_filter_compositor_test.go`: opaque direct `<use>` instance and opaque Pattern paint contributions.
- `background_use_transformed_instance_snapshot_test.go`: transformed `<use>` with a half-transparent referenced target; exact pixels distinguish single from duplicate backdrop publication.
- `background_pattern_translucent_contribution_snapshot_test.go`: repeated translucent Pattern marks with transparent tile gaps; the following Filter reads the captured alpha.
- `background_symbol_use_accumulate_snapshot_test.go`: symbol `viewBox` instantiated through `<use>` inside nested `accumulate` and published once to the outer backdrop.
- `background_nested_viewport_pattern_percentage_snapshot_test.go`: percentage-based Pattern geometry resolved in a non-zero-origin nested viewBox and consumed through BackgroundAlpha.

Coverage boundaries still open:
- The C3 contribution fixtures use local in-document references. External document/resource fetching is not part of the current implementation contract.
- A `<use>` that instantiates a `symbol` with a non-trivial `viewBox` inside a nested `accumulate` group is now covered by `background_symbol_use_accumulate_snapshot_test.go`; runtime and renderer parity remain pending.
- Nested-viewBox percentage Pattern contribution is covered by `background_nested_viewport_pattern_percentage_snapshot_test.go`; sheared and rotated targets are covered by `background_sheared_nested_viewport_pattern_snapshot_test.go` and `background_rotated_nested_viewport_pattern_snapshot_test.go`. Both remain source-level fixtures pending runtime and independent-renderer parity.
- These are explicit integration-coverage gaps, not claims that the renderer supports or rejects every corresponding SVG combination.

## C3 integration acceptance matrix (2026-12-15)

This matrix records source-level fixture coverage, not runtime acceptance. A listed fixture is evidence that a regression scenario has been authored; it is not evidence that the test currently passes.

| Boundary / invariant | Current source-level coverage | Acceptance state |
|---|---|---|
| Prior-sibling capture and painter order | `background_alpha_filter_graph_test.go`, `background_three_stage_refreshed_alpha_filters_test.go`, `background_three_stage_alternating_alpha_image_filters_test.go` | Fixtures present; runtime pending |
| BackgroundAlpha and BackgroundImage lookup, shared region/cache | `background_alpha_repeated_lookup_cache_test.go`, `background_alpha_filter_budget_reuse_test.go`, `background_image_region_mask_intersection_test.go`, `background_alpha_region_mask_intersection_test.go` | Fixtures present; runtime pending |
| accumulate publication through group opacity, Mask and ClipPath | `background_accumulate_group_mask_clip_snapshot_test.go` | Fixture present; runtime pending |
| Independent and combined Mask / ClipPath / filter-region intersection | `background_alpha_image_mask_clip_intersection_test.go`, `background_inputs_filter_mask_clip_composition_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage and multi-level feImage failure/retry fixtures listed in the C3 entries above | Source assertions present; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |
| Sheared nested-viewBox Pattern backdrop | `background_sheared_nested_viewport_pattern_snapshot_test.go` (`TestBackgroundCapturePublishesShearedPatternInNestedViewBox`) | Sheared target, percentage tile geometry, BackgroundAlpha marks/gaps covered; runtime pending |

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


- Added `background_nested_viewport_pattern_percentage_snapshot_test.go` with `TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`.
- A root-defined user-space Pattern is referenced inside a nested SVG with a non-zero-origin `viewBox`. Its percentage tile width/height resolve against the active nested viewport, and its half-transparent marks are captured by the nested `enable-background="new"` scope.
- A following Filter consumes BackgroundAlpha; exact pixel assertions distinguish repeated painted columns from transparent Pattern tile gaps after viewBox scaling.
- This joins Pattern percentage resolution and C3 backdrop publication in one renderer integration fixture. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### C3 use / Pattern contribution audit (2026-12-15)

Current explicit renderer-boundary fixtures:
- `background_filter_compositor_test.go`: opaque direct `<use>` instance and opaque Pattern paint contributions.
- `background_use_transformed_instance_snapshot_test.go`: transformed `<use>` with a half-transparent referenced target; exact pixels distinguish single from duplicate backdrop publication.
- `background_pattern_translucent_contribution_snapshot_test.go`: repeated translucent Pattern marks with transparent tile gaps; the following Filter reads the captured alpha.
- `background_symbol_use_accumulate_snapshot_test.go`: symbol `viewBox` instantiated through `<use>` inside nested `accumulate` and published once to the outer backdrop.
- `background_nested_viewport_pattern_percentage_snapshot_test.go`: percentage-based Pattern geometry resolved in a non-zero-origin nested viewBox and consumed through BackgroundAlpha.

Coverage boundaries still open:
- The C3 contribution fixtures use local in-document references. External document/resource fetching is not part of the current implementation contract.
- A `<use>` that instantiates a `symbol` with a non-trivial `viewBox` inside a nested `accumulate` group is now covered by `background_symbol_use_accumulate_snapshot_test.go`; runtime and renderer parity remain pending.
- Nested-viewBox percentage Pattern contribution is covered by `background_nested_viewport_pattern_percentage_snapshot_test.go`; sheared and rotated targets are covered by `background_sheared_nested_viewport_pattern_snapshot_test.go` and `background_rotated_nested_viewport_pattern_snapshot_test.go`. Both remain source-level fixtures pending runtime and independent-renderer parity.
- These are explicit integration-coverage gaps, not claims that the renderer supports or rejects every corresponding SVG combination.

## C3 integration acceptance matrix (2026-12-15)

This matrix records source-level fixture coverage, not runtime acceptance. A listed fixture is evidence that a regression scenario has been authored; it is not evidence that the test currently passes.

| Boundary / invariant | Current source-level coverage | Acceptance state |
|---|---|---|
| Prior-sibling capture and painter order | `background_alpha_filter_graph_test.go`, `background_three_stage_refreshed_alpha_filters_test.go`, `background_three_stage_alternating_alpha_image_filters_test.go` | Fixtures present; runtime pending |
| BackgroundAlpha and BackgroundImage lookup, shared region/cache | `background_alpha_repeated_lookup_cache_test.go`, `background_alpha_filter_budget_reuse_test.go`, `background_image_region_mask_intersection_test.go`, `background_alpha_region_mask_intersection_test.go` | Fixtures present; runtime pending |
| accumulate publication through group opacity, Mask and ClipPath | `background_accumulate_group_mask_clip_snapshot_test.go` | Fixture present; runtime pending |
| Independent and combined Mask / ClipPath / filter-region intersection | `background_alpha_image_mask_clip_intersection_test.go`, `background_inputs_filter_mask_clip_composition_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundAlpha | `background_nested_svg_mask_background_alpha_filter_test.go`, `background_nested_svg_mask_snapshot_isolation_test.go` | Fixtures present; runtime pending |
| Nested SVG Mask isolation with BackgroundImage | `background_nested_svg_mask_background_image_filter_test.go` | Fixture present; runtime pending |
| Nested SVG Mask isolation with both inputs | `background_nested_svg_mask_combined_background_inputs_filter_test.go` | New fixture; runtime pending |
| Nested feImage isolation with BackgroundAlpha / BackgroundImage / both | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_background_image_snapshot_test.go`, `background_nested_feimage_combined_background_inputs_snapshot_test.go` | Fixtures present; runtime pending |
| Nested feImage multi-level, repeated evaluation and feMerge ordering/subregion | `background_multilevel_feimage_snapshot_isolation_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_feMerge_nested_feimage_order_test.go`, `background_feMerge_nested_feimage_subregion_test.go` | Fixtures present; runtime pending |
| Failure/retry cleanup and destination/backdrop atomicity | Mask, Mask+ClipPath, nested feImage and multi-level feImage failure/retry fixtures listed in the C3 entries above | Source assertions present; runtime pending |
| Transform, fractional pixel-center and nested viewport region boundaries | `background_composed_affine_nested_svg_fractional_region_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go`, `background_rotated_nested_svg_fractional_region_integration_test.go`, `background_sheared_nested_svg_fractional_region_integration_test.go` | Fixtures present; runtime pending |
| `<use>` and Pattern paint publication | `background_filter_compositor_test.go` (`TestBackgroundCaptureIncludesUseInstanceContribution`, `TestBackgroundCaptureIncludesPatternPaintContribution`), `background_use_transformed_instance_snapshot_test.go` (`TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce`) | Basic use/Pattern and transformed half-alpha use fixtures present; runtime pending |
| Symbol `<use>` through nested accumulate | `background_symbol_use_accumulate_snapshot_test.go` (`TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce`) | Non-trivial symbol viewBox and half-alpha single-publication coverage; runtime pending |
| Translucent Pattern tile publication | `background_pattern_translucent_contribution_snapshot_test.go` (`TestBackgroundCapturePublishesTranslucentPatternTilesOnce`) | Repeated half-alpha marks and transparent tile gaps covered; runtime pending |
| Nested-viewBox percentage Pattern backdrop | `background_nested_viewport_pattern_percentage_snapshot_test.go` (`TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox`) | Nested non-zero-origin viewBox, percentage tile periods, translucent marks/gaps covered; runtime pending |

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
