# Phase C Background Cache Progress

Updated: 2026-12-15

## Scope

This note tracks incremental regression work for Phase C of the Background Filter Inputs and Pattern-cache lifecycle work recorded in [`ROADMAP.md`](ROADMAP.md). Phase C remains open. This note does not declare Pattern acceptance or Filter Background Inputs complete.

## Shared Pattern definition across sibling Background scopes

- Added `background_sibling_scope_shared_pattern_fast_path_test.go` with `TestSharedPatternFastPathIsClearedBetweenSiblingBackgroundScopes`.
- Unlike the sibling-isolation test that uses separate Pattern objects, this regression reuses one `svgPattern` definition object across the root frame and two sequential sibling `enable-background:new` frames.
- It checks that exiting each sibling clears the shared definition's contextual fast-path fields and evicts only that sibling's tile; the root frame's cached tile remains available and can be rebound after both siblings exit.
- Final cache shutdown and root-scope restoration must release all tile and temporary-pixel reservations.
- The test was committed directly to `main` as `fb4e2c46bd4460ee89c0e8ca273957c10361941b`.

## End-to-end shared Pattern snapshot isolation

- Added `background_shared_contextual_pattern_sibling_snapshot_test.go` with `TestSharedContextualPatternReadsEachSiblingBackgroundSnapshot`.
- The fixture paints two sibling `enable-background:new` groups with different backdrop alpha values, then paints both targets using the same contextual Pattern definition. A Filter inside the Pattern content reads `BackgroundAlpha`.
- Pixel assertions require the same Pattern definition to observe each sibling's own backdrop snapshot rather than reusing a cached tile from the other sibling.
- Committed directly to `main` as `c3bed4a10354bae495ed3a84b1ae7fd48a7ed4ad`.
- This is authored source coverage only. Runtime Go execution, `go vet`, race checks, and independent SVG renderer comparison have not been performed in this environment. Do not treat the regression as a passing runtime result.

## Remaining phase gates

- Continue auditing Pattern cache ownership and Background generation transitions across nested, sibling, accumulate, and snapshot scopes.
- Keep failure/retry paths transactional: failed allocations or Filter evaluation must not publish partial pixels, leak surfaces, or invalidate unrelated live cache entries.
- Run focused and full Go tests, `go vet`, and race checks when a local Go toolchain and checkout are available.
- Compare representative SVG fixtures against an independent SVG 1.1 renderer before formal acceptance.
- Keep GitHub Actions runner-allocation failures non-blocking under the user's temporary waiver; do not weaken workflows to mask them.


## End-to-end shared Pattern BackgroundImage isolation

- Added `background_shared_contextual_pattern_sibling_image_test.go` with `TestSharedContextualPatternReadsEachSiblingBackgroundImage`.
- The fixture reuses one contextual Pattern definition in sibling `enable-background:new` scopes with distinct red and lime backdrop pixels. A Filter inside Pattern content reads `BackgroundImage` through `feComposite`.
- Pixel assertions require the Pattern build in each sibling to observe its own backdrop image, not a tile rasterized against the other sibling's snapshot.
- Committed directly to `main` as `f5aeb890afa390aab58cd11f8ea7d34b477d1363`.
- Runtime Go execution and independent renderer comparison remain pending; this source-level regression is not a passing test result.


## Shared contextual Pattern with both backdrop inputs across sibling scopes

- Added `background_shared_contextual_pattern_dual_inputs_sibling_test.go` with `TestSharedContextualPatternRefreshesBothBackdropInputsAcrossSiblings`.
- One contextual Pattern definition is reused by sibling `enable-background:new` scopes with different backdrop colors and alpha values. Its child Filter consumes both `BackgroundAlpha` and `BackgroundImage`.
- The regression renders the siblings in both traversal orders, requires pixel-identical output for each order, and checks that the two scopes produce distinct backdrop-dependent results.
- Committed directly to `main` as `a529b29e0dd3369d54714eca93dd1f90efcf831b`.
- This remains source-level coverage only. Runtime Go tests, `go vet`, race checks, and independent renderer comparison have not been performed.


## Shared contextual Pattern across nested Background scopes

