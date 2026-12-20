# SVG Filter Background Inputs Design

Status: architecture proposal retained for historical rationale; its original 'unsupported at runtime' status is superseded by the Phase C implementation. BackgroundImage and BackgroundAlpha now have source-level input-resolution/materialization paths, but remain unaccepted pending executed tests and independent SVG 1.1 renderer comparison.

## Why these inputs need a renderer-level change

FillPaint and StrokePaint can be rendered from the filtered element itself. The two background inputs are different: they describe the accumulated backdrop behind the filtered element, before that element is painted.

The current renderer is immediate-mode and paints siblings into the destination in traversal order. renderNode applies an element's Filter before rendering its own content, so the destination may look like a backdrop in the simplest case. It is not a reliable backdrop abstraction, however:

- ClipPath and Mask handling render the target through temporary layers.
- Group opacity and nested SVG viewport clipping also introduce offscreen layers.
- Nested groups and nested Filters can change which accumulated content is visible at a given rendering boundary.
- A destination layer can contain only isolated group content, or be empty, even when the logical backdrop includes content from an ancestor scope.
- The renderer currently has no enable-background parsing or accumulation state.

Copying the current dst surface inside applySVGFilter would therefore produce incorrect results for important nested and isolated cases. Reusing SourceGraphic would be semantically wrong because it contains the filtered element, not the backdrop behind it.

## Required semantics and compatibility profile

This project will implement the legacy SVG 1.1 Filter Effects background-input model as an explicit compatibility feature. This is distinct from modern Filter Effects Level 1: that specification deprecates `enable-background` and does not require it, preferring compositing isolation semantics instead. Do not conflate SVG 1.1 background buffers with CSS stacking-context isolation.

For the SVG 1.1 profile:

- `enable-background` applies to container elements, is not inherited, and has the initial value `accumulate`. The explicit CSS keyword `inherit` still needs computed-value resolution.
- `new` establishes a transparent background buffer for descendants and enables their access to the background inputs. The optional four-number region clips access in the container's user space.
- `accumulate` does not create a buffer by itself. If an ancestor has established a `new` buffer, descendants continue contributing to that active ancestor buffer; otherwise there is no available background buffer.
- A filter's BackgroundImage is the active ancestor background buffer at the filter boundary, containing prior painted content but excluding the filtered element's own graphical content.
- If no ancestor established a background buffer, SVG 1.1 filter processing supplies transparent black for BackgroundImage/BackgroundAlpha rather than substituting SourceGraphic.
- BackgroundAlpha is derived from that same snapshot's alpha channel, with zero RGB.
- A zero width or height in an explicit `new` region disables background access; negative dimensions are invalid. Partial region tuples disable background access, matching SVG 1.1 filter processing.
- The background region and scope must be respected across nested containers. Nested filters, clip/mask wrappers, group opacity, and nested SVG viewports require explicit tests.

The parser added in Phase A covers the value grammar and region validation. Runtime buffer accumulation is not yet implemented. Never substitute SourceGraphic, the current primitive result, or an arbitrary destination layer.

