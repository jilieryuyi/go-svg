package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

// --- Consolidated from stroke_dash_test.go ---
func TestSplitDashRunsBoundsFragmentationWork(t *testing.T) {
	points := []pathPoint{{0, 0}, {1, 0}}
	// This would otherwise create tens of millions of alternating dash runs.
	if runs := splitDashRuns(points, false, []float64{1e-8, 1e-8}, 0); len(runs) != 0 {
		t.Fatalf("splitDashRuns returned %d runs for over-budget dash pattern, want rejection", len(runs))
	}
}

func TestSplitDashRunsBoundsTinyDashIntervals(t *testing.T) {
	points := []pathPoint{{0, 0}, {1e300, 0}}
	if runs := splitDashRuns(points, false, []float64{1e-300, 1e-300}, 0); len(runs) != 0 {
		t.Fatalf("splitDashRuns returned %d runs for non-advancing dash steps, want rejection", len(runs))
	}
}

// FuzzSplitDashRunsRejectsMalformedGeometryWithoutProducingInvalidPoints
// exercises the dash splitter with arbitrary finite paths, zero-length dash
// entries, odd-length patterns, and positive or negative offsets.
func FuzzSplitDashRunsRejectsMalformedGeometryWithoutProducingInvalidPoints(f *testing.F) {
	f.Add([]byte{0, 0, 0, 8, 0, 2, 10, 5, 2})
	f.Add([]byte{1, 2, 3, 4, 0, 2, 2, 0, 255})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 6 {
			return
		}

		pointCount := 2 + int(data[0]%4)
		required := 1 + pointCount*2
		if len(data) <= required {
			return
		}

		points := make([]pathPoint, pointCount)
		for i := range points {
			x := float64(int8(data[1+i*2]))
			y := float64(int8(data[2+i*2]))
			points[i] = pathPoint{x: x, y: y}
		}

		patternStart := required
		patternCount := 1 + int(data[patternStart]%8)
		if len(data) < patternStart+1+patternCount {
			return
		}
		pattern := make([]float64, patternCount)
		for i := range pattern {
			pattern[i] = float64(data[patternStart+1+i] % 16)
		}

		offsetByte := data[len(data)-1]
		offset := float64(int8(offsetByte)) / 2
		closed := data[0]&1 != 0

		runs := splitDashRuns(points, closed, pattern, offset)
		for runIndex, run := range runs {
			if len(run) < 2 {
				t.Fatalf("run %d has fewer than two points: %#v", runIndex, run)
			}
			for pointIndex, point := range run {
				if math.IsNaN(point.x) || math.IsInf(point.x, 0) ||
					math.IsNaN(point.y) || math.IsInf(point.y, 0) {
					t.Fatalf("run %d point %d is non-finite: %#v", runIndex, pointIndex, point)
				}
			}
		}
	})
}

func TestSplitDashRunsCarriesPatternAcrossVertices(t *testing.T) {
	points := []pathPoint{{0, 0}, {5, 0}, {10, 0}}
	runs := splitDashRuns(points, false, []float64{7, 3}, 0)
	if len(runs) != 1 {
		t.Fatalf("got %d dash runs, want 1", len(runs))
	}
	want := []pathPoint{{0, 0}, {5, 0}, {7, 0}}
	if len(runs[0]) != len(want) {
		t.Fatalf("run has %d points, want %d: %#v", len(runs[0]), len(want), runs[0])
	}
	for i := range want {
		if runs[0][i] != want[i] {
			t.Fatalf("run point %d = %#v, want %#v", i, runs[0][i], want[i])
		}
	}
}

func TestSplitDashRunsKeepsClosedSubpathDashIntervalsSeparate(t *testing.T) {
	// The first and final dash intervals meet at the closed-path origin, but
	// remain distinct intervals with independent caps; they are not a join.
	points := []pathPoint{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}
	runs := splitDashRuns(points, true, []float64{15, 5}, 5)
	want := [][]pathPoint{
		{{0, 0}, {10, 0}},
		{{10, 5}, {10, 10}, {0, 10}},
		{{0, 5}, {0, 0}},
	}
	if len(runs) != len(want) {
		t.Fatalf("got %d closed dash intervals, want %d: %#v", len(runs), len(want), runs)
	}
	for i := range want {
		if len(runs[i]) != len(want[i]) {
			t.Fatalf("interval %d = %#v, want %#v", i, runs[i], want[i])
		}
		for j := range want[i] {
			if runs[i][j] != want[i][j] {
				t.Fatalf("interval %d point %d = %#v, want %#v", i, j, runs[i][j], want[i][j])
			}
		}
	}
}

func TestSplitDashRunsPreservesTinyPathIntervals(t *testing.T) {
	points := []pathPoint{{0, 0}, {5e-11, 0}}
	runs := splitDashRuns(points, false, []float64{2.5e-11, 2.5e-11}, 0)
	if len(runs) != 1 || len(runs[0]) != 2 {
		t.Fatalf("got tiny dash runs %#v, want one two-point run", runs)
	}
	if runs[0][0] != (pathPoint{0, 0}) || runs[0][1] != (pathPoint{2.5e-11, 0}) {
		t.Fatalf("tiny dash endpoints = %#v, want (0,0) and (2.5e-11,0)", runs[0])
	}
}

func TestSplitDashRunsDoesNotBridgeTinyGaps(t *testing.T) {
	points := []pathPoint{{0, 0}, {4e-12, 0}}
	runs := splitDashRuns(points, false, []float64{1e-12, 1e-12}, 0)
	if len(runs) != 2 {
		t.Fatalf("got %d dash runs (%#v), want two runs separated by a tiny gap", len(runs), runs)
	}
	want := [][]pathPoint{
		{{0, 0}, {1e-12, 0}},
		{{2e-12, 0}, {3e-12, 0}},
	}
	for i := range want {
		if len(runs[i]) != len(want[i]) || runs[i][0] != want[i][0] || runs[i][1] != want[i][1] {
			t.Fatalf("run %d = %#v, want %#v", i, runs[i], want[i])
		}
	}
}

func TestSplitDashRunsPreservesZeroLengthDashEventsAndSkipsZeroLengthGaps(t *testing.T) {
	points := []pathPoint{{0, 0}, {6, 0}}
	runs := splitDashRuns(points, false, []float64{0, 2, 2, 0}, 0)
	want := [][]pathPoint{
		{{0, 0}, {0, 0}}, // zero-length initial dash; cap style decides whether it paints
		{{2, 0}, {4, 0}}, // positive-length dash after the two-unit gap
		{{4, 0}, {4, 0}}, // zero-length dash after the trailing zero gap
	}
	if len(runs) != len(want) {
		t.Fatalf("got zero-entry dash runs %#v, want %#v", runs, want)
	}
	for i := range want {
		if len(runs[i]) != 2 || runs[i][0] != want[i][0] || runs[i][1] != want[i][1] {
			t.Fatalf("dash event %d = %#v, want %#v", i, runs[i], want[i])
		}
	}
}

func TestSplitDashRunsPreservesExactPolylineVertex(t *testing.T) {
	points := []pathPoint{{0.1, 0.2}, {1.3, 2.7}, {3.1, 4.2}}
	runs := splitDashRuns(points, false, []float64{10, 1}, 0)
	if len(runs) != 1 || len(runs[0]) != 3 {
		t.Fatalf("got vertex-spanning runs %#v, want one three-point run", runs)
	}
	if runs[0][1] != points[1] {
		t.Fatalf("shared vertex = %#v, want exact input vertex %#v", runs[0][1], points[1])
	}
}

func TestSplitDashRunsKeepsClosedDashIntervalsSeparateAtSeam(t *testing.T) {
	points := []pathPoint{{0, 0}, {8, 0}, {8, 8}, {0, 8}}
	runs := splitDashRuns(points, true, []float64{10, 5}, 0)
	want := [][]pathPoint{
		{{0, 0}, {8, 0}, {8, 2}},
		{{8, 7}, {8, 8}, {0, 8}, {0, 7}},
		{{0, 2}, {0, 0}},
	}
	if len(runs) != len(want) {
		t.Fatalf("got %d closed dash intervals, want %d: %#v", len(runs), len(want), runs)
	}
	for i := range want {
		if len(runs[i]) != len(want[i]) {
			t.Fatalf("interval %d = %#v, want %#v", i, runs[i], want[i])
		}
		for j := range want[i] {
			if runs[i][j] != want[i][j] {
				t.Fatalf("interval %d point %d = %#v, want %#v", i, j, runs[i][j], want[i][j])
			}
		}
	}
}

