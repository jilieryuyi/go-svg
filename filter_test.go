package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterOffsetMovesSourceGraphic(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs><filter id="f"><feOffset dx="3" dy="2"/></filter></defs>
		<rect x="1" y="1" width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=12,12
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(4,3);got.R<240||got.A<240{t.Fatalf("offset output pixel = %#v",got)}
	if got:=img.RGBAAt(1,1);got.A!=0{t.Fatalf("original source position should be transparent, got %#v",got)}
}

func TestSVGFilterGaussianBlurSoftensEdges(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs><filter id="f"><feGaussianBlur stdDeviation="1"/></filter></defs>
		<rect x="6" y="6" width="4" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,16
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	center:=img.RGBAAt(8,8);edge:=img.RGBAAt(5,8)
	if center.B<100||center.A==0{t.Fatalf("blur center = %#v",center)}
	if edge.A==0||edge.A>=center.A{t.Fatalf("blur edge alpha = %d, center alpha = %d; want a soft partial edge",edge.A,center.A)}
}

func TestSVGFilterPrimitivesChainInDocumentOrder(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs><filter id="f"><feOffset dx="2"/><feOffset dy="3"/></filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="green" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,16
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(3,4);got.G<100||got.A<240{t.Fatalf("chained filter output = %#v",got)}
	if got:=img.RGBAAt(3,1);got.A!=0{t.Fatalf("intermediate location should be transparent, got %#v",got)}
}

func TestSVGFilterRejectsUnsupportedPrimitives(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feTurbulence/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);!errors.Is(err,ErrUnsupportedElement){t.Fatalf("Render error = %v, want ErrUnsupportedElement",err)}
}

func TestSVGFilterRejectsInvalidBlurDeviation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feGaussianBlur stdDeviation="-1"/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("negative blur deviation should be rejected")}
}

func TestSVGFilterRejectsUnboundedBlurDeviation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feGaussianBlur stdDeviation="65"/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("blur deviation above the configured bound should be rejected")}
}

func TestSVGFilterFloodCreatesConfiguredColorAndOpacity(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood flood-color="#00ff00" flood-opacity="0.5"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.G<240||got.A<120||got.A>136{t.Fatalf("flood result = %#v, want green with about 50%% alpha",got)}
}

func TestSVGFilterFloodDefaultsToBlack(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R>5||got.G>5||got.B>5||got.A<240{t.Fatalf("default flood result = %#v, want opaque black",got)}
}

func TestSVGFilterGaussianScratchSurfaceUsesTemporaryBudget(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,2,2))
	filter:=&svgNode{name:"filter",attrs:map[string]string{"id":"f"},children:[]*svgNode{{name:"feGaussianBlur",attrs:map[string]string{"stdDeviation":"1"}}}}
	node:=&svgNode{name:"rect",attrs:map[string]string{"width":"2","height":"2","fill":"red"}}
	ids:=map[string]*svgNode{"f":filter}
	budget:=&temporarySurfaceBudget{usedPixels:maxTemporarySurfacePixels-8}
	parent:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}
	err:=applySVGFilter(dst,node,parent,identity(),nil,nil,ids,make(map[string]bool),make(map[string]bool),budget,"f")
	if !errors.Is(err,ErrTemporaryPixelLimit){t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit",err)}
	if budget.usedPixels!=maxTemporarySurfacePixels-8{t.Fatalf("temporary budget after failed filter = %d, want restored reservation",budget.usedPixels)}
}

func TestSVGFilterBlendUsesNamedIntermediateResult(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood flood-color="lime" result="paint"/><feBlend in="SourceGraphic" in2="paint" mode="multiply"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R>8||got.G>8||got.B>8||got.A<240{t.Fatalf("multiply blend = %#v, want opaque black",got)}
}

func TestSVGFilterCompositeInUsesNamedIntermediateResult(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood flood-color="white" flood-opacity="0.5" result="mask"/><feComposite in="SourceGraphic" in2="mask" operator="in"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R<240||got.A<120||got.A>136{t.Fatalf("composite in result = %#v, want red at half alpha",got)}
}

func TestSVGFilterRejectsUnknownNamedInput(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feOffset in="missing" dx="1"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("unresolved filter input should be rejected")}
}

func TestSVGFilterReferenceCycleTerminates(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><rect width="2" height="2" fill="red" filter="url(#f)"/></filter></defs>
		<rect width="8" height="8" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("cyclic filter reference should be rejected")}
}

