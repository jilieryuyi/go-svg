package svg2image

import (
	"bytes"
	"testing"
)

func renderPaintFallbackDocument(t *testing.T, source string) []byte {
	t.Helper()
	img, err := Render([]byte(source), Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGPaintFallbackResolvedGradientOverridesFallback(t *testing.T) {
	withFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<linearGradient id="base"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<linearGradient id="middle" href="#base"/>
			<linearGradient id="paint" href="#middle"/>
		</defs>
		<rect width="12" height="6" fill="url(#paint) blue"/>
	</svg>`
	withoutFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<linearGradient id="base"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<linearGradient id="middle" href="#base"/>
			<linearGradient id="paint" href="#middle"/>
		</defs>
		<rect width="12" height="6" fill="url(#paint)"/>
	</svg>`
	got := renderPaintFallbackDocument(t, withFallback)
	want := renderPaintFallbackDocument(t, withoutFallback)
	if !bytes.Equal(got, want) {
		t.Fatal("resolved multi-level Gradient must take precedence over its fallback color")
	}
}

func TestSVGPaintFallbackUsedWhenGradientHrefCycleCannotResolve(t *testing.T) {
	withFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<linearGradient id="a" href="#b"/>
			<linearGradient id="b" href="#a"/>
		</defs>
		<rect width="12" height="6" fill="url(#a) #20c080"/>
	</svg>`
	literal := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<rect width="12" height="6" fill="#20c080"/>
	</svg>`
	got := renderPaintFallbackDocument(t, withFallback)
	want := renderPaintFallbackDocument(t, literal)
	if !bytes.Equal(got, want) {
		t.Fatal("unresolved cyclic Gradient should use explicit SVG2 fallback paint")
	}
}

func TestSVGPaintFallbackUsedWhenPatternHrefCycleCannotResolve(t *testing.T) {
	withFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<pattern id="a" href="#b"/>
			<pattern id="b" href="#a"/>
		</defs>
		<rect width="12" height="6" fill="url(#a) #8040c0"/>
	</svg>`
	literal := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<rect width="12" height="6" fill="#8040c0"/>
	</svg>`
	got := renderPaintFallbackDocument(t, withFallback)
	want := renderPaintFallbackDocument(t, literal)
	if !bytes.Equal(got, want) {
		t.Fatal("unresolved cyclic Pattern should use explicit SVG2 fallback paint")
	}
}


func TestSVGPaintFallbackResolvedPatternOverridesFallback(t *testing.T) {
	withFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="6"><rect width="4" height="6" fill="red"/></pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="paint" href="#middle"/>
		</defs>
		<rect width="12" height="6" fill="url(#paint) blue"/>
	</svg>`
	withoutFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="6"><rect width="4" height="6" fill="red"/></pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="paint" href="#middle"/>
		</defs>
		<rect width="12" height="6" fill="url(#paint)"/>
	</svg>`
	if got, want := renderPaintFallbackDocument(t, withFallback), renderPaintFallbackDocument(t, withoutFallback); !bytes.Equal(got, want) {
		t.Fatal("resolved multi-level Pattern must take precedence over its fallback color")
	}
}
