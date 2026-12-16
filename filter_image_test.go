package svg2image

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// Source: filter_image_cycle_test.go
func TestSVGFilterRejectsRecursiveFeImageFragment(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<filter id="recursive" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
				<feImage href="#recursive" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="red" filter="url(#recursive)"/>
	</svg>`

	_, err := Render([]byte(source), Options{Width: 8, Height: 8})
	if err == nil || !strings.Contains(err.Error(), "cyclic SVG feImage reference") {
		t.Fatalf("Render() error = %v, want cyclic feImage reference error", err)
	}
}

func TestSVGFilterRejectsMixedFeImageUseReferenceCycle(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<g id="fragment">
				<use href="#bridge"/>
			</g>
			<g id="bridge">
				<feImage href="#fragment" x="0" y="0" width="8" height="8"/>
			</g>
			<filter id="mixed-cycle" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
				<feImage href="#fragment" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="red" filter="url(#mixed-cycle)"/>
	</svg>`

	_, err := Render([]byte(source), Options{Width: 8, Height: 8})
	if err == nil || !strings.Contains(err.Error(), "cyclic SVG feImage reference") {
		t.Fatalf("Render() error = %v, want mixed feImage/use cycle error", err)
	}
}

// Source: filter_image_decode_formats_test.go
func TestSVGFilterDataURIReleasesDecodedPixelsWhenOutputAllocationFails(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	filter := &svgNode{name: "filter", children: []*svgNode{{
		name: "feImage",
		attrs: map[string]string{"href": uri},
	}}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{"f": filter}
	initialPixels := maxTemporarySurfacePixels - 10
	budget := &temporarySurfaceBudget{usedPixels: initialPixels}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, nil, budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("applySVGFilter() error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != initialPixels {
		t.Fatalf("reserved pixels after failed feImage output allocation = %d, want %d", budget.usedPixels, initialPixels)
	}
}

func TestDecodeFilterImageDataURISupportedFormatsReleasePixelBudget(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(40 + x*50), G: uint8(30 + y*80), B: 120, A: 255})
		}
	}

	encoders := []struct {
		name string
		mime string
		encode func(*bytes.Buffer) error
	}{
		{name: "png", mime: "image/png", encode: func(out *bytes.Buffer) error { return png.Encode(out, source) }},
		{name: "jpeg", mime: "image/jpeg", encode: func(out *bytes.Buffer) error { return jpeg.Encode(out, source, nil) }},
		{name: "gif", mime: "image/gif", encode: func(out *bytes.Buffer) error { return gif.Encode(out, source, nil) }},
	}

	for _, tc := range encoders {
		t.Run(tc.name, func(t *testing.T) {
			var encoded bytes.Buffer
			if err := tc.encode(&encoded); err != nil {
				t.Fatal(err)
			}
			uri := "data:" + tc.mime + ";base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
			budget := &temporarySurfaceBudget{}
			decoded, release, err := decodeFilterImageDataURI(uri, budget)
			if err != nil {
				t.Fatalf("decodeFilterImageDataURI() error = %v", err)
			}
			if decoded == nil || decoded.Bounds().Dx() != 3 || decoded.Bounds().Dy() != 2 {
				t.Fatalf("decoded image bounds = %v, want 3x2", decoded.Bounds())
			}
			if release == nil {
				t.Fatal("successful decode returned no release callback")
			}
			if budget.usedPixels != 6 {
				t.Fatalf("reserved pixels = %d, want 6", budget.usedPixels)
			}
			release()
			if budget.usedPixels != 0 {
				t.Fatalf("pixels after release = %d, want 0", budget.usedPixels)
			}
		})
	}
}

