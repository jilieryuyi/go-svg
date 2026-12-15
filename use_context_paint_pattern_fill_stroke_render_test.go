package svg2image

import (
	"image/color"
	"testing"
)

func TestUseContextFillResolvesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<g id="shape"><rect width="6" height="3" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("context-fill Pattern pixel = %#v, want opaque red", got)
	}
}

func TestUseContextStrokeResolvesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
			<g id="shape">
				<rect x="1" y="1" width="5" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 1)).(color.NRGBA)
	if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 200 {
		t.Fatalf("context-stroke Pattern pixel = %#v, want opaque blue", got)
	}
}
