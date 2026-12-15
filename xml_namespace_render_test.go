package svg2image

import (
	"image/color"
	"testing"
)

func TestRenderRespectsNamespaceIdentityAcrossNestedPrefixScopes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<foreign:rect xmlns:foreign="urn:foreign" x="0" width="4" height="4" fill="red"/>
		<g xmlns:p="http://www.w3.org/2000/svg">
			<p:rect x="4" width="4" height="4" fill="green"/>
			<g xmlns:p="urn:foreign">
				<p:rect x="8" width="4" height="4" fill="red"/>
			</g>
			<p:rect x="12" width="4" height="4" fill="blue"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 4

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	tests := []struct {
		name string
		x    int
		want string
	}{
		{name: "foreign rect does not alias SVG rect", x: 2, want: "transparent"},
		{name: "SVG-prefixed rect renders", x: 6, want: "green"},
		{name: "nested foreign prefix rebinding is isolated", x: 10, want: "transparent"},
		{name: "outer SVG prefix binding is restored", x: 14, want: "blue"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tt.x, 2)).(color.NRGBA)
			switch tt.want {
			case "transparent":
				if got.A != 0 {
					t.Fatalf("pixel = %#v, want transparent", got)
				}
			case "green":
				if got.G < 100 || got.R > 40 || got.B > 40 || got.A < 240 {
					t.Fatalf("pixel = %#v, want opaque green", got)
				}
			case "blue":
				if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
					t.Fatalf("pixel = %#v, want opaque blue", got)
				}
			}
		})
	}
}
