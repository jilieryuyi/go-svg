# SVG 1.1 Background Image Acceptance

This document tracks the incremental `enable-background`, `BackgroundImage`, and `BackgroundAlpha` work. It is a bounded compatibility track, not a claim of complete SVG 1.1 rendering conformance.

## Current implementation

- Parse the SVG 1.1 `enable-background` values `accumulate`, `new`, and explicit `inherit`.
- Track nested background scopes and restore the previous scope on every traversal exit.
- Initialize each `new` scope with a transparent buffer, as required by SVG 1.1. Nested `new` scopes compose the nearest active ancestor buffer with earlier content in their own transactional destination; pixels painted before the outermost `new` scope are not imported.
- Keep background buffers separate from the visible destination through opacity-created offscreen group layers. A `new` container's own group opacity is applied only when its completed child result is published to the visible destination, not while its children are accumulated into that container's background buffer.
- For active `new` scopes, render each child into a temporary foreground surface and publish it to the visible destination and backdrop snapshot only after successful child completion. Explicit regions gate backdrop seeding and accumulation without clipping ordinary visible painting.
- Nested `new` scopes publish their completed contribution once to the nearest active ancestor scope.
- Non-isolated `accumulate` containers preserve painter-order visibility by allowing each child to publish independently; later siblings can read earlier sibling contributions through the background filter inputs.
- Temporary surfaces use the shared pixel budget; nested render failures release capture state and temporary reservations.
- Region-bearing `new x y width height` scopes are mapped from the active user coordinate system through the element's composed affine transform into device space. The transformed quadrilateral is clipped to destination bounds; inverse mapping tests pixel centers so rotation and shear do not incorrectly fill the quadrilateral's axis-aligned bounding box.
- Region-limited backdrop seeding, `BackgroundImage`, and `BackgroundAlpha` leave pixels outside the transformed region transparent. Non-finite transformed corners and overflowing region maxima fail before integer conversion or pixel allocation.
- Filter lookup now exposes `BackgroundImage` from the nearest active enabled `new` scope and materializes `BackgroundAlpha` as a budget-accounted alpha-only surface. Per SVG 1.1, requests without an available `new`-scope buffer receive transparent black rather than aborting rendering.
- Filter input validation and primitive subregion selection recognize both background inputs; `feTile` treats them as full filter-region sources.

## Current evidence and limitations

- `enable_background_test.go` covers parsing, style/presentation lookup, invalid regions, and the `enabled` predicate.
- `enable_background_scope_test.go` covers nested scope restoration and disabled zero-area regions.
- `enable_background_capture_test.go` covers sibling order, atomic publication on child failure, nested scope publication, and nested error cleanup.
- `enable_background_capture_budget_test.go` covers failure when the backdrop surface reservation succeeds but the foreground transaction allocation exceeds the shared budget; it asserts no visible or backdrop mutation, no capture-owner leak, and scope cleanup releases the reservation.
- `enable_background_capture_backdrop_budget_test.go` covers failure of the backdrop snapshot reservation itself; it asserts no surface is published, no capture owner is installed, and pixel accounting and visible output remain unchanged.
- `background_filter_inputs_test.go` covers nearest-scope selection, active-scope filter input integration for both background inputs, transparent fallback outside a `new` scope, alpha-only pixel extraction and budget release, transparent outer-scope initialization, nested-scope backdrop composition, exclusion of pre-scope canvas pixels, transformed region bounds, inverse-mapped rotation/shear clipping, derived-overflow rejection, SVG-level BackgroundImage/BackgroundAlpha region behavior, nested `accumulate` sibling painter order, and the distinction between a `new` container's own opacity and opacity on its child groups. `background_unavailable_middle_snapshot_isolation_test.go` additionally verifies that an isolated `accumulate` descendant cannot create a snapshot from an available outer backdrop when the nearest intervening `new` scope is unavailable; it asserts that the active frame, ancestor pixels, and temporary-surface pixel accounting all remain unchanged, and that invoking the returned no-op restore after a later scope is installed cannot pop that newer scope. It also verifies that a materialized `BackgroundAlpha` snapshot remains unchanged after its source backdrop is subsequently mutated, proving the derived surface is detached rather than a live alias; it also calls the release callback twice and verifies that pixel-budget accounting is decremented only once; after release, a fresh materialization must observe the subsequently updated source alpha. `background_alpha_repeated_lookup_cache_test.go` additionally exercises two separate filter primitives reading `BackgroundAlpha` under a pixel budget that permits exactly one alpha materialization, proving the per-evaluation cache is reused and released after the invocation.
- `background_composed_affine_nested_svg_combined_inputs_test.go` exercises a single filter graph consuming both `BackgroundAlpha` and `BackgroundImage` under the same composed rotation/shear/translation region, checking the in-region result and backdrop preservation outside the region.
- `background_multilevel_feimage_background_image_snapshot_test.go` complements the nested `BackgroundAlpha` snapshot tests by consuming the named output of a multi-level internal-fragment `feImage` chain with the caller's `BackgroundImage`; it compares nested-filter and unfiltered output alpha to detect caller-backdrop mutation.
- `background_nested_feimage_background_image_failure_cleanup_test.go` forces temporary-surface exhaustion after a nested Filter has consumed `BackgroundImage`, then checks budget restoration, filter/feImage reference-stack cleanup, background-scope identity, and successful retry.
- `background_nested_feimage_combined_background_inputs_failure_cleanup_test.go` reads `BackgroundAlpha` and `BackgroundImage` in consecutive nested-filter primitives before forcing a later allocation failure; it checks complete budget/scope/stack restoration and successful retry with both inputs retained.
- `background_transformed_nested_svg_feimage_snapshot_test.go` references a nested SVG with an explicit viewBox, viewport, and rotation transform from `feImage`; it compares inner BackgroundAlpha filtering enabled/disabled and checks that only transformed image coverage changes while the outer sibling backdrop remains unchanged.
- `background_region_pixel_center_boundary_test.go` covers fractional horizontal region boundaries at pixel centers.
- `background_region_vertical_pixel_center_boundary_test.go` covers fractional vertical top-inclusive/bottom-exclusive boundaries and samples outside the region.
- `background_region_transformed_pixel_center_boundary_test.go` verifies the same half-open pixel-center rule after a scale-and-translation affine transform, including exact transformed right and bottom edges.
- `background_region_rotated_sheared_pixel_center_boundary_test.go` verifies inclusive/exclusive pixel-center edges after a quarter-turn and a shear, where user-space edges no longer align with the same device-space axes.
- `background_unavailable_middle_snapshot_isolation_test.go` verifies that `pushBackgroundSnapshot` leaves the current scope and ancestor backdrop unchanged when an unavailable middle `new` scope shadows an available outer scope through an `accumulate` descendant.
- Tests are authored on `main`; do not report them as executed unless a compatible local Go toolchain actually runs them.
- GitHub Actions runner-allocation failures remain temporarily waived by the user. They are not passing test evidence.

## Next implementation sequence

1. Add independent-renderer fixtures for `BackgroundImage` and `BackgroundAlpha`, including named-result subregion propagation, alpha compositing, opacity-layer nesting, and exact region-boundary behavior. Integration tests now assert the multiply blend result and composed alpha value; independent-renderer parity remains unverified.
2. Expand SVG-level integration fixtures for nested `new`/`accumulate`, region clipping under rotation/shear, failure rollback, and shared-budget exhaustion. Current fixtures cover direct group transforms, nested SVG viewBox mapping, and both background filter inputs; independent-renderer parity remains outstanding.
3. Compare horizontal and vertical fractional region-boundary behavior with an independent renderer and verify exact edge coverage before treating this slice as accepted.
4. Review behavior against SVG 1.1 Rendering Model and Filter Effects normative text, then run focused tests, `go test ./...`, `go vet ./...`, race/fuzz checks, and a named reference renderer when the required toolchain is available.
5. Added `background_new_accumulate_new_accumulate_order_test.go` with paired forward/reversed sibling order in the inner `accumulate` group. Each order compares filtered and unfiltered renders, checks that the deepest Filter contribution reaches the later ancestor snapshot, compares the per-channel filtered-minus-unfiltered contribution across sibling orders (so ordinary visible painter-order changes cannot satisfy the assertion), and checks that all pixels outside the nested `new` scopes remain unchanged. Source-level evidence only; runtime Go validation and independent SVG 1.1 renderer comparison remain pending.

## Acceptance gates

- Background inputs expose only the completed backdrop before the current filtered element, not its own SourceGraphic or partially rendered output.
- Nested scopes preserve painter order and publish each completed child contribution exactly once.
- Region-bearing scopes clip accumulation in transformed user coordinates.
- All intermediate surfaces and alpha snapshots are charged to the shared budget and released on success and every error path.
- Unavailable background inputs resolve to transparent black as specified by SVG 1.1; no external resources or third-party runtime dependencies are introduced.
- Source-level tests and documentation do not substitute for executed Go tests or independent renderer comparison.

