package svg2image

import (
	"image/color"
	"testing"
)

func TestObjectBoundingBoxClipPathAppliesNestedGroupTransformInNormalizedSpace(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<clipPath id="shifted" clipPathUnits="objectBoundingBox">
				<g transform="translate(0.25 0) scale(0.5 1)">
					<rect width="0.5" height="1"/>
				</g>
			</clipPath>
		</defs>
		<rect x="10" y="5" width="20" height="10" fill="red" clip-path="url(#shifted)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 20
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	// The normalized child [0, 0.5] is scaled to [0, 0.25], then
	// translated to [0.25, 0.5] within the target bounding box.
	left := color.NRGBAModel.Convert(img.At(12, 10)).(color.NRGBA)
	middle := color.NRGBAModel.Convert(img.At(17, 10)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(25, 10)).(color.NRGBA)
	if left.A != 0 {
		t.Fatalf("outside normalized transformed clip should be transparent: %#v", left)
	}
	if middle.R < 200 || middle.A < 200 {
		t.Fatalf("transformed normalized clip interior should be painted: %#v", middle)
	}
	if right.A != 0 {
		t.Fatalf("outside target bounding-box clip should be transparent: %#v", right)
	}
}
