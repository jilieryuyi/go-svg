package svg2image

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
)

// applySVGFilter renders an element into an isolated surface and evaluates
// supported filter primitives in document order under the shared pixel budget.
func applySVGFilter(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget, ref string) error {
	filter := ids[ref]
	if filter == nil || filter.name != "filter" { return fmt.Errorf("%w: filter reference", ErrUnsupportedElement) }
	layer, release, err := budget.allocate(dst.Bounds())
	if err != nil { return err }
	defer release()
	clone := *n
	clone.attrs = make(map[string]string, len(n.attrs))
	for key, value := range n.attrs { if key != "filter" { clone.attrs[key] = value } }
	if raw, ok := clone.attrs["style"]; ok {
		decls := cssDeclarations(raw); delete(decls, "filter")
		var kept []string
		for key, value := range decls { kept = append(kept, key+":"+value) }
		clone.attrs["style"] = strings.Join(kept, ";")
	}
	if err := renderNode(layer, &clone, parent, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil { return err }
	current := layer
	currentRelease := func() {}
	defer func(){ currentRelease() }()
	primitiveCount := 0
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" { continue }
		primitiveCount++
		if primitiveCount > 32 { return ErrDocumentTooComplex }
		var next *image.RGBA
		var nextRelease func()
		switch primitive.name {
		case "feGaussianBlur":
			sigmaX, sigmaY, e := parseFilterDeviation(primitive.attrs["stdDeviation"]); if e != nil { return e }
			if sigmaX > 64 || sigmaY > 64 { return fmt.Errorf("SVG filter blur deviation exceeds limit") }
			next, nextRelease, err = budget.allocate(dst.Bounds()); if err != nil { return err }
			temp, releaseTemp, tempErr := budget.allocate(dst.Bounds())
			if tempErr != nil { nextRelease(); return tempErr }
			gaussianBlurRGBA(next, temp, current, sigmaX, sigmaY)
			releaseTemp()
		case "feOffset":
			dx, e := parseFilterNumber(primitive.attrs["dx"], 0); if e != nil { return e }
			dy, e := parseFilterNumber(primitive.attrs["dy"], 0); if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 { return fmt.Errorf("SVG filter offset exceeds viewport limit") }
			next, nextRelease, err = budget.allocate(dst.Bounds()); if err != nil { return err }
			offsetRGBA(next, current, int(math.Round(dx)), int(math.Round(dy)))
		case "feFlood":
			floodColorRaw := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColorRaw) == "" { floodColorRaw = "black" }
			floodColor := parseColor(floodColorRaw)
			if floodColor == nil { return fmt.Errorf("invalid SVG feFlood flood-color") }
			opacity, e := parseFilterNumber(nodeProperty(primitive, "flood-opacity"), 1); if e != nil { return e }
			opacity = math.Max(0, math.Min(1, opacity))
			next, nextRelease, err = budget.allocate(dst.Bounds()); if err != nil { return err }
			nrgba := color.NRGBAModel.Convert(floodColor).(color.NRGBA)
			nrgba.A = uint8(math.Round(float64(nrgba.A)*opacity))
			for y:=dst.Bounds().Min.Y;y<dst.Bounds().Max.Y;y++ { for x:=dst.Bounds().Min.X;x<dst.Bounds().Max.X;x++ { blend(next,x,y,nrgba) } }
		default:
			return fmt.Errorf("%w: filter primitive %s", ErrUnsupportedElement, primitive.name)
		}
		currentRelease()
		current, currentRelease = next, nextRelease
	}
	for y:=dst.Bounds().Min.Y;y<dst.Bounds().Max.Y;y++ { for x:=dst.Bounds().Min.X;x<dst.Bounds().Max.X;x++ {
		i:=current.PixOffset(x,y); a:=current.Pix[i+3]; if a==0 {continue}
		blend(dst,x,y,color.NRGBA{R:uint8(min(255,uint32(current.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(current.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(current.Pix[i+2])*255/uint32(a))),A:a})
	} }
	return nil
}

func parseFilterNumber(raw string, fallback float64) (float64,error) {
	raw=strings.TrimSpace(raw); if raw=="" {return fallback,nil}
	v,err:=strconv.ParseFloat(raw,64); if err!=nil||math.IsNaN(v)||math.IsInf(v,0) {return 0,fmt.Errorf("invalid SVG filter number %q",raw)}
	return v,nil
}
func parseFilterDeviation(raw string) (float64,float64,error) {
	fields:=strings.Fields(strings.ReplaceAll(raw,","," ")); if len(fields)==0{return 0,0,nil}; if len(fields)>2{return 0,0,fmt.Errorf("invalid feGaussianBlur stdDeviation")}
	x,err:=parseFilterNumber(fields[0],0);if err!=nil{return 0,0,err};y:=x
	if len(fields)==2 {y,err=parseFilterNumber(fields[1],0);if err!=nil{return 0,0,err}}
	if x<0||y<0{return 0,0,fmt.Errorf("negative feGaussianBlur stdDeviation")}
	return x,y,nil
}
func gaussianKernel(sigma float64) []float64 {
	if sigma<=0{return []float64{1}}
	radius:=int(math.Ceil(3*sigma));kernel:=make([]float64,2*radius+1);sum:=0.0
	for i:=-radius;i<=radius;i++ {v:=math.Exp(-float64(i*i)/(2*sigma*sigma));kernel[i+radius]=v;sum+=v}
	for i:=range kernel {kernel[i]/=sum};return kernel
}
func gaussianBlurRGBA(dst,tmp,src *image.RGBA,sigmaX,sigmaY float64) {horizontal,vertical:=gaussianKernel(sigmaX),gaussianKernel(sigmaY);b:=src.Bounds();rx,ry:=len(horizontal)/2,len(vertical)/2
	for y:=b.Min.Y;y<b.Max.Y;y++ {for x:=b.Min.X;x<b.Max.X;x++ {var sums [4]float64;for k,w:=range horizontal {sx:=x+k-rx;if sx<b.Min.X||sx>=b.Max.X{continue};i:=src.PixOffset(sx,y);for ch:=0;ch<4;ch++{sums[ch]+=float64(src.Pix[i+ch])*w}};i:=tmp.PixOffset(x,y);for ch:=0;ch<4;ch++{tmp.Pix[i+ch]=uint8(math.Round(sums[ch]))}}}
	for y:=b.Min.Y;y<b.Max.Y;y++ {for x:=b.Min.X;x<b.Max.X;x++ {var sums [4]float64;for k,w:=range vertical {sy:=y+k-ry;if sy<b.Min.Y||sy>=b.Max.Y{continue};i:=tmp.PixOffset(x,sy);for ch:=0;ch<4;ch++{sums[ch]+=float64(tmp.Pix[i+ch])*w}};i:=dst.PixOffset(x,y);for ch:=0;ch<4;ch++{dst.Pix[i+ch]=uint8(math.Round(sums[ch]))}}}
}
func offsetRGBA(dst,src *image.RGBA,dx,dy int) {
	b:=src.Bounds()
	for y:=b.Min.Y;y<b.Max.Y;y++ {sy:=y-dy;if sy<b.Min.Y||sy>=b.Max.Y{continue};for x:=b.Min.X;x<b.Max.X;x++ {sx:=x-dx;if sx<b.Min.X||sx>=b.Max.X{continue};si,di:=src.PixOffset(sx,sy),dst.PixOffset(x,y);copy(dst.Pix[di:di+4],src.Pix[si:si+4])}}
}
