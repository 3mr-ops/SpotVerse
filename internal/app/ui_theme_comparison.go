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
	carbonThemeSketch
	pixelThemeSketch
	glassThemeSketch
	chromeThemeSketch
	y2kThemeSketch
	midnightThemeSketch
)

func themeSketchFor(id string) (themeSketchKind, string) {
	switch id {
	case carbonThemeID:
		return carbonThemeSketch, "Your shortcuts"
	case pixelAppThemeID:
		return pixelThemeSketch, "Playback & controls"
	case materialLightAppID, materialDarkAppID:
		return materialThemeSketch, "Top navigation band"
	case studioPaperTheme:
		return paperThemeSketch, "Editorial Home"
	case liquidGlassThemeID:
		return glassThemeSketch, "Glass"
	case chromeThemeID:
		return chromeThemeSketch, "Now Playing"
	case y2kThemeID:
		return y2kThemeSketch, "Window"
	case "midnight":
		return midnightThemeSketch, "Listening desk"
	case "signal":
		return signalThemeSketch, "Poster and lyrics"
	default:
		return standardThemeSketch, "Standard layout"
	}
}

func (a *app) themePreviewStyle(c *ui.Context, id string) (palette, themeSketchKind) {
	sketch, _ := themeSketchFor(id)
	previewID := id
	if id == materialLightAppID {
		previewID = a.settings.preferredMaterialVariant()
	}
	dark := c.Theme().Dark
	if t := selectedAppTheme(previewID); t != nil {
		dark = t.dark
	} else {
		switch a.settings.Appearance {
		case "light":
			dark = false
		case "dark":
			dark = true
		}
		// The current Simple theme also honors its old global accent, if any.
		if a.settings.AppTheme == "" && id == "" && a.pal.identity == nil {
			return a.pal, sketch
		}
	}
	return a.themePalette(previewID, dark), sketch
}

// Draw one miniature without opening a page, loading artwork, sampling the
// desktop, allocating a bitmap or driving an animation. It uses the actual
// renderer palette (including saved per-theme colors), and mirrors geometry.
func (a *app) themeThumbnail(c *ui.Context, id string, w, h float32) {
	p, sketch := a.themePreviewStyle(c, id)
	rtl := c.Direction() == ui.RightToLeft
	box := ui.Box(c).Height(h).PassThrough().AccessHidden(true)
	if w > 0 {
		box.Width(w).Shrink(0)
	} else {
		box.FillWidth()
	}
	box.Draw(func(painter *ui.Painter, r ui.Rect) {
		drawThemeSketch(painter, r, p, sketch, rtl)
	})
}

// A bigger companion gallery is still available in settings. The cards
// themselves now choose a theme, so there is no need to reopen the chooser.
func (a *app) themeComparison(c *ui.Context) {
	ui.Column(c).FillWidth().Gap(6).Padding(6, 12, 12, 12).Children(func() {
		ui.Text(c.Key("legend"), l10n.T("Layout sketches for wide windows")).TextColor(a.pal.muted).FontSize(11)
		ui.Row(c.Key("samples")).FillWidth().Wrap().Gap(8).
			Role(ui.RoleRadioGroup).Label(l10n.T("App theme")).FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
			a.themeSample(c.Key("simple"), appColorTheme{name: "Simple"})
			for _, t := range appearanceThemeOptions {
				a.themeSample(c.Key(t.id), t)
			}
		})
	})
}

