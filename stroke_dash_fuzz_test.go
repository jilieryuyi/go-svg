package svg2image

import (
	"math"
	"testing"
)

// FuzzSplitDashRunsRejectsMalformedGeometryWithoutProducingInvalidPoints
// exercises the dash splitter with arbitrary finite paths, zero-length dash
// entries, odd-length patterns, and positive or negative offsets.
func FuzzSplitDashRunsRejectsMalformedGeometryWithoutProducingInvalidPoints(f *testing.F) {
	f.Add([]byte{0, 0, 8, 0, 8, 8, 0, 8, 10, 5, 2})
	f.Add([]byte{1, 2, 3, 4, 0, 2, 2, 0, 255})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 6 {
			return
		}

		pointCount := 2 + int(data[0]%4)
		required := 1 + pointCount*2
		if len(data) <= required {
			return
		}

		points := make([]pathPoint, pointCount)
		for i := range points {
			x := float64(int8(data[1+i*2]))
			y := float64(int8(data[2+i*2]))
			points[i] = pathPoint{x: x, y: y}
		}

		patternStart := required
		patternCount := 1 + int(data[patternStart]%8)
		if len(data) < patternStart+1+patternCount {
			return
		}
		pattern := make([]float64, patternCount)
		for i := range pattern {
			pattern[i] = float64(data[patternStart+1+i] % 16)
		}

		offsetByte := data[len(data)-1]
		offset := float64(int8(offsetByte)) / 2
		closed := data[0]&1 != 0

		runs := splitDashRuns(points, closed, pattern, offset)
		for runIndex, run := range runs {
			if len(run) < 2 {
				t.Fatalf("run %d has fewer than two points: %#v", runIndex, run)
			}
			for pointIndex, point := range run {
				if math.IsNaN(point.x) || math.IsInf(point.x, 0) ||
					math.IsNaN(point.y) || math.IsInf(point.y, 0) {
					t.Fatalf("run %d point %d is non-finite: %#v", runIndex, pointIndex, point)
				}
			}
		}
	})
}
