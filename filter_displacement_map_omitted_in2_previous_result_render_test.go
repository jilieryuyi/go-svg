package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGDisplacementMapOmittedIn2UsesPreviousPrimitiveResult(t *testing.T) {
	render := func(in2 string) []byte {
		secondInput := ""
		if in2 != "" { secondInput = ` in2="` + in2 + `"` }
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
			<defs><filter id="displacement-default" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" color-interpolation-filters="sRGB">
				<feFlood flood-color="white" result="map"/>
				<feDisplacementMap in="SourceGraphic"` + secondInput + ` scale="2" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g filter="url(#displacement-default)">
				<rect width="2" height="4" fill="red"/>
				<rect x="2" width="2" height="4" fill="lime"/>
				<rect x="4" width="2" height="4" fill="blue"/>
			</g>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 6, Height: 4})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		return append([]byte(nil), img.Pix...)
	}
	implicit := render("")
	explicit := render("map")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feDisplacementMap with omitted in2 must match explicit reference to previous feFlood result")
	}
}