- Added `background_shared_contextual_pattern_nested_scope_test.go` with `TestSharedContextualPatternUsesNearestNestedBackgroundSnapshot`.
- The same Pattern definition and Filter are sampled once in an outer `enable-background:new` scope and again in a nested `new` scope. The Filter consumes both `BackgroundAlpha` and `BackgroundImage`.
- Pixel assertions require distinct outer/inner backdrop-dependent output and verify the nested Pattern sees the nested lime contribution rather than reusing the outer Pattern tile.
- Committed directly to `main` as `d32c818953303321b18e82d736c3bb7cb50204c9`.
- Runtime Go execution and independent renderer comparison remain pending; this is source-level regression coverage only.


## Nested new / accumulate / new Pattern cache unwind

- Added `background_nested_new_accumulate_new_pattern_cache_test.go` with `TestNestedNewAccumulateNewPatternCacheOwnershipAndUnwind`.
- The regression reuses one contextual Pattern through an outer `new` frame, an `accumulate` descendant, a nested `new` frame, and an inner `accumulate` publication.
- It verifies that accumulate frames preserve the nearest-new cache identity, the nested new frame owns a distinct tile, publication refreshes only the inner generation, and ordered unwind restores the still-live outer tile.
- Final teardown asserts all Pattern entries, fast-path owners, and temporary-pixel reservations are released.
- Committed directly to `main` as `9b60403859b641662e213750f5e4627edfb198e8`.
- Runtime Go execution, vet/race checks, and independent renderer comparison remain pending; this source-level test is not evidence of a passing runtime result.


## Nested Pattern Filter failure preserves ancestor cache and retries

- Added `background_nested_pattern_filter_failure_retry_cache_test.go` with `TestNestedBackgroundPatternFilterFailurePreservesAncestorCacheAndRetries`.
- The test first populates an ancestor Background frame's contextual Pattern tile, then enters a nested `enable-background:new` frame and attempts to build a parent Pattern containing a nested Pattern whose Filter deliberately fails on an unsupported primitive.
- The failed build must publish neither parent nor child tiles, retain the ancestor tile and pixels unchanged, and unwind Pattern-build/Filter stacks without leaks.
- After repairing only the nested Filter, the same Pattern definitions, cache, and live Background frames must successfully build both nested tiles. Leaving the inner scope must evict only its entries and restore ancestor cache reuse.
- Committed directly to `main` as `b2fa52bd3899dc090b06da2c4241091530d6903e`; budget assertion correction committed as `3fffcc107b2078b90d7930e5816a3ba875212e8d`.
- Runtime Go execution, vet/race checks, and independent renderer comparison remain pending. This source-level regression is not a passing runtime result.


## Parent Pattern partial failure retains completed nested tile in Background scope

- Added `background_nested_pattern_parent_partial_failure_test.go` with `TestNestedPatternParentFailureRetainsCompletedChildWithinBackgroundScope`.
- The test creates nested `enable-background:new` frames and builds a parent contextual Pattern whose first child samples a nested Pattern successfully, then whose later unsupported SVG element makes the parent tile build fail.
- It verifies the completed child tile remains cached under the active inner Background frame while the incomplete parent tile is not published. After repairing only the parent's trailing content, retry must reuse the exact child tile and publish the parent.
- Inner-scope unwind must then evict both nested entries and fast paths while preserving the outer Background surface; final unwind releases all remaining temporary resources.
- Committed directly to `main` as `82029ae564aae751751160f7f1c206ff165a6c0a`; follow-up corrected contextual-key lookup and the expected post-unwind reservation as `0967027dd264e8485fb324a371cd43a121ec5ee9`.
- Runtime Go execution, vet/race checks, and independent renderer comparison remain pending; no passing runtime result is claimed.

- Follow-up assertions now also verify that a failed parent build registers no parent fast path, the successful retry leaves exactly the two completed Pattern owners, and inner-scope unwind clears both owners and all build/Filter stack state. Committed as `55d5fc9488ca9f21ce0187bd4561818cc6d2ce9f`.


## Reject Pattern tiles built across Background generation transitions

