package svg2image

import (
	"math"
	"testing"
)

func TestPathSubpathPreservesCommandVertices(t *testing.T) {
	paths,err:=parsePathWithTolerance("M0 0 C0 10 10 10 10 0 L20 0",0.05)
	if err!=nil {t.Fatalf("parsePathWithTolerance() error = %v",err)}
	if len(paths)!=1 {t.Fatalf("got %d subpaths, want 1",len(paths))}
	if got,want:=len(paths[0].points),len(paths[0].vertices);got<=want {t.Fatalf("flattened points = %d, command vertices = %d; want curve subdivision",got,want)}
	want:=[]pathPoint{{0,0},{10,0},{20,0}}
	if len(paths[0].vertices)!=len(want) {t.Fatalf("vertices = %#v, want %#v",paths[0].vertices,want)}
	for i,p:=range want {if paths[0].vertices[i]!=p {t.Errorf("vertex %d = %#v, want %#v",i,paths[0].vertices[i],p)}}
}

func TestMarkerAutoOrientationUsesJoinBisector(t *testing.T) {
	points:=[]pathPoint{{0,0},{10,0},{10,10}}
	got:=markerOrientation("auto",points,nil,nil,1,false,1)
	if math.Abs(got-45)>1e-9 {t.Fatalf("join orientation = %v degrees, want 45",got)}
	start:=markerOrientation("auto",points,nil,nil,0,false,0)
	end:=markerOrientation("auto",points,nil,nil,2,false,2)
	if math.Abs(start)>1e-9 || math.Abs(end-90)>1e-9 {t.Fatalf("endpoint orientations = (%v,%v), want (0,90)",start,end)}
	reversed:=markerOrientation("auto-start-reverse",points,nil,nil,0,false,0)
	if math.Abs(reversed-180)>1e-9 {t.Fatalf("auto-start-reverse = %v degrees, want 180",reversed)}
}

func TestMarkerAutoOrientationUsesCurveEndpointTangents(t *testing.T) {
	paths,err:=parsePath("M0 0 C0 10 10 10 10 0")
	if err!=nil {t.Fatal(err)}
	sub:=paths[0]
	start:=markerOrientation("auto",sub.vertices,sub.incoming,sub.outgoing,0,false,0)
	end:=markerOrientation("auto",sub.vertices,sub.incoming,sub.outgoing,1,false,2)
	if math.Abs(start-90)>1e-9 {t.Fatalf("curve start angle = %v, want 90",start)}
	if math.Abs(end+90)>1e-9 {t.Fatalf("curve end angle = %v, want -90",end)}
}

func TestMarkerMidUsesCurveAndLineTangents(t *testing.T) {
	paths,err:=parsePath("M0 0 C0 10 10 10 10 0 L20 0")
	if err!=nil {t.Fatal(err)}
	sub:=paths[0]
	got:=markerOrientation("auto",sub.vertices,sub.incoming,sub.outgoing,1,false,1)
	if math.Abs(got+45)>1e-9 {t.Fatalf("curve/line join angle = %v, want -45",got)}
}

func TestMarkerMidClosedPathStartUsesClosingAndOutgoingTangents(t *testing.T) {
	paths, err := parsePath("M1 1 L5 1 L5 5 Z")
	if err != nil {
		t.Fatalf("parsePath() error = %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("parsed subpaths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, 0, true, 1)
	want := -67.5
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("closed-path start marker angle = %v degrees, want %v", got, want)
	}
}

func TestMarkerEndClosedPathUsesClosingSegmentTangent(t *testing.T) {
	paths, err := parsePath("M1 1 L5 1 L5 5 Z")
	if err != nil {
		t.Fatalf("parsePath() error = %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("parsed subpaths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	last := len(sub.vertices) - 1
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, last, true, 2)
	want := -67.5
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("closed-path end marker angle = %v degrees, want %v", got, want)
	}
}

func TestMarkerStartClosedPathUsesFirstSegmentTangent(t *testing.T) {
	paths, err := parsePath("M1 1 L5 1 L5 5 Z")
	if err != nil {
		t.Fatalf("parsePath() error = %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("parsed subpaths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, 0, true, 0)
	if math.Abs(got+67.5) > 1e-9 {
		t.Fatalf("closed-path start marker angle = %v degrees, want -67.5 from closing/first-segment bisector", got)
	}
	reversed := markerOrientation("auto-start-reverse", sub.vertices, sub.incoming, sub.outgoing, 0, true, 0)
	if math.Abs(reversed-112.5) > 1e-9 {
		t.Fatalf("closed-path auto-start-reverse angle = %v degrees, want 112.5", reversed)
	}
}


func TestParseMarkerAngleSupportsSVGAngleUnits(t *testing.T) {
	tests := []struct {
		name string
		raw string
		want float64
	}{
		{name: "unitless degrees", raw: "45", want: 45},
		{name: "degrees", raw: "90deg", want: 90},
		{name: "gradians", raw: "100grad", want: 90},
		{name: "radians", raw: "1.5707963267948966rad", want: 90},
		{name: "turns", raw: "0.25turn", want: 90},
		{name: "case insensitive unit", raw: "0.5TURN", want: 180},
		{name: "negative radians", raw: "-3.141592653589793rad", want: -180},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseMarkerAngle(tt.raw); math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("parseMarkerAngle(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseMarkerAngleRejectsInvalidAndNonFiniteValues(t *testing.T) {
	for _, raw := range []string{"", "auto", "12foo", "NaN", "Inf", "1e999deg"} {
		if got := parseMarkerAngle(raw); got != 0 {
			t.Errorf("parseMarkerAngle(%q) = %v, want 0 for invalid angle", raw, got)
		}
	}
}


func TestPathSubpathPreservesZeroLengthSegmentVertices(t *testing.T) {
	paths, err := parsePath("M0 0 L10 0 L10 0 L20 0")
	if err != nil { t.Fatalf("parsePath() error = %v", err) }
	if len(paths) != 1 { t.Fatalf("got %d subpaths, want 1", len(paths)) }
	sub := paths[0]
	want := []pathPoint{{0,0},{10,0},{10,0},{20,0}}
	if len(sub.vertices) != len(want) { t.Fatalf("vertices = %#v, want %#v", sub.vertices, want) }
	for i, point := range want {
		if sub.vertices[i] != point { t.Errorf("vertex %d = %#v, want %#v", i, sub.vertices[i], point) }
	}
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, 2, false, 1)
	if math.Abs(got) > 1e-9 { t.Fatalf("zero-length segment marker angle = %v, want 0 degrees", got) }
}

func TestPathSubpathPreservesZeroLengthClosingVertex(t *testing.T) {
	paths, err := parsePath("M0 0 L10 0 L0 0 Z")
	if err != nil { t.Fatalf("parsePath() error = %v", err) }
	sub := paths[0]
	if len(sub.vertices) != 4 || sub.vertices[2] != (pathPoint{0,0}) || sub.vertices[3] != (pathPoint{0,0}) {
		t.Fatalf("vertices = %#v, want explicit return vertex and zero-length close vertex", sub.vertices)
	}
}