## SVG 1.1 feature acceptance matrix

| Area | Current implementation evidence | Status / remaining gate |
|---|---|---|
| `enable-background` values | `enable_background_computed_test.go`, `enable_background_scope_test.go` | Source-level coverage for initial `accumulate`, explicit `inherit`, `new`, and invalid regions; runtime execution pending. |
| Nested scope lifecycle | `enable_background_nested_traversal_test.go`, `enable_background_success_traversal_test.go`, `enable_background_sibling_scope_test.go`, `background_invalid_nested_new_filter_no_fallback_test.go`, `background_invalid_nested_new_sibling_snapshot_test.go`, `background_new_accumulate_new_snapshot_test.go`, `background_new_accumulate_new_accumulate_snapshot_test.go`, `background_new_accumulate_new_accumulate_order_test.go`, `background_nested_alpha_scope_parent_publication_test.go`, `background_nested_alpha_region_publication_test.go`, `background_nested_alpha_transformed_region_publication_test.go` | Success/error restoration, invalid-nearest no-fallback, completed nested-group publication, four-level alternating-scope propagation, forward/reversed sibling-order snapshots, nested BackgroundAlpha publication, and explicit-region-limited publication have source-level fixtures; runtime execution pending. |
| Painter-order accumulation | `background_sequential_filtered_siblings_snapshot_test.go`, `background_filter_inputs_test.go`, `background_accumulate_group_opacity_snapshot_test.go`, `background_accumulate_group_mask_clip_snapshot_test.go` | Sequential visible sibling updates and opacity-composited isolated `accumulate` group publication, including intersecting Mask and ClipPath coverage, have source-level fixtures; runtime execution pending. |
| Cross-filter backdrop refresh | `background_distinct_sequential_filters_updated_snapshot_test.go` | Two distinct Filter definitions run in painter order; the second reads BackgroundImage after the first filtered sibling has updated the backdrop. Runtime execution pending. |
| Failed Filter retry snapshot refresh | `background_alpha_snapshot_failure_retry_refresh_test.go` | Forces temporary-surface exhaustion after BackgroundAlpha is cached, verifies budget/stack cleanup, mutates the same backdrop, and retries to prove a fresh alpha snapshot is materialized. Runtime execution pending. |
| Shared Filter evaluation cache isolation | `background_shared_filter_sibling_scope_cache_isolation_test.go` | The same Filter definition is evaluated in two independent `enable-background="new"` sibling scopes with different backdrop alpha values and reversed paint order; runtime execution pending. |
| Shared Filter same-scope refresh | `background_shared_filter_same_scope_refresh_test.go` | The same Filter definition is evaluated twice within one `enable-background="new"` scope, with an intervening sibling changing backdrop alpha; compares against a no-mutation render to ensure the second invocation does not reuse the first invocation's cached BackgroundAlpha surface. Runtime execution pending. |
| Nested Filter isolation / failure cleanup | `background_nested_feimage_filter_snapshot_test.go`, `background_nested_feimage_repeated_snapshot_test.go`, `background_nested_feimage_alpha_failure_cleanup_test.go`, `background_multilevel_feimage_alpha_failure_cleanup_test.go`, `background_multilevel_feimage_snapshot_isolation_test.go`, `background_multilevel_feimage_background_image_snapshot_test.go` | Internal-fragment `feImage` rendering, repeated and multi-level evaluation feed named `feImage` results into subsequent primitives. Both BackgroundAlpha and BackgroundImage caller snapshots now have multi-level integration fixtures; budget exhaustion must preserve caller scope, release intermediate surfaces, and restore every filter/feImage reference stack for retry. Runtime execution and independent-renderer parity remain pending. |
| `BackgroundImage` / `BackgroundAlpha` lookup | `background_filter_inputs_test.go`, `background_alpha_named_result_subregion_test.go`, `background_composed_affine_nested_svg_combined_inputs_test.go` | Active-scope lookup, transparent fallback, alpha extraction, named-result subregion propagation, and combined use of both inputs under one composed affine region have source-level fixtures; runtime execution pending. |
| Background inputs in `feMerge` painter order | `background_feMerge_background_inputs_order_test.go` | A shared filter merges BackgroundAlpha and BackgroundImage in both orders; output color assertions verify that feMergeNode order is preserved and BackgroundAlpha contributes alpha-only black rather than full backdrop color. Runtime execution pending. |
| Pixel-center boundary semantics | `background_region_pixel_center_boundary_test.go`, `background_region_vertical_pixel_center_boundary_test.go`, `background_region_transformed_pixel_center_boundary_test.go`, `background_region_rotated_sheared_pixel_center_boundary_test.go` | Fractional horizontal/vertical tests plus scale, rotation, and shear fixtures pin inclusive left/top and exclusive right/bottom edges using inverse-mapped pixel centers; runtime execution and independent-renderer parity pending. |
| Rotated nested SVG boundary integration | `background_rotated_nested_svg_fractional_region_integration_test.go` | End-to-end nested SVG viewport and quarter-turn transform exercise fractional explicit-region edges through BackgroundAlpha compositing; runtime execution and independent-renderer parity pending. |
| Sheared nested SVG boundary integration | `background_sheared_nested_svg_fractional_region_integration_test.go` | End-to-end nested SVG viewport and shear transform exercise fractional explicit-region edges through BackgroundAlpha compositing; runtime execution and independent-renderer parity pending. |
| Composed-affine nested SVG boundary integration | `background_composed_affine_nested_svg_fractional_region_boundary_test.go` | Paired end-to-end fixtures combine rotation, shear, and translation; one checks BackgroundAlpha edge membership and the other checks that BackgroundAlpha and BackgroundImage share identical fractional-region edges; runtime execution and independent-renderer parity pending. |
| BackgroundAlpha region plus post-filter clip | `background_alpha_filter_clip_region_composition_test.go` | SVG-level fixture separates the explicit backdrop-input region from final clip coverage and checks the earlier sibling backdrop in all excluded areas; runtime execution pending. |
| BackgroundAlpha region plus post-filter alpha Mask | `background_alpha_filter_mask_region_composition_test.go` | SVG-level fixture separates the explicit backdrop-input region from independent user-space alpha Mask coverage and checks prior backdrop pixels in all excluded areas; runtime execution pending. |
| BackgroundImage region plus post-filter alpha Mask | `background_image_filter_mask_region_composition_test.go` | SVG-level fixture exercises full-color BackgroundImage blending inside the explicit region and independent user-space alpha Mask coverage; checks intersection color/alpha and prior backdrop outside; runtime execution pending. |
| BackgroundAlpha + BackgroundImage with post-filter Mask and ClipPath | `background_inputs_filter_mask_clip_composition_test.go` | One SVG fixture combines both backdrop inputs with independently bounded user-space Mask and ClipPath; samples the intersection and excluded coverage classes; runtime execution pending. |
| Nested SVG Mask / ancestor BackgroundAlpha snapshot isolation | `background_nested_svg_mask_snapshot_isolation_test.go` | Nested SVG establishes a private `enable-background:new` scope and masks its child; a following ancestor Filter samples the completed masked contribution, guarding against Mask or nested-surface leakage; runtime execution pending. |
| Affine region mapping | `background_rotated_sheared_region_test.go`, `background_composed_rotation_shear_region_test.go`, `background_composed_affine_nested_svg*_integration_test.go` | Rotation, shear, composition, and nested SVG integration are represented; exact boundary parity remains unverified. |
| Budget / cleanup | `background_alpha_filter_budget_reuse_test.go`, `background_alpha_failure_cleanup_test.go`, `enable_background_capture*_test.go` | Shared-budget accounting and failure cleanup have source-level coverage; runtime execution pending. |
| Independent renderer parity | No checked-in reference-renderer result yet | Open acceptance gate. |

The matrix is intentionally evidence-oriented: a source file being present is not equivalent to a passing test, and passing this bounded matrix is not equivalent to full SVG 1.1 conformance.


### Composed-affine nested SVG fractional-region boundary integration (2026-12-15)

- Added `background_composed_affine_nested_svg_fractional_region_boundary_test.go` with `TestComposedAffineNestedSVGBackgroundRegionUsesHalfOpenPixelCenters`.
- The nested SVG combines rotation, shear, and translation in one affine matrix. Its fractional explicit background region is consumed by an end-to-end `BackgroundAlpha` filter, with device pixel centers selected to inverse-map exactly to the inclusive left/top and exclusive right/bottom user-space edges.
- The fixture checks the filtered contribution at the inclusive corner and interior, and verifies that bottom/right boundary samples retain only the prior sibling backdrop. This complements the separate rotation and shear fixtures with one composed-transform integration case.
- The regression is authored and committed, not runtime-verified. Focused Go execution, the full suite, `go vet`, and independent-renderer parity remain open; this does not close C3 or Phase C.