func TestSplitDashRunsZeroLengthGeometryDoesNotConsumePattern(t *testing.T) {
	points := []pathPoint{{0, 0}, {0, 0}, {6, 0}}
	runs := splitDashRuns(points, false, []float64{2, 2}, 0)
	if len(runs) != 2 {
		t.Fatalf("got %d runs across zero-length geometry (%#v), want two", len(runs), runs)
	}
	if runs[0][0] != (pathPoint{0, 0}) || runs[0][1] != (pathPoint{2, 0}) ||
		runs[1][0] != (pathPoint{4, 0}) || runs[1][1] != (pathPoint{6, 0}) {
		t.Fatalf("zero-length geometry changed dash phase: %#v", runs)
	}
}

func TestSplitDashRunsKeepsNegativeOffsetClosedIntervalsSeparate(t *testing.T) {
	// -13 normalizes to phase 2 for a 15-unit pattern. The seam-adjacent
	// intervals remain distinct even though both touch the same point.
	points := []pathPoint{{0, 0}, {0, 0}, {8, 0}, {8, 8}, {0, 8}}
	runs := splitDashRuns(points, true, []float64{10, 5}, -13)
	want := [][]pathPoint{
		{{0, 0}, {8, 0}},
		{{8, 5}, {8, 8}, {1, 8}},
		{{0, 4}, {0, 0}},
	}
	if len(runs) != len(want) {
		t.Fatalf("got %d closed dash intervals for negative offset, want %d: %#v", len(runs), len(want), runs)
	}
	for i := range want {
		if len(runs[i]) != len(want[i]) {
			t.Fatalf("interval %d = %#v, want %#v", i, runs[i], want[i])
		}
		for j := range want[i] {
			if runs[i][j] != want[i][j] {
				t.Fatalf("interval %d point %d = %#v, want %#v", i, j, runs[i][j], want[i][j])
			}
		}
	}
}

func TestStyledPolylineDashUsesBoundedSplitter(t *testing.T) {
	for _, tc := range []struct {
		name string
		draw func(*image.RGBA, []pathPoint, bool, color.Color, float64, svgStyle)
	}{
		{
			name: "float",
			draw: drawStyledPolylineFloat,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			style := svgStyle{dashArray: []float64{1e-12, 1e-12}, lineCap: "round", lineJoin: "round", miterLimit: 4}
			tc.draw(dst, []pathPoint{{1, 4}, {1 + 4e-12, 4}}, false, color.White, 2, style)
		})
	}
}

func TestIntegerStyledPolylineDashUsesBoundedSplitter(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	style := svgStyle{dashArray: []float64{1, 1}, lineCap: "butt", lineJoin: "round", miterLimit: 4}
	drawStyledPolyline(dst, []image.Point{{1, 4}, {7, 4}}, false, color.White, 2, style)
	if dst.RGBAAt(1, 4).A == 0 {
		t.Fatal("expected first dash to render")
	}
	if dst.RGBAAt(2, 4).A != 0 {
		t.Fatal("expected dash gap to remain transparent")
	}
}

func TestClosedDashWithoutGapsUsesJoinAtSeam(t *testing.T) {
	floatPath := []pathPoint{{2, 2}, {10, 2}, {10, 10}, {2, 10}}
	floatSolid := image.NewRGBA(image.Rect(0, 0, 14, 14))
	floatDashed := image.NewRGBA(image.Rect(0, 0, 14, 14))
	solidStyle := svgStyle{lineCap: "round", lineJoin: "miter", miterLimit: 4}
	dashedStyle := solidStyle
	dashedStyle.dashArray = []float64{100, 10}
	drawStyledPolylineFloat(floatSolid, floatPath, true, color.White, 4, solidStyle)
	drawStyledPolylineFloat(floatDashed, floatPath, true, color.White, 4, dashedStyle)
	if string(floatSolid.Pix) != string(floatDashed.Pix) {
		t.Fatal("fully dashed closed float stroke differs from solid closed stroke")
	}

	intPath := []image.Point{{2, 2}, {10, 2}, {10, 10}, {2, 10}}
	intSolid := image.NewRGBA(image.Rect(0, 0, 14, 14))
	intDashed := image.NewRGBA(image.Rect(0, 0, 14, 14))
	drawStyledPolyline(intSolid, intPath, true, color.White, 4, solidStyle)
	drawStyledPolyline(intDashed, intPath, true, color.White, 4, dashedStyle)
	if string(intSolid.Pix) != string(intDashed.Pix) {
		t.Fatal("fully dashed closed integer stroke differs from solid closed stroke")
	}
}

func TestAffineDashDoesNotCloseRunAcrossTinyRealGap(t *testing.T) {
	path := []pathPoint{{2, 2}, {8, 2}, {8, 8}, {2, 8}, {2, 2 + 1e-10}}
	style := svgStyle{
		dashArray: []float64{23.9999999999, 1},
		lineCap: "butt",
		lineJoin: "round",
		miterLimit: 4,
	}
	runs := splitDashRuns(path, true, style.dashArray, 0)
	if len(runs) != 1 || runs[0][0] == runs[0][len(runs[0])-1] {
		t.Fatalf("fixture should produce one open dash run near the seam, got %#v", runs)
	}
	style.dashArray = nil
	want := image.NewRGBA(image.Rect(0, 0, 12, 12))
	got := image.NewRGBA(image.Rect(0, 0, 12, 12))
	affineStrokeSolid(want, runs[0], false, func(_, _ float64) color.Color { return color.White }, 2, style, identity())
	style.dashArray = []float64{23.9999999999, 1}
	affineStrokePolygon(got, path, true, color.White, 2, style, identity())
	if string(got.Pix) != string(want.Pix) {
		t.Fatal("dash run separated from the closed seam by a real gap was rendered as closed")
	}
}

func TestSplitDashRunsRejectsNonFiniteInputs(t *testing.T) {
	tests := []struct {
		name    string
		points  []pathPoint
		pattern []float64
		offset  float64
	}{
		{name: "nan offset", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, 2}, offset: math.NaN()},
		{name: "infinite offset", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, 2}, offset: math.Inf(1)},
		{name: "negative infinite offset", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, 2}, offset: math.Inf(-1)},
		{name: "nan pattern", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, math.NaN()}, offset: 0},
		{name: "negative pattern", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, -1}, offset: 0},
		{name: "non finite point", points: []pathPoint{{0, 0}, {math.Inf(1), 0}}, pattern: []float64{2, 2}, offset: 0},
		{name: "overflowing segment", points: []pathPoint{{-1e308, 0}, {1e308, 0}}, pattern: []float64{2, 2}, offset: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := splitDashRuns(tt.points, false, tt.pattern, tt.offset); len(got) != 0 {
				t.Fatalf("splitDashRuns returned %d runs for invalid input, want none", len(got))
			}
		})
	}
}

func TestSplitDashRunsRetainsValidPattern(t *testing.T) {
	points := []pathPoint{{0, 0}, {10, 0}}
	runs := splitDashRuns(points, false, []float64{2, 2}, 0)
	if len(runs) != 3 {
		t.Fatalf("splitDashRuns returned %d runs, want 3", len(runs))
	}
	for i, run := range runs {
		if len(run) != 2 {
			t.Fatalf("run %d has %d points, want 2", i, len(run))
		}
	}
}

