package svg2image

import (
	"image/color"
	"testing"
)

func TestObjectBoundingBoxClipPathFollowsRotatedTargetTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30" viewBox="0 0 40 30">
		<defs>
			<clipPath id="first-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="10" y="5" width="20" height="10" fill="green"
			transform="rotate(90 20 10)" clip-path="url(#first-half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 30
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	// The target's local left half [10, 20] rotates into the upper
	// half of the vertical device-space rectangle.
	inside := color.NRGBAModel.Convert(img.At(20, 5)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(20, 15)).(color.NRGBA)
	if inside.G < 150 || inside.A < 200 {
		t.Fatalf("rotated first half of object bounding box should be painted: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("rotated second half of object bounding box should be clipped: %#v", outside)
	}
}
