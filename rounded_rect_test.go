package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
)

func renderRectFixture(t *testing.T, rect string) *image.RGBA {
	t.Helper()
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">` + rect + `</svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 20
	img, err := Render([]byte(svg), opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return img
}

func TestRoundedRectCornerAndCenterCoverage(t *testing.T) {
	img := renderRectFixture(t, `<rect x="0" y="0" width="20" height="20" rx="8" fill="#ff0000"/>`)
	if got := img.RGBAAt(1, 1).A; got != 0 {
		t.Fatalf("corner alpha = %d, want 0", got)
	}
	if got := img.RGBAAt(10, 10).A; got != 255 {
		t.Fatalf("center alpha = %d, want 255", got)
	}
}

func TestRoundedRectRadiusInheritanceAndClamp(t *testing.T) {
	inherited := renderRectFixture(t, `<rect width="20" height="20" rx="8" fill="red"/>`)
	explicit := renderRectFixture(t, `<rect width="20" height="20" rx="8" ry="8" fill="red"/>`)
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			if inherited.RGBAAt(x, y) != explicit.RGBAAt(x, y) {
				t.Fatalf("rx-only rendering differs from rx=ry at (%d,%d)", x, y)
			}
		}
	}

	clamped := renderRectFixture(t, `<rect width="20" height="20" rx="100" ry="100" fill="red"/>`)
	if got := clamped.RGBAAt(0, 0).A; got != 0 {
		t.Fatalf("clamped corner alpha = %d, want 0", got)
	}
	if got := clamped.RGBAAt(10, 10).A; got != 255 {
		t.Fatalf("clamped center alpha = %d, want 255", got)
	}
}

func TestRoundedRectNegativeRadiusRejected(t *testing.T) {
	svg := `<svg width="20" height="20"><rect width="20" height="20" rx="-1"/></svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 20
	_, err := Render([]byte(svg), opts)
	if err == nil || !strings.Contains(err.Error(), "negative rectangle corner radius") {
		t.Fatalf("Render() error = %v, want negative radius error", err)
	}
}

func TestRoundedRectZeroRadiusRemainsSquare(t *testing.T) {
	img := renderRectFixture(t, `<rect width="20" height="20" rx="0" ry="8" fill="red"/>`)
	if got := img.RGBAAt(0, 0).A; got != 255 {
		t.Fatalf("square corner alpha = %d, want 255", got)
	}
}

func TestRoundedRectPathLengthSamplingPrecisionImproves(t *testing.T) {
	polylineLength := func(points []pathPoint) float64 {
		length := 0.0
		for i := 1; i < len(points); i++ {
			length += math.Hypot(points[i].x-points[i-1].x, points[i].y-points[i-1].y)
		}
		return length
	}
	coarse, err := roundedRectPath(0, 0, 100, 60, 20, 12, 0.25)
	if err != nil { t.Fatalf("roundedRectPath(coarse): %v", err) }
	fine, err := roundedRectPath(0, 0, 100, 60, 20, 12, 0.01)
	if err != nil { t.Fatalf("roundedRectPath(fine): %v", err) }
	reference, err := roundedRectPath(0, 0, 100, 60, 20, 12, 1e-5)
	if err != nil { t.Fatalf("roundedRectPath(reference): %v", err) }
	coarseError := math.Abs(polylineLength(coarse)-polylineLength(reference))
	fineError := math.Abs(polylineLength(fine)-polylineLength(reference))
	if len(fine) <= len(coarse) {
		t.Fatalf("fine rounded rectangle has %d points, want more than coarse %d", len(fine), len(coarse))
	}
	if fineError >= coarseError {
		t.Fatalf("fine pathLength error = %g, want less than coarse error %g", fineError, coarseError)
	}
}

func TestRoundedRectPathRejectsUnreachableFlatteningTolerance(t *testing.T) {
	_, err := roundedRectPath(0, 0, 20, 20, 8, 8, math.SmallestNonzeroFloat64)
	if err != ErrDocumentTooComplex {
		t.Fatalf("roundedRectPath() error = %v, want %v", err, ErrDocumentTooComplex)
	}
}


// L1442: rounded rectangles participate in pathLength calibration using the
// rounded outline perimeter, including all four cubic corner transitions.
func TestRoundedRectPathLengthDashCalibrationUsesRoundedPerimeter(t *testing.T) {
	const (
		x, y = 5.0, 6.0
		width, height = 24.0, 16.0
		rx, ry = 6.0, 4.0
	)
	points, err := roundedRectPath(x, y, width, height, rx, ry, 0.01)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	perimeter := svgPathLengthScale("1", []pathSubpath{{points: points, closed: true}})
	if perimeter <= 0 || math.IsInf(perimeter, 0) || math.IsNaN(perimeter) {
		t.Fatalf("rounded rectangle reference perimeter = %v, want finite positive value", perimeter)
	}
	dash := strconv.FormatFloat(perimeter/4, 'g', 17, 64)
	render := func(calibration, dashArray string) *image.RGBA {
		t.Helper()
		element := `<rect x="5" y="6" width="24" height="16" rx="6" ry="4" fill="none"
			stroke="black" stroke-width="2" stroke-linejoin="round" stroke-dasharray="` + dashArray + `"` + calibration + `/>`
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="28">` + element + `</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 36, 28
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render rounded rectangle calibration=%q dasharray=%q: %v", calibration, dashArray, err)
		}
		return img
	}
	calibrated := render(` pathLength="1"`, "0.25 0.25")
	explicit := render("", dash+" "+dash)
	for py := 0; py < 28; py++ {
		for px := 0; px < 36; px++ {
			got := color.NRGBAModel.Convert(calibrated.At(px, py)).(color.NRGBA)
			want := color.NRGBAModel.Convert(explicit.At(px, py)).(color.NRGBA)
			if got != want {
				t.Fatalf("rounded rect pathLength raster differs from perimeter-derived dash oracle at (%d,%d): got %#v want %#v (perimeter=%g)", px, py, got, want, perimeter)
			}
		}
	}
}


// L1443: radius inheritance, percentage resolution, and box clamping must
// determine the same rounded outline before pathLength dash calibration.
func TestRoundedRectPathLengthRadiusResolutionEquivalence(t *testing.T) {
	const style = `x="0" y="0" width="20" height="20" fill="none"
		stroke="black" stroke-width="2" stroke-linecap="round"
		stroke-dasharray="0.125 0.125" pathLength="1"`
	cases := []struct {
		name, actual, equivalent string
	}{
		{
			name: "rx inherits ry",
			actual: `<rect ` + style + ` ry="8"/>`,
			equivalent: `<rect ` + style + ` rx="8" ry="8"/>`,
		},
		{
			name: "ry inherits rx",
			actual: `<rect ` + style + ` rx="8"/>`,
			equivalent: `<rect ` + style + ` rx="8" ry="8"/>`,
		},
		{
			name: "percentage radii resolve against viewport axes",
			actual: `<rect ` + style + ` rx="50%" ry="50%"/>`,
			equivalent: `<rect ` + style + ` rx="10" ry="10"/>`,
		},
		{
			name: "oversized radii clamp to half the box",
			actual: `<rect ` + style + ` rx="99" ry="99"/>`,
			equivalent: `<rect ` + style + ` rx="10" ry="10"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := renderRectFixture(t, tc.actual)
			want := renderRectFixture(t, tc.equivalent)
			for y := 0; y < 20; y++ {
				for x := 0; x < 20; x++ {
					if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
						t.Fatalf("pathLength calibrated rounded rectangle differs from equivalent used radii at (%d,%d): got %#v want %#v",
							x, y, got.RGBAAt(x, y), want.RGBAAt(x, y))
					}
				}
			}
		})
	}
}


