package svg2image

import (
	"image/color"
	"testing"
)

func TestSVG2PaintServerFallbackRendersWhenReferenceIsUnresolved(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "missing local paint server", paint: `url(#missing) red`},
		{name: "unsupported external paint server", paint: `url(other.svg#paint) red`},
		{name: "quoted URL with fallback", paint: `URL( "#missing" ) #00ff00`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<rect width="4" height="4" fill="` + tt.paint + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 4, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if got.A < 240 {
				t.Fatalf("fallback pixel = %#v, want opaque fallback paint", got)
			}
			if tt.name == "quoted URL with fallback" {
				if got.G < 240 || got.R > 10 || got.B > 10 {
					t.Fatalf("fallback pixel = %#v, want green", got)
				}
			} else if got.R < 240 || got.G > 10 || got.B > 10 {
				t.Fatalf("fallback pixel = %#v, want red", got)
			}
		})
	}
}