// --- Consolidated from stroke_miter_safety_test.go ---
func TestStrokeMiterPointRejectsUnstableGeometry(t *testing.T) {
	vertex := pathPoint{0, 0}
	p1 := pathPoint{0, 1}
	p2 := pathPoint{1, 0}
	tests := []struct {
		name string
		r, limit float64
		ax, ay, bx, by float64
	}{
		{name: "zero radius", r: 0, limit: 4, ax: 1, by: 1},
		{name: "infinite radius", r: math.Inf(1), limit: 4, ax: 1, by: 1},
		{name: "nan limit", r: 1, limit: math.NaN(), ax: 1, by: 1},
		{name: "infinite limit", r: 1, limit: math.Inf(1), ax: 1, by: 1},
		{name: "parallel edges", r: 1, limit: 4, ax: 1, bx: 1},
		{name: "near parallel edges", r: 1, limit: 4, ax: 1, ay: 1e-15, bx: 1, by: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if point, ok := strokeMiterPoint(vertex, p1, p2, tt.ax, tt.ay, tt.bx, tt.by, tt.r, tt.limit); ok {
				t.Fatalf("unexpected miter point %#v for unstable geometry", point)
			}
		})
	}
}

func TestStrokeMiterPointHonorsLimitAndAllowsValidCorner(t *testing.T) {
	vertex := pathPoint{0, 0}
	p1 := pathPoint{0, 1}
	p2 := pathPoint{1, 0}
	point, ok := strokeMiterPoint(vertex, p1, p2, 1, 0, 0, 1, 1, 4)
	if !ok {
		t.Fatal("expected a valid right-angle miter")
	}
	if math.IsNaN(point.x) || math.IsInf(point.x, 0) || math.IsNaN(point.y) || math.IsInf(point.y, 0) {
		t.Fatalf("miter point is not finite: %#v", point)
	}
	if _, ok := strokeMiterPoint(vertex, p1, p2, 1, 0, 0, 1, 1, 0.5); ok {
		t.Fatal("miter exceeding limit should fall back to bevel")
	}
}

func TestDrawFloatStrokeJoinIgnoresNonFiniteWidth(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	points := []pathPoint{{1, 1}, {4, 1}, {4, 4}}
	for _, width := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		drawFloatStrokeJoin(dst, points[0], points[1], points[2], color.White, width, "miter", 4)
	}
	for i, value := range dst.Pix {
		if value != 0 {
			t.Fatalf("non-finite stroke width modified destination at byte %d", i)
		}
	}
}

// --- Consolidated from stroke_numeric_safety_test.go ---
func TestFloatStrokePolygonUnionsRejectNonFiniteVertices(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	invalid := [][]pathPoint{{
		{x: 0, y: 0}, {x: 4, y: 0}, {x: 4, y: 4},
		{x: math.NaN(), y: 4}, {x: 0, y: 4},
	}}
	calls := 0
	sample := func(_, _ float64) color.Color {
		calls++
		return color.White
	}

	fillFloatPolygonUnion(dst, invalid, color.White)
	fillFloatPolygonUnionPaint(dst, invalid, sample)
	if calls != 0 {
		t.Fatalf("paint sampler called %d times for polygon with NaN vertex, want 0", calls)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if got := dst.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("invalid polygon painted pixel (%d,%d): %#v", x, y, got)
			}
		}
	}
}

func TestFloatStrokePolygonUnionsHandleExtremeCoordinates(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	extreme := [][]pathPoint{{
		{x: -1e300, y: -1e300},
		{x: 1e300, y: -1e300},
		{x: 1e300, y: 1e300},
		{x: -1e300, y: 1e300},
	}}
	fillFloatPolygonUnion(dst, extreme, color.White)
	if got := dst.RGBAAt(1, 1); got.A == 0 {
		t.Fatalf("extreme polygon should cover destination interior, got %#v", got)
	}
}

