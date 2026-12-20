# Dynamic SVG and Animation Output Plan

## Goal and scope

Add a separate, staged animation capability track to go-svg, with SVG-to-GIF as the first end-to-end animated output. This work is intentionally separate from the static SVG 1.1 conformance target: animated, interactive, and script-driven behavior must not be counted toward static-profile coverage. The existing pure-Go / standard-library-only dependency policy remains the default.

The project must continue prioritizing static SVG protocol coverage and acceptance. Dynamic work should begin as a planned workstream and should not destabilize the static renderer or silently change its behavior.

## Planned phases

### A0 — Architecture and scope definition
- Audit the parser, scene/tree representation, style resolution, renderer entry points, and GIF encoder path.
- Define a deterministic render-at-time contract (for example, an explicit animation time in seconds) without prematurely committing to a breaking public API.
- Define supported timing semantics, document/resource budgets, frame-count and total-pixel limits, cancellation behavior, and error handling.
- Record the supported animation profile and explicit exclusions; do not claim browser-equivalent behavior.

**Acceptance:** architecture note, feature matrix, API proposal, and bounded-resource model reviewed before implementation.

### A1 — SMIL parsing and timing model
- Parse and validate core SVG animation elements: animate, set, animateTransform, and animateMotion.
- Model begin/dur/end, repeatCount/repeatDur, fill behavior, keyTimes/keySplines, values/from/to/by, calcMode, additive/accumulate, and sync/base-value handling in a clearly scoped subset.
- Resolve target elements and animated attributes safely; enforce reference-depth and animation-count limits.
- Preserve static fallback behavior when animation is disabled.

**Acceptance:** parser and timeline unit tests, malformed-input tests, timing-boundary tests, and explicit unsupported-feature behavior.

### A2 — Deterministic time-sampled rendering
- Evaluate animation state at a caller-supplied time and feed computed values into the existing rendering pipeline.
- Initially support high-value numeric, color, opacity, transform, and motion-path properties where the renderer already has corresponding static semantics.
- Define behavior at exact begin/end boundaries, repeats, negative/invalid timing values, and document duration.
- Ensure each frame is independently reproducible and does not leak state into later frames.

**Acceptance:** same input and timestamp produce identical pixels; multi-timestamp regressions verify interpolation, repeat, freeze/remove behavior, transforms, and state isolation.

### A3 — SVG to GIF
- Add an animated conversion API that samples a bounded sequence of timestamps and encodes frames with Go's standard-library image/gif package.
- Define output frame rate or explicit frame delays, loop count, duration, and frame dimensions.
- Enforce maximum frames, per-frame dimensions, aggregate frame pixels, input size, and total work budgets before allocation.
- Handle GIF palette quantization, transparency limitations, disposal methods, and frame rectangles explicitly.
- Keep existing static Convert behavior stable; use a separate API or options path for animation.

**Acceptance:** end-to-end SVG-to-GIF fixtures for movement, opacity/color changes, transforms, looping and finite animations; decode generated GIFs and verify frame count, delays, loop metadata, and representative pixels.

### A4 — CSS animation and transition
- Add a deliberately scoped subset of CSS @keyframes, animation properties, and transitions.
- Reuse the same timeline and time-sampled style evaluation where semantics overlap with SMIL.
- Keep cascade, animation origin/priority, shorthand expansion, and unsupported syntax behavior explicit.

**Acceptance:** focused cascade/timing tests and pixel-level frame comparisons; no claim of full CSS Animations conformance without clause-level evidence.

### A5 — Additional animated formats and tooling
- Reuse the time-sampled frame pipeline for APNG and animated WebP where feasible; investigate video output separately because it may require an external encoder or optional integration.
- Provide frame extraction / contact-sheet diagnostics and examples for debugging.
- Keep output encoders independent from SVG timeline evaluation.

**Acceptance:** each format has independent metadata, decoding, resource-limit, and visual regression tests.

## Initial support boundaries

- First target: SVG-authored SMIL animation and SVG-to-GIF.
- JavaScript execution, event-triggered animation, user interaction, external resource loading, and browser layout are out of initial scope.
- CSS animation follows SMIL and is a separate phase.
- GIF is a first animated output format, not the animation engine itself.
- Static SVG rendering remains the baseline and must continue working when animation is disabled.

## Test and evidence policy

- Keep tests for the same animation subsystem together in existing or appropriately grouped test files; avoid one-file-per-trivial-case proliferation.
- Separate authored fixtures, tests actually executed, and independent renderer comparisons in progress reporting.
- Use deterministic synthetic fixtures and inspect decoded output frames, not only parser state.
- Run go test ./... and go vet ./... when a working Go environment is available; never report unexecuted checks as passing.
- Benchmark frame generation and GIF encoding separately, including allocations and aggregate pixel budgets.

## Status

**Planned — not implemented.** This document adds the animation workstream to the roadmap; it does not assert that the current renderer supports SMIL, CSS animation, animated frame sampling, or SVG-to-GIF.


## 2026-12-18 — SVG path-distance dependency note (L1431)

`animateMotion` remains unimplemented and is not part of static SVG 1.1 conformance coverage. Its path-distance consumer behavior must be addressed only within the planned SMIL parsing/timing and deterministic time-sampled rendering phases (A1/A2). The static renderer's existing path-length stroke calibration does not imply support for motion animation. Add motion-path geometry, distance-to-position/tangent mapping, keyPoints/rotate semantics, and timing/interpolation tests when the animation subsystem reaches those phases; do not report this as implemented before then.
