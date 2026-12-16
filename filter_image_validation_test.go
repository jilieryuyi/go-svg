package svg2image

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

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
