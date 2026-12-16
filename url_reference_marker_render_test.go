package svg2image

import (
	"image/color"
	"testing"
)

func TestMarkerReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		ref  string
	}{
		{name: "quoted case-insensitive URL", ref: `URL( "#tip" )`},
		{name: "hex-escaped fragment identifier", ref: `url(#t\69 p)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
						<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
					</marker>
				</defs>
				<path d="M1 2 L4 2" fill="none" stroke="black" marker-end="` + tt.ref + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
			if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
				t.Fatalf("marker pixel = %#v, want visible red marker", got)
			}
		})
	}
}
