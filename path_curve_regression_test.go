package svg2image

import "testing"

func assertPathGeometryEqual(t *testing.T, shorthand, explicit string) {
	t.Helper()
	got, err := parsePath(shorthand)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", shorthand, err)
	}
	want, err := parsePath(explicit)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", explicit, err)
	}
	if len(got) != len(want) {
		t.Fatalf("subpath count = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i].closed != want[i].closed {
			t.Fatalf("subpath %d closed = %v, want %v", i, got[i].closed, want[i].closed)
		}
		if len(got[i].points) != len(want[i].points) {
			t.Fatalf("subpath %d point count = %d, want %d", i, len(got[i].points), len(want[i].points))
		}
		for j := range got[i].points {
			if got[i].points[j] != want[i].points[j] {
				t.Fatalf("subpath %d point %d = %#v, want %#v", i, j, got[i].points[j], want[i].points[j])
			}
		}
	}
}

func TestParsePathSmoothCubicReflectsCompatibleControlPoint(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 S30 20 40 10",
		"M0 0 C10 0 10 10 20 10 C30 10 30 20 40 10",
	)
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 s10 10 20 0",
		"M0 0 C10 0 10 10 20 10 c10 0 10 10 20 0",
	)
}

func TestParsePathSmoothQuadraticReflectsCompatibleControlPoint(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 T40 0",
		"M0 0 Q10 20 20 0 Q30 -20 40 0",
	)
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 t20 0",
		"M0 0 Q10 20 20 0 q10 -20 20 0",
	)
}

func TestParsePathNonCurveCommandsBreakSmoothControlHistory(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 L25 10 S35 20 45 10",
		"M0 0 C10 0 10 10 20 10 L25 10 C25 10 35 20 45 10",
	)
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 L25 0 T45 0",
		"M0 0 Q10 20 20 0 L25 0 Q25 0 45 0",
	)
}

func TestParsePathSwitchingCurveFamiliesBreaksSmoothControlHistory(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 Q25 20 30 10 S40 20 50 10",
		"M0 0 C10 0 10 10 20 10 Q25 20 30 10 C30 10 40 20 50 10",
	)
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 C25 0 25 10 30 10 T50 10",
		"M0 0 Q10 20 20 0 C25 0 25 10 30 10 Q30 10 50 10",
	)
}


func TestParsePathRepeatedSmoothCubicParameterGroups(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 S30 20 40 10 50 0 60 10",
		"M0 0 C10 0 10 10 20 10 C30 10 30 20 40 10 C50 10 50 0 60 10",
	)
}

func TestParsePathRepeatedSmoothQuadraticParameterGroups(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 T40 0 60 0",
		"M0 0 Q10 20 20 0 Q30 -20 40 0 Q50 20 60 0",
	)
}

func TestParsePathRelativeRepeatedCurveParameterGroups(t *testing.T) {
	assertPathGeometryEqual(t,
		"m5 5 c5 0 5 5 10 5 5 0 5 5 10 5",
		"M5 5 C10 5 10 10 15 10 C20 10 20 15 25 15",
	)
	assertPathGeometryEqual(t,
		"m5 5 q5 10 10 0 5 -10 10 0",
		"M5 5 Q10 15 15 5 Q20 -5 25 5",
	)
}

func TestParsePathCloseCommandBreaksSmoothCurveHistory(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 Z S30 20 40 10",
		"M0 0 C10 0 10 10 20 10 Z C20 0 30 20 40 10",
	)
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 Z T40 0",
		"M0 0 Q10 20 20 0 Z Q0 0 40 0",
	)
}
