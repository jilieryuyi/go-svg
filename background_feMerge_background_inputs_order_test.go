package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeMergePreservesBackgroundImageAndAlphaInputOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-backdrop">
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#merge-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge inputs %s then %s: %v", first, second, err)
		}
		return dst.RGBAAt(0, 0).R
	}

	// feMergeNode order is painter order: the second input is composited
	// over the first. BackgroundAlpha is transparent black carrying only
	// the backdrop's 128 alpha; BackgroundImage retains the red color.
	imageOverAlpha := render(t, "BackgroundAlpha", "BackgroundImage")
	alphaOverImage := render(t, "BackgroundImage", "BackgroundAlpha")

	if imageOverAlpha < 250 {
		t.Fatalf("BackgroundImage over BackgroundAlpha red channel = %d, want near 255", imageOverAlpha)
	}
	if alphaOverImage < 100 || alphaOverImage > 120 {
		t.Fatalf("BackgroundAlpha over BackgroundImage red channel = %d, want approximately 109", alphaOverImage)
	}
	if imageOverAlpha <= alphaOverImage+100 {
		t.Fatalf("reversing BackgroundImage/BackgroundAlpha merge order had insufficient effect: image-over-alpha=%d alpha-over-image=%d", imageOverAlpha, alphaOverImage)
	}
}
