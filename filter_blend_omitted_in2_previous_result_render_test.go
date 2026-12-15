package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGBlendOmittedIn2UsesPreviousPrimitiveResult(t *testing.T) {
	render := func(in2 string) []byte {
		secondInput := ""
		if in2 != "" { secondInput = ` in2="` + in2 + `"` }
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
			<defs><filter id="blend-default" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="SourceGraphic"` + secondInput + ` mode="multiply"/>
			</filter></defs>
			<rect width="4" height="3" fill="red" filter="url(#blend-default)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 4, Height: 3})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		return append([]byte(nil), img.Pix...)
	}
	implicit := render("")
	explicit := render("backdrop")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feBlend with omitted in2 must match explicit reference to previous feFlood result")
	}
}

func TestSVGBlendFirstPrimitiveOmittedIn2DefaultsToSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="blend-first" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" color-interpolation-filters="sRGB">
			<feBlend in="BackgroundImage" mode="normal"/>
		</filter></defs>
		<rect width="2" height="2" fill="red" filter="url(#blend-first)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 2, Height: 2})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want opaque red SourceGraphic from default in2", x, y, got)
			}
		}
	}
}
