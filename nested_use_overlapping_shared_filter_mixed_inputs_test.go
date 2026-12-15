package svg2image

import (
	"image/color"
	"testing"
)

func TestOverlappingNestedUseInstancesKeepMixedFilterInputsLocal(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<filter id="shared-mixed-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
				<feMorphology in="SourceAlpha" operator="dilate" radius="1 0" result="expanded-alpha"/>
				<feComposite in="SourceGraphic" in2="expanded-alpha" operator="in"/>
			</filter>
			<g id="filtered-shape">
				<rect width="1" height="2" filter="url(#shared-mixed-inputs)"/>
			</g>
			<g id="nested-instance"><use href="#filtered-shape"/></g>
		</defs>
		<use href="#nested-instance" x="4" y="3" fill="red" opacity="0.5"/>
		<use href="#nested-instance" x="4" y="3" fill="blue" opacity="0.5"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The filter combines each instance's SourceGraphic with its own
	// morphology-derived SourceAlpha. The overlapping result must therefore
	// retain the normal blue-over-red composition without cross-instance RGB
	// or alpha contamination.
	got := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if got.A < 185 || got.A > 198 || got.R < 75 || got.R > 95 ||
		got.G > 20 || got.B < 155 || got.B > 180 {
		t.Fatalf("mixed-input overlap pixel = %#v, want near (85,0,170,191)", got)
	}

	// The alpha dilation expands the output by one pixel on each horizontal
	// side, while the source color remains that of each individual instance.
	for _, point := range [][2]int{{3, 3}, {5, 3}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A < 185 || pixel.A > 198 ||
			pixel.R < 75 || pixel.R > 95 || pixel.G > 20 ||
			pixel.B < 155 || pixel.B > 180 {
			t.Errorf("expanded mixed-input pixel %v = %#v, want same overlap blend", point, pixel)
		}
	}
	for _, point := range [][2]int{{2, 3}, {6, 3}, {4, 6}, {10, 3}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("mixed-input output outside expected region at %v = %#v, want transparent", point, pixel)
		}
	}
}
