package svg2image

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
)

func applySVGFilter(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget, ref string) error {
	filter:=ids[ref]
	if filter==nil||filter.name!="filter" {return fmt.Errorf("%w: filter reference",ErrUnsupportedElement)}
	if budget.filterStack==nil {budget.filterStack=make(map[string]bool)}
	if budget.filterStack[ref] {return fmt.Errorf("cyclic SVG filter reference %q",ref)}
	if len(budget.filterStack)>=maxSVGReferenceDepth {return ErrDocumentTooComplex}
	budget.filterStack[ref]=true
	defer delete(budget.filterStack,ref)
	source,releaseSource,err:=budget.allocate(dst.Bounds());if err!=nil{return err};defer releaseSource()
	clone:=*n;clone.attrs=make(map[string]string,len(n.attrs))
	for k,v:=range n.attrs {if k!="filter"{clone.attrs[k]=v}}
	if raw,ok:=clone.attrs["style"];ok {decls:=cssDeclarations(raw);delete(decls,"filter");var kept []string;for k,v:=range decls{kept=append(kept,k+":"+v)};clone.attrs["style"]=strings.Join(kept,";")}
	if err:=renderNode(source,&clone,parent,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}

	surfaces:=0
	releases:=make([]func(),0,32)
	defer func(){for i:=len(releases)-1;i>=0;i--{releases[i]()}}()
	results:=map[string]*image.RGBA{}
	current:=source
	var sourceAlpha *image.RGBA
	lookup:=func(name string)(*image.RGBA,error){
		name=strings.TrimSpace(name)
		if name==""||name=="SourceGraphic"{return source,nil}
		if name=="SourceAlpha" {
			if sourceAlpha!=nil{return sourceAlpha,nil}
			var release func()
			var allocErr error
			sourceAlpha,release,allocErr=budget.allocate(dst.Bounds());if allocErr!=nil{return nil,allocErr}
			for y:=dst.Bounds().Min.Y;y<dst.Bounds().Max.Y;y++{for x:=dst.Bounds().Min.X;x<dst.Bounds().Max.X;x++{si,di:=source.PixOffset(x,y),sourceAlpha.PixOffset(x,y);sourceAlpha.Pix[di+3]=source.Pix[si+3]}}
			releases=append(releases,release)
			return sourceAlpha,nil
		}
		if img:=results[name];img!=nil{return img,nil}
		return nil,fmt.Errorf("unsupported or unresolved SVG filter input %q",name)
	}
	for _,p:=range filter.children {
		if p.name=="title"||p.name=="desc"{continue}
		if surfaces>=32{return ErrDocumentTooComplex}
		var in1 *image.RGBA
		if strings.TrimSpace(p.attrs["in"])=="" {in1=current} else {in1,err=lookup(p.attrs["in"]);if err!=nil{return err}}
		var out *image.RGBA
		var release func()
		switch p.name {
		case "feGaussianBlur":
			sx,sy,e:=parseFilterDeviation(p.attrs["stdDeviation"]);if e!=nil{return e}
			if sx>64||sy>64{return fmt.Errorf("SVG filter blur deviation exceeds limit")}
			out,release,err=budget.allocate(dst.Bounds());if err!=nil{return err}
			tmp,releaseTmp,e:=budget.allocate(dst.Bounds());if e!=nil{release();return e}
			gaussianBlurRGBA(out,tmp,in1,sx,sy);releaseTmp()
		case "feOffset":
			dx,e:=parseFilterNumber(p.attrs["dx"],0);if e!=nil{return e}
			dy,e:=parseFilterNumber(p.attrs["dy"],0);if e!=nil{return e}
			if math.Abs(dx)>float64(dst.Bounds().Dx())*4||math.Abs(dy)>float64(dst.Bounds().Dy())*4{return fmt.Errorf("SVG filter offset exceeds viewport limit")}
			out,release,err=budget.allocate(dst.Bounds());if err!=nil{return err}
			offsetRGBA(out,in1,int(math.Round(dx)),int(math.Round(dy)))
		case "feFlood":
			raw:=nodeProperty(p,"flood-color");if strings.TrimSpace(raw)==""{raw="black"}
			col:=parseColor(raw);if col==nil{return fmt.Errorf("invalid SVG feFlood flood-color")}
			alpha,e:=parseFilterNumber(nodeProperty(p,"flood-opacity"),1);if e!=nil{return e}
			alpha=math.Max(0,math.Min(1,alpha))
			out,release,err=budget.allocate(dst.Bounds());if err!=nil{return err}
			nrgba:=color.NRGBAModel.Convert(col).(color.NRGBA);nrgba.A=uint8(math.Round(float64(nrgba.A)*alpha))
			for y:=out.Bounds().Min.Y;y<out.Bounds().Max.Y;y++{for x:=out.Bounds().Min.X;x<out.Bounds().Max.X;x++{blend(out,x,y,nrgba)}}
		case "feBlend":
			in2,e:=lookup(p.attrs["in2"]);if e!=nil{return e}
			mode:=p.attrs["mode"];if mode==""{mode="normal"}
			if mode!="normal"&&mode!="multiply"&&mode!="screen"&&mode!="darken"&&mode!="lighten"{return fmt.Errorf("unsupported SVG feBlend mode %q",mode)}
			out,release,err=budget.allocate(dst.Bounds());if err!=nil{return err}
			blendFilterSurfaces(out,in1,in2,mode)
		case "feComposite":
			in2,e:=lookup(p.attrs["in2"]);if e!=nil{return e}
			op:=p.attrs["operator"];if op==""{op="over"}
			if op!="over"&&op!="in"&&op!="out"&&op!="atop"&&op!="xor"&&op!="arithmetic"{return fmt.Errorf("unsupported SVG feComposite operator %q",op)}
			ks:=[4]float64{}
			if op=="arithmetic"{for i,key:=range []string{"k1","k2","k3","k4"}{ks[i],e=parseFilterNumber(p.attrs[key],0);if e!=nil{return e};if math.Abs(ks[i])>16{return fmt.Errorf("SVG feComposite coefficient exceeds limit")}}}
			out,release,err=budget.allocate(dst.Bounds());if err!=nil{return err}
			compositeFilterSurfaces(out,in1,in2,op,ks)
		case "feMerge":
			out,release,err=budget.allocate(dst.Bounds());if err!=nil{return err}
			mergeNodes:=0
			for _,child:=range p.children {
				if child.name!="feMergeNode"{return fmt.Errorf("%w: feMerge child %s",ErrUnsupportedElement,child.name)}
				mergeNodes++;if mergeNodes>32{return ErrDocumentTooComplex}
				input:=current
				if strings.TrimSpace(child.attrs["in"])!="" {input,err=lookup(child.attrs["in"]);if err!=nil{release();return err}}
				mergeFilterSurface(out,input)
			}
			if mergeNodes==0{release();return fmt.Errorf("SVG feMerge requires at least one feMergeNode")}
		default:
			return fmt.Errorf("%w: filter primitive %s",ErrUnsupportedElement,p.name)
		}
		surfaces++;releases=append(releases,release);current=out
		if name:=strings.TrimSpace(p.attrs["result"]);name!=""{results[name]=out}
	}
	for y:=dst.Bounds().Min.Y;y<dst.Bounds().Max.Y;y++{for x:=dst.Bounds().Min.X;x<dst.Bounds().Max.X;x++{
		i:=current.PixOffset(x,y);a:=current.Pix[i+3];if a==0{continue}
		blend(dst,x,y,color.NRGBA{R:uint8(min(255,uint32(current.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(current.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(current.Pix[i+2])*255/uint32(a))),A:a})
	}}
	return nil
}

func parseFilterNumber(raw string,fallback float64)(float64,error){
	raw=strings.TrimSpace(raw);if raw==""{return fallback,nil}
	v,err:=strconv.ParseFloat(raw,64);if err!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,fmt.Errorf("invalid SVG filter number %q",raw)}
	return v,nil
}
func parseFilterDeviation(raw string)(float64,float64,error){
	fields:=strings.Fields(strings.ReplaceAll(raw,","," "));if len(fields)==0{return 0,0,nil};if len(fields)>2{return 0,0,fmt.Errorf("invalid feGaussianBlur stdDeviation")}
	x,err:=parseFilterNumber(fields[0],0);if err!=nil{return 0,0,err};y:=x
	if len(fields)==2{y,err=parseFilterNumber(fields[1],0);if err!=nil{return 0,0,err}}
	if x<0||y<0{return 0,0,fmt.Errorf("negative feGaussianBlur stdDeviation")};return x,y,nil
}
func gaussianKernel(sigma float64)[]float64{
	if sigma<=0{return []float64{1}}
	r:=int(math.Ceil(3*sigma));k:=make([]float64,2*r+1);sum:=0.0
	for i:=-r;i<=r;i++{v:=math.Exp(-float64(i*i)/(2*sigma*sigma));k[i+r]=v;sum+=v}
	for i:=range k{k[i]/=sum};return k
}
func gaussianBlurRGBA(dst,tmp,src *image.RGBA,sx,sy float64){
	h,v:=gaussianKernel(sx),gaussianKernel(sy);b:=src.Bounds();rx,ry:=len(h)/2,len(v)/2
	for y:=b.Min.Y;y<b.Max.Y;y++{for x:=b.Min.X;x<b.Max.X;x++{var sums [4]float64;for k,w:=range h{xx:=x+k-rx;if xx<b.Min.X||xx>=b.Max.X{continue};i:=src.PixOffset(xx,y);for ch:=0;ch<4;ch++{sums[ch]+=float64(src.Pix[i+ch])*w}};i:=tmp.PixOffset(x,y);for ch:=0;ch<4;ch++{tmp.Pix[i+ch]=uint8(math.Round(sums[ch]))}}}
	for y:=b.Min.Y;y<b.Max.Y;y++{for x:=b.Min.X;x<b.Max.X;x++{var sums [4]float64;for k,w:=range v{yy:=y+k-ry;if yy<b.Min.Y||yy>=b.Max.Y{continue};i:=tmp.PixOffset(x,yy);for ch:=0;ch<4;ch++{sums[ch]+=float64(tmp.Pix[i+ch])*w}};i:=dst.PixOffset(x,y);for ch:=0;ch<4;ch++{dst.Pix[i+ch]=uint8(math.Round(sums[ch]))}}}
}
func offsetRGBA(dst,src *image.RGBA,dx,dy int){
	b:=src.Bounds();for y:=b.Min.Y;y<b.Max.Y;y++{sy:=y-dy;if sy<b.Min.Y||sy>=b.Max.Y{continue};for x:=b.Min.X;x<b.Max.X;x++{sx:=x-dx;if sx<b.Min.X||sx>=b.Max.X{continue};si,di:=src.PixOffset(sx,sy),dst.PixOffset(x,y);copy(dst.Pix[di:di+4],src.Pix[si:si+4])}}
}
func filterByte(v float64)uint8{if v<0{v=0};if v>255{v=255};return uint8(math.Round(v))}
func blendFilterSurfaces(dst,a,b *image.RGBA,mode string){
	bounds:=dst.Bounds()
	for y:=bounds.Min.Y;y<bounds.Max.Y;y++{for x:=bounds.Min.X;x<bounds.Max.X;x++{
		ai,bi,di:=a.PixOffset(x,y),b.PixOffset(x,y),dst.PixOffset(x,y)
		aa,ba:=float64(a.Pix[ai+3])/255,float64(b.Pix[bi+3])/255
		for ch:=0;ch<3;ch++{as,bd:=float64(a.Pix[ai+ch])/255,float64(b.Pix[bi+ch])/255;var mixed float64
			switch mode{case "multiply":mixed=as*bd+as*(1-ba)+bd*(1-aa);case "screen":mixed=as*ba+bd*aa-as*bd+as*(1-ba)+bd*(1-aa);case "darken":mixed=math.Min(as*ba,bd*aa)+as*(1-ba)+bd*(1-aa);case "lighten":mixed=math.Max(as*ba,bd*aa)+as*(1-ba)+bd*(1-aa);default:mixed=as+bd*(1-aa)}
			dst.Pix[di+ch]=filterByte(mixed*255)
		}
		dst.Pix[di+3]=filterByte((aa+ba-aa*ba)*255)
	}}
}
func compositeFilterSurfaces(dst,a,b *image.RGBA,op string,k [4]float64){
	bounds:=dst.Bounds()
	for y:=bounds.Min.Y;y<bounds.Max.Y;y++{for x:=bounds.Min.X;x<bounds.Max.X;x++{
		ai,bi,di:=a.PixOffset(x,y),b.PixOffset(x,y),dst.PixOffset(x,y)
		sa,da:=float64(a.Pix[ai+3])/255,float64(b.Pix[bi+3])/255
		fa,fb:=1.0,1.0-sa
		switch op{case "in":fa,fb=da,0;case "out":fa,fb=1-da,0;case "atop":fa,fb=da,1-sa;case "xor":fa,fb=1-da,1-sa}
		for ch:=0;ch<4;ch++{s,d:=float64(a.Pix[ai+ch])/255,float64(b.Pix[bi+ch])/255;var value float64
			if op=="arithmetic"{value=k[0]*s*d+k[1]*s+k[2]*d+k[3]}else{value=fa*s+fb*d}
			dst.Pix[di+ch]=filterByte(value*255)
		}
	}}
}

func mergeFilterSurface(dst,src *image.RGBA){
	b:=dst.Bounds()
	for y:=b.Min.Y;y<b.Max.Y;y++{for x:=b.Min.X;x<b.Max.X;x++{
		si,di:=src.PixOffset(x,y),dst.PixOffset(x,y);sa:=float64(src.Pix[si+3])/255;inv:=1-sa
		for ch:=0;ch<3;ch++{dst.Pix[di+ch]=filterByte(float64(src.Pix[si+ch])+float64(dst.Pix[di+ch])*inv)}
		dst.Pix[di+3]=filterByte(float64(src.Pix[si+3])+float64(dst.Pix[di+3])*inv)
	}}
}