func (a *app) themeSample(c *ui.Context, t appColorTheme) {
	_, label := themeSketchFor(t.id)
	p := a.pal
	name := l10n.T(t.name)
	selected := t.id == appThemeChoiceID(a.settings.AppTheme)
	tile := ui.ButtonBase(c).Column().Basis(128).MinWidth(0).Grow(0).Gap(5).Padding(7).Radius(9).
		AlignItems(ui.Stretch).Border(1, p.hairline).Background(p.sidebar).
		Role(ui.RoleRadio).Label(name).Checked(selected).AccessSelected(selected).FocusRing(true)
	if selected {
		tile.Border(1, p.accent).Background(p.accent.Alpha(.10))
	} else if tile.Hovered() {
		tile.Background(p.press)
	}
	if c.Preferences().HighContrast {
		tile.Border(1, p.text)
	}
	tile.Children(func() {
		ui.Row(c.Key("caption")).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c.Key("name"), name).TextColor(p.text).FontSize(11.5).FontWeight(700).
				Grow(1).MinWidth(0).MaxLines(2)
			if selected {
				identityIconAt(c, iconCheck, 12).TextColor(p.text).Shrink(0).PassThrough().AccessHidden(true)
			}
		})
		a.themeThumbnail(c.Key("layout"), t.id, 0, 62)
		ui.Text(c.Key("kind"), l10n.T(label)).TextColor(p.text.Mix(p.muted.Alpha(1), .30)).
			FontSize(10).MinWidth(0).MaxLines(2)
	})
	if tile.Clicked() {
		a.chooseAppTheme(t.id)
	}
}

