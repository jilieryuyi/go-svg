package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedSVGViewBoxAppliesViewportAndAspectRatio(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<svg x="20" y="30" width="40" height="20" viewBox="0 0 10 10">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 100})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R: 255, A: 255}
	for _, point := range []struct{x,y int; want color.RGBA}{
		{35,35,red}, {45,35,red}, {35,45,red}, {25,35,color.RGBA{}}, {55,35,color.RGBA{}}, {35,55,color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestNestedSVGWithoutViewBoxTranslatesChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50">
		<svg x="12" y="14" width="20" height="20"><rect width="5" height="5" fill="blue"/></svg>
	</svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(13, 15); got != (color.RGBA{B:255,A:255}) {
		t.Fatalf("translated child pixel = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(2, 2); got != (color.RGBA{}) {
		t.Fatalf("untranslated pixel = %#v, want transparent", got)
	}
}

func TestNestedSVGClipsOverflowingChildrenToViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50">
		<svg x="10" y="10" width="10" height="10"><rect x="-5" y="-5" width="20" height="20" fill="red"/></svg>
	</svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255,A:255}
	if got:=img.RGBAAt(12,12); got!=red { t.Fatalf("inside viewport = %#v, want %#v",got,red) }
	for _,p:=range [][2]int{{7,12},{20,12},{12,7},{12,20}} {
		if got:=img.RGBAAt(p[0],p[1]); got!=(color.RGBA{}) { t.Errorf("pixel outside viewport (%d,%d) = %#v, want transparent",p[0],p[1],got) }
	}
}

func TestNestedSVGOverflowVisibleDoesNotClipChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" width="10" height="10" overflow="visible"><rect x="-5" y="-5" width="20" height="20" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(7, 12); got != (color.RGBA{B:255,A:255}) { t.Fatalf("overflow-visible pixel = %#v, want opaque blue", got) }
}

func TestNestedSVGViewBoxWithoutExplicitSizeStillClipsOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" viewBox="0 0 10 10"><rect x="-5" y="-5" width="20" height="20" fill="green"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	green := color.RGBA{G:128,A:255}
	if got:=img.RGBAAt(12,12); got!=green { t.Fatalf("inside viewBox viewport = %#v, want %#v",got,green) }
	if got:=img.RGBAAt(7,12); got!=(color.RGBA{}) { t.Fatalf("outside viewBox viewport = %#v, want transparent",got) }
}

func TestNestedSVGPercentageDimensionsUseParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" width="50%" height="50%"><rect x="-5" y="-5" width="40" height="40" fill="red"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255,A:255}
	if got:=img.RGBAAt(12,12); got!=red { t.Fatalf("inside percentage viewport = %#v, want %#v",got,red) }
	if got:=img.RGBAAt(36,20); got!=(color.RGBA{}) { t.Fatalf("outside 50%% viewport = %#v, want transparent",got) }
}

func TestNestedSVGPercentageOriginUsesParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="50%" y="25%" width="20" height="20"><rect width="10" height="10" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	blue := color.RGBA{B:255,A:255}
	if got := img.RGBAAt(51, 21); got != blue { t.Fatalf("percentage-origin child = %#v, want %#v", got, blue) }
	if got := img.RGBAAt(1, 1); got != (color.RGBA{}) { t.Fatalf("untranslated pixel = %#v, want transparent", got) }
}

func TestNestedSVGPercentageOriginClipsAtTranslatedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="50%" y="25%" width="20" height="20"><rect x="-5" y="-5" width="30" height="30" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	blue := color.RGBA{B:255,A:255}
	for _, point := range []struct{x,y int; want color.RGBA}{
		{51,21,blue}, {69,39,blue},
		{49,21,color.RGBA{}}, {70,21,color.RGBA{}},
		{51,19,color.RGBA{}}, {51,40,color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}
