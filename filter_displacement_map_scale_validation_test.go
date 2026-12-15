package svg2image

import (
	"image"
	"testing"
)

func TestParseDisplacementMapScaleViewportBoundary(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	for _, scale := range []string{"12", "-12"} {
		t.Run("accepted "+scale, func(t *testing.T) {
			node := &svgNode{attrs: map[string]string{"scale": scale}}
			if got, _, _, err := parseDisplacementMap(node, bounds); err != nil || got == 0 {
				t.Fatalf("parseDisplacementMap(scale=%q) = %v, error %v; want accepted nonzero scale", scale, got, err)
			}
		})
	}

	for _, scale := range []string{"12.0001", "-12.0001", "NaN", "+Inf", "-Inf"} {
		t.Run("rejected "+scale, func(t *testing.T) {
			node := &svgNode{attrs: map[string]string{"scale": scale}}
			if _, _, _, err := parseDisplacementMap(node, bounds); err == nil {
				t.Fatalf("parseDisplacementMap(scale=%q) unexpectedly succeeded", scale)
			}
		})
	}
}

func TestParseDisplacementMapDefaultsAndSelectorValidation(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 3)
	node := &svgNode{attrs: map[string]string{}}
	scale, x, y, err := parseDisplacementMap(node, bounds)
	if err != nil || scale != 0 || x != 3 || y != 3 {
		t.Fatalf("default displacement map = scale %v, selectors %d/%d, error %v; want 0/A/A", scale, x, y, err)
	}

	for _, key := range []string{"xChannelSelector", "yChannelSelector"} {
		node := &svgNode{attrs: map[string]string{key: "Q"}}
		if _, _, _, err := parseDisplacementMap(node, bounds); err == nil {
			t.Fatalf("invalid %s unexpectedly succeeded", key)
		}
	}
}
