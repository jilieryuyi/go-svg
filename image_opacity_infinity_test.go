package svg2image

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
)

func TestDrawSVGImageClampsInfiniteOpacity(t *testing.T) {
	var encoded bytes.Buffer
	source := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	source.SetNRGBA(0, 0, color.NRGBA{R: 220, G: 30, B: 40, A: 255})
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}

	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	tests := []struct {
		name    string
		opacity float64
		want    color.NRGBA
	}{
		{
			name:    "positive infinity clamps to opaque",
			opacity: math.Inf(1),
			want:    color.NRGBA{R: 220, G: 30, B: 40, A: 255},
		},
		{
			name:    "negative infinity clamps to transparent",
			opacity: math.Inf(-1),
			want:    color.NRGBA{B: 180, A: 255},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst.SetNRGBA(0, 0, color.NRGBA{B: 180, A: 255})
			node := &svgNode{attrs: map[string]string{
				"href": uri, "width": "1", "height": "1",
			}}
			if err := drawSVGImage(dst, node, identity(), tt.opacity, &temporarySurfaceBudget{}); err != nil {
				t.Fatalf("drawSVGImage: %v", err)
			}
			got := color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
			if got != tt.want {
				t.Errorf("pixel = %#v, want %#v", got, tt.want)
			}
		})
	}
}
