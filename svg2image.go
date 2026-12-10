// Package svg2image converts SVG documents into raster images using a self-contained pure-Go renderer.
package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
)

var (
	ErrEmptySVG = errors.New("svg2image: empty SVG input")
	ErrInputTooLarge = errors.New("svg2image: SVG input exceeds configured limit")
	ErrInvalidSize = errors.New("svg2image: output dimensions must be positive")
	ErrPixelLimit = errors.New("svg2image: output exceeds configured pixel limit")
	ErrUnsupportedFormat = errors.New("svg2image: unsupported output format")
	ErrRenderPanic = errors.New("svg2image: renderer panicked")
)

type Options struct {
	Width int
	Height int
	Background color.Color
	MaxInputBytes int64
	MaxPixels int64
}

func DefaultOptions() Options { return Options{Width:256,Height:256,MaxInputBytes:16<<20,MaxPixels:64<<20} }

func Render(src []byte, opts Options) (img *image.RGBA, err error) {
	defer func(){if v:=recover();v!=nil{img=nil;err=fmt.Errorf("%w: %v",ErrRenderPanic,v)}}()
	if len(bytes.TrimSpace(src))==0{return nil,ErrEmptySVG}
	if opts.MaxInputBytes<=0{opts.MaxInputBytes=16<<20}
	if int64(len(src))>opts.MaxInputBytes{return nil,ErrInputTooLarge}
	if opts.Width<0||opts.Height<0{return nil,ErrInvalidSize}
	w,h:=opts.Width,opts.Height
	if w==0&&h==0{w,h=256,256}
	// Parse once to determine the intrinsic viewport before allocating output.
	root,e:=parseSVG(bytes.NewReader(src));if e!=nil{return nil,fmt.Errorf("svg2image: parse SVG: %w",e)}
	vb:=strings.Fields(strings.ReplaceAll(root.attrs["viewBox"],","," "))
	vw,vh:=0.0,0.0
	if len(vb)==4{vw=number(vb[2],0);vh=number(vb[3],0)}
	if vw<=0||vh<=0{vw=number(root.attrs["width"],float64(max(w,1)));vh=number(root.attrs["height"],float64(max(h,1)))}
	if w==0{if vw<=0||vh<=0{return nil,ErrInvalidSize};w=max(1,int(float64(h)*vw/vh+0.5))}
	if h==0{if vw<=0||vh<=0{return nil,ErrInvalidSize};h=max(1,int(float64(w)*vh/vw+0.5))}
	if w<=0||h<=0{return nil,ErrInvalidSize}
	limit:=opts.MaxPixels;if limit<=0{limit=64<<20};if int64(w)>limit/int64(h){return nil,ErrPixelLimit}
	dst:=image.NewRGBA(image.Rect(0,0,w,h))
	if opts.Background!=nil{draw.Draw(dst,dst.Bounds(),&image.Uniform{C:opts.Background},image.Point{},draw.Src)}
	if _,_,e=renderDocument(bytes.NewReader(src),dst);e!=nil{return nil,fmt.Errorf("svg2image: render SVG: %w",e)}
	return dst,nil
}

func RenderReader(r io.Reader,opts Options)(*image.RGBA,error){limit:=opts.MaxInputBytes;if limit<=0{limit=16<<20};data,err:=io.ReadAll(io.LimitReader(r,limit+1));if err!=nil{return nil,fmt.Errorf("svg2image: read SVG: %w",err)};return Render(data,opts)}

func Convert(src []byte,format string,opts Options)([]byte,error){
	format=strings.ToLower(strings.TrimPrefix(strings.TrimSpace(format),"."))
	switch format{case "png","jpg","jpeg","gif","bmp":default:return nil,fmt.Errorf("%w: %q",ErrUnsupportedFormat,format)}
	img,err:=Render(src,opts);if err!=nil{return nil,err}
	var out bytes.Buffer
	switch format{case "png":err=png.Encode(&out,img);case "jpg","jpeg":err=jpeg.Encode(&out,img,&jpeg.Options{Quality:90});case "gif":err=gif.Encode(&out,img,nil);case "bmp":err=encodeBMP(&out,img)}
	if err!=nil{return nil,fmt.Errorf("svg2image: encode image: %w",err)}
	return out.Bytes(),nil
}
func ConvertReader(r io.Reader,format string,opts Options)([]byte,error){limit:=opts.MaxInputBytes;if limit<=0{limit=16<<20};data,err:=io.ReadAll(io.LimitReader(r,limit+1));if err!=nil{return nil,fmt.Errorf("svg2image: read SVG: %w",err)};return Convert(data,format,opts)}
func ToPNG(src []byte,width,height int)([]byte,error){opts:=DefaultOptions();opts.Width,opts.Height=width,height;return Convert(src,"png",opts)}

// encodeBMP writes an uncompressed 24-bit Windows bitmap using only the standard library.
func encodeBMP(w io.Writer,img image.Image)error{
	b:=img.Bounds();width,height:=b.Dx(),b.Dy();stride:=(width*3+3)&^3;size:=54+stride*height
	if size<54{return errors.New("BMP dimensions overflow")}
	h:=make([]byte,54);h[0]='B';h[1]='M';put32(h,2,uint32(size));put32(h,10,54);put32(h,14,40);put32(h,18,uint32(width));put32(h,22,uint32(height));put16(h,26,1);put16(h,28,24);put32(h,34,uint32(stride*height))
	if _,err:=w.Write(h);err!=nil{return err}
	row:=make([]byte,stride)
	for y:=height-1;y>=0;y--{clear(row);for x:=0;x<width;x++{r,g,bl,_:=img.At(b.Min.X+x,b.Min.Y+y).RGBA();i:=x*3;row[i]=byte(bl>>8);row[i+1]=byte(g>>8);row[i+2]=byte(r>>8)};if _,err:=w.Write(row);err!=nil{return err}}
	return nil
}
func put16(b []byte,o int,v uint16){b[o]=byte(v);b[o+1]=byte(v>>8)}
func put32(b []byte,o int,v uint32){b[o]=byte(v);b[o+1]=byte(v>>8);b[o+2]=byte(v>>16);b[o+3]=byte(v>>24)}
