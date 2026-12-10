package svg2image

import (
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
)

type element struct {
	Name string
	Attrs map[string]string
	Children []*element
}

func parseDocument(src []byte) (*element, error) {
	dec := xml.NewDecoder(strings.NewReader(string(src)))
	var stack []*element
	var root *element
	for {
		tok, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" { break }
			return nil, fmt.Errorf("invalid XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &element{Name: t.Name.Local, Attrs: make(map[string]string, len(t.Attr))}
			for _, a := range t.Attr { n.Attrs[a.Name.Local] = a.Value }
			if len(stack) == 0 {
				if root != nil { return nil, fmt.Errorf("multiple root elements") }
				root = n
			} else { stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, n) }
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) == 0 { return nil, fmt.Errorf("unexpected closing element") }
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil || root.Name != "svg" { return nil, fmt.Errorf("document root must be svg") }
	if len(stack) != 0 { return nil, fmt.Errorf("unclosed XML element") }
	return root, nil
}

type viewport struct { x, y, w, h float64 }

func documentViewport(root *element) viewport {
	if v := root.Attrs["viewBox"]; v != "" {
		f := numbers(v)
		if len(f) == 4 && f[2] > 0 && f[3] > 0 { return viewport{f[0], f[1], f[2], f[3]} }
	}
	w, h := length(root.Attrs["width"]), length(root.Attrs["height"])
	if w <= 0 { w = 300 }; if h <= 0 { h = 150 }
	return viewport{0, 0, w, h}
}

func length(s string) float64 {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(s, "px"), "pt"))
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func numbers(s string) []float64 {
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == '\r' })
	out := make([]float64, 0, len(fields))
	for _, f := range fields { if v, err := strconv.ParseFloat(f, 64); err == nil { out = append(out, v) } }
	return out
}

func parseColor(s string) color.RGBA {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "", "black": return color.RGBA{A:255}
	case "none", "transparent": return color.RGBA{}
	case "red": return color.RGBA{R:255,A:255}
	case "green": return color.RGBA{G:128,A:255}
	case "blue": return color.RGBA{B:255,A:255}
	case "white": return color.RGBA{R:255,G:255,B:255,A:255}
	case "yellow": return color.RGBA{R:255,G:255,A:255}
	case "magenta", "fuchsia": return color.RGBA{R:255,B:255,A:255}
	case "cyan", "aqua": return color.RGBA{G:255,B:255,A:255}
	}
	if strings.HasPrefix(s, "#") {
		h := strings.TrimPrefix(s, "#")
		if len(h)==3 { h = string([]byte{h[0],h[0],h[1],h[1],h[2],h[2]}) }
		if len(h)==6 { if v,e:=strconv.ParseUint(h,16,32); e==nil { return color.RGBA{uint8(v>>16),uint8(v>>8),uint8(v),255} } }
		if len(h)==8 { if v,e:=strconv.ParseUint(h,16,32); e==nil { return color.RGBA{uint8(v>>24),uint8(v>>16),uint8(v>>8),uint8(v)} } }
	}
	if strings.HasPrefix(s,"rgb(") && strings.HasSuffix(s,")") {
		n:=numbers(s[4:len(s)-1]); if len(n)==3 { return color.RGBA{uint8(clamp(n[0],0,255)),uint8(clamp(n[1],0,255)),uint8(clamp(n[2],0,255)),255} }
	}
	return color.RGBA{}
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi,v)) }

func renderDocument(dst *image.RGBA, root *element) error {
	vp:=documentViewport(root)
	if vp.w<=0 || vp.h<=0 { return fmt.Errorf("invalid SVG viewport") }
	sx:=float64(dst.Bounds().Dx())/vp.w; sy:=float64(dst.Bounds().Dy())/vp.h
	for _, child := range root.Children { renderElement(dst, child, vp, sx, sy, color.RGBA{A:255}) }
	return nil
}

