package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionUsesNamedResultSubregion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	named := map[string]image.Rectangle{
		"small": image.Rect(12, 14, 32, 34),
	}
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in": "small"}}
	got := filterPrimitiveInputRegion(primitive, image.Rect(1, 2, 3, 4), filterRegion, named)
	want := image.Rect(12, 14, 32, 34)
	if got != want {
		t.Fatalf("input subregion = %v, want %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionUnionsTwoNamedInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	named := map[string]image.Rectangle{
		"left":  image.Rect(10, 12, 30, 32),
		"right": image.Rect(40, 20, 60, 45),
	}
	primitive := &svgNode{
		name: "feBlend",
		attrs: map[string]string{"in": "left", "in2": "right"},
	}
	got := filterPrimitiveInputRegion(primitive, image.Rect(1, 2, 3, 4), filterRegion, named)
	want := image.Rect(10, 12, 60, 45)
	if got != want {
		t.Fatalf("union input subregion = %v, want %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionStandardInputUsesFilterRegion(t *testing.T) {
	filterRegion := image.Rect(3, 4, 93, 74)
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in": "SourceAlpha"}}
	got := filterPrimitiveInputRegion(primitive, image.Rect(20, 20, 30, 30), filterRegion, nil)
	if got != filterRegion {
		t.Fatalf("standard input subregion = %v, want %v", got, filterRegion)
	}
}

func TestFilterPrimitiveInputRegionFeTileUsesFilterRegion(t *testing.T) {
	filterRegion := image.Rect(3, 4, 93, 74)
	primitive := &svgNode{name: "feTile", attrs: map[string]string{"in": "small"}}
	got := filterPrimitiveInputRegion(primitive, image.Rect(20, 20, 30, 30), filterRegion, map[string]image.Rectangle{
		"small": image.Rect(20, 20, 30, 30),
	})
	if got != filterRegion {
		t.Fatalf("feTile default subregion = %v, want %v", got, filterRegion)
	}
}

func TestFilterPrimitiveInputRegionInputIndependentUsesFilterRegion(t *testing.T) {
	filterRegion := image.Rect(3, 4, 93, 74)
	primitive := &svgNode{name: "feFlood"}
	got := filterPrimitiveInputRegion(primitive, image.Rect(20, 20, 30, 30), filterRegion, nil)
	if got != filterRegion {
		t.Fatalf("input-independent subregion = %v, want %v", got, filterRegion)
	}
}

func TestFilterPrimitiveInputRegionFeMergeIncludesImplicitCurrentInput(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	current := image.Rect(10, 10, 25, 25)
	named := map[string]image.Rectangle{"other": image.Rect(40, 30, 60, 50)}
	primitive := &svgNode{
		name: "feMerge",
		children: []*svgNode{
			{name: "feMergeNode"},
			{name: "feMergeNode", attrs: map[string]string{"in": "other"}},
		},
	}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(10, 10, 60, 50)
	if got != want {
		t.Fatalf("feMerge input union = %v, want %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionUnionsImplicitCurrentAndNamedSecondInput(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	current := image.Rect(8, 12, 28, 32)
	named := map[string]image.Rectangle{
		"second": image.Rect(42, 18, 62, 48),
	}
	for _, name := range []string{"feBlend", "feComposite", "feDisplacementMap"} {
		t.Run(name, func(t *testing.T) {
			primitive := &svgNode{name: name, attrs: map[string]string{"in2": "second"}}
			got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
			want := image.Rect(8, 12, 62, 48)
			if got != want {
				t.Fatalf("input subregion = %v, want union %v", got, want)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionClipsImplicitAndNamedUnionToFilter(t *testing.T) {
	filterRegion := image.Rect(20, 10, 70, 60)
	current := image.Rect(5, 15, 35, 40)
	named := map[string]image.Rectangle{"second": image.Rect(60, 45, 90, 75)}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in2": "second"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(20, 15, 70, 60)
	if got != want {
		t.Fatalf("clipped input subregion = %v, want %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionIgnoresIn2ForSingleInputPrimitive(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	current := image.Rect(10, 12, 30, 32)
	named := map[string]image.Rectangle{"unrelated": image.Rect(60, 40, 90, 70)}
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in2": "unrelated"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	if got != current {
		t.Fatalf("single-input primitive subregion = %v, want current input %v", got, current)
	}
}

func TestFilterPrimitiveInputRegionStandardInputsForceFullFilterRegion(t *testing.T) {
 filterRegion := image.Rect(7, 9, 107, 89)
 current := image.Rect(12, 14, 22, 24)
 named := map[string]image.Rectangle{"small": image.Rect(40, 30, 50, 40)}
 for _, standard := range []string{"SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint"} {
  t.Run(standard, func(t *testing.T) {
   primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in": standard, "in2": "small"}}
   got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
   if got != filterRegion {
    t.Fatalf("standard input union = %v, want full filter region %v", got, filterRegion)
   }
  })
 }
}
