package svg2image

import (
	"math"
	"testing"
)

func TestPatternCoordinateStrictGrammar(t *testing.T) {
	tests := []struct {
		name, raw, units string
		want float64
		ok bool
	}{
		{"plain user unit", "12", "userSpaceOnUse", 12, true},
		{"physical user unit", "1in", "userSpaceOnUse", 96, true},
		{"bbox percentage", "25%", "objectBoundingBox", .25, true},
		{"bbox number", ".5", "objectBoundingBox", .5, true},
		{"malformed suffix", "2junk", "userSpaceOnUse", 0, false},
		{"trailing number", "2 3", "userSpaceOnUse", 0, false},
		{"user space percentage requires viewport context", "25%", "userSpaceOnUse", 0, false},
		{"bbox physical unit", "1in", "objectBoundingBox", 0, false},
		{"incomplete exponent", "1e", "userSpaceOnUse", 0, false},
		{"non-finite", "1e999", "userSpaceOnUse", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateStrict(tt.raw, tt.units)
			if ok != tt.ok {
				t.Fatalf("parsePatternCoordinateStrict(%q, %q) ok = %v, want %v", tt.raw, tt.units, ok, tt.ok)
			}
			if ok && got != tt.want {
				t.Fatalf("parsePatternCoordinateStrict(%q, %q) = %v, want %v", tt.raw, tt.units, got, tt.want)
			}
		})
	}
}

