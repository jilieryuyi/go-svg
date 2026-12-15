package svg2image

import (
	"encoding/base64"
	"image/color"
	"testing"
)

// A skewed target must carry the out-of-range objectBoundingBox primitive
// region through the same affine transform as the target's object box.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnSkewedTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs><filter id="f" x="0" y="0" width="12" height="8"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(1 0 0.5 1 0 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() skewed out-of-range feImage: %v", err)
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
	// In user space the expanded primitive box is [1,7]x[0,5].
	// The skew maps (x,y) to (x+0.5*y,y); sample well inside each
	// transformed source half and outside the transformed region.
	assert(2, 1, red)
	assert(4, 1, red)
	assert(6, 1, blue)
	assert(7, 2, blue)
	assert(3, 3, red)
	assert(7, 3, blue)
	assert(0, 2, color.NRGBA{})
	assert(10, 2, color.NRGBA{})
	assert(5, 6, color.NRGBA{})
}