- Updated `patternContextCache.getOrBuild` to re-check the active nearest-new Background frame and its generation after the tile builder returns, before publishing the tile.
- This closes a publication window where a nested render could advance an `accumulate` owner's generation while a Pattern tile was being rasterized; without the re-check, pixels assembled across snapshot versions could be inserted under the earlier generation key.
- On mismatch, the unpublished tile's deferred release rolls back its temporary-pixel reservation. A later lookup can retry against the current generation.
- Added `pattern_context_cache_generation_changes_during_build_test.go` to simulate a generation advance inside the builder, assert no stale entry or fast path survives, then verify a current-generation retry and complete cache teardown.
- Source change committed as `50dd2212f43617111188e6231b5b9facc8dbd06a`; regression committed as `496c6f2d438e2b3942319b8d88ff948c65542589`.
- Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. This source-level change is not a passing runtime result.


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


## Unavailable Background scope Pattern Filter failure/retry

- Added `background_unavailable_scope_pattern_filter_failure_retry_test.go` with `TestUnavailableBackgroundScopePatternFilterFailurePreservesAncestorAndRetries`.
- The test starts with a cached ancestor Pattern, enters a nearer unavailable `new` Background scope, and forces a nested Pattern Filter build to fail. It checks that failed child/parent builds publish no entries, release their temporary allocations, unwind Filter/build guards, and leave the ancestor tile and pixels untouched.
- After repairing only the nested Filter, the same Pattern definitions and cache must successfully publish child and parent tiles keyed to the unavailable scope identity, even though there is no active Background snapshot.
- Unwinding the unavailable scope must reclaim only its nested cache entries and fast-path owners, preserve ancestor reuse, and release all remaining resources at final teardown.
- Committed directly to `main`; runtime Go tests, vet/race checks, and independent renderer comparison have not been performed. Phase C remains OPEN.


## Failed Pattern build after Background generation advance

- Updated `patternContextCache.getOrBuild` so an error-returning tile builder cannot leave older-generation cache entries and Pattern fast-path owners resident after it has advanced the same active Background frame.
- Reclamation is deliberately conditional on the original frame still being active. A failed build that entered a different nested frame must not evict a suspended ancestor's still-valid cache.
- Added `pattern_context_cache_failed_build_generation_transition_test.go`: a build advances the frame generation and then returns an error; the test checks immediate removal of old entries/fast paths, release of both old and unpublished tile reservations, and a successful retry using the current generation.
- Committed directly to `main`. Runtime Go tests, vet/race checks, and independent renderer comparison have not been performed; Phase C remains OPEN.


## Nested Background frame transition followed by Pattern build failure

- Added `pattern_context_cache_failed_nested_frame_transition_test.go` covering a failed tile build that changes the active Background frame before returning an error.
- The regression ensures failure cleanup releases the unpublished reservation without treating the suspended ancestor generation as stale: the ancestor cache entry, pixel contents, and fast-path owner must remain intact.
- After restoring the ancestor frame, its existing tile must remain reusable without another allocation. Closing the cache must release all resources.
- Committed directly to `main`; runtime Go tests, vet/race checks, and independent renderer comparison have not been performed. Phase C remains OPEN.


## Pattern failure-generation retry isolation

- Added `pattern_context_failure_generation_retry_isolation_test.go`.
- The test records a non-zero failure-generation value after a failed Pattern build, then verifies an unrelated healthy Pattern build and a repaired retry both succeed without changing that historical value.
- It also checks that only the two completed tiles are cached and all temporary-pixel reservations are released on cache close.
- Runtime Go tests, vet/race checks, and independent renderer comparison have not been performed. Phase C remains OPEN.



## Unavailable sibling Background scopes and Pattern tile isolation

- Added `pattern_context_unavailable_sibling_background_scopes_test.go` with `TestContextualPatternDoesNotReuseTilesAcrossUnavailableSiblingScopes`.
- The regression reuses one contextual Pattern definition at root scope and in two sequential unavailable `enable-background:new` sibling scopes. It verifies each sibling receives a distinct tile even though both have no available Background snapshot, each sibling's teardown evicts only its own tile, and the root tile remains reusable between and after siblings.
- Final render-cache shutdown checks that all entries, fast-path owners, and temporary-pixel reservations are released.
- Committed directly to `main` as `7880119c5c4785a530b9a941b08ed1b08e66669f`. Runtime Go tests, vet/race checks, and independent renderer comparison remain pending; Phase C remains OPEN.


## Mixed-availability sibling Background scopes and Pattern cache ownership

