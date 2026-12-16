package svg2image

import (
	"image/color"
	"testing"
)

func TestPatternPaintUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "quoted case-insensitive URL", paint: `URL( "#p" )`},
		{name: "hex-escaped fragment identifier", paint: `url(#\70 )`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs>
				<rect width="8" height="4" fill="` + tt.paint + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			red := color.NRGBAModel.Convert(img.At(0, 2)).(color.NRGBA)
			gap := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
			repeat := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
			if red.R < 180 || red.A < 100 {
				t.Fatalf("pattern tile pixel = %#v, want visible red", red)
			}
			if gap.A != 0 {
				t.Fatalf("pattern gap pixel = %#v, want transparent", gap)
			}
			if repeat.R < 180 || repeat.A < 100 {
				t.Fatalf("repeated pattern pixel = %#v, want visible red", repeat)
			}
		})
	}
}
