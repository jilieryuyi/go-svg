package svg2image

import (
	"image/color"
	"testing"
)

func TestClipPathCircleClipsRectangle(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
	<defs><clipPath id="round"><circle cx="20" cy="20" r="10"/></clipPath></defs>
	<rect width="40" height="40" fill="red" clip-path="url(#round)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=40
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	center:=color.NRGBAModel.Convert(img.At(20,20)).(color.NRGBA)
	corner:=color.NRGBAModel.Convert(img.At(2,2)).(color.NRGBA)
	if center.R<200||center.A<200{t.Fatalf("clip center should remain painted: %#v",center)}
	if corner.A!=0{t.Fatalf("outside clip should be transparent: %#v",corner)}
}

func TestClipPathSupportsTransformAndCSSProperty(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20" viewBox="0 0 30 20">
	<defs><clipPath id="box"><rect x="0" y="0" width="5" height="10"/></clipPath></defs>
	<rect x="10" y="0" width="20" height="20" fill="blue" style="clip-path:url(#box)" transform="translate(5 0)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(16,5)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(22,5)).(color.NRGBA)
	if inside.B<200{t.Fatalf("transformed clip interior should be blue: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside transformed clip should be transparent: %#v",outside)}
}

func TestClipPathObjectBoundingBoxMapsNormalizedRectangle(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
	<defs><clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath></defs>
	<rect x="10" y="5" width="20" height="10" fill="red" clip-path="url(#half)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(14,10)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(25,10)).(color.NRGBA)
	if inside.R<200||inside.A<200{t.Fatalf("first half of object bbox should be painted: %#v",inside)}
	if outside.A!=0{t.Fatalf("second half should be clipped: %#v",outside)}
}

func TestClipPathObjectBoundingBoxIncludesTargetTransform(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30" viewBox="0 0 40 30">
	<defs><clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath></defs>
	<rect x="2" y="2" width="20" height="10" transform="translate(10 5)" fill="blue" clip-path="url(#half)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=30
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(15,10)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(23,10)).(color.NRGBA)
	if inside.B<200||inside.A<200{t.Fatalf("transformed object interior should be painted: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside transformed bbox clip should be transparent: %#v",outside)}
}

func TestClipPathIgnoresStrokeGeometry(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
	<defs><clipPath id="c"><rect x="5" y="5" width="10" height="10" fill="none" stroke="white" stroke-width="8"/></clipPath></defs>
	<rect width="20" height="20" fill="red" clip-path="url(#c)"/></svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	edge:=color.NRGBAModel.Convert(img.At(3,10)).(color.NRGBA)
	center:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA)
	if edge.A!=0{t.Fatalf("clip stroke must not expand clipping geometry: %#v",edge)}
	if center.A!=0{t.Fatalf("fill=none clip geometry should not paint: %#v",center)}
}

func TestNestedClipPathsIntersect(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20" viewBox="0 0 30 20">
 <defs>
  <clipPath id="outer"><rect x="0" y="0" width="20" height="20" clip-path="url(#inner)"/></clipPath>
  <clipPath id="inner"><rect x="10" y="0" width="20" height="20"/></clipPath>
 </defs>
 <rect width="30" height="20" fill="red" clip-path="url(#outer)"/>
 </svg>`)
 opts:=DefaultOptions();opts.Width=30;opts.Height=20
 img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
 left:=color.NRGBAModel.Convert(img.At(5,10)).(color.NRGBA)
 overlap:=color.NRGBAModel.Convert(img.At(15,10)).(color.NRGBA)
 right:=color.NRGBAModel.Convert(img.At(25,10)).(color.NRGBA)
 if left.A!=0{t.Fatalf("outside nested clip intersection should be transparent: %#v",left)}
 if overlap.R<200||overlap.A<200{t.Fatalf("nested clip intersection should remain painted: %#v",overlap)}
 if right.A!=0{t.Fatalf("outside outer clip should be transparent: %#v",right)}
}

func TestClipPathSelfReferenceFailsClosed(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
 <defs><clipPath id="loop"><rect width="20" height="20" clip-path="url(#loop)"/></clipPath></defs>
 <rect width="20" height="20" fill="red" clip-path="url(#loop)"/>
 </svg>`)
 opts:=DefaultOptions();opts.Width=20;opts.Height=20
 img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
 pixel:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA)
 if pixel.A!=0{t.Fatalf("cyclic clip path must not paint un-clipped geometry: %#v",pixel)}
}

func TestSharedObjectBoundingBoxClipPathUsesEachTargetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<clipPath id="shared" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="0" y="2" width="10" height="12" fill="red" clip-path="url(#shared)"/>
		<rect x="20" y="2" width="16" height="12" fill="blue" clip-path="url(#shared)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 20
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	cases := []struct {
		name string
		point [2]int
		want string
	}{
		{name: "small target interior", point: [2]int{2, 8}, want: "red"},
		{name: "small target clipped half", point: [2]int{7, 8}, want: "transparent"},
		{name: "large target interior", point: [2]int{23, 8}, want: "blue"},
		{name: "large target clipped half", point: [2]int{31, 8}, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 200 || got.A < 200 {
				t.Errorf("%s at %v should be red: %#v", tc.name, tc.point, got)
			}
		case "blue":
			if got.B < 200 || got.A < 200 {
				t.Errorf("%s at %v should be blue: %#v", tc.name, tc.point, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at %v should be transparent: %#v", tc.name, tc.point, got)
			}
		}
	}
}
