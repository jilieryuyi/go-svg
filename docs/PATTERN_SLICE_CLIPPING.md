# Pattern viewBox Slice Clipping Follow-up

This note tracks the additional regression for the SVG Pattern content viewport. It supplements, but does not replace, the broader acceptance matrix in [PATTERN_ACCEPTANCE.md](PATTERN_ACCEPTANCE.md).

## Coverage added

- `pattern_viewbox_slice_alignment_clip_test.go` covers `preserveAspectRatio="xMaxYMid slice"`.
- The fixture scales a 2:1 Pattern viewBox into a square tile, aligns the scaled viewBox at the right edge, and places child geometry across that tile edge.
- Pixel assertions require the visible portion to repeat in each tile and require pixels outside the clipped child region to remain transparent.
- Together with `TestPatternViewBoxSliceCropsContentToTileViewport`, this exercises slice clipping with both left- and right-aligned viewBox placement.

## Validation status

The regression is committed on `main`, but has not been executed in a local Go environment in this development session. Do not treat it as runtime-verified. Pattern acceptance still requires focused tests, `go test ./...`, `go vet ./...`, SVG specification review, and independent-renderer comparison. GitHub Actions runner allocation remains temporarily waived and is not a passing CI result.

## Next acceptance work

1. Extend the slice matrix to vertical cropping and non-square target geometry.
2. Check slice clipping when Pattern content is nested under transforms and groups.
3. Compare the fixture outputs with an independent SVG renderer.
4. Run the full local validation gates before declaring Pattern accepted.