func TestDecodeFilterImageDataURIAcceptsMIMEParameters(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
	for _, mediaType := range []string{"image/png;charset=utf-8", "image/png; name=test"} {
		t.Run(strings.ReplaceAll(mediaType, "/", "_"), func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeFilterImageDataURI("data:"+mediaType+";base64,"+payload, budget)
			if err != nil {
				t.Fatalf("decode valid MIME parameter %q: %v", mediaType, err)
			}
			if img == nil || release == nil || budget.usedPixels != 1 {
				t.Fatalf("decoded image=%T release=%v pixels=%d", img, release != nil, budget.usedPixels)
			}
			release()
			if budget.usedPixels != 0 {
				t.Fatalf("pixels after release = %d, want 0", budget.usedPixels)
			}
		})
	}
}

func TestDecodeFilterImageDataURIRejectsMalformedMIMEParameters(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI("data:image/png;broken;base64,AA==", budget)
	if err == nil {
		if release != nil {
			release()
		}
		t.Fatalf("accepted malformed MIME parameter (image %T)", img)
	}
	if img != nil || release != nil || budget.usedPixels != 0 {
		t.Fatalf("rejected URI retained image=%T release=%v pixels=%d", img, release != nil, budget.usedPixels)
	}
}

 
// TestDecodeFilterImageDataURIRejectsOversizedDimensions checks the header
// guard independently of compressed image size: a tiny PNG must not be fully
// decoded or reserve pixels when its declared dimensions exceed the limit.
func TestDecodeFilterImageDataURIRejectsOversizedDimensions(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	data := append([]byte(nil), encoded.Bytes()...)
	if len(data) < 33 {
		t.Fatalf("encoded PNG is unexpectedly short: %d bytes", len(data))
	}

	// Keep the PNG payload tiny while declaring an image just beyond the
	// decoder's 16-megapixel limit. Recompute the IHDR CRC so DecodeConfig
	// accepts the header and the resource-limit check is what rejects it.
	binary.BigEndian.PutUint32(data[16:20], 4097)
	binary.BigEndian.PutUint32(data[20:24], 4097)
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))

	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI(uri, budget)
	if err == nil {
		if release != nil {
			release()
		}
		t.Fatalf("accepted oversized image dimensions: image=%T", img)
	}
	if img != nil || release != nil {
		t.Fatalf("rejected image returned image=%T release=%v", img, release != nil)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("rejected image reserved %d pixels, want 0", budget.usedPixels)
	}
}

 
func TestDecodeFilterImageDataURIRejectsMismatchedMIMEWithoutReservingPixels(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 3))); err != nil {
		t.Fatal(err)
	}

	// A valid PNG payload declared as JPEG must be rejected based on the
	// decoded format, before the temporary-surface budget is reserved.
	uri := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI(uri, budget)
	if err == nil {
		if release != nil {
			release()
		}
		t.Fatalf("accepted PNG payload with JPEG MIME type (image %T)", img)
	}
	if img != nil || release != nil {
		t.Fatalf("rejected URI returned image=%T release=%v", img, release != nil)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("rejected URI reserved %d pixels, want 0", budget.usedPixels)
	}
}


