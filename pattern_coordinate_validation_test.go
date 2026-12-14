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
