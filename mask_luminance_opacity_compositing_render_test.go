package svg2image

import "testing"

func renderMaskOpacityFixture(t *testing.T, body string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">` + body + `</svg>`)
	img, err := Render(source, Options{Width: 36, Height: 12})
	if err != nil {
		t.Fatalf("Render mask-opacity fixture: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func alphaAt(pix []byte, x, y int) byte {
	return pix[(y*36+x)*4+3]
}

func TestSVGMaskLuminanceMultipliesLinearLightByMaskAlpha(t *testing.T) {
	pix := renderMaskOpacityFixture(t, `
		<defs>
			<mask id="alpha" mask-type="alpha"><rect width="1" height="1" fill="white" opacity=".5"/></mask>
			<mask id="black" mask-type="luminance"><rect width="1" height="1" fill="black" opacity=".5"/></mask>
			<mask id="gray" mask-type="luminance"><rect width="1" height="1" fill="#808080" opacity=".5"/></mask>
		</defs>
		<rect x="1" y="1" width="10" height="10" fill="red" mask="url(#alpha)"/>
		<rect x="13" y="1" width="10" height="10" fill="red" mask="url(#black)"/>
		<rect x="25" y="1" width="10" height="10" fill="red" mask="url(#gray)"/>
	`)
	if a := alphaAt(pix, 5, 5); a < 126 || a > 129 {
		t.Fatalf("alpha mask retained alpha = %d, want about 128 regardless of white luminance", a)
	}
	if a := alphaAt(pix, 17, 5); a != 0 {
		t.Fatalf("black luminance mask alpha = %d, want 0", a)
	}
	// #808080 is approximately 0.216 linear-light luminance. With mask
	// element opacity .5, the effective mask coverage is about 0.108.
	if a := alphaAt(pix, 29, 5); a < 26 || a > 29 {
		t.Fatalf("half-alpha gray luminance mask alpha = %d, want about 27", a)
	}
}

func TestSVGGroupOpacityComposesOnceBeforeAlphaMaskCoverage(t *testing.T) {
	pix := renderMaskOpacityFixture(t, `
		<defs>
			<mask id="half" mask-type="alpha">
				<rect width="1" height="1" fill="white" opacity=".5"/>
			</mask>
		</defs>
		<g opacity=".5" mask="url(#half)">
			<rect x="1" y="1" width="20" height="10" fill="red"/>
			<rect x="10" y="1" width="20" height="10" fill="blue"/>
		</g>
	`)
	// The overlapping children first form an opaque group pixel. Group
	// opacity .5 and mask coverage .5 are each applied once: 25% alpha.
	if a := alphaAt(pix, 15, 5); a < 62 || a > 65 {
		t.Fatalf("overlap alpha = %d, want about 64 after group opacity and mask", a)
	}
	if a := alphaAt(pix, 5, 5); a < 62 || a > 65 {
		t.Fatalf("single-child alpha = %d, want about 64 after group opacity and mask", a)
	}
	if a := alphaAt(pix, 34, 5); a != 0 {
		t.Fatalf("outside group alpha = %d, want 0", a)
	}
}
