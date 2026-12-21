package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterFeImageNonRenderableResourceTargetsStayTransparent(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
	}{
		{
			name: "gradient resource",
			target: `<linearGradient id="target"><stop offset="0" stop-color="red"/></linearGradient>`,
		},
		{
			name: "clipPath resource",
			target: `<clipPath id="target"><rect width="4" height="4"/></clipPath>`,
		},
		{
			name: "mask resource",
			target: `<mask id="target"><rect width="4" height="4" fill="white"/></mask>`,
		},
		{
			name: "pattern resource",
			target: `<pattern id="target" width="1" height="1"><rect width="1" height="1" fill="red"/></pattern>`,
		},
		{
			name: "marker resource",
			target: `<marker id="target"><path d="M0 0L4 2L0 4Z"/></marker>`,
		},
		{
			name: "filter resource",
			target: `<filter id="target"><feGaussianBlur stdDeviation="1"/></filter>`,
		},
		{
			name: "defs container",
			target: `<defs id="target"><rect width="4" height="4" fill="red"/></defs>`,
		},
		{
			name: "metadata element",
			target: `<metadata id="target">not graphics</metadata>`,
		},
		{
			name: "descriptive title",
			target: `<title id="target">not graphics</title>`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs>
					` + tc.target + `
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
						<feImage href="#target" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
					</filter>
				</defs>
				<rect width="8" height="8" fill="none" filter="url(#f)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("feImage of a non-renderable resource should safely produce an empty image: %v", err)
			}
			if got := img.RGBAAt(4, 4); got.A != 0 {
				t.Fatalf("feImage target %q produced pixels: %#v, want transparent", tc.name, got)
			}
		})
	}
}

func TestSVGFilterFeImageSymbolTargetUsesPrimitiveViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<symbol id="target" viewBox="0 0 2 2">
				<rect width="2" height="2" fill="red"/>
			</symbol>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#target" x="2" y="2" width="4" height="4" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("feImage of a Symbol should render through its primitive-sized viewport: %v", err)
	}
	if got := img.RGBAAt(3, 3); got.R < 240 || got.A < 240 {
		t.Fatalf("Symbol target interior pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(1, 1); got.A != 0 {
		t.Fatalf("pixel outside feImage primitive viewport = %#v, want transparent", got)
	}
}

func TestSVGFilterFeImageGraphicsContainerTargetRendersChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<g id="target"><rect width="8" height="8" fill="blue"/></g>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#target" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("feImage of a graphics container should render its children: %v", err)
	}
	if got := img.RGBAAt(4, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("graphics container target pixel = %#v, want opaque blue", got)
	}
}

func TestSVGFilterFeImageMissingFragmentIsAnError(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#does-not-exist" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	if _, err := Render(src, Options{Width: 8, Height: 8}); err == nil {
		t.Fatal("feImage with an unresolved same-document fragment must report an error")
	}
}

func TestSVGFilterFeImageExternalDocumentReferenceIsRejected(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="https://example.invalid/image.svg#target" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	if _, err := Render(src, Options{Width: 8, Height: 8}); err == nil {
		t.Fatal("unsupported external-document feImage references must be rejected")
	}
}

func TestSVGFilterFeImageHrefTakesPrecedenceOverXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="8">
		<defs>
			<g id="primary"><rect width="8" height="8" fill="lime"/></g>
			<g id="fallback"><rect width="8" height="8" fill="red"/></g>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#primary" xlink:href="#fallback" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("feImage with both href forms should render: %v", err)
	}
	if got := img.RGBAAt(4, 4); got.G < 240 || got.R > 15 || got.A < 240 {
		t.Fatalf("feImage should prefer href over xlink:href, got %#v", got)
	}
}

func TestSVGFilterFeImageSupportsXLinkHrefFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="8">
		<defs>
			<g id="target"><rect width="8" height="8" fill="purple"/></g>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage xlink:href="#target" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("feImage with xlink:href fallback should render: %v", err)
	}
	if got := img.RGBAAt(4, 4); got.R < 100 || got.B < 100 || got.A < 240 {
		t.Fatalf("xlink:href fallback pixel = %#v, want opaque purple", got)
	}
}

func TestSVGFilterFeImagePercentEncodedFragmentIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
		href string
	}{
		{name: "encoded hyphen", id: "source-shape", href: "#source%2Dshape"},
		{name: "literal plus", id: "source+shape", href: "#source+shape"},
		{name: "encoded plus", id: "source+shape", href: "#source%2Bshape"},
		{name: "encoded UTF-8", id: "图形", href: "#%E5%9B%BE%E5%BD%A2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs>
					<g id="` + tc.id + `"><rect width="8" height="8" fill="orange"/></g>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
						<feImage href="` + tc.href + `" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
					</filter>
				</defs>
				<rect width="8" height="8" fill="none" filter="url(#f)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("feImage fragment %q should resolve: %v", tc.href, err)
			}
			if got := img.RGBAAt(4, 4); got.R < 240 || got.G < 100 || got.A < 240 {
				t.Fatalf("feImage fragment %q pixel = %#v, want opaque orange", tc.href, got)
			}
		})
	}
}

