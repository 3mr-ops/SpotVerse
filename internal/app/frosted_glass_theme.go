package app

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

// This is the app theme's matte body, separate from the optical Deep Glass
// visualizer, folder cover glass, the mini player and Windows taskbar.
type frostedAppRole uint8

const (
	frostedAppSidebar frostedAppRole = iota
	frostedAppChrome
	frostedAppDock
	frostedAppPanel
	frostedAppDialog
	frostedAppSelection
)

type frostedAppSurface struct {
	bed      ui.Color
	role     frostedAppRole
	strength float32
}

func (m frostedAppSurface) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if !(r.W > 0 && r.H > 0) {
		return
	}
	prefs := p.Preferences()
	radius := min(max(radii[0], radii[1], radii[2], radii[3]), min(r.W, r.H)/2)
	strength := min(1, max(0, m.strength))
	smoke := m.bed.Mix(ui.Hex("#101825"), .32)
	if prefs.HighContrast || prefs.ReduceTransparency || strength <= 0 {
		p.FillRadii(r, radii, smoke.Alpha(1))
		if prefs.HighContrast {
			p.Stroke(r, white.Alpha(.92), radius, 1)
		}
		return
	}
	// The softness comes from the defocused shell field and an even matte
	// wash. A translucent body, not a rim simulating refracted light.
	top, bottom := float32(.30), float32(.21)
	switch m.role {
	case frostedAppSidebar:
		top, bottom = .39, .31
	case frostedAppChrome:
		// Scroll content can pass beneath the bars; don't let its edges
		// compete with the controls on top.
		top, bottom = .12, .08
	case frostedAppDock:
		// The transport sits over the page's densest moving text. Keep
		// the material grain and a little color transmission, not words.
		top, bottom = .045, .028
	case frostedAppDialog:
		top, bottom = .057, .038
	case frostedAppSelection:
		top, bottom = .19, .14
	}
	face := smoke.Mix(ui.Hex("#C7D3DE"), .12)
	p.FillGradient(r, ui.LinearGradient{Angle: 155, Oklab: true,
		From: face.Alpha(1 - top*strength), To: smoke.Alpha(1 - bottom*strength),
	}, radius)
	if r.W >= 16 && r.H >= 14 {
		paintFrostedAppGrain(p, r, radius, strength)
	}
	p.Stroke(r, ui.Hex("#D6E4EE").Alpha(.17), radius, .8)
}

// One lazy 256² procedural texture shared across all frosted app surfaces.
// It is app-owned noise, not an album image or something captured behind
// the window. No per-panel image, source copy, resize or frame request.
const (
	frostedGrainSize  = 256
	frostedGrainLimit = 8
)

var frostedAppGrain = sync.OnceValue(func() *ui.Bitmap {
	img := image.NewNRGBA(image.Rect(0, 0, frostedGrainSize, frostedGrainSize))
	cell := uint32(0x7d26c59b)
	for y := range frostedGrainSize {
		for x := range frostedGrainSize {
			cell ^= cell << 13
			cell ^= cell >> 17
			cell ^= cell << 5
			switch v := cell & 31; {
			case v < 9:
				value := uint8(226 + (cell>>11)&15)
				img.SetNRGBA(x, y, color.NRGBA{R: value, G: value, B: value, A: uint8(6 + (cell>>19)&15)})
			case v > 24:
				img.SetNRGBA(x, y, color.NRGBA{A: uint8(5 + (cell>>15)&15)})
			}
		}
	}
	return ui.NewBitmap(img).Pixelated()
})

func frostedGrainGrid(w, h, scale float32) (stride float32, cols, rows int) {
	if !(w > 0 && h > 0 && scale > 0) || math.IsInf(float64(max(w, h, scale)), 0) {
		return 0, 0, 0
	}
	// Usually one grain texel per physical pixel. Very large panes get
	// slightly coarser grain instead of adding more tile draw commands.
	stride = max(frostedGrainSize/scale, max(w, h)/frostedGrainLimit)
	cols = min(frostedGrainLimit, int(math.Ceil(float64(w/stride))))
	rows = min(frostedGrainLimit, int(math.Ceil(float64(h/stride))))
	return
}

func paintFrostedAppGrain(p *ui.Painter, r ui.Rect, radius, strength float32) {
	stride, cols, rows := frostedGrainGrid(r.W, r.H, p.Scale())
	if cols == 0 || rows == 0 {
		return
	}
	fleck := frostedAppGrain()
	opts := ui.ImageOptions{Tint: white.Alpha(strength)}
	p.Clip(r, radius, func() {
		for y := range rows {
			for x := range cols {
				p.ImageRegion(fleck, ui.Rect{}, ui.Rect{
					X: r.X + float32(x)*stride, Y: r.Y + float32(y)*stride, W: stride, H: stride,
				}, opts)
			}
		}
	})
}

type frostedWindowField struct {
	bg, sidebar, accent ui.Color
	strength            float32
}

func (m frostedWindowField) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if !(r.W > 0 && r.H > 0) {
		return
	}
	// Broad, deliberately detail-free tones give the glass something real
	// to transmit. No album pixels, backbuffer, texture or time dependency.
	cold := m.sidebar.Mix(m.bg, .50)
	lit := m.sidebar.Mix(m.accent, .33).Mix(ui.Hex("#8493A0"), .19)
	p.FillGradient(r, ui.LinearGradient{
		Angle: 150, Oklab: true, From: cold, To: m.bg,
	}, 0)
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: .25, Y: .31}, Radius: max(r.W*.79, r.H*.88), Oklab: true,
		Stops: []ui.GradientStop{
			{Color: lit.Alpha(m.strength), At: 0},
			{Color: lit.Mix(cold, .42).Alpha(.57*m.strength), At: .46},
			{Color: cold.Alpha(0), At: 1},
		},
	}, 0)
}

func (a *app) frostedAppShell(c *ui.Context, e ui.Element, p palette, covered bool) {
	prefs := c.Preferences()
	strength := float32(min(1, max(0, a.settings.GlassIntensity)))
	if covered || c.WindowHidden() || strength <= 0 || prefs.HighContrast || prefs.ReduceTransparency {
		e.Background(p.bg)
		return
	}
	e.Material(frostedWindowField{bg: p.bg, sidebar: p.sidebar, accent: p.accent, strength: strength})
}

func (a *app) frostedAppPane(e ui.Element, bed ui.Color, radius float32, role frostedAppRole) {
	e.Radius(radius).Material(frostedAppSurface{bed: bed, role: role, strength: float32(a.settings.GlassIntensity)})
}

func (a *app) frostedAppChoice(e ui.Element, p palette, fill ui.Color, selected bool) {
	if !selected {
		e.Background(fill)
		return
	}
	bed := p.sidebar.Mix(p.accent, .23)
	a.frostedAppPane(e, bed, p.identity.navRadius, frostedAppSelection)
}
