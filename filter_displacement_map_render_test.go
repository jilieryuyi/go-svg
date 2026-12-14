package svg2image

import (
	"image"
	"testing"
)

func TestSVGDisplacementMapUsesSelectedChannelsForIndependentAxes(t *testing.T) {
	const artwork = `<g>
		<rect x="0" y="0" width="1" height="1" fill="#ff0000"/>
		<rect x="1" y="0" width="1" height="1" fill="#00ff00"/>
		<rect x="2" y="0" width="1" height="1" fill="#0000ff"/>
		<rect x="0" y="1" width="1" height="1" fill="#ffff00"/>
		<rect x="1" y="1" width="1" height="1" fill="#00ffff"/>
		<rect x="2" y="1" width="1" height="1" fill="#ff00ff"/>
		<rect x="0" y="2" width="1" height="1" fill="#808080"/>
		<rect x="1" y="2" width="1" height="1" fill="#c0c0c0"/>
		<rect x="2" y="2" width="1" height="1" fill="#404040"/>
	</g>`

	render := func(withFilter bool) *image.RGBA {
		filter := ""
		if withFilter {
			filter = `<defs><filter id="shift" x="0" y="0" width="3" height="3" filterUnits="userSpaceOnUse">
				<feFlood flood-color="#ff0000" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2" xChannelSelector="R" yChannelSelector="A"/>
			</filter></defs>`
		}
		target := artwork
		if withFilter {
			target = `<g filter="url(#shift)">` + artwork + `</g>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">` + filter + target + `</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 3, 3
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(withFilter=%t): %v", withFilter, err)
		}
		return img
	}

	plain := render(false)
	displaced := render(true)
	if got, want := displaced.RGBAAt(1, 1), plain.RGBAAt(2, 2); got != want {
		t.Fatalf("displaced center pixel = %#v, want source pixel at (2,2): %#v", got, want)
	}
}
