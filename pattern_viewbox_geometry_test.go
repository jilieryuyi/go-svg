package svg2image

import (
	"math"
	"testing"
)

func TestPatternViewBoxTransformAllPreserveAspectRatioAlignments(t *testing.T) {
	tests := []struct {
		align string
		wantX, wantY float64
	}{
		{align: "xMinYMin", wantX: 0, wantY: 0},
		{align: "xMidYMin", wantX: 0, wantY: 0},
		{align: "xMaxYMin", wantX: 0, wantY: 0},
		{align: "xMinYMid", wantX: 0, wantY: 2},
		{align: "xMidYMid", wantX: 0, wantY: 2},
		{align: "xMaxYMid", wantX: 0, wantY: 2},
		{align: "xMinYMax", wantX: 0, wantY: 4},
		{align: "xMidYMax", wantX: 0, wantY: 4},
		{align: "xMaxYMax", wantX: 0, wantY: 4},
	}
	for _, tt := range tests {
		t.Run(tt.align, func(t *testing.T) {
			got, ok := patternViewBoxTransform("0 0 4 2", tt.align+" meet", 8, 8)
			if !ok {
				t.Fatal("valid alignment rejected")
			}
			if got.a != 2 || got.d != 2 || got.e != tt.wantX || got.f != tt.wantY {
				t.Fatalf("transform = %#v, want scale (2,2) and offset (%v,%v)", got, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestPatternViewBoxTransformSliceAndNoneGeometry(t *testing.T) {
	t.Run("slice alignment", func(t *testing.T) {
		got, ok := patternViewBoxTransform("0 0 4 2", "xMaxYMid slice", 8, 8)
		if !ok {
			t.Fatal("valid slice alignment rejected")
		}
		if got.a != 4 || got.d != 4 || got.e != -8 || got.f != 0 {
			t.Fatalf("slice transform = %#v, want scale 4 and horizontal crop offset -8", got)
		}
	})
	t.Run("none uses independent axis scales", func(t *testing.T) {
		got, ok := patternViewBoxTransform("1 2 4 2", "none", 8, 8)
		if !ok {
			t.Fatal("valid none alignment rejected")
		}
		if got.a != 2 || got.d != 4 || got.e != -2 || got.f != -8 {
			t.Fatalf("none transform = %#v, want scales (2,4) and offsets (-2,-8)", got)
		}
	})
}

func TestPatternViewBoxRejectsMalformedCommaSeparators(t *testing.T) {
	for _, raw := range []string{
		",0 0 4 4", "0 0 4 4,", "0,,0 4 4", "0, ,0 4 4",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, ok := patternViewBoxTransform(raw, "xMidYMid meet", 8, 8); ok {
				t.Fatalf("malformed viewBox %q accepted", raw)
			}
		})
	}
	for _, raw := range []string{"0 0 4 4", "0,0 4 4", "0 0,4 4", "0, 0, 4, 4"} {
		t.Run("valid_"+raw, func(t *testing.T) {
			if _, ok := patternViewBoxTransform(raw, "xMidYMid meet", 8, 8); !ok {
				t.Fatalf("valid viewBox number list %q rejected", raw)
			}
		})
	}
}

func TestPatternViewBoxTransformRejectsNonFiniteResults(t *testing.T) {
	got, ok := patternViewBoxTransform("1e308 0 1e-308 1", "xMinYMin meet", 8, 8)
	if ok && (math.IsInf(got.e, 0) || math.IsNaN(got.e)) {
		t.Fatalf("non-finite transform returned as valid: %#v", got)
	}
}

func TestPatternViewBoxTransformHorizontalAlignmentOffsets(t *testing.T) {
	tests := []struct {
		align string
		wantX float64
	}{
		{align: "xMinYMin", wantX: 0},
		{align: "xMidYMid", wantX: 2},
		{align: "xMaxYMax", wantX: 4},
	}
	for _, tt := range tests {
		t.Run(tt.align, func(t *testing.T) {
			got, ok := patternViewBoxTransform("0 0 2 4", tt.align+" meet", 8, 8)
			if !ok {
				t.Fatal("valid alignment rejected")
			}
			if got.a != 2 || got.d != 2 || got.e != tt.wantX || got.f != 0 {
				t.Fatalf("transform = %#v, want scale (2,2) and offset (%v,0)", got, tt.wantX)
			}
		})
	}
}


func TestPatternViewBoxTransformAccountsForNonZeroViewBoxOrigin(t *testing.T) {
	tests := []struct {
		name string
		viewBox string
		preserve string
		width, height int
		want matrix
	}{
		{
			name: "meet with vertical alignment",
			viewBox: "10 20 4 2",
			preserve: "xMinYMid meet",
			width: 8, height: 8,
			want: matrix{a: 2, d: 2, e: -20, f: -38},
		},
		{
			name: "slice with right bottom alignment",
			viewBox: "10 20 4 2",
			preserve: "xMaxYMax slice",
			width: 8, height: 8,
			want: matrix{a: 4, d: 4, e: -48, f: -80},
		},
		{
			name: "none with independent scales",
			viewBox: "10 20 4 2",
			preserve: "none",
			width: 8, height: 8,
			want: matrix{a: 2, d: 4, e: -20, f: -80},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternViewBoxTransform(tt.viewBox, tt.preserve, tt.width, tt.height)
			if !ok {
				t.Fatal("valid non-zero-origin viewBox rejected")
			}
			if got != tt.want {
				t.Fatalf("transform = %#v, want %#v", got, tt.want)
			}
			// The source viewBox origin must map to the alignment offset,
			// independently of the source-space origin values.
			x, y := got.point(10, 20)
			if x != tt.want.e+10*tt.want.a || y != tt.want.f+20*tt.want.d {
				t.Fatalf("mapped viewBox origin = (%v,%v), unexpected transform", x, y)
			}
		})
	}
}

// --- Consolidated from pattern_viewbox_nonzero_origin_render_test.go ---
func TestPatternViewBoxNonZeroOriginComposesWithPatternTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="10 20 4 2" preserveAspectRatio="xMinYMid meet"
				patternTransform="translate(2 0)">
				<rect x="11" y="20" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The non-zero viewBox origin maps the child to tile-local x=[1,2),
	// y=[1,3). patternTransform translates the repeating tile lattice by
	// two user units, so the red column appears at x=3,7,11,15.
	for y := 0; y < 4; y++ {
		for x := 0; x < 16; x++ {
			got := img.RGBAAt(x, y)
			wantRed := (x == 3 || x == 7 || x == 11 || x == 15) && (y == 1 || y == 2)
			if wantRed {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("transformed non-zero-origin viewBox should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("unexpected paint outside transformed non-zero-origin viewBox content at (%d,%d): %#v", x, y, got)
			}
		}
	}
}

// --- Consolidated from pattern_viewbox_numeric_safety_test.go ---
func TestPatternViewBoxTransformRejectsFiniteInputOverflow(t *testing.T) {
	tests := []struct {
		name, viewBox, preserveAspectRatio string
	}{
		{name: "nonuniform scale overflow", viewBox: "0 0 1e-308 1", preserveAspectRatio: "none"},
		{name: "viewBox origin translation overflow", viewBox: "1e308 0 1 1", preserveAspectRatio: "none"},
		{name: "aligned translation overflow", viewBox: "1e308 0 1 1", preserveAspectRatio: "xMidYMid meet"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(tt.viewBox, tt.preserveAspectRatio, 16, 16); ok {
				t.Fatalf("patternViewBoxTransform(%q, %q) = %#v, true; want rejection", tt.viewBox, tt.preserveAspectRatio, got)
			}
		})
	}
}

func TestPatternViewBoxTransformKeepsFiniteMappings(t *testing.T) {
	for _, par := range []string{"none", "xMinYMin meet", "xMaxYMax slice"} {
		got, ok := patternViewBoxTransform("10 20 4 2", par, 16, 16)
		if !ok {
			t.Fatalf("patternViewBoxTransform(%q) rejected valid finite mapping", par)
		}
		if !got.finite() {
			t.Fatalf("patternViewBoxTransform(%q) returned non-finite matrix: %#v", par, got)
		}
	}
}


func TestPatternViewBoxTransformRejectsEmptyCommaSeparatedComponents(t *testing.T) {
	for _, viewBox := range []string{
		",0 0 4 4",
		"0 0 4 4,",
		"0,,0 4 4",
		"0, ,0,4,4",
		"0 , , 0 4 4",
	} {
		t.Run(viewBox, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(viewBox, "none", 16, 16); ok {
				t.Fatalf("malformed viewBox %q unexpectedly produced transform %#v", viewBox, got)
			}
		})
	}
}

func TestPatternViewBoxTransformAcceptsCommaWhitespaceSeparators(t *testing.T) {
	for _, viewBox := range []string{
		"0,0,4,4",
		"0 , 0 , 4 , 4",
		"0 0,4 4",
		"0\t,\t0\n4\r4",
	} {
		t.Run(viewBox, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(viewBox, "none", 16, 16); !ok || !got.finite() {
				t.Fatalf("valid comma-wsp viewBox %q rejected: transform=%#v ok=%v", viewBox, got, ok)
			}
		})
	}
}