// --- Consolidated from stroke_opacity_inheritance_render_test.go ---
func renderStrokeOpacityFixture(t *testing.T, body string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16">` + body + `</svg>`)
	img, err := Render(source, Options{Width: 24, Height: 16})
	if err != nil {
		t.Fatalf("Render stroke-opacity fixture: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGStrokeOpacityIsInheritedAndCanBeOverridden(t *testing.T) {
	inherited := renderStrokeOpacityFixture(t, `
		<g fill="none" stroke="red" stroke-width="4" stroke-opacity=".5">
			<rect x="3" y="3" width="7" height="8"/>
			<rect x="14" y="3" width="7" height="8" stroke-opacity="1"/>
		</g>
	`)
	explicit := renderStrokeOpacityFixture(t, `
		<rect x="3" y="3" width="7" height="8" fill="none" stroke="red" stroke-width="4" stroke-opacity=".5"/>
		<rect x="14" y="3" width="7" height="8" fill="none" stroke="red" stroke-width="4" stroke-opacity="1"/>
	`)
	if string(inherited) != string(explicit) {
		t.Fatal("inherited stroke-opacity differs from explicit child values, including child override")
	}
	low := inherited[(3*24+6)*4+3]
	high := inherited[(3*24+17)*4+3]
	if low < 126 || low > 129 {
		t.Fatalf("inherited stroke alpha = %d, want about 128", low)
	}
	if high < 253 {
		t.Fatalf("overridden stroke alpha = %d, want opaque", high)
	}
}

func TestSVGFillAndStrokeOpacityApplyIndependently(t *testing.T) {
	both := renderStrokeOpacityFixture(t, `
		<rect x="4" y="3" width="16" height="10" fill="red" stroke="blue"
			stroke-width="4" fill-opacity=".25" stroke-opacity=".75"/>
	`)
	fillOnly := renderStrokeOpacityFixture(t, `
		<rect x="4" y="3" width="16" height="10" fill="red" fill-opacity=".25"/>
	`)
	strokeOnly := renderStrokeOpacityFixture(t, `
		<rect x="4" y="3" width="16" height="10" fill="none" stroke="blue"
			stroke-width="4" stroke-opacity=".75"/>
	`)
	fillPixel := (7*24 + 12) * 4
	// Sample the outer half of the centered stroke, outside the fill area.
	// A sample on the shape boundary receives both paints by design and its
	// alpha is the result of normal source-over compositing (207), not the
	// isolated stroke opacity (191).
	strokePixel := (2*24 + 12) * 4
	for i, want := range []struct{name string; got, expected byte}{
		{"fill alpha", both[fillPixel+3], fillOnly[fillPixel+3]},
		{"stroke alpha", both[strokePixel+3], strokeOnly[strokePixel+3]},
	} {
		if want.got != want.expected {
			t.Fatalf("%s changed when the other paint component was added: got %d want %d (case %d)", want.name, want.got, want.expected, i)
		}
	}
	if a := both[fillPixel+3]; a < 62 || a > 65 {
		t.Fatalf("fill alpha = %d, want about 64", a)
	}
	if a := both[strokePixel+3]; a < 190 || a > 192 {
		t.Fatalf("stroke alpha = %d, want about 191", a)
	}
}

// --- Consolidated from stroke_paint_test.go ---
func TestGradientStrokeOnPrimitiveAndPath(t *testing.T) {
	tests := []struct {
		name string
		body string
		leftX, rightX int
		y int
	}{
		{
			name: "rectangle",
			body: `<rect x="10" y="10" width="80" height="30" fill="none" stroke="url(#paint)" stroke-width="8"/>`,
			leftX: 15, rightX: 85, y: 10,
		},
		{
			name: "path",
			body: `<path d="M 10 25 L 90 25" fill="none" style="stroke: url(#paint); stroke-width: 8"/>`,
			leftX: 15, rightX: 85, y: 25,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50" viewBox="0 0 100 50">
				<defs><linearGradient id="paint" gradientUnits="userSpaceOnUse" x1="10" y1="0" x2="90" y2="0">
					<stop offset="0%" stop-color="#ff0000"/>
					<stop offset="100%" stop-color="#0000ff"/>
				</linearGradient></defs>` + tt.body + `</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 100, 50
			img, err := Render(svg, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			left := color.NRGBAModel.Convert(img.At(tt.leftX, tt.y)).(color.NRGBA)
			right := color.NRGBAModel.Convert(img.At(tt.rightX, tt.y)).(color.NRGBA)
			if left.A == 0 || left.R <= left.B {
				t.Errorf("left stroke should be red-dominant, got %#v", left)
			}
			if right.A == 0 || right.B <= right.R {
				t.Errorf("right stroke should be blue-dominant, got %#v", right)
			}
		})
	}
}


func TestGradientStrokeInheritedFromGroupAndOpacity(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50" viewBox="0 0 100 50">
		<defs><linearGradient id="paint" gradientUnits="userSpaceOnUse" x1="10" y1="0" x2="90" y2="0">
			<stop offset="0%" stop-color="#ff0000"/>
			<stop offset="100%" stop-color="#0000ff"/>
		</linearGradient></defs>
		<g stroke="url(#paint)" stroke-width="8" stroke-opacity="0.5">
			<path d="M 10 25 L 90 25" fill="none"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 50
	img, err := Render(svg, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(15, 25)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(85, 25)).(color.NRGBA)
	if left.A < 120 || left.A > 136 || left.R <= left.B {
		t.Errorf("inherited left stroke should be half-alpha red, got %#v", left)
	}
	if right.A < 120 || right.A > 136 || right.B <= right.R {
		t.Errorf("inherited right stroke should be half-alpha blue, got %#v", right)
	}
}

// --- Consolidated from stroke_vector_effect_geometry_test.go ---
func renderVectorEffectTest(t *testing.T, source string) *image.RGBA {
	t.Helper()
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 40
	img, err := Render([]byte(source), opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return img
}

func strokeAlphaAt(img image.Image, x, y int) uint8 {
	return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A
}

func TestNonScalingStrokeDashPatternUsesTransformedPathLength(t *testing.T) {
	img := renderVectorEffectTest(t, `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
		<path d="M2 10 L12 10" transform="scale(2,3)" fill="none" stroke="black"
			stroke-width="2" stroke-dasharray="2 2" vector-effect="non-scaling-stroke"/>
	</svg>`)

	if got := strokeAlphaAt(img, 5, 30); got < 200 {
		t.Fatalf("first dash alpha = %d, want >=200", got)
	}
	if got := strokeAlphaAt(img, 7, 30); got != 0 {
		t.Fatalf("dash gap alpha = %d, want 0", got)
	}
	if got := strokeAlphaAt(img, 9, 30); got < 200 {
		t.Fatalf("second dash alpha = %d, want >=200", got)
	}
}

func TestNonScalingStrokeSquareCapUsesHostCoordinateWidth(t *testing.T) {
	img := renderVectorEffectTest(t, `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
		<path d="M4 4 L10 4" transform="scale(2,3)" fill="none" stroke="black"
			stroke-width="2" stroke-linecap="square" vector-effect="non-scaling-stroke"/>
		<path d="M4 8 L10 8" transform="scale(2,3)" fill="none" stroke="black"
			stroke-width="2" stroke-linecap="square"/>
	</svg>`)

	if got := strokeAlphaAt(img, 6, 12); got != 0 {
		t.Fatalf("non-scaling square cap extended too far: alpha = %d, want 0", got)
	}
	if got := strokeAlphaAt(img, 6, 24); got < 200 {
		t.Fatalf("ordinary square cap alpha = %d, want >=200", got)
	}
}

// --- Consolidated from stroke_vector_effect_test.go ---
func TestNonScalingStrokeUsesHostCoordinateWidth(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
        <path d="M2 4 L10 4" transform="scale(2,3)" fill="none" stroke="black" stroke-width="2" vector-effect="non-scaling-stroke"/>
        <path d="M2 8 L10 8" transform="scale(2,3)" fill="none" stroke="black" stroke-width="2"/>
    </svg>`)
    opts:=DefaultOptions();opts.Width,opts.Height=30,30
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    alpha:=func(x,y int) uint8 { return color.NRGBAModel.Convert(img.At(x,y)).(color.NRGBA).A }
    if got:=alpha(10,10);got!=0 { t.Fatalf("non-scaling stroke expanded beyond its host-space width: alpha=%d, want 0",got) }
    if got:=alpha(10,11);got<200 { t.Fatalf("non-scaling stroke interior alpha=%d, want >=200",got) }
    if got:=alpha(10,21);got<200 { t.Fatalf("ordinary scaled stroke interior alpha=%d, want >=200",got) }
    if got:=alpha(10,18);got!=0 { t.Fatalf("ordinary stroke unexpectedly became non-scaling: alpha=%d, want 0",got) }
}

func TestNonScalingStrokeVectorEffectIsNotInherited(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
        <g vector-effect="non-scaling-stroke" transform="scale(2,3)">
            <path d="M2 4 L10 4" fill="none" stroke="black" stroke-width="2"/>
        </g>
    </svg>`)
    opts:=DefaultOptions();opts.Width,opts.Height=30,30
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    alpha:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA).A
    if alpha==0 { t.Fatal("vector-effect on a group should not be inherited by its child path") }
}

// Consolidated from dash_array_limits_test.go
func TestParseDashArrayLimitsValues(t *testing.T) {
 raw:=strings.TrimSuffix(strings.Repeat("1 ",maxSVGDashArrayValues+1)," ")
 if got:=parseDashArray(raw);got!=nil { t.Fatalf("oversized dash array returned %d values",len(got)) }
}

func TestParseDashArrayRejectsOverflowingSum(t *testing.T) {
 if got:=parseDashArray("1e308 1e308");got!=nil { t.Fatalf("overflowing dash sum returned %v",got) }
}

func TestParseDashArrayDuplicatesOddSequenceWithinLimit(t *testing.T) {
 got:=parseDashArray("2, 3, 4")
 want:=[]float64{2,3,4,2,3,4}
 if len(got)!=len(want) { t.Fatalf("dash values = %v, want %v",got,want) }
 for i:=range want { if got[i]!=want[i] { t.Fatalf("dash values = %v, want %v",got,want) } }
}

func TestParseDashArrayRejectsOddSequenceThatWouldExceedLimit(t *testing.T) {
 raw:=strings.TrimSuffix(strings.Repeat("1 ",maxSVGDashArrayValues/2+1)," ")
 if got:=parseDashArray(raw);got!=nil { t.Fatalf("odd oversized dash array returned %d values",len(got)) }
}

// L1447: stroke-dashoffset keeps percentage contributions outside pathLength
// calibration, while absolute and calc() length contributions remain scalable.
// Nested SVG viewports can change which piecewise CSS math branch is active.
// Re-resolution must refresh both the used dash value and its percentage split.
func TestSVGReResolveInheritedDashArrayRefreshesMathBranch(t *testing.T) {
 cases:=[]struct{name,expression string; outerValue,outerPercentage,innerValue,innerPercentage float64}{
  {"min absolute to percentage tie","min(10%, 2px)",2,0,2,2},
  {"max percentage remains active","max(10%, 2px)",4,4,2,2},
  {"clamp upper bound to percentage","clamp(1px, 10%, 3px)",3,0,2,2},
 }
 for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){
  style:=svgStyle{viewportDiagonal:40,fontSize:16,rootFontSize:16,dashArrayRaw:tc.expression+" 2px"}
  values,scale,unscaled:=parseDashArrayWithViewportPathLength(style.dashArrayRaw,style)
  if len(values)!=2 { t.Fatalf("outer parse values=%v",values) }
  style.dashArray,style.dashArrayPathLengthScale,style.dashArrayPathLengthUnscaled=values,scale,unscaled
  if math.Abs(values[0]-tc.outerValue)>1e-9 || math.Abs(unscaled[0]-tc.outerPercentage)>1e-9 {
   t.Fatalf("outer value/percentage=(%g,%g), want (%g,%g)",values[0],unscaled[0],tc.outerValue,tc.outerPercentage)
  }
  style.viewportDiagonal=20
  svgReResolveInheritedDashArray(&style)
  if math.Abs(style.dashArray[0]-tc.innerValue)>1e-9 || math.Abs(style.dashArrayPathLengthUnscaled[0]-tc.innerPercentage)>1e-9 {
   t.Fatalf("re-resolved value/percentage=(%g,%g), want (%g,%g)",style.dashArray[0],style.dashArrayPathLengthUnscaled[0],tc.innerValue,tc.innerPercentage)
  }
  if !style.dashArrayPathLengthScale[0] && math.Abs(tc.innerValue-tc.innerPercentage)>1e-9 {
   t.Fatal("absolute component should remain eligible for pathLength calibration")
  }
 }) }
}

