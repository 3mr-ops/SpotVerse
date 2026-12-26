package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const jewelStackDissolve = 260 * time.Millisecond

// The two retained textures belong to one physical slot. An interrupted
// fade finishes its current blend, then coalesces to the most recent
// target. No texture chain, accumulated ghosts, or semantic rebuilds.
type jewelStackSlotMotion struct {
	shown, outgoing jewelDecorRaster
	changedAt       time.Time
}
type jewelStackMotion struct {
	slots       [4]jewelStackSlotMotion
	side, scale float32
}

type jewelStackGeometry struct {
	outer, face, caseRect ui.Rect
	angle                 float32
}

func jewelStackSlotGeometry(r ui.Rect, side float32, i int) jewelStackGeometry {
	n := side * .73
	angle := [4]float32{-21, -12, 23, 34}[i]
	cy := r.Y + r.H*.46
	x, y := r.X+side*.035+float32(i)*side*.105, cy-side*.78-float32(i)*side*.035
	if i >= 2 {
		x = r.X + r.W - n - side*.02 - float32(i-2)*side*.14
		y = cy + side*.13 + float32(i-2)*side*.045
	}
	sin, cos := math.Sincos(float64(angle) * math.Pi / 180)
	const margin = 22
	extent := n*float32(math.Abs(sin)+math.Abs(cos)) + 2*margin
	return jewelStackGeometry{
		outer:    ui.Rect{X: x + (n-extent)*.5, Y: y + (n-extent)*.5, W: extent, H: extent},
		face:     ui.Rect{W: n + 2*margin, H: n + 2*margin},
		caseRect: ui.Rect{X: x, Y: y, W: n, H: n}, angle: angle,
	}
}
func paintJewelStackRaster(p *ui.Painter, r ui.Rect, texture jewelDecorRaster, alpha float32) {
	if texture.canvas == nil || alpha <= 0 {
		return
	}
	if alpha >= 1 {
		p.ImageRegion(texture.canvas.Bitmap(), ui.Rect{}, r, ui.ImageOptions{})
		return
	}
	p.ImageRegion(texture.canvas.Bitmap(), ui.Rect{}, r, ui.ImageOptions{Tint: white.Alpha(alpha)})
}
func paintJewelStackShell(p *ui.Painter, g jewelStackGeometry, d jewelTones) {
	b := g.caseRect
	n := b.W
	p.Transform(ui.Rotation(g.angle), b.X+n*.5, b.Y+n*.5, func() {
		p.Fill(b, d.plate.Alpha(.75), 4)
		p.Stroke(b, d.rim, 4, 1)
		disc := insetLiquidRect(b, n*.055)
		p.Fill(disc, d.shine, disc.W*.5)
		hub := insetLiquidRect(b, n*.414)
		p.Fill(hub, d.bed, hub.W*.5)
	})
}
func (s *jewelStackSlotMotion) paint(p *ui.Painter, r ui.Rect, now time.Time) {
	if s.changedAt.IsZero() {
		paintJewelStackRaster(p, r, s.shown, 1)
		return
	}
	progress := clamp01(float32(now.Sub(s.changedAt)) / float32(jewelStackDissolve))
	progress = progress * progress * (3 - 2*progress)
	// The entire acrylic case, shadow and artwork dissolve together. At
	// the endpoints only one opaque source remains, with no trailing pop.
	paintJewelStackRaster(p, r, s.outgoing, 1-progress)
	paintJewelStackRaster(p, r, s.shown, progress)
	p.AnimationFrameRate(activePaintFPS)
}

