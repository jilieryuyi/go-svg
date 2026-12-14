package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestFeMergePreservesNamedBackgroundAlphaResultOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) color.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="named-merge">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-derived"/>
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#named-merge)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render named BackgroundAlpha result merge %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got
	}

	// The named result contains the BackgroundAlpha-masked blue source.
	// Reversing its position relative to BackgroundImage must reverse which
	// color dominates while retaining the same combined coverage.
	namedOverImage := render(t, "BackgroundImage", "alpha-derived")
	imageOverNamed := render(t, "alpha-derived", "BackgroundImage")

	if namedOverImage.A < 185 || namedOverImage.A > 200 {
		t.Fatalf("named result over BackgroundImage alpha = %d, want approximately 192", namedOverImage.A)
	}
	if imageOverNamed.A < 185 || imageOverNamed.A > 200 {
		t.Fatalf("BackgroundImage over named result alpha = %d, want approximately 192", imageOverNamed.A)
	}
	if namedOverImage.B <= namedOverImage.R {
		t.Fatalf("named result should dominate blue when painted last: RGBA=(%d,%d,%d,%d)", namedOverImage.R, namedOverImage.G, namedOverImage.B, namedOverImage.A)
	}
	if imageOverNamed.R <= imageOverNamed.B {
		t.Fatalf("BackgroundImage should dominate red when painted last: RGBA=(%d,%d,%d,%d)", imageOverNamed.R, imageOverNamed.G, imageOverNamed.B, imageOverNamed.A)
	}
}
