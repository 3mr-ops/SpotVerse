package app

import (
	"bytes"
	_ "embed"
	"image/png"
	"sync"

	"github.com/egoist/mygo/ui"
)

// Brand mark is the approved original Vynero mark, not a provider logo.
// A single lazy immutable decode is shared by every branded UI surface.
//
//go:embed brand.png
var brandPNG []byte

var brandBitmap = sync.OnceValue(func() *ui.Bitmap {
	im, err := png.Decode(bytes.NewReader(brandPNG))
	if err != nil {
		return nil
	}
	return ui.NewBitmap(im)
})

func brandMark(c *ui.Context, size float32) ui.Element {
	return ui.Image(c, brandBitmap()).Size(size, size).Shrink(0).Fit(ui.Contain).PassThrough().AccessHidden(true)
}
