package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterFeImageRendersInternalFragment(t *testing.T) {
	for _, tc := range []struct {
		name string
		href string
	}{
		{name: "href", href: "href"},
		{name: "xlink href", href: "xlink:href"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="10" height="10" viewBox="0 0 10 10">
				<defs>
					<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
					<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
						<feImage ` + tc.href + `="#source" x="0" y="0" width="10" height="10" preserveAspectRatio="none"/>
					</filter>
				</defs>
				<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 10, Height: 10})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			if got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Fatalf("referenced fragment center pixel = %#v, want opaque red", got)
			}
			if got := color.RGBAModel.Convert(img.At(8, 8)).(color.RGBA); got.A != 0 {
				t.Fatalf("pixel outside referenced fragment = %#v, want transparent filter output", got)
			}
		})
	}
}


func TestSVGFilterFeImageFragmentKeepsReferencedCoordinates(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="source" x="0" y="0" width="10" height="10" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#source" x="2" y="3" width="4" height="2" preserveAspectRatio="xMaxYMax slice"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Same-document references are rendered at the referenced element's
	// original user-space coordinates; feImage's viewport fitting attributes
	// do not scale or reposition this referenced element.
	for _, point := range [][2]int{{1, 1}, {8, 8}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("referenced element pixel %v = %#v, want opaque red", point, got)
		}
	}
}


func TestSVGFilterFeImageFragmentPreservesReferencedTransform(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<g id="source" transform="translate(3 2)"><rect x="1" y="1" width="2" height="2" fill="#ff0000"/></g>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#source" x="7" y="7" width="2" height="2" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{4, 3}, {5, 4}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("transformed fragment pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {8, 8}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside referenced geometry", point, got)
		}
	}
}


func TestSVGFilterFeImageNestedSVGFragmentUsesItsViewport(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<svg id="source" x="2" y="2" width="4" height="4" viewBox="0 0 2 2">
				<rect width="2" height="2" fill="#ff0000"/>
			</svg>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#source" x="7" y="7" width="2" height="2" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{2, 2}, {5, 5}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("nested SVG viewport pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {6, 6}, {8, 8}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside nested SVG viewport", point, got)
		}
	}
}

func TestSVGFilterFeImageXLinkHrefFallbackWithAlternatePrefix(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage legacy:href="#source" x="0" y="0" width="10" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("alternate-prefix XLink feImage pixel = %#v, want opaque red", got)
	}
}

func TestSVGFilterFeImageForeignHrefCannotOverrideSVGHref(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="svg-source" x="1" y="1" width="3" height="3" fill="#0000ff"/>
			<rect id="foreign-source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#svg-source" foreign:href="#foreign-source" x="0" y="0" width="10" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.B < 240 || got.R > 15 || got.A < 240 {
		t.Fatalf("foreign href replaced SVG feImage source: %#v, want opaque blue", got)
	}
}


func TestSVGFilterFeImageRendersPercentEncodedUTF8Fragment(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="café" x="1" y="1" width="3" height="3" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#caf%C3%A9" x="0" y="0" width="10" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() with percent-encoded UTF-8 feImage fragment: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("encoded fragment center pixel = %#v, want opaque red", got)
	}
	outside := color.RGBAModel.Convert(img.At(8, 8)).(color.RGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside referenced element = %#v, want transparent", outside)
	}
}

func TestSVGFilterFeImageRendersFragmentWithLiteralPlus(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="icon+name" x="1" y="1" width="3" height="3" fill="#00ff00"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#icon+name" x="0" y="0" width="10" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() with plus-containing feImage fragment: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("plus fragment center pixel = %#v, want opaque green", got)
	}
}


func TestSVGFilterFeImageAcceptsInertAnimateTransform(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#source" x="0" y="0" width="10" height="10" preserveAspectRatio="none">
					<animateTransform attributeName="transform" type="translate" from="0 0" to="5 5" dur="1s"/>
				</feImage>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() rejected permitted inert feImage animateTransform child: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("static feImage result = %#v, want unanimated opaque red", got)
	}
}

func TestSVGFilterFeImageRejectsUnsupportedAnimationChild(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs><rect id="source" width="3" height="3" fill="red"/>
			<filter id="f"><feImage href="#source"><animateMotion dur="1s"/></feImage></filter>
		</defs>
		<rect width="10" height="10" filter="url(#f)"/>
	</svg>`
	if _, err := Render([]byte(source), Options{Width: 10, Height: 10}); err == nil {
		t.Fatal("feImage animateMotion child should remain unsupported")
	}
}


func TestSVGFilterFeImageExplicitEmptyHrefOverridesXLinkHref(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="10" height="10">
		<defs>
			<rect id="source" width="3" height="3" fill="red"/>
			<filter id="f"><feImage href="" xlink:href="#source"/></filter>
		</defs>
		<rect width="10" height="10" filter="url(#f)"/>
	</svg>`
	if _, err := Render([]byte(source), Options{Width: 10, Height: 10}); err == nil {
		t.Fatal("explicit empty href must take precedence over xlink:href and fail closed")
	}
}


