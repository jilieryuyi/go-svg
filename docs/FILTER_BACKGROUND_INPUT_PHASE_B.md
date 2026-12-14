# SVG Filter Background Inputs — Phase B Plan

Status: planned; implementation begins after the Phase A parser/scope skeleton.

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
