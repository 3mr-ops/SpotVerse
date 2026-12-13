package app

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/jpeg"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed taskbar-paper.jpg
var taskbarPaperJPEG []byte

//go:embed taskbar-glass.jpg
var taskbarGlassJPEG []byte

var taskbarPaper = sync.OnceValue(func() *ui.Bitmap { return taskbarTexture(taskbarPaperJPEG, true) })
var taskbarGlass = sync.OnceValue(func() *ui.Bitmap { return taskbarTexture(taskbarGlassJPEG, false) })

func taskbarTexture(data []byte, paper bool) *ui.Bitmap {
	src, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	bounds := src.Bounds()
	dst := image.NewNRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			light := color.GrayModel.Convert(src.At(x, y)).(color.Gray).Y
			pixel := color.NRGBA{R: 236, G: 222, B: 192, A: 45 + light/2}
			if paper && light < 128 {
				pixel = color.NRGBA{R: 38, G: 28, B: 20, A: 105 - light/2}
			} else if !paper {
				pixel = color.NRGBA{R: 240, G: 247, B: 255, A: light / 2}
			}
			dst.SetNRGBA(x, y, pixel)
		}
	}
	return ui.NewBitmap(dst)
}
