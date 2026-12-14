package svg2image

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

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

func TestDecodeFilterImageDataURIRejectsMIMEParameters(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
	for _, mime := range []string{"image/png;charset=utf-8", "IMAGE/PNG", "image/png; name=test"} {
		t.Run(strings.ReplaceAll(mime, "/", "_"), func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeFilterImageDataURI("data:"+mime+";base64,"+payload, budget)
			if err == nil {
				if release != nil {
					release()
				}
				t.Fatalf("accepted unsupported MIME declaration %q (image %T)", mime, img)
			}
			if img != nil || release != nil || budget.usedPixels != 0 {
				t.Fatalf("rejected URI retained image=%T release=%v pixels=%d", img, release != nil, budget.usedPixels)
			}
		})
	}
}
