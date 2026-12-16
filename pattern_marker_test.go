package svg2image

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"
)

// Source: pattern_marker_test.go
// Source: pattern_marker_context_absolute_phase_test.go
// markerPatternPhaseFixture creates a four-pixel tile with an opaque first
// half and a transparent second half. The exact sample positions below are
// selected away from pixel boundaries so a phase shift cannot pass by chance.
func markerPatternPhaseFixture(units string) *svgPattern {
	tile := image.NewRGBA(image.Rect(0, 0, 4, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	width, scaleX := 2.0, 2.0
	if units == "objectBoundingBox" {
		width, scaleX = .5, 8
	}
	return &svgPattern{
		x: 0, y: 0, width: width, height: 1,
		scaleX: scaleX, scaleY: 1,
		units: units, transform: matrix{a: 1, d: 1}, opacity: 1,
		tile: tile,
	}
}

func assertMarkerPatternPhaseColor(t *testing.T, got color.Color, wantPaint bool, label string) {
	t.Helper()
	if got == nil {
		if wantPaint {
			t.Fatalf("%s: got nil paint, want opaque red tile band", label)
		}
		return
	}
	r, g, b, a := got.RGBA()
	if wantPaint {
		if r < 0xf000 || g != 0 || b != 0 || a < 0xf000 {
			t.Fatalf("%s: got RGBA16(%d,%d,%d,%d), want opaque red tile band", label, r, g, b, a)
		}
		return
	}
	if a != 0 {
		t.Fatalf("%s: got alpha %d, want transparent tile gap", label, a)
	}
}

func TestUserSpaceMarkerPatternPhaseSurvivesComposedAffineTransforms(t *testing.T) {
	pattern := markerPatternPhaseFixture("userSpaceOnUse")
	// A rotated/sheared, non-uniform affine transform composed with a
	// non-commuting Pattern transform exercises inverse mapping and phase.
	host := matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9}
	pattern.transform = matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25}
	base := host.mul(pattern.transform)

	for _, sample := range []struct {
		name string
		x    float64
		paint bool
	}{
		{name: "painted band", x: .25, paint: true},
		{name: "transparent gap", x: 1.75, paint: false},
	} {
		x, y := base.point(sample.x, .5)
		got := pattern.sampleWithBounds(x, y, floatBounds{}, host)
		assertMarkerPatternPhaseColor(t, got, sample.paint, sample.name)
	}
}

func TestObjectBoundingBoxMarkerPatternPhaseSurvivesComposedAffineTransforms(t *testing.T) {
	pattern := markerPatternPhaseFixture("objectBoundingBox")
	bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 22, valid: true}
	host := matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9}
	pattern.transform = matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25}
	bbox := matrix{a: bounds.width(), d: bounds.height(), e: bounds.minX, f: bounds.minY}
	base := host.mul(bbox).mul(pattern.transform)

	for _, sample := range []struct {
		name string
		x    float64
		paint bool
	}{
		{name: "painted band", x: .125, paint: true},
		{name: "transparent gap", x: .375, paint: false},
	} {
		x, y := base.point(sample.x, .5)
		got := pattern.sampleWithBounds(x, y, bounds, host)
		assertMarkerPatternPhaseColor(t, got, sample.paint, sample.name)
	}
}

// Source: pattern_marker_context_bbox_percentage_origin_test.go
// For objectBoundingBox Pattern units, percentage x/y values are fractions of
// the target's object bounding box. Compare percentage syntax with the
// equivalent unit-interval numbers for both Marker context-paint channels.
func TestMarkerContextPaintObjectBoundingBoxPatternPercentageOrigin(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name       string
		percentage string
		fraction   string
	}{
		{
			name:       "x percentage",
			percentage: `x="25%" y="0"`,
			fraction:   `x=".25" y="0"`,
		},
		{
			name:       "y percentage",
			percentage: `x="0" y="50%"`,
			fraction:   `x="0" y=".5"`,
		},
		{
			name:       "both percentage coordinates",
			percentage: `x="25%" y="50%"`,
			fraction:   `x=".25" y=".5"`,
		},
	}
	makePattern := func(origin string) string {
		return `<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" ` + origin + ` width=".5" height=".5">
			<rect x=".1" y=".1" width=".8" height=".8" fill="red"/>
		</pattern>`
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderMultiHostMarkerPatternFixture(t, makePattern(tc.percentage), channel.paint)
				fraction := renderMultiHostMarkerPatternFixture(t, makePattern(tc.fraction), channel.paint)
				if !bytes.Equal(percentage, fraction) {
					t.Fatalf("objectBoundingBox Pattern percentage origin differs from equivalent fraction (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" percentage-origin Pattern")
			})
		}
	}
}

// Source: pattern_marker_context_default_origin_test.go
// SVG Pattern x and y default to zero. Exercise each omitted coordinate
// independently through both Marker context-paint channels.
func TestMarkerContextPaintPatternOriginDefaultsToZero(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name          string
		omittedOrigin string
		explicitZero  string
	}{
		{
			name:          "x defaults to zero",
			omittedOrigin: `y=".25"`,
			explicitZero:  `x="0" y=".25"`,
		},
		{
			name:          "y defaults to zero",
			omittedOrigin: `x=".25"`,
			explicitZero:  `x=".25" y="0"`,
		},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				makePattern := func(origin string) string {
					return `<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" ` + origin + ` width=".5" height=".5">
						<rect x=".1" y=".1" width=".8" height=".8" fill="red"/>
					</pattern>`
				}
				omitted := renderMultiHostMarkerPatternFixture(t, makePattern(tc.omittedOrigin), channel.paint)
				explicit := renderMultiHostMarkerPatternFixture(t, makePattern(tc.explicitZero), channel.paint)
				if !bytes.Equal(omitted, explicit) {
					t.Fatalf("omitted Pattern origin coordinate does not match zero default (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, channel.name+" Pattern origin default")
			})
		}
	}
}

// Source: pattern_marker_context_default_units_render_test.go
// Pattern defaults are patternUnits="objectBoundingBox" and
// patternContentUnits="userSpaceOnUse". Compare omitted attributes with
// explicit defaults through each Marker contextual paint channel.
func renderDefaultUnitMarkerPattern(t *testing.T, units string, hostPaint string) []byte {
	t.Helper()
	pattern := `<pattern id="paint" ` + units + ` width=".5" height=".5">
		<rect x=".1" y=".1" width=".8" height=".8" fill="red"/>
	</pattern>`
	return renderMultiHostMarkerPatternFixture(t, pattern, hostPaint)
}

func TestMarkerContextFillPatternOmittedUnitsUseSVGDefaults(t *testing.T) {
	omitted := renderDefaultUnitMarkerPattern(t, "", `fill="url(#paint)" stroke="none"`)
	explicit := renderDefaultUnitMarkerPattern(t,
		`patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		`fill="url(#paint)" stroke="none"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted Pattern unit attributes do not match the SVG defaults for Marker context-fill")
	}
	assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, "default-unit context-fill Pattern")
}

func TestMarkerContextStrokePatternOmittedUnitsUseSVGDefaults(t *testing.T) {
	omitted := renderDefaultUnitMarkerPattern(t, "", `fill="none" stroke="url(#paint)" stroke-width="2"`)
	explicit := renderDefaultUnitMarkerPattern(t,
		`patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		`fill="none" stroke="url(#paint)" stroke-width="2"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted Pattern unit attributes do not match the SVG defaults for Marker context-stroke")
	}
	assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, "default-unit context-stroke Pattern")
}

// Source: pattern_marker_context_fractional_phase_render_test.go
// renderMarkerFractionalPatternOrigin renders contextual Pattern paint through
// a Marker. The two origins used below differ by exactly one tile period.
func renderMarkerFractionalPatternOrigin(t *testing.T, hostPaint, markerPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="phase" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="` + origin + `" y="0" width="2.5" height="4">
				<rect x="0" y="0" width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(fractional Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertEquivalentFractionalPatternOrigins(t *testing.T, hostPaint, markerPaint, label string) {
	t.Helper()
	negativeOrigin := renderMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "-1.8")
	onePeriodShift := renderMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "0.7")
	if !bytes.Equal(negativeOrigin, onePeriodShift) {
		t.Fatalf("%s: Pattern origins separated by exactly one 2.5-unit period produced different pixel buffers", label)
	}
	hasPaint := false
	for i := 3; i < len(negativeOrigin); i += 4 {
		if negativeOrigin[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Fatalf("%s: equivalent-origin Pattern render produced no visible pixels", label)
	}
}

func TestMarkerContextFillPatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentFractionalPatternOrigins(t, `fill="url(#phase)" stroke="none"`, "context-fill", "context-fill")
}

func TestMarkerContextStrokePatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentFractionalPatternOrigins(t, `fill="none" stroke="url(#phase)" stroke-width="0.2"`, "context-stroke", "context-stroke")
}

// Source: pattern_marker_context_href_render_test.go
func TestHrefDerivedPatternFillFlowsIntoMarkerContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base"/>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="context-fill"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="url(#derived)" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("marker context-fill from href-derived Pattern host = %#v, want opaque red", got)
	}
}

func TestHrefDerivedPatternStrokeFlowsIntoMarkerContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
			<pattern id="derived" href="#base"/>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="url(#derived)" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("marker context-stroke from href-derived Pattern host = %#v, want opaque blue", got)
	}
}