func TestMalformedPatternCoordinateDoesNotFallBackToOrigin(t *testing.T) {
	tests := []struct {
		name, attrs string
	}{
		{"x", `x="2junk" y="0" width="4" height="4"`},
		{"y", `x="0" y="2junk" width="4" height="4"`},
		{"width", `x="0" y="0" width="4junk" height="4"`},
		{"height", `x="0" y="0" width="4" height="4junk"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" ` + tt.attrs + `>
					<rect width="4" height="4" fill="red"/>
				</pattern></defs>
				<rect width="8" height="8" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 2); got.A != 0 {
				t.Fatalf("malformed pattern %s coordinate unexpectedly painted: %#v", tt.name, got)
			}
		})
	}
}


func TestPatternUserSpacePercentagesUseViewportOriginAndSize(t *testing.T) {
	tests := []struct {
		name, raw        string
		origin, extent   float64
		positional       bool
		want             float64
	}{
		{"x percentage includes viewport origin", "10%", 10, 20, true, 12},
		{"y percentage includes viewport origin", "20%", 20, 10, true, 22},
		{"width percentage uses viewport width", "50%", 0, 20, false, 10},
		{"height percentage uses viewport height", "50%", 0, 10, false, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateInViewport(tt.raw, "userSpaceOnUse", tt.origin, tt.extent, tt.positional)
			if !ok || got != tt.want {
				t.Fatalf("parsePatternCoordinateInViewport(%q) = %v, %v; want %v, true", tt.raw, got, ok, tt.want)
			}
		})
	}
}

func TestUserSpacePatternPercentagesRenderAgainstRootViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="10 20 20 10">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="10%" y="20%" width="50%" height="50%">
				<rect width="5" height="2.5" fill="red"/>
			</pattern>
		</defs>
		<rect x="10" y="20" width="20" height="10" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("percentage-positioned pattern did not start at viewport-relative (12,22): %#v", got)
	}
	if got := img.RGBAAt(11, 2); got.A != 0 {
		t.Fatalf("pattern content should leave the second half of its 10-unit tile transparent: %#v", got)
	}
	if got := img.RGBAAt(2, 5); got.A != 0 {
		t.Fatalf("pattern content should leave the second half of its 5-unit tile transparent: %#v", got)
	}
}

func TestPatternViewportPercentageBoundaryValues(t *testing.T) {
	tests := []struct {
		name string
		raw, units string
		origin, extent float64
		positional bool
		want float64
		ok bool
	}{
		{name: "negative positional percentage", raw: "-25%", units: "userSpaceOnUse", origin: 10, extent: 20, positional: true, want: 5, ok: true},
		{name: "percentage above one hundred", raw: "150%", units: "userSpaceOnUse", extent: 20, want: 30, ok: true},
		{name: "large but finite percentage", raw: "1000000%", units: "userSpaceOnUse", extent: 20, want: 200000, ok: true},
		{name: "percentage multiplication overflow", raw: "1e308%", units: "userSpaceOnUse", extent: 20, ok: false},
		{name: "positional addition overflow", raw: "100%", units: "userSpaceOnUse", origin: math.MaxFloat64, extent: 20, positional: true, ok: false},
		{name: "zero viewport extent", raw: "50%", units: "userSpaceOnUse", extent: 0, ok: false},
		{name: "negative viewport extent", raw: "50%", units: "userSpaceOnUse", extent: -1, ok: false},
		{name: "percentage is not valid for object bounding box viewport resolver", raw: "50%", units: "objectBoundingBox", extent: 20, ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateInViewport(tt.raw, tt.units, tt.origin, tt.extent, tt.positional)
			if ok != tt.ok {
				t.Fatalf("parsePatternCoordinateInViewport(%q) ok=%v, want %v (value %v)", tt.raw, ok, tt.ok, got)
			}
			if ok && math.Abs(got-tt.want) > 1e-9*math.Max(1, math.Abs(tt.want)) {
				t.Fatalf("parsePatternCoordinateInViewport(%q)=%v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}


func FuzzParsePatternCoordinateStrict(f *testing.F) {
	for _, seed := range []struct {
		raw, units string
	}{
		{"0", "userSpaceOnUse"},
		{"-12.5px", "userSpaceOnUse"},
		{"25%", "objectBoundingBox"},
		{"1e308", "userSpaceOnUse"},
		{"1e999", "userSpaceOnUse"},
		{"1e", "userSpaceOnUse"},
		{"2junk", "userSpaceOnUse"},
		{"", "objectBoundingBox"},
		{"100%", "userSpaceOnUse"},
		{"NaN", "userSpaceOnUse"},
	} {
		f.Add(seed.raw, seed.units)
	}

	f.Fuzz(func(t *testing.T, raw, units string) {
		// Keep the fuzz target focused on parser behavior rather than allowing
		// arbitrarily large strings to dominate the test process.
		if len(raw) > 4096 || len(units) > 64 {
			t.Skip()
		}
		value, ok := parsePatternCoordinateStrict(raw, units)
		if ok && (math.IsNaN(value) || math.IsInf(value, 0)) {
			t.Fatalf("parser accepted non-finite value %v for raw=%q units=%q", value, raw, units)
		}
		if ok && units != "userSpaceOnUse" && units != "objectBoundingBox" {
			t.Fatalf("parser accepted unknown coordinate units %q for raw=%q", units, raw)
		}
	})
}

func FuzzParsePatternCoordinateInViewportFinite(f *testing.F) {
	f.Add("50%", "userSpaceOnUse", 10.0, 20.0, true)
	f.Add("-25%", "userSpaceOnUse", -100.0, 400.0, false)
	f.Add("1e308%", "userSpaceOnUse", 0.0, 20.0, true)
	f.Add("12px", "userSpaceOnUse", 0.0, 100.0, false)
	f.Add("NaN%", "userSpaceOnUse", 0.0, 10.0, true)

	f.Fuzz(func(t *testing.T, raw, units string, origin, extent float64, positional bool) {
		if len(raw) > 4096 || len(units) > 64 {
			t.Skip()
		}
		value, ok := parsePatternCoordinateInViewport(raw, units, origin, extent, positional)
		if ok && (math.IsNaN(value) || math.IsInf(value, 0)) {
			t.Fatalf("viewport parser accepted non-finite result %v: raw=%q units=%q origin=%v extent=%v positional=%v",
				value, raw, units, origin, extent, positional)
		}
	})
}
