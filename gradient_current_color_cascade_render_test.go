package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGGradientStopColorCurrentColorRespectsImportantCascade(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="blue" style="stop-color:currentColor !important; stop-color:blue"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="#8040c0"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("gradient stop-color currentColor !important did not win the declaration cascade")
	}
}

func TestSVGGradientStopColorInitialAndUnsetUseBlackInitialValue(t *testing.T) {
	for _, keyword := range []string{"initial", "unset"} {
		t.Run(keyword, func(t *testing.T) {
			got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="`+keyword+`"/>`)
			want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="black"/>`)
			if !bytes.Equal(got, want) {
				t.Fatalf("stop-color:%s differs from its black initial value", keyword)
			}
		})
	}
}

func TestSVGGradientCurrentColorKeepsStopOpacityCascade(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="currentColor" stop-opacity="1" style="stop-opacity:0.25"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="#8040c0" stop-opacity="0.25"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("currentColor stop parsing changed stop-opacity style handling")
	}
}