- Added `pattern_context_mixed_availability_sibling_scopes_test.go` with `TestContextualPatternSeparatesAvailableAndUnavailableSiblingScopes`.
- The same contextual Pattern definition is rendered in three sequential sibling `enable-background:new` frames: an available Background frame, an unavailable frame with no Background snapshot, and another available frame.
- The regression checks that each frame receives a distinct tile, the unavailable frame does not inherit an available sibling's snapshot, and each scope exit immediately clears its tile, fast-path references, and temporary-pixel reservation.
- Final render-cache shutdown must leave no Pattern state or reserved pixels. Committed directly to `main` as `d787d5a3faeafa30f87a18e66412d5752ed1dda8`.
- Runtime Go tests, `go vet`, race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


## Nested Background snapshot allocation failure and retry

- Added `background_nested_snapshot_allocation_failure_retry_test.go` with `TestNestedBackgroundSnapshotAllocationFailureCanRetry`.
- The regression builds an owner Background surface and an outer snapshot, exhausts the remaining temporary-pixel budget, and verifies a nested snapshot allocation failure leaves the outer frame and its pixels unchanged.
- After releasing the artificial budget pressure, the same nested snapshot operation must succeed and copy the current outer snapshot contents. Both nested restore paths must reinstate their parent frames and release every temporary-pixel reservation.
- Committed directly to `main` as `c0958bb4cd4bf49680a403a20650cefa140aea66`. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


## Keep caller BackgroundImage and BackgroundAlpha paired across nested feImage rendering

- Added `background_nested_feimage_pins_caller_background_pair_test.go` with `TestNestedFeImageCannotSplitCallerBackgroundImageAndAlphaFrames`.
- The outer Filter first resolves `BackgroundImage`, then renders a transformed nested `feImage` whose content Filter independently reads `BackgroundImage`, and only afterward resolves the caller's `BackgroundAlpha`.
- The regression compares nested backdrop-read and baseline renders. The nested Filter must affect its own transformed feImage pixels without changing the caller's alpha input or splitting the caller's two Background inputs across frames.
- Committed directly to `main` as `8639c1b6122b03bd44c1881353557d8bedfb6eab`. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


## Unavailable caller Background frame remains unavailable across nested feImage

- Added `background_nested_feimage_unavailable_caller_frame_test.go` with `TestNestedFeImageCannotMakeUnavailableCallerBackgroundAvailable`.
- The outer Filter resolves `BackgroundImage` while no enabled new-scope ancestor exists, then renders a nested `feImage` whose own SVG subtree creates an available `enable-background:new` frame and reads its BackgroundImage.
- The outer Filter subsequently resolves `BackgroundAlpha`; its output must remain fully transparent. A nested frame must not retroactively make the caller's already-resolved unavailable Background frame available.
- Committed directly to `main` as `82d437c222961aa66af47e2b71322428c6cd4864`. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


## Caller BackgroundAlpha-first ordering across nested feImage

- Added `background_nested_feimage_pins_caller_background_pair_alpha_first_test.go` with `TestNestedFeImageCannotSplitCallerBackgroundAlphaAndImageFramesWhenAlphaIsReadFirst`.
- The outer Filter resolves `BackgroundAlpha` before rendering a transformed nested `feImage`; the nested target's Filter independently reads its own `BackgroundImage`. The caller then resolves `BackgroundImage` after nested rendering.
- The regression compares nested-backdrop-read and baseline renders: caller output alpha must remain identical while the nested Filter must still affect its own feImage pixels. This covers the reverse lookup order from the prior caller-BackgroundImage-first regression.
- Committed directly to `main` as `78940caea4cab2ad6fb28abd48369986cc516075`. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


## Nested feImage Mask content Filter preserves caller Background pair

- Added `background_nested_feimage_mask_filter_preserves_caller_pair_test.go` with `TestNestedFeImageMaskFilterPreservesCallerBackgroundPair`.
- The caller Filter resolves `BackgroundAlpha` before rendering a nested SVG through `feImage`. The nested SVG creates its own `enable-background:new` scope and renders Mask content whose Filter reads both `BackgroundAlpha` and `BackgroundImage`; the caller then reads `BackgroundImage`.
- The baseline comparison requires caller output alpha to remain unchanged while the nested Mask Filter changes the nested feImage result. This adds an integration case across feImage, nested SVG, Mask, and dual Background inputs.
- Committed directly to `main` as `fb034b5425477d8b72338310639566c308ab36d2`. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