// pathLength calibration is already applied by the path renderer. Verify
// its coordinate-space distinction for ordinary and non-scaling strokes on
// an actual <path>, rather than only testing the calibration helper.
func TestPathLengthCalibrationOnTransformedPathAndNonScalingStroke(t *testing.T) {
 render:=func(vectorEffect, pathLength, dashArray, dashOffset string) *image.RGBA {
  t.Helper()
  effect:=""
  if vectorEffect!="" { effect=` vector-effect="`+vectorEffect+`"` }
  calibration:=""
  if pathLength!="" { calibration=` pathLength="`+pathLength+`"` }
  offset:=""
  if dashOffset!="" { offset=` stroke-dashoffset="`+dashOffset+`"` }
  source:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
   <path d="M2 5 L12 5" transform="translate(2 0) scale(2 1)" fill="none"
    stroke="black" stroke-width="2" stroke-linecap="butt" stroke-dasharray="`+dashArray+`"`+offset+effect+calibration+`/>
  </svg>`)
  opts:=DefaultOptions(); opts.Width,opts.Height=40,20
  img,err:=Render(source,opts); if err!=nil { t.Fatalf("Render(%s pathLength=%s): %v",vectorEffect,pathLength,err) }
  return img
 }
 assertSame:=func(name string, got,want *image.RGBA) {
  t.Helper()
  if got.Bounds()!=want.Bounds() { t.Fatalf("%s: bounds differ",name) }
  for i:=range got.Pix { if got.Pix[i]!=want.Pix[i] { t.Fatalf("%s: pixel buffer differs at byte %d (got %d want %d)",name,i,got.Pix[i],want.Pix[i]) } }
 }
 // The local path length is 10 and pathLength is 5, so ordinary stroke
 // distances are doubled even though the geometry is transformed at paint.
 assertSame("ordinary transformed path",
  render("", "5", "2 2", "1"),
  render("", "", "4 4", "2"))
 // non-scaling-stroke measures the transformed host-space length (20), so
 // the same authored dash values are multiplied by four, not two.
 assertSame("non-scaling transformed path",
  render("non-scaling-stroke", "5", "2 2", "1"),
  render("non-scaling-stroke", "", "8 8", "4"))
}

func TestParseSVGCSSMathValueSharesResolvedAndPercentageComponents(t *testing.T) {
 cases:=[]struct{name,raw string;reference,wantValue,wantPercentage float64}{
  {"mixed calc","calc(10% + 2px)",20,4,10},
  {"selected min","min(5%, 2px)",20,1,5},
  {"selected max","max(20%, 2px)",20,4,20},
  {"selected clamp bound","clamp(1px, 20%, 3px)",20,3,0},
 }
 for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){
  v,ok:=parseSVGCSSMathValue(tc.raw,tc.reference,16,16); if !ok { t.Fatalf("parse failed: %q",tc.raw) }
  if got:=v.resolved(tc.reference); math.Abs(got-tc.wantValue)>1e-9 { t.Fatalf("resolved=%g want=%g",got,tc.wantValue) }
  if math.Abs(v.percentage-tc.wantPercentage)>1e-9 { t.Fatalf("percentage=%g want=%g",v.percentage,tc.wantPercentage) }
 }) }
}

func TestStrokeDashOffsetPathLengthComponents(t *testing.T) {
	style := svgStyle{viewportDiagonal: 20, fontSize: 16, rootFontSize: 16}
	cases := []struct {
		name string
		raw string
		wantValue float64
		wantUnscaled float64
	}{
		{name: "percentage only", raw: "10%", wantValue: 2, wantUnscaled: 2},
		{name: "absolute length", raw: "2px", wantValue: 2, wantUnscaled: 0},
		{name: "mixed calc", raw: "calc(10% + 2px)", wantValue: 4, wantUnscaled: 2},
		{name: "mixed calc subtraction", raw: "calc(10% - 2px)", wantValue: 0, wantUnscaled: 2},
		{name: "min percentage branch", raw: "min(5%, 2px)", wantValue: 1, wantUnscaled: 1},
		{name: "min absolute branch", raw: "min(20%, 2px)", wantValue: 2, wantUnscaled: 0},
		{name: "max absolute branch", raw: "max(5%, 2px)", wantValue: 2, wantUnscaled: 0},
		{name: "max percentage branch", raw: "max(20%, 2px)", wantValue: 4, wantUnscaled: 4},
		{name: "clamp percentage branch", raw: "clamp(1px, 8%, 3px)", wantValue: 1.6, wantUnscaled: 1.6},
		{name: "clamp upper absolute branch", raw: "clamp(1px, 20%, 3px)", wantValue: 3, wantUnscaled: 0},
		{name: "clamp lower absolute branch", raw: "clamp(2px, 5%, 3px)", wantValue: 2, wantUnscaled: 0},
		{name: "min exact transition keeps first branch", raw: "min(10%, 2px)", wantValue: 2, wantUnscaled: 2},
		{name: "max exact transition keeps first branch", raw: "max(10%, 2px)", wantValue: 2, wantUnscaled: 2},
		{name: "clamp exact lower transition keeps middle", raw: "clamp(2px, 10%, 3px)", wantValue: 2, wantUnscaled: 2},
		{name: "clamp exact upper transition keeps middle", raw: "clamp(1px, 15%, 3px)", wantValue: 3, wantUnscaled: 3},
		{name: "nested min in calc exact transition", raw: "calc(min(10%, 2px) + 1px)", wantValue: 3, wantUnscaled: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotValue, gotUnscaled, ok := svgStrokeLengthPathLengthParts(tc.raw, style)
			if !ok {
				t.Fatalf("svgStrokeLengthPathLengthParts(%q) rejected a valid length-percentage", tc.raw)
			}
			if math.Abs(gotValue-tc.wantValue) > 1e-9 || math.Abs(gotUnscaled-tc.wantUnscaled) > 1e-9 {
				t.Fatalf("svgStrokeLengthPathLengthParts(%q) = (%g, %g), want (%g, %g)",
					tc.raw, gotValue, gotUnscaled, tc.wantValue, tc.wantUnscaled)
			}
		})
	}
}

// SVG 1.1 pathLength values must be greater than zero. Invalid zero and
// negative values are ignored rather than turning every dash interval into
// an infinite distance or changing the stroke to an accidental solid line.
func TestSVGPathLengthRejectsNonPositiveValues(t *testing.T) {
 render := func(pathLength string) *image.RGBA {
  t.Helper()
  attribute := ""
  if pathLength != "" { attribute = ` pathLength="` + pathLength + `"` }
  source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="8" viewBox="0 0 24 8">
   <path d="M2 4 H22" fill="none" stroke="black" stroke-width="2"
    stroke-dasharray="2 2" stroke-dashoffset="1"` + attribute + `/>
  </svg>`)
  opts := DefaultOptions()
  opts.Width, opts.Height = 24, 8
  img, err := Render(source, opts)
  if err != nil { t.Fatalf("Render pathLength=%q: %v", pathLength, err) }
  return img
 }
 want := render("")
 for _, invalid := range []string{"0", "-1", "-0.001", "NaN", "Infinity"} {
  t.Run(invalid, func(t *testing.T) {
   got := render(invalid)
   if len(got.Pix) != len(want.Pix) { t.Fatal("raster dimensions differ") }
   for i := range got.Pix {
    if got.Pix[i] != want.Pix[i] {
     t.Fatalf("invalid pathLength=%q changed stroke raster at byte %d: got %d, want %d", invalid, i, got.Pix[i], want.Pix[i])
    }
   }
  })
 }
}


// PathLength is a strictly positive finite author length. The low-level
// calibration helper must remain defensive even when called without the
// computed-style preflight used by the renderer.

