package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseContextFillGradientPreservesSkewedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="1" y1="0" x2="9" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect width="8" height="2" fill="context-fill"/></g>
			<g id="wrapper"><use href="#leaf" fill="context-fill"/></g>
		</defs>
		<use href="#wrapper" transform="translate(1 1) skewX(30)" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(8, 2)).(color.NRGBA)
	if start.R <= start.B || start.A < 240 {
		t.Fatalf("skewed gradient start = %#v, want opaque red-dominant", start)
	}
	if end.B <= end.R || end.A < 240 {
		t.Fatalf("skewed gradient end = %#v, want opaque blue-dominant", end)
	}
}

func TestNestedUseContextStrokeGradientPreservesReflectedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect x="0.5" y="0.5" width="7" height="1" fill="none" stroke="context-stroke" stroke-width="1"/></g>
			<g id="wrapper"><use href="#leaf" stroke="context-stroke"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) scale(-1 1)" stroke="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	reflectedStart := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	reflectedEnd := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	if reflectedStart.R <= reflectedStart.B || reflectedStart.A < 180 {
		t.Fatalf("reflected gradient start = %#v, want red-dominant", reflectedStart)
	}
	if reflectedEnd.B <= reflectedEnd.R || reflectedEnd.A < 180 {
		t.Fatalf("reflected gradient end = %#v, want blue-dominant", reflectedEnd)
	}
}