// Source: pattern_marker_context_individual_default_units_test.go
// Keep each omitted attribute independent: a combined omitted-vs-explicit
// comparison alone cannot identify which Pattern default was exercised.
func TestMarkerContextPaintPatternUnitDefaultsIndependently(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name             string
		omittedUnits     string
		explicitUnits    string
	}{
		{
			name:          "patternUnits defaults to objectBoundingBox",
			omittedUnits:  `patternContentUnits="userSpaceOnUse"`,
			explicitUnits: `patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		},
		{
			name:          "patternContentUnits defaults to userSpaceOnUse",
			omittedUnits:  `patternUnits="objectBoundingBox"`,
			explicitUnits: `patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				omitted := renderDefaultUnitMarkerPattern(t, tc.omittedUnits, channel.paint)
				explicit := renderDefaultUnitMarkerPattern(t, tc.explicitUnits, channel.paint)
				if !bytes.Equal(omitted, explicit) {
					t.Fatalf("omitted Pattern attribute does not match its SVG default (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, channel.name+" individual Pattern default")
			})
		}
	}
}

// Source: pattern_marker_context_instance_bounds_render_test.go
func renderMultiHostMarkerPatternFixture(t *testing.T, patternDefinition, paintAttribute string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
		<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}


func assertPatternPixelsHaveColor(t *testing.T, pixels []byte, red, green, blue uint8, label string) {
	t.Helper()
	found := false
	for i := 0; i+3 < len(pixels); i += 4 {
		r, g, b, a := pixels[i], pixels[i+1], pixels[i+2], pixels[i+3]
		if a > 0 && r == red && g == green && b == blue {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("%s: expected at least one opaque pixel with RGBA(%d,%d,%d,255)", label, red, green, blue)
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillKeepsHostInstanceBounds(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "context-fill derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 255, 0, 0, "context-fill explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern leaked host bounds across marker instances (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeKeepsHostInstanceBounds(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "context-stroke derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 0, 0, 255, "context-stroke explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern leaked host bounds across marker instances (context-stroke)")
	}
}


func TestObjectBoundingBoxPatternMarkerContextFillCanResetInheritedTransform(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="none"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "context-fill reset-transform derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 255, 0, 0, "context-fill reset-transform explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern did not reset the inherited transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeCanResetInheritedTransform(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="none"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "context-stroke reset-transform derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 0, 0, 255, "context-stroke reset-transform explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern did not reset the inherited transform (context-stroke)")
	}
}



func TestObjectBoundingBoxPatternMarkerContextFillTransformOverrideChangesOutput(t *testing.T) {
	override := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("derived patternTransform override produced the same pixels as inherited base transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeTransformOverrideChangesOutput(t *testing.T) {
	override := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("derived patternTransform override produced the same pixels as inherited base transform (context-stroke)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillNoneResetChangesOutput(t *testing.T) {
	reset := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(reset, inherited) {
		t.Fatal("patternTransform=none did not change pixels relative to inherited base transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeNoneResetChangesOutput(t *testing.T) {
	reset := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(reset, inherited) {
		t.Fatal("patternTransform=none did not change pixels relative to inherited base transform (context-stroke)")
	}
}



func renderTransformedMultiHostUserSpacePatternFixture(t *testing.T, patternDefinition, paintAttribute string) []byte {
	return renderTransformedMultiHostUserSpacePatternFixtureOrder(t, patternDefinition, paintAttribute, false)
}

func renderTransformedMultiHostUserSpacePatternFixtureOrder(t *testing.T, patternDefinition, paintAttribute string, reverseHosts bool) []byte {
	t.Helper()
	hosts := `<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
			<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>`
	if reverseHosts {
		hosts = `<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
			<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<g transform="translate(2 1) scale(1.2)">` + hosts + `</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestUserSpacePatternMarkerContextFillKeepsTransformedHostFrame(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(1 0)"><rect width="1.5" height="2" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "userSpaceOnUse transformed context-fill derived Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived userSpaceOnUse Pattern changed transformed multi-host marker context-fill output")
	}
}

func TestUserSpacePatternMarkerContextStrokeKeepsTransformedHostFrame(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(1 0)"><rect width="1.5" height="2" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "userSpaceOnUse transformed context-stroke derived Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived userSpaceOnUse Pattern changed transformed multi-host marker context-stroke output")
	}
}



func TestUserSpacePatternMarkerContextFillTransformOverrideIsObservableUnderHostTransform(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("userSpaceOnUse derived Pattern transform override was not observable under transformed marker hosts (context-fill)")
	}
}

func TestUserSpacePatternMarkerContextStrokeTransformOverrideIsObservableUnderHostTransform(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("userSpaceOnUse derived Pattern transform override was not observable under transformed marker hosts (context-stroke)")
	}
}



func TestMixedUnitPatternMarkerContextFillUserSpaceTileObjectBoundingBoxContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(1 0)"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "mixed-unit userSpace tile/objectBoundingBox content context-fill")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-fill output")
	}
}

func TestMixedUnitPatternMarkerContextStrokeUserSpaceTileObjectBoundingBoxContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(1 0)"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "mixed-unit userSpace tile/objectBoundingBox content context-stroke")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-stroke output")
	}
}

func TestMixedUnitPatternMarkerContextFillObjectBoundingBoxTileUserSpaceContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width="1" height="1" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "mixed-unit objectBoundingBox tile/userSpace content context-fill")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-fill output")
	}
}

func TestMixedUnitPatternMarkerContextStrokeObjectBoundingBoxTileUserSpaceContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width="1" height="1" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "mixed-unit objectBoundingBox tile/userSpace content context-stroke")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-stroke output")
	}
}



func TestMixedUnitPatternMarkerContextFillHasNoHostOrderLeakage(t *testing.T) {
	definition := `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern>
		<pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`
	forward := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="url(#derived)" stroke="none"`, false)
	reversed := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="url(#derived)" stroke="none"`, true)
	assertPatternPixelsHaveColor(t, forward, 255, 0, 0, "mixed-unit context-fill forward host order")
	if !bytes.Equal(forward, reversed) {
		t.Fatal("mixed-unit Pattern context-fill output depends on host declaration order")
	}
}

func TestMixedUnitPatternMarkerContextStrokeHasNoHostOrderLeakage(t *testing.T) {
	definition := `<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="blue"/></pattern>
		<pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`
	forward := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="none" stroke="url(#derived)" stroke-width="2"`, false)
	reversed := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="none" stroke="url(#derived)" stroke-width="2"`, true)
	assertPatternPixelsHaveColor(t, forward, 0, 0, 255, "mixed-unit context-stroke forward host order")
	if !bytes.Equal(forward, reversed) {
		t.Fatal("mixed-unit Pattern context-stroke output depends on host declaration order")
	}
}

func TestMixedUnitPatternMarkerContextFillTransformOverrideIsObservable(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern><pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern><pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, override, 255, 0, 0, "mixed-unit context-fill transform override")
	if bytes.Equal(override, inherited) {
		t.Fatal("mixed-unit context-fill derived Pattern transform override had no observable effect")
	}
}

func TestMixedUnitPatternMarkerContextStrokeTransformOverrideIsObservable(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="blue"/></pattern><pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="blue"/></pattern><pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, override, 0, 0, 255, "mixed-unit context-stroke transform override")
	if bytes.Equal(override, inherited) {
		t.Fatal("mixed-unit context-stroke derived Pattern transform override had no observable effect")
	}
}


// Marker glyphs for the two hosts occupy disjoint output regions: the first
// marker is anchored at (6,1), the second at (20,9). Checking each region
// separately prevents a single stray context-paint pixel from satisfying a
// global color-presence assertion for both host instances.
func assertPatternColorInRegion(t *testing.T, pixels []byte, imageWidth, imageHeight, x0, y0, x1, y1 int, red, green, blue uint8, label string) {
	t.Helper()
	found := false
	for y := y0; y < y1 && y < imageHeight; y++ {
		for x := x0; x < x1 && x < imageWidth; x++ {
			i := (y*imageWidth + x) * 4
			if i+3 >= len(pixels) || i < 0 {
				continue
			}
			if pixels[i+3] > 0 && pixels[i] == red && pixels[i+1] == green && pixels[i+2] == blue {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatalf("%s: expected opaque RGBA(%d,%d,%d,255) within region [%d,%d)-[%d,%d)", label, red, green, blue, x0, y0, x1, y1)
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillPaintsEachHostMarkerRegion(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#p)" stroke="none"`)
	assertPatternColorInRegion(t, pixels, 24, 12, 6, 0, 11, 4, 255, 0, 0, "first host marker context-fill")
	assertPatternColorInRegion(t, pixels, 24, 12, 20, 7, 24, 12, 255, 0, 0, "second host marker context-fill")
}

func TestObjectBoundingBoxPatternMarkerContextStrokePaintsEachHostMarkerRegion(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#p)" stroke-width="2"`)
	assertPatternColorInRegion(t, pixels, 24, 12, 6, 0, 11, 4, 0, 0, 255, "first host marker context-stroke")
	assertPatternColorInRegion(t, pixels, 24, 12, 20, 7, 24, 12, 0, 0, 255, "second host marker context-stroke")
}


// These control samples sit outside both host geometry and the marker glyphs.
// They ensure the region-scoped positive assertions do not pass because the
// paint server leaks or paints an unexpectedly enlarged marker viewport.
func assertPatternPixelTransparent(t *testing.T, pixels []byte, imageWidth, imageHeight, x, y int, label string) {
	t.Helper()
	if x < 0 || y < 0 || x >= imageWidth || y >= imageHeight {
		t.Fatalf("%s: control sample (%d,%d) is outside %dx%d image", label, x, y, imageWidth, imageHeight)
	}
	i := (y*imageWidth + x) * 4
	if i+3 >= len(pixels) {
		t.Fatalf("%s: pixel buffer is too short for (%d,%d)", label, x, y)
	}
	if pixels[i+3] != 0 {
		t.Fatalf("%s: control sample (%d,%d) = RGBA(%d,%d,%d,%d), want transparent outside host/marker geometry", label, x, y, pixels[i], pixels[i+1], pixels[i+2], pixels[i+3])
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillDoesNotLeakOutsideHostMarkers(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#p)" stroke="none"`)
	assertPatternPixelTransparent(t, pixels, 24, 12, 11, 3, "context-fill first marker exterior control")
	assertPatternPixelTransparent(t, pixels, 24, 12, 23, 6, "context-fill second marker exterior control")
}

func TestObjectBoundingBoxPatternMarkerContextStrokeDoesNotLeakOutsideHostMarkers(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#p)" stroke-width="2"`)
	assertPatternPixelTransparent(t, pixels, 24, 12, 11, 3, "context-stroke first marker exterior control")
	assertPatternPixelTransparent(t, pixels, 24, 12, 23, 6, "context-stroke second marker exterior control")
}

// Source: pattern_marker_context_mixed_unit_absolute_phase_test.go
// mixedMarkerPatternPhaseFixture builds the same four-pixel red-band /
// transparent-gap tile used by the absolute sampler tests, with tile scale
// selected for the active Pattern coordinate system.
func mixedMarkerPatternPhaseFixture(units string) *svgPattern {
	tile := image.NewRGBA(image.Rect(0, 0, 4, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	width, scaleX := 2.0, 2.0
	if units == "objectBoundingBox" {
		width, scaleX = .5, 8
	}
	return &svgPattern{
		x: -.125, y: 0, width: width, height: 1,
		scaleX: scaleX, scaleY: 1,
		units: units, transform: matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25},
		opacity: 1, tile: tile,
	}
}

func TestMixedUnitMarkerPatternAbsolutePhaseIsPerHostUnderAffineTransforms(t *testing.T) {
	modes := []struct {
		name, units, contentUnits string
		samples []struct {
			name string
			x float64
			paint bool
		}
	}{
		{
			name: "objectBoundingBox tile / userSpaceOnUse content",
			units: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			samples: []struct{name string; x float64; paint bool}{
				{name: "painted band", x: .125, paint: true},
				{name: "transparent gap", x: .375, paint: false},
			},
		},
		{
			name: "userSpaceOnUse tile / objectBoundingBox content",
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			samples: []struct{name string; x float64; paint bool}{
				{name: "painted band", x: .25, paint: true},
				{name: "transparent gap", x: 1.75, paint: false},
			},
		},
	}
	hosts := []struct {
		name string
		bounds floatBounds
		target matrix
	}{
		{
			name: "first marker host",
			bounds: floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 22, valid: true},
			target: matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9},
		},
		{
			name: "second marker host",
			bounds: floatBounds{minX: 30, minY: 12, maxX: 38, maxY: 16, valid: true},
			target: matrix{a: 1.5, b: -.75, c: .5, d: 2, e: -11, f: 23},
		},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			for _, host := range hosts {
				t.Run(host.name, func(t *testing.T) {
					pattern := mixedMarkerPatternPhaseFixture(mode.units)
					// Keep the content-unit mode explicit in the test matrix:
					// it selects the tile's content transform during raster build;
					// this low-level oracle isolates the subsequent tile placement.
					pattern.contentUnits = mode.contentUnits
					base := host.target
					if mode.units == "objectBoundingBox" {
						b := host.bounds
						base = host.target.mul(matrix{a: b.width(), d: b.height(), e: b.minX, f: b.minY})
					}
					base = base.mul(pattern.transform)
					for _, sample := range mode.samples {
						x, y := base.point(sample.x, .5)
						got := pattern.sampleWithBounds(x, y, host.bounds, host.target)
						assertMarkerPatternPhaseColor(t, got, sample.paint, host.name+"/"+sample.name)
					}
				})
			}
		})
	}
}

// Source: pattern_marker_context_nested_viewport_percentage_origin_test.go
// The nested SVG establishes a 12x12 viewBox whose user-space origin is
// (10,20). userSpaceOnUse percentages are compared with lengths resolved from
// the viewBox extent, while the marker paint is inherited from each host.
func renderNestedViewportMarkerPatternPercentage(t *testing.T, origin, paint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12">
			<defs>
				<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + origin + ` width="4" height="4">
					<rect width="2" height="2" fill="red"/>
				</pattern>
				<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0" markerWidth="4" markerHeight="4">
					<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
				</marker>
			</defs>
			<path d="M10 20 L16 20 L16 24 L10 24 Z" ` + paint + ` marker-end="url(#tip)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render(nested viewport marker Pattern) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerContextPaintUserSpacePatternPercentagesUseNestedViewBoxExtent(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name       string
		percentage string
		absolute   string
	}{
		{name: "nested viewBox x percentage", percentage: `x="25%" y="20"`, absolute: `x="3" y="20"`},
		{name: "nested viewBox y percentage", percentage: `x="10" y="50%"`, absolute: `x="10" y="6"`},
		{name: "both nested viewBox percentages", percentage: `x="25%" y="50%"`, absolute: `x="3" y="6"`},
		{name: "negative fractional x percentage", percentage: `x="-10%" y="20"`, absolute: `x="-1.2" y="20"`},
		{name: "fractional y percentage", percentage: `x="10" y="12.5%"`, absolute: `x="10" y="1.5"`},
		{name: "negative and fractional coordinates", percentage: `x="-10%" y="12.5%"`, absolute: `x="-1.2" y="1.5"`},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderNestedViewportMarkerPatternPercentage(t, tc.percentage, channel.paint)
				absolute := renderNestedViewportMarkerPatternPercentage(t, tc.absolute, channel.paint)
				if !bytes.Equal(percentage, absolute) {
					t.Fatalf("nested-viewBox userSpaceOnUse percentage origin differs from its resolved user-space coordinate (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" nested-viewBox percentage Pattern")
			})
		}
	}
}

// Source: pattern_marker_context_noncommuting_transform_oracle_test.go
// The open host path ends at (1,0.5) and approaches from the right, so
// orient="auto" points the marker along -x. Pixel (0,0) has center (0.5,0.5):
// it is exactly 0.5 user units behind the endpoint on the marker's centerline,
// outside the host's degenerate fill geometry and inside the marker triangle.
// The marker's refY=2 maps that centerline to pattern y=2.
//
// At this sample, the marker-local pattern x is 0.5. Inverting
// scale(2 1) translate(.5 0) gives x=1.75 modulo the 2-unit tile (transparent);
// inverting translate(.5 0) scale(2 1) gives x=0 (opaque red).
func TestMarkerContextFillPatternUsesNonCommutingTransformOrder(t *testing.T) {
	render := func(transform string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
					<rect width=".25" height="2" fill="red"/>
				</pattern>
				<pattern id="derived" href="#base" patternTransform="`+transform+`"/>
				<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="2" markerWidth="4" markerHeight="4">
					<path d="M0 0 L4 2 L0 4 Z" fill="context-fill" stroke="none"/>
				</marker>
			</defs>
			<path d="M2 .5 L1 .5" fill="url(#derived)" stroke="none" marker-end="url(#tip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 8})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}

	scaleThenTranslate := render("scale(2 1) translate(.5 0)")
	translateThenScale := render("translate(.5 0) scale(2 1)")
	const pixel = 0 // (0,0), RGBA byte offset
	if len(scaleThenTranslate) < pixel+4 || len(translateThenScale) < pixel+4 {
		t.Fatal("rendered pixel buffer is too small")
	}
	got := scaleThenTranslate[pixel : pixel+4]
	if got[3] != 0 {
		t.Fatalf("scale-then-translate marker sample at (0,0) = RGBA%v, want transparent", got)
	}
	got = translateThenScale[pixel : pixel+4]
	if got[0] < 240 || got[1] > 20 || got[2] > 20 || got[3] < 240 {
		t.Fatalf("translate-then-scale marker sample at (0,0) = RGBA%v, want opaque red", got)
	}
}

// Source: pattern_marker_context_nonpositive_dimensions_test.go
// Pattern width and height have an initial value of zero and must be positive
// to establish a paintable tile. Exercise missing, zero, and negative values
// through Marker context-fill and context-stroke.
func TestMarkerContextPaintPatternRequiresPositiveTileDimensions(t *testing.T) {
	channels := []struct {
		name       string
		paint      string
		transparent string
	}{
		{
			name:        "context-fill",
			paint:       `fill="url(#paint)" stroke="none"`,
			transparent: `fill="none" stroke="none"`,
		},
		{
			name:        "context-stroke",
			paint:       `fill="none" stroke="url(#paint)" stroke-width="2"`,
			transparent: `fill="none" stroke="none"`,
		},
	}
	cases := []struct {
		name       string
		dimensions string
	}{
		{name: "omitted width defaults to zero", dimensions: `height="4"`},
		{name: "zero width", dimensions: `width="0" height="4"`},
		{name: "negative width", dimensions: `width="-1" height="4"`},
		{name: "omitted height defaults to zero", dimensions: `width="4"`},
		{name: "zero height", dimensions: `width="4" height="0"`},
		{name: "negative height", dimensions: `width="4" height="-1"`},
	}
	render := func(t *testing.T, dimensions, paint string) []byte {
		t.Helper()
		pattern := `<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + dimensions + `>
			<rect width="4" height="4" fill="red"/>
		</pattern>`
		return renderMultiHostMarkerPatternFixture(t, pattern, paint)
	}

	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				got := render(t, tc.dimensions, channel.paint)
				transparent := render(t, `width="4" height="4"`, channel.transparent)
				if !bytes.Equal(got, transparent) {
					t.Fatalf("Pattern with %s unexpectedly differs from a non-painting Marker control", tc.name)
				}
			})
		}
	}
}