// Measurement precision is best-effort: a failed fine parse must preserve the
// render geometry already accepted by the ordinary parser.
func TestSVGPathLengthMeasurementPathsFallback(t *testing.T) {
	renderPaths := []pathSubpath{{points: []pathPoint{{x: 0, y: 0}, {x: 3, y: 4}}}}
	measuredPaths := []pathSubpath{{points: []pathPoint{{x: 0, y: 0}, {x: 1, y: 2}, {x: 3, y: 4}}}}
	t.Run("uses precise measurement when available", func(t *testing.T) {
		called := false
		got, precise := svgPathLengthMeasurementPaths("M0 0 L3 4", 0.01, renderPaths, func(data string, tolerance float64) ([]pathSubpath, error) {
			called = true
			if data != "M0 0 L3 4" || tolerance != 0.01 {
				t.Fatalf("parser called with data %q tolerance %g", data, tolerance)
			}
			return measuredPaths, nil
		})
		if !called || !precise {
			t.Fatalf("measurement parser called=%v precise=%v, want true/true", called, precise)
		}
		if len(got) != 1 || len(got[0].points) != 3 {
			t.Fatalf("got measurement paths %#v, want precise three-point path", got)
		}
	})
	t.Run("falls back to render geometry on precision budget error", func(t *testing.T) {
		got, precise := svgPathLengthMeasurementPaths("M0 0 C0 100 100 100 100 0", 0.000001, renderPaths, func(string, float64) ([]pathSubpath, error) {
			return nil, ErrDocumentTooComplex
		})
		if precise {
			t.Fatal("precision parse marked successful after budget error")
		}
		if len(got) != len(renderPaths) || len(got[0].points) != len(renderPaths[0].points) {
			t.Fatalf("fallback paths %#v, want original render paths %#v", got, renderPaths)
		}
		if got[0].points[1] != renderPaths[0].points[1] {
			t.Fatalf("fallback geometry changed: got %#v, want %#v", got, renderPaths)
		}
	})
}

func TestSVGPathLengthScaleRejectsInvalidAuthorLengths(t *testing.T) {
	paths := []pathSubpath{{points: []pathPoint{{x: 0, y: 0}, {x: 3, y: 4}}}}
	for _, raw := range []string{"", "0", "-1", "NaN", "Infinity", "1e-320"} {
		t.Run(raw, func(t *testing.T) {
			if got := svgPathLengthScale(raw, paths); got != 1 {
				t.Fatalf("svgPathLengthScale(%q) = %v, want uncalibrated scale 1", raw, got)
			}
		})
	}
	if got := svgPathLengthScale("2", paths); got != 2.5 {
		t.Fatalf("svgPathLengthScale(2) = %v, want 2.5", got)
	}
	zeroGeometry := []pathSubpath{{points: []pathPoint{{x: 1, y: 1}}}}
	if got := svgPathLengthScale("2", zeroGeometry); got != 0 {
		t.Fatalf("zero-length geometry scale = %v, want 0", got)
	}
}


// The measured distance is the sum of every subpath, including the implicit
// closing segment of closed subpaths, but must not double-count an explicit
// return to the initial point.
func TestSVGPathLengthScaleSumsSubpathsAndClosedGeometry(t *testing.T) {
	cases := []struct {
		name string
		authorLength string
		paths []pathSubpath
		want float64
	}{
		{
			name: "multiple open subpaths",
			authorLength: "1",
			paths: []pathSubpath{
				{points: []pathPoint{{x: 0, y: 0}, {x: 3, y: 4}}},
				{points: []pathPoint{{x: 10, y: 10}, {x: 10, y: 22}}},
			},
			want: 17,
		},
		{
			name: "implicit closed segment",
			authorLength: "7",
			paths: []pathSubpath{{closed: true, points: []pathPoint{
				{x: 0, y: 0}, {x: 3, y: 0}, {x: 3, y: 4}, {x: 0, y: 4},
			}}},
			want: 2,
		},
		{
			name: "explicit closing point is not counted twice",
			authorLength: "3",
			paths: []pathSubpath{{closed: true, points: []pathPoint{
				{x: 0, y: 0}, {x: 3, y: 0}, {x: 0, y: 0},
			}}},
			want: 2,
		},
		{
			name: "mixed open and closed subpaths",
			authorLength: "10",
			paths: []pathSubpath{
				{closed: true, points: []pathPoint{{x: 0, y: 0}, {x: 3, y: 0}, {x: 3, y: 4}, {x: 0, y: 4}}},
				{points: []pathPoint{{x: 20, y: 20}, {x: 20, y: 30}}},
			},
			want: 2.4,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := svgPathLengthScale(tc.authorLength, tc.paths)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("svgPathLengthScale() = %g, want %g", got, tc.want)
			}
		})
	}
}


// pathLength calibration measures flattened curves and arcs. The measured
// polyline must converge to the analytic curve length as the sampling
// tolerance is tightened; this guards against accidentally measuring only
// endpoints or using the raster tessellation tolerance.
func TestSVGPathLengthCurveAndArcMeasurementTolerance(t *testing.T) {
	cases := []struct {
		name string
		data string
		wantLength float64
	}{
		{name: "quadratic arch", data: "M0 0 Q50 100 100 0", wantLength: 147.89428575445976},
		// This symmetric cubic has an exact arc length of 200 user units:
		// its speed is 300*(1-2t+2t²), whose integral on [0,1] is 200.
		{name: "cubic arch", data: "M0 0 C0 100 100 100 100 0", wantLength: 200},
		{name: "quarter circle arc", data: "M10 0 A10 10 0 0 1 0 10", wantLength: 5 * math.Pi},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			measuredLength := func(tolerance float64) float64 {
				paths, err := parsePathWithTolerance(tc.data, tolerance)
				if err != nil {
					t.Fatalf("parsePathWithTolerance(%q, %g): %v", tc.data, tolerance, err)
				}
				return svgPathLengthScale("1", paths)
			}
			coarse := measuredLength(0.1)
			fine := measuredLength(0.001)
			coarseError := math.Abs(coarse-tc.wantLength)
			fineError := math.Abs(fine-tc.wantLength)
			if fineError > 0.01 {
				t.Fatalf("fine measured length %.9f differs from analytic %.9f by %.9f", fine, tc.wantLength, fineError)
			}
			if fineError > coarseError+1e-9 {
				t.Fatalf("tightening tolerance increased length error: coarse %.9f (error %.9f), fine %.9f (error %.9f)", coarse, coarseError, fine, fineError)
			}
		})
	}
}

 
// L1379: inherited stroke subproperties must restore their XML presentation
// hints when an author layer is rolled back, including after var() fallback.
func TestSVGStrokeSubpropertyRevertLayerRestoresPresentationHints(t *testing.T) {
	cases := []struct {
		name, value string
	}{
		{name: "stroke-width", value: "5"},
		{name: "stroke-dasharray", value: "3 2"},
		{name: "stroke-dashoffset", value: "1"},
		{name: "stroke-linecap", value: "round"},
		{name: "stroke-linejoin", value: "bevel"},
		{name: "stroke-miterlimit", value: "2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(stylesheet string) *image.RGBA {
				t.Helper()
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24" viewBox="0 0 32 24">
					<style>` + stylesheet + `</style>
					<path d="M4 5 L18 5 L18 18" fill="none" stroke="black"
						stroke-width="5" stroke-dasharray="3 2" stroke-dashoffset="1"
						stroke-linecap="round" stroke-linejoin="bevel" stroke-miterlimit="2"/>
				</svg>`)
				img, err := Render(source, Options{Width: 32, Height: 24})
				if err != nil { t.Fatalf("Render(%q): %v", stylesheet, err) }
				return img
			}
			baseline := render("")
			for _, stylesheet := range []string{
				"@layer override { path { " + tc.name + ": revert-layer; } }",
				"@layer override { path { " + tc.name + ": var(--missing, revert-layer); } }",
			} {
				got := render(stylesheet)
				if !bytes.Equal(got.Pix, baseline.Pix) {
					t.Fatalf("%s revert-layer did not restore presentation hint for stylesheet %q", tc.name, stylesheet)
				}
			}
			painted := 0
			for i := 3; i < len(baseline.Pix); i += 4 {
				if baseline.Pix[i] != 0 {
					painted++
				}
			}
			if painted == 0 { t.Fatal("baseline stroke presentation hints produced no visible pixels") }
		})
	}
}

// L1889: pathLength calibration is defined over the complete path, including
// every subpath. Verify that the renderer applies one author-to-user-unit
// scale to dash intervals and offsets on a path with multiple subpaths.
func TestPathLengthCalibrationUsesTotalMultiSubpathLength(t *testing.T) {
	render := func(pathLength, dashArray, dashOffset string) *image.RGBA {
		t.Helper()
		calibration := ""
		if pathLength != "" {
			calibration = ` pathLength="` + pathLength + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="12" viewBox="0 0 40 12">
			<path d="M2 5 H12 M22 5 H32" fill="none" stroke="black" stroke-width="2"
				stroke-linecap="butt" stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + dashOffset + `"` + calibration + `/>
		</svg>`)
		img, err := Render(source, Options{Width: 40, Height: 12})
		if err != nil {
			t.Fatalf("Render(pathLength=%q, dasharray=%q, dashoffset=%q): %v", pathLength, dashArray, dashOffset, err)
		}
		return img
	}

	got := render("10", "2 2", "1")
	want := render("", "4 4", "2")
	if !bytes.Equal(got.Pix, want.Pix) {
		for y := 0; y < got.Bounds().Dy(); y++ {
			for x := 0; x < got.Bounds().Dx(); x++ {
				if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
					t.Fatalf("multi-subpath pathLength calibration differs at (%d,%d): got %#v, want %#v",
						x, y, got.RGBAAt(x, y), want.RGBAAt(x, y))
				}
			}
		}
	}
}