func TestSVGFilterMergeComposesNamedResultsInOrder(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="red" result="redLayer"/>
			<feFlood flood-color="blue" flood-opacity="0.5" result="blueLayer"/>
			<feMerge><feMergeNode in="redLayer"/><feMergeNode in="blueLayer"/></feMerge>
		</filter></defs>
		<rect width="8" height="8" fill="white" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R<115||got.R>140||got.B<115||got.B>140||got.A<240{t.Fatalf("merge result = %#v, want opaque red/blue mix",got)}
}

func TestSVGFilterSourceAlphaCanBeUsedAsPrimitiveInput(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feComposite in="SourceGraphic" in2="SourceAlpha" operator="in"/></filter></defs>
		<rect width="8" height="8" fill="red" opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R<240||got.A<55||got.A>75{t.Fatalf("SourceAlpha composite = %#v, want red at roughly quarter alpha",got)}
}

func TestSVGFilterReleasesSourceWhenPrimitiveInputFails(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,2,2))
	filter:=&svgNode{name:"filter",attrs:map[string]string{"id":"f"},children:[]*svgNode{{name:"feOffset",attrs:map[string]string{"in":"missing","dx":"1"}}}}
	node:=&svgNode{name:"rect",attrs:map[string]string{"width":"2","height":"2","fill":"red"}}
	budget:=&temporarySurfaceBudget{}
	parent:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}
	err:=applySVGFilter(dst,node,parent,identity(),nil,nil,map[string]*svgNode{"f":filter},make(map[string]bool),make(map[string]bool),budget,"f")
	if err==nil{t.Fatal("unresolved input should fail")}
	if budget.usedPixels!=0{t.Fatalf("temporary budget leaked %d pixels after filter error",budget.usedPixels)}
}

func TestSVGFilterRegionClipsObjectBoundingBoxOutput(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs><filter id="f" x="0" y="0" width="50%" height="100%"><feOffset dx="0"/></filter></defs><rect x="2" y="1" width="6" height="4" fill="red" filter="url(#f)"/></svg>`)
 opts:=DefaultOptions();opts.Width,opts.Height=12,8;img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
 if got:=img.RGBAAt(4,2);got.A<240{t.Fatalf("inside objectBoundingBox filter region = %#v",got)}
 if got:=img.RGBAAt(6,2);got.A!=0{t.Fatalf("outside objectBoundingBox filter region should be transparent, got %#v",got)}
}

func TestSVGFilterRegionClipsUserSpaceOutput(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs><filter id="f" filterUnits="userSpaceOnUse" x="2" y="1" width="4" height="4"><feOffset dx="0"/></filter></defs><rect x="2" y="1" width="8" height="4" fill="blue" filter="url(#f)"/></svg>`)
 opts:=DefaultOptions();opts.Width,opts.Height=12,8;img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
 if got:=img.RGBAAt(4,2);got.B<240||got.A<240{t.Fatalf("inside userSpaceOnUse filter region = %#v",got)}
 if got:=img.RGBAAt(7,2);got.A!=0{t.Fatalf("outside userSpaceOnUse filter region should be transparent, got %#v",got)}
}


func TestSVGFilterPrimitiveRegionClipsObjectBoundingBoxOutput(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs><filter id="f" primitiveUnits="objectBoundingBox"><feFlood flood-color="red" x="0" y="0" width="0.5" height="1"/></filter></defs>
		<rect x="2" y="1" width="6" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(3, 2); got.R < 240 || got.A < 240 { t.Fatalf("inside objectBoundingBox primitive region = %#v", got) }
	if got := img.RGBAAt(6, 2); got.A != 0 { t.Fatalf("outside objectBoundingBox primitive region should be transparent, got %#v", got) }
}

func TestSVGFilterPrimitiveRegionClipsUserSpaceOutput(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs><filter id="f" primitiveUnits="userSpaceOnUse"><feFlood flood-color="lime" x="2" y="1" width="4" height="4"/></filter></defs>
		<rect x="2" y="1" width="8" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(4, 2); got.G < 240 || got.A < 240 { t.Fatalf("inside user-space primitive region = %#v", got) }
	if got := img.RGBAAt(7, 2); got.A != 0 { t.Fatalf("outside user-space primitive region should be transparent, got %#v", got) }
}

func TestSVGFilterPrimitiveRegionRejectsUnsupportedUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" primitiveUnits="screenPixels"><feFlood x="0" width="1"/></filter></defs>
		<rect width="8" height="8" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
	if _, err := Render(src, opts); err == nil { t.Fatal("unsupported primitiveUnits should be rejected") }
}