// L1446: percentage dash components remain viewport-relative under
// pathLength calibration, while absolute components are calibrated.
// L1448: rendered dash-offset percentages and calc() retain their
// viewport-relative contribution when pathLength calibrates absolute lengths.
// L1449: nested viewBox geometry uses its own pathLength calibration while
// inherited dash declarations retain their computed pathLength metadata.
// L1450: inherited percentage offsets use the active nested viewport
// diagonal and remain unscaled in both ordinary and non-scaling stroke space.
// L1451: a percentage dash-offset declared on the deepest nested viewport
// is resolved against that viewport, not either ancestor viewBox.
// L1452: percentage-valued inherited dash offsets are retained as
// percentages and re-resolved as each nested SVG establishes its viewport.
// L1453: inherited percentage dash-list entries must be re-resolved
// against the deepest nested SVG viewport, including odd-list duplication.
// L1454: mixed calc() dash entries inherited across nested SVG viewports
// must refresh both their percentage basis and absolute pathLength scaling.
func TestRoundedRectInheritedMixedCalcDashArrayAcrossNestedViewBoxes(t *testing.T) {
	points, err := roundedRectPath(0, 0, 10, 30, 3, 5, 0.005)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	hostPoints := make([]pathPoint, len(points))
	for i, point := range points {
		hostPoints[i] = pathPoint{x: point.x * 2, y: point.y}
	}
	basis := normalizedSVGViewportDiagonal(10, 30)
	percentageParts := []float64{0.10 * basis, 0.05 * basis, 0.05 * basis}
	absoluteParts := []float64{2, 0, 2}
	render := func(t *testing.T, pathLengthAttr, dashArray, vector string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="60" viewBox="0 0 60 60">
			<g fill="none" stroke="black" stroke-width="1.25" stroke-linecap="butt"
				stroke-dasharray="` + dashArray + `">
				<svg x="5" y="5" width="40" height="40" viewBox="0 0 40 40">
					<svg x="5" y="5" width="20" height="30" viewBox="0 0 10 30" preserveAspectRatio="none">
						<rect x="0" y="0" width="10" height="30" rx="3" ry="5" ` + pathLengthAttr + vector + `/>
					</svg>
				</svg>
			</g>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 60, 60
		img, renderErr := Render([]byte(svg), opts)
		if renderErr != nil {
			t.Fatalf("Render pathLength=%q dasharray=%q vector=%q: %v", pathLengthAttr, dashArray, vector, renderErr)
		}
		return img
	}
	assertSame := func(t *testing.T, name string, got, want *image.RGBA) {
		t.Helper()
		if got.Bounds() != want.Bounds() {
			t.Fatalf("%s: raster bounds = %v, want %v", name, got.Bounds(), want.Bounds())
		}
		if len(got.Pix) != len(want.Pix) {
			t.Fatalf("%s: pixel buffer length = %d, want %d", name, len(got.Pix), len(want.Pix))
		}
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				pixel := i / 4
				x := got.Bounds().Min.X + pixel%got.Bounds().Dx()
				y := got.Bounds().Min.Y + pixel/got.Bounds().Dx()
				gotRGBA, wantRGBA := got.RGBAAt(x, y), want.RGBAAt(x, y)
				t.Fatalf("%s: pixel buffer differs at byte %d (pixel %d,%d channel %d; got %d want %d; got RGBA=%#v want RGBA=%#v)", name, i, x, y, i%4, got.Pix[i], want.Pix[i], gotRGBA, wantRGBA)
			}
		}
	}
	for _, tc := range []struct {
		name   string
		vector string
		path   []pathPoint
	}{
		{name: "ordinary stroke", path: points},
		{name: "non-scaling-stroke", vector: ` vector-effect="non-scaling-stroke"`, path: hostPoints},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scale := svgPathLengthScale("4", []pathSubpath{{points: tc.path, closed: true}})
			if !finiteMatrixValue(scale) || scale <= 0 {
				t.Fatalf("pathLength dash scale = %v, want finite positive", scale)
			}
			expanded := make([]float64, 0, 6)
			for i := range percentageParts {
				expanded = append(expanded, percentageParts[i]+absoluteParts[i]*scale)
			}
			expanded = append(expanded, expanded...)
			dashText := make([]string, len(expanded))
			for i, value := range expanded {
				dashText[i] = strconv.FormatFloat(value, 'g', 17, 64)
			}
			assertSame(t, "inherited mixed calc dasharray",
				render(t, `pathLength="4"`, "calc(10% + 2px) 5% calc(5% + 2px)", tc.vector),
				render(t, "", strings.Join(dashText, " "), tc.vector))
		})
	}
}