// Source: pattern_marker_context_object_bbox_per_host_oracle_test.go
func renderOpenMultiHostObjectBBoxMarkerFixture(t *testing.T, paintAttribute string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<path d="M0 0 L4 2 L0 4 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + paintAttribute + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9" ` + paintAttribute + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertOpaqueRedMarkerSample(t *testing.T, pixels []byte, width, x, y int, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	got := color.NRGBAModel.Convert(color.NRGBA{
		R: pixels[offset], G: pixels[offset+1], B: pixels[offset+2], A: pixels[offset+3],
	}).(color.NRGBA)
	if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("%s: marker-only sample (%d,%d) = %#v, want opaque red", label, x, y, got)
	}
}

func assertTransparentSample(t *testing.T, pixels []byte, width, x, y int, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	if got := pixels[offset+3]; got != 0 {
		t.Fatalf("%s: control sample (%d,%d) alpha = %d, want 0", label, x, y, got)
	}
}

func TestObjectBoundingBoxPatternContextFillHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderOpenMultiHostObjectBBoxMarkerFixture(t, `fill="url(#paint)" stroke="none"`)
	// Each marker-end is explicitly oriented along +x. The sample centers are
	// outside the implicitly closed host fill and inside the marker triangle.
	assertOpaqueRedMarkerSample(t, pixels, 24, 7, 5, "first host context-fill")
	assertOpaqueRedMarkerSample(t, pixels, 24, 21, 9, "second host context-fill")
	assertTransparentSample(t, pixels, 24, 10, 5, "first marker control")
	assertTransparentSample(t, pixels, 24, 23, 9, "second marker control")
}

func TestObjectBoundingBoxPatternContextStrokeHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderOpenMultiHostObjectBBoxMarkerFixture(t, `fill="none" stroke="url(#paint)" stroke-width="2"`)
	// The sample centers are beyond the host stroke endpoint and inside the
	// +x-oriented marker triangles; controls sit beyond the marker viewport.
	assertOpaqueRedMarkerSample(t, pixels, 24, 7, 5, "first host context-stroke")
	assertOpaqueRedMarkerSample(t, pixels, 24, 21, 9, "second host context-stroke")
	assertTransparentSample(t, pixels, 24, 10, 5, "first marker control")
	assertTransparentSample(t, pixels, 24, 23, 9, "second marker control")
}

// Source: pattern_marker_context_stroke_noncommuting_transform_oracle_test.go
// The open host path ends at (1,0.5) and approaches from the right, so
// orient="auto" points the marker along -x. Pixel (0,0) has center (0.5,0.5):
// it is 0.5 user units behind the endpoint on the marker centerline. The
// host's butt-ended stroke is only 0.2 units wide, so this pixel is marker-only.
// refY=2 maps the centerline to pattern y=2.
//
// At this sample, marker-local pattern x is 0.5. Inverting
// scale(2 1) translate(.5 0) gives x=1.75 modulo the 2-unit tile (transparent);
// inverting translate(.5 0) scale(2 1) gives x=0 (opaque red).
func TestMarkerContextStrokePatternUsesNonCommutingTransformOrder(t *testing.T) {
	render := func(transform string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
					<rect width=".25" height="2" fill="red"/>
				</pattern>
				<pattern id="derived" href="#base" patternTransform="`+transform+`"/>
				<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="2" markerWidth="4" markerHeight="4">
					<path d="M0 0 L4 2 L0 4 Z" fill="context-stroke" stroke="none"/>
				</marker>
			</defs>
			<path d="M2 .5 L1 .5" fill="none" stroke="url(#derived)" stroke-width=".2" marker-end="url(#tip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 8})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}

	scaleThenTranslate := render("scale(2 1) translate(.5 0)")
	translateThenScale := render("translate(.5 0) scale(2 1)")
	const pixel = 0 // RGBA sample at (0,0), marker-only region
	if len(scaleThenTranslate) < pixel+4 || len(translateThenScale) < pixel+4 {
		t.Fatal("rendered pixel buffer is too small")
	}
	got := scaleThenTranslate[pixel : pixel+4]
	if got[3] != 0 {
		t.Fatalf("scale-then-translate context-stroke sample at (0,0) = RGBA%v, want transparent", got)
	}
	got = translateThenScale[pixel : pixel+4]
	if got[0] < 240 || got[1] > 20 || got[2] > 20 || got[3] < 240 {
		t.Fatalf("translate-then-scale context-stroke sample at (0,0) = RGBA%v, want opaque red", got)
	}
}

// Source: pattern_marker_context_tile_phase_render_test.go
// This fixture deliberately paints only the first quarter of each half-bbox
// Pattern tile. The marker rectangle covers the sample row for both context
// channels; the thick context-stroke makes its interior sample points part of
// the stroke geometry instead of relying on a thin triangular outline.
func renderPartialObjectBBoxMarkerPattern(t *testing.T, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
				<rect width=".25" height="1" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerPatternSample(t *testing.T, pixels []byte, width, x, y int, wantRed bool, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if x < 0 || y < 0 || offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	r, g, b, a := pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3]
	if wantRed {
		if r < 240 || g > 20 || b > 20 || a < 240 {
			t.Fatalf("%s: sample (%d,%d) = RGBA(%d,%d,%d,%d), want opaque red Pattern band", label, x, y, r, g, b, a)
		}
		return
	}
	if a != 0 {
		t.Fatalf("%s: sample (%d,%d) = RGBA(%d,%d,%d,%d), want transparent Pattern tile gap", label, x, y, r, g, b, a)
	}
}

func TestObjectBoundingBoxMarkerContextFillUsesPerHostPatternBandAndGap(t *testing.T) {
	pixels := renderPartialObjectBBoxMarkerPattern(t, `fill="url(#paint)" stroke="none"`)
	// The marker rectangle spans these sample rows. The first sample in each
	// host is in the painted quarter-tile; the second is in its transparent gap.
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host context-fill gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 22, 9, false, "second host context-fill gap")
}

func TestObjectBoundingBoxMarkerContextStrokeUsesPerHostPatternBandAndGap(t *testing.T) {
	// The source path is narrow, while the marker's context-stroke is widened
	// by its own stroke-width so both samples lie inside marker stroke geometry.
	pixels := renderPartialObjectBBoxMarkerPattern(t, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host context-stroke gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 22, 9, false, "second host context-stroke gap")
}


// UserSpaceOnUse tile and content coordinates use the host user coordinate
// system. A 2-unit period with a 1-unit painted band gives deterministic
// absolute samples at both marker endpoints without relying on host bounds.
func renderUserSpaceMarkerPatternBandGap(t *testing.T, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestUserSpacePatternMarkerContextFillUsesPerHostAbsoluteBandAndGap(t *testing.T) {
	pixels := renderUserSpaceMarkerPatternBandGap(t, `fill="url(#paint)" stroke="none"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host userSpace context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host userSpace context-fill gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host userSpace context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 21, 9, false, "second host userSpace context-fill gap")
}