// L1890: pathLength calibration must include implicit closing segments and
// combine the lengths of closed and open subpaths before scaling dash values.
func TestPathLengthCalibrationIncludesClosedAndMixedSubpaths(t *testing.T) {
	render := func(pathData, pathLength, dashArray, dashOffset string) *image.RGBA {
		t.Helper()
		calibration := ""
		if pathLength != "" {
			calibration = ` pathLength="` + pathLength + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
			<path d="` + pathData + `" fill="none" stroke="black" stroke-width="2"
				stroke-linecap="butt" stroke-linejoin="miter" stroke-dasharray="` + dashArray +
			`" stroke-dashoffset="` + dashOffset + `"` + calibration + `/>
		</svg>`)
		img, err := Render(source, Options{Width: 40, Height: 16})
		if err != nil {
			t.Fatalf("Render(path=%q, pathLength=%q): %v", pathData, pathLength, err)
		}
		return img
	}

	cases := []struct {
		name, path, pathLength string
	}{
		{
			name: "closed subpath includes implicit closing segment",
			path: "M2 2 H8 V8 H2 Z",
			// Rectangle perimeter is 24; author length 12 gives scale 2.
			pathLength: "12",
		},
		{
			name: "mixed closed and open subpaths use aggregate length",
			path: "M2 2 H8 V8 H2 Z M20 5 H30",
			// Closed rectangle perimeter 24 + open segment 10 = 34.
			// Author length 17 gives scale 2.
			pathLength: "17",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.path, tc.pathLength, "2 2", "1")
			want := render(tc.path, "", "4 4", "2")
			if !bytes.Equal(got.Pix, want.Pix) {
				for y := 0; y < got.Bounds().Dy(); y++ {
					for x := 0; x < got.Bounds().Dx(); x++ {
						if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
							t.Fatalf("pathLength calibration differs at (%d,%d): got %#v, want %#v",
								x, y, got.RGBAAt(x, y), want.RGBAAt(x, y))
						}
					}
				}
			}
		})
	}
}

// L1891: pathLength scaling must preserve the sign and full-period phase of
// dash offsets, including offsets that cross multiple pattern repetitions.
func TestPathLengthCalibrationPreservesNegativeAndMultiPeriodDashOffset(t *testing.T) {
	path := "M2 2 H8 V8 H2 Z M20 5 H30"
	render := func(pathLength, dashArray, dashOffset string) *image.RGBA {
		t.Helper()
		calibration := ""
		if pathLength != "" {
			calibration = ` pathLength="` + pathLength + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
			<path d="` + path + `" fill="none" stroke="black" stroke-width="2"
				stroke-linecap="butt" stroke-linejoin="miter" stroke-dasharray="` + dashArray +
			`" stroke-dashoffset="` + dashOffset + `"` + calibration + `/>
		</svg>`)
		img, err := Render(source, Options{Width: 40, Height: 16})
		if err != nil {
			t.Fatalf("Render(pathLength=%q, dashoffset=%q): %v", pathLength, dashOffset, err)
		}
		return img
	}

	for _, tc := range []struct {
		name, calibratedOffset, equivalentOffset string
	}{
		{name: "negative offset", calibratedOffset: "-5", equivalentOffset: "-10"},
		{name: "positive offset beyond multiple periods", calibratedOffset: "9", equivalentOffset: "18"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render("17", "2 2", tc.calibratedOffset)
			want := render("", "4 4", tc.equivalentOffset)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("pathLength dash phase differs for offset %q (equivalent uncalibrated offset %q)",
					tc.calibratedOffset, tc.equivalentOffset)
			}
		})
	}
}

// L1892: every subpath starts its dash pattern at the same authored phase.
// Rendering two subpaths in one path must match rendering those geometries
// as separate path elements with identical stroke styling.
func TestStrokeDashPatternRestartsAtEachSubpath(t *testing.T) {
	render := func(paths string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="12" viewBox="0 0 40 12">` +
			paths + `
		</svg>`)
		img, err := Render(source, Options{Width: 40, Height: 12})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	style := `fill="none" stroke="black" stroke-width="2" stroke-linecap="butt"
		stroke-dasharray="3 2" stroke-dashoffset="1"`
	combined := render(`<path d="M2 5 H12 M22 5 H32" ` + style + `/>`)
	separate := render(`<path d="M2 5 H12" ` + style + `/>
		<path d="M22 5 H32" ` + style + `/>`)
	if !bytes.Equal(combined.Pix, separate.Pix) {
		for y := 0; y < combined.Bounds().Dy(); y++ {
			for x := 0; x < combined.Bounds().Dx(); x++ {
				if combined.RGBAAt(x, y) != separate.RGBAAt(x, y) {
					t.Fatalf("dash phase did not restart at second subpath: combined %#v, separate %#v at (%d,%d)",
						combined.RGBAAt(x, y), separate.RGBAAt(x, y), x, y)
				}
			}
		}
	}
}

// L1893: a dash that remains on across the closed-path boundary must retain
// the closed join at the seam, matching an otherwise identical solid stroke.
func TestRenderedClosedDashSpanningSeamMatchesSolidStroke(t *testing.T) {
	render := func(dashAttributes string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">
			<path d="M4 4 H20 V20 H4 Z" fill="none" stroke="black" stroke-width="4"
				stroke-linecap="butt" stroke-linejoin="miter" ` + dashAttributes + `/>
		</svg>`)
		img, err := Render(source, Options{Width: 24, Height: 24})
		if err != nil {
			t.Fatalf("Render(%q): %v", dashAttributes, err)
		}
		return img
	}
	solid := render("")
	// The 80-unit dash is longer than the 64-unit perimeter, so the on-run
	// wraps across the close-path seam and must be joined, not capped.
	seamSpanning := render(`stroke-dasharray="80 10"`)
	if !bytes.Equal(seamSpanning.Pix, solid.Pix) {
		for y := 0; y < solid.Bounds().Dy(); y++ {
			for x := 0; x < solid.Bounds().Dx(); x++ {
				if seamSpanning.RGBAAt(x, y) != solid.RGBAAt(x, y) {
					t.Fatalf("seam-spanning dash differs from solid closed stroke at (%d,%d): got %#v, want %#v",
						x, y, seamSpanning.RGBAAt(x, y), solid.RGBAAt(x, y))
				}
			}
		}
	}
}

// L1894: pathLength calibration must account for the transformed path axis,
// including the larger scale of a vertical segment under a non-uniform CTM.
func TestPathLengthCalibrationOnNonUniformlyTransformedVerticalPath(t *testing.T) {
	render := func(vectorEffect, pathLength, dashArray, dashOffset string) *image.RGBA {
		t.Helper()
		effect := ""
		if vectorEffect != "" {
			effect = ` vector-effect="` + vectorEffect + `"`
		}
		calibration := ""
		if pathLength != "" {
			calibration = ` pathLength="` + pathLength + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="48" viewBox="0 0 24 48">
			<path d="M5 2 V12" transform="translate(4 2) scale(2 3)" fill="none"
				stroke="black" stroke-width="2" stroke-linecap="butt"
				stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + dashOffset + `"` +
			effect + calibration + `/>
		</svg>`)
		img, err := Render(source, Options{Width: 24, Height: 48})
		if err != nil {
			t.Fatalf("Render(vector-effect=%q, pathLength=%q): %v", vectorEffect, pathLength, err)
		}
		return img
	}
	assertEquivalent := func(name string, got, want *image.RGBA) {
		t.Helper()
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("%s: calibrated and equivalent uncalibrated renders differ", name)
		}
	}

	// The local vertical length is 10 and pathLength is 5. Ordinary stroke
	// distances are calibrated by two in local space, then transformed by 3.
	assertEquivalent("ordinary vertical non-uniform transform",
		render("", "5", "2 2", "1"),
		render("", "", "4 4", "2"))

	// Non-scaling stroke measures the 30-unit host-space segment: pathLength
	// 5 therefore scales the authored dash and offset by six in host space.
	assertEquivalent("non-scaling vertical non-uniform transform",
		render("non-scaling-stroke", "5", "2 2", "1"),
		render("non-scaling-stroke", "", "12 12", "6"))
}

