package svg2image

import "testing"

// Pattern viewBox slice clipping, alignment, and composition regressions.

// ---- Merged from pattern_viewbox_slice_alignment_clip_test.go ----

func TestPatternViewBoxRightAlignedSliceClipsAtTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMaxYMid slice">
				<rect x="3" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// xMax slice aligns the right edge of the scaled 2:1 viewBox with the
	// square tile. The child crosses the right tile edge before clipping.
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("right-aligned slice content should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("right-aligned slice should clip outside the tile at x=%d, got %#v", x, got)
		}
	}
}

// ---- Merged from pattern_viewbox_slice_clip_path_composition_test.go ----

func TestPatternViewBoxSliceClipsBeforeTargetClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<clipPath id="window" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="3" height="4"/>
			</clipPath>
		</defs>
		<rect width="8" height="4" fill="url(#p)" clip-path="url(#window)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Slice maps the Pattern child to columns 2 and 3 in each tile.
	// The independent user-space ClipPath retains only column 3.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("slice/ClipPath intersection should be red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("slice/ClipPath composition should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_filter_composition_test.go ----

func TestPatternViewBoxSliceComposesWithOffsetFilter(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<filter id="shift" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feOffset dx="1" dy="0"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="url(#p)" filter="url(#shift)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Slice paints source columns 2-3 in each 4px tile. The offset
	// filter moves that paint one pixel right, and its explicit filter
	// region clips the final repeated tile at the right edge of the canvas.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 4 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("slice/Filter output should be red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("slice/Filter composition should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_group_transform_test.go ----

func TestPatternViewBoxSliceClippingSurvivesTranslatedGroup(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 1)">
			<rect width="8" height="4" fill="url(#p)"/>
		</g>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The Pattern's local slice viewport is clipped before the target's
	// translated group transform is applied to the composed paint.
	for _, x := range []int{4, 5, 8, 9} {
		got := img.RGBAAt(x, 3)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("translated slice content should paint red at (%d,3), got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 10, 11} {
		if got := img.RGBAAt(x, 3); got.A != 0 {
			t.Errorf("translated slice should leave (%d,3) transparent, got %#v", x, got)
		}
	}
	for _, y := range []int{0, 1, 2, 4, 5, 6, 7} {
		for x := 0; x < 12; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("translated slice should not paint outside transformed target at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_horizontal_alignment_test.go ----

func TestPatternViewBoxSliceHorizontalAlignmentPositions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="left" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMidYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="right" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMaxYMid slice">
				<rect x="3" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#left)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#middle)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#right)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// For a 4x2 viewBox sliced into a 4x4 tile, the horizontal alignment
	// offsets are 0, -2 and -4 device pixels. Each fixture positions its
	// child so that the expected visible pair distinguishes that alignment.
	wantRed := map[int]bool{2: true, 3: true, 4: true, 5: true, 10: true, 11: true}
	for y := 0; y < 4; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if wantRed[x] {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("aligned slice should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("aligned slice should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_left_top_edges_test.go ----

func TestPatternViewBoxSliceClipsAtLeftTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="-0.5" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child crosses the left edge of each tile. Only its in-tile
	// half-column is visible; the negative half must not wrap into a gap.
	for _, x := range []int{0, 4} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("left-edge slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7} {
		for y := 0; y < 4; y++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("left-edge slice should clip outside child at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

func TestPatternViewBoxSliceClipsAtTopTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMin slice">
				<rect x="0" y="-0.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child crosses the top edge of each tile. Its negative half-row
	// is clipped, while the first in-tile row repeats at every tile origin.
	for _, y := range []int{0, 4} {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("top-edge slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, y := range []int{1, 2, 3, 5, 6, 7} {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("top-edge slice should clip outside child at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_mask_composition_test.go ----

func TestPatternViewBoxSliceComposesWithAlphaMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<mask id="window" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<rect x="3" y="0" width="5" height="4" fill="white"/>
			</mask>
		</defs>
		<rect width="8" height="4" fill="url(#p)" mask="url(#window)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Slice maps the Pattern child to columns 2 and 3 in each tile.
	// The alpha mask retains columns 3 through 7, leaving one red column
	// from each repeated tile at x=3 and x=7.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("slice/Mask intersection should be red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("slice/Mask composition should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_nested_content_transform_test.go ----

func TestPatternViewBoxSliceClipsNestedTransformedContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<g transform="translate(0.5 0)">
					<g>
						<rect x="1" y="0" width="1" height="2" fill="red"/>
					</g>
				</g>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The nested content Group shifts the rectangle by one tile-space pixel
	// after the viewBox scale. Only its final column remains inside each tile.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("nested slice content should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("nested slice content should be clipped or transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