func TestUserSpacePatternMarkerContextStrokeUsesPerHostAbsoluteBandAndGap(t *testing.T) {
	pixels := renderUserSpaceMarkerPatternBandGap(t, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host userSpace context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host userSpace context-stroke gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host userSpace context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 21, 9, false, "second host userSpace context-stroke gap")
}


// renderMixedUnitMarkerPattern exercises one of the two mixed Pattern
// coordinate systems while keeping both marker instances fully on-canvas.
// The caller selects the context-paint channel through hostPaint.
func renderMixedUnitMarkerPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
		<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerRegionHasPaintAndGap(t *testing.T, pixels []byte, width, x0, y0, x1, y1 int, label string) {
	t.Helper()
	painted, transparent := false, false
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			offset := (y*width + x) * 4
			if offset < 0 || offset+4 > len(pixels) {
				continue
			}
			if pixels[offset+3] == 0 {
				transparent = true
			} else if pixels[offset] > 240 && pixels[offset+1] < 20 && pixels[offset+2] < 20 {
				painted = true
			}
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: marker region painted=%v transparent=%v, want both Pattern band and tile gap", label, painted, transparent)
	}
}

func TestMixedPatternUnitsMarkerContextFillHasPerHostPaintAndGap(t *testing.T) {
	tests := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pixels := renderMixedUnitMarkerPattern(t, tt.patternUnits, tt.contentUnits, tt.tile, tt.content, `fill="url(#paint)" stroke="none"`)
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 6, 3, 10, 7, "first host mixed-unit context-fill")
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 18, 7, 22, 11, "second host mixed-unit context-fill")
		})
	}
}

