# SVG Filter Background Inputs Design

Status: design only; BackgroundImage and BackgroundAlpha remain unsupported at runtime.

## Why these inputs need a renderer-level change

FillPaint and StrokePaint can be rendered from the filtered element itself. The two background inputs are different: they describe the accumulated backdrop behind the filtered element, before that element is painted.

The current renderer is immediate-mode and paints siblings into the destination in traversal order. renderNode applies an element's Filter before rendering its own content, so the destination may look like a backdrop in the simplest case. It is not a reliable backdrop abstraction, however:

- ClipPath and Mask handling render the target through temporary layers.
- Group opacity and nested SVG viewport clipping also introduce offscreen layers.
- Nested groups and nested Filters can change which accumulated content is visible at a given rendering boundary.
- A destination layer can contain only isolated group content, or be empty, even when the logical backdrop includes content from an ancestor scope.
- The renderer currently has no enable-background parsing or accumulation state.

Copying the current dst surface inside applySVGFilter would therefore produce incorrect results for important nested and isolated cases. Reusing SourceGraphic would be semantically wrong because it contains the filtered element, not the backdrop behind it.

## Required semantics

Before implementation, document and test the supported SVG enable-background behavior, including its default/accumulate behavior and the new region form. Do not infer support merely from a Filter reference.

- BackgroundImage is a snapshot of the accumulated backdrop at the defined Filter boundary, excluding the filtered element's own paint.
- BackgroundAlpha is derived from that same snapshot's alpha channel; its RGB channels are zero.
- A transparent backdrop produces transparent BackgroundImage and BackgroundAlpha.
- The snapshot must respect the active background accumulation scope and region.
- Nested group/filter behavior must be explicit. An isolated offscreen group must not accidentally expose unrelated pixels from its parent, nor lose pixels that the SVG accumulation rules make available.
- Unsupported or ambiguous background contexts must return a clear unsupported-feature error. Never substitute SourceGraphic, the current primitive result, or an arbitrary destination layer.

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
