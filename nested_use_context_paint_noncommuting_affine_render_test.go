package svg2image

import (
	"image/color"
	"testing"
)

// A rotation followed by a translation is intentionally non-commuting. The
// userSpaceOnUse Gradient must remain in the outer <use> coordinate frame
// while the nested <use> forwards context paint to the leaf geometry.
func TestNestedUseContextFillGradientPreservesRotatedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect width="8" height="2" fill="context-fill"/></g>
			<g id="wrapper"><use href="#leaf" fill="context-fill"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 240 {
		t.Fatalf("rotated gradient start = %#v, want opaque red-dominant", start)
	}
	if end.B <= end.R || end.A < 240 {
		t.Fatalf("rotated gradient end = %#v, want opaque blue-dominant", end)
	}
}

func TestNestedUseContextStrokeGradientPreservesRotatedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect x="0.5" y="0.5" width="7" height="1" fill="none" stroke="context-stroke" stroke-width="1"/></g>
			<g id="wrapper"><use href="#leaf" stroke="context-stroke"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" stroke="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 180 {
		t.Fatalf("rotated gradient stroke start = %#v, want red-dominant", start)
	}
	if end.B <= end.R || end.A < 180 {
		t.Fatalf("rotated gradient stroke end = %#v, want blue-dominant", end)
	}
}
