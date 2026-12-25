package app

import "github.com/egoist/mygo/ui"

// Retain only expensive, rotated neighboring cases and their shadows.
// The live disc and other controls stay independent of these static
// textures; a full-screen cache would add expensive blended pixels.
type jewelDecorKey struct {
	tones   jewelTones
	arts    [4]*ui.Bitmap
	measure float32
}
type jewelDecorRaster struct {
	canvas               *ui.Canvas
	face                 *jewelDecorRaster // immutable unrotated shared artwork face
	key                  jewelDecorKey
	width, height, scale float32
}

func (s *jewelDecorRaster) ready(p *ui.Painter, r ui.Rect, key jewelDecorKey) bool {
	if s.canvas == nil || s.key != key || s.width != r.W || s.height != r.H {
		return false
	}
	scale := min(p.Scale(), 2048/max(1, r.W, r.H))
	return s.scale == scale
}

func (s *jewelDecorRaster) bitmap(p *ui.Painter, r ui.Rect, key jewelDecorKey, draw func(*ui.Painter, ui.Rect)) *ui.Bitmap {
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	// Bound the optional decoration's memory on large/high-DPI displays.
	// A 1920px screen stays native resolution; no unbounded texture atlas.
	scale := min(p.Scale(), 2048/max(1, r.W, r.H))
	w, h := max(1, int(r.W*scale+.5)), max(1, int(r.H*scale+.5))
	dirty := s.canvas == nil || s.key != key || s.width != r.W || s.height != r.H || s.scale != scale
	if s.canvas != nil {
		ow, oh := s.canvas.Size()
		if ow != w || oh != h {
			s.canvas = nil
			dirty = true
		}
	}
	if s.canvas == nil {
		s.canvas = ui.NewCanvas(w, h)
	}
	if dirty {
		s.key, s.width, s.height, s.scale = key, r.W, r.H, scale
		s.canvas.DrawAtScale(p, scale, func(cp *ui.Painter) { draw(cp, ui.Rect{W: r.W, H: r.H}) })
	}
	return s.canvas.Bitmap()
}

func (s *jewelDecorRaster) paint(p *ui.Painter, r ui.Rect, key jewelDecorKey, draw func(*ui.Painter, ui.Rect)) {
	if bmp := s.bitmap(p, r, key, draw); bmp != nil {
		p.ImageRegion(bmp, ui.Rect{}, r, ui.ImageOptions{})
	}
}
