package svg2image

import (
	"image"\n\t"strings"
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