func TestRoundedRectInheritedPercentageDashArrayAcrossNestedViewBoxes(t *testing.T) {
	basis := normalizedSVGViewportDiagonal(10, 30)
	numericDash := []float64{0.10 * basis, 0.05 * basis, 0.02 * basis}
	numericDash = append(numericDash, numericDash...)
	dashText := make([]string, len(numericDash))
	for i, value := range numericDash {
		dashText[i] = strconv.FormatFloat(value, 'g', 17, 64)
	}
	render := func(t *testing.T, pathLengthAttr, dashArray, vector string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="60" viewBox="0 0 60 60">
			<g fill="none" stroke="black" stroke-width="1.25" stroke-linecap="butt"
				stroke-dasharray="` + dashArray + `">
				<svg x="5" y="5" width="40" height="40" viewBox="0 0 40 40">
					<svg x="5" y="5" width="20" height="30" viewBox="0 0 10 30" preserveAspectRatio="none">
						<rect x="0" y="0" width="10" height="30" rx="3" ry="5" ` + pathLengthAttr + vector + `/>
					</svg>
				</svg>
			</g>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 60, 60
		img, renderErr := Render([]byte(svg), opts)
		if renderErr != nil {
			t.Fatalf("Render pathLength=%q dasharray=%q vector=%q: %v", pathLengthAttr, dashArray, vector, renderErr)
		}
		return img
	}
	assertSame := func(t *testing.T, name string, got, want *image.RGBA, pathLengthScale float64) {
		t.Helper()
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				pixel := i / 4
				x, y := pixel%got.Bounds().Dx(), pixel/got.Bounds().Dx()
				channel := i % 4
				t.Fatalf("%s: pixel (%d,%d) channel %d differs (got %d, want %d); got RGBA=%v want RGBA=%v; deepest viewport diagonal=%g percentage offset=%g pathLength scale=%g",
					name, x, y, channel, got.Pix[i], want.Pix[i], got.RGBAAt(x+got.Bounds().Min.X, y+got.Bounds().Min.Y), want.RGBAAt(x+want.Bounds().Min.X, y+want.Bounds().Min.Y),
					normalizedSVGViewportDiagonal(10, 30), deepestOffset, pathLengthScale)
			}
		}
	}
	for _, tc := range []struct {
		name   string
		vector string
	}{
		{name: "ordinary stroke"},
		{name: "non-scaling-stroke", vector: ` vector-effect="non-scaling-stroke"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertSame(t, "inherited percentage dasharray",
				render(t, `pathLength="4"`, "10% 5% 2%", tc.vector),
				render(t, "", strings.Join(dashText, " "), tc.vector))
		})
	}
}

func TestRoundedRectInheritedPercentageDashOffsetAcrossNestedViewBoxes(t *testing.T) {
	points, err := roundedRectPath(0, 0, 10, 30, 3, 5, 0.005)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	hostPoints := make([]pathPoint, len(points))
	for i, point := range points {
		hostPoints[i] = pathPoint{x: point.x * 2, y: point.y}
	}
	deepestOffset := 0.1 * normalizedSVGViewportDiagonal(10, 30)
	render := func(t *testing.T, pathLengthAttr, dashArray, dashOffset, vector string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="60" viewBox="0 0 60 60">
			<g fill="none" stroke="black" stroke-width="1.25" stroke-linecap="butt"
				stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + dashOffset + `">
				<svg x="5" y="5" width="40" height="40" viewBox="0 0 40 40">
					<svg x="5" y="5" width="20" height="30" viewBox="0 0 10 30" preserveAspectRatio="none">
						<rect x="0" y="0" width="10" height="30" rx="3" ry="5" ` + pathLengthAttr + vector + `/>
					</svg>
				</svg>
			</g>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 60, 60
		img, renderErr := Render([]byte(svg), opts)
		if renderErr != nil {
			t.Fatalf("Render pathLength=%q dasharray=%q dashoffset=%q vector=%q: %v", pathLengthAttr, dashArray, dashOffset, vector, renderErr)
		}
		return img
	}
	assertSame := func(t *testing.T, name string, got, want *image.RGBA, pathLengthScale float64) {
		t.Helper()
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				pixel := i / 4
				x, y := pixel%got.Bounds().Dx(), pixel/got.Bounds().Dx()
					channel := i % 4
					t.Fatalf("%s: pixel (%d,%d) channel %d differs (got %d, want %d); got RGBA=%v want RGBA=%v; deepest viewport diagonal=%g percentage offset=%g pathLength scale=%g",
						name, x, y, channel, got.Pix[i], want.Pix[i], got.RGBAAt(x+got.Bounds().Min.X, y+got.Bounds().Min.Y), want.RGBAAt(x+want.Bounds().Min.X, y+want.Bounds().Min.Y),
						normalizedSVGViewportDiagonal(10, 30), deepestOffset, pathLengthScale)
			}
		}
	}
	for _, tc := range []struct {
		name   string
		vector string
		path   []pathPoint
	}{
		{name: "ordinary stroke", path: points},
		{name: "non-scaling-stroke", vector: ` vector-effect="non-scaling-stroke"`, path: hostPoints},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scale := svgPathLengthScale("4", []pathSubpath{{points: tc.path, closed: true}})
			if !finiteMatrixValue(scale) || scale <= 0 {
				t.Fatalf("pathLength dash scale = %v, want finite positive", scale)
			}
			scaledDash := strconv.FormatFloat(2*scale, 'g', 17, 64)
			scaledOffset := strconv.FormatFloat(deepestOffset, 'g', 17, 64)
			assertSame(t, "inherited percentage resolves in deepest viewport",
				render(t, `pathLength="4"`, "2 2", "10%", tc.vector),
				render(t, "", scaledDash+" "+scaledDash, scaledOffset, tc.vector), scale)
		})
	}
}