func TestDecodeFilterImageDataURIReleasesPixelBudgetWhenDecodeFails(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 4, 3))); err != nil {
		t.Fatal(err)
	}
	data := append([]byte(nil), encoded.Bytes()...)

	// DecodeConfig reads the PNG header without decoding IDAT. Corrupt the
	// compressed image payload so the later full decode fails after reserve.
	for offset := 8; offset+12 <= len(data); {
		length := int(binary.BigEndian.Uint32(data[offset : offset+4]))
		chunkType := string(data[offset+4 : offset+8])
		if length < 0 || offset+12+length > len(data) {
			t.Fatalf("invalid generated PNG chunk %q length %d", chunkType, length)
		}
		if chunkType == "IDAT" {
			if length == 0 {
				t.Fatal("generated PNG has an empty IDAT chunk")
			}
			data[offset+8] ^= 0xff
			break
		}
		offset += 12 + length
	}
	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI(uri, budget)
	if err == nil {
		if release != nil {
			release()
		}
		t.Fatalf("decoded corrupted PNG successfully (image %T)", img)
	}
	if img != nil || release != nil {
		t.Fatalf("failed decode returned image=%T release=%v", img, release != nil)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed decode retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


// RFC 2397 permits both base64 and percent-encoded data payloads. feImage
// must accept the latter without weakening MIME, decoded-size, or pixel guards.
func TestDecodeFilterImageDataURIAcceptsPercentEncodedPNG(t *testing.T) {
	var encoded bytes.Buffer
	want := color.RGBA{R: 31, G: 127, B: 211, A: 255}
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	source.SetRGBA(0, 0, want)
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}

	var payload strings.Builder
	for _, value := range encoded.Bytes() {
		fmt.Fprintf(&payload, "%%%02X", value)
	}
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI("data:image/png,"+payload.String(), budget)
	if err != nil {
		t.Fatalf("decode percent-encoded PNG data URI: %v", err)
	}
	if release == nil {
		t.Fatal("expected decoded image pixel reservation release function")
	}
	if got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("decoded pixel = %#v, want %#v", got, want)
	}
	if budget.usedPixels != 1 {
		t.Fatalf("reserved pixels = %d, want 1", budget.usedPixels)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestDecodeFilterImageDataURIRejectsMalformedPercentEncoding(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI("data:image/png,%GG", budget)
	if err == nil {
		if release != nil {
			release()
		}
		t.Fatalf("accepted malformed percent-encoded data (image %T)", img)
	}
	if img != nil || release != nil || budget.usedPixels != 0 {
		t.Fatalf("rejected URI retained image=%T release=%v pixels=%d", img, release != nil, budget.usedPixels)
	}
}

// RFC 2397 data URI metadata is case-insensitive. Exercise the complete header,
// not only the data: scheme, so MIME and the ;base64 marker stay normalized.
func TestDecodeFilterImageDataURIAcceptsCaseInsensitiveHeader(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 1))); err != nil {
		t.Fatal(err)
	}
	payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
	for _, header := range []string{
		"data:image/png;base64,",
		"DATA:IMAGE/PNG;BASE64,",
		"DaTa:ImAgE/PnG;BaSe64,",
	} {
		t.Run(header, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeFilterImageDataURI(header+payload, budget)
			if err != nil {
				t.Fatalf("decode case-insensitive data URI header: %v", err)
			}
			if img == nil || release == nil {
				t.Fatalf("decoded image=%T release=%v, want image and release", img, release != nil)
			}
			if budget.usedPixels != 2 {
				t.Fatalf("reserved pixels = %d, want 2", budget.usedPixels)
			}
			release()
			if budget.usedPixels != 0 {
				t.Fatalf("pixels after release = %d, want 0", budget.usedPixels)
			}
		})
	}
}


func TestDecodeFilterImageDataURIRejectsNonCanonicalBase64(t *testing.T) {
	for _, tc := range []struct {
		name string
		payload string
	}{
		{name: "embedded line feed", payload: "AA==\n"},
		{name: "embedded carriage return", payload: "AA==\r"},
		{name: "non-zero trailing padding bits", payload: "AB=="},
		{name: "invalid padding position", payload: "AA=A"},
		{name: "data after padding", payload: "AA==AA"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeFilterImageDataURI("data:image/png;base64,"+tc.payload, budget)
			if err == nil {
				if release != nil { release() }
				t.Fatalf("accepted non-canonical base64 payload (image %T)", img)
			}
			if img != nil || release != nil || budget.usedPixels != 0 {
				t.Fatalf("rejected URI retained image=%T release=%v pixels=%d", img, release != nil, budget.usedPixels)
			}
		})
	}
}