// --- Consolidated from pattern_viewbox_preserve_aspect_ratio_test.go ---
func TestPatternViewBoxTransformValidatesPreserveAspectRatioGrammar(t *testing.T) {
	tests := []struct {
		name string
		value string
		valid bool
	}{
		{name: "omitted uses default", value: "", valid: true},
		{name: "none", value: "none", valid: true},
		{name: "none with defer", value: "defer none", valid: true},
		{name: "deferred alignment", value: "defer xMidYMid meet", valid: true},
		{name: "alignment with default meet", value: "xMaxYMin", valid: true},
		{name: "slice", value: "xMinYMax slice", valid: true},
		{name: "unknown alignment", value: "xCenterYMid", valid: false},
		{name: "unknown mode", value: "xMidYMid stretch", valid: false},
		{name: "none with meet", value: "none meet", valid: false},
		{name: "none with slice", value: "none slice", valid: false},
		{name: "defer without alignment", value: "defer", valid: false},
		{name: "defer with extra token", value: "defer xMidYMid meet extra", valid: false},
		{name: "extra token", value: "xMidYMid meet extra", valid: false},
		{name: "leading defer repeated", value: "defer defer xMidYMid", valid: false},
		{name: "case-sensitive keyword", value: "XMidYMid meet", valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := patternViewBoxTransform("0 0 4 2", tt.value, 8, 8)
			if ok != tt.valid {
				t.Fatalf("patternViewBoxTransform(..., %q, ...) valid = %v, want %v", tt.value, ok, tt.valid)
			}
		})
	}
}

// --- Consolidated from pattern_viewbox_slice_geometry_test.go ---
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

// --- Consolidated from pattern_viewbox_slice_render_test.go ---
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

// --- Consolidated from pattern_viewbox_transform_integration_test.go ---
func TestPatternTransformComposesWithViewBoxTilePlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 2 2" patternTransform="translate(2 0)">
				<rect width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("translated viewBox Pattern should leave x=%d transparent: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("translated viewBox content missing at x=%d: %#v", x, got)
		}
	}
}

func TestPatternTransformCSSOverrideComposesWithViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 2 2" patternTransform="translate(6 0)"
				style="transform: translate(2px, 0px)">
				<rect width="1" height="2" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("CSS transform should move viewBox Pattern away from origin: %#v", got)
	}
	if got := img.RGBAAt(2, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("CSS transform was not composed with viewBox content mapping: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("presentation transform unexpectedly overrode inline CSS transform: %#v", got)
	}
}