func TestRoundedRectTwoNestedViewBoxesPercentageDashOffsetOverride(t *testing.T) {
	// The deepest viewBox maps 10x30 user units to a 20x30 viewport.
	// Match the renderer's local flattening tolerance under the 2x maximum
	// scale so the pathLength oracle measures the same polyline.
	points, err := roundedRectPath(0, 0, 10, 30, 3, 5, 0.005)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	hostPoints := make([]pathPoint, len(points))
	for i, point := range points {
		hostPoints[i] = pathPoint{x: point.x * 2, y: point.y}
	}
	deepestDiagonal := normalizedSVGViewportDiagonal(10, 30)
	percentageOffset := 0.1 * deepestDiagonal
	render := func(t *testing.T, pathLengthAttr, dashArray, inheritedOffset, childOffset, vector string) *image.RGBA {
		t.Helper()
		offsetAttr := ""
		if childOffset != "" {
			offsetAttr = ` stroke-dashoffset="` + childOffset + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="60" viewBox="0 0 60 60">
			<svg x="5" y="5" width="40" height="40" viewBox="0 0 40 40">
				<svg x="5" y="5" width="20" height="30" viewBox="0 0 10 30" preserveAspectRatio="none">
					<g fill="none" stroke="black" stroke-width="1.25" stroke-linecap="butt"
						stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + inheritedOffset + `">
						<rect x="0" y="0" width="10" height="30" rx="3" ry="5" ` + pathLengthAttr + vector + offsetAttr + `/>
					</g>
				</svg>
			</svg>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 60, 60
		img, renderErr := Render([]byte(svg), opts)
		if renderErr != nil {
			t.Fatalf("Render pathLength=%q dasharray=%q inheritedOffset=%q childOffset=%q vector=%q: %v", pathLengthAttr, dashArray, inheritedOffset, childOffset, vector, renderErr)
		}
		return img
	}
	currentPathLengthScale := 0.0
	assertSame := func(t *testing.T, name string, got, want *image.RGBA) {
		t.Helper()
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				pixel := i / 4
				x := got.Bounds().Min.X + pixel%got.Bounds().Dx()
				y := got.Bounds().Min.Y + pixel/got.Bounds().Dx()
				gotRGBA, wantRGBA := got.RGBAAt(x, y), want.RGBAAt(x, y)
				t.Fatalf("%s: pixel buffer differs at byte %d (pixel %d,%d channel %d; got %d want %d; got RGBA=%#v want RGBA=%#v; deepest viewport diagonal=%g percentage offset=%g pathLength scale=%g)", name, i, x, y, i%4, got.Pix[i], want.Pix[i], gotRGBA, wantRGBA, deepestDiagonal, percentageOffset, currentPathLengthScale)
			}
		}
	}
	for _, tc := range []struct {
		name   string
		vector string
		path   []pathPoint
	}{
		{name: "ordinary stroke", path: points},
		{name: "non-scaling-stroke", vector: ` vector-effect="non-scaling-stroke"`, path: hostPoints},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scale := svgPathLengthScale("4", []pathSubpath{{points: tc.path, closed: true}})
			currentPathLengthScale = scale
			if !finiteMatrixValue(scale) || scale <= 0 {
				t.Fatalf("pathLength dash scale = %v, want finite positive", scale)
			}
			scaledDash := strconv.FormatFloat(2*scale, 'g', 17, 64)
			scaledOffset := strconv.FormatFloat(percentageOffset, 'g', 17, 64)
			assertSame(t, "deepest percentage override",
				render(t, `pathLength="4"`, "2 2", "1", "10%", tc.vector),
				render(t, "", scaledDash+" "+scaledDash, "1", scaledOffset, tc.vector))
		})
	}
}

func TestRoundedRectNestedViewBoxPercentageDashOffsetPathLength(t *testing.T) {
	// The nested 30x30 viewport maps the 20x20 viewBox at 1.5x. Match
	// the renderer's local flattening tolerance when measuring pathLength.
	const nestedScale = 30.0 / 20.0
	points, err := roundedRectPath(0, 0, 20, 20, 6, 4, 0.01/nestedScale)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	hostPoints := make([]pathPoint, len(points))
	for i, point := range points {
		hostPoints[i] = pathPoint{x: point.x * 1.5, y: point.y * 1.5}
	}
	cases := []struct {
		name       string
		vector     string
		lengthPath []pathPoint
	}{
		{name: "ordinary stroke", lengthPath: points},
		{name: "non-scaling stroke", vector: ` vector-effect="non-scaling-stroke"`, lengthPath: hostPoints},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scale := svgPathLengthScale("4", []pathSubpath{{points: tc.lengthPath, closed: true}})
			if !finiteMatrixValue(scale) || scale <= 0 {
				t.Fatalf("pathLength dash scale = %v, want finite positive", scale)
			}
			render := func(pathLengthAttr, dashArray, dashOffset string) *image.RGBA {
				t.Helper()
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
					<svg x="5" y="5" width="30" height="30" viewBox="0 0 20 20" preserveAspectRatio="none">
						<g fill="none" stroke="black" stroke-width="1.5" stroke-linecap="butt"
							stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + dashOffset + `">
							<rect x="0" y="0" width="20" height="20" rx="6" ry="4" ` + pathLengthAttr + tc.vector + `/>
						</g>
					</svg>
				</svg>`
				opts := DefaultOptions()
				opts.Width, opts.Height = 40, 40
				img, renderErr := Render([]byte(svg), opts)
				if renderErr != nil {
					t.Fatalf("Render pathLength=%q dasharray=%q dashoffset=%q: %v", pathLengthAttr, dashArray, dashOffset, renderErr)
				}
				return img
			}
			assertSame := func(got, want *image.RGBA) {
				t.Helper()
				for i := range got.Pix {
					if got.Pix[i] != want.Pix[i] {
						pixel := i / 4
						x := got.Bounds().Min.X + pixel%got.Bounds().Dx()
						y := got.Bounds().Min.Y + pixel/got.Bounds().Dx()
						gotRGBA, wantRGBA := got.RGBAAt(x, y), want.RGBAAt(x, y)
						t.Fatalf("pixel buffer differs at byte %d (pixel %d,%d channel %d; got %d want %d; got RGBA=%#v want RGBA=%#v; pathLength scale=%g viewport diagonal=%g)", i, x, y, i%4, got.Pix[i], want.Pix[i], gotRGBA, wantRGBA, scale, normalizedSVGViewportDiagonal(20, 20))
					}
				}
			}
			scaledDash := strconv.FormatFloat(2*scale, 'g', 17, 64)
			// The nested viewBox is 20×20, so its normalized diagonal is 20
				// and the inherited 10% offset resolves to 2 user units.
			assertSame(
				render(`pathLength="4"`, "2 2", "10%"),
				render("", scaledDash+" "+scaledDash, "2"),
			)
		})
	}
}

func TestRoundedRectNestedViewBoxInheritedPathLengthDashOffset(t *testing.T) {
	const width, height = 20.0, 20.0
	// The nested viewport scales the geometry by 30/20. Match the
	// renderer's local flattening tolerance (0.01 divided by that scale)
	// so the pathLength calibration oracle measures the same polyline.
	const nestedScale = 30.0 / 20.0
	points, err := roundedRectPath(0, 0, width, height, 6, 4, 0.01/nestedScale)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	scale := svgPathLengthScale("4", []pathSubpath{{points: points, closed: true}})
	if !finiteMatrixValue(scale) || scale <= 0 {
		t.Fatalf("pathLength dash scale = %v, want finite positive", scale)
	}
	render := func(pathLengthAttr, dashArray, dashOffset, childOffset string) *image.RGBA {
		t.Helper()
		offsetAttr := ""
		if childOffset != "" {
			offsetAttr = ` stroke-dashoffset="` + childOffset + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
			<svg x="5" y="5" width="30" height="30" viewBox="0 0 20 20" preserveAspectRatio="none">
				<g fill="none" stroke="black" stroke-width="1.5" stroke-linecap="butt"
					stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + dashOffset + `">
					<rect x="0" y="0" width="20" height="20" rx="6" ry="4" ` + pathLengthAttr + offsetAttr + `/>
				</g>
			</svg>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 40, 40
		img, renderErr := Render([]byte(svg), opts)
		if renderErr != nil {
			t.Fatalf("Render pathLength=%q dasharray=%q dashoffset=%q childOffset=%q: %v", pathLengthAttr, dashArray, dashOffset, childOffset, renderErr)
		}
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				t.Fatalf("%s: pixel buffer differs at byte %d (got %d, want %d)", name, i, got.Pix[i], want.Pix[i])
			}
		}
	}
	scaledDash := strconv.FormatFloat(2*scale, 'g', 17, 64)
	scaledOffset := strconv.FormatFloat(scale, 'g', 17, 64)
	// Keep pathLength active in the explicit oracle so both sides use the
	// same high-precision rounded-rectangle flattening. A measured pathLength
	// gives a calibration factor of one and leaves the explicit values intact.
	oraclePathLength := strconv.FormatFloat(svgPathLengthScale("1", []pathSubpath{{points: points, closed: true}}), 'g', 17, 64)
	oracleCalibration := `pathLength="` + oraclePathLength + `"`
	assertSame("nested viewBox inherited dash and offset",
		render(`pathLength="4"`, "2 2", "1", ""),
		render(oracleCalibration, scaledDash+" "+scaledDash, scaledOffset, ""))

	// A child declaration overrides the inherited offset but still carries
	// the same pathLength calibration semantics.
	childOffset := strconv.FormatFloat(3*scale, 'g', 17, 64)
	assertSame("nested viewBox child offset overrides inherited value",
		render(`pathLength="4"`, "2 2", "1", "3"),
		render(oracleCalibration, scaledDash+" "+scaledDash, "1", childOffset))
}

func TestRoundedRectPathLengthDashOffsetRendering(t *testing.T) {
	const width, height = 20.0, 20.0
	points, err := roundedRectPath(0, 0, width, height, 6, 4, 0.01)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	scale := svgPathLengthScale("4", []pathSubpath{{points: points, closed: true}})
	if !finiteMatrixValue(scale) || scale <= 0 {
		t.Fatalf("pathLength dash scale = %v, want finite positive", scale)
	}
	render := func(pathLengthAttr, dashArray, dashOffset string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
			<rect x="0" y="0" width="20" height="20" rx="6" ry="4" fill="none"
				stroke="black" stroke-width="1.5" stroke-linecap="butt"
				stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + dashOffset + `" ` + pathLengthAttr + `/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 20, 20
		img, renderErr := Render([]byte(svg), opts)
		if renderErr != nil {
			t.Fatalf("Render pathLength=%q dasharray=%q dashoffset=%q: %v", pathLengthAttr, dashArray, dashOffset, renderErr)
		}
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		if len(got.Pix) != len(want.Pix) {
			t.Fatalf("%s: raster sizes differ", name)
		}
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				t.Fatalf("%s: pixel buffer differs at byte %d (got %d, want %d)", name, i, got.Pix[i], want.Pix[i])
			}
		}
	}
	scaledDash := strconv.FormatFloat(2*scale, 'g', 17, 64)
	// The explicit oracle retains a neutral pathLength to match the renderer's
	// path sampling precision without changing its explicit dash values.
	oraclePathLength := strconv.FormatFloat(svgPathLengthScale("1", []pathSubpath{{points: points, closed: true}}), 'g', 17, 64)
	oracleCalibration := `pathLength="` + oraclePathLength + `"`
	assertSame("percentage offset remains viewport-relative",
		render(`pathLength="4"`, "2 2", "10%"),
		render(oracleCalibration, scaledDash+" "+scaledDash, "10%"))

	// calc(10% + 2px) resolves to 4 user units here: 2 units are
	// viewport-relative and only the remaining 2 units are calibrated.
	mixedOffset := strconv.FormatFloat(2*scale+2, 'g', 17, 64)
	assertSame("mixed calc offset preserves percentage contribution",
		render(`pathLength="4"`, "2 2", "calc(10% + 2px)"),
		render(oracleCalibration, scaledDash+" "+scaledDash, mixedOffset))
}

