# Development Log

## 2026-12-25 — Isolate nested SVG clip compositor

- **Problem:** Repeated local builds reported `non-declaration statement outside function body` at changing lines inside the final `compositeNestedSVGClip` function. The remote `main` copy had balanced braces, so a one-line adjustment could not reliably address the recurring parser failure.
- **Change:** Moved the complete `compositeNestedSVGClip` implementation from the end of `engine.go` into `nested_svg_clip.go`, retaining the implementation and its sampling/compositing behavior unchanged. `engine.go` now ends after `nestedSVGViewportDeviceBounds`.
- **Scope:** Structural isolation only; no SVG rendering semantics intentionally changed.
- **Validation:** Reviewed the extracted source and imports against the module package and Go 1.23 declaration. No local Go compiler/test execution was available in this remote editing session. CI results are intentionally ignored per project instruction.
- **Next:** Pull `main`, run `go test ./... -json -timeout=300s`, then address the next concrete compiler/test failure.
