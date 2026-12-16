package svg2image

import (
	"strings"
	"testing"
)

func TestGradientHrefTakesPrecedenceOverXLinkHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs>
			<linearGradient id="svg2"><stop offset="0" stop-color="red"/></linearGradient>
			<linearGradient id="legacy"><stop offset="0" stop-color="blue"/></linearGradient>
			<linearGradient id="derived" href="#svg2" xlink:href="#legacy"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived"]
	if gradient == nil || len(gradient.stops) != 1 {
		t.Fatalf("derived gradient did not resolve SVG2 href: %#v", gradient)
	}
	if gradient.stops[0].col.R < 200 || gradient.stops[0].col.B > 10 {
		t.Fatalf("SVG2 href did not take precedence over XLink href: %#v", gradient.stops[0].col)
	}
}

func TestEmptyGradientHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs>
			<linearGradient id="legacy"><stop offset="0" stop-color="blue"/></linearGradient>
			<linearGradient id="derived" href="" xlink:href="#legacy"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived"]
	if gradient == nil {
		t.Fatal("self-contained empty Gradient definition should remain a valid definition")
	}
	if len(gradient.stops) != 0 {
		t.Fatalf("empty SVG2 href incorrectly inherited XLink stops: %#v", gradient.stops)
	}
}
