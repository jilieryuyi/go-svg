package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterTurbulencePublicRenderOmittedAttributesMatchDefaults(t *testing.T) {
	render := func(attributes string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
			<defs><filter id="noise" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8">
				<feTurbulence ` + attributes + `/>
			</filter></defs>
			<rect width="10" height="8" fill="white" filter="url(#noise)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 10, Height: 8})
		if err != nil {
			t.Fatalf("Render(attributes=%q): %v", attributes, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	omitted := render("")
	explicit := render(`baseFrequency="0" numOctaves="1" seed="0" type="turbulence" stitchTiles="noStitch"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feTurbulence attributes must match their SVG initial values")
	}
}

func TestSVGFilterTurbulencePublicRenderStitchUsesNonOriginNonSquarePrimitiveRegion(t *testing.T) {
	render := func(stitch string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18">
			<defs><filter id="noise" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="18"
				primitiveUnits="userSpaceOnUse">
				<feTurbulence x="3" y="2" width="17" height="11" baseFrequency="0.137 0.193"
					numOctaves="4" seed="73" stitchTiles="` + stitch + `"/>
			</filter></defs>
			<rect width="24" height="18" fill="white" filter="url(#noise)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 24, Height: 18})
		if err != nil {
			t.Fatalf("Render(stitchTiles=%s): %v", stitch, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	stitched := render("stitch")
	if again := render("stitch"); !bytes.Equal(stitched, again) {
		t.Fatal("stitched non-origin turbulence output is not deterministic")
	}
	noStitch := render("noStitch")
	if bytes.Equal(stitched, noStitch) {
		t.Fatal("stitchTiles=stitch did not affect output for non-integral base frequencies")
	}
	for y := 0; y < 18; y++ {
		for x := 0; x < 24; x++ {
			if x >= 3 && x < 20 && y >= 2 && y < 13 {
				continue
			}
			i := (y*24 + x) * 4
			if stitched[i] != 0 || stitched[i+1] != 0 || stitched[i+2] != 0 || stitched[i+3] != 0 {
				t.Fatalf("pixel outside primitive region at (%d,%d) = %v, want transparent", x, y, stitched[i:i+4])
			}
		}
	}
}
