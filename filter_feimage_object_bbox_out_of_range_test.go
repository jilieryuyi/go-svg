package svg2image

import (
	"encoding/base64"
	"image/color"
	"testing"
)

// Object-bounding-box coordinates are fractions, not clamped unit-interval
// values. Negative offsets and extents greater than 100% remain meaningful;
// the resulting primitive region is clipped only by the filter region.
func TestRenderFeImageObjectBoundingBoxPercentagesOutsideUnitInterval(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect x="0" y="0" width="1" height="1" fill="red"/>
		<rect x="1" y="0" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs><filter id="f" x="0" y="0" width="10" height="6"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render() with out-of-range objectBoundingBox feImage percentages: %v", err)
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
	// Target bbox [2,6]x[1,3] maps the primitive to [1,7]x[0,5].
	// The two source halves therefore occupy [1,4) and [4,7).
	assert(1, 0, red)
	assert(3, 2, red)
	assert(4, 2, blue)
	assert(6, 4, blue)
	assert(0, 2, color.NRGBA{})
	assert(7, 2, color.NRGBA{})
	assert(3, 5, color.NRGBA{})
}