// A literal plus is data in an RFC 2397 payload; it is not form-urlencoded space.
func TestDecodeFilterImageDataURIPreservesLiteralPlus(t *testing.T) {
	var encoded bytes.Buffer
	found := false
	for value := 0; value < 256 && !found; value++ {
		source := image.NewRGBA(image.Rect(0, 0, 1, 1))
		source.SetRGBA(0, 0, color.RGBA{R: uint8(value), G: 127, B: 211, A: 255})
		encoded.Reset()
		if err := png.Encode(&encoded, source); err != nil { t.Fatal(err) }
		found = bytes.Contains(encoded.Bytes(), []byte{'+'})
	}
	if !found { t.Fatal("could not construct PNG containing a literal plus byte") }
	var payload strings.Builder
	for _, value := range encoded.Bytes() {
		if value == '+' { payload.WriteByte('+') } else { fmt.Fprintf(&payload, "%%%02X", value) }
	}
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI("data:image/png,"+payload.String(), budget)
	if err != nil { t.Fatalf("decode percent-encoded PNG containing literal plus: %v", err) }
	if release == nil || img == nil { t.Fatalf("decoded image=%T release=%v, want image and release", img, release != nil) }
	release()
	if budget.usedPixels != 0 { t.Fatalf("temporary pixel budget after release = %d, want 0", budget.usedPixels) }
}


func TestDecodeFilterImageDataURIRejectsRFC2397DefaultTextMediaType(t *testing.T) {
	for _, uri := range []string{
		"data:,plain%20text",
		"data:text/plain;charset=US-ASCII,plain%20text",
	} {
		t.Run(uri, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeFilterImageDataURI(uri, budget)
			if err == nil {
				if release != nil { release() }
				t.Fatalf("accepted non-image default media type (image %T)", img)
			}
			if img != nil || release != nil || budget.usedPixels != 0 {
				t.Fatalf("rejected URI retained image=%T release=%v pixels=%d", img, release != nil, budget.usedPixels)
			}
		})
	}
}

func TestDecodeFilterImageDataURIAcceptsMIMEParameterHeaderVariants(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
	for _, header := range []string{
		"data:image/png;name=fixture;base64,",
		"data:IMAGE/PNG;charset=utf-8;BASE64,",
	} {
		t.Run(header, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeFilterImageDataURI(header+payload, budget)
			if err != nil {
				t.Fatalf("decode MIME parameterized data URI: %v", err)
			}
			if img == nil || release == nil || budget.usedPixels != 1 {
				t.Fatalf("decoded image=%T release=%v pixels=%d", img, release != nil, budget.usedPixels)
			}
			release()
			if budget.usedPixels != 0 {
				t.Fatalf("pixels after release = %d, want 0", budget.usedPixels)
			}
		})
	}
}


func TestSVGSameDocumentFragmentIDDecodesPercentEncodedIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		name, href, want string
		ok bool
	}{
		{name: "plain ASCII", href: "#shape", want: "shape", ok: true},
		{name: "encoded punctuation", href: "#shape%2Done", want: "shape-one", ok: true},
		{name: "encoded UTF-8", href: "#%E2%9C%93", want: "✓", ok: true},
		{name: "plus remains literal", href: "#a+b", want: "a+b", ok: true},
		{name: "empty fragment", href: "#", ok: false},
		{name: "malformed escape", href: "#bad%GG", ok: false},
		{name: "not fragment-only", href: "other.svg#shape", ok: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := svgSameDocumentFragmentID(tc.href)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("svgSameDocumentFragmentID(%q) = (%q, %v), want (%q, %v)", tc.href, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestFilterImageHrefUsesHrefPresenceForXLinkPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name string
		attrs map[string]string
		want string
	}{
		{name: "modern href", attrs: map[string]string{"href": "#modern", "xlink:href": "#legacy"}, want: "#modern"},
		{name: "legacy fallback", attrs: map[string]string{"xlink:href": "#legacy"}, want: "#legacy"},
		{name: "explicit empty modern href", attrs: map[string]string{"href": "", "xlink:href": "#legacy"}, want: ""},
		{name: "trim modern href", attrs: map[string]string{"href": "  #modern  ", "xlink:href": "#legacy"}, want: "#modern"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterImageHref(tc.attrs); got != tc.want {
				t.Fatalf("filterImageHref() = %q, want %q", got, tc.want)
			}
		})
	}
}