References: [SVG 1.1 Filter Effects, enable-background and background inputs](https://www.w3.org/TR/SVG11/filters.html#EnableBackgroundProperty); [Filter Effects Level 1, deprecated enable-background](https://www.w3.org/TR/filter-effects/#enable-background-property).

## Proposed renderer architecture

### 1. Introduce an explicit background accumulation context

Add a renderer-owned context passed through node traversal rather than treating an arbitrary *image.RGBA destination as the backdrop. The context should describe:

- The active accumulation scope and its enable-background policy.
- The accumulated backdrop surface and its device-space bounds.
- The active scope's parent relationship and isolation boundary.
- Ownership/release callbacks for budgeted snapshots.
- A bounded recursion/depth policy for nested groups and Filters.

Keep foreground rendering and backdrop accumulation distinct. Do not initialize an isolated foreground layer with a backdrop and then composite it wholesale, because that would paint the backdrop twice.

### 2. Define one compositing boundary

At each node boundary, the renderer must make the pre-node backdrop available to a Filter, render the node's foreground result, then update the active accumulation surface exactly once with the composited node result. The same boundary must be used for ordinary geometry, groups, nested SVG viewports, clip/mask wrappers, and Filter results.

This likely requires rendering a node result into a foreground layer before compositing it into the parent destination and accumulation surface. Reuse existing temporary-surface budget accounting; do not create unbounded full-canvas copies.

### 3. Add lazy Filter input materialization

Extend the Filter input resolver with per-invocation lazy caches for BackgroundImage and BackgroundAlpha:

- Allocate only when referenced.
- Snapshot the correct active accumulation surface before the filtered target is composited.
- Clip to the Filter region.
- Derive BackgroundAlpha from the snapshot alpha channel.
- Cache repeated references for one Filter invocation.
- Release every allocated surface exactly once on success and all error paths.

### 4. Validation and compatibility

Recognize the two names in validation only after the renderer context and resolver are implemented. A Filter referencing either input without a valid background context must fail clearly. Keep the current FillPaint/StrokePaint behavior independent.

## Acceptance test matrix

1. A colored sibling painted before the filtered target appears in BackgroundImage.
2. The filtered target itself does not appear in its own BackgroundImage.
3. A transparent backdrop yields transparent BackgroundImage and BackgroundAlpha.
4. BackgroundAlpha contains only the backdrop alpha, with zero RGB.
5. Later siblings do not leak backward into an earlier target's snapshot.
6. Multiple prior siblings accumulate in paint order.
7. enable-background accumulate/new behavior is covered, including explicit regions.
8. Nested groups preserve the specified backdrop scope.
9. Group opacity and isolated offscreen layers do not double-composite or lose the backdrop.
10. ClipPath and Mask wrappers preserve the correct backdrop boundary.
11. Nested Filters capture their own pre-target backdrop without recursion or aliasing.
12. feMerge and two-input primitives can consume both background inputs.
13. Repeated references reuse a single cached snapshot.
14. Allocation exhaustion and render errors release all snapshots and restore the pixel budget.
15. Unsupported background contexts fail explicitly rather than silently substituting another input.

## Implementation increments

- A — Semantics and renderer context: settle enable-background behavior and add a background-context type plus traversal plumbing without enabling the inputs.
- B — Accumulation boundary: separate foreground node output from the backdrop accumulator and cover ordinary siblings, groups, clip/mask, and nested viewport composition.
- C — Filter resolver: implement lazy BackgroundImage/BackgroundAlpha snapshots, cache, region clipping, and cleanup.
- D — Acceptance and enablement: add the full matrix above, update supported-feature documentation, and only then enable validation.

## Verification gate

Run focused tests and go test ./... from a complete Go checkout after each increment. Run go vet ./... after the renderer refactor. The GitHub Actions runner failures are outside this work and remain untouched.


## Invocation-scoped lazy materialization addendum (2026-12-21)

BackgroundImage and BackgroundAlpha are independently materialized on first use. A BackgroundImage-only filter must not pay for an unused alpha raster; an Alpha-only filter must not pay for an unused full-color image raster. If both are requested, the later input is derived/materialized from the same pinned device-space backdrop snapshot. Both allocations are owned by the filter invocation and released on success or failure.

The grouped regressions in `background_test.go` cover Alpha reuse, Image-only budget use, snapshot stability, allocation failure, and retry behavior. These tests remain unaccepted until the exact commit's CI executes successfully and the normative SVG clause audit is complete.

## CI regression triage addendum (2026-12-21)

Run #18572 (`667b9e8`) exposed distinct classes: stale temporary-pixel thresholds after lazy input materialization; fixtures whose later primitive did not consume the earlier result or whose invalid operation was not rejected; source paint/dependency setup yielding transparent SourceGraphic; premultiplied RGBA expectations; and independent nested feImage/Pattern, backdrop-isolation, Mask/ClipPath, and affine-region failures.

Commit `25d7634` updates two late-failure cleanup fixtures so the later primitive consumes the prior named result, and the second path uses a mode explicitly rejected by the current feBlend validator. Exact-head run #18573 remains pending. This note records diagnosis, not acceptance; all affected normative clauses remain open until exact-head tests and clause-level evidence pass.

## Late-allocation cleanup fixture follow-up (2026-12-21)

The exact-head #18575 run for `afdefaa` failed Test while Vet passed. The late cleanup fixture's dependent GaussianBlur did not exhaust the budget: the invocation releases prior inputs after their final use, so its actual peak live-surface count was below the assumed threshold. Commit `d62307b` changes the later consumer to `feDiffuseLighting` over the retained named result. The lighting path allocates an output and additional lattice auxiliary surfaces, providing a more direct late-allocation pressure case. Exact-head run #18576 is queued; this test-fixture change is not yet CI-verified. The remaining background, Pattern/feImage, compositing, and region issues are still open.
