package svg2image

import (
	"image/color"
	"testing"
)

func TestClipPathReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		ref  string
	}{
		{name: "quoted case-insensitive URL", ref: `URL( "#clip" )`},
		{name: "hex-escaped fragment identifier", ref: `url(#c\6c ip)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>
					<clipPath id="clip"><rect x="0" y="0" width="4" height="4"/></clipPath>
				</defs>
				<rect x="0" y="0" width="8" height="4" fill="red" clip-path="` + tt.ref + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
			outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
			if inside.R < 180 || inside.G > 50 || inside.B > 50 || inside.A < 100 {
				t.Fatalf("inside clip pixel = %#v, want visible red", inside)
			}
			if outside.A != 0 {
				t.Fatalf("outside clip pixel = %#v, want transparent", outside)
			}
		})
	}
}
