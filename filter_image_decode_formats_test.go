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

func TestDecodeFilterImageDataURIAcceptsMIMEParameters(t *testing.T) {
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