func TestMixedPatternUnitsMarkerContextStrokeHasPerHostPaintAndGap(t *testing.T) {
	tests := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pixels := renderMixedUnitMarkerPattern(t, tt.patternUnits, tt.contentUnits, tt.tile, tt.content, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 6, 3, 10, 7, "first host mixed-unit context-stroke")
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 18, 7, 22, 11, "second host mixed-unit context-stroke")
		})
	}
}


// renderMixedUnitMarkerPatternOrder keeps two disjoint marker hosts identical
// while allowing their DOM declaration order to be reversed.
func renderMixedUnitMarkerPatternOrder(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string, reverse bool) []byte {
	t.Helper()
	first := `<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>`
	second := `<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>`
	paths := first + second
	if reverse { paths = second + first }
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>` + paths + `
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	return append([]byte(nil), img.Pix...)
}

func TestMixedPatternUnitsMarkerContextIsIndependentOfHostDeclarationOrder(t *testing.T) {
	modes := []struct{name, patternUnits, contentUnits, tile, content string}{
		{name: "objectBoundingBox/objectBoundingBox", patternUnits: "objectBoundingBox", contentUnits: "objectBoundingBox", tile: `width=".5" height=".5"`, content: `width=".25" height="1"`},
		{name: "userSpaceOnUse/userSpaceOnUse", patternUnits: "userSpaceOnUse", contentUnits: "userSpaceOnUse", tile: `width="2" height="4"`, content: `width="1" height="4"`},
		{name: "objectBoundingBox/userSpaceOnUse", patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse", tile: `width=".5" height=".5"`, content: `width="1" height="10"`},
		{name: "userSpaceOnUse/objectBoundingBox", patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox", tile: `width="2" height="4"`, content: `width=".25" height="1"`},
	}
	channels := []struct{name, paint string}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width=".5"`},
	}
	for _, mode := range modes {
		for _, channel := range channels {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				forward := renderMixedUnitMarkerPatternOrder(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, false)
				reversed := renderMixedUnitMarkerPatternOrder(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, true)
				if !bytes.Equal(forward, reversed) { t.Fatalf("%s raster changes when disjoint host declaration order is reversed", channel.name) }
			})
		}
	}
}

// Source: pattern_marker_context_transform_order_render_test.go
// These cases exercise the non-commuting order of Pattern transforms while a
// paint server is forwarded through Marker context paint. The host group has a
// non-uniform scale and translation, so swapping the transform-list order
// changes the sampled Pattern phase.
func renderMarkerContextPatternTransformOrder(t *testing.T, paintAttribute, patternTransform string) []byte {
	t.Helper()
	definition := `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" patternTransform="` + patternTransform + `"><rect width="2" height="3" fill="red"/></pattern>
		<pattern id="derived" href="#base"/>`
	return renderTransformedMultiHostUserSpacePatternFixture(t, definition, paintAttribute)
}

func TestMarkerContextFillPatternTransformListOrderIsObservable(t *testing.T) {
	translateThenScale := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "translate(1 0) scale(2 1)")
	scaleThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "scale(2 1) translate(1 0)")
	assertPatternPixelsHaveColor(t, translateThenScale, 255, 0, 0, "context-fill translate then scale")
	assertPatternPixelsHaveColor(t, scaleThenTranslate, 255, 0, 0, "context-fill scale then translate")
	if bytes.Equal(translateThenScale, scaleThenTranslate) {
		t.Fatal("non-commuting Pattern transform-list orders produced identical Marker context-fill output")
	}
}

func TestMarkerContextStrokePatternTransformListOrderIsObservable(t *testing.T) {
	translateThenScale := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "translate(1 0) scale(2 1)")
	scaleThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "scale(2 1) translate(1 0)")
	assertPatternPixelsHaveColor(t, translateThenScale, 255, 0, 0, "context-stroke translate then scale")
	assertPatternPixelsHaveColor(t, scaleThenTranslate, 255, 0, 0, "context-stroke scale then translate")
	if bytes.Equal(translateThenScale, scaleThenTranslate) {
		t.Fatal("non-commuting Pattern transform-list orders produced identical Marker context-stroke output")
	}
}


func TestMarkerContextFillPatternShearTranslationOrderIsObservable(t *testing.T) {
	shearThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "skewX(25) translate(1 0)")
	translateThenShear := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "translate(1 0) skewX(25)")
	assertPatternPixelsHaveColor(t, shearThenTranslate, 255, 0, 0, "context-fill skewX then translate")
	assertPatternPixelsHaveColor(t, translateThenShear, 255, 0, 0, "context-fill translate then skewX")
	if bytes.Equal(shearThenTranslate, translateThenShear) {
		t.Fatal("non-commuting skew/translation Pattern transforms produced identical Marker context-fill output")
	}
}

func TestMarkerContextStrokePatternShearTranslationOrderIsObservable(t *testing.T) {
	shearThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "skewX(25) translate(1 0)")
	translateThenShear := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "translate(1 0) skewX(25)")
	assertPatternPixelsHaveColor(t, shearThenTranslate, 255, 0, 0, "context-stroke skewX then translate")
	assertPatternPixelsHaveColor(t, translateThenShear, 255, 0, 0, "context-stroke translate then skewX")
	if bytes.Equal(shearThenTranslate, translateThenShear) {
		t.Fatal("non-commuting skew/translation Pattern transforms produced identical Marker context-stroke output")
	}
}

// Source: pattern_marker_context_transform_render_test.go
func renderMarkerPatternContextFixture(t *testing.T, patternDefinition, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestHrefDerivedPatternTransformFlowsIntoMarkerContextFill(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="1" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" width="2" height="2" patternTransform="translate(1 0)"><rect width="1" height="2" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived Pattern transform changed marker context-fill output")
	}
}

func TestHrefDerivedPatternTransformFlowsIntoMarkerContextStroke(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="1" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" width="2" height="2" patternTransform="translate(1 0)"><rect width="1" height="2" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived Pattern transform changed marker context-stroke output")
	}
}

func TestHrefDerivedObjectBoundingBoxPatternFlowsIntoMarkerContextFill(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern changed marker context-fill output")
	}
}

func TestHrefDerivedObjectBoundingBoxPatternFlowsIntoMarkerContextStroke(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern changed marker context-stroke output")
	}
}

// Source: pattern_marker_context_transformed_host_render_test.go
// renderTransformedMarkerPatternContext renders two spatially disjoint hosts
// through the same affine transform. Reversing their document order must not
// change either marker's target-specific Pattern tile.
func renderTransformedMarkerPatternContext(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string, reverse bool) []byte {
	t.Helper()
	first := `<g transform="translate(2 1) scale(1.25 1)"><path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/></g>`
	second := `<g transform="translate(2 1) scale(1.25 1)"><path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/></g>`
	hosts := first + second
	if reverse {
		hosts = second + first
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="18" viewBox="0 0 36 18">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>` + hosts + `
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 18})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertTransformedMarkerRegionHasPatternBandAndGap(t *testing.T, pixels []byte, x0, y0, x1, y1 int, label string) {
	t.Helper()
	painted, transparent := false, false
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			offset := (y*36 + x) * 4
			if offset < 0 || offset+4 > len(pixels) {
				t.Fatalf("%s: sample (%d,%d) outside pixel buffer", label, x, y)
			}
			r, g, b, a := pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3]
			if a == 0 {
				transparent = true
			} else if r > 240 && g < 20 && b < 20 {
				painted = true
			}
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: marker region painted=%v transparent=%v; want both Pattern band and tile gap", label, painted, transparent)
	}
}

func TestTransformedMarkerContextPatternTilesAreHostIsolatedAcrossCoordinateModes(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{name: "objectBoundingBox/objectBoundingBox", patternUnits: "objectBoundingBox", contentUnits: "objectBoundingBox", tile: `width=".5" height=".5"`, content: `width=".25" height="1"`},
		{name: "userSpaceOnUse/userSpaceOnUse", patternUnits: "userSpaceOnUse", contentUnits: "userSpaceOnUse", tile: `width="2" height="4"`, content: `width="1" height="4"`},
		{name: "objectBoundingBox/userSpaceOnUse", patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse", tile: `width=".5" height=".5"`, content: `width="1" height="10"`},
		{name: "userSpaceOnUse/objectBoundingBox", patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox", tile: `width="2" height="4"`, content: `width=".25" height="1"`},
	}
	channels := []struct{name, paint string}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width=".5"`},
	}
	for _, mode := range modes {
		for _, channel := range channels {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				forward := renderTransformedMarkerPatternContext(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, false)
				reversed := renderTransformedMarkerPatternContext(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, true)
				if !bytes.Equal(forward, reversed) {
					t.Fatal("transformed marker Pattern raster changes when disjoint host declaration order is reversed")
				}
				// The transformed marker viewports are [9.5,13.5)×[4,8)
				// and [24.5,28.5)×[8,12), respectively.
				assertTransformedMarkerRegionHasPatternBandAndGap(t, forward, 10, 4, 14, 8, "first transformed host "+channel.name)
				assertTransformedMarkerRegionHasPatternBandAndGap(t, forward, 25, 8, 29, 12, "second transformed host "+channel.name)
			})
		}
	}
}