## Nested feImage inside Mask-content Filter preserves caller Background pair

- Added `background_nested_feimage_inside_mask_filter_preserves_caller_pair_test.go` with `TestNestedFeImageInsideMaskFilterKeepsCallerBackgroundPairPinned`.
- The caller Filter pins `BackgroundAlpha`, renders an outer nested SVG through `feImage`, and that SVG's Mask-content Filter performs another `feImage` reference. The referenced target optionally runs a Filter reading both `BackgroundAlpha` and `BackgroundImage`; afterward the caller resolves `BackgroundImage`.
- The regression compares nested dual-backdrop reads against a baseline: caller output alpha must remain unchanged, while the nested target Filter must affect the inner Mask-content feImage result. This extends coverage from Mask-content dual-input Filters to feImage recursion originating inside Mask content.
- Committed directly to `main` as `7a29fd93e0479c74481e748c9e91a431b09b5cd2`. Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


## Nested Mask feImage late failure restores caller Background for retry

- Added `background_nested_mask_feimage_failure_restores_caller_test.go` to exercise an error path through an outer Filter's `feImage`, a referenced target's Mask, a Mask-content Filter's second `feImage`, and the innermost target Filter reading both `BackgroundAlpha` and `BackgroundImage`.
- The innermost Filter injects a late unsupported primitive after both Background inputs are consumed. The test requires destination atomicity, exact caller Background scope/pixel preservation, and empty Filter/feImage/Mask/ClipPath recursion state after failure; removing the injected primitive must allow a visible retry.
- The test was committed directly to `main` as `7b79933b794723b9bd13011d2e5443a164477087` after refining the fixture so the failure occurs in the target reached by the Mask-content feImage.
- Runtime Go tests, vet/race checks, and independent SVG renderer comparison remain pending; Phase C remains OPEN.


## Repeated BackgroundAlpha reads in feBlend named-result chains

- Added `background_alpha_repeated_feBlend_named_result_chain_test.go` with `TestBackgroundAlphaRepeatedFeBlendNamedResultChainUsesStableSnapshot`.
- The regression exercises a three-stage named-result chain that reads `BackgroundAlpha` repeatedly through `feBlend`, covering both a semi-transparent backdrop and a fully transparent backdrop with different blend-mode sequences.
- Each repeated-lookup render is compared pixel-for-pixel with a control chain that materializes `BackgroundAlpha` once as a named result and reuses that immutable snapshot. Both paths run with a constrained temporary-pixel budget and must restore their reservations and filter recursion stack.
- Committed directly to `main`; runtime Go tests, vet/race checks, and independent SVG renderer comparison remain pending. Phase C remains OPEN.


## Repeated dual Background inputs in sRGB feMerge

- Added `background_feMerge_repeated_dual_background_snapshot_budget_test.go` with `TestFeMergeRepeatedDualBackgroundInputsReuseSingleAlphaSnapshot`.
- The regression alternates `BackgroundImage` and `BackgroundAlpha` twice in one sRGB `feMerge`. A constrained temporary-pixel budget allows exactly the merge output and one lazily materialized alpha snapshot, proving repeated alpha nodes reuse the same snapshot and image nodes borrow the immutable backdrop.
- It also verifies backdrop immutability, budget restoration, filter-stack cleanup, and non-empty output. Committed directly to `main`; runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


## Repeated dual Background feMerge cleanup after a later primitive failure

- Added `background_feMerge_repeated_dual_background_late_failure_retry_test.go` with `TestFeMergeRepeatedDualBackgroundSnapshotReleasedAfterLaterFailure`.
- The filter alternates `BackgroundImage` and `BackgroundAlpha` twice in one `feMerge`, then proceeds to a `feBlend`. A constrained budget is sized for SourceGraphic, the merge output, and one shared alpha snapshot, forcing the subsequent primitive output allocation to fail.
- The regression checks destination atomicity, caller backdrop immutability, temporary-pixel rollback, filter-stack cleanup, and a successful retry using the same filter graph and caller backdrop. Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


## feMerge dual-background reads followed by a default input node

