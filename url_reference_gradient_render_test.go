package svg2image

import (
	"image/color"
	"testing"
)

func TestGradientPaintUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "quoted case-insensitive URL", paint: `URL( "#g" )`},
		{name: "hex-escaped fragment identifier", paint: `url(#\67 )`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
				<defs><linearGradient id="g"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs>
				<rect width="16" height="4" fill="` + tt.paint + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 16, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			left := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
			right := color.NRGBAModel.Convert(img.At(14, 2)).(color.NRGBA)
			if left.R <= left.B || right.B <= right.R {
				t.Fatalf("gradient endpoints = left %#v, right %#v; want red-to-blue gradient", left, right)
			}
		})
	}
}
