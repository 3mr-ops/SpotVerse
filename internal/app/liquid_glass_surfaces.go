package app

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

const liquidGlassThemeID = "liquid-glass"

var liquidGlassTheme = appColorTheme{
	id: liquidGlassThemeID, name: "Frosted Glass", dark: true,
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
	liquidFolder // repeated; never samples the live backdrop
)

type liquidSurface struct {
	bed      ui.Color
	role     liquidRole
	strength float32
	cover    *ui.Bitmap
	edge     ui.Color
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
		ink.A = 255
		p.FillRadii(r, radii, ink)
		if prefs.HighContrast {
			p.Stroke(r, white.Alpha(.86), radius, 1.5)
		}
		return
	}
	if m.role == liquidFolder {
		m.paintFolderFrost(p, r, radii, radius, ink)
		return
	}
	optical := p.Accelerated() && m.refracts(r, p.Scale())
	hue := m.bed.Mix(ui.Hex("#D5E4E9"), .19)
	if optical {
		// True refraction of app content, not system/desktop capture. Clear
		// glass has a short blur and the actual rounded lens bezel.
		glass.Paint(p, r, radius, (glass.Glass{
			Style: glass.Clear, Clarity: .84, Tint: hue.Alpha(.12),
		}).WithStrength(min(m.strength, .73)))
	}
	top, middle, bottom := float32(.62), float32(.76), float32(.89)
	glint := float32(.46)
	switch m.role {
	case liquidTile:
		top, middle, bottom, glint = .62, .76, .86, .25
	case liquidDialog:
		top, middle, bottom, glint = .79, .88, .96, .36
	case liquidLens:
		top, middle, bottom, glint = .52, .69, .85, .49
	case liquidPlate:
		top, middle, bottom, glint = .29, .41, .56, .28
	}
	// Frost has a softly lit face, a deeper well under labels, and one
	// directional edge. The cold wash no longer replaces every surface.
	p.FillGradient(r, ui.LinearGradient{Angle: 163, Oklab: true, Stops: []ui.GradientStop{
		{Color: hue.Mix(ink, .36).Alpha(top), At: 0},
		{Color: m.bed.Mix(ink, .48).Alpha(middle), At: .42},
		{Color: ink.Alpha(bottom), At: 1},
	}}, radius)
	p.Stroke(r, ui.Hex("#D9E7F1").Alpha(.18), radius, .8)
	if m.role != liquidTile && r.W > 2*radius+8 && r.H >= 16 {
		in := insetLiquidRect(r, 1.5)
		p.Stroke(in, ui.Hex("#07141F").Alpha(.36), max(1, radius-1.5), .7)
	}
	liquidEdgeLight(p, r, radius, ui.Hex("#E1F0F6"), glint)
}

func liquidEdgeLight(p *ui.Painter, r ui.Rect, radius float32, tint ui.Color, glint float32) {
	if r.W < 8 || r.H < 8 || glint <= 0 {
		return
	}
	// Follow the same rounded silhouette as the surface border. A gradient
	// over a straight strip would cross its corner and end in a visible seam.
	// Light stays in the same physical direction in RTL, fading smoothly
	// around the cap into the quieter far edge.
	const inset = float32(1.15)
	radius = min(radius, min(r.W, r.H)/2)
	p.StrokeGradient(insetLiquidRect(r, inset), ui.LinearGradient{Angle: 145, Stops: []ui.GradientStop{
		{Color: tint.Alpha(glint), At: 0},
		{Color: tint.Alpha(glint * .65), At: .24},
		{Color: tint.Alpha(glint * .15), At: .63},
		{Color: tint.Alpha(glint * .035), At: 1},
	}}, max(0, radius-inset), 1.45)
}

func insetLiquidRect(r ui.Rect, n float32) ui.Rect {
	return ui.Rect{X: r.X + n, Y: r.Y + n, W: max(0, r.W-2*n), H: max(0, r.H-2*n)}
}

func (a *app) liquidSurface(el ui.Element, bed ui.Color, radius float32, role liquidRole) ui.Element {
	return el.Radius(radius).Material(liquidSurface{bed: bed, role: role, strength: float32(a.settings.GlassIntensity)})
}

func (a *app) liquidDialogSurface(panel ui.Element) {
	if a.pal.liquidGlassSelected() {
		if a.npOpen {
			a.liquidSurface(panel.Border(0, ui.Transparent), a.pal.sidebar, 23, liquidDialog)
		} else {
			a.frostedAppPane(panel.Border(0, ui.Transparent), a.pal.sidebar, 23, frostedAppDialog)
		}
	}
}

func liquidCachedFrost(art *artwork) *ui.Bitmap {
	if art == nil || art.failed || art.backdrop == nil {
		return nil
	}
	w, h := art.backdrop.Size()
	if w <= 0 || h <= 0 || max(w, h) > 48 {
		return nil
	}
	return art.backdrop
}

func (a *app) folderGlassBed(el ui.Element, front *artwork, edge ui.Color) {
	frost := liquidCachedFrost(front)
	charcoal := ui.Hex("#33373D")
	if front != nil && front.tint.A > 0 {
		// Just enough color to tie the glass to the real stack, not enough
		// to recolor the tile or its clean cover pixels.
		charcoal = charcoal.Mix(front.tint, .08)
	}
	el.Material(liquidSurface{
		bed: charcoal, role: liquidFolder, strength: float32(a.settings.GlassIntensity),
		cover: frost, edge: edge,
	})
}

func (m liquidSurface) paintFolderFrost(p *ui.Painter, r ui.Rect, radii [4]float32, radius float32, ink ui.Color) {
	p.FillRadii(r, radii, ink)
	if m.cover != nil {
		p.Clip(r, radius, func() { p.Image(m.cover, r, ui.Cover) })
	}
	amount := min(1, max(0, m.strength))
	sheen := m.bed.Mix(ui.Hex("#C5D0D9"), .19)
	p.FillGradient(r, ui.LinearGradient{Angle: 157, Oklab: true, Stops: []ui.GradientStop{
		{Color: sheen.Alpha(1 - .24*amount), At: 0},
		{Color: m.bed.Alpha(1 - .15*amount), At: .36},
		{Color: ink.Alpha(1 - .08*amount), At: 1},
	}}, radius)
	p.Stroke(r, m.edge, radius, .85)
	liquidEdgeLight(p, r, radius, ui.Hex("#E2EBF5"), .32*amount)
}