// Source: filter_image_fragment_region_test.go
func TestSVGFilterFeImageFragmentClipsToPrimitiveRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<rect id="source" x="0" y="0" width="8" height="8" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#source" x="0" y="0" width="2" height="2" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("pixel inside feImage primitive region = %#v, want opaque red", got)
	}
	if got := color.RGBAModel.Convert(img.At(5, 5)).(color.RGBA); got.A != 0 {
		t.Fatalf("pixel outside feImage primitive region = %#v, want transparent", got)
	}
}

// Source: filter_image_fragment_test.go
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

// Source: filter_image_test.go
func TestDrawFilterRasterPreserveAspectRatioModes(t *testing.T) {
	src := image.NewRGBA(image.Rect(5, 7, 7, 8))
	src.Set(5, 7, color.RGBA{R: 255, A: 255})
	src.Set(6, 7, color.RGBA{B: 255, A: 255})

	tests := []struct {
		name       string
		preserve   string
		redPoint   image.Point
		bluePoint  image.Point
		emptyPoint image.Point
	}{
		{
			name:       "none stretches independently",
			preserve:   "none",
			redPoint:   image.Pt(10, 20),
			bluePoint:  image.Pt(13, 23),
			emptyPoint: image.Pt(-1, -1),
		},
		{
			name:       "default meet centers content",
			preserve:   "",
			redPoint:   image.Pt(10, 21),
			bluePoint:  image.Pt(13, 22),
			emptyPoint: image.Pt(10, 20),
		},
		{
			name:       "slice crops centered content",
			preserve:   "xMidYMid slice",
			redPoint:   image.Pt(10, 21),
			bluePoint:  image.Pt(13, 22),
			emptyPoint: image.Pt(-1, -1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(10, 20, 14, 24))
			// A reused destination must not leak old pixels into letterboxed
			// areas that the raster image does not cover.
			for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
				for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
					dst.Set(x, y, color.RGBA{R: 17, G: 23, B: 31, A: 255})
				}
			}
			if err := drawFilterRaster(dst, src, dst.Bounds(), tt.preserve); err != nil {
				t.Fatal(err)
			}

			if tt.redPoint.In(dst.Bounds()) {
				if got := dst.RGBAAt(tt.redPoint.X, tt.redPoint.Y); got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
					t.Fatalf("red sample at %v = %#v", tt.redPoint, got)
				}
			}
			if tt.bluePoint.In(dst.Bounds()) {
				if got := dst.RGBAAt(tt.bluePoint.X, tt.bluePoint.Y); got.R != 0 || got.G != 0 || got.B != 255 || got.A != 255 {
					t.Fatalf("blue sample at %v = %#v", tt.bluePoint, got)
				}
			}
			if tt.emptyPoint.In(dst.Bounds()) {
				if got := dst.RGBAAt(tt.emptyPoint.X, tt.emptyPoint.Y); got.A != 0 {
					t.Fatalf("letterbox sample at %v = %#v, want transparent", tt.emptyPoint, got)
				}
			}
		})
	}
}

func TestDrawFilterRasterRejectsInvalidPreserveAspectRatioWithoutMutatingDestination(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))

	for _, value := range []string{"xBogusYMid meet", "xMidYMid stretch", "defer"} {
		t.Run(value, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
			for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
				for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
					dst.Set(x, y, color.RGBA{R: 17, G: 23, B: 31, A: 255})
				}
			}
			before := append([]byte(nil), dst.Pix...)
			if err := drawFilterRaster(dst, src, dst.Bounds(), value); err == nil {
				t.Fatalf("drawFilterRaster(%q) succeeded, want validation error", value)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatalf("drawFilterRaster(%q) mutated destination on validation error", value)
			}
		})
	}
}

