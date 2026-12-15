package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterTurbulenceIsDeterministicForSeed(t *testing.T) {
	render := func(seed string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
			<defs><filter id="noise"><feTurbulence type="fractalNoise" baseFrequency="0.2 0.15" numOctaves="3" seed="` + seed + `"/></filter></defs>
			<rect width="12" height="12" fill="white" filter="url(#noise)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 12, 12
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	first := render("17")
	second := render("17")
	if !bytes.Equal(first, second) {
		t.Fatal("feTurbulence output changed for identical inputs and seed")
	}
	otherSeed := render("18")
	if bytes.Equal(first, otherSeed) {
		t.Fatal("feTurbulence output should change when the seed changes")
	}
}

func TestSVGFilterTurbulenceHonorsColorInterpolation(t *testing.T) {
	render := func(colorInterpolation string) []byte {
		t.Helper()
		attribute := ""
		if colorInterpolation != "" {
			attribute = ` color-interpolation-filters="` + colorInterpolation + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<defs><filter id="noise"` + attribute + `>
				<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="3" seed="29"/>
			</filter></defs>
			<rect width="16" height="16" fill="white" filter="url(#noise)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	defaultLinear := render("")
	explicitLinear := render("linearRGB")
	srgb := render("sRGB")
	if !bytes.Equal(defaultLinear, explicitLinear) {
		t.Fatal("default feTurbulence output should match explicit linearRGB")
	}
	if bytes.Equal(defaultLinear, srgb) {
		t.Fatal("feTurbulence output should differ between linearRGB and sRGB")
	}
}


func TestSVGFilterTurbulenceColorInterpolationInheritanceEndToEnd(t *testing.T) {
	render := func(filterValue, primitiveValue string) []byte {
		t.Helper()
		filterAttribute := ""
		if filterValue != "" {
			filterAttribute = ` color-interpolation-filters="` + filterValue + `"`
		}
		primitiveAttribute := ""
		if primitiveValue != "" {
			primitiveAttribute = ` color-interpolation-filters="` + primitiveValue + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<defs><filter id="noise"` + filterAttribute + `>
				<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="3" seed="29"` + primitiveAttribute + `/>
			</filter></defs>
			<rect width="16" height="16" fill="white" filter="url(#noise)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	defaultLinear := render("", "")
	explicitLinear := render("linearRGB", "")
	explicitSRGB := render("sRGB", "")
	primitiveSRGBOverridesFilter := render("linearRGB", "sRGB")
	primitiveLinearOverridesFilter := render("sRGB", "linearRGB")
	primitiveInheritUsesFilter := render("sRGB", "inherit")

	if !bytes.Equal(defaultLinear, explicitLinear) {
		t.Fatal("default interpolation should match explicit filter-level linearRGB")
	}
	if !bytes.Equal(explicitSRGB, primitiveSRGBOverridesFilter) {
		t.Fatal("primitive-level sRGB should override filter-level linearRGB")
	}
	if !bytes.Equal(defaultLinear, primitiveLinearOverridesFilter) {
		t.Fatal("primitive-level linearRGB should override filter-level sRGB")
	}
	if !bytes.Equal(explicitSRGB, primitiveInheritUsesFilter) {
		t.Fatal("primitive-level inherit should use filter-level sRGB")
	}
	if bytes.Equal(defaultLinear, explicitSRGB) {
		t.Fatal("linearRGB and sRGB turbulence outputs should differ")
	}
}
