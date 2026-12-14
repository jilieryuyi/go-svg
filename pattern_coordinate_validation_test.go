package svg2image

import "testing"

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
		{"user space percentage without viewport", "25%", "userSpaceOnUse", 0, false},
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
