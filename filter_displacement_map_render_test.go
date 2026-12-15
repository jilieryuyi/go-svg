package svg2image

import (
	"bytes"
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


func TestSVGDisplacementMapTurbulenceUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" style="` + rootStyle + `">
			<defs><filter id="combined" style="` + filterStyle + `">
				<feTurbulence type="fractalNoise" baseFrequency="0.19 0.13" numOctaves="2" seed="41" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="5" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#combined)"><rect x="0" width="4" height="16" fill="#d02020"/><rect x="4" width="4" height="16" fill="#20d040"/><rect x="8" width="4" height="16" fill="#2040d0"/><rect x="12" width="4" height="16" fill="#e0c020"/></g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("turbulence and displacement primitives should use inherited filter-definition sRGB despite conflicting target style")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("turbulence and displacement primitives should use inherited filter-definition linearRGB despite conflicting target style")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("sRGB and linearRGB displacement chains should produce different pixels for non-uniform source content")
	}
}


func TestSVGColorMatrixDisplacementChainUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" style="` + rootStyle + `">
			<defs><filter id="matrix-map" style="` + filterStyle + `">
				<feFlood flood-color="#808080" result="raw-map"/>
				<feColorMatrix in="raw-map" type="matrix" values="1 0 0 0 0.2  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="5" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#matrix-map)">
					<rect width="4" height="8" fill="#d02020"/>
					<rect x="4" width="4" height="8" fill="#20d040"/>
					<rect x="8" width="4" height="8" fill="#2040d0"/>
					<rect x="12" width="4" height="8" fill="#e0c020"/>
				</g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(source, opts)
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("feColorMatrix → feDisplacementMap should preserve inherited filter-definition sRGB")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("feColorMatrix → feDisplacementMap should preserve inherited filter-definition linearRGB")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("matrix-generated displacement map should produce different pixels in sRGB and linearRGB")
	}
}


func TestSVGComponentTransferDisplacementChainUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" style="` + rootStyle + `">
			<defs><filter id="transfer-map" style="` + filterStyle + `">
				<feFlood flood-color="#808080" result="raw-map"/>
				<feColorMatrix in="raw-map" type="matrix" values="1 0 0 0 0.15  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0" result="matrix-map"/>
				<feComponentTransfer in="matrix-map" result="map">
					<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>
					<feFuncG type="identity"/>
					<feFuncB type="identity"/>
					<feFuncA type="identity"/>
				</feComponentTransfer>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="6" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#transfer-map)">
					<rect width="4" height="8" fill="#d02020"/>
					<rect x="4" width="4" height="8" fill="#20d040"/>
					<rect x="8" width="4" height="8" fill="#2040d0"/>
					<rect x="12" width="4" height="8" fill="#e0c020"/>
				</g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(source, opts)
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("feColorMatrix → feComponentTransfer → feDisplacementMap should preserve inherited sRGB")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("feColorMatrix → feComponentTransfer → feDisplacementMap should preserve inherited linearRGB")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("component-transfer-generated displacement map should differ between sRGB and linearRGB")
	}
}

