package svg2image

import (
	"encoding/binary"
	"fmt"
	"image"
	"io"
)

// encodeBMP writes a 24-bit, uncompressed Windows BMP. Pixels are flattened
// against white because the BITMAPINFOHEADER format used here has no alpha.
func encodeBMP(w io.Writer, img image.Image) error {
	b := img.Bounds()
	width, height := b.Dx(), b.Dy()
	if width <= 0 || height <= 0 { return fmt.Errorf("invalid BMP dimensions") }
	stride := (width*3 + 3) &^ 3
	pixelBytes := uint64(stride)*uint64(height)
	if pixelBytes > uint64(^uint32(0))-54 { return fmt.Errorf("BMP image too large") }
	var header [54]byte
	header[0],header[1]='B','M'
	binary.LittleEndian.PutUint32(header[2:6],uint32(54+pixelBytes))
	binary.LittleEndian.PutUint32(header[10:14],54)
	binary.LittleEndian.PutUint32(header[14:18],40)
	binary.LittleEndian.PutUint32(header[18:22],uint32(width))
	binary.LittleEndian.PutUint32(header[22:26],uint32(height))
	binary.LittleEndian.PutUint16(header[26:28],1)
	binary.LittleEndian.PutUint16(header[28:30],24)
	binary.LittleEndian.PutUint32(header[34:38],uint32(pixelBytes))
	if _,err:=w.Write(header[:]);err!=nil{return err}
	row:=make([]byte,stride)
	for y:=b.Max.Y-1;y>=b.Min.Y;y-- {
		for x:=0;x<width;x++ {
			r,g,bl,a:=img.At(b.Min.X+x,y).RGBA()
			// Composite onto white using 16-bit channel values.
			inv:=uint32(0xffff)-a
			r=r+inv;g=g+inv;bl=bl+inv
			i:=x*3
			row[i]=byte(bl>>8);row[i+1]=byte(g>>8);row[i+2]=byte(r>>8)
		}
		for i:=width*3;i<stride;i++ {row[i]=0}
		if _,err:=w.Write(row);err!=nil{return err}
	}
	return nil
}