func TestSVGFilterFeImageFragmentInheritsFeImageFill(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<g id="source"><rect x="1" y="1" width="3" height="3"/></g>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source" fill="#ff0000"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("fragment inherited fill = %#v, want opaque red from feImage host", got)
	}
}

func TestSVGFilterFeImageFragmentInheritsFeImageVisibility(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source" visibility="hidden"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.A != 0 {
		t.Fatalf("hidden feImage fragment pixel = %#v, want transparent", got)
	}
}


func TestSVGFilterFeImageFragmentExplicitFillOverridesInheritedFill(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source" fill="#0000ff"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("explicit target fill = %#v, want opaque red overriding inherited blue", got)
	}
}

func TestSVGFilterFeImageFragmentCanOverrideInheritedHiddenVisibility(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000" visibility="visible"/>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source" visibility="hidden"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("visible target pixel = %#v, want opaque red overriding inherited hidden", got)
	}
}

func TestSVGFilterFeImageFragmentHonorsReferencedDisplayNone(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000" display="none"/>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.A != 0 {
		t.Fatalf("display:none target pixel = %#v, want transparent", got)
	}
}

func TestSVGFilterFeImageFragmentInheritsCurrentColor(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="currentColor"/>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source" color="#00ff00"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("currentColor fragment pixel = %#v, want opaque green inherited from feImage", got)
	}
}


func TestSVGFilterFeImageFragmentInheritsFillOpacity(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source" fill-opacity="0.5"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 120 || got.A > 136 {
		t.Fatalf("inherited fill-opacity pixel = %#v, want red with approximately 50%% alpha", got)
	}
}

func TestSVGFilterFeImageFragmentInheritsStrokeProperties(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<rect id="source" x="2" y="2" width="4" height="4" fill="none"/>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source" stroke="#00ff00" stroke-width="2"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 3)).(color.RGBA)
	if got.G < 200 || got.R > 20 || got.B > 20 || got.A < 200 {
		t.Fatalf("inherited stroke pixel = %#v, want opaque green stroke", got)
	}
}

func TestSVGFilterFeImageFragmentDisplayNonePrimitiveIsSkipped(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feFlood flood-color="#0000ff" result="base"/>
				<feImage href="#source" display="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
		t.Fatalf("display:none feImage output = %#v, want preceding blue result unchanged", got)
	}
}

func TestSVGFilterFeImageOpacityCompositesReferencedSubtreeOnce(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<g id="source">
				<rect x="1" y="1" width="4" height="4" fill="#ff0000"/>
				<rect x="3" y="1" width="4" height="4" fill="#ff0000"/>
			</g>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source" opacity="0.5"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(4, 2)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 120 || got.A > 136 {
		t.Fatalf("feImage group opacity pixel = %#v, want red with approximately 50%% alpha after one group composite", got)
	}
}

func TestSVGFilterFeImageSymbolFragmentEstablishesViewport(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<symbol id="source" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="#ff0000"/>
			</symbol>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#source" x="2" y="2" width="4" height="4" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{2, 2}, {4, 4}, {5, 5}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("symbol viewport pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {6, 6}, {8, 8}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.A != 0 { t.Errorf("pixel %v = %#v, want transparent outside symbol viewport", point, got) }
	}
}

func TestSVGFilterFeImageSymbolFragmentRendersNestedUse(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="shape" width="2" height="2" fill="#ff0000"/>
			<symbol id="source" viewBox="0 0 2 2" preserveAspectRatio="none">
				<use href="#shape"/>
			</symbol>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#source" x="2" y="2" width="4" height="4" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.RGBAModel.Convert(img.At(4, 4)).(color.RGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("symbol nested use pixel = %#v, want opaque red", got)
	}
}

func TestSVGFilterFeImageSymbolUseCycleIsBounded(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<symbol id="source" viewBox="0 0 2 2"><use href="#source"/></symbol>
			<filter id="f" x="0" y="0" width="10" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#source"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="red" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v; cyclic use content should be safely suppressed", err) }
	got := color.RGBAModel.Convert(img.At(4, 4)).(color.RGBA)
	if got.A != 0 { t.Fatalf("cyclic symbol use pixel = %#v, want transparent", got) }
}

func TestSVGFilterFeImageSymbolPreserveAspectRatioMeetCentersViewBox(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<symbol id="source" viewBox="0 0 2 1" preserveAspectRatio="xMidYMid meet">
				<rect width="2" height="1" fill="#ff0000"/>
			</symbol>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#source" x="2" y="2" width="4" height="4"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{2, 2}, {3, 2}, {2, 5}, {5, 5}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.A != 0 { t.Errorf("letterbox pixel %v = %#v, want transparent", point, got) }
	}
	for _, point := range [][2]int{{2, 3}, {4, 3}, {2, 4}, {5, 4}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("meet viewport pixel %v = %#v, want opaque red", point, got)
		}
	}
}
