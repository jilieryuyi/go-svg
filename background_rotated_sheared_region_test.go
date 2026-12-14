package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestRotatedBackgroundRegionFiltersOnlyMappedBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
	<defs><filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g transform="matrix(0 1 -1 0 4 0)" enable-background="new 1 1 2 2">
		<rect x="0" y="0" width="4" height="4" fill="blue"/>
		<rect x="0" y="0" width="4" height="4" fill="lime" filter="url(#observe)"/>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 6, 6))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated BackgroundImage region: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside rotated region = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(0, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside rotated region = %#v, want unmodified lime", got)
	}
	if got := dst.RGBAAt(3, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel beyond rotated region = %#v, want unmodified lime", got)
	}
}

func TestShearedBackgroundRegionFiltersOnlyMappedBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs><filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g transform="matrix(1 0 1 1 0 0)" enable-background="new 0 0 2 2">
		<rect x="0" y="0" width="4" height="3" fill="blue"/>
		<rect x="0" y="0" width="4" height="3" fill="lime" filter="url(#observe)"/>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sheared BackgroundImage region: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside sheared region = %#v, want opaque black", got)
	}
	// This point is inside the transformed region's axis-aligned bounds but
	// outside its parallelogram; inverse mapping must reject the backdrop.
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside sheared parallelogram = %#v, want unmodified lime", got)
	}
}
