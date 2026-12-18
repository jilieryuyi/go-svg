package svg2image

import (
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
