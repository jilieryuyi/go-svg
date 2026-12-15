package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeBlendBackdropInputsDefaultToLinearRGBForEveryMode(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	render := func(t *testing.T, mode, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="backdrop-mode" ` + filterAttrs + `>
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="` + mode + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#backdrop-mode)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render backdrop feBlend mode %q with filter attributes %q: %v", mode, filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			defaultOutput := render(t, mode, "")
			explicitLinear := render(t, mode, `color-interpolation-filters="linearRGB"`)
			explicitSRGB := render(t, mode, `color-interpolation-filters="sRGB"`)
			if defaultOutput != explicitLinear {
				t.Fatalf("default %s backdrop feBlend output = %v, explicit linearRGB = %v; default must be linearRGB", mode, defaultOutput, explicitLinear)
			}
			if defaultOutput == explicitSRGB {
				t.Fatalf("default %s backdrop feBlend output unexpectedly matches sRGB: %v; fixture must distinguish interpolation spaces", mode, defaultOutput)
			}
		})
	}
}
