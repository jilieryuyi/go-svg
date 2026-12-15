package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterBlendHonorsColorInterpolation(t *testing.T) {
	render := func(filterAttrs, primitiveAttrs string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" ` + filterAttrs + `>
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
				<feBlend in="SourceGraphic" in2="blue" mode="normal" ` + primitiveAttrs + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(filterAttrs=%q, primitiveAttrs=%q): %v", filterAttrs, primitiveAttrs, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	defaultResult := render("", "")
	explicitLinear := render(`color-interpolation-filters="linearRGB"`, "")
	explicitSRGB := render(`color-interpolation-filters="sRGB"`, "")
	primitiveOverride := render(`color-interpolation-filters="sRGB"`, `color-interpolation-filters="linearRGB"`)

	if !bytes.Equal(defaultResult, explicitLinear) {
		t.Fatal("feBlend default color-interpolation-filters must be equivalent to explicit linearRGB")
	}
	if !bytes.Equal(defaultResult, primitiveOverride) {
		t.Fatal("feBlend primitive-level linearRGB must override filter-level sRGB")
	}
	if bytes.Equal(defaultResult, explicitSRGB) {
		t.Fatal("feBlend sRGB output must differ from the default linearRGB output for translucent red/blue inputs")
	}
}
