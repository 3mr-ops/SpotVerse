package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

type themeSketchKind uint8

const (
	standardThemeSketch themeSketchKind = iota
	materialThemeSketch
	paperThemeSketch
	signalThemeSketch
	matrixThemeSketch
	carbonThemeSketch
	pixelThemeSketch
)

func themeSketchFor(id string) (themeSketchKind, string) {
	switch id {
	case dotMatrixTheme:
		return matrixThemeSketch, "Quick actions"
	case carbonThemeID:
		return carbonThemeSketch, "Your shortcuts"
	case pixelAppThemeID:
		return pixelThemeSketch, "Playback & controls"
	case "material-light", "material-dark":
		return materialThemeSketch, "Top navigation band"
	case studioPaperTheme:
		return paperThemeSketch, "Editorial Home"
	case "signal":
		return signalThemeSketch, "Poster and lyrics"
	default:
		return standardThemeSketch, "Standard layout"
	}
}

// Only constructed while requested: vector diagrams, not live page previews.
func (a *app) themeComparison(c *ui.Context) {
	ui.Column(c).FillWidth().Gap(6).Padding(6, 12, 12, 12).Children(func() {
		ui.Text(c.Key("legend"), l10n.T("Layout sketches for wide windows")).TextColor(a.pal.muted).FontSize(11)
		ui.Row(c.Key("samples")).FillWidth().Wrap().Gap(8).Children(func() {
			for _, t := range appearanceThemeOptions {
				a.themeSample(c.Key(t.id), t)
			}
		})
	})
}

func (a *app) themeSample(c *ui.Context, t appColorTheme) {
	sketch, label := themeSketchFor(t.id)
	id, dark := t.id, t.dark
	if t.id == materialLightAppID {
		id = a.settings.preferredMaterialVariant()
		dark = id == materialDarkAppID
	}
	p := a.themePalette(id, dark)
	rtl := c.Direction() == ui.RightToLeft
	ui.Column(c).Basis(128).MinWidth(0).Grow(1).Gap(5).Padding(7).Radius(8).Border(1, a.pal.hairline).Children(func() {
		ui.Text(c.Key("name"), l10n.T(t.name)).TextColor(a.pal.text).FontSize(11).FontWeight(650).MinWidth(0)
		ui.Box(c.Key("layout")).FillWidth().Height(62).Draw(func(painter *ui.Painter, r ui.Rect) {
			drawThemeSketch(painter, r, p, sketch, rtl)
		})
		ui.Text(c.Key("kind"), l10n.T(label)).TextColor(a.pal.muted).FontSize(10).MinWidth(0)
	})
}

