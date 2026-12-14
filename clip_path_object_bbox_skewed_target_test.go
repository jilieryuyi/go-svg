package svg2image

import (
	"image/color"
	"testing"
)

func TestObjectBoundingBoxClipPathFollowsSkewedTargetTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="30" viewBox="0 0 50 30">
		<defs>
			<clipPath id="first-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="10" y="5" width="20" height="10" fill="blue"
			transform="skewX(45)" clip-path="url(#first-half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 50, 30
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	// At y=10, skewX(45) maps the target's local x range [10, 30]
	// to [20, 40]. The clipped local first half maps to [20, 30].
	inside := color.NRGBAModel.Convert(img.At(25, 10)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(35, 10)).(color.NRGBA)
	if inside.B < 200 || inside.A < 200 {
		t.Fatalf("skewed first half of object bounding box should be painted: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("skewed second half of object bounding box should be clipped: %#v", outside)
	}
}
