package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func renderVectorEffectTest(t *testing.T, source string) *image.RGBA {
	t.Helper()
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 40
	img, err := Render([]byte(source), opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return img
}

func alphaAt(img image.Image, x, y int) uint8 {
	return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A
}

func TestNonScalingStrokeDashPatternUsesTransformedPathLength(t *testing.T) {
	img := renderVectorEffectTest(t, `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
		<path d="M2 10 L12 10" transform="scale(2,3)" fill="none" stroke="black"
			stroke-width="2" stroke-dasharray="2 2" vector-effect="non-scaling-stroke"/>
	</svg>`)

	if got := alphaAt(img, 5, 30); got < 200 {
		t.Fatalf("first dash alpha = %d, want >=200", got)
	}
	if got := alphaAt(img, 7, 30); got != 0 {
		t.Fatalf("dash gap alpha = %d, want 0", got)
	}
	if got := alphaAt(img, 9, 30); got < 200 {
		t.Fatalf("second dash alpha = %d, want >=200", got)
	}
}

func TestNonScalingStrokeSquareCapUsesHostCoordinateWidth(t *testing.T) {
	img := renderVectorEffectTest(t, `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
		<path d="M4 4 L10 4" transform="scale(2,3)" fill="none" stroke="black"
			stroke-width="2" stroke-linecap="square" vector-effect="non-scaling-stroke"/>
		<path d="M4 8 L10 8" transform="scale(2,3)" fill="none" stroke="black"
			stroke-width="2" stroke-linecap="square"/>
	</svg>`)

	if got := alphaAt(img, 6, 12); got != 0 {
		t.Fatalf("non-scaling square cap extended too far: alpha = %d, want 0", got)
	}
	if got := alphaAt(img, 6, 24); got < 200 {
		t.Fatalf("ordinary square cap alpha = %d, want >=200", got)
	}
}