func TestRoundedRectPathLengthPercentageDashComponents(t *testing.T) {
	const (
		width, height = 20, 20
		pathLength = 4.0
	)
	// This fixture renders directly into a 20x20 viewport with an identity
	// viewBox transform, so the renderer's local measurement tolerance is 0.01.
	points, err := roundedRectPath(0, 0, width, height, 6, 4, 0.01)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	perimeter := svgPathLengthScale("1", []pathSubpath{{points: points, closed: true}})
	absoluteCalibrated := 2 * perimeter / pathLength
	if perimeter <= 0 || math.IsNaN(perimeter) || math.IsInf(perimeter, 0) {
		t.Fatalf("rounded rectangle perimeter = %v, want finite positive", perimeter)
	}
	render := func(pathLengthAttr, dashArray string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
			<rect x="0" y="0" width="20" height="20" rx="6" ry="4" fill="none"
				stroke="black" stroke-width="1.5" stroke-linecap="butt" stroke-dasharray="` + dashArray + `" ` + pathLengthAttr + `/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = width, height
		img, renderErr := Render([]byte(svg), opts)
		if renderErr != nil {
			t.Fatalf("Render pathLength=%q dasharray=%q: %v", pathLengthAttr, dashArray, renderErr)
		}
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("%s: calibrated raster differs from explicit dash oracle", name)
		}
	}

	// A percentage-only list is independent of pathLength calibration. Keep
	// a neutral pathLength on the oracle so both rasters use identical curve
	// flattening precision; its calibration factor is exactly one.
	oraclePathLength := strconv.FormatFloat(perimeter, 'g', 17, 64)
	oracleCalibration := `pathLength="` + oraclePathLength + `"`
	assertSame("percentage-only components",
		render(`pathLength="4"`, "10% 10%"),
		render(oracleCalibration, "10% 10%"))

	// In a 20x20 viewport the normalized diagonal is 20 user units:
	// 10% remains 2 units, whereas the absolute 2-unit component is scaled.
	wantMixed := strconv.FormatFloat(absoluteCalibrated, 'g', 17, 64)
	assertSame("mixed percentage and absolute components",
		render(`pathLength="4"`, "10% 2"),
		render(oracleCalibration, "2 "+wantMixed))
}

