package svg2image

import (
	"encoding/base64"
	"image/color"
	"testing"
)

// Exercise the public renderer with an out-of-range objectBoundingBox
// feImage region on a rotated target. This complements the geometry-only
// affine tests by checking the final source pixels and transparent bounds.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnRotatedTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs><filter id="f" x="0" y="0" width="12" height="10"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(0 1 -1 0 10 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render() rotated out-of-range feImage: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// Rotated target bounds are [7,9]x[2,6]. The expanded primitive
	// region is [6.5,9.5]x[0,8], with the source split at x=8.
	assert(7, 1, red)
	assert(7, 7, red)
	assert(8, 4, blue)
	assert(9, 7, blue)
	assert(5, 4, color.NRGBA{})
	assert(10, 4, color.NRGBA{})
	assert(8, 8, color.NRGBA{})
}
