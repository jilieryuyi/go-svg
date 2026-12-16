package svg2image

import (
	"image/color"
	"testing"
)

func TestClipPathRejectsMalformedCSSAndPercentEncodedReferences(t *testing.T) {
	tests := []struct {
		name string
		ref  string
	}{
		{name: "malformed percent escape must not resolve literal percent ID", ref: "url(#bad%2)"},
		{name: "surrogate CSS escape must not resolve replacement character ID", ref: "url(#bad\\D800 )"},
		{name: "out of range CSS escape must not resolve replacement character ID", ref: "url(#bad\\110000 )"},
		{name: "escaped newline is invalid", ref: "url(#bad\\\n)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>
					<clipPath id="bad%2"><rect width="4" height="4"/></clipPath>
					<clipPath id="bad�"><rect width="4" height="4"/></clipPath>
				</defs>
				<rect width="8" height="4" fill="red" clip-path="` + tt.ref + `"/>
			</svg>`
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render([]byte(source), opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, x := range []int{1, 6} {
				got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
				if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
					t.Fatalf("pixel (%d,2) = %#v, want unclipped red output", x, got)
				}
			}
		})
	}
}
