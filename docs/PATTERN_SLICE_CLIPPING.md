# Pattern viewBox Slice Clipping Follow-up

This note tracks the additional regression for the SVG Pattern content viewport. It supplements, but does not replace, the broader acceptance matrix in [PATTERN_ACCEPTANCE.md](PATTERN_ACCEPTANCE.md).

## Coverage added

- `pattern_viewbox_slice_alignment_clip_test.go` covers `preserveAspectRatio="xMaxYMid slice"`.
- The fixture scales a 2:1 Pattern viewBox into a square tile, aligns the scaled viewBox at the right edge, and places child geometry across that tile edge.
- Pixel assertions require the visible portion to repeat in each tile and require pixels outside the clipped child region to remain transparent.
- Together with `TestPatternViewBoxSliceCropsContentToTileViewport`, this exercises slice clipping with both left- and right-aligned viewBox placement.

## Validation status

The regression is committed on `main`, but has not been executed in a local Go environment in this development session. Do not treat it as runtime-verified. Pattern acceptance still requires focused tests, `go test ./...`, `go vet ./...`, SVG specification review, and independent-renderer comparison. GitHub Actions runner allocation remains temporarily waived and is not a passing CI result.

## Remaining acceptance work

1. Add nested Pattern content fixtures with additional transform types and strengthen pixel-level oracles for combined target transforms.
2. Verify clipping at all four tile edges with dedicated boundary fixtures, including the horizontal and vertical alignment matrices.
3. Compare representative Slice + Mask and Slice + Filter cases with an independent SVG renderer, recording renderer/version and pixel tolerances.
4. Run focused Pattern tests, `go test ./...`, and `go vet ./...` in a working local Go environment.
5. Review the complete Pattern conformance matrix and update `PATTERN_ACCEPTANCE.md` before declaring Phase 1 accepted.

## Current regression inventory

- Horizontal square-tile slice: `xMinYMid`.
- Horizontal square-tile slice: `xMaxYMid`.
- Horizontal square-tile slice: `xMidYMid`.
- Vertical square-tile slice: `xMidYMax`.
- Vertical square-tile slice: `xMidYMin`, `xMidYMid`, and `xMidYMax`.
- Horizontal non-square tile slice: `xMinYMid`.
- Translated target Group: `xMinYMid`.
- Nested translated and non-uniformly scaled Groups: `xMinYMid`.
- Nested transformed Groups inside Pattern content: `xMinYMid`.
- Pattern slice composed with a user-space target ClipPath: `xMinYMid`.
- Pattern slice composed with a user-space alpha Mask: `xMinYMid`.
- Pattern slice composed with a user-space offset Filter: `xMinYMid`.
- Rotated target (90 degrees): `xMinYMid`.
- Skewed target (`skewX(20)`): `xMinYMid`.
- Non-uniform target scale (`scale(2 1)`): `xMinYMid`.

All newly added cases remain regression-authored rather than runtime-verified until local execution is recorded.

## Vertical slice coverage

- Added `TestPatternViewBoxVerticalSliceClipsAtTileEdge` for a portrait 1:2 viewBox using `preserveAspectRatio="xMidYMax slice"`.
- The fixture aligns the scaled viewBox at the tile bottom and places child geometry beyond the bottom tile boundary. Pixel assertions verify clipping and repetition across vertical tile periods.
- This complements the horizontal `xMinYMid` and `xMaxYMid` slice cases. The new regression is authored but has not been runtime-verified.

## Transformed group coverage

- Added `TestPatternViewBoxSliceClippingSurvivesTranslatedGroup` for a Pattern using `xMinYMid slice` inside a translated Group.
- Pixel assertions check that the tile's slice content repeats at the translated device coordinates and that no paint escapes the transformed target's vertical extent.
- This is a regression-authored case; runtime execution and comparison with an independent renderer remain pending.

## Non-square tile coverage

- Added `TestPatternViewBoxSliceClipsIntoNonSquareTile` for a 6×4 tile using a 2:1 viewBox and `xMinYMid slice`.
- The expected pixels verify the visible child region repeats at each tile period while cropped content and inter-tile gaps remain transparent.
- This fixture broadens the slice matrix beyond square tiles; it is authored but not runtime-verified.

## Rotated target coverage

- Added `TestPatternViewBoxSliceClippingSurvivesRotatedTarget` with a square Pattern-filled target rotated by 90 degrees.
- The test checks that painted pixels stay within the transformed target bounds and that rendering produces visible content.
- This is a geometric-boundary regression, not a complete pixel-for-pixel oracle for rotation. Runtime execution remains pending.

## Skewed target coverage

- Added `TestPatternViewBoxSliceClippingSurvivesSkewedTarget` using `skewX(20)` on a Pattern-filled square.
- The regression checks that painted pixels remain inside a conservative device-space bounding box for the transformed target.
- Like the rotation case, this checks transformed bounds rather than exact pixel equivalence. Runtime execution remains pending.

## Non-uniform target scale coverage

