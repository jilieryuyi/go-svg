package svg2image

import (
	"strings"
	"testing"
)

// BenchmarkExactPathBoundsManyLineSegments tracks allocations in the
// analytic bounds walker for paths with many repeated line commands.
func BenchmarkExactPathBoundsManyLineSegments(b *testing.B) {
	data := "M0 0 " + strings.Repeat("L1 1 ", 4096)
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := exactPathBounds(data); err != nil {
			b.Fatal(err)
		}
	}
}

func TestExactPathBoundsManyLineSegments(t *testing.T) {
	data := "M0 0 " + strings.Repeat("L1 1 ", 4096)
	got, err := exactPathBounds(data)
	if err != nil {
		t.Fatalf("exactPathBounds: %v", err)
	}
	if !got.valid || got.minX != 0 || got.minY != 0 || got.maxX != 1 || got.maxY != 1 {
		t.Fatalf("unexpected bounds: %#v", got)
	}
}
