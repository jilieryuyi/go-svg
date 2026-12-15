package svg2image

import (
	"encoding/base64"
	"image/color"
	"testing"
)

// Non-uniform scaling must transform the object box and its expanded
// feImage primitive region independently on each axis.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnNonUniformlyScaledTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs><filter id="f" x="0" y="0" width="12" height="4"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(2 0 0 0.5 0 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render() non-uniformly scaled out-of-range feImage: %v", err)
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
	// Before the target transform the primitive box is [1,7]x[0,5].
	// Scaling by (2, 0.5) maps it to [2,14]x[0,2.5], clipped by
	// the filter region to the output viewport [0,12]x[0,4].
	assert(3, 1, red)
	assert(6, 1, red)
	assert(9, 1, blue)
	assert(11, 1, blue)
	assert(1, 1, color.NRGBA{})
	assert(6, 3, color.NRGBA{})
	assert(11, 3, color.NRGBA{})
}
