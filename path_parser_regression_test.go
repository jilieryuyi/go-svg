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


func TestParsePathRelativeMovetoPairsUseImplicitLineto(t *testing.T) {
	paths, err := parsePath("m10 10 5 0 0 5")
	if err != nil {
		t.Fatalf("parsePath: %v", err)
	}
	want := []pathPoint{{10, 10}, {15, 10}, {15, 15}}
	if len(paths) != 1 || len(paths[0].points) != len(want) {
		t.Fatalf("parsed paths = %#v, want one subpath with %#v", paths, want)
	}
	for i := range want {
		if paths[0].points[i] != want[i] {
			t.Fatalf("point %d = %#v, want %#v", i, paths[0].points[i], want[i])
		}
	}
}

func TestParsePathRelativeMovetoAfterCloseStartsAtSubpathOrigin(t *testing.T) {
	paths, err := parsePath("M10 10 L20 10 Z m2 3")
	if err != nil {
		t.Fatalf("parsePath: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("got %d subpaths, want 2: %#v", len(paths), paths)
	}
	if !paths[0].closed {
		t.Fatal("first subpath should be closed")
	}
	if len(paths[1].points) != 1 {
		t.Fatalf("second subpath points = %#v, want one point", paths[1].points)
	}
	want := pathPoint{12, 13}
	if got := paths[1].points[0]; got != want {
		t.Fatalf("second subpath starts at %#v, want %#v", got, want)
	}
}
