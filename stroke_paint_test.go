package svg2image

import (
	"image/color"
	"testing"
)

func TestGradientStrokeOnPrimitiveAndPath(t *testing.T) {
	tests := []struct {
		name string
		body string
		leftX, rightX int
		y int
	}{
		{
			name: "rectangle",
			body: `<rect x="10" y="10" width="80" height="30" fill="none" stroke="url(#paint)" stroke-width="8"/>`,
			leftX: 15, rightX: 85, y: 10,
		},
		{
			name: "path",
			body: `<path d="M 10 25 L 90 25" fill="none" style="stroke: url(#paint); stroke-width: 8"/>`,
			leftX: 15, rightX: 85, y: 25,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50" viewBox="0 0 100 50">
				<defs><linearGradient id="paint" gradientUnits="userSpaceOnUse" x1="10" y1="0" x2="90" y2="0">
					<stop offset="0%" stop-color="#ff0000"/>
					<stop offset="100%" stop-color="#0000ff"/>
				</linearGradient></defs>` + tt.body + `</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 100, 50
			img, err := Render(svg, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			left := color.NRGBAModel.Convert(img.At(tt.leftX, tt.y)).(color.NRGBA)
			right := color.NRGBAModel.Convert(img.At(tt.rightX, tt.y)).(color.NRGBA)
			if left.A == 0 || left.R <= left.B {
				t.Errorf("left stroke should be red-dominant, got %#v", left)
			}
			if right.A == 0 || right.B <= right.R {
				t.Errorf("right stroke should be blue-dominant, got %#v", right)
			}
		})
	}
}


func TestGradientStrokeInheritedFromGroupAndOpacity(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50" viewBox="0 0 100 50">
		<defs><linearGradient id="paint" gradientUnits="userSpaceOnUse" x1="10" y1="0" x2="90" y2="0">
			<stop offset="0%" stop-color="#ff0000"/>
			<stop offset="100%" stop-color="#0000ff"/>
		</linearGradient></defs>
		<g stroke="url(#paint)" stroke-width="8" stroke-opacity="0.5">
			<path d="M 10 25 L 90 25" fill="none"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 50
	img, err := Render(svg, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(15, 25)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(85, 25)).(color.NRGBA)
	if left.A < 120 || left.A > 136 || left.R <= left.B {
		t.Errorf("inherited left stroke should be half-alpha red, got %#v", left)
	}
	if right.A < 120 || right.A > 136 || right.B <= right.R {
		t.Errorf("inherited right stroke should be half-alpha blue, got %#v", right)
	}
}