### Shared background-input edge parity (2026-12-15)

- Extended `background_composed_affine_nested_svg_fractional_region_boundary_test.go` with `TestComposedAffineNestedSVGBackgroundInputsShareHalfOpenRegionEdges`.
- The same composed affine transform and fractional explicit region now drive one Filter graph that consumes `BackgroundAlpha` and `BackgroundImage` consecutively. Pixel assertions distinguish the translucent-black multiply result inside the region from the unchanged half-alpha red sibling at the exclusive right and bottom edges.
- This is source-level evidence that both background inputs use the same region membership contract. Runtime execution and independent-renderer parity remain pending.


### BackgroundAlpha region and post-filter clip composition (2026-12-15)

- Added `background_alpha_filter_clip_region_composition_test.go` with `TestBackgroundAlphaFilterRegionAndPostFilterClipComposeIndependently`.
- The filtered sibling reads `BackgroundAlpha` from an explicit 4x4 backdrop region while a separate clip path restricts the final filtered output to a 2x4 strip. Samples cover the intersection, each independently excluded area, and the area outside both.
- The expected pixels distinguish the combined filtered contribution from the unchanged prior half-alpha red sibling. This is a source-level SVG integration fixture; runtime execution and independent-renderer parity remain pending.


### BackgroundAlpha region and post-filter alpha Mask composition (2026-12-15)

- Added `background_alpha_filter_mask_region_composition_test.go` with `TestBackgroundAlphaFilterRegionAndPostFilterMaskComposeIndependently`.
- The Filter reads BackgroundAlpha from an explicit 4x4 region. A separate user-space alpha Mask limits the final filtered output to a 2x4 strip. The test samples the intersection plus the background-only, mask-only, and outside-both classes.
- The excluded samples must preserve the prior half-alpha red sibling. This is source-level evidence only; focused runtime tests and independent-renderer parity remain pending.


### BackgroundImage region and post-filter alpha Mask composition (2026-12-15)

- Added `background_image_filter_mask_region_composition_test.go` with `TestBackgroundImageFilterRegionAndPostFilterMaskComposeIndependently`.
- The Filter blends SourceGraphic with BackgroundImage using multiply inside an explicit 4x4 backdrop region. A separate user-space alpha Mask admits only a 2x4 strip.
- The intersection asserts the blended pixel's color and alpha; background-only, mask-only, and outside-both samples assert the original half-alpha red backdrop. This is source-level evidence only; focused runtime tests and independent-renderer parity remain pending.


### Combined BackgroundAlpha / BackgroundImage, Mask, and ClipPath composition (2026-12-15)

- Added `background_inputs_filter_mask_clip_composition_test.go` with `TestBackgroundInputsFilterRegionMaskAndClipComposeIndependently`.
- The Filter graph first gates SourceGraphic with BackgroundAlpha, then blends with BackgroundImage. An explicit 4x4 backdrop region, a separate 2x4 alpha Mask, and a shifted 2x4 ClipPath have distinct horizontal boundaries.
- The test checks the three-way intersection and samples Mask-only, ClipPath-only, background-region-only, and outside-all areas, requiring excluded pixels to preserve the prior half-alpha red sibling. This is source-level evidence only; runtime execution and independent-renderer parity remain pending.


### Nested SVG Mask and ancestor BackgroundAlpha snapshot isolation (2026-12-15)

- Added `background_nested_svg_mask_snapshot_isolation_test.go` with `TestNestedSVGMaskDoesNotLeakIntoAncestorBackgroundSnapshot`.
- A nested SVG opens its own `enable-background:new` scope and renders a lime child through a user-space alpha Mask. A later sibling Filter in the ancestor scope consumes BackgroundAlpha.
- Pixel assertions distinguish the opaque masked contribution from the half-alpha red backdrop outside the Mask. The ancestor must observe the completed nested SVG output, not mask-definition painting or the nested scope's temporary surface. This is source-level evidence only; runtime execution and independent-renderer parity remain pending.


### Three-stage alternating BackgroundAlpha / BackgroundImage sibling Filters (2026-12-15)

- Added `background_three_stage_alternating_filter_snapshots_test.go` with `TestThreeStageFiltersConsumeRefreshedBackgroundInputs`.
- Three sequential siblings use BackgroundAlpha, BackgroundImage, then BackgroundAlpha. Their expected backdrop alpha progresses from approximately 128 to 192, 240, and finally 255.
- The final pixel assertion detects stale backdrop snapshots across either transition. This is source-level evidence only; focused Go execution and independent-renderer parity remain pending.


### Nested SVG publishes completed output to ancestor BackgroundAlpha and BackgroundImage (2026-12-15)

- Added `background_nested_svg_ancestor_dual_inputs_snapshot_test.go` with `TestNestedSVGFilterRefreshesAncestorBackgroundAlphaAndImage`.
- A nested SVG establishes a private background scope and optionally filters one of its children using BackgroundAlpha. A later ancestor-scope Filter consumes both BackgroundAlpha and BackgroundImage.
- The paired control compares nested-filtered and unfiltered output inside the nested viewport, while requiring pixels outside that viewport to retain the same approximately 192-alpha result from the original half-alpha red backdrop. This is source-level evidence only; runtime execution and independent-renderer parity remain pending.


### Mask / ClipPath allocation-failure Background scope restoration and retry (2026-12-15)

- Added `enable_background_mask_clip_failure_retry_scope_test.go` with `TestRenderNodeMaskAndClipFailuresRestoreBackgroundScopeForRetry`.
- Table-driven Mask and ClipPath cases render a target that also opens `enable-background="new"`. Temporary-surface capacity is deliberately constrained so effect evaluation must fail after entering the cloned scope.
- Each case checks the original ancestor Background context and budget baseline after failure, then retries the same target with capacity restored and checks successful rendering plus complete reservation/scope cleanup. This is source-level evidence only; actual Go execution is required to confirm the failure point and expected cleanup behavior.


### Chained Filter / Mask / ClipPath failure unwinding and retry (2026-12-15)

- Added `filter_mask_clip_failure_unwind_retry_test.go` with `TestFilterMaskClipFailureUnwindsAllScopesAndCanRetry`.
- A target combines a Filter, alpha Mask, and ClipPath. The ClipPath and Mask wrappers acquire their temporary layers before the nested Filter encounters an unsupported primitive, exercising cleanup across the composed wrapper stack.
- The failure path asserts restoration of the caller Background context, zero outstanding temporary pixels, and empty ClipPath, Mask, and Filter recursion maps. After repairing the primitive, the same target is rendered again using the same references and maps; visible output and complete cleanup are required. This remains source-level coverage until Go execution is performed.

### Specification-version boundary (2026-12-15)

