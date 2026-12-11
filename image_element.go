package svg2image

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strings"
)

// decodeEmbeddedSVGImage deliberately accepts only base64 data URIs. The
// renderer never performs network or filesystem access while processing SVG.
func decodeEmbeddedSVGImage(uri string) (image.Image, error) {
	if !strings.HasPrefix(strings.ToLower(uri), "data:") {
		return nil, errors.New("external SVG image references are not supported")
	}
	meta, payload, ok := strings.Cut(uri[5:], ",")
	if !ok || !strings.HasSuffix(strings.ToLower(meta), ";base64") {
		return nil, errors.New("SVG image data URI must use base64 encoding")
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil { return nil, fmt.Errorf("invalid SVG image data URI: %w", err) }
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil { return nil, fmt.Errorf("inspect embedded SVG image: %w", err) }
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > (64<<20)/int64(cfg.Height) {
		return nil, errors.New("embedded SVG image exceeds the 64-megapixel decode limit")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil { return nil, fmt.Errorf("decode embedded SVG image: %w", err) }
	return img, nil
}

func inverseMatrix(m matrix) (matrix, bool) {
	det := m.a*m.d - m.b*m.c
	if math.Abs(det) < 1e-15 || math.IsNaN(det) || math.IsInf(det, 0) { return matrix{}, false }
	inv := matrix{a:m.d/det, b:-m.b/det, c:-m.c/det, d:m.a/det}
	inv.e = -(inv.a*m.e + inv.c*m.f)
	inv.f = -(inv.b*m.e + inv.d*m.f)
	return inv, true
}

// drawSVGImage paints an SVG image element in local user coordinates. Sampling
// is bilinear and the element transform is handled by inverse mapping.
func drawSVGImage(dst *image.RGBA, n *svgNode, m matrix, opacity float64) error {
	href := strings.TrimSpace(n.attrs["href"])
	if href == "" { href = strings.TrimSpace(n.attrs["xlink:href"]) }
	src, err := decodeEmbeddedSVGImage(href)
	if err != nil { return err }
	x, y := number(n.attrs["x"], 0), number(n.attrs["y"], 0)
	w, h := number(n.attrs["width"], 0), number(n.attrs["height"], 0)
	if w < 0 || h < 0 { return errors.New("negative SVG image dimensions") }
	if w == 0 || h == 0 { return nil }
	inv, ok := inverseMatrix(m)
	if !ok { return errors.New("singular transform on SVG image") }

	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	if sw == 0 || sh == 0 { return nil }
	// SVG's default preserveAspectRatio is xMidYMid meet.
	ax, ay, aw, ah := x, y, w, h
	preserve := strings.TrimSpace(n.attrs["preserveAspectRatio"])
	if preserve == "" { preserve = "xMidYMid meet" }
	parts := strings.Fields(preserve)
	align, mode := "xMidYMid", "meet"
	if len(parts) > 0 { align = parts[0] }
	if len(parts) > 1 { mode = parts[1] }
	if align != "none" {
		sx, sy := w/float64(sw), h/float64(sh)
		scale := math.Min(sx, sy)
		if mode == "slice" { scale = math.Max(sx, sy) }
		if mode != "meet" && mode != "slice" { return fmt.Errorf("unsupported preserveAspectRatio mode %q", mode) }
		aw, ah = float64(sw)*scale, float64(sh)*scale
		if strings.Contains(align, "xMid") { ax += (w-aw)/2 } else if strings.Contains(align, "xMax") { ax += w-aw }
		if strings.Contains(align, "YMid") { ay += (h-ah)/2 } else if strings.Contains(align, "YMax") { ay += h-ah }
	} else { aw, ah = w, h }
	corners := [][2]float64{{ax,ay},{ax+aw,ay},{ax+aw,ay+ah},{ax,ay+ah}}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range corners { px,py:=m.point(p[0],p[1]); minX=math.Min(minX,px); minY=math.Min(minY,py); maxX=math.Max(maxX,px); maxY=math.Max(maxY,py) }
	x0:=max(dst.Bounds().Min.X,int(math.Floor(minX))); x1:=min(dst.Bounds().Max.X,int(math.Ceil(maxX)))
	y0:=max(dst.Bounds().Min.Y,int(math.Floor(minY))); y1:=min(dst.Bounds().Max.Y,int(math.Ceil(maxY)))
	if opacity < 0 { opacity=0 }; if opacity > 1 { opacity=1 }
	for py:=y0; py<y1; py++ { for px:=x0; px<x1; px++ {
		lx,ly:=inv.point(float64(px)+0.5,float64(py)+0.5)
		if lx<ax || ly<ay || lx>=ax+aw || ly>=ay+ah { continue }
		u:=(lx-ax)/aw*float64(sw)-0.5
		v:=(ly-ay)/ah*float64(sh)-0.5
		c:=bilinearImageColor(src,u,v)
		if c == nil { continue }
		nrgba:=color.NRGBAModel.Convert(c).(color.NRGBA)
		nrgba.A=uint8(float64(nrgba.A)*opacity+0.5)
		blend(dst,px,py,nrgba)
	} }
	return nil
}

func bilinearImageColor(src image.Image, x,y float64) color.Color {
	b:=src.Bounds()
	x0,y0:=int(math.Floor(x)),int(math.Floor(y))
	fx,fy:=x-float64(x0),y-float64(y0)
	sample:=func(px,py int) color.NRGBA {
		if px<b.Min.X {px=b.Min.X}; if py<b.Min.Y {py=b.Min.Y}
		if px>=b.Max.X {px=b.Max.X-1}; if py>=b.Max.Y {py=b.Max.Y-1}
		return color.NRGBAModel.Convert(src.At(px,py)).(color.NRGBA)
	}
	c00,c10,c01,c11:=sample(x0+b.Min.X,y0+b.Min.Y),sample(x0+1+b.Min.X,y0+b.Min.Y),sample(x0+b.Min.X,y0+1+b.Min.Y),sample(x0+1+b.Min.X,y0+1+b.Min.Y)
	mix:=func(a,b uint8,t float64) float64{return float64(a)*(1-t)+float64(b)*t}
	channel:=func(a,b,c,d uint8) uint8{return uint8(math.Max(0,math.Min(255,mix(uint8(mix(a,b,fx)+0.5),uint8(mix(c,d,fx)+0.5),fy)+0.5)))}
	return color.NRGBA{R:channel(c00.R,c10.R,c01.R,c11.R),G:channel(c00.G,c10.G,c01.G,c11.G),B:channel(c00.B,c10.B,c01.B,c11.B),A:channel(c00.A,c10.A,c01.A,c11.A)}
}
