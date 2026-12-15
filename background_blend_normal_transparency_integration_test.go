package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeBlendNormalBackdropInputsPreserveTransparentPartialAndOpaquePixels(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="backdrop-normal">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="0" width="1" height="1" fill="red" opacity="0.5"/>
			<rect x="2" y="0" width="1" height="1" fill="green"/>
			<rect width="3" height="1" fill="blue" filter="url(#backdrop-normal)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render normal feBlend with backdrop inputs: %v", err)
	}

	transparent := dst.RGBAAt(0, 0)
	if transparent.A != 0 {
		t.Fatalf("transparent backdrop output = %#v, want transparent pixel", transparent)
	}

	partial := dst.RGBAAt(1, 0)
	if partial.A == 0 || partial.R <= partial.B {
		t.Fatalf("partial backdrop output = %#v, want visible red-dominant pixel", partial)
	}

	opaque := dst.RGBAAt(2, 0)
	if opaque.A != 255 || opaque.G <= opaque.R || opaque.G <= opaque.B {
		t.Fatalf("opaque backdrop output = %#v, want opaque green-dominant pixel", opaque)
	}
}
