package svg2image

import "testing"

func TestParsePathAcceptsCompactNumberSeparators(t *testing.T) {
	tests := []struct {
		name string
		data string
		want pathPoint
	}{
		{
			name: "sign separates adjacent coordinates",
			data: "M10-5L.5.6",
			want: pathPoint{x: 0.5, y: 0.6},
		},
		{
			name: "exponent followed by signed coordinate",
			data: "M1e2-3e1",
			want: pathPoint{x: 100, y: -30},
		},
		{
			name: "adjacent arc flags and coordinate",
			data: "M0 0A10 10 0 0110 20",
			want: pathPoint{x: 10, y: 20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.data)
			if err != nil {
				t.Fatalf("parsePath(%q) returned error: %v", tt.data, err)
			}
			if len(paths) == 0 || len(paths[len(paths)-1].points) == 0 {
				t.Fatalf("parsePath(%q) returned no geometry", tt.data)
			}
			got := paths[len(paths)-1].points[len(paths[len(paths)-1].points)-1]
			if got != tt.want {
				t.Fatalf("final point = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestTokenizePathRejectsMalformedCommaSeparators(t *testing.T) {
	for _, data := range []string{
		",M0 0",
		"M0 0,",
		"M0,,0",
		"M0 , L1 1",
		"M0 0,L1 1",
		"M0 0L1, Z",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := tokenizePath(data); err == nil {
				t.Fatalf("tokenizePath(%q) unexpectedly accepted malformed separators", data)
			}
		})
	}
}