func TestSVGFilterFeImageRejectsMalformedFragmentEscapes(t *testing.T) {
	for _, href := range []string{"#target%", "#target%2", "#target%GG", "#%FF"} {
		t.Run(href, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs>
					<g id="target"><rect width="8" height="8" fill="orange"/></g>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
						<feImage href="` + href + `" x="0" y="0" width="8" height="8"/>
					</filter>
				</defs>
				<rect width="8" height="8" filter="url(#f)"/>
			</svg>`)
			if _, err := Render(src, Options{Width: 8, Height: 8}); err == nil {
				t.Fatalf("malformed feImage fragment %q must be rejected", href)
			}
		})
	}
}

func TestSVGFilterFeImageXLinkHrefSupportsAlternateNamespacePrefix(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="8" height="8">
		<defs>
			<g id="target"><rect width="8" height="8" fill="teal"/></g>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage legacy:href="#target" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("feImage with an alternate XLink namespace prefix should render: %v", err)
	}
	if got := img.RGBAAt(4, 4); got.G < 100 || got.B < 100 || got.A < 240 {
		t.Fatalf("alternate-prefix XLink target pixel = %#v, want opaque teal", got)
	}
}

func TestSVGFilterFeImagePresentEmptyHrefRejectsFallbackInRender(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="8">
		<defs>
			<g id="fallback"><rect width="8" height="8" fill="red"/></g>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="" xlink:href="#fallback" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	if _, err := Render(src, Options{Width: 8, Height: 8}); err == nil {
		t.Fatal("a present empty SVG 2 href must not silently fall back to xlink:href")
	}
}


func TestSVGFilterFeImageDataURISchemeAndMIMETypeAreCaseInsensitive(t *testing.T) {
	// URI schemes and media type tokens are case-insensitive. Keep this
	// fixture in the existing feImage reference test file so URI behavior
	// stays grouped with fragment and XLink resolution coverage.
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="DATA:IMAGE/SVG+XML,%3Csvg%20xmlns=%22http://www.w3.org/2000/svg%22%20width=%221%22%20height=%221%22%3E%3Crect%20width=%221%22%20height=%221%22%20fill=%22blue%22/%3E%3C/svg%3E" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("feImage should accept case-insensitive data URI scheme and MIME type: %v", err)
	}
	if got := img.RGBAAt(4, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("case-insensitive SVG data URI pixel = %#v, want opaque blue", got)
	}
}


func TestSVGFilterFeImageUseTargetRendersReferencedInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<g id="shape"><rect width="8" height="8" fill="blue"/></g>
			<use id="target" href="#shape"/>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#target" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("feImage should render a referenced use instance: %v", err)
	}
	if got := img.RGBAAt(4, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("feImage use target pixel = %#v, want opaque blue", got)
	}
}

func TestSVGFilterFeImageRejectsNestedReferenceCycle(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#target" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
			</filter>
			<g id="target">
				<rect width="8" height="8" fill="red" filter="url(#f)"/>
			</g>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	if _, err := Render(src, Options{Width: 8, Height: 8}); err == nil {
		t.Fatal("nested feImage reference cycle must terminate with an error")
	}
}


func TestSVGFilterFeImageReferenceStackAndSurfaceAreReleasedOnNestedError(t *testing.T) {
	stack := make(map[string]bool)
	released := false
	key := "feImage:target"
	err := renderFeImageFragment(
		image.NewRGBA(image.Rect(0, 0, 2, 2)),
		image.Rect(0, 0, 2, 2),
		stack,
		key,
		func() { released = true },
		func() error { return ErrDocumentTooComplex },
	)
	if err == nil {
		t.Fatal("nested render error should be propagated")
	}
	if !released {
		t.Fatal("failed nested render must release its temporary surface")
	}
	if stack[key] {
		t.Fatal("failed nested render must remove its active reference-stack entry")
	}
}

func TestSVGFilterFeImageCanReuseFragmentAfterNestedRender(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<g id="target"><rect width="8" height="8" fill="green"/></g>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#target" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
				<feImage href="#target" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("a fragment should be reusable after a prior nested feImage render: %v", err)
	}
	if got := img.RGBAAt(4, 4); got.G < 100 || got.R > 15 || got.A < 240 {
		t.Fatalf("reused feImage fragment pixel = %#v, want opaque green", got)
	}
}

 
// L562: SVG data URI parameters and both RFC 2397 payload encodings are
// accepted by feImage. The media-type parameter belongs to the URI metadata;
// it must not be mistaken for part of the SVG payload.
func TestSVGFilterFeImageDataURIMediaParametersAndEncodings(t *testing.T) {
	const encoded = "data:image/svg+xml;charset=UTF-8,%3Csvg%20xmlns%3D%22http%3A%2F%2Fwww.w3.org%2F2000%2Fsvg%22%20width%3D%221%22%20height%3D%221%22%3E%3Crect%20width%3D%221%22%20height%3D%221%22%20fill%3D%22blue%22%2F%3E%3C%2Fsvg%3E"
	const base64URI = "data:image/svg+xml;charset=utf-8;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxIiBoZWlnaHQ9IjEiPjxyZWN0IHdpZHRoPSIxIiBoZWlnaHQ9IjEiIGZpbGw9ImJsdWUiLz48L3N2Zz4="
	for _, tc := range []struct {
		name string
		href string
	}{
		{name: "percent encoded payload with charset parameter", href: encoded},
		{name: "base64 payload with charset parameter", href: base64URI},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
					<feImage href="` + tc.href + `" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
				</filter></defs>
				<rect width="8" height="8" fill="none" filter="url(#f)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("Render() with %s: %v", tc.name, err)
			}
			if got := img.RGBAAt(4, 4); got.B < 240 || got.A < 240 {
				t.Fatalf("%s pixel = %#v, want opaque blue", tc.name, got)
			}
		})
	}
}


// L563: malformed RFC 2397 metadata and payloads must fail closed in feImage.
// Keep the negative cases beside the positive Data URI matrix above.
func TestSVGFilterFeImageRejectsMalformedDataURIs(t *testing.T) {
	for _, tc := range []struct {
		name string
		href string
	}{
		{name: "missing comma separator", href: "data:image/svg+xml"},
		{name: "malformed media type parameter", href: "data:image/svg+xml;charset"},
		{name: "empty media type", href: "data:,%3Csvg%2F%3E"},
		{name: "unsupported media type", href: "data:text/plain,not-svg"},
		{name: "malformed percent escape", href: "data:image/svg+xml,%3Csvg%2"},
		{name: "malformed percent escape in attribute", href: "data:image/svg+xml,%3Csvg%20id%3D%22bad%ZZ%22%2F%3E"},
		{name: "invalid Base64 alphabet", href: "data:image/svg+xml;base64,%%%"},
		{name: "truncated Base64 quantum", href: "data:image/svg+xml;base64,PHN2Zw"},
		{name: "Base64 payload is not SVG XML", href: "data:image/svg+xml;base64,aGVsbG8="},
		{name: "MIME declares SVG but payload is PNG", href: "data:image/svg+xml;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/p1sAAAAASUVORK5CYII="},
		{name: "MIME declares PNG but payload is SVG", href: "data:image/png;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciLz4="},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
					<feImage href="` + tc.href + `" x="0" y="0" width="8" height="8"/>
				</filter></defs>
				<rect width="8" height="8" fill="none" filter="url(#f)"/>
			</svg>`)
			if _, err := Render(src, Options{Width: 8, Height: 8}); err == nil {
				t.Fatalf("malformed feImage Data URI %q must be rejected", tc.href)
			}
		})
	}
}