- Added `background_feMerge_dual_background_then_default_input_test.go` with `TestFeMergeDualBackgroundReadsKeepDefaultNodeInputAsPreviousResult`.
- The fixture first produces a named `alpha-gated` result using `BackgroundAlpha`, then reads `BackgroundImage` and `BackgroundAlpha` in the same `feMerge`, followed by a node with omitted `in`. Its output is compared byte-for-byte with a control fixture where that final node explicitly names `alpha-gated`.
- This covers the interaction between the pinned dual-background lookup path and SVG's default `feMergeNode` input behavior. Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


## Dual Background snapshot reuse across feMerge and feComposite

- Added `background_feMerge_then_feComposite_background_alpha_test.go` with `TestFeMergeDualBackgroundSnapshotIsSharedWithFollowingFeComposite`.
- The filter first consumes both background inputs in a named `feMerge`, then consumes `BackgroundAlpha` again as `feComposite in2`. The composite's omitted primary input is compared byte-for-byte with an explicit reference to the named merge result.
- This covers snapshot lifetime and default-primary-input behavior across primitive boundaries, not only within one merge. Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


## Dual Background snapshot across feMerge → feComposite → feBlend

- Added `background_feMerge_feComposite_feBlend_background_chain_test.go` with `TestDualBackgroundSnapshotAcrossFeMergeCompositeBlendChain`.
- The chain reads both BackgroundImage and BackgroundAlpha in a named `feMerge`, reads BackgroundAlpha again as the following `feComposite in2`, and finally reads BackgroundImage in `feBlend in2`.
- The final blend's omitted primary input is compared byte-for-byte with an explicit reference to the preceding named composite result. This extends the cross-primitive coverage to a three-stage pipeline while repeatedly resolving both pinned backdrop inputs.
- Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


## Dual Background Filter inputs refreshed across sibling scopes

- Added `background_dual_input_filter_sibling_scope_refresh_test.go` with `TestDualBackgroundFilterInputsRefreshAcrossSiblingScopes`.
- The same Filter definition consumes `BackgroundAlpha` in `feComposite` and `BackgroundImage` in the following `feBlend`, then runs in two sibling `enable-background:new` scopes with different backdrop colors and alpha.
- The fixture renders the sibling scopes in both traversal orders, requires pixel-identical results, and verifies that the two scopes produce distinct nontransparent output. This directly checks that a Filter invocation does not retain either backdrop snapshot across sibling-scope boundaries.
- Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


## Refresh Filter backdrop snapshots after in-place surface mutation

- Added `background_same_surface_mutation_refreshes_filter_snapshots_test.go` with `TestFilterRefreshesBothBackgroundInputsAfterInPlaceSurfaceMutation`.
- The test invokes the same Filter twice with the same `backgroundContext` and the exact same `*image.RGBA` surface pointer. Between invocations it mutates backdrop pixels in place, changing both color and alpha.
- The second invocation must produce different output, proving that neither the prior BackgroundImage pixels nor the prior lazily materialized BackgroundAlpha surface escaped the lifetime of the first invocation. It also checks caller surface immutability during each Filter evaluation, budget restoration, and recursion-stack cleanup.
- Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


## Nested Mask/feImage failure followed by in-place Background refresh

- Extended `background_nested_mask_feimage_failure_restores_caller_test.go` (`TestNestedMaskFeImageLateFailureRestoresCallerBackgroundForRetry`).
- After the nested Filter fails late, the test now clears the pixels of the original caller Background surface in place while retaining the same context and surface pointers, then retries the same outer Filter graph.
- The retry must now produce fully transparent output, proving it did not retain the failed invocation's old BackgroundAlpha snapshot. It also verifies the updated caller surface remains unchanged by rendering and all nested scope stacks are restored.
- Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.


## Pattern cache retry after a real accumulate publication during failed build

- Added `pattern_context_cache_accumulate_failure_retry_test.go` (`TestPatternCacheRefreshesAccumulatedBackdropAfterFailedBuildRetry`).
- The test first publishes a contextual Pattern tile for a Background generation, then simulates a nested accumulate contribution from inside a subsequent tile builder and injects a later build failure.
- It verifies that the actual backdrop pixels and generation advance together, stale cache entries and fast-path owners are reclaimed despite the failure, the old immutable tile is unchanged, and a retry keyed to the new generation captures the newly accumulated pixels.
- Cache close must return all temporary pixel reservations. Runtime Go tests, vet/race checks, and independent renderer comparison remain pending. Phase C remains OPEN.
