package svg2image

import (
	"image"
	"math"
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
