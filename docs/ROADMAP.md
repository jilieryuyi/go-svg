# Development Roadmap

This roadmap reflects the implementation recorded in `README.md`, `docs/ENGINE_DESIGN.md`, and the current source tree. It is an implementation plan, not a claim of full SVG 1.1 or SVG 2.0 conformance.

## Development validation policy

GitHub Actions has repeatedly failed before assigning a hosted runner (latest recorded evidence: push run #1263, with runner ID 0, no runner name, and no executed steps). The user has explicitly requested that this infrastructure issue be temporarily ignored so feature development can continue. Do not change or weaken the workflow to hide the problem.

During this temporary waiver:
- Continue implementation directly on `main`; do not create branches or pull requests.
- Add focused regression tests and bounded-input tests for untrusted SVG data.
- Run local `go test ./...` and `go vet ./...` whenever a working Go environment is available; report precisely which checks actually ran.
- Treat unavailable GitHub Actions results as an infrastructure limitation, not as evidence that code passed or failed.
- Keep runtime dependencies within the Go standard library and preserve the existing public API unless an API change is explicitly justified.
- Revisit the CI release gate when the user asks or runner allocation becomes available.

## Current SVG protocol priority — reference target-type matrix

The current increment extends the reference-type audit to `feImage`:

- Added `feimage_reference_target_type_test.go` with Render-level cases for a same-document `feImage` reference to a Gradient and a ClipPath. These resource elements are not standalone graphics sources and are expected to yield a transparent primitive image rather than rendering their definition children as ordinary graphics.
- Added a positive-control case for a Symbol target. The implementation adapts a referenced Symbol to an SVG viewport sized by the `feImage` primitive, then renders its children.
- Source audit: `filter.go` resolves the local fragment ID, applies the shared reference-depth/cycle guard, and renders the referenced node using use-like host style context. The wrong-type cases are therefore observable behavior tests, not an assertion that all SVG nodes are rejected.
- The tests are committed to `main`; they have not been executed locally. No passing test result is claimed.

Next:
1. Execute the focused `feImage` target-type tests when a local Go toolchain is available; correct any pixel oracle that does not match actual renderer behavior.
2. Extend the target matrix to container/structural elements and invalid/missing references, distinguishing a non-renderable but valid same-document target from an unresolved URI.
3. Audit duplicate-ID lookup semantics and the boundary between same-document fragments, supported `data:` image resources, and unsupported external documents.
4. Continue the cross-resource matrix for SVG 1.1/SVG 2 reference-bearing attributes, then perform standards-based and independent-renderer comparisons. Do not claim 100% protocol coverage until the complete matrix has been executed and reviewed.

