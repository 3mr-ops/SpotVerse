package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// coverFaceRaster lives on the face's element, not in an app-wide atlas.
// Interactive tilt and spin only transform its bitmap. Repaint the source
// once for new art, accent or actual window DPI/size, not for perspective.
type coverFaceRaster struct {
	canvas *ui.Canvas
	art    *ui.Bitmap
	tint   ui.Color
}

func (f *coverFaceRaster) bitmap(p *ui.Painter, r ui.Rect, art *ui.Bitmap, tint ui.Color, draw func(*ui.Painter, ui.Rect)) *ui.Bitmap {
	const maxSide = 1024
	scale := min(p.Scale(), float32(maxSide)/max(1, r.W, r.H))
	w, h := max(1, int(r.W*scale+.5)), max(1, int(r.H*scale+.5))
	if f.canvas != nil {
		if oldW, oldH := f.canvas.Size(); oldW != w || oldH != h {
			f.canvas = nil
		}
	}
	dirty := f.canvas == nil || f.art != art || f.tint != tint
	if f.canvas == nil {
		f.canvas = ui.NewCanvas(w, h)
	}
	if dirty {
		f.art, f.tint = art, tint
		f.canvas.Draw(p, func(cp *ui.Painter) { draw(cp, ui.Rect{W: float32(w), H: float32(h)}) })
	}
	return f.canvas.Bitmap()
}

type compactDiscRasters struct{ blank, printed coverFaceRaster }

func (a *app) compactDiscCover(c *ui.Context, art *ui.Bitmap, in float32, track bool) {
	disc := ui.Box(c.Key("disc")).Fill()
	if track && !c.Preferences().ReduceMotion {
		const period = 5200 * time.Millisecond
		position := a.pl.Position().Truncate(coverSpinFrame)
		disc.Rotate(360 * float32(position%period) / float32(period))
		a.scheduleCoverSpin(c)
	}
	cache := ui.Local(disc, "disc-face-raster", func() compactDiscRasters { return compactDiscRasters{} })
	disc.Draw(func(p *ui.Painter, r ui.Rect) {
		if art == nil || in < 1 {
			bmp := cache.blank.bitmap(p, r, nil, ui.Color{}, func(cp *ui.Painter, box ui.Rect) {
				paintCompactDiscFace(cp, box, nil)
			})
			p.ImageRegion(bmp, ui.Rect{}, r, ui.ImageOptions{})
		}
		if art != nil && in > 0 {
			bmp := cache.printed.bitmap(p, r, art, ui.Color{}, func(cp *ui.Painter, box ui.Rect) {
				paintCompactDiscFace(cp, box, art)
			})
			p.ImageRegion(bmp, ui.Rect{}, r, ui.ImageOptions{Tint: white.Alpha(in)})
		}
	})
}

func paintCompactDiscFace(p *ui.Painter, r ui.Rect, art *ui.Bitmap) {
	cx, cy, side := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)
	square := func(size float32) ui.Rect {
		return ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
	}
	// The hole is cut into the texture along with the printed artwork and
	// grooves. Neither a spinning disc nor hover needs to rerun this mask.
	var path ui.Path
	path.Circle(cx, cy, side*.5).Circle(cx, cy, side*.0625).FillRule(ui.EvenOdd)
	p.ClipPath(&path, func() {
		p.FillConicGradient(r, ui.ConicGradient{Center: ui.Point{X: .5, Y: .5}, Stops: []ui.GradientStop{
			{Color: ui.Hex("#a6afb9"), At: 0}, {Color: ui.Hex("#eef5ff"), At: .13},
			{Color: ui.Hex("#b7cfec"), At: .23}, {Color: ui.Hex("#c6b8dc"), At: .30},
			{Color: ui.Hex("#a5adb5"), At: .47}, {Color: ui.Hex("#f9f9ff"), At: .60},
			{Color: ui.Hex("#b6dce1"), At: .70}, {Color: ui.Hex("#e2d9bf"), At: .80},
			{Color: ui.Hex("#a6afb9"), At: 1},
		}}, 0)
		groove := ui.Hex("#d5def3").Alpha(.65)
		for i := 1; i < 3; i++ {
			size := side * (1 - 2*float32(i)*.017)
			p.Stroke(square(size), groove, size/2, 1)
		}
		label := square(side * .63)
		p.Fill(label, ui.Hex("#353842"), label.W/2)
		if art != nil {
			p.Clip(label, label.W/2, func() { p.Image(art, label, ui.Cover) })
		}
		ring := square(side * .23)
		p.Fill(ring, ui.Hex("#cdd8e1").Alpha(.35), ring.W/2)
		p.Stroke(ring, white.Alpha(.65), ring.W/2, 1)
	})
}
