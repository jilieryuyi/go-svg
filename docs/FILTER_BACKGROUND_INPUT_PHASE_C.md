# SVG Filter Background Inputs — Phase C Plan

Status: planned; implementation has not started.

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
