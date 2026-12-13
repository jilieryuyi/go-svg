package svg2image

import (
	"math"
	"testing"
)

// FuzzParsePathProducesFiniteBoundedGeometry guards the path tokenizer,
// command interpreter, curve flatteners, and arc conversion against malformed
// and adversarial path data. Successful parses must be deterministic and
// produce only finite coordinates within the renderer's geometry budget.
func FuzzParsePathProducesFiniteBoundedGeometry(f *testing.F) {
	for _, seed := range []string{
		"M0 0L10 10Z",
		"M1e2,-2.5e-1 C0 10 10 10 10 0 S20 -10 30 0",
		"M0 0 Q10 20 20 0 T40 0",
		"M0 0 A10 5 30 0 1 20 10",
		"M0 0 a0 5 0 0 1 10 10",
		"M0,0L1,,2",
		"M0 0 C1 2 3 4",
		"M0 0 A1 1 0 2 0 4 4",
		"1e999",
		"M0 0" + string(make([]byte, 1024)),
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data string) {
		if len(data) > 1<<16 {
			return
		}

		paths, err := parsePathWithTolerance(data, 0.5)
		if err != nil {
			return
		}
		again, err := parsePathWithTolerance(data, 0.5)
		if err != nil {
			t.Fatalf("second parse rejected previously accepted path: %v", err)
		}
		if len(paths) != len(again) {
			t.Fatalf("non-deterministic subpath count: %d != %d", len(paths), len(again))
		}

		total := 0
		for i, path := range paths {
			if path.closed != again[i].closed || len(path.points) != len(again[i].points) {
				t.Fatalf("non-deterministic subpath %d", i)
			}
			total += len(path.points)
			if total > maxSVGPathPoints {
				t.Fatalf("path point budget exceeded: %d", total)
			}
			for j, point := range path.points {
				if math.IsNaN(point.x) || math.IsNaN(point.y) ||
					math.IsInf(point.x, 0) || math.IsInf(point.y, 0) {
					t.Fatalf("non-finite point at subpath %d point %d: %#v", i, j, point)
				}
				if point != again[i].points[j] {
					t.Fatalf("non-deterministic point at subpath %d point %d: %#v != %#v", i, j, point, again[i].points[j])
				}
			}
		}
	})
}