// Source: pattern_marker_context_transformed_href_mixed_units_render_test.go
// renderTransformedMarkerWithHrefPattern renders identical Marker context
// paint using either a base Pattern directly or an attribute-free two-level
// href chain. The transformed hosts exercise inherited mixed coordinate modes
// through the actual Marker paint-server path.
func renderTransformedMarkerWithHrefPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
	t.Helper()
	patternRef := "base"
	if useHref {
		patternRef = "leaf"
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	chain := ""
	if useHref {
		chain = `<pattern id="middle" href="#base"/><pattern id="leaf" href="#middle"/>`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			` + chain + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed Marker with href Pattern, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintInheritsMixedUnitPatternThroughHrefChain(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				direct := renderTransformedMarkerWithHrefPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithHrefPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: two-level href-derived Pattern raster differs from its base Pattern under transformed Marker context paint", channel)
				}
			})
		}
	}
}


// renderTransformedMarkerWithHrefPatternTransform checks nearest-definition
// patternTransform selection while the Pattern is consumed as Marker context
// paint. The direct fixture represents the effective middle transform; the
// chained fixture must inherit that transform through an attribute-free leaf.
func renderTransformedMarkerWithHrefPatternTransform(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
	t.Helper()
	patternRef := "direct"
	definitions := `<pattern id="direct" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(2 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>`
	if useHref {
		patternRef = "leaf"
		definitions = `<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(1 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle"/>`
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>` + definitions + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed Marker with inherited Pattern transform, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintUsesNearestPatternTransformInHrefChain(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				direct := renderTransformedMarkerWithHrefPatternTransform(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithHrefPatternTransform(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: href chain did not apply the nearest Pattern patternTransform in transformed Marker context paint", channel)
				}
			})
		}
	}
}


// renderTransformedMarkerWithLeafPatternTransformOverride verifies that the
// leaf's patternTransform takes precedence over both base and middle values.
func renderTransformedMarkerWithLeafPatternTransformOverride(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
	t.Helper()
	patternRef := "direct"
	definitions := `<pattern id="direct" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(3 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>`
	if useHref {
		patternRef = "leaf"
		definitions = `<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(1 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle" patternTransform="translate(3 0)"/>`
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>` + definitions + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed Marker with leaf Pattern transform override, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintUsesLeafPatternTransformOverride(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				direct := renderTransformedMarkerWithLeafPatternTransformOverride(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithLeafPatternTransformOverride(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: leaf Pattern patternTransform override did not match the equivalent direct Pattern in transformed Marker context paint", channel)
				}
			})
		}
	}
}

// Source: pattern_marker_context_transformed_mixed_unit_phase_render_test.go
// renderTransformedMixedUnitMarkerPattern renders a transformed Marker host
// with one of the mixed Pattern coordinate systems. The Pattern origin is
// parameterized so equivalent origins one tile period apart can be compared.
func renderTransformedMixedUnitMarkerPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="` + origin + `" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed mixed-unit Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertTransformedMixedUnitMarkerPatternHasBandAndGap(t *testing.T, pixels []byte, label string) {
	t.Helper()
	painted, transparent := false, false
	for i := 0; i+3 < len(pixels); i += 4 {
		if pixels[i+3] == 0 {
			transparent = true
		} else if pixels[i] > 240 && pixels[i+1] < 20 && pixels[i+2] < 20 {
			painted = true
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: painted=%v transparent=%v; want visible Pattern band and transparent tile gap", label, painted, transparent)
	}
}

func TestTransformedMixedUnitMarkerPatternPreservesAbsolutePeriodicity(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content, origin, shifted string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
			origin: "-.3", shifted: ".2",
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
			origin: "-1", shifted: "1",
		},
	}
	channels := []struct{name, paint string}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width=".5"`},
	}
	for _, mode := range modes {
		for _, channel := range channels {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				original := renderTransformedMixedUnitMarkerPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, mode.origin)
				shifted := renderTransformedMixedUnitMarkerPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, mode.shifted)
				if !bytes.Equal(original, shifted) {
					t.Fatal("mixed-unit Pattern origins separated by exactly one tile period produced different transformed Marker rasters")
				}
				assertTransformedMixedUnitMarkerPatternHasBandAndGap(t, original, channel.name)
			})
		}
	}
}

// Source: pattern_marker_context_transformed_negative_phase_render_test.go
// renderTransformedMarkerFractionalPatternOrigin applies a composed affine
// host transform to a Marker whose context paint is a fractional-origin
// userSpaceOnUse Pattern. Origins separated by one tile period must remain
// visually equivalent after the transform for both context channels.
func renderTransformedMarkerFractionalPatternOrigin(t *testing.T, hostPaint, markerPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18" viewBox="0 0 24 18">
		<defs>
			<pattern id="phase" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="` + origin + `" y="-.65" width="2.5" height="3.25">
				<rect x="0" y="0" width="1" height="3.25" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(23) skewX(17) scale(1.25 .8)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 18})
	if err != nil {
		t.Fatalf("Render(transformed Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertEquivalentTransformedFractionalPatternOrigins(t *testing.T, hostPaint, markerPaint, label string) {
	t.Helper()
	negativeOrigin := renderTransformedMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "-1.8")
	onePeriodShift := renderTransformedMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "0.7")
	if !bytes.Equal(negativeOrigin, onePeriodShift) {
		t.Fatalf("%s: transformed Pattern origins separated by one 2.5-unit period produced different rasters", label)
	}
	hasPaint := false
	for i := 3; i < len(negativeOrigin); i += 4 {
		if negativeOrigin[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Fatalf("%s: transformed equivalent-origin Pattern render produced no visible pixels", label)
	}
}

func TestTransformedMarkerContextFillPatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentTransformedFractionalPatternOrigins(t, `fill="url(#phase)" stroke="none"`, "context-fill", "transformed context-fill")
}

func TestTransformedMarkerContextStrokePatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentTransformedFractionalPatternOrigins(t, `fill="none" stroke="url(#phase)" stroke-width=".2"`, "context-stroke", "transformed context-stroke")
}

