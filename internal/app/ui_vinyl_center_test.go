package app

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestVinylArtworkCenterCarriesSingleCleanCrop(t *testing.T) {
	const viewport, size = 240, 200
	src := image.NewRGBA(image.Rect(0, 0, 70, 38))
	for y := range 38 {
		for x := range 70 {
			c := color.RGBA{31, 160, 104, 255}
			// A contrasting strip verifies cover-crop rather than fit/letterbox.
			if x < 12 || x > 58 {
				c = color.RGBA{174, 48, 61, 255}
			}
			src.SetRGBA(x, y, c)
		}
	}
	art := ui.NewBitmap(src)
	a := newTestApp()
	view := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Size(viewport, viewport).Center().Background(ui.Hex("#f4efe8")).Children(func() {
			ui.Box(c).Size(size, size).Children(func() { a.styledCover(c, "vinyl", art, size, 1, false) })
		})
	}, viewport, viewport, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	im := view.Image()
	center := viewport / 2
	rim := int(float32(size) * .24)
	r, g, b, _ := im.At(center, center).RGBA()
	if r > 8500 || g > 8500 || b > 8500 {
		t.Fatalf("the spindle picked up a bright background or edge: %v %v %v", r, g, b)
	}
	for i := -4; i <= 4; i++ {
		r, g, b, _ := im.At(center+rim+i, center).RGBA()
		if r > 60000 || g > 60000 || b > 60000 {
			t.Fatalf("pale outline at circular artwork edge, offset %d: %v %v %v", i, r, g, b)
		}
	}
	r, g, b, _ = im.At(center+rim-8, center).RGBA()
	if g <= r+10000 || g <= b+5000 {
		t.Fatalf("the cover center is not correctly cropped: %v %v %v", r, g, b)
	}
	saveTestFrame(t, view, "astra-vinyl-clean-center.png")
}