- Added `TestPatternViewBoxSliceClippingSurvivesNonUniformTargetScale` with a 2× horizontal and 1× vertical target scale.
- The regression checks that Pattern paint remains inside the transformed target's device-space bounds.
- This is a boundary check rather than a full pixel-equivalence oracle; runtime execution remains pending.

## Nested Group transform coverage

- Added `TestPatternViewBoxSliceClippingSurvivesNestedGroupTransforms` with a translated outer Group and a non-uniformly scaled inner Group.
- The regression checks that paint remains inside the composed transformed target bounds.
- This complements the standalone translated Group and non-uniform target scale fixtures. Runtime execution remains pending.

## Nested Pattern content transform coverage

- Added `TestPatternViewBoxSliceClipsNestedTransformedContent` with nested Groups inside the Pattern definition and a fractional translation on the outer content Group.
- Pixel assertions verify the translated child is clipped at the tile edge and repeats at the next tile.
- Unlike the transformed-target fixtures, this case checks explicit red and transparent pixels. Runtime execution remains pending.

## Pattern slice and ClipPath composition

- Added `TestPatternViewBoxSliceClipsBeforeTargetClipPath` with a sliced Pattern tile painted through an independent user-space ClipPath.
- The pixel oracle checks the exact intersection column and requires all other output pixels to remain transparent.
- This separates Pattern viewBox slice clipping from target ClipPath clipping. Runtime execution remains pending.

## Pattern slice and alpha Mask composition

- Added `TestPatternViewBoxSliceComposesWithAlphaMask` with a sliced Pattern and an independent user-space alpha Mask.
- The pixel oracle verifies the exact two-column intersection across repeated tiles and requires all other pixels to remain transparent.
- This isolates the interaction between Pattern tile clipping and target alpha masking. Runtime execution remains pending.

## Pattern slice and offset Filter composition

- Added `TestPatternViewBoxSliceComposesWithOffsetFilter` using a user-space filter region and a one-pixel `feOffset`.
- The pixel oracle checks the shifted paint across both repeated Pattern tiles, including clipping at the explicit filter region and canvas edge.
- This isolates the interaction between Pattern tile slice clipping and target Filter output. Runtime execution remains pending.

## Horizontal preserveAspectRatio alignment matrix

- Added `TestPatternViewBoxSliceHorizontalAlignmentPositions` for `xMinYMid`, `xMidYMid`, and `xMaxYMid` with a landscape viewBox sliced into a square tile.
- Each alignment uses child geometry chosen to distinguish its horizontal offset; the pixel oracle checks the exact visible columns and transparency elsewhere.
- Added `TestPatternViewBoxSliceClipsAtLeftTileEdge` and `TestPatternViewBoxSliceClipsAtTopTileEdge` in `pattern_viewbox_slice_left_top_edges_test.go`; together with the existing right-edge and bottom-edge fixtures, the four tile boundaries now each have a dedicated overflow/clipping regression. Runtime execution remains pending.

## Vertical preserveAspectRatio alignment matrix

- Added `TestPatternViewBoxSliceVerticalAlignmentPositions` for `xMidYMin`, `xMidYMid`, and `xMidYMax` using a portrait viewBox sliced into square tiles.
- Each Pattern child is placed at a different source-space y coordinate so the three vertical alignment offsets produce the same known visible rows.
- The pixel oracle checks both repeated tile rows and transparency everywhere else. Runtime execution remains pending.


## Four-edge tile-boundary matrix (2026-12-15)

- Left edge: `TestPatternViewBoxSliceClipsAtLeftTileEdge` places child geometry across the left tile boundary and asserts only the in-tile column is painted in each repeated tile.
- Right edge: `TestPatternViewBoxRightAlignedSliceClipsAtTileEdge` asserts right-aligned slice content remains clipped to each tile.
- Top edge: `TestPatternViewBoxSliceClipsAtTopTileEdge` places child geometry across the top boundary and asserts only the first in-tile row repeats.
- Bottom edge: `TestPatternViewBoxVerticalSliceClipsAtTileEdge` asserts bottom-aligned slice content does not escape the tile.
- This closes the authored four-edge fixture inventory. It does not close runtime validation or independent-renderer parity. The new left/top tests and the existing right/bottom tests have not been executed in a local Go environment.


## Current validation checkpoint — 2026-12-20 (HEAD bfd84f5)

- The current-main exact-head Actions run is #17747 (ID `50537426829`), pending with zero jobs exposed. Recent documentation push runs #17745 and #17746 were cancelled before any job appeared.
- The workflow still defines `go test ./...` and `go vet ./...`; no Test/Vet logs exist for these runs. No repository-side cause has been established, and no manual workflow dispatch/retry is claimed.
- Remove the earlier characterization of runner allocation as a temporary waiver: no waiver or successful validation is in effect. CI is an open execution gate, not an accepted exception.
- All slice/clipping regressions listed here remain authored but runtime-unverified unless a later entry records concrete execution evidence. Phase 1 remains open pending focused/full tests, vet/race, and independent-renderer comparisons.