// Draw only cached, axis-aligned tilted textures in warm animation frames.
// Decode at most one new source face per paint; other slots retain their
// current pose until their raster is available rather than blinking.
func paintJewelArtworkStackMotion(p *ui.Painter, r ui.Rect, d jewelTones, side float32, stack jewelStack, m *jewelStackMotion, animate bool) {
	d = jewelPrismTones(d)
	now := p.Now()
	if m.side != 0 && (m.side != side || m.scale != p.Scale()) {
		// A real resize/DPI change is a layout boundary, not a record swap.
		// Never stretch an outgoing raster across incompatible geometry.
		m.slots = [4]jewelStackSlotMotion{}
		animate = false
	}
	m.side, m.scale = side, p.Scale()
	old := m.slots
	budget := 1
	for _, i := range [4]int{1, 0, 3, 2} {
		g := jewelStackSlotGeometry(r, side, i)
		s := &m.slots[i]
		var reusable jewelDecorRaster
		if !s.changedAt.IsZero() {
			if animate && now.Sub(s.changedAt) < jewelStackDissolve {
				s.paint(p, g.outer, now)
				continue
			}
			// Retired angle texture may be recycled immediately for the next
			// target; settled slots do not retain extra textures.
			reusable = s.outgoing
			s.outgoing, s.changedAt = jewelDecorRaster{}, time.Time{}
		}
		art := stack.bitmaps[i]
		present := stack.present[i] || art != nil
		if !present {
			if s.shown.canvas == nil {
				continue
			}
			if animate {
				s.outgoing, s.shown, s.changedAt = s.shown, jewelDecorRaster{}, now
				s.paint(p, g.outer, now)
			} else {
				s.shown = jewelDecorRaster{}
			}
			continue
		}
		key := jewelDecorKey{tones: d, arts: [4]*ui.Bitmap{art}, measure: g.caseRect.W}
		if s.shown.ready(p, g.outer, key) {
			s.paint(p, g.outer, now)
			continue
		}
		// Old and current banks include slot migrations and duplicate covers.
		// Faces remain immutable; only a retired rotated texture is recycled.
		var shared *jewelDecorRaster
		for _, bank := range [2][4]jewelStackSlotMotion{m.slots, old} {
			for _, slot := range bank {
				for _, candidate := range [2]jewelDecorRaster{slot.shown, slot.outgoing} {
					if candidate.face != nil && candidate.face.ready(p, g.face, key) {
						shared = candidate.face
						break
					}
				}
				if shared != nil {
					break
				}
			}
			if shared != nil {
				break
			}
		}
		if shared == nil {
			if budget == 0 {
				if s.shown.canvas != nil {
					paintJewelStackRaster(p, g.outer, s.shown, 1)
				} else if !animate {
					paintJewelStackShell(p, g, d)
				}
				p.After(12 * time.Millisecond)
				continue
			}
			budget--
			shared = &jewelDecorRaster{}
		}
		face := shared.bitmap(p, g.face, key, func(cp *ui.Painter, _ ui.Rect) {
			const margin = 22
			b := ui.Rect{X: margin, Y: margin, W: g.caseRect.W, H: g.caseRect.H}
			cp.Shadow(b, 5, 4, 8, 10, -3, ui.Hex("#00070d").Alpha(.67))
			paintJewelStackFace(cp, b, art, d)
		})
		incoming := reusable
		if !animate {
			// Previous raster is not drawn in this frame, so ordinary/reduced
			// motion can reuse its allocation, exactly as the settled renderer.
			incoming = s.shown
		}
		incoming.face = shared
		incoming.bitmap(p, g.outer, key, func(cp *ui.Painter, b ui.Rect) {
			draw := ui.Rect{X: (b.W - g.face.W) * .5, Y: (b.H - g.face.H) * .5, W: g.face.W, H: g.face.H}
			cp.Transform(ui.Rotation(g.angle), b.W*.5, b.H*.5, func() { cp.ImageRegion(face, ui.Rect{}, draw, ui.ImageOptions{}) })
		})
		if animate {
			s.outgoing, s.shown, s.changedAt = s.shown, incoming, now
		} else {
			s.shown = incoming
		}
		s.paint(p, g.outer, now)
	}
}
