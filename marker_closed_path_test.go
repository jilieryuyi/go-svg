package svg2image

import "testing"

func TestClosedPathMarkerVerticesIncludeClosingPoint(t *testing.T) {
	paths,err:=parsePath("M1 1 L5 1 L5 5 Z")
	if err!=nil {t.Fatalf("parsePath() error = %v",err)}
	if len(paths)!=1 || !paths[0].closed {t.Fatalf("paths = %#v, want one closed subpath",paths)}
	want:=[]pathPoint{{1,1},{5,1},{5,5},{1,1}}
	if len(paths[0].vertices)!=len(want) {t.Fatalf("vertices = %#v, want %#v",paths[0].vertices,want)}
	for i,p:=range want {if paths[0].vertices[i]!=p {t.Errorf("vertex %d = %#v, want %#v",i,paths[0].vertices[i],p)}}
}
