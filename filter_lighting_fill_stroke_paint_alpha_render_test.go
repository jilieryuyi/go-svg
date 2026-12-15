package svg2image

import (
	"bytes"
	"testing"
)

func renderLightingPaintAlphaInput(t *testing.T, primitive, input, target string) []byte {
	t.Helper()
	lightingAttrs := `surfaceScale="3" lighting-color="#d08040"`
	if primitive == "feDiffuseLighting" {
		lightingAttrs += ` diffuseConstant="1"`
	} else {
		lightingAttrs += ` specularConstant="1" specularExponent="8"`
	}
	filter := `<filter id="lighting" x="0" y="0" width="16" height="12" color-interpolation-filters="linearRGB">
		<` + primitive + ` in="` + input + `" ` + lightingAttrs + `><feDistantLight azimuth="35" elevation="55"/></` + primitive + `>
	</filter>`
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + filter + `</defs>` + target + `</svg>`
	img, err := Render([]byte(svg), Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render %s using %s: %v", primitive, input, err)
	}
	pixels := make([]byte, 0, len(img.Pix))
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			p := img.RGBAAt(x, y)
			pixels = append(pixels, p.R, p.G, p.B, p.A)
		}
	}
	return pixels
}

// FillPaint and StrokePaint are paint-source built-ins, but Lighting derives
// its height field from the input alpha. With no competing paint component,
// their alpha must match the corresponding SourceGraphic alpha, including
// element opacity and paint-server stop opacity.
func TestSVGLightingPaintBuiltinsPreserveFillAndStrokeAlpha(t *testing.T) {
	cases := []struct {
		name string
		paintInput string
		target string
	}{
		{
			name: "fill-opacity",
			paintInput: "FillPaint",
			target: `<rect x="2" y="2" width="9" height="7" fill="#e08030" fill-opacity="0.35" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-opacity-and-element-opacity",
			paintInput: "FillPaint",
			target: `<rect x="2" y="2" width="9" height="7" fill="#40a0e0" fill-opacity="0.6" opacity="0.5" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "gradient-stop-opacity",
			paintInput: "FillPaint",
			target: `<defs><linearGradient id="g"><stop offset="0" stop-color="#e04020" stop-opacity="0.2"/><stop offset="1" stop-color="#2040e0" stop-opacity="0.8"/></linearGradient></defs><rect x="2" y="2" width="9" height="7" fill="url(#g)" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-opacity",
			paintInput: "StrokePaint",
			target: `<path d="M2 5H12" fill="none" stroke="#30c080" stroke-width="5" stroke-opacity="0.4" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-opacity-and-element-opacity",
			paintInput: "StrokePaint",
			target: `<path d="M2 5H12" fill="none" stroke="#d08040" stroke-width="5" stroke-opacity="0.7" opacity="0.5" filter="url(#lighting)"/>`,
		},
		{
			name: "gradient-stroke-stop-opacity",
			paintInput: "StrokePaint",
			target: `<defs><linearGradient id="sg" gradientUnits="userSpaceOnUse" x1="2" y1="0" x2="12" y2="0"><stop offset="0" stop-color="#e04020" stop-opacity="0.2"/><stop offset="1" stop-color="#2040e0" stop-opacity="0.8"/></linearGradient></defs><path d="M2 5H12" fill="none" stroke="url(#sg)" stroke-width="5" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.paintInput, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting from %s differs from SourceGraphic despite identical effective paint alpha", primitive, tc.paintInput)
				}
			})
		}
	}
}

func TestSVGLightingFillPaintAndStrokePaintRemainIndependent(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-does-not-include-stroke",
			input: "FillPaint",
			target: `<rect x="3" y="2" width="8" height="7" fill="#e04020" fill-opacity="0.4" stroke="#2040e0" stroke-width="4" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-does-not-include-fill",
			input: "StrokePaint",
			target: `<rect x="3" y="2" width="8" height="7" fill="#e04020" fill-opacity="0.4" stroke="#2040e0" stroke-width="4" stroke-opacity="0.6" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				paint := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				source := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if bytes.Equal(paint, source) {
					t.Fatalf("%s should remain distinct from SourceGraphic when the opposite paint component contributes alpha", tc.input)
				}
			})
		}
	}
}
