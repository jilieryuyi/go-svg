package svg2image

import (
	"image"
	"testing"
)

func TestParseDisplacementMapRejectsInvalidScaleAndSelectors(t *testing.T) {
	tests := []struct {
		name  string
		attrs map[string]string
	}{
		{name: "scale nan", attrs: map[string]string{"scale": "NaN"}},
		{name: "scale infinity", attrs: map[string]string{"scale": "Infinity"}},
		{name: "scale overflow", attrs: map[string]string{"scale": "1e9999"}},
		{name: "scale with unit", attrs: map[string]string{"scale": "2px"}},
		{name: "invalid x selector", attrs: map[string]string{"xChannelSelector": "L"}},
		{name: "invalid y selector", attrs: map[string]string{"yChannelSelector": "luminance"}},
		{name: "lowercase x selector", attrs: map[string]string{"xChannelSelector": "r"}},
		{name: "lowercase y selector", attrs: map[string]string{"yChannelSelector": "a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feDisplacementMap", attrs: tc.attrs}
			if _, _, _, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10)); err == nil {
				t.Fatalf("parseDisplacementMap(attrs=%v) accepted invalid values", tc.attrs)
			}
		})
	}
}

func TestParseDisplacementMapAcceptsAllChannelSelectors(t *testing.T) {
	for selector, want := range map[string]int{"R": 0, "G": 1, "B": 2, "A": 3} {
		t.Run(selector, func(t *testing.T) {
			node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{
				"scale": "2.5", "xChannelSelector": selector, "yChannelSelector": selector,
			}}
			scale, x, y, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10))
			if err != nil {
				t.Fatalf("parseDisplacementMap() error = %v", err)
			}
			if scale != 2.5 || x != want || y != want {
				t.Fatalf("parsed values = (%v, %d, %d), want (2.5, %d, %d)", scale, x, y, want, want)
			}
		})
	}
}

func TestParseDisplacementMapRejectsScaleBeyondViewportLimit(t *testing.T) {
	node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "41"}}
	if _, _, _, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10)); err == nil {
		t.Fatal("parseDisplacementMap() accepted scale beyond viewport limit")
	}
}