// Source: pattern_marker_context_two_host_clip_render_test.go
// renderTwoHostAxisAlignedMarkerOverflow gives each disjoint host its own
// axis-aligned Marker viewport. The two viewport origins are x=10 and x=30;
// the oversized Marker child also reaches two device pixels to the left.
func renderTwoHostAxisAlignedMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string) []byte {
	t.Helper()
	hostPaint := `fill="url(#leaf)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#leaf)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="44" height="14" viewBox="0 0 44 14">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="leaf" href="#middle"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(4 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
		<g transform="translate(24 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 44, Height: 14})
	if err != nil {
		t.Fatalf("Render(two-host Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTwoHostTransformedHrefMarkerClipsEachExactExteriorStrip(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				hidden := renderTwoHostAxisAlignedMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="hidden"`)
				visible := renderTwoHostAxisAlignedMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="visible"`)
				for _, host := range []struct {
					name string
					left int
				}{
					{name: "first host", left: 10},
					{name: "second host", left: 30},
				} {
					// Each Marker viewport is [left,left+8) x [5,9);
					// its oversized child reaches [left-2,left).
					interiorPaint := false
					for y := 5; y < 9; y++ {
						for x := host.left; x < host.left+8; x++ {
							offset := (y*44 + x) * 4
							if hidden[offset] > 240 && hidden[offset+1] < 20 && hidden[offset+2] < 20 && hidden[offset+3] > 240 {
								interiorPaint = true
							}
						}
					}
					if !interiorPaint {
						t.Fatalf("%s: %s has no opaque red Pattern sample inside its own Marker viewport", channel, host.name)
					}
					visibleExteriorPaint := false
					for y := 5; y < 9; y++ {
						for x := host.left - 2; x < host.left; x++ {
							offset := (y*44 + x) * 4
							if hidden[offset+3] != 0 {
								t.Fatalf("%s: %s hidden overflow leaked at (%d,%d): alpha=%d", channel, host.name, x, y, hidden[offset+3])
							}
							if visible[offset+3] > 0 {
								visibleExteriorPaint = true
							}
						}
					}
					if !visibleExteriorPaint {
						t.Fatalf("%s: %s visible overflow did not paint its own exterior strip", channel, host.name)
					}
				}
			})
		}
	}
}

// Source: pattern_marker_context_unit_combinations_render_test.go
// renderMarkerPatternUnitCombination renders a Marker contextual paint using
// one of the four patternUnits/patternContentUnits combinations. Moving the
// Pattern origin by one complete tile period must preserve the repeated paint.
func renderMarkerPatternUnitCombination(t *testing.T, hostPaint, markerPaint, patternUnits, contentUnits, origin string) []byte {
	t.Helper()
	period := "2.5"
	patternWidth := period
	patternHeight := "4"
	paintWidth := "1"
	paintHeight := "4"
	if patternUnits == "objectBoundingBox" {
		period = "0.5"
		patternWidth = period
		patternHeight = "1"
	}
	if contentUnits == "objectBoundingBox" {
		paintWidth = "0.25"
		paintHeight = "1"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<pattern id="p" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `"
				x="` + origin + `" y="0" width="` + patternWidth + `" height="` + patternHeight + `">
				<rect width="` + paintWidth + `" height="` + paintHeight + `" fill="red"/>
			</pattern>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M2 2 L6 2 L6 6 Z" ` + hostPaint + ` marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(%s/%s origin=%s): %v", patternUnits, contentUnits, origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerPatternUnitPeriodicity(t *testing.T, hostPaint, markerPaint, patternUnits, contentUnits, label string) {
	t.Helper()
	origin := "0"
	shifted := "0"
	if patternUnits == "objectBoundingBox" {
		origin = "-0.2"
		shifted = "0.3" // exactly one 0.5-unit tile period
	} else {
		origin = "-1.8"
		shifted = "0.7" // exactly one 2.5-unit tile period
	}
	a := renderMarkerPatternUnitCombination(t, hostPaint, markerPaint, patternUnits, contentUnits, origin)
	b := renderMarkerPatternUnitCombination(t, hostPaint, markerPaint, patternUnits, contentUnits, shifted)
	if !bytes.Equal(a, b) {
		t.Errorf("%s: shifting Pattern origin by one tile period changed the rendered pixels", label)
	}
	hasPaint := false
	for i := 3; i < len(a); i += 4 {
		if a[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Errorf("%s: rendered Marker contains no visible paint; periodicity comparison would be vacuous", label)
	}
}

func TestMarkerContextFillPatternAllUnitCombinationsArePeriodic(t *testing.T) {
	for _, units := range []struct {
		pattern string
		content string
	}{
		{"userSpaceOnUse", "userSpaceOnUse"},
		{"userSpaceOnUse", "objectBoundingBox"},
		{"objectBoundingBox", "userSpaceOnUse"},
		{"objectBoundingBox", "objectBoundingBox"},
	} {
		name := units.pattern + "/" + units.content
		t.Run(name, func(t *testing.T) {
			assertMarkerPatternUnitPeriodicity(t, `fill="url(#p)" stroke="none"`, "context-fill", units.pattern, units.content, name)
		})
	}
}

func TestMarkerContextStrokePatternAllUnitCombinationsArePeriodic(t *testing.T) {
	for _, units := range []struct {
		pattern string
		content string
	}{
		{"userSpaceOnUse", "userSpaceOnUse"},
		{"userSpaceOnUse", "objectBoundingBox"},
		{"objectBoundingBox", "userSpaceOnUse"},
		{"objectBoundingBox", "objectBoundingBox"},
	} {
		name := units.pattern + "/" + units.content
		t.Run(name, func(t *testing.T) {
			assertMarkerPatternUnitPeriodicity(t, `fill="none" stroke="url(#p)" stroke-width="0.5"`, "context-stroke", units.pattern, units.content, name)
		})
	}
}

// Source: pattern_marker_context_viewport_clip_render_test.go
// renderMarkerContextPatternViewportClip paints an oversized marker child with
// the host's Pattern paint. The marker viewBox is the clipping viewport; the
// painted child extends two units beyond each horizontal edge.
func renderMarkerContextPatternViewportClip(t *testing.T, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerContextFillPatternIsClippedToMarkerViewBox(t *testing.T) {
	defaultOverflow := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", "")
	explicitHidden := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	if !bytes.Equal(defaultOverflow, explicitHidden) {
		t.Fatal("default Marker overflow does not match explicit overflow=hidden for context-fill Pattern")
	}
	foundRed := false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			o := (y*12 + x) * 4
			if defaultOverflow[o] > 240 && defaultOverflow[o+1] < 20 && defaultOverflow[o+2] < 20 && defaultOverflow[o+3] > 240 {
				foundRed = true
			}
		}
	}
	if !foundRed {
		t.Fatal("context-fill Pattern produced no red pixels inside the Marker viewBox")
	}
	for _, p := range [][2]int{{2, 3}, {7, 3}, {6, 2}, {6, 7}} {
		o := (p[1]*12 + p[0]) * 4
		if defaultOverflow[o+3] != 0 {
			t.Fatalf("context-fill Pattern leaked beyond Marker viewBox at (%d,%d): alpha=%d", p[0], p[1], defaultOverflow[o+3])
		}
	}
}

func TestMarkerContextStrokePatternIsClippedToMarkerViewBox(t *testing.T) {
	defaultOverflow := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", "")
	explicitHidden := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	if !bytes.Equal(defaultOverflow, explicitHidden) {
		t.Fatal("default Marker overflow does not match explicit overflow=hidden for context-stroke Pattern")
	}
	foundRed := false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			o := (y*12 + x) * 4
			if defaultOverflow[o] > 240 && defaultOverflow[o+1] < 20 && defaultOverflow[o+2] < 20 && defaultOverflow[o+3] > 240 {
				foundRed = true
			}
		}
	}
	if !foundRed {
		t.Fatal("context-stroke Pattern produced no red pixels inside the Marker viewBox")
	}
	for _, p := range [][2]int{{2, 3}, {7, 3}, {6, 2}, {6, 7}} {
		o := (p[1]*12 + p[0]) * 4
		if defaultOverflow[o+3] != 0 {
			t.Fatalf("context-stroke Pattern leaked beyond Marker viewBox at (%d,%d): alpha=%d", p[0], p[1], defaultOverflow[o+3])
		}
	}
}

func TestMarkerContextFillPatternOverflowVisibleExposesChildOutsideViewBox(t *testing.T) {
	hidden := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	visible := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="visible"`)
	// Pixel (2,3) lies outside the marker viewport but inside the oversized
	// child. The Pattern's 2-unit period makes this sample part of its red band.
	o := (3*12 + 2) * 4
	if hidden[o+3] != 0 {
		t.Fatalf("overflow=hidden exterior control at (2,3) alpha=%d, want 0", hidden[o+3])
	}
	if visible[o] < 240 || visible[o+1] > 20 || visible[o+2] > 20 || visible[o+3] < 240 {
		t.Fatalf("overflow=visible exterior sample at (2,3) = RGBA%v, want opaque red", visible[o:o+4])
	}
}

func TestMarkerContextStrokePatternOverflowVisibleExposesChildOutsideViewBox(t *testing.T) {
	hidden := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	visible := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="visible"`)
	o := (3*12 + 2) * 4
	if hidden[o+3] != 0 {
		t.Fatalf("overflow=hidden exterior control at (2,3) alpha=%d, want 0", hidden[o+3])
	}
	if visible[o] < 240 || visible[o+1] > 20 || visible[o+2] > 20 || visible[o+3] < 240 {
		t.Fatalf("overflow=visible exterior sample at (2,3) = RGBA%v, want opaque red", visible[o:o+4])
	}
}

func renderTransformedMarkerContextOverflow(t *testing.T, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(5 3) rotate(25) scale(1.5 .75)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(transformed marker) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextFillOverflowVisibleChangesViewportClip(t *testing.T) {
	defaultOverflow := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", "")
	hidden := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	visible := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="visible"`)
	if !bytes.Equal(defaultOverflow, hidden) {
		t.Fatal("transformed Marker default overflow differs from explicit hidden (context-fill)")
	}
	if bytes.Equal(hidden, visible) {
		t.Fatal("transformed Marker overflow visible produced no pixels beyond the clipped result (context-fill)")
	}
}

func TestTransformedMarkerContextStrokeOverflowVisibleChangesViewportClip(t *testing.T) {
	defaultOverflow := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", "")
	hidden := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	visible := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="visible"`)
	if !bytes.Equal(defaultOverflow, hidden) {
		t.Fatal("transformed Marker default overflow differs from explicit hidden (context-stroke)")
	}
	if bytes.Equal(hidden, visible) {
		t.Fatal("transformed Marker overflow visible produced no pixels beyond the clipped result (context-stroke)")
	}
}

func assertMarkerViewportContainsPatternBandAndGap(t *testing.T, pixels []byte, label string) {
	t.Helper()
	painted, gap := false, false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			offset := (y*12 + x) * 4
			if pixels[offset+3] == 0 {
				gap = true
			} else if pixels[offset] > 240 && pixels[offset+1] < 20 && pixels[offset+2] < 20 {
				painted = true
			}
		}
	}
	if !painted || !gap {
		t.Fatalf("%s: Marker viewport painted=%v tileGap=%v, want both Pattern band and transparent tile gap", label, painted, gap)
	}
}

func TestMarkerContextFillPatternTileGapSurvivesViewportClipping(t *testing.T) {
	pixels := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	assertMarkerViewportContainsPatternBandAndGap(t, pixels, "context-fill")
}

func TestMarkerContextStrokePatternTileGapSurvivesViewportClipping(t *testing.T) {
	pixels := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	assertMarkerViewportContainsPatternBandAndGap(t, pixels, "context-stroke")
}


