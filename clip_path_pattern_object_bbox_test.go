package svg2image

import (
	"image/color"
	"testing"
)

func TestObjectBoundingBoxClipPathRestrictsPatternOnSkewedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="30" viewBox="0 0 50 30">
		<defs>
			<pattern id="tiles" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<clipPath id="first-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="10" y="5" width="20" height="10" fill="url(#tiles)"
			transform="skewX(45)" clip-path="url(#first-half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 50, 30
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	// At y=10 the skewed target spans x=[20, 40], and its local
	// first half spans x=[20, 30]. Pattern paint must remain clipped
	// to that transformed object-bounding-box region.
	inside := color.NRGBAModel.Convert(img.At(25, 10)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(35, 10)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("Pattern paint inside the transformed clip should be visible: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("Pattern paint outside the transformed clip must remain transparent: %#v", outside)
	}
}