func renderElement(dst *image.RGBA, n *element, vp viewport, sx, sy float64, inherited color.RGBA) {
	fill:=inherited
	if s,ok:=n.Attrs["fill"]; ok { fill=parseColor(s) }
	point:=func(x,y float64) image.Point { return image.Pt(int(math.Round((x-vp.x)*sx)),int(math.Round((y-vp.y)*sy))) }
	switch n.Name {
	case "g", "a", "svg":
		for _, c:=range n.Children { renderElement(dst,c,vp,sx,sy,fill) }
		return
	case "rect":
		x,y:=length(n.Attrs["x"]),length(n.Attrs["y"]); w,h:=length(n.Attrs["width"]),length(n.Attrs["height"])
		if w>0 && h>0 { fillPolygon(dst,[]image.Point{point(x,y),point(x+w,y),point(x+w,y+h),point(x,y+h)},fill) }
	case "circle":
		cx,cy,r:=length(n.Attrs["cx"]),length(n.Attrs["cy"]),length(n.Attrs["r"])
		if r>0 { fillEllipse(dst,point(cx,cy),r*sx,r*sy,fill) }
	case "ellipse":
		cx,cy,rx,ry:=length(n.Attrs["cx"]),length(n.Attrs["cy"]),length(n.Attrs["rx"]),length(n.Attrs["ry"])
		if rx>0 && ry>0 { fillEllipse(dst,point(cx,cy),rx*sx,ry*sy,fill) }
	case "polygon", "polyline":
		a:=numbers(n.Attrs["points"]); pts:=make([]image.Point,0,len(a)/2)
		for i:=0;i+1<len(a);i+=2 { pts=append(pts,point(a[i],a[i+1])) }
		if n.Name=="polygon" { fillPolygon(dst,pts,fill) }
	}
}

func fillEllipse(dst *image.RGBA, c image.Point, rx,ry float64, col color.RGBA) {
	if col.A==0 || rx<=0 || ry<=0 { return }
	b:=image.Rect(int(float64(c.X)-rx),int(float64(c.Y)-ry),int(math.Ceil(float64(c.X)+rx)),int(math.Ceil(float64(c.Y)+ry))).Intersect(dst.Bounds())
	for y:=b.Min.Y;y<b.Max.Y;y++ { for x:=b.Min.X;x<b.Max.X;x++ {
		dx:=(float64(x)+0.5-float64(c.X))/rx; dy:=(float64(y)+0.5-float64(c.Y))/ry
		if dx*dx+dy*dy<=1 { blend(dst,x,y,col) }
	} }
}

func fillPolygon(dst *image.RGBA, pts []image.Point, col color.RGBA) {
	if len(pts)<3 || col.A==0 { return }
	minX,maxX,minY,maxY:=pts[0].X,pts[0].X,pts[0].Y,pts[0].Y
	for _,p:=range pts[1:] { if p.X<minX {minX=p.X};if p.X>maxX {maxX=p.X};if p.Y<minY {minY=p.Y};if p.Y>maxY {maxY=p.Y} }
	b:=image.Rect(minX,minY,maxX+1,maxY+1).Intersect(dst.Bounds())
	for y:=b.Min.Y;y<b.Max.Y;y++ { for x:=b.Min.X;x<b.Max.X;x++ {
		inside:=false
		for i,j:=0,len(pts)-1;i<len(pts);j,i=i,i+1 {
			a,c:=pts[i],pts[j]
			if (a.Y>y) != (c.Y>y) && float64(x)<float64(c.X-a.X)*float64(y-a.Y)/float64(c.Y-a.Y)+float64(a.X) { inside=!inside }
		}
		if inside { blend(dst,x,y,col) }
	} }
}

func blend(dst *image.RGBA,x,y int,src color.RGBA) {
	if src.A==255 { dst.SetRGBA(x,y,src); return }
	d:=dst.RGBAAt(x,y); a:=uint32(src.A); inv:=uint32(255)-a
	dst.SetRGBA(x,y,color.RGBA{uint8((uint32(src.R)*a+uint32(d.R)*inv)/255),uint8((uint32(src.G)*a+uint32(d.G)*inv)/255),uint8((uint32(src.B)*a+uint32(d.B)*inv)/255),uint8(a+uint32(d.A)*inv/255)})
}
