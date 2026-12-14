package svg2image

import (
 "image"
 "image/color"
 "testing"
)

func TestTileFilterSurfaceUsesInputSubregionIncludingTransparentPixels(t *testing.T) {
 src := image.NewRGBA(image.Rect(0, 0, 6, 4))
 sourceRegion := image.Rect(1, 1, 4, 3)
 src.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
 src.SetRGBA(3, 1, color.RGBA{B: 255, A: 255})
 src.SetRGBA(2, 2, color.RGBA{G: 255, A: 255})

 dst := image.NewRGBA(image.Rect(0, 0, 8, 5))
 tileFilterSurface(dst, src, sourceRegion)

 for y := 0; y < dst.Bounds().Dy(); y++ {
  for x := 0; x < dst.Bounds().Dx(); x++ {
   sx := sourceRegion.Min.X + ((x-sourceRegion.Min.X)%sourceRegion.Dx()+sourceRegion.Dx())%sourceRegion.Dx()
   sy := sourceRegion.Min.Y + ((y-sourceRegion.Min.Y)%sourceRegion.Dy()+sourceRegion.Dy())%sourceRegion.Dy()
   want := src.RGBAAt(sx, sy)
   if got := dst.RGBAAt(x, y); got != want {
    t.Errorf("tiled pixel (%d,%d) = %#v, want source (%d,%d) %#v", x, y, got, sx, sy, want)
   }
  }
 }
}