- This workstream deliberately targets the legacy SVG 1.1 Second Edition `enable-background`, `BackgroundImage`, and `BackgroundAlpha` model (Filter Effects §15.6), including its painter-order backdrop snapshots and transparent-black fallback when no enabled ancestor exists.
- This is not the modern Filter Effects Level 1 isolation model. Filter Effects Level 1 explicitly identifies SVG 1.1 `enable-background` as deprecated and notes its incompatibility with the CSS stacking-context / compositing model; that specification requires `isolation` instead. The renderer must therefore describe this feature as bounded SVG 1.1 compatibility, not general modern CSS Filter Effects conformance.
- The SVG 1.1 model requires the nearest applicable `enable-background="new"` ancestor to establish the backdrop scope. Earlier sibling content is captured after that child's own filtering, clipping, masking, and opacity compositing; effects and opacity on the `new` container itself are not baked into its child backdrop buffer. These distinctions remain explicit acceptance targets for the existing nested-scope and painter-order fixtures.
- Normative references: [SVG 1.1 Second Edition, §15.6](https://www.w3.org/TR/SVG11/filters.html#AccessingBackgroundImage) and [Filter Effects Level 1, Appendix A](https://www.w3.org/TR/filter-effects-1/#enable-background-property).

### Offset destination-surface region coverage (2026-12-15)

- Added `background_region_offset_surface_test.go` with `TestBackgroundRegionUsesOffsetDestinationPixelCenters`.
- The low-level region fixture uses an `image.RGBA`-style destination rectangle whose minimum is non-zero and checks absolute device-space pixel centers against inclusive left/top and exclusive right/bottom boundaries.
- This pins the coordinate-origin contract independently of SVG document viewport setup. It is source-level regression coverage only; focused Go execution and full-suite execution remain pending.

### Nearest disabled `new` scope blocks ancestor fallback (2026-12-15)

- Updated `activeBackgroundFrame` so the nearest `enable-background="new"` scope is authoritative even when its region is incomplete, zero-sized, or otherwise unavailable. In that case BackgroundImage and BackgroundAlpha resolve to transparent black rather than exposing an outer scope's pixels.
- Added `background_active_scope_selection_test.go` with `TestActiveBackgroundFrameUsesNearestNewScope` and `TestUnavailableNearestBackgroundScopeDoesNotFallThrough`. The tests also pin that an intervening `accumulate` frame shares the outer new scope and that an available nested new scope takes precedence.
- This follows SVG 1.1 §15.6: select the nearest ancestor whose computed `enable-background` value is `new`; incomplete or zero-sized region parameters disable background processing. Source committed; Go execution and independent-renderer comparison remain pending.

### Nested seeding uses the nearest ancestor new canvas (2026-12-15)

- Kept filter input availability separate from canvas ownership: the nearest unavailable `new` scope still disables BackgroundImage/BackgroundAlpha reads, but remains the nearest new canvas for its own child painting.
- A nested valid `new` scope seeds from the nearest ancestor `new` canvas, even if that ancestor does not expose a filter input. This preserves the nested buffer chain instead of skipping a scope based on filter availability.
- Updated `background_nested_disabled_ancestor_seed_test.go` to assert that the nested canvas copies the nearest ancestor new buffer and releases its temporary-pixel reservation.
- Added capture coverage distinguishing direct children captured into the invalid scope canvas from the completed invalid group contribution composited into its parent canvas. The explicit zero-width region clips the invalid scope's own background canvas while visible destination rendering remains intact.
- Go execution and independent-renderer comparison remain pending.

### Invalid nested `new` completion before following backdrop sibling (2026-12-15)

- Added `background_invalid_nested_new_sibling_snapshot_test.go` with `TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackdropFilter`.
- The outer valid `new` scope first captures a half-alpha red sibling, then renders a nested zero-width-region `new` group containing a half-alpha green child, followed by a blue sibling filtered through BackgroundAlpha.
- The final alpha distinguishes whether the completed nested group is published to the outer backdrop before the later sibling's filter snapshot (approximately 239) or incorrectly omitted (approximately 224).
- This is a source-level expectation only; execute the focused test and compare against an independent SVG 1.1 renderer before treating painter-order behavior as accepted.
- Added `background_invalid_nested_new_filter_no_fallback_test.go` with `TestInvalidNestedNewBackgroundAlphaDoesNotFallThroughToOuterBackdrop`: an inner filter under a zero-width nearest `new` scope must receive transparent BackgroundAlpha even though an outer valid scope has a red backdrop. The visible result must remain the half-alpha red sibling only. This expected result is not runtime-verified yet.

### Isolated `accumulate` group opacity before following backdrop sibling (2026-12-15)

- Added `background_accumulate_group_opacity_snapshot_test.go` with `TestIsolatedAccumulateGroupPublishesOpacityCompositedBackdropBeforeNextSibling`.
- The fixture paints a half-alpha red sibling, then a half-opacity `enable-background="accumulate"` group containing opaque green, followed by a blue sibling filtered through BackgroundAlpha.
- The expected final alpha is approximately 239: the completed green group must first be composited at its group opacity into the outer backdrop (approximately 192 alpha), and only then may the blue sibling take its BackgroundAlpha snapshot. Publishing uncomposited child pixels would instead saturate the backdrop.
- Source-level expectation only; runtime execution and independent-renderer parity remain pending.

### Alternating nested `new → accumulate → new` publication (2026-12-15)

- Added `background_new_accumulate_new_snapshot_test.go` with `TestNewAccumulateNewNestedScopesPublishCompletedBackdropInOrder`.
- The fixture compares paired renders with and without an inner BackgroundAlpha Filter. An innermost `new` scope is nested inside an opacity-isolated `accumulate` group, itself inside an outer `new` scope. A later outer Filter consumes both BackgroundAlpha and BackgroundImage.
- Pixels inside the nested scope must reflect the inner Filter's completed result in the later ancestor snapshot; pixels outside its viewport are control samples and must remain identical. This exercises nested seeding, inner-scope publication, and the intermediate group's opacity boundary as one traversal.
- Source-level expected behavior only; Go execution and independent-renderer comparison remain pending.

### Mask + ClipPath + opacity publication from `accumulate` group (2026-12-15)

- Added `background_accumulate_group_mask_clip_snapshot_test.go` with `TestAccumulateGroupPublishesMaskedClippedOpacityResultBeforeBackdropSibling`.
- The isolated `accumulate` group applies a user-space alpha Mask, an intersecting ClipPath, and group opacity before a following sibling samples BackgroundAlpha.
- Samples inside the Mask/ClipPath intersection must include the completed group contribution; samples in either independently excluded area must retain only the prior sibling backdrop. This checks that only the final effected group result is published to the outer background canvas.
- Expected alpha ranges are source-level assertions; runtime execution and independent-renderer parity remain pending.

### Alternating `new → accumulate → new → accumulate` publication (2026-12-15)

- Added `background_new_accumulate_new_accumulate_snapshot_test.go` with `TestNewAccumulateNewAccumulatePublishesCompletedNestedBackdrop`.
- The fixture alternates two `new` scopes and two isolated `accumulate` groups with distinct opacities. Paired renders toggle a BackgroundAlpha/BackgroundImage Filter on the deepest painted child, then compare the later ancestor-filtered result.
- Pixels within the nested scopes must reflect the deepest Filter after publication through both accumulate boundaries; pixels outside the nested region are unchanged controls.
- This is source-level coverage only. Execute the focused and full Go test suites and compare with an independent SVG 1.1 renderer before accepting the expected painter-order behavior.
| Named BackgroundAlpha result through `feMerge` | `background_feMerge_named_alpha_result_order_test.go` | A BackgroundAlpha-masked SourceGraphic is stored as a named result, then merged with BackgroundImage in both node orders. Assertions check approximately equal accumulated coverage while requiring the topmost named result or backdrop image to dominate its corresponding color channel. Runtime execution pending. |

### `feMerge` named BackgroundAlpha result and primitive subregion (2026-12-15)

- Corrected `background_feMerge_named_alpha_result_order_test.go` so `feComposite` uses SourceGraphic as `in` and BackgroundAlpha as `in2`; with operator `in`, this retains the source color while masking it by backdrop alpha. The reverse input order would produce an alpha-only black result and invalidate the intended color-order assertion.
- Added `background_feMerge_named_alpha_subregion_test.go` with `TestFeMergeNamedBackgroundAlphaResultRespectsPrimitiveSubregion`. The named alpha-masked source is merged over BackgroundImage only within an explicit user-space `feMerge` subregion; sampled pixels outside that region must preserve the red backdrop.
- These assertions are source-level only; execute focused/full Go tests and compare with an independent SVG 1.1 renderer before accepting pixel expectations.

### Nested `feImage` as an ordered `feMerge` input (2026-12-15)

- Added `background_feMerge_nested_feimage_order_test.go` with `TestFeMergePreservesNestedFeImageAndBackgroundImageOrder`.
- A same-document `feImage` target has its own Filter consuming the caller's BackgroundAlpha snapshot. The outer Filter then merges the isolated named feImage result with BackgroundImage in both node orders.
- Assertions check approximately equal accumulated alpha and require the last-painted lime nested image or red backdrop to dominate the corresponding channel. This supplements standalone nested-feImage snapshot-isolation coverage with explicit multi-input merge ordering.
- Source-level assertions only; focused/full Go tests and independent SVG 1.1 renderer comparison remain pending.



### BackgroundAlpha snapshots with offset and disjoint surfaces (2026-12-15)

- Added `background_alpha_surface_bounds_test.go` with a partially overlapping case where the requested filter surface has a negative/non-zero origin and extends beyond every edge of the captured backdrop.
- The partial-overlap case checks that only the intersection copies alpha, all non-overlap pixels remain transparent, RGB channels remain zero, the source backdrop remains byte-for-byte unchanged, and the full requested surface reservation is released.
- Added a fully disjoint case to verify that a valid BackgroundAlpha snapshot remains transparent while still following the requested surface bounds and budget lifecycle.
- These are source-level regression assertions only. Focused Go execution and independent SVG 1.1 renderer comparison remain pending; do not mark Phase C accepted.


### BackgroundAlpha source row-stride handling (2026-12-15)

- Added `background_alpha_surface_stride_test.go` using a non-zero-origin RGBA backdrop with padded rows.
- The regression checks all alpha samples across multiple rows, confirms RGB bytes and row padding in the source remain unchanged, and verifies the full destination reservation is released.
- This specifically exercises source reads through `image.RGBA.PixOffset` rather than assuming tightly packed rows.
- Source-level coverage only; focused Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### BackgroundAlpha temporary-budget failure and retry (2026-12-15)

- Added `background_alpha_surface_budget_retry_test.go` to force a four-pixel alpha snapshot allocation to fail while only three temporary pixels remain.
- The test asserts the exact `ErrTemporaryPixelLimit` result, nil outputs on failure, unchanged budget accounting, and source immutability.
- After releasing synthetic pressure, the same materialization must succeed, reserve exactly the requested pixels, and release them back to zero.
- Source-level regression only; focused Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.

### Pattern cache panic regression consistency (2026-12-15)

- Source review found that `pattern_context_cache_panic_test.go` asserted `cache.releases`, a field that does not exist in the current `patternContextCache` implementation. This was a test compile blocker independent of the deferred CI runner issue.
- Updated the regression to assert the actual ownership model: no published entries and zero cache pixels after a builder panic; a successful retry publishes one entry with the expected budget reservation; closing the cache releases the reservation.
- This is a source-level consistency fix. No Go test command was executed in this environment; Phase C remains OPEN.

### Pattern cache ownership assertions aligned with current implementation (2026-12-15)

- A broader static scan of Pattern cache regression files found stale references to `patternContextCache.releases` in eight additional tests. The current cache stores each release callback directly in its `patternContextEntry`; there is no separate `releases` slice.
- Updated the affected cache lifecycle, bounds, build-retry, nested-failure, multi-pattern Background/Mask, transformed nested-SVG, and nested Pattern retry tests to assert the actual entry map and pixel-budget state instead of the removed slice.
- These were source-level test compile blockers. No Go test command has been executed; Phase C remains OPEN pending a compatible Go toolchain, repository checkout, and independent renderer comparison.

### Pattern cache assertion cleanup follow-up (2026-12-15)

- Follow-up review of the eight test files updated for the removed `releases` slice found redundant duplicate `len(cache.entries)` terms and duplicated diagnostic format arguments introduced during the field-name migration.
- Removed the redundant predicates and duplicate diagnostic fields while preserving the actual cache-entry and pixel-budget checks.
- This is a source-level cleanup; Go compilation and runtime tests remain unexecuted. Phase C remains OPEN.

## Bounded Phase C exit plan (2026-12-15)

This plan closes the current source-level implementation track without treating authored fixtures as executed evidence. No additional feature implementation is scheduled unless validation exposes a reproducible requirement gap.

### Implementation inventory

- **Scope parsing and lifecycle:** accumulate, new, and explicit inherit are represented; nested scope push/restore and nearest-enabled-scope lookup have focused source fixtures.
- **Backdrop visibility and publication:** completed-child transactional publication, sibling painter order, nested publication, opacity-layer behavior, and failure rollback have source fixtures.
- **Region semantics:** explicit user-space regions are transformed through composed affine matrices; clipping uses inverse-mapped pixel centers with half-open right/bottom edges. Fractional, scaled, rotated, sheared, and composed nested-SVG cases have source fixtures.
- **Filter integration:** BackgroundImage and BackgroundAlpha lookup, transparent fallback, alpha-only materialization, named-result propagation, feMerge ordering, Mask/ClipPath composition, and nested feImage use have source fixtures.
- **Resource ownership:** shared pixel-budget accounting, alpha snapshot reuse, nested Filter/Mask/Pattern interactions, allocation failure, cleanup, and retry have source-level fixtures.
- **Known implementation boundary:** this remains a bounded Background compatibility track, not full SVG 1.1 rendering conformance. No concrete source-level feature gap was identified in the latest review.

### Exit gates and execution order

1. **Establish an executable checkout/toolchain.** Obtain the repository at the exact main commit under review and record go version plus the commit SHA. If the environment still cannot obtain the checkout/toolchain, keep all runtime gates explicitly blocked; do not substitute source inspection or GitHub runner-allocation failures.
2. **Run focused Background tests.** Run the test files listed in this document's matrix, first by subsystem (scope/lifecycle, capture/rollback, regions/boundaries, Filter inputs, nested SVG/feImage, budget/cleanup), then as one combined focused selection. Record exact commands and outcomes.
3. **Run repository-wide Go validation.** Run go test ./..., go vet ./..., and go test -race ./.... Record failures separately from infrastructure failures; do not waive code/test failures as runner-allocation noise.
4. **Run independent-renderer comparisons.** Use a named, versioned SVG renderer and record its version, invocation, fixtures, output dimensions, and pixel comparison method. Prioritize Background input semantics, nested painter order, opacity, fractional half-open boundaries under composed transforms, and Mask/ClipPath composition. Any intentional renderer difference must be justified against the SVG 1.1 normative model.
5. **Resolve discrepancies.** Every reproducible implementation discrepancy gets a minimal regression fixture and a code fix on main, with an independent commit. Update the matrix and repeat the affected focused tests and renderer comparison.
6. **Close documentation only after evidence exists.** Mark individual matrix rows verified only when their stated runtime and parity gates have evidence. Phase C may be marked accepted only after steps 2–5 pass. Preserve the distinction between this bounded track and full SVG conformance.

### Current exit status

- Source-level implementation inventory: reviewed; no concrete missing feature identified in this pass.
- Runtime Go tests: **not executed / blocked**.
- go vet: **not executed / blocked**.
- Race validation: **not executed / blocked**.
- Independent renderer parity: **not executed / blocked**.
- Phase C acceptance: **OPEN**.

The next development action is validation-environment setup and evidence collection, not another speculative implementation slice. If local validation remains unavailable, continue source review only where it can establish a specific actionable defect, and leave acceptance open.


### Validation environment probe (2026-12-15)

- The repository declares Go 1.27.0 in go.mod, and the checked-in GitHub Actions workflow reads that exact version via go-version-file.
- The available local container toolchain is Go 1.23.2, which is below the repository's declared toolchain and is not a valid environment for claiming the requested project validation.
- A shallow clone of the main branch was attempted but could not resolve github.com from this execution environment. No repository checkout was obtained, so no project Go command was run.
- Result: focused tests, go test ./..., go vet ./..., and race validation remain **not executed**. This is an environment/toolchain blocker, distinct from the GitHub Actions runner-allocation issue that remains waived by request. Retry validation only when a Go 1.27.0-compatible toolchain and repository checkout are available.
### Pattern cache migration diagnostic follow-up (2026-12-15)

- A deeper multiline review found additional duplicate cache-entry predicates in the Pattern cache tests and stale expected-value suffixes in failure diagnostics after the earlier deduplication. Removed the repeated predicates and aligned the diagnostic expectations with the remaining three accounting values.
- This remains a source review only. The local container has Go 1.23.2 while the module requires Go 1.27.0, and no repository checkout is mounted there. Do not infer test success from the cleanup; Phase C remains OPEN.
### Background scope / Pattern cache integration regression (2026-12-15)

- Added `TestBackgroundScopeRestoreInvalidatesOnlyItsPatternCacheEntries` to exercise the real `pushBackgroundScope` restore closure rather than calling cache invalidation directly.
- The test models outer and inner Background scopes, cached Pattern tiles, fast-path owners, and an allocated inner Background surface. It checks that leaving the inner scope releases only inner reservations and clears only inner fast-path references, while preserving the outer tile and owner; final render cleanup must release the remaining resources.
- Source-level review only: this test has not been compiled or executed because the available container is Go 1.23.2 and the module requires Go 1.27.0. Phase C remains OPEN.
### One-shot Background scope restoration (2026-12-15)

- Fixed `pushBackgroundScope` restore closures to be one-shot. Previously, an explicit restore followed by a deferred second invocation could overwrite a newer active nested scope with the older scope's parent pointer.
- Added `TestPushBackgroundScopeRestoreIsOneShot`: it allocates and releases an outer Background surface, pushes a newer scope, invokes the old restore closure again, and asserts the newer scope remains active before normal cleanup.
- This is a source-reviewed fix and regression test; compilation and runtime execution remain pending because the available local Go toolchain is 1.23.2 while go.mod requires Go 1.27.0. Phase C remains OPEN.
### Stack-ordered Background scope restoration (2026-12-15)

- Extended the restore-closure hardening: a restore attempted while a child frame is active now leaves the parent frame and its owned surface untouched. The closure remains eligible to restore once the child has exited; successful restoration remains one-shot.
- Added `TestPushBackgroundScopeRestoreWaitsForChildScope`, using an inner accumulate frame that shares the outer `new` frame's surface. It verifies an out-of-order parent restore neither pops the child nor releases the shared surface, then verifies normal child/parent unwinding releases the reservation.
- Runtime validation remains pending; Phase C stays OPEN.


### Minimum toolchain update (2026-12-15)

- The module minimum is now Go 1.23.0 (previously 1.27.0), per project direction. The checked-in Actions workflow reads `go.mod` through `go-version-file`, so it follows this requirement without a separate hard-coded version change.
- All prior references to Go 1.27.0 in this document are historical validation notes; the current execution requirement is Go 1.23.0 or newer.
- Re-run focused Background tests, the full suite, vet, and race checks with the available Go 1.23.2 environment. Phase C remains OPEN until executable and independent-renderer acceptance gates pass.


### Go 1.23.2 validation retry (2026-12-15)

- The module now declares Go 1.23.0, so the available Go 1.23.2 toolchain satisfies the minimum; the former Go 1.27.0 toolchain blocker is no longer applicable.
- Reviewed all 16 non-test Go source files for known Go 1.24+ standard-library API dependencies. This targeted static audit found no such use in production source, but it is not a compile/test result and does not cover every test helper/API.
- Retried obtaining the exact current `main` checkout with `git clone --depth 1 --branch main https://github.com/jilieryuyi/svg2image.git`; the environment could not resolve `github.com`. Therefore focused tests, `go test ./...`, `go vet ./...`, `go test -race ./...`, and independent renderer comparisons remain **not executed**.
- Current blocker: source checkout/network access, not the Go version and not the waived GitHub Actions runner-allocation issue. Phase C remains OPEN.


### BackgroundImage feTile input-region coverage (2026-12-15)

- Added `background_image_tile_input_region_test.go`. The fixture narrows an earlier named intermediate, then uses `feTile in="BackgroundImage"` and verifies the built-in input retains the complete filter-region source tile.
- This is source-level regression coverage only. Run the focused test and full Go validation, then compare the fixture with an independent SVG 1.1 renderer before marking the behavior accepted. Phase C remains OPEN.


- Added `background_alpha_tile_input_region_test.go` alongside `background_image_tile_input_region_test.go`. Both built-in backdrop inputs now have focused `feTile` regressions proving that their source tile uses the full filter region even when the preceding primitive has a narrower subregion. These are source-level fixtures only; runtime and independent SVG 1.1 renderer checks remain pending.


### feTile input-region selection matrix (2026-12-15)

- Centralized `feTile` source-region selection in `filterTileInputRegion` and added a table-driven unit matrix in `filter_tile_input_region_test.go`.
- The matrix explicitly distinguishes built-in filter inputs (full filter region), named results (their recorded primitive subregion), and omitted input (current result region). Existing BackgroundImage/BackgroundAlpha integration fixtures cover the backdrop pixel behavior.
- Source-level review only; focused tests, full suite, vet, race checks, and independent SVG 1.1 renderer comparisons remain pending. Phase C remains OPEN.


- Added `filter_tile_surface_bounds_test.go` to cover `feTile` pixel mapping with non-zero source origins and negative destination coordinates, plus clearing a destination when the clipped source region is empty. These are source-level regression cases; runtime and independent-renderer validation remain outstanding.


- Added `filter_tile_clipped_source_region_test.go` to cover partially out-of-bounds tile source rectangles, including negative-coordinate surfaces. Expected pixels are derived from the clipped source bounds and verify stable 2D repetition without out-of-bounds reads. Runtime execution and independent renderer comparison remain pending.


- Added first-primitive `feMerge` default-input coverage: an omitted `feMergeNode in` alongside explicit `BackgroundAlpha` must use `SourceGraphic`, and source-surface planning must distinguish this from backdrop-only merge graphs. Runtime execution and independent renderer comparison remain pending.


### feBlend dual backdrop inputs (2026-12-15)

- Added `background_blend_two_input_regression_test.go` to cover simultaneous `BackgroundImage` and `BackgroundAlpha` inputs, plus source-surface planning for backdrop-only versus explicit SourceGraphic blend inputs.
- This adds a dedicated feBlend case alongside existing BackgroundAlpha feComposite and feMerge coverage. Runtime execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### feDisplacementMap dual backdrop inputs (2026-12-15)

- Added `background_displacement_two_input_regression_test.go` to cover simultaneous BackgroundImage and BackgroundAlpha inputs, including the requirement that SourceGraphic be omitted for backdrop-only graphs but retained when either input explicitly references it.
- Runtime execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### feComposite dual backdrop inputs (2026-12-15)

- Added `background_composite_two_input_regression_test.go` to cover simultaneous BackgroundImage and BackgroundAlpha inputs through feComposite, plus SourceGraphic planning when either input explicitly requests it.
- Runtime execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### feComposite arithmetic backdrop inputs (2026-12-15)

- Added `background_composite_arithmetic_regression_test.go` to exercise arithmetic feComposite with BackgroundImage and BackgroundAlpha, including the k2 identity path and backdrop-only SourceGraphic planning.
- Runtime execution and independent SVG renderer comparison remain pending; Phase C remains OPEN.


### Backdrop primitive input-region union (2026-12-15)

- Added `filter_primitive_background_input_region_test.go` to cover full-filter-region behavior when BackgroundImage or BackgroundAlpha is combined with named results across two-input primitives and feMerge.
- Includes empty named-result cases to ensure a backdrop input remains a valid full-region contributor. Runtime execution remains pending; Phase C remains OPEN.


### Nested backdrop snapshot isolation (2026-12-15)

- Added `background_nested_snapshot_copy_on_write_test.go` for direct nested Background snapshot coverage.
- Verifies copy-on-write isolation at both nesting levels, correct parent restoration, unchanged original backdrop pixels, and release of all snapshot budget reservations.
- Runtime execution remains pending; Phase C remains OPEN.


### Nested snapshot out-of-order restore guard (2026-12-15)

- Added `background_nested_snapshot_out_of_order_restore_test.go` with `TestBackgroundSnapshotOuterRestoreWaitsForNestedSnapshot`.
- The regression attempts to restore an outer private Background snapshot while an inner snapshot is still active. It requires the premature restore to leave the active child, both owned surfaces, and pixel accounting unchanged.
- It then restores the child, retries the parent restore, and verifies original-owner restoration plus complete surface and pixel-budget release.
- This pins strict LIFO cleanup under an out-of-order defer/restore attempt. The test is committed on `main`; runtime Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### One-shot Background snapshot restoration across later scopes (2026-12-15)

- Added `background_snapshot_restore_is_one_shot_test.go` with `TestBackgroundSnapshotRestoreIsOneShotAcrossNewerScope`.
- The regression restores a private snapshot, opens a newer Background scope, and invokes the old snapshot restore closure again. It verifies that the newer scope remains active and temporary-pixel accounting is unchanged, then confirms normal cleanup restores the original owner.
- This complements the nested LIFO/out-of-order restore cases by checking stale-closure safety after a successful restore. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### feBlend dual-backdrop input ordering (2026-12-15)

- Added `background_blend_dual_input_order_test.go` with `TestFeBlendPreservesBackgroundImageAndAlphaInputOrder`.
- Renders the same backdrop-derived feBlend graph with `BackgroundImage` and `BackgroundAlpha` in opposite input positions, then checks that the resulting pixels preserve the input-order distinction and remain non-transparent.
- This complements the existing dual-input presence/source-planning test by covering rendered input ordering. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Chained feBlend named-result/backdrop inputs (2026-12-15)

- Added `background_blend_named_result_backdrop_chain_test.go`.
- Covers a first feBlend that combines `BackgroundImage` and `BackgroundAlpha` into a named result, followed by a second feBlend that consumes that named result and `BackgroundAlpha` again.
- Verifies the chained backdrop-only graph renders without introducing the filtered element's blue SourceGraphic and that source-surface planning does not allocate SourceGraphic unnecessarily. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### feBlend linearRGB backdrop inputs (2026-12-15)

- Added `background_blend_linear_rgb_inputs_test.go` with `TestFeBlendBackgroundInputsHonorLinearRGBInterpolation`.
- Renders a backdrop-only feBlend using the same BackgroundImage/BackgroundAlpha inputs under `sRGB` and `linearRGB` interpolation, verifying both produce non-transparent output and that the selected interpolation space affects the result.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### linearRGB feBlend backdrop output-allocation failure and retry (2026-12-15)

- Added `background_blend_linear_rgb_output_allocation_failure_test.go`.
- Forces the final feBlend output-surface allocation to fail after BackgroundAlpha materialization and both linearRGB input conversions have consumed the available temporary-pixel budget.
- Verifies all temporary allocations return to the caller's baseline, the destination and immutable backdrop remain unchanged, Filter recursion state is cleared, and a retry with recovered capacity succeeds using the same backdrop.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### linearRGB feBlend second-input allocation failure and retry (2026-12-15)

- Added `background_blend_linear_rgb_second_input_allocation_failure_test.go`.
- Constrains the temporary-pixel budget so BackgroundAlpha materialization and the first linearRGB input conversion can allocate, but the second conversion cannot.
- Verifies the first conversion and BackgroundAlpha temporary storage are released, the destination and caller-owned backdrop remain unchanged, Filter recursion state is cleared, and a retry succeeds after capacity recovery.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### linearRGB feBlend refreshes changed backdrop after allocation failure (2026-12-15)

- Added `background_blend_linear_rgb_refresh_after_failure_test.go`.
- Forces the final output allocation to fail after BackgroundAlpha materialization and both linearRGB input conversions.
- Mutates both backdrop color and alpha before retrying the same Filter in the same background scope.
- Verifies the retry uses the refreshed green/opaque backdrop rather than stale pre-failure input state, and leaves temporary-pixel and Filter recursion state clean.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### linearRGB chained named-result backdrop feBlend (2026-12-15)

- Added `background_blend_linear_rgb_named_result_chain_test.go` with `TestFeBlendLinearRGBNamedBackdropResultCanFeedAnotherBlend`.
- Exercises a two-primitive backdrop-only chain: the first linearRGB feBlend combines BackgroundImage/BackgroundAlpha into a named result, and the second consumes that result with BackgroundAlpha.
- Compares sRGB and linearRGB output to verify interpolation remains effective across the named-result boundary; both outputs must remain visible.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### default linearRGB interpolation for backdrop feBlend (2026-12-15)

- Added `background_blend_default_linear_rgb_test.go` with `TestFeBlendBackgroundInputsDefaultToLinearRGB`.
- Renders the same BackgroundImage/BackgroundAlpha feBlend without an interpolation declaration, with explicit linearRGB, and with explicit sRGB.
- Requires the default result to match explicit linearRGB and differ from sRGB, covering the SVG filter primitive default on real backdrop inputs.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### default linearRGB backdrop feBlend mode matrix (2026-12-15)

- Added `background_blend_default_linear_rgb_modes_test.go` with a table-driven rendered regression for all five supported feBlend modes: normal, multiply, screen, darken, and lighten.
- For each mode, the test compares the undeclared default against explicit `color-interpolation-filters="linearRGB"` while consuming both BackgroundImage and BackgroundAlpha.
- This extends the default-space check beyond the existing multiply-only fixture. Runtime execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### backdrop feBlend mode matrix distinguishes interpolation spaces (2026-12-15)

- Strengthened `background_blend_default_linear_rgb_modes_test.go`: each of the five supported blend modes now renders three variants (undeclared default, explicit linearRGB, explicit sRGB).
- Requires the default to equal explicit linearRGB and differ from explicit sRGB for every mode. This prevents a false-positive fixture where the test data accidentally produces identical output in both spaces.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### backdrop feBlend primitive color-space override (2026-12-15)

- Added `background_blend_primitive_color_interpolation_override_test.go`.
- Verifies a primitive-level sRGB declaration overrides a filter-level linearRGB declaration, and a primitive-level linearRGB declaration overrides filter-level sRGB.
- Requires the fixture to produce distinct sRGB and linearRGB pixels, preventing a vacuous precedence check.
- Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### BackgroundAlpha transparent / partial / opaque coverage levels (2026-12-15)

- Added `background_alpha_transparency_levels_test.go`.
- Exercises a non-zero-origin backdrop with transparent, partially covered, and fully opaque pixels. It verifies BackgroundAlpha emits alpha-only black at each level (0, 96, and 255), strips source RGB, and accounts for exactly one derived surface reservation.
- Source-level regression only; runtime Go tests and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### BackgroundAlpha composite-in transparency integration (2026-12-15)

- Added `background_alpha_composite_transparency_integration_test.go`.
- Exercises one SVG-level `feComposite operator="in"` over transparent, half-alpha, and opaque backdrop pixels, checking the resulting composited alpha at each location (0, 192, and 255).
- This complements the direct alpha-surface extraction matrix with a real Filter graph and visible sibling compositing. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### BackgroundImage / BackgroundAlpha normal blend transparency integration (2026-12-15)

- Added `background_blend_normal_transparency_integration_test.go`.
- Exercises a real SVG `feBlend mode="normal"` using BackgroundImage and BackgroundAlpha over transparent, half-alpha red, and opaque green backdrop pixels.
- Checks that transparent backdrop remains transparent, partial coverage remains visible and red-dominant, and opaque coverage remains opaque and green-dominant. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### BackgroundAlpha filter output with mask / clip intersection (2026-12-15)

- Added `background_alpha_mask_clip_intersection_test.go`.
- Exercises a real SVG filter graph using `feComposite in2="BackgroundAlpha" operator="in"`, then applies an alpha mask and ClipPath whose covered regions overlap only in the middle columns.
- Checks that filtered content remains visible with the expected backdrop-derived alpha only inside the mask/clip intersection, and is transparent outside it. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### BackgroundAlpha composite source/backdrop alpha multiplication (2026-12-15)

- Added `background_alpha_composite_source_alpha_product_test.go`.
- Exercises SVG `feComposite operator="in"` with both the filtered SourceGraphic and the captured BackgroundAlpha at half opacity.
- Verifies the resulting alpha is approximately 64 (0.5 × 0.5), ensuring the operation combines source coverage with backdrop coverage instead of merely copying either alpha. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### BackgroundAlpha sibling snapshot progression (2026-12-15)

- Added `background_alpha_sibling_snapshot_progression_test.go`.
- Renders the same SVG fixture with zero through three completed filtered siblings, checking the visible alpha progression (approximately 128, 192, 240, and 255).
- This turns the previous final-state-only multi-stage check into stage-by-stage assertions, making stale BackgroundAlpha snapshots easier to localize. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Nested BackgroundAlpha scope publication (2026-12-15)

- Added `background_nested_alpha_scope_parent_publication_test.go`.
- Exercises a nested `enable-background="new"` scope seeded from a partially transparent ancestor, applies a half-alpha BackgroundAlpha-filtered contribution inside it, then checks that a later outer sibling observes the nested scope's completed contribution.
- The final alpha is expected near 220; a stale outer snapshot would produce a materially lower result near 192. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


- `background_nested_alpha_region_publication_test.go` covers a nested region-bearing `new` scope publishing a BackgroundAlpha-filtered contribution to its parent. A later outer sibling must observe the updated alpha only inside the explicit region and the original parent alpha outside it; runtime execution and independent-renderer parity remain pending.


- `background_nested_alpha_transformed_region_publication_test.go` combines nested-scope publication with a translated explicit region. The outer sibling verifies that only the transformed device-space region receives the nested contribution; runtime execution and independent-renderer parity remain pending.


- `background_nested_alpha_rotated_region_publication_test.go` covers a nested explicit background region under a 90-degree affine rotation. A later outer sibling verifies publication only at the transformed device-space pixel; runtime execution and independent-renderer parity remain pending.


- `background_nested_alpha_composed_rotation_shear_publication_test.go` combines nested parent publication with a rotation-plus-shear affine transform. The explicit unit region maps to a parallelogram, and a later outer sibling checks that only the included device-pixel center receives the nested contribution. Runtime execution and independent-renderer parity remain pending.


- `background_nested_alpha_parent_child_region_intersection_test.go` covers partially overlapping explicit parent and child background regions. The nested filter reads the seeded parent backdrop only in the overlap, and the later outer sibling verifies the child contribution is published through the parent region boundary. Runtime execution and independent-renderer parity remain pending.


- `background_nested_alpha_contained_child_region_publication_test.go` covers a child background region fully contained by its parent. It verifies child-only publication at the nested pixel, preservation of parent-only backdrop pixels, and clipping outside the parent region. Runtime execution and independent-renderer parity remain pending.


- `background_nested_alpha_disjoint_parent_child_regions_test.go` covers fully disjoint parent and child explicit regions. It verifies that the child cannot read ancestor BackgroundAlpha outside the overlap (which is empty), cannot publish a contribution across the parent's region boundary, and leaves the outer consumer with only the original parent-region backdrop. Runtime execution and independent-renderer parity remain pending.


- `background_three_level_nested_alpha_ancestor_region_test.go` adds a three-level root/middle/leaf nested-scope case. Its staggered explicit regions require the leaf contribution to survive both ancestor publication boundaries only at their common intersection; neighboring root-region pixels and the pixel outside the root region are checked separately. Runtime execution and independent-renderer parity remain pending.


- `TestActiveBackgroundFrameDoesNotSkipUnavailableNearestNewScope` verifies that an unavailable nearest `enable-background="new"` frame shadows an otherwise available outer new frame. Both nearest-frame selection and active-frame rejection are asserted, preventing accidental ancestor fallback for BackgroundImage/BackgroundAlpha. Runtime execution remains pending.


- `TestActiveBackgroundFrameDoesNotFallBackPastUnavailableMiddleNewScope` verifies that an inner accumulate frame does not hide an unavailable middle new scope or permit fallback to an available outer scope. `TestActiveBackgroundFrameUsesSameScopeForImageAndAlphaInputs` records that both background filter input kinds share the same nearest-scope resolver. Runtime execution remains pending.

- `background_alpha_first_mixed_lookup_cache_test.go` verifies the reverse lookup order: BackgroundAlpha is materialized first, BackgroundImage is read in the middle, and BackgroundAlpha is read again. The filter must reuse the same alpha materialization, borrow the active image backdrop without copying it, preserve backdrop pixels, and restore temporary pixel accounting.

- `background_nested_feimage_narrow_alpha_region_test.go` verifies that a nested feImage target's Filter region remains 4×2 while its `feComposite` primitive subregion is an offset 1×2 rectangle at x=1. Pixels on both sides of the subregion must match the no-inner-filter control, proving that a non-zero-origin primitive subregion does not narrow the caller's 4×2 BackgroundAlpha snapshot.

- The same regression asserts that the pixel inside the offset primitive subregion differs from the unfiltered control. Together, the inside and both outside checks ensure that the nested primitive boundary is exercised without clipping or shifting the caller's backdrop.

- `background_nested_feimage_narrow_image_region_test.go` complements the nested BackgroundAlpha narrow-region fixture: a nested Filter copies BackgroundImage only into an offset primitive subregion, while pixels outside that subregion must match an unfiltered control. Runtime Go execution and independent SVG 1.1 renderer comparison remain pending.

### Nested feImage BackgroundImage region isolation (2026-12-15)

- Added `background_nested_feimage_narrow_image_region_test.go` to pair the existing BackgroundAlpha region-isolation regression with a full-color BackgroundImage consumer.
- The nested Filter keeps its full 4×2 Filter region but narrows only the `feComposite` primitive to an offset 1×2 subregion. The inner primitive copies BackgroundImage with arithmetic `k3=1`; outer pixels on both sides must match a render without the nested Filter, while pixels inside the selected column must visibly differ.
- This checks that nested BackgroundImage materialization and primitive clipping do not narrow or replace the caller's outer snapshot. Source-level coverage only; runtime Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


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


### Unavailable backdrop fallback reuse under a tight pixel budget (2026-12-15)

- Added `background_unavailable_inputs_reuse_fallback_budget_test.go` with `TestUnavailableBackgroundInputsReuseOneTransparentSurface`.
- Two consecutive Filter primitives read `BackgroundImage` and `BackgroundAlpha` in opposite input orders without an active `enable-background="new"` scope. The test leaves room for exactly two 2×2 primitive outputs and one 2×2 transparent-black fallback surface.
- Successful rendering therefore verifies that all unavailable backdrop lookups in one Filter invocation reuse the same fallback allocation; the pixel assertions preserve the SVG 1.1 transparent-black behavior, and the budget must return to its pre-invocation baseline.
- The Filter explicitly selects `color-interpolation-filters="sRGB"` so the pixel allowance isolates the three intended surfaces and does not include optional linearRGB conversion work.
- Source-level regression only. Focused Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Unavailable backdrop fallback cleanup after a late Filter failure (2026-12-15)

- Added `background_unavailable_fallback_late_failure_retry_test.go` with `TestUnavailableBackdropFallbackReleasedAfterLateFilterFailure`.
- The first primitive consumes both unavailable background inputs, materializing the shared transparent-black fallback; a later primitive then fails on an unresolved named input.
- The test pins enough capacity for the repaired retry, verifies the failed invocation leaves destination pixels unchanged and restores the exact temporary-pixel baseline and Filter recursion stack, then repairs only the later input and retries using the same budget.
- This complements the successful repeated-lookup budget test by covering error-path release of the invocation-local fallback. Source-level evidence only; Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### feMerge unavailable-backdrop fallback cleanup after a later primitive failure (2026-12-15)

- Added `background_feMerge_unavailable_fallback_late_failure_retry_test.go` with `TestUnavailableBackdropFeMergeFallbackReleasedAfterLateFailure`.
- The first primitive is an `feMerge` whose nodes read `BackgroundImage` and `BackgroundAlpha` while no available `enable-background="new"` scope exists. A later `feBlend` fails on an unresolved named input.
- The regression verifies transactional destination behavior, restoration of the exact temporary-pixel baseline and Filter recursion stack, and a successful retry after repairing only the later input.
- This specifically exercises unavailable fallback acquisition and release through the `feMerge` input path, complementing the existing composite/blend fallback failure regression. Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### Unavailable backdrop feMerge linearRGB fallback budget reuse (2026-12-15)

- Added `background_feMerge_unavailable_linear_rgb_fallback_budget_test.go` with `TestUnavailableBackdropFeMergeLinearRGBReusesOneFallbackAndScratch`.
- A linearRGB `feMerge` alternates repeated `BackgroundImage` and `BackgroundAlpha` nodes with no available `enable-background="new"` frame.
- The tight pixel allowance fits one merge output, one shared transparent fallback, and one reusable linearRGB scratch surface only. Successful rendering and a restored budget baseline guard against duplicate fallback/scratch allocations; every output pixel must remain transparent black.
- Source-level regression only. Runtime Go validation and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


### Unavailable backdrop feMerge subregion named-result redefinition (2026-12-15)

- Added `background_feMerge_unavailable_subregion_named_result_redefinition_test.go` with `TestFeMergeUnavailableBackdropSubregionRedefinesPriorNamedResult`.
- The Filter first defines a non-empty named result, then redefines that same name with an `feMerge` restricted to a one-pixel primitive subregion. Both merge nodes read unavailable `BackgroundImage` / `BackgroundAlpha` inputs without an active `enable-background="new"` scope.
- A following `feMergeNode` consumes the redefined name. The expected transparent output verifies that the previous non-empty result is shadowed, the merge result is constrained to its subregion, and unavailable backdrop inputs remain transparent black.
- Source-level regression only; Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### Three-level feImage with both backdrop inputs at the innermost filter (2026-12-15)

- Added `background_three_level_feimage_innermost_dual_backdrop_inputs_test.go` with `TestThreeLevelFeImageInnermostFilterReadsBothBackdropInputs`.
- The innermost referenced element filter reads `BackgroundImage` and then `BackgroundAlpha` through a named intermediate result. The middle filter independently reads `BackgroundImage`, and the outer filter reads `BackgroundAlpha`, exercising both backdrop channels at all three nested feImage/filter levels.
- A control render omits only the innermost filter; pixel alpha and output differences ensure the innermost dual-input reads contribute to the final three-level result without being overwritten by caller-level snapshots.
- Source-level coverage only; Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### Unavailable nearest new scope across nested feImage backdrop reads (2026-12-15)

- Added `background_unavailable_nested_scope_feimage_backdrop_test.go` with `TestNestedFeImageDoesNotFallBackPastUnavailableNearestNewScope`.
- The outer SVG scope has a painted red backdrop, while the nested nearest `enable-background="new"` scope is deliberately unavailable. An outer filter references a nested target through `feImage`; that target's own filter reads `BackgroundImage` and then `BackgroundAlpha`.
- The filtered render must leave the outer red pixels unchanged, proving the nested feImage render does not bypass the unavailable nearest new scope and expose the available ancestor backdrop. A control without the referenced target filter confirms the feImage path itself produces visible content.
- Source-level regression only; Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### Repeated nested feImage references restore caller new-scope backdrop (2026-12-15)

- Added `background_repeated_nested_feimage_new_scope_restore_test.go` with `TestRepeatedNestedFeImageNewScopeRestoresOuterBackdropSnapshot`.
- The outer `enable-background="new"` scope captures a half-alpha red backdrop. Its Filter evaluates two `feImage` references to the same target group; the referenced group opens its own `enable-background="new"` scope, paints an opaque white backdrop, and runs an inner Filter that reads `BackgroundAlpha`.
- After both nested evaluations, the outer Filter reads `BackgroundAlpha` again. The expected approximately 192 final alpha distinguishes the restored outer half-alpha snapshot from a leaked/reused nested opaque snapshot.
- Source-level regression only; Go execution and independent SVG 1.1 renderer comparison remain pending. Phase C remains OPEN.


### Repeated nested feImage references with both backdrop inputs (2026-12-15)

- Added `background_repeated_nested_feimage_dual_inputs_isolation_test.go` with `TestRepeatedNestedFeImageDualBackdropReadsRemainIsolated`.
- The same target is rendered by two consecutive `feImage` primitives. The target opens its own `enable-background="new"` scope and its Filter consumes both `BackgroundAlpha` and `BackgroundImage`.
- The two intermediate images are compared with `feComposite operator="xor"`. Equivalent nested renders must cancel to transparency; neither render may mutate or contaminate the caller's half-alpha red backdrop.
- This complements the caller-scope restoration regression by checking repeatability of the nested dual-input render itself. Go execution and reference-renderer comparison remain pending; Phase C remains OPEN.


### Nested feImage target with sibling filters reading separate backdrop inputs (2026-12-15)

- Added `background_nested_feimage_sibling_filters_backdrop_snapshot_test.go` with `TestNestedFeImageSiblingFiltersKeepBackdropSnapshotConsistent`.
- The referenced target opens one `enable-background="new"` scope and contains two sibling filtered children: one Filter reads `BackgroundAlpha`, while the other reads `BackgroundImage`.
- The outer Filter renders the same target twice through consecutive `feImage` primitives and XOR-composites the results. Matching output verifies that the target's backdrop state remains consistent across independent child Filter invocations and repeated nested renders; the caller's half-alpha red backdrop must remain unchanged.
- Source-level regression only. Go execution and independent SVG 1.1 renderer comparison remain pending; Phase C remains OPEN.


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
