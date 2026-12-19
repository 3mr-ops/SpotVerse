package app

import "github.com/egoist/mygo/ui"

// The wave is tied to position, not to an animation clock. Draw at most
// forty half-waves and cut the final curve at the exact seek position.
func drawMaterialSeek(p *ui.Painter, r ui.Rect, frac float32, track, fill ui.Color, width float32) {
	if r.W <= 0 {
		return
	}
	cx := r.X + r.W*frac
	cy := r.Y + r.H/2
	if rem := r.X + r.W - cx - 4; rem > 0 {
		p.Fill(ui.Rect{X: cx + 4, Y: cy - 1.5, W: rem, H: 3}, track, 1.5)
	}
	var wave ui.Path
	wave.MoveTo(r.X, cy)
	step := max(float32(10), r.W/40)
	amplitude := float32(4.5)
	for x := r.X; x < cx; x += step {
		t := min(float32(1), (cx-x)/step)
		wave.QuadTo(x+t*step/2, cy+t*amplitude, x+t*step, cy+2*t*(1-t)*amplitude)
		amplitude = -amplitude
	}
	if frac > 0 {
		p.StrokePath(&wave, min(3.2, width), fill)
	}
	// Fixed broad marker, also visible on a paused empty or completed song.
	half := min(float32(2.5), r.W/2)
	marker := max(r.X+half, min(r.X+r.W-half, cx))
	p.Fill(ui.Rect{X: marker - half, Y: cy - 6, W: 2 * half, H: 12}, fill, half)
}
