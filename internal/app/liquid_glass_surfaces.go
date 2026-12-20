package app

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

const liquidGlassThemeID = "liquid-glass"

var liquidGlassTheme = appColorTheme{
	id: liquidGlassThemeID, name: "Liquid Glass", dark: true,
	bg: "#09111F", sidebar: "#142238", text: "#F3F8FF", accent: "#9CE9FC", onAccent: "#0D263B",
}

var liquidGlassIdentity = surfaceIdentity{
	raised: ui.Hex("#20364C"), selected: ui.Hex("#B4EDFC"), onSelected: ui.Hex("#0A2538"),
	variant: ui.Hex("#BECDDD"), outline: ui.Hex("#405A73"), nowPlaying: ui.Hex("#0B1527"),
	controlRadius: 16, panelRadius: 25, navRadius: 18, cardRadius: 20, chipRadius: 11, artRadius: 13, spacing: 6, liquidGlass: true,
	enter: ui.Animation{Duration: 210 * time.Millisecond, Ease: ui.CubicBezier(.17, .7, .21, 1)},
}

func (p palette) liquidGlassSelected() bool { return p.identity != nil && p.identity.liquidGlass }

type liquidRole uint8

const (
	liquidTile liquidRole = iota
	liquidChrome
	liquidDialog
	liquidLens
	liquidPlate
)

type liquidSurface struct {
	bed      ui.Color
	role     liquidRole
	strength float32
}

// Only intentional optical surfaces sample the pixels underneath. A large
// inspector, a dense grid of cards, and software rendering use the cheaper
// composited glass instead. The limit is in physical pixels, not DIPs.
func (m liquidSurface) refracts(r ui.Rect, scale float32) bool {
	const maxOpticalPixels = 142_000
	return m.strength > 0 && (m.role == liquidChrome || m.role == liquidDialog || m.role == liquidLens) &&
		r.W > 0 && r.H > 0 && (r.W+16)*(r.H+16)*scale*scale <= maxOpticalPixels
}

func (m liquidSurface) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	prefs := p.Preferences()
	radius := min(max(radii[0], radii[1], radii[2], radii[3]), min(r.W, r.H)/2)
	ink := m.bed.Mix(ui.Hex("#081421"), .53)
	if prefs.HighContrast || prefs.ReduceTransparency {
		p.FillRadii(r, radii, ink.Alpha(1))
		if prefs.HighContrast {
			p.Stroke(r, white.Alpha(.86), radius, 1.5)
		}
		return
	}
	optical := p.Accelerated() && m.refracts(r, p.Scale())
	hue := m.bed.Mix(ui.Hex("#9AD8EC"), .24)
	if optical {
		// True refraction of app content, not system/desktop capture. Clear
		// glass has a short blur and the actual rounded lens bezel.
		glass.Paint(p, r, radius, (glass.Glass{
			Style: glass.Clear, Clarity: .84, Tint: hue.Alpha(.12),
		}).WithStrength(min(m.strength, .73)))
	}
	top, bottom := float32(.73), float32(.88)
	switch m.role {
	case liquidTile:
		top, bottom = .78, .93
	case liquidDialog:
		top, bottom = .84, .96
	case liquidLens:
		top, bottom = .58, .85
	case liquidPlate:
		top, bottom = .31, .55
	}
	// The dark body protects text from bright content behind it. The
	// top bevel picks up sky light; the underside is heavier and cooler.
	p.FillGradient(r, ui.LinearGradient{Angle: 160, From: hue.Mix(ink, .58).Alpha(top), To: ink.Alpha(bottom)}, radius)
	p.Stroke(r, ui.Hex("#D5F4FF").Alpha(.33), radius, .8)
	if m.role == liquidTile || r.W <= 2*radius+8 || r.H < 16 {
		return
	}
	in := insetLiquidRect(r, 1.5)
	p.Stroke(in, ui.Hex("#06122A").Alpha(.62), max(1, radius-1.5), 1)
	// Directional caustics read as reflected light instead of yet another
	// uniform neon outline. Keep the light source in the same place in RTL.
	x := r.X + max(6, radius*.7)
	w := min(r.W*.68, r.W-2*(x-r.X))
	p.FillGradient(ui.Rect{X: x, Y: r.Y + 1.4, W: w, H: 1.65}, ui.LinearGradient{
		Angle: 90, From: white.Alpha(.64), To: white.Alpha(.02),
	}, .8)
	p.FillGradient(ui.Rect{X: r.X + r.W - w - (x - r.X), Y: r.Y + r.H - 2.8, W: w, H: 1.45}, ui.LinearGradient{
		Angle: 90, From: ui.Transparent, To: ui.Hex("#A6E5FF").Alpha(.36),
	}, .7)
}

func insetLiquidRect(r ui.Rect, n float32) ui.Rect {
	return ui.Rect{X: r.X + n, Y: r.Y + n, W: max(0, r.W-2*n), H: max(0, r.H-2*n)}
}

func (a *app) liquidSurface(el ui.Element, bed ui.Color, radius float32, role liquidRole) ui.Element {
	return el.Radius(radius).Material(liquidSurface{bed: bed, role: role, strength: float32(a.settings.GlassIntensity)})
}

func (a *app) liquidDialogSurface(panel ui.Element) {
	if a.pal.liquidGlassSelected() {
		a.liquidSurface(panel.Border(0, ui.Transparent), a.pal.sidebar, 23, liquidDialog)
	}
}

// A still, bright optical background gives the translucent shell something
// to transmit. No full-size image, shader, or animation clock is created.
func liquidGlassShell(c *ui.Context, e ui.Element, p palette) {
	if prefs := c.Preferences(); prefs.HighContrast || prefs.ReduceTransparency {
		e.Background(p.bg)
		return
	}
	e.LinearGradient(ui.LinearGradient{Angle: 128, Stops: []ui.GradientStop{
		{Color: ui.Hex("#294967"), At: 0},
		{Color: ui.Hex("#152F4A"), At: .24},
		{Color: ui.Hex("#223658"), At: .43},
		{Color: p.bg, At: 1},
	}})
}
