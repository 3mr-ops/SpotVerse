package app

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func TestWaitingCoverPreviewRestsUntilArtworkArrives(t *testing.T) {
	a := newTestApp()
	const source = "https://i.scdn.co/image/ab67616d0000b2734cacd8997b3641fca4bbff99"
	original := spotify.OriginalCover(source, 1400)
	fallback := regularCoverRequest(source, 600)
	a.art.busy[original] = true
	a.art.busy[fallback] = true
	a.openListCoverPreview("Cover", source, ui.Rect{})
	builds := 0
	v := ui.NewTester(func(c *ui.Context) {
		builds++
		a.coverPreviewLayer(c)
	}, 400, 320)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	v.Advance(200 * time.Millisecond)
	start := builds
	v.Advance(time.Second)
	if n := builds - start; n != 0 {
		t.Errorf("a still preview rebuilt %d times while waiting for art, want 0", n)
	}

	// A posted cache completion invalidates the real window through app.post.
	// Drive the equivalent frame in the headless tester.
	picture := image.NewRGBA(image.Rect(0, 0, 2, 2))
	draw.Draw(picture, picture.Bounds(), image.NewUniform(color.RGBA{R: 220, A: 255}), image.Point{}, draw.Src)
	a.art.art[original] = &artwork{bmp: ui.NewBitmap(picture)}
	v.Frame()
	if p := v.Image().RGBAAt(200, 160); p.R < 190 || p.G > 30 || p.B > 30 {
		t.Fatalf("the loaded cover was not painted: %+v", p)
	}
}
