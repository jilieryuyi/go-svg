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
	got:=markerOrientation("auto",points,1,false,1)
	if math.Abs(got-45)>1e-9 {t.Fatalf("join orientation = %v degrees, want 45",got)}
	start:=markerOrientation("auto",points,0,false,0)
	end:=markerOrientation("auto",points,2,false,2)
	if math.Abs(start)>1e-9 || math.Abs(end-90)>1e-9 {t.Fatalf("endpoint orientations = (%v,%v), want (0,90)",start,end)}
	reversed:=markerOrientation("auto-start-reverse",points,0,false,0)
	if math.Abs(reversed-180)>1e-9 {t.Fatalf("auto-start-reverse = %v degrees, want 180",reversed)}
}
