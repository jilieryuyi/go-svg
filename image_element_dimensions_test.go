package svg2image

import (
	"image"
	"math"
	"strings"
	"testing"
)


func TestDrawSVGImageZeroDimensionsSkipImageDecoding(t *testing.T) {
	for _, dimensions := range []struct {
		name, width, height string
	}{
		{name: "zero width", width: "0", height: "10"},
		{name: "zero height", width: "10", height: "0"},
		{name: "both zero", width: "0", height: "0"},
	} {
		t.Run(dimensions.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			budget := &temporarySurfaceBudget{}
			n := &svgNode{attrs: map[string]string{
				"href": "not-a-valid-data-uri",
				"width": dimensions.width,
				"height": dimensions.height,
			}}
			if err := drawSVGImage(dst, n, identity(), 1, budget); err != nil {
				t.Fatalf("zero-sized image should be ignored without decoding href: %v", err)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
			}
		})
	}
}

func TestDrawSVGImageRejectsNegativeDimensionsBeforeImageDecoding(t *testing.T) {
	for _, dimensions := range []struct {
		name, width, height string
	}{
		{name: "negative width", width: "-1", height: "10"},
		{name: "negative height", width: "10", height: "-1"},
	} {
		t.Run(dimensions.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			budget := &temporarySurfaceBudget{}
			n := &svgNode{attrs: map[string]string{
				"href": "not-a-valid-data-uri",
				"width": dimensions.width,
				"height": dimensions.height,
			}}
			err := drawSVGImage(dst, n, identity(), 1, budget)
			if err == nil || !strings.Contains(err.Error(), "negative SVG image dimensions") {
				t.Fatalf("error = %v, want negative dimensions error", err)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
			}
		})
	}
}


func TestDrawSVGImageRejectsNaNOpacityBeforeImageDecoding(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	budget := &temporarySurfaceBudget{}
	n := &svgNode{attrs: map[string]string{
		"href": "not-a-valid-data-uri",
		"width": "2",
		"height": "2",
	}}
	err := drawSVGImage(dst, n, identity(), math.NaN(), budget)
	if err == nil || !strings.Contains(err.Error(), "non-finite opacity") {
		t.Fatalf("error = %v, want non-finite opacity error", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
	}
}

func TestDrawSVGImageRejectsInfiniteOpacityBeforeImageDecoding(t *testing.T) {
	for _, opacity := range []float64{math.Inf(1), math.Inf(-1)} {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		budget := &temporarySurfaceBudget{}
		n := &svgNode{attrs: map[string]string{
			"href": "not-a-valid-data-uri",
			"width": "2",
			"height": "2",
		}}
		err := drawSVGImage(dst, n, identity(), opacity, budget)
		if err == nil || !strings.Contains(err.Error(), "non-finite opacity") {
			t.Errorf("opacity %v: error = %v, want non-finite opacity error", opacity, err)
		}
		if budget.usedPixels != 0 {
			t.Errorf("opacity %v: temporary pixel budget = %d, want 0", opacity, budget.usedPixels)
		}
	}
}
