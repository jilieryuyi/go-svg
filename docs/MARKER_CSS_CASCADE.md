# Marker CSS cascade conformance

Date: 2026-12-17

## Increment: CSS-wide `revert`

The Marker longhand/shorthand cascade now treats `revert` as a rollback from the author origin to the user-agent origin. Since this renderer does not model user-origin stylesheets, the effective user-agent value for `marker-start`, `marker-mid`, and `marker-end` is their initial value, `none`. It must not preserve an inherited marker from an ancestor.

Implementation:
- `markerCascadeProperty` resolves `revert` to `none`.
- Regression cases are grouped in the existing `marker_test.go`; no new test file was added.
- Coverage includes an inline longhand declaration and a stylesheet shorthand declaration, both overriding an inherited marker and a presentation hint.

## Validation status

**Committed; not locally executed in this environment.** Commit success is not evidence that Go tests pass. Run the focused Marker cascade tests, then `go test ./...` and `go vet ./...` when a Go environment is available. GitHub Actions failures remain intentionally outside this development pass.

## Next Marker protocol increments

1. Audit CSS-wide `revert` and `revert-layer` for all three marker longhands and the `marker` shorthand, including important declarations, nested layers, inline styles, and presentation hints.
2. Check inheritance boundaries through `<g>`, `<use>`, nested `<svg>`, and marker definition subtrees.
3. Compare representative cascade results with an independent SVG/CSS implementation and record its name/version.
4. Continue the broader SVG 1.1/SVG 2 gap matrix; do not claim 100% protocol coverage from implementation-specific regression counts alone.

Keep related Marker cases together in `marker_test.go` unless a genuinely separate fixture or helper module justifies another file.
