package svg2image

import (
	"math"
	"testing"
)

func TestMarkerReferenceCoordinateSupportsSVG2Keywords(t *testing.T) {
	tests := []struct {
		name string
		raw string
		extent float64
		want float64
	}{
		{name:"left",raw:"left",extent:12,want:0},
		{name:"center x",raw:"center",extent:12,want:6},
		{name:"right",raw:"right",extent:12,want:12},
		{name:"top",raw:"top",extent:8,want:0},
		{name:"center y",raw:"center",extent:8,want:4},
		{name:"bottom",raw:"bottom",extent:8,want:8},
		{name:"percentage",raw:"25%",extent:12,want:3},
		{name:"numeric",raw:"2.5",extent:12,want:2.5},
		{name:"invalid fallback",raw:"invalid",extent:12,want:7},
	}
	for _,tt:=range tests {
		t.Run(tt.name,func(t *testing.T) {
			if got:=markerReferenceCoordinate(tt.raw,tt.extent,7); math.Abs(got-tt.want)>1e-9 {
				t.Fatalf("markerReferenceCoordinate(%q,%v)=%v, want %v",tt.raw,tt.extent,got,tt.want)
			}
		})
	}
}
