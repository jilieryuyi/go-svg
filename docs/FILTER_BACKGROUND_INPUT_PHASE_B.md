# SVG Filter Background Inputs — Phase B Plan

Status: in progress; the Phase A parser/scope skeleton is integrated, with Phase B acceptance and regression validation still outstanding.

## Goal

Make the SVG 1.1 `enable-background` computed value and container scope behavior explicit before allocating or capturing any backdrop pixels. This phase must not expose `BackgroundImage` or `BackgroundAlpha` to filter primitives yet.

## Compatibility rules

- The initial value is `accumulate`.
- `enable-background` is not inherited by default. A child container with no declaration computes its own initial value (`accumulate`), while the explicit CSS-wide `inherit` keyword resolves to the parent's computed value.
- `new` creates a fresh transparent accumulation scope for descendants. Its optional region is retained in the container's user coordinate system and must be transformed/clipped only at the eventual accumulation boundary.
- `accumulate` contributes to an already active ancestor scope but does not create one.
- Invalid, partial, or zero-area regions never enable background access. Negative dimensions and non-finite coordinates remain hard parse errors.
- Non-container graphics elements do not create background scopes. The relevant containers for this renderer are `svg` and `g`; reusable `use` instances must follow the instantiated container's semantics.

## Work items

1. Add a pure computed-value resolver taking the node declaration and parent computed value. Distinguish an absent declaration from explicit `inherit`; absent means initial `accumulate`, not inheritance.
2. Add focused tests for absent child declarations, explicit inherit from both `new` and `accumulate`, nested `new`, and region preservation.
3. Add scoped push/pop helpers to the renderer budget. A pushed frame must restore the exact parent pointer on every return path; it must not allocate a pixel surface in this phase.
4. Integrate scope entry with `g` and `svg` traversal without changing existing opacity, ClipPath, Mask, nested viewport, or Filter compositing behavior.
5. Add sibling-order and nested-container tests that assert scope topology and ensure non-container nodes do not mutate the active scope.
6. Record the exact remaining accumulation-boundary work and keep Background inputs rejected until a real backdrop snapshot is available.

## Acceptance

- Focused tests cover computed values and scope restoration, including early errors.
- Existing renderer semantics remain unchanged when no `enable-background` declaration is present.
- No implementation aliases the immediate destination or SourceGraphic as the background buffer.
- BackgroundImage and BackgroundAlpha remain explicitly unsupported until a later phase implements the shared foreground/backdrop compositing boundary and lazy filter-input materialization.
- Run focused Go tests and the full suite when a complete Go checkout is available. GitHub Actions availability is tracked separately and is not a development gate.

## Deferred Phase C

Implement a shared compositing boundary that records only previously painted backdrop pixels into active `new` scopes. The boundary must account for ordinary siblings, isolated group opacity, ClipPath, Mask, nested SVG viewport clipping, nested filters, and error cleanup. Only after that should filter lookup materialize BackgroundImage and derive BackgroundAlpha under the shared temporary-surface pixel budget.

## Implementation progress (2026-12-15)

- Integrated scope entry into `renderNodeContent` for `g` and `svg`, so the scope is entered at the actual content boundary and restored with `defer`.
- Root SVG computed value is resolved once in `renderTree` and kept active while its children are traversed.
- Scope entry occurs after the outer ClipPath/Mask/Filter dispatch has selected the content-rendering path. This is intentional: those wrappers render a clone of the target, and the clone enters the target container scope exactly once rather than creating a duplicate frame.
- Scope frames now retain the complete computed value so explicit `inherit` resolves correctly through nested containers.
- Added renderer-level cleanup coverage for a container whose child rendering returns an error, and a check that non-container graphics nodes do not push scopes.
- Remaining acceptance: sibling scope isolation is covered at the scope-stack level, and nested container success/error paths are covered at the renderer level. Still required: execute focused and full Go regression suites in a complete checkout, then perform final review before closing Phase B and preparing Phase C. The clone-path tests cover restoration, while the filter-evaluation context lifetime issue is recorded as a Phase C design requirement.
- Background pixel surfaces are still not allocated and BackgroundImage/BackgroundAlpha remain unavailable.

- Added nested `g` → `svg` traversal coverage: an explicit inherited value is exercised through nested content, and both frames must unwind when a descendant fails. The non-container test confirms a painted geometry node does not alter the scope stack.
- Phase B is still not complete: renderer-level sibling-order observation and regression execution remain outstanding. No Background input has been enabled.

- Added sibling-scope isolation coverage: sequential `new` siblings each attach directly to the same parent and the first sibling's region/frame cannot leak into the second.
- Added surface-ownership invariants: `accumulate` exposes the active ancestor surface without taking ownership, while nested `new` starts with no aliased ancestor surface. These tests protect the future Phase C boundary from accidentally treating a foreground or ancestor surface as a fresh backdrop.\n- Added a successful nested `g` → `svg` → painted-geometry traversal test, complementing the error-unwind case; it verifies both scope restoration and that ordinary child rendering still occurs.
- The renderer still does not allocate or capture backdrop pixels. This completes the structural scope topology coverage, but does not by itself complete Phase B regression acceptance.

- Added clone-path lifecycle tests for ClipPath, Mask, and Filter source rendering. Each renders a g target with enable-background: new through the corresponding clone path and asserts the scope is restored after the operation.
- Code review identified an important Phase C integration constraint: renderNode dispatches a node's filter before entering renderNodeContent; applySVGFilter renders its source clone (which temporarily enters the container scope), then evaluates filter primitives after that clone scope has been restored. Therefore a future BackgroundImage lookup cannot simply read the current traversal scope during primitive evaluation. Phase C must explicitly keep or pass the target's computed background context across the entire filter evaluation, without double-entering the cloned target scope.

- Added renderer-level scope restoration checks for isolated group opacity and nested SVG viewport clipping. The tests assert ordinary pixels still composite with the expected opacity/viewport clipping and that the `new` scope is unwound afterward.
- The remaining renderer-level sibling-order observation is still open; existing sibling tests currently validate scope-stack topology, not traversal-time parent identity. Do not treat this as complete until the test can observe the active parent during actual sibling traversal without adding production-only instrumentation.

- Added a renderer-level sibling traversal regression: a parent group renders two child groups with distinct `new` regions and paints both siblings. The test verifies both ordinary paint results and restoration to the original root scope after the actual child loop. This supplements the existing direct scope-stack topology test; because backdrop pixels are not implemented in Phase B, it does not claim to inspect pixel accumulation order.
- Phase B implementation/structural coverage is now substantially complete. Remaining closure gates are execution of focused and full Go tests in a complete checkout and final regression review; do not enable BackgroundImage/BackgroundAlpha until Phase C supplies real backdrop snapshots.