func TestDrawFilterRasterOnlyReplacesPrimitiveRegion(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Set(0, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			dst.Set(x, y, color.RGBA{R: 17, G: 23, B: 31, A: 255})
		}
	}

	region := image.Rect(1, 1, 3, 3)
	if err := drawFilterRaster(dst, src, region, "none"); err != nil {
		t.Fatal(err)
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			got := dst.RGBAAt(x, y)
			if image.Pt(x, y).In(region) {
				if got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
					t.Fatalf("pixel inside primitive region at (%d,%d) = %#v, want opaque white", x, y, got)
				}
			} else if got != (color.RGBA{R: 17, G: 23, B: 31, A: 255}) {
				t.Fatalf("pixel outside primitive region at (%d,%d) = %#v, want unchanged sentinel", x, y, got)
			}
		}
	}
}

func TestDrawFilterRasterPreservesAliasedSource(t *testing.T) {
	surface := image.NewRGBA(image.Rect(0, 0, 2, 2))
	want := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255},
		{B: 255, A: 255}, {R: 255, G: 255, A: 255},
	}
	for i, c := range want {
		x, y := i%2, i/2
		surface.SetRGBA(x, y, c)
	}

	if err := drawFilterRaster(surface, surface, surface.Bounds(), "none"); err != nil {
		t.Fatal(err)
	}
	for i, expected := range want {
		x, y := i%2, i/2
		if got := surface.RGBAAt(x, y); got != expected {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", x, y, got, expected)
		}
	}
}

func TestDrawFilterRasterPreservesOverlappingSubImageSource(t *testing.T) {
	surface := image.NewRGBA(image.Rect(0, 0, 4, 2))
	source := surface.SubImage(image.Rect(0, 0, 2, 2)).(*image.RGBA)
	want := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255},
		{B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255},
	}
	for i, c := range want {
		source.SetRGBA(i%2, i/2, c)
	}

	if source == surface {
		t.Fatal("fixture must use distinct RGBA views")
	}
	if err := drawFilterRaster(surface, source, surface.Bounds(), "none"); err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			expected := want[y*2+x/2]
			if got := surface.RGBAAt(x, y); got != expected {
				t.Errorf("pixel (%d,%d) = %#v, want %#v", x, y, got, expected)
			}
		}
	}
}


func TestDrawFilterRasterValidatesPreserveAspectRatioForEmptyInputs(t *testing.T) {
	invalid := "xBogusYMid meet"
	tests := []struct {
		name   string
		dst    *image.RGBA
		src    image.Image
		region image.Rectangle
	}{
		{
			name:   "empty destination region",
			dst:    image.NewRGBA(image.Rect(0, 0, 2, 2)),
			src:    image.NewRGBA(image.Rect(0, 0, 1, 1)),
			region: image.Rect(3, 3, 4, 4),
		},
		{
			name:   "empty source bounds",
			dst:    image.NewRGBA(image.Rect(0, 0, 2, 2)),
			src:    image.NewRGBA(image.Rectangle{}),
			region: image.Rect(0, 0, 2, 2),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := drawFilterRaster(tc.dst, tc.src, tc.region, invalid); err == nil {
				t.Fatalf("drawFilterRaster with %s accepted invalid preserveAspectRatio %q", tc.name, invalid)
			}
		})
	}
}


func TestDrawFilterRasterNoneIgnoresMeetOrSlice(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			src.Set(x, y, color.RGBA{R: 240, G: 20, B: 30, A: 255})
		}
	}
	render := func(value string) *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if err := drawFilterRaster(dst, src, dst.Bounds(), value); err != nil {
			t.Fatalf("drawFilterRaster(%q) error = %v", value, err)
		}
		return dst
	}
	want := render("none")
	for _, value := range []string{"none meet", "none slice"} {
		if got := render(value); !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("feImage preserveAspectRatio=%q differs from none", value)
		}
	}
}


