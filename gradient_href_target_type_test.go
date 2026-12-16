package svg2image

import (
	"strings"
	"testing"
)

func TestGradientHrefToNonGradientTargetDoesNotInheritTargetContent(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<g id="not-gradient"><stop offset="0" stop-color="blue"/></g>
			<linearGradient id="derived" href="#not-gradient">
				<stop offset="0" stop-color="lime"/>
			</linearGradient>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived"]
	if gradient == nil || len(gradient.stops) != 1 {
		t.Fatalf("local Gradient definition should remain usable without inheriting from a non-Gradient target: %#v", gradient)
	}
	got := gradient.stops[0].col
	if got.G < 200 || got.B > 10 {
		t.Fatalf("Gradient inherited non-Gradient content: %#v, want its own lime stop", got)
	}
}

func TestGradientMissingHrefTargetKeepsOwnStops(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="derived" href="#missing">
				<stop offset="0" stop-color="orange"/>
			</linearGradient>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived"]
	if gradient == nil || len(gradient.stops) != 1 {
		t.Fatalf("missing optional href target should not discard the Gradient's own stops: %#v", gradient)
	}
	if gradient.stops[0].col.R < 200 || gradient.stops[0].col.G < 80 {
		t.Fatalf("own stop was not retained after missing href: %#v", gradient.stops[0].col)
	}
}
