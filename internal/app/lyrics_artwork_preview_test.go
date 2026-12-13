package app

import (
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLyricsArtworkPreview(t *testing.T) {
	if os.Getenv("NM_FRAMES") == "" {
		t.Skip("set NM_FRAMES to render an artwork preview")
	}
	a := newTestApp()
	cover := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for y := range 128 {
		for x := range 128 {
			zc := uint8((x + y) / 2)
			cover.SetRGBA(x, y, color.RGBA{R: 30 + zc, G: 65 + uint8(y), B: 130 + uint8(x/2), A: 255})
		}
	}
	art := ui.NewBitmap(cover)
	view := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Padding(34).Gap(35).AlignItems(ui.Center).Background(ui.Hex("#16151D")).Children(func() {
			ui.Box(c).Size(320, 320).Shrink(0).Children(func() {
				a.styledCover(c, "cassette", art, 320, 1, false)
			})
			ui.Column(c).Grow(1).Gap(17).Children(func() {
				ui.Text(c, "THE LETTERS WE KEEP").FontSize(13).FontWeight(700).TextColor(ui.Hex("#B5A7CC"))
				ui.Text(c, "The night folds into morning").FontSize(27).FontWeight(700).TextColor(white)
				ui.Text(c, "And the streetlights let us go").FontSize(23).TextColor(white.Alpha(0.55))
			})
		})
	}, 766, 388)
	view.Frame()
	saveTestFrame(t, view, "cassette-lyrics-preview.png")
	turntable := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.Hex("#16151D")).Children(func() {
			a.turntableCover(c, art, 360, 1, true)
		})
	}, 360, 360)
	turntable.Frame()
	saveTestFrame(t, turntable, "turntable-lyrics-preview.png")
}