func TestDrawFilterRasterIgnoresLegacyDeferPrefix(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	src.Set(1, 0, color.RGBA{B: 255, A: 255})
	render := func(value string) *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		if err := drawFilterRaster(dst, src, dst.Bounds(), value); err != nil {
			t.Fatalf("drawFilterRaster(%q) error = %v", value, err)
		}
		return dst
	}
	want := render("xMidYMid meet")
	got := render("defer xMidYMid meet")
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("feImage defer prefix must not alter raster fitting")
	}
}

// SVG data URI schemes are case-insensitive. Keep feImage execution aligned
// with validation so an uppercase DATA: scheme is decoded as an image rather
// than misclassified as a same-document fragment.
func TestSVGFilterFeImageAcceptsCaseInsensitiveDataScheme(t *testing.T) {
	uri := embeddedPNG(t)
	for _, scheme := range []string{"data:", "DATA:", "DaTa:"} {
		t.Run(scheme, func(t *testing.T) {
			imageURI := scheme + strings.TrimPrefix(uri, "data:")
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs><filter id="f"><feImage href="` + imageURI + `" x="0" y="0" width="2" height="2" preserveAspectRatio="none"/></filter></defs>
				<rect width="2" height="2" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 2, 2
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
			if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
				t.Fatalf("feImage pixel = %#v, want opaque embedded red", got)
			}
		})
	}
}

// Source: filter_image_validation_test.go
func TestSVGFilterValidatesFeImagePreserveAspectRatioForEmptyRegion(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"width":       "0",
			"height":      "0",
		},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{
				"href":                "#paint",
				"preserveAspectRatio": "xMidYMid stretch",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2"},
	}
	paint := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "1", "height": "1"},
	}
	ids := map[string]*svgNode{"filter": filter, "paint": paint}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil, ids,
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err == nil || !strings.Contains(err.Error(), "unsupported preserveAspectRatio mode") {
		t.Fatalf("applySVGFilter() error = %v, want preserveAspectRatio validation error", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget = %d, want 0 after validation failure", budget.usedPixels)
	}
}


func TestSVGFilterRejectsCorruptFeImagePayloadForEmptyRegion(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	data := append([]byte(nil), encoded.Bytes()...)
	idat := bytes.Index(data, []byte("IDAT"))
	if idat < 0 || idat+4 >= len(data) {
		t.Fatal("generated PNG has no image data")
	}
	data[idat+4] ^= 0xff
	uri := "DATA:image/png;base64," + base64.StdEncoding.EncodeToString(data)

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"width":       "0",
			"height":      "0",
		},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{"href": uri},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2"},
	}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err == nil {
		t.Fatal("expected corrupt feImage payload to fail validation for an empty filter region")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget = %d, want 0 after failed validation", budget.usedPixels)
	}
}


func TestFeImageDataURIAcceptsMIMEParametersBeforeBase64Marker(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 1))); err != nil {
		t.Fatal(err)
	}
	payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
	for _, header := range []string{
		"data:image/png;name=sample.png;base64,",
		"DATA:IMAGE/PNG;NAME=sample.PNG;BASE64,",
	} {
		t.Run(header, func(t *testing.T) {
			uri := header + payload
			if err := validateFilterImageDataURI(uri); err != nil {
				t.Fatalf("valid MIME parameter was rejected: %v", err)
			}
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeFilterImageDataURI(uri, budget)
			if err != nil {
				t.Fatalf("decode feImage with MIME parameter: %v", err)
			}
			if img == nil || release == nil {
				t.Fatalf("decoded image=%T release=%v, want image and release", img, release != nil)
			}
			release()
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget after release = %d, want 0", budget.usedPixels)
			}
		})
	}
}