// These are compact layout illustrations, not copies of a live page. A
// normalized 16:9 window and a few geometric sample "covers" keep the layouts
// recognizable at both picker and comparison scale, with no network or blur.
func drawThemeSketch(painter *ui.Painter, bounds ui.Rect, p palette, sketch themeSketchKind, rtl bool) {
	if bounds.W < 8 || bounds.H < 6 {
		return
	}
	const gridW, gridH = 120, 68
	scale := min(bounds.W/gridW, bounds.H/gridH)
	frame := ui.Rect{X: bounds.X + (bounds.W-gridW*scale)/2, Y: bounds.Y + (bounds.H-gridH*scale)/2, W: gridW * scale, H: gridH * scale}
	rect := func(x, y, w, h float32) ui.Rect {
		if rtl {
			x = gridW - x - w
		}
		return ui.Rect{X: frame.X + x*scale, Y: frame.Y + y*scale, W: w * scale, H: h * scale}
	}
	block := func(x, y, w, h, radius float32, color ui.Color) {
		r := rect(x, y, w, h)
		painter.Fill(r, color, min(radius*scale, r.W/2, r.H/2))
	}
	rim := func(x, y, w, h, radius float32, color ui.Color) {
		r := rect(x, y, w, h)
		painter.Stroke(r, color, min(radius*scale, r.W/2, r.H/2), min(.8, max(.6, scale)))
	}
	prefs := painter.Preferences()
	grad := func(x, y, w, h, radius, angle float32, a, b ui.Color) {
		r := rect(x, y, w, h)
		corner := min(radius*scale, r.W/2, r.H/2)
		if prefs.HighContrast || prefs.ReduceTransparency {
			painter.Fill(r, a.Mix(b, .5), corner)
			return
		}
		painter.FillGradient(r, ui.LinearGradient{Angle: angle, From: a, To: b}, corner)
	}

	surface := p.sidebar
	if m := p.identity; m != nil {
		surface = m.raised
	}
	mid := surface.Mix(p.text, .16)
	ink := surface.Mix(p.text, .70)
	tint := surface.Mix(p.accent, .46)
	accent := p.accent
	edge := p.bg.Mix(p.text, .30)
	if prefs.HighContrast {
		edge = p.text
	}
	corner := float32(7)
	if sketch == pixelThemeSketch || sketch == y2kThemeSketch {
		corner = 1.5
	}
	block(0, 0, gridW, gridH, corner, edge)
	block(1, 1, gridW-2, gridH-2, max(0, corner-1), p.bg)
	// Illustrative artwork, like a familiar record shape or abstract colored
	// cover. It is not a real track, album, service logo or copyrighted image.
	art := func(x, y, s, radius float32, color ui.Color, n int) {
		low, high := color.Mix(p.bg, .42), color.Mix(p.text, .28)
		block(x, y, s, s, radius, low)
		switch n % 3 {
		case 0:
			block(x+s*.18, y+s*.18, s*.64, s*.64, s*.32, high)
			block(x+s*.35, y+s*.35, s*.30, s*.30, s*.15, low)
		case 1:
			block(x+s*.12, y+s*.52, s*.76, s*.35, radius/2, high)
			block(x+s*.15, y+s*.12, s*.32, s*.32, s*.16, color)
		default:
			block(x+s*.14, y+s*.15, s*.32, s*.68, radius/3, high)
			block(x+s*.55, y+s*.3, s*.29, s*.5, radius/3, color)
		}
	}
	sidebar := func(x, y, w, h, radius float32, fill ui.Color) {
		block(x, y, w, h, radius, fill)
		block(x+3, y+4, w-6, 5, radius/2, tint)
		for i := range 3 {
			lineY := y + 13 + float32(i)*8
			block(x+3, lineY, 3, 3, .7, ink)
			block(x+9, lineY+.6, w-13, 1.7, .7, ink)
		}
	}
	// A compact footer with a small play glyph and progress rail.
	dock := func(x, y, w, h, radius float32, fill ui.Color) {
		block(x, y, w, h, radius, fill)
		block(x+4, y+(h-4)/2, 4, 4, 1, tint)
		block(x+w*.40, y+(h-4)/2, 4, 4, 1, ink)
		block(x+w*.48, y+(h-6)/2, 6, 6, 3, accent)
		block(x+w*.59, y+(h-4)/2, 4, 4, 1, ink)
		block(x+w*.75, y+h/2-.6, w*.19, 1.2, .5, mid)
	}
	switch sketch {
	case carbonThemeSketch:
		// Nothing: floating black/ivory widgets, micro dot display and red
		// signal accent. The red can be the user's own edited accent.
		sidebar(4, 4, 22, 48, 4, p.sidebar)
		block(7, 7, 16, 5, 2, p.identity.selected)
		for i := range 7 {
			for j := range 3 {
				if (i+j)%3 != 0 {
					block(32+float32(i)*3.1, 6+float32(j)*2.7, 1.8, 1.8, .9, p.text)
				}
			}
		}
		block(30, 18, 38, 28, 4, surface)
		art(33, 21, 21, 2, p.text.Mix(p.bg, .55), 0)
		block(57, 22, 7, 2, 1, p.text)
		block(57, 28, 7, 2, 1, p.accent)
		block(72, 18, 42, 12, 4, p.identity.selected)
		block(76, 22, 24, 2.6, 1, p.identity.onSelected)
		block(72, 34, 42, 12, 4, surface)
		for i := range 5 {
			block(76+float32(i)*5.5, 39, 3, 3, 1.5, p.text)
		}
		dock(4, 54, 112, 10, 4.5, surface)
	case pixelThemeSketch:
		// Pixel Deck: straight display plates, hard-stepped corners and
		// ticked transport, unlike a rounded or glossy theme.
		sidebar(4, 4, 22, 49, 0, p.sidebar)
		rim(4, 4, 22, 49, 0, p.identity.outline)
		block(30, 4, 84, 9, 0, surface)
		block(33, 7, 38, 3, 0, accent)
		for i := range 3 {
			x := 30 + 28*float32(i)
			block(x, 17, 25, 30, 0, surface)
			rim(x, 17, 25, 30, 0, p.identity.outline)
			for row := range 3 {
				for col := range 3 {
					v := tint
					if (row+col+i)%2 == 0 {
						v = p.bg
					}
					block(x+3+float32(col)*6.5, 20+float32(row)*6, 5.2, 5.2, 0, v)
				}
			}
			block(x+3, 40, 14, 2.5, 0, ink)
		}
		block(4, 54, 111, 10, 0, surface)
		for i := range 14 {
			lineH := float32(2 + i%4)
			block(40+float32(i)*4.5, 61-lineH, 2.3, lineH, 0, accent)
		}
		block(8, 58, 23, 2, 0, ink)
	case glassThemeSketch:
		// Frosted Glass: translucent-looking raised panes over a tinted bed
		// and a light-catching dock rim. The thumbnail itself does not blur.
		grad(2, 2, 116, 64, 5, 90, p.bg, p.sidebar.Mix(accent, .20))
		grad(5, 5, 25, 45, 5, 180, surface.Mix(p.text, .14), p.sidebar)
		rim(5, 5, 25, 45, 5, p.text.Alpha(.52))
		block(9, 10, 17, 5, 2.5, p.identity.selected)
		for i := range 3 {
			block(9, 20+float32(i)*8, 13, 2, 1, ink)
		}
		grad(35, 7, 78, 20, 5, 0, surface.Mix(accent, .25), surface)
		rim(35, 7, 78, 20, 5, p.text.Alpha(.30))
		block(41, 12, 36, 3, 1, p.text)
		block(41, 18, 24, 2, 1, ink)
		for i := range 3 {
			x := 35 + float32(i)*27
			block(x, 31, 24, 18, 4, surface)
			art(x+3, 34, 12, 2, tint, i)
			rim(x, 31, 24, 18, 4, p.text.Alpha(.36))
		}
		dock(6, 53, 108, 11, 5, surface)
		rim(6, 53, 108, 11, 5, p.text.Alpha(.55))
	case chromeThemeSketch:
		// Metallic Chrome: matte inner panels surrounded by brushed chrome
		// and a rounded dock, with its record/lyrics reader shown.
		grad(3, 4, 111, 45, 6, 90, p.identity.outline.Mix(p.text, .65), p.sidebar)
		block(6, 6, 105, 41, 5, p.bg)
		block(9, 9, 6, 35, 2, surface)
		for i := range 3 {
			block(11, 13+float32(i)*9, 2.3, 2.3, 1, ink)
		}
		grad(19, 9, 37, 35, 4, 180, p.text, p.identity.outline)
		art(21, 11, 31, 3, p.text.Mix(p.bg, .34), 0)
		block(60, 10, 47, 33, 4, surface)
		block(65, 16, 34, 3, 1, ink)
		block(65, 24, 38, 4, 1, p.text)
		block(65, 33, 28, 2, 1, ink)
		grad(4, 53, 112, 12, 6, 90, p.text, p.identity.outline)
		dock(6, 55, 108, 8, 4, p.sidebar)
	case y2kThemeSketch:
		// Y2K: muted workstation chrome, framed windows and pastel title
		// bars with little bevels, rather than a modern card layout.
		for i := range 5 {
			block(4, 5+float32(i)*13, 112, .9, 0, p.sidebar.Mix(p.text, .12))
		}
		for i := range 8 {
			block(5+float32(i)*15, 5, .8, 58, 0, p.sidebar.Mix(p.text, .12))
		}
		block(5, 6, 24, 45, 1, surface)
		block(5, 6, 24, 7, 1, y2kCaptionColor(y2kAqua))
		rim(5, 6, 24, 45, 1, p.identity.outline)
		for i := range 3 {
			block(8, 18+float32(i)*9, 4, 4, 0, p.accent)
			block(15, 19+float32(i)*9, 10, 2, 0, ink)
		}
		block(34, 6, 80, 45, 1, surface)
		block(34, 6, 80, 7, 1, y2kCaptionColor(y2kLime))
		rim(34, 6, 80, 45, 1, p.identity.outline)
		for i := range 3 {
			x := 39 + float32(i)*24
			block(x, 18, 21, 26, 1, p.sidebar)
			art(x+2, 20, 17, .7, tint, i)
			block(x+2, 40, 13, 2, 0, ink)
		}
		block(5, 55, 109, 9, 1, surface)
		block(5, 55, 109, 1, 0, p.text.Mix(surface, .62))
		for i := range 3 {
			x := 47 + float32(i)*10
			block(x, 57, 8, 5, 1, y2kCaptionColor(y2kPink))
			rim(x, 57, 8, 5, 1, p.identity.outline)
		}
	case materialThemeSketch:
		// Material 3: large navigation pill, expressive surface radii and
		// generous landscape tiles.
		block(5, 5, 110, 13, 5, surface)
		block(10, 8, 25, 7, 3.5, p.identity.selected)
		block(42, 10, 13, 2.4, 1.2, ink)
		block(60, 10, 13, 2.4, 1.2, ink)
		block(90, 8, 19, 7, 3.5, p.bg)
		block(5, 22, 110, 15, 5, tint)
		art(8, 24, 11, 3, p.accent, 0)
		block(24, 25, 40, 3, 1.5, p.text)
		block(24, 31, 27, 2, 1, ink)
		block(89, 26, 20, 7, 3.5, accent)
		for i := range 2 {
			x := 5 + float32(i)*56
			block(x, 41, 54, 13, 5, surface)
			art(x+3, 43, 9, 2, tint, i+1)
			block(x+16, 46, 28, 2.4, 1.2, ink)
		}
		dock(5, 57, 110, 7, 3.5, surface)
	case midnightThemeSketch:
		// Midnight Home has a reading desk with two adjacent panels: shortcut
		// covers on one side and recent listening rows on the other.
		sidebar(4, 4, 22, 47, 2, p.sidebar)
		block(31, 6, 43, 3.5, 1.5, p.text)
		block(30, 14, 41, 36, 3, surface)
		block(75, 14, 39, 36, 3, surface)
		block(34, 17, 27, 2.6, 1, accent)
		block(79, 17, 23, 2.6, 1, accent)
		for i := range 2 {
			for j := range 2 {
				x, y := 34+float32(i)*17, 23+float32(j)*13
				art(x, y, 10, 1.6, tint, i+j)
				block(x+11, y+3, 3, 2, 1, ink)
			}
		}
		for i := range 3 {
			y := 23 + float32(i)*8
			art(79, y, 5.5, 1, tint, i)
			block(88, y+1, 19, 1.5, .7, ink)
			block(88, y+4, 11, 1.2, .6, mid)
		}
		dock(4, 54, 112, 10, 3, surface)
	case paperThemeSketch:
		block(7, 7, 41, 44, 2, tint)
		art(11, 10, 33, 2, p.accent, 0)
		block(11, 46, 26, 2, .7, ink)
		block(54, 10, 19, 2, 1, accent)
		block(54, 17, 52, 5, 1, p.text)
		block(54, 24, 34, 5, 1, p.text)
		block(54, 34, 45, 2, 1, ink)
		block(7, 55, 106, 1, 0, mid)
		dock(7, 58, 106, 6, 1, surface)
	case signalThemeSketch:
		// Signal's larger poster and active lyrics on a violet pane.
		block(5, 6, 110, 45, 5, surface)
		block(9, 10, 43, 37, 3, accent)
		art(12, 12, 32, 3, p.accent, 0)
		block(12, 43, 29, 1.8, .8, p.onAccent)
		block(58, 13, 24, 2, 1, mid)
		block(58, 21, 51, 5, 2, accent)
		block(58, 30, 37, 3, 1, p.text)
		block(58, 38, 42, 2.6, 1, ink)
		block(8, 55, 104, 3, 1.5, mid)
		block(8, 55, 37, 3, 1.5, accent)
		dock(8, 59, 104, 6, 2, surface)
	default:
		// Simple, Blue Hour and Velvet Room share the familiar library layout;
		// their exact saved colors, not invented UI, distinguish them.
		sidebar(4, 4, 23, 49, 3, p.sidebar)
		block(31, 5, 29, 3.5, 1.5, p.text)
		block(31, 13, 83, 12, 3, tint)
		art(34, 15, 8, 1.5, accent, 0)
		block(46, 16, 42, 2.5, 1, p.text)
		block(46, 20, 26, 1.7, .8, ink)
		for i := range 3 {
			x := 31 + float32(i)*28
			block(x, 29, 26, 23, 3, surface)
			art(x+3, 31, 17, 2.5, tint, i)
			block(x+3, 49, 14, 1.4, .6, ink)
		}
		dock(4, 55, 112, 9, 3.5, surface)
	}
}
