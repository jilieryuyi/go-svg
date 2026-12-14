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
- `background_filter_inputs_test.go` covers nearest-scope selection, active-scope filter input integration for both background inputs, transparent fallback outside a `new` scope, alpha-only pixel extraction and budget release, transparent outer-scope initialization, nested-scope backdrop composition, exclusion of pre-scope canvas pixels, transformed region bounds, inverse-mapped rotation/shear clipping, derived-overflow rejection, SVG-level BackgroundImage/BackgroundAlpha region behavior, nested `accumulate` sibling painter order, and the distinction between a `new` container's own opacity and opacity on its child groups.
- Tests are authored on `main`; do not report them as executed unless a compatible local Go toolchain actually runs them.
- GitHub Actions runner-allocation failures remain temporarily waived by the user. They are not passing test evidence.

## Next implementation sequence

1. Add independent-renderer fixtures for `BackgroundImage` and `BackgroundAlpha`, including named-result subregion propagation, alpha compositing, opacity-layer nesting, and exact region-boundary behavior. Integration tests now assert the multiply blend result and composed alpha value; independent-renderer parity remains unverified.
2. Expand SVG-level integration fixtures for nested `new`/`accumulate`, region clipping under rotation/shear, failure rollback, and shared-budget exhaustion. Current fixtures cover direct group transforms, nested SVG viewBox mapping, and both background filter inputs; independent-renderer parity remains outstanding.
3. Compare region-boundary behavior with an independent renderer and verify exact edge coverage before treating this slice as accepted.
4. Review behavior against SVG 1.1 Rendering Model and Filter Effects normative text, then run focused tests, `go test ./...`, `go vet ./...`, race/fuzz checks, and a named reference renderer when the required toolchain is available.

## Acceptance gates

- Background inputs expose only the completed backdrop before the current filtered element, not its own SourceGraphic or partially rendered output.
- Nested scopes preserve painter order and publish each completed child contribution exactly once.
- Region-bearing scopes clip accumulation in transformed user coordinates.
- All intermediate surfaces and alpha snapshots are charged to the shared budget and released on success and every error path.
- Unavailable background inputs resolve to transparent black as specified by SVG 1.1; no external resources or third-party runtime dependencies are introduced.
- Source-level tests and documentation do not substitute for executed Go tests or independent renderer comparison.