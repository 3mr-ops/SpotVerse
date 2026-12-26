package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Synthetic local album print includes bright pixels along the circle
// rim. Test the actual retained Jewel CD raster, not an approximate disc.
func jewelDamageTestArt() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 320, 320))
	for y := range 320 {
		for x := range 320 {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x + y), G: uint8(40 + x), B: uint8(230 - y/2), A: 255})
		}
	}
	return ui.NewBitmap(img)
}

func jewelDamageTestView(art *ui.Bitmap, angle *float32, bounded bool) func(*ui.Context) {
	var face coverFaceRaster
	var glint coverFaceRaster
	d := jewelCaseColors(ui.RGB(92, 126, 180), ui.Preferences{})
	return func(c *ui.Context) {
		ui.Box(c).Fill().Background(d.bed).Clip().Draw(func(p *ui.Painter, _ ui.Rect) {
			// Noninteger layout deliberately exercises native fractional DPI and
			// subpixel filters. The stationary reflection is part of the visual.
			r := ui.Rect{X: 108.375, Y: 64.625, W: 216.5, H: 216.5}
			bmp := face.bitmap(p, r, art, d.plate, func(cp *ui.Painter, b ui.Rect) { paintJewelDisc(cp, b, art, d) })
			if bounded {
				paintJewelSpinningPrint(p, r, bmp, *angle)
			} else {
				p.Transform(ui.Rotation(*angle), r.X+r.W*.5, r.Y+r.H*.5, func() { p.ImageRegion(bmp, ui.Rect{}, r, ui.ImageOptions{}) })
			}
			overlay := glint.bitmap(p, r, nil, d.shine, func(cp *ui.Painter, b ui.Rect) { paintJewelDiscReflection(cp, b, d) })
			p.ImageRegion(overlay, ui.Rect{}, r, ui.ImageOptions{})
		})
	}
}

func TestJewelDiscClipPixelIdentity(t *testing.T) {
	art := jewelDamageTestArt()
	var angle float32
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			old := ui.NewTester(jewelDamageTestView(art, &angle, false), 460, 350)
			fixed := ui.NewTester(jewelDamageTestView(art, &angle, true), 460, 350)
			old.SetScale(scale)
			fixed.SetScale(scale)
			for _, a := range []float32{0, 3.5, 12, 22.5, 44, 45, 89, 90, 135, 177, 225, 315, 359} {
				angle = a
				old.Frame()
				fixed.Frame()
				x, y := old.Image(), fixed.Image()
				if x.Bounds() != y.Bounds() || !bytes.Equal(x.Pix, y.Pix) {
					changed, maxDelta := 0, 0
					for i := range x.Pix {
						d := int(x.Pix[i]) - int(y.Pix[i])
						if d < 0 {
							d = -d
						}
						if d != 0 {
							changed++
						}
						maxDelta = max(maxDelta, d)
					}
					t.Fatalf("angle %.1f dpi %.2f clipped pixels: %d bytes, peak delta %d", a, scale, changed, maxDelta)
				}
			}
		})
	}
}
