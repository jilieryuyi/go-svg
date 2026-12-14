package svg2image

import (
	"image/color"
	"testing"
)

func TestUserSpaceMaskPercentagesUseCurrentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="50%" y="25%" width="20" height="20">
				<rect x="45" y="15" width="20" height="20" fill="white"/>
			</mask>
		</defs>
		<rect x="45" y="15" width="20" height="20" fill="red" mask="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	red := color.RGBA{R: 255, A: 255}
	// 50% and 25% resolve against the 100x80 viewport, producing
	// a mask region at (50,20) with size 20x20.
	if got := img.RGBAAt(55, 25); got != red {
		t.Fatalf("pixel inside viewport-relative mask region = %#v, want %#v", got, red)
	}
	if got := img.RGBAAt(47, 17); got != (color.RGBA{}) {
		t.Fatalf("pixel outside viewport-relative mask region = %#v, want transparent", got)
	}
}

func TestUserSpaceMaskDefaultRegionUsesCurrentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse">
				<rect x="10" y="10" width="20" height="20" fill="white"/>
			</mask>
		</defs>
		<rect x="10" y="10" width="20" height="20" fill="red" mask="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	red := color.RGBA{R: 255, A: 255}
	// The default user-space region is (-10%,-10%) with size
	// (120%,120%) of the current 100x80 viewport, so it contains
	// the entire target even though the target itself is only 20x20.
	if got := img.RGBAAt(25, 25); got != red {
		t.Fatalf("pixel inside default viewport-relative mask region = %#v, want %#v", got, red)
	}
}
