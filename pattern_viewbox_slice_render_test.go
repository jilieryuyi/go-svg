package svg2image

import "testing"

func TestPatternViewBoxSliceCropsContentToTileViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The 2:1 viewBox is scaled by 2 to fill the 1:1 tile viewport.
	// The child rectangle therefore occupies columns 2..3 in each tile.
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("slice-scaled content should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("slice viewport should leave x=%d transparent, got %#v", x, got)
		}
	}
}

// ---- Merged from pattern_viewbox_slice_nested_group_transform_test.go ----

func TestPatternViewBoxSliceClippingSurvivesNestedGroupTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 1)">
			<g transform="scale(2 1)">
				<rect width="4" height="4" fill="url(#p)"/>
			</g>
		</g>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Nested transforms place the 4×4 target in [2,10)×[1,5).
	// Pattern paint must remain clipped to the composed group transform.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x >= 10 || y < 1 || y >= 5 {
				t.Errorf("nested transformed Pattern target painted outside bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("nested transformed Pattern target produced no painted pixels")
	}
}

// ---- Merged from pattern_viewbox_slice_non_square_tile_test.go ----

func TestPatternViewBoxSliceClipsIntoNonSquareTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="6" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The 2:1 viewBox is scaled by 2 into a 6:4 tile. The excess
	// horizontal content is cropped on the right by the Pattern viewport.
	for _, x := range []int{2, 3, 8, 9} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("non-square slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, x := range []int{0, 1, 4, 5, 6, 7, 10, 11} {
		for y := 0; y < 4; y++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("non-square slice should clip or leave gap at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_non_uniform_scale_test.go ----

func TestPatternViewBoxSliceClippingSurvivesNonUniformTargetScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(2 1) scale(2 1)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The non-uniform scale maps the 4×4 target to an 8×4 device-space
	// rectangle at [2,10)×[1,5). Pattern paint must stay within that extent.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x >= 10 || y < 1 || y >= 5 {
				t.Errorf("scaled Pattern target painted outside transformed bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("non-uniformly scaled Pattern target produced no painted pixels")
	}
}

// ---- Merged from pattern_viewbox_slice_rotated_target_test.go ----

func TestPatternViewBoxSliceClippingSurvivesRotatedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(8 0) rotate(90)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The square target is rotated into the [4,8]×[0,4] device-space
	// bounds. Pattern content must remain clipped to that transformed shape.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if got.A != 0 {
				painted++
				if x < 4 || x >= 8 || y >= 4 {
					t.Errorf("rotated Pattern target painted outside transformed bounds at (%d,%d): %#v", x, y, got)
				}
			}
		}
	}
	if painted == 0 {
		t.Fatal("rotated Pattern target produced no painted pixels")
	}
}

// ---- Merged from pattern_viewbox_slice_skewed_target_test.go ----

func TestPatternViewBoxSliceClippingSurvivesSkewedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(2 1) skewX(20)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// skewX(20) maps the target square to a parallelogram whose bounding
	// box is contained in x=[2, 2+4+tan(20°)*4], y=[1,5].
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x > 9 || y < 1 || y >= 5 {
				t.Errorf("skewed Pattern target painted outside conservative bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("skewed Pattern target produced no painted pixels")
	}
}

// ---- Merged from pattern_viewbox_slice_vertical_alignment_test.go ----

func TestPatternViewBoxSliceVerticalAlignmentPositions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="top" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMin slice">
				<rect x="0" y="0.5" width="2" height="1" fill="red"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMid slice">
				<rect x="0" y="1.5" width="2" height="1" fill="red"/>
			</pattern>
			<pattern id="bottom" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMax slice">
				<rect x="0" y="2.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="8" fill="url(#top)"/>
		<rect x="4" y="0" width="4" height="8" fill="url(#middle)"/>
		<rect x="8" y="0" width="4" height="8" fill="url(#bottom)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The portrait viewBox is sliced into a square tile, producing vertical
	// offsets of 0, -2 and -4 pixels. The child rectangles are positioned in
	// source coordinates so each alignment paints rows 1-2 in each tile.
	wantRed := map[int]bool{0: true, 1: true, 4: true, 5: true, 8: true, 9: true}
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if wantRed[x] && (y == 1 || y == 2 || y == 5 || y == 6) {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("vertically aligned slice should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("vertically aligned slice should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_vertical_slice_clip_test.go ----

func TestPatternViewBoxVerticalSliceClipsAtTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMax slice">
				<rect x="0" y="3.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The portrait viewBox is scaled by 2 and aligned at the bottom of
	// each square tile. The child extends below the tile and must be clipped.
	for _, y := range []int{3, 7} {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("visible vertical slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, y := range []int{0, 1, 2, 4, 5, 6} {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("vertical slice should clip outside tile at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