// L1444: rounded-rectangle pathLength calibration uses local geometry for
// ordinary strokes and composed host geometry for non-scaling strokes.
func TestRoundedRectPathLengthTransformedDashCalibration(t *testing.T) {
	const width, height = 48, 40
	const x, y, w, h, rx, ry = 3.0, 4.0, 12.0, 8.0, 3.0, 2.0
	points, err := roundedRectPath(x, y, w, h, rx, ry, 0.01)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	localLength := svgPathLengthScale("1", []pathSubpath{{points: points, closed: true}})
	if localLength <= 0 || math.IsNaN(localLength) || math.IsInf(localLength, 0) {
		t.Fatalf("local rounded rectangle perimeter = %v, want finite positive", localLength)
	}
	cases := []struct {
		name, wrappers string
		transforms []string
	}{
		{
			name: "nested non-uniform scale",
			wrappers: `<g transform="translate(5 5)"><g transform="scale(2 0.75)">%s</g></g>`,
			transforms: []string{"translate(5 5)", "scale(2 0.75)"},
		},
		{
			name: "rotation followed by non-uniform scale",
			wrappers: `<g transform="translate(15 5)"><g transform="scale(2 0.75)"><g transform="rotate(30)">%s</g></g></g>`,
			transforms: []string{"translate(15 5)", "scale(2 0.75)", "rotate(30)"},
		},
		{
			name: "nested shear",
			wrappers: `<g transform="translate(8 6)"><g transform="matrix(1 0.25 0.5 1 0 0)">%s</g></g>`,
			transforms: []string{"translate(8 6)", "matrix(1 0.25 0.5 1 0 0)"},
		},
	}
	for _, tc := range cases {
		// Rounded-rectangle flattening is performed in local coordinates
		// with the device-space tolerance divided by the composed transform's
		// maximum singular scale. Derive that scale from the case transform
		// basis so the measurement oracle follows the renderer's exact path
		// sampling budget (including shear).
		// Parse and compose the exact transform functions used in the SVG
		// wrapper, in ancestor-to-descendant order, just as render traversal
		// does. This avoids maintaining a second hand-written transform model
		// in the pathLength measurement oracle.
		transform := identity()
		for _, raw := range tc.transforms {
			local, transformErr := parseSVGTransformOrCSS(raw)
			if transformErr != nil { t.Fatalf("%s parse transform %q: %v", tc.name, raw, transformErr) }
			transform = transform.mul(local)
		}
		maxScale := matrixMaxScale(transform)
		if !finiteMatrixValue(maxScale) || maxScale <= 0 {
			t.Fatalf("%s maximum transform scale = %v, want finite positive", tc.name, maxScale)
		}
		localPoints, pathErr := roundedRectPath(x, y, w, h, rx, ry, 0.01/maxScale)
		if pathErr != nil { t.Fatalf("%s roundedRectPath(reference): %v", tc.name, pathErr) }
		hostPoints := make([]pathPoint, len(localPoints))
		for i, p := range localPoints {
			hostPoints[i].x, hostPoints[i].y = transform.point(p.x, p.y)
		}
		localLength := svgPathLengthScale("1", []pathSubpath{{points: localPoints, closed: true}})
		hostLength := svgPathLengthScale("1", []pathSubpath{{points: hostPoints, closed: true}})
		for _, mode := range []struct {
			name, vectorEffect string
			length float64
		}{
			{name: "ordinary stroke", vectorEffect: "none", length: localLength},
			{name: "non-scaling stroke", vectorEffect: "non-scaling-stroke", length: hostLength},
		} {
			t.Run(tc.name+"/"+mode.name, func(t *testing.T) {
				render := func(calibration, dashArray string) *image.RGBA {
					t.Helper()
					rect := `<rect x="3" y="4" width="12" height="8" rx="3" ry="2" fill="none"
						stroke="black" stroke-width="1.5" stroke-linecap="butt"
						stroke-dasharray="` + dashArray + `" vector-effect="` + mode.vectorEffect + `"` + calibration + `/>`
					source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="40">` +
						strings.Replace(tc.wrappers, "%s", rect, 1) + `</svg>`)
					opts := DefaultOptions()
					opts.Width, opts.Height = width, height
					img, err := Render(source, opts)
					if err != nil { t.Fatalf("Render %s: %v", mode.name, err) }
					return img
				}
				calibrated := render(` pathLength="4"`, "1 1")
				// Keep pathLength active in the explicit oracle so both renders
				// use the same high-precision geometry tessellation. Setting its
				// author length to the measured geometry and scaling the explicit
				// dash by that same value preserves the intended final dash length.
				oracleLength := strconv.FormatFloat(mode.length, 'g', 17, 64)
				explicitDash := strconv.FormatFloat(mode.length/4, 'g', 17, 64)
				explicit := render(` pathLength="`+oracleLength+`"`, explicitDash+" "+explicitDash)
				if !bytes.Equal(calibrated.Pix, explicit.Pix) {
					for py := calibrated.Bounds().Min.Y; py < calibrated.Bounds().Max.Y; py++ {
						for px := calibrated.Bounds().Min.X; px < calibrated.Bounds().Max.X; px++ {
							gotPixel, wantPixel := calibrated.RGBAAt(px, py), explicit.RGBAAt(px, py)
							if gotPixel != wantPixel {
								t.Fatalf("rounded rectangle pathLength raster differs from explicit %.12g-unit dash oracle; transform=%+v localLength=%.12g hostLength=%.12g first differing pixel=(%d,%d) calibrated=%v explicit=%v", mode.length/4, transform, localLength, hostLength, px, py, gotPixel, wantPixel)
							}
						}
					}
					t.Fatalf("rounded rectangle pathLength raster differs from explicit %.12g-unit dash oracle; transform=%+v localLength=%.12g hostLength=%.12g", mode.length/4, transform, localLength, hostLength)
				}
			})
		}
	}
}


// L1455: inherited CSS math-function dash components are re-resolved in the
// deepest nested viewport before pathLength calibrates only absolute parts.
func TestRoundedRectNestedViewportInheritedMathDashArrayPathLength(t *testing.T) {
	const width, height = 20.0, 20.0
	// The nested 30x30 viewport maps the 20x20 viewBox at 1.5x. Match
	// the renderer's local geometry tolerance when measuring pathLength.
	const nestedScale = 30.0 / 20.0
	points, err := roundedRectPath(0, 0, width, height, 6, 4, 0.01/nestedScale)
	if err != nil {
		t.Fatalf("roundedRectPath(reference): %v", err)
	}
	lengthPaths := []pathSubpath{{points: points, closed: true}}
	pathScale := svgPathLengthScale("4", lengthPaths)
	if !finiteMatrixValue(pathScale) || pathScale <= 0 {
		t.Fatalf("pathLength dash scale = %v, want finite positive", pathScale)
	}
	// The outer group declares raw expressions in a 40x40 viewport. The
	// nested SVG establishes a 20x20 user viewport, so percentages must be
	// resolved against its normalized diagonal (20), not the root's.
	cases := []struct {
		name, expression string
		value, percentagePart float64
	}{
		{name: "min percentage branch", expression: "min(5%, 2px)", value: 1, percentagePart: 1},
		{name: "min absolute branch", expression: "min(20%, 2px)", value: 2, percentagePart: 0},
		{name: "max absolute branch", expression: "max(5%, 2px)", value: 2, percentagePart: 0},
		{name: "max percentage branch", expression: "max(20%, 2px)", value: 4, percentagePart: 4},
		{name: "clamp percentage branch", expression: "clamp(1px, 8%, 3px)", value: 1.6, percentagePart: 1.6},
		{name: "clamp upper absolute branch", expression: "clamp(1px, 20%, 3px)", value: 3, percentagePart: 0},
		{name: "min exact transition", expression: "min(10%, 2px)", value: 2, percentagePart: 2},
		{name: "max exact transition", expression: "max(10%, 2px)", value: 2, percentagePart: 2},
		{name: "clamp exact lower transition", expression: "clamp(2px, 10%, 3px)", value: 2, percentagePart: 2},
		{name: "clamp exact upper transition", expression: "clamp(1px, 15%, 3px)", value: 3, percentagePart: 3},
		{name: "calc with nested min", expression: "calc(min(5%, 2px) + 1px)", value: 2, percentagePart: 1},
		{name: "calc with nested max", expression: "calc(max(20%, 2px) + 1px)", value: 5, percentagePart: 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calibrated := tc.percentagePart + (tc.value-tc.percentagePart)*pathScale
			calibratedText := strconv.FormatFloat(calibrated, 'g', 17, 64)
			render := func(dashArray, pathLengthAttr string) *image.RGBA {
				t.Helper()
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
					<g fill="none" stroke="black" stroke-width="1.5" stroke-linecap="butt" stroke-dasharray="` + dashArray + `">
						<svg x="5" y="5" width="30" height="30" viewBox="0 0 20 20" preserveAspectRatio="none">
							<rect x="0" y="0" width="20" height="20" rx="6" ry="4" ` + pathLengthAttr + `/>
						</svg>
					</g>
				</svg>`
				opts := DefaultOptions()
				opts.Width, opts.Height = 40, 40
				img, renderErr := Render([]byte(svg), opts)
				if renderErr != nil {
					t.Fatalf("Render dasharray=%q pathLength=%q: %v", dashArray, pathLengthAttr, renderErr)
				}
				return img
			}
			got := render(tc.expression+" 1px", `pathLength="4"`)
			// Keep pathLength identical on both sides so both renders use
			// the same high-precision rounded-rectangle tessellation. The oracle
			// expresses the already-calibrated final dash lengths as explicit
			// author units; pathLength applies pathScale to each of them.
			oracleFirst := strconv.FormatFloat(calibrated/pathScale, 'g', 17, 64)
			want := render(oracleFirst+" 1", `pathLength="4"`)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("nested inherited %s dasharray differs from explicit pathLength oracle (calibrated first component=%s)", tc.name, calibratedText)
			}
		})
	}
}
