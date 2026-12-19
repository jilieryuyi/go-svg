package svg2image

import (
	"bytes"
	"image"
	"testing"
)

// L2058: a downstream primitive must consume the already clipped named
// intermediate surface, not pixels outside the upstream primitive subregion.
func TestSVGFilterDownstreamPrimitiveReceivesClippedNamedResult(t *testing.T) {
	render := func(input string) *image.RGBA {
		t.Helper()
		inputAttr := ""
		if input != "" {
			inputAttr = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
			<defs><filter id="chain" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="1" y="1" width="2" height="2" result="small"/>
				<feOffset` + inputAttr + ` dx="4" dy="0" x="0" y="0" width="10" height="6"/>
			</filter></defs>
			<rect width="10" height="6" fill="white" filter="url(#chain)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 10, Height: 6})
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return img
	}

	implicit := render("")
	explicit := render("small")
	if implicit.Bounds() != explicit.Bounds() || !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatal("implicit current input and explicit named input produced different rasters")
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			got := explicit.RGBAAt(x, y)
			inside := x >= 5 && x < 7 && y >= 1 && y < 3
			if inside {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("translated named-result pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside translated upstream subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

 
// L2059: a second primitive must not expand pixels beyond the clipped
// upstream result merely because the first downstream primitive had a
// larger explicit primitive subregion.
func TestSVGFilterClippedNamedResultSurvivesMultipleDownstreamOperations(t *testing.T) {
	render := func() *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="6">
			<defs><filter id="multi-step" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="seed"/>
				<feOffset in="seed" dx="3" dy="0" x="0" y="0" width="14" height="6" result="first-shift"/>
				<feOffset in="first-shift" dx="3" dy="0" x="0" y="0" width="14" height="6"/>
			</filter></defs>
			<rect width="14" height="6" fill="white" filter="url(#multi-step)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 14, Height: 6})
		if err != nil {
			t.Fatalf("Render(two-step filter chain): %v", err)
		}
		return img
	}

	img := render()
	for y := 0; y < 6; y++ {
		for x := 0; x < 14; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 7 && x < 9 && y >= 1 && y < 3
			if inside {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("two-step translated pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside twice-translated clipped region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

 
// L2060: a two-input primitive combines only the actual clipped input
// surfaces. The disjoint input bounds must remain disjoint in the output;
// the full primitive subregion must not become opaque output by itself.
func TestSVGFilterMultiInputBlendPreservesDisjointInputBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="6">
		<defs><filter id="two-input" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
			<feFlood flood-color="lime" x="10" y="1" width="2" height="2" result="right"/>
			<feBlend in="left" in2="right" mode="normal" x="0" y="0" width="14" height="6"/>
		</filter></defs>
		<rect width="14" height="6" fill="white" filter="url(#two-input)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 14, Height: 6})
	if err != nil {
		t.Fatalf("Render(two-input blend): %v", err)
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 14; x++ {
			got := img.RGBAAt(x, y)
			left := x >= 1 && x < 3 && y >= 1 && y < 3
			right := x >= 10 && x < 12 && y >= 1 && y < 3
			switch {
			case left:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left blend input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case right:
				if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("right blend input at (%d,%d) = %#v, want opaque green", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside both input bounds at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