func drawThemeSketch(painter *ui.Painter, bounds ui.Rect, p palette, sketch themeSketchKind, rtl bool) {
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	cardRadius, chipRadius := float32(9), float32(5)
	surface := p.sidebar
	if identity := p.identity; identity != nil {
		cardRadius, chipRadius = identity.cardRadius, identity.chipRadius
		surface = identity.raised
	}
	painter.Fill(bounds, p.hairline.Mix(p.text, .15), cardRadius)
	inner := ui.Rect{X: bounds.X + 1, Y: bounds.Y + 1, W: max(0, bounds.W-2), H: max(0, bounds.H-2)}
	painter.Fill(inner, p.bg, max(0, cardRadius-1))

	// A fixed drawing grid makes the diagram scale with any width. Reflect positions, not colors or actual text.
	block := func(x, y, w, h, radius float32, color ui.Color) {
		if rtl {
			x = 120 - x - w
		}
		width, height := inner.W*w/120, inner.H*h/60
		painter.Fill(ui.Rect{
			X: inner.X + inner.W*x/120, Y: inner.Y + inner.H*y/60,
			W: width, H: height,
		}, color, min(radius, width/2, height/2))
	}
	mid := surface.Mix(p.text, .17)
	ink := surface.Mix(p.text, .67)
	tint := surface.Mix(p.accent, .46)
	switch sketch {
	case pixelThemeSketch:
		block(5, 5, 21, 50, 0, p.sidebar)
		block(8, 8, 15, 7, 0, p.accent)
		for i := range 3 {
			block(8, 18+float32(i)*9, 15, 6, 0, mid)
		}
		block(30, 5, 84, 5, 0, mid)
		for i := range 3 {
			x := 30 + 28*float32(i)
			block(x, 14, 25, 30, 0, surface)
			block(x+2, 16, 21, 18, 0, tint)
			block(x+2, 36, 21, 6, 0, p.bg)
		}
		for i := range 5 {
			block(39+float32(i)*13, 47, 10, 5, 0, tint)
		}
		for i := range 12 {
			block(33+float32(i)*6.5, 54, 4.5, 1, 0, ink)
		}
	case carbonThemeSketch:
		block(5, 5, 24, 50, 5, p.sidebar)
		block(9, 12, 16, 5, 2, p.accent)
		block(9, 22, 16, 4, 2, mid)
		block(9, 30, 16, 4, 2, mid)
		block(9, 39, 16, 4, 2, mid)
		block(35, 7, 34, 4, 1, p.text)
		for i := range 3 {
			x := 35 + 27*float32(i)
			for j := range 2 {
				y := 16 + 17*float32(j)
				color := surface
				if i == 0 && j == 0 {
					color = p.accent
				}
				block(x, y, 23, 14, 3, color)
				block(x+3, y+3, 5, 6, 2, p.hairline)
			}
		}
		block(35, 52, 77, 5, 2, mid)
	case materialThemeSketch:
		block(5, 5, 110, 15, cardRadius, surface)
		block(9, 8, 24, 9, chipRadius, p.accent)
		block(40, 11, 12, 3, 1, ink)
		block(58, 11, 15, 3, 1, ink)
		block(96, 9, 14, 7, chipRadius, mid)
		block(7, 25, 106, 10, cardRadius, tint)
		block(7, 39, 50, 15, cardRadius, mid)
		block(63, 39, 50, 15, cardRadius, surface)
	case paperThemeSketch:
		block(7, 7, 40, 36, chipRadius, tint)
		block(11, 10, 32, 29, chipRadius, p.accent)
		block(11, 33, 24, 2, 1, p.onAccent)
		block(54, 10, 19, 2, 1, p.accent)
		block(54, 17, 52, 5, 1, p.text)
		block(54, 24, 34, 5, 1, p.text)
		block(54, 34, 45, 2, 1, ink)
		block(7, 48, 106, 1, 0, mid)
		block(7, 51, 31, 5, chipRadius, mid)
		block(44, 51, 31, 5, chipRadius, mid)
		block(81, 51, 32, 5, chipRadius, mid)
	case matrixThemeSketch:
		block(5, 5, 19, 50, chipRadius, surface)
		for i := range 5 {
			block(9, 9+float32(i)*9, 11, 5, 1, mid)
		}
		block(30, 5, 84, 21, chipRadius, surface)
		for x := range 8 {
			for y := range 3 {
				block(81+float32(x)*3.2, 9+float32(y)*3, 1.3, 1.3, 1, p.accent)
			}
		}
		block(36, 12, 30, 4, 0, p.text)
		for i := range 4 {
			block(30+float32(i)*21, 30, 18, 16, 2, mid)
		}
		block(30, 51, 84, 4, 1, p.accent)
	case signalThemeSketch:
		block(5, 5, 110, 42, cardRadius, surface)
		block(9, 9, 40, 34, chipRadius, tint)
		block(13, 12, 32, 28, chipRadius, p.accent)
		block(18, 30, 21, 3, 1, p.onAccent)
		block(56, 13, 24, 2, 1, mid)
		block(56, 20, 52, 5, 2, p.text)
		block(56, 28, 35, 3, 1, ink)
		block(56, 35, 42, 3, 1, ink)
		block(8, 51, 104, 3, 2, mid)
		block(8, 51, 37, 3, 2, p.accent)
	default:
		block(5, 5, 24, 50, chipRadius, surface)
		block(9, 10, 15, 5, 2, p.accent)
		block(9, 20, 13, 2, 1, ink)
		block(9, 27, 11, 2, 1, ink)
		block(35, 7, 27, 4, 1, p.text)
		block(35, 15, 78, 13, cardRadius, tint)
		block(35, 33, 23, 16, chipRadius, mid)
		block(62, 33, 23, 16, chipRadius, mid)
		block(89, 33, 24, 16, chipRadius, mid)
		block(35, 52, 78, 3, 2, surface)
	}
}