// renderTransformedMixedUnitHrefMarkerOverflow combines transformed host
// geometry, mixed Pattern coordinate systems, href inheritance, and the
// Marker viewBox overflow switch. The oversized child makes clipping observable
// without depending on a particular transformed exterior pixel coordinate.
func renderTransformedMixedUnitHrefMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16" viewBox="0 0 20 16">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<pattern id="paint" href="#base"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(7 4) rotate(19) skewX(8) scale(1.2 .9)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(transformed mixed-unit href Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []struct {
			name, hostPaint, markerPaint string
		}{
			{name: "context-fill", hostPaint: `fill="url(#paint)" stroke="none"`, markerPaint: "context-fill"},
			{name: "context-stroke", hostPaint: `fill="none" stroke="url(#paint)" stroke-width=".5"`, markerPaint: "context-stroke"},
		} {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				defaultOverflow := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, "")
				hidden := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, `overflow="hidden"`)
				visible := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, `overflow="visible"`)
				if !bytes.Equal(defaultOverflow, hidden) {
					t.Fatalf("%s: default Marker overflow differs from explicit hidden for mixed-unit href Pattern", channel.name)
				}
				if bytes.Equal(hidden, visible) {
					t.Fatalf("%s: overflow=visible did not change the transformed mixed-unit href Pattern raster", channel.name)
				}
			})
		}
	}
}


// renderTransformedHrefPatternTransformMarkerOverflow combines a three-level
// Pattern href chain and nearest patternTransform override with Marker viewport
// clipping. The direct fixture represents the effective leaf definition.
func renderTransformedHrefPatternTransformMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string, useHref bool) []byte {
	t.Helper()
	patternRef := "direct"
	definitions := `<pattern id="direct" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(3 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>`
	if useHref {
		patternRef = "leaf"
		definitions = `<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(1 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle" patternTransform="translate(3 0)"/>`
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16" viewBox="0 0 20 16">
		<defs>` + definitions + `
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(7 4) rotate(19) skewX(8) scale(1.2 .9)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(transformed href Pattern transform Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				render := func(overflow string, useHref bool) []byte {
					return renderTransformedHrefPatternTransformMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, overflow, useHref)
				}
				directHidden := render(`overflow="hidden"`, false)
				inheritedHidden := render(`overflow="hidden"`, true)
				if !bytes.Equal(directHidden, inheritedHidden) {
					t.Fatalf("%s: leaf transform override through href chain changed clipped Marker raster", channel)
				}
				defaultOverflow := render("", true)
				if !bytes.Equal(defaultOverflow, inheritedHidden) {
					t.Fatalf("%s: default overflow differs from explicit hidden for transformed href Pattern", channel)
				}
				visible := render(`overflow="visible"`, true)
				if bytes.Equal(inheritedHidden, visible) {
					t.Fatalf("%s: overflow=visible did not alter transformed href Pattern raster", channel)
				}
			})
		}
	}
}


// renderAxisAlignedTransformedHrefMarkerOverflow keeps the Marker viewport
// axis-aligned after a non-uniform host transform, so clipping can be checked
// in narrow, deterministic exterior strips rather than by whole-raster change.
func renderAxisAlignedTransformedHrefMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string) []byte {
	t.Helper()
	hostPaint := `fill="url(#leaf)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#leaf)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="leaf" href="#middle"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(4 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render(axis-aligned transformed href Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				hidden := renderAxisAlignedTransformedHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="hidden"`)
				visible := renderAxisAlignedTransformedHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="visible"`)
				// The transformed Marker viewport is [10,18) x [5,9).
				// x=8..9 is inside the oversized child but strictly outside
				// the viewport; x=10..17 is the corresponding interior.
				visibleExteriorPaint := false
				for y := 5; y < 9; y++ {
					for x := 8; x < 10; x++ {
						offset := (y*24 + x) * 4
						if hidden[offset+3] != 0 {
							t.Fatalf("%s: hidden overflow leaked outside viewport at (%d,%d): alpha=%d", channel, x, y, hidden[offset+3])
						}
						if visible[offset+3] > 0 {
							visibleExteriorPaint = true
						}
					}
				}
				if !visibleExteriorPaint {
					t.Fatalf("%s: visible overflow produced no painted samples in the known exterior strip", channel)
				}
				interiorPaint := false
				for y := 5; y < 9; y++ {
					for x := 10; x < 18; x++ {
						offset := (y*24 + x) * 4
						if hidden[offset] > 240 && hidden[offset+1] < 20 && hidden[offset+2] < 20 && hidden[offset+3] > 240 {
							interiorPaint = true
						}
					}
				}
				if !interiorPaint {
					t.Fatalf("%s: hidden overflow has no opaque red Pattern sample inside the transformed Marker viewport", channel)
				}
			})
		}
	}
}

// Source: pattern_marker_context_viewport_percentage_origin_test.go
// userSpaceOnUse Pattern percentages resolve against the active SVG viewport
// extent (24 by 12 in renderMultiHostMarkerPatternFixture). Compare each
// percentage coordinate with its equivalent user-space length through Marker
// context-fill and context-stroke.
func TestMarkerContextPaintUserSpacePatternPercentageOrigin(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name       string
		percentage string
		absolute   string
	}{
		{
			name:       "x percentage uses viewport width",
			percentage: `x="25%" y="0"`,
			absolute:   `x="6" y="0"`,
		},
		{
			name:       "y percentage uses viewport height",
			percentage: `x="0" y="50%"`,
			absolute:   `x="0" y="6"`,
		},
		{
			name:       "both percentage coordinates",
			percentage: `x="25%" y="50%"`,
			absolute:   `x="6" y="6"`,
		},
	}
	makePattern := func(origin string) string {
		return `<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + origin + ` width="4" height="4">
			<rect width="2" height="2" fill="red"/>
		</pattern>`
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderMultiHostMarkerPatternFixture(t, makePattern(tc.percentage), channel.paint)
				absolute := renderMultiHostMarkerPatternFixture(t, makePattern(tc.absolute), channel.paint)
				if !bytes.Equal(percentage, absolute) {
					t.Fatalf("userSpaceOnUse Pattern percentage origin differs from viewport-resolved coordinate (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" viewport-percentage Pattern")
			})
		}
	}
}

// Source: pattern_marker_href_inheritance_test.go
func TestMarkerGeometryUsesMultiLevelHrefDerivedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="base-paint" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="1" height="2" fill="blue"/>
			</pattern>
			<pattern id="middle-paint" href="#base-paint" width="4"/>
			<pattern id="marker-paint" href="#middle-paint"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 4 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="url(#marker-paint)"/>
			</marker>
		</defs>
		<path d="M1 3 L4 3" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := func(x int) bool {
		got := color.NRGBAModel.Convert(img.At(x, 3)).(color.NRGBA)
		return got.B > 200 && got.R < 30 && got.G < 30 && got.A > 240
	}
	if !blue(4) {
		t.Fatal("marker geometry did not render the base Pattern child inherited through the two-level href chain")
	}
	if got := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA); got.A != 0 {
		t.Fatalf("middle Pattern width override was not applied inside marker; x=5 pixel = %#v, want transparent tile gap", got)
	}
}

// Source: pattern_marker_transform_test.go
func TestPatternTransformComposesWithTransformedMarkerPlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="stripe" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="2"
				patternTransform="translate(1 0)">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 4 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="url(#stripe)"/>
			</marker>
		</defs>
		<path d="M2 3 L3 3" transform="translate(1 0)" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := func(x int) bool {
		got := color.NRGBAModel.Convert(img.At(x, 3)).(color.NRGBA)
		return got.R > 200 && got.G < 30 && got.B < 30 && got.A > 240
	}
	if red(4) {
		t.Fatal("Pattern stripe unexpectedly remained at its untransformed marker-local x coordinate")
	}
	if !red(5) {
		t.Fatal("Pattern stripe did not compose with the transformed marker placement")
	}
}

// Source: pattern_marker_units_test.go
func TestPatternPaintUsesMarkerUnitsStrokeWidthScale(t *testing.T) {
	render := func(markerUnits string, markerSize, patternSize, paintedWidth float64) []color.NRGBA {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="paint" patternUnits="userSpaceOnUse" width="%g" height="%g">
					<rect width="%g" height="%g" fill="red"/>
				</pattern>
				<marker id="marker" markerUnits="%s" markerWidth="%g" markerHeight="%g"
					refX="0" refY="0" orient="0">
					<rect width="%g" height="%g" fill="url(#paint)"/>
				</marker>
			</defs>
			<path d="M2 4 L3 4" fill="none" stroke="black" stroke-width="2" marker-end="url(#marker)"/>
		</svg>`, patternSize, patternSize, paintedWidth, patternSize, markerUnits,
			markerSize, markerSize, markerSize, markerSize))
		opts := DefaultOptions()
		opts.Width, opts.Height = 12, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(%s) error = %v", markerUnits, err)
		}
		pixels := make([]color.NRGBA, 0, 12*8)
		for y := 0; y < 8; y++ {
			for x := 0; x < 12; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
			}
		}
		return pixels
	}

	// A strokeWidth marker scales its local geometry by the host stroke width.
	// The userSpaceOnUse fixture spells out the equivalent doubled coordinates.
	got := render("strokeWidth", 2, 1, 0.5)
	want := render("userSpaceOnUse", 4, 2, 1)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Pattern marker pixel %d differs: strokeWidth=%#v userSpaceOnUse equivalent=%#v", i, got[i], want[i])
		}
	}
}