func TestSVGDataURIHeaderRejectsMalformedMetadata(t *testing.T) {
	for _, uri := range []string{
		"data:image/svg+xml",
		"data:image/svg+xml;charset",
		"data:image/svg+xml;=utf-8,payload",
		"data:image/svg+xml;charset=\"utf-8,payload",
	} {
		t.Run(uri, func(t *testing.T) {
			if _, _, _, err := parseSVGDataURIHeader(uri); err == nil {
				t.Fatalf("parseSVGDataURIHeader(%q) unexpectedly succeeded", uri)
			}
		})
	}
}


func TestSVGFilterFeImageUsesDocumentURIIdentity(t *testing.T) {
	tests := []struct {
		name, rootAttrs, href, baseURI string
		wantError bool
	}{
		{
			name: "absolute URI naming current document",
			href: "https://example.test/drawing.svg#target",
			baseURI: "https://example.test/drawing.svg",
		},
		{
			name: "relative XML Base resolves to current document",
			rootAttrs: ` xml:base="drawing.svg"`,
			href: "#target",
			baseURI: "https://example.test/drawing.svg",
		},
		{
			name: "relative XML Base changes document identity",
			rootAttrs: ` xml:base="assets/"`,
			href: "#target",
			baseURI: "https://example.test/drawing.svg",
			wantError: true,
		},
		{
			name: "fragment resolved against external XML Base",
			rootAttrs: ` xml:base="https://cdn.example.test/sprite.svg"`,
			href: "#target",
			baseURI: "https://example.test/drawing.svg",
			wantError: true,
		},
		{
			name: "absolute URI naming another document",
			href: "https://cdn.example.test/other.svg#target",
			baseURI: "https://example.test/drawing.svg",
			wantError: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"` + tc.rootAttrs + `>
				<defs>
					<g id="target"><rect width="8" height="8" fill="orange"/></g>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
						<feImage href="` + tc.href + `" x="0" y="0" width="8" height="8" preserveAspectRatio="none"/>
					</filter>
				</defs>
				<rect width="8" height="8" fill="none" filter="url(#f)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8, BaseURI: tc.baseURI})
			if tc.wantError {
				if err == nil { t.Fatal("Render() unexpectedly accepted a reference to another document") }
				return
			}
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := img.RGBAAt(4, 4)
			if got.R < 200 || got.G < 80 || got.A < 240 {
				t.Fatalf("feImage pixel = %#v, want opaque orange from current document", got)
			}
		})
	}
}