// L1895: SVG 1.1 requires an all-zero dash pattern to render as an
// undashed solid stroke, including odd-length lists after repetition.
// SVG 2 §13.5.7 treats zero-length dash intervals as cap events. With
// round caps, "0 8" therefore paints dots at the dash positions; butt caps
// paint no area for those zero-length intervals.
func TestZeroLengthDashEventsRespectLineCap(t *testing.T) {
	render := func(lineCap string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16">
			<path d="M4 8 H28" fill="none" stroke="black" stroke-width="4"
				stroke-linecap="` + lineCap + `" stroke-dasharray="0 8"/>
		</svg>`)
		img, err := Render(source, Options{Width: 32, Height: 16})
		if err != nil {
			t.Fatalf("Render(linecap=%q): %v", lineCap, err)
		}
		return img
	}
	round := render("round")
	butt := render("butt")
	for _, x := range []int{4, 12, 20} {
		if got := round.RGBAAt(x, 8); got.A == 0 {
			t.Errorf("round-capped zero-length dash at (%d,8) is not painted", x)
		}
		if got := butt.RGBAAt(x, 8); got.A != 0 {
			t.Errorf("butt-capped zero-length dash at (%d,8) unexpectedly paints: %#v", x, got)
		}
	}
	for _, x := range []int{8, 16, 24} {
		if got := round.RGBAAt(x, 8); got.A != 0 {
			t.Errorf("gap midpoint (%d,8) unexpectedly painted by zero-length dashes: %#v", x, got)
		}
	}
}

// SVG 2 §13.5.4 requires a zero-length square cap to align with the
// effective path tangent. A diagonal path distinguishes that square from an
// incorrectly axis-aligned fallback square.
func TestSplitDashRunsDetailedPreservesRepeatedPointDistances(t *testing.T) {
	path := []pathPoint{{0, 0}, {10, 0}, {10, 10}, {5, 10}, {5, -5}, {5, 5}}
	firstDistance := 5.0
	secondDistance := 45.0
	runs := splitDashRunsDetailed(path, false, []float64{0, firstDistance, 0, secondDistance - firstDistance}, 0)
	if len(runs) != 3 {
		t.Fatalf("splitDashRunsDetailed returned %d runs, want 3 zero-length events", len(runs))
	}
	for i, run := range runs {
		if len(run.points) != 2 || run.points[0] != run.points[1] {
			t.Fatalf("run %d = %#v, want a zero-length dash event", i, run.points)
		}
	}
	if math.Abs(runs[1].startDistance-firstDistance) > 1e-9 {
		t.Fatalf("first crossing event distance = %g, want %g", runs[1].startDistance, firstDistance)
	}
	if math.Abs(runs[2].startDistance-secondDistance) > 1e-9 {
		t.Fatalf("second crossing event distance = %g, want %g", runs[2].startDistance, secondDistance)
	}
	if runs[1].points[0] != (pathPoint{5, 0}) || runs[2].points[0] != (pathPoint{5, 0}) {
		t.Fatalf("expected both events at self-intersection (5,0), got %#v and %#v", runs[1].points[0], runs[2].points[0])
	}
	firstTangent := pathTangentAtDistance(path, runs[1].startDistance)
	secondTangent := pathTangentAtDistance(path, runs[2].startDistance)
	if firstTangent.x < 0.99 || math.Abs(firstTangent.y) > 1e-12 {
		t.Fatalf("first occurrence tangent = (%g,%g), want (1,0)", firstTangent.x, firstTangent.y)
	}
	if math.Abs(secondTangent.x) > 1e-12 || secondTangent.y < 0.99 {
		t.Fatalf("second occurrence tangent = (%g,%g), want (0,1)", secondTangent.x, secondTangent.y)
	}
}

func TestPathTangentAtDistanceDisambiguatesSelfIntersection(t *testing.T) {
	path := []pathPoint{{0, 0}, {10, 10}, {0, 10}, {10, 0}}
	first := pathTangentAtDistance(path, 5*math.Sqrt2)
	if first.x < 0.7 || first.y < 0.7 {
		t.Fatalf("first occurrence tangent = (%g,%g), want positive diagonal", first.x, first.y)
	}
	second := pathTangentAtDistance(path, 24.14213562373095+5*math.Sqrt2)
	if second.x < 0.7 || second.y > -0.7 {
		t.Fatalf("second occurrence tangent = (%g,%g), want down-right diagonal", second.x, second.y)
	}
}

func TestPathTangentAtPointPrefersForwardSegmentAtVertex(t *testing.T) {
	path := []pathPoint{{0, 0}, {10, 0}, {10, 0}, {10, 10}}
	got, ok := pathTangentAtPoint(path, pathPoint{10, 0})
	if !ok {
		t.Fatal("pathTangentAtPoint did not find the vertex tangent")
	}
	if math.Abs(got.x) > 1e-12 || math.Abs(got.y-1) > 1e-12 {
		t.Fatalf("vertex tangent = (%g,%g), want (0,1)", got.x, got.y)
	}
}

func TestPathTangentAtPointFallsBackAtFinalEndpoint(t *testing.T) {
	path := []pathPoint{{0, 0}, {0, 0}, {0, 10}}
	got, ok := pathTangentAtPoint(path, pathPoint{0, 10})
	if !ok {
		t.Fatal("pathTangentAtPoint did not use the preceding segment at the final endpoint")
	}
	if math.Abs(got.x) > 1e-12 || math.Abs(got.y-1) > 1e-12 {
		t.Fatalf("final endpoint tangent = (%g,%g), want (0,1)", got.x, got.y)
	}
}

func TestZeroLengthSquareDashCapFollowsPathTangent(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 32 32">
		<path d="M4 4 L24 24" fill="none" stroke="black" stroke-width="4"
			stroke-linecap="square" stroke-dasharray="0 40"/>
	</svg>`)
	img, err := Render(source, Options{Width: 32, Height: 32})
	if err != nil {
		t.Fatalf("Render diagonal zero-length square dash: %v", err)
	}
	if got := img.RGBAAt(6, 4); got.A == 0 {
		t.Fatalf("diagonal square dash cap does not follow path tangent at (6,4): %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("diagonal square dash cap unexpectedly paints outside its tangent-aligned bounds at (6,2): %#v", got)
	}
}

func TestStrokeDashArrayAllZeroRendersSolid(t *testing.T) {
	render := func(dashArray string) *image.RGBA {
		t.Helper()
		dash := ""
		if dashArray != "" {
			dash = ` stroke-dasharray="` + dashArray + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="12" viewBox="0 0 32 12">
			<path d="M2 6 H30" fill="none" stroke="black" stroke-width="4"
				stroke-linecap="butt"` + dash + ` stroke-dashoffset="-7"/>
		</svg>`)
		img, err := Render(source, Options{Width: 32, Height: 12})
		if err != nil {
			t.Fatalf("Render(dasharray=%q): %v", dashArray, err)
		}
		return img
	}
	solid := render("")
	for _, dashArray := range []string{"0", "0 0", "0 0 0"} {
		t.Run(dashArray, func(t *testing.T) {
			got := render(dashArray)
			if !bytes.Equal(got.Pix, solid.Pix) {
				t.Fatalf("all-zero dasharray %q did not render as a solid stroke", dashArray)
			}
		})
	}
}
