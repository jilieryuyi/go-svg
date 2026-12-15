package svg2image

import (
	"image/color"
	"testing"
)

func TestUseContextFillPatternOpacityAppliesOncePerInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0"
				width="2" height="4" opacity="0.5">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<g id="shape"><rect width="4" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" x="0" fill="url(#paint)"/>
		<use href="#shape" x="6" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{1, 2}, {3, 2}, {7, 2}, {9, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 {
			t.Errorf("Pattern instance pixel (%d,%d) = %#v, want red", point[0], point[1], got)
		}
		if got.A < 124 || got.A > 132 {
			t.Errorf("Pattern opacity should be applied once at (%d,%d), got alpha %d", point[0], point[1], got.A)
		}
	}
	for _, point := range [][2]int{{4, 2}, {5, 2}, {10, 2}, {11, 2}, {15, 2}} {
		if got := img.RGBAAt(point[0], point[1]); got.A != 0 {
			t.Errorf("Pattern instance leaked into gap at (%d,%d): %#v", point[0], point[1], got)
		}
	}
}

func TestUseContextStrokePatternInstancesKeepIndependentBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="7">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<g id="shape"><rect x="0" y="1" width="8" height="2" fill="none" stroke="context-stroke" stroke-width="2"/></g>
			<g id="small-shape"><rect x="0" y="1" width="4" height="2" fill="none" stroke="context-stroke" stroke-width="2"/></g>
		</defs>
		<use href="#shape" x="0" stroke="url(#paint)"/>
		<use href="#small-shape" x="10" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 7})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, region := range []struct {
		name string
		minX int
		maxX int
	}{{"first instance", 0, 8}, {"second instance", 10, 14}} {
		blue := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := region.minX; x < region.maxX; x++ {
				got := img.RGBAAt(x, y)
				if got.B > 220 && got.R < 40 && got.A > 180 {
					blue++
				}
			}
		}
		if blue == 0 {
			t.Errorf("%s received no Pattern context-stroke paint", region.name)
		}
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 8; x < 10; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("Pattern paint leaked between instances at (%d,%d): %#v", x, y, got)
			}
		}
	}
}
