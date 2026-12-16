package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGReferenceConsumersResolveCSSUnicodeEscapedIDs(t *testing.T) {
	tests := []struct {
		name string
		svg  string
		x, y int
		want color.NRGBA
	}{
		{
			name: "marker",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><marker id="café" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker></defs>
				<path d="M1 2 L4 2" fill="none" stroke="black" marker-end="url(#caf\E9 )"/>
			</svg>`,
			x: 5, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "clip-path",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><clipPath id="café"><rect width="4" height="4"/></clipPath></defs>
				<rect width="8" height="4" fill="red" clip-path="url(#caf\E9 )"/>
			</svg>`,
			x: 1, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "mask",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><mask id="café" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><rect width="4" height="4" fill="white"/></mask></defs>
				<rect width="8" height="4" fill="red" mask="url(#caf\E9 )"/>
			</svg>`,
			x: 1, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "filter",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><filter id="café" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"><feFlood flood-color="red"/></filter></defs>
				<rect width="8" height="4" fill="blue" filter="url(#caf\E9 )"/>
			</svg>`,
			x: 3, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "paint server",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<defs><linearGradient id="café"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient></defs>
				<rect width="4" height="4" fill="url(#caf\E9 )"/>
			</svg>`,
			x: 2, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render([]byte(tt.svg), opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(tt.x, tt.y)).(color.NRGBA)
			if got.R < tt.want.R-20 || got.G > 50 || got.B > 50 || got.A < 100 {
				t.Fatalf("pixel (%d,%d) = %#v, want visible red", tt.x, tt.y, got)
			}
		})
	}
}
