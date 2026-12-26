package app

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

var carbonPresets = [...]struct {
	key, name string
	colors    themeColorSet
}{
	{"red", "Signal Red", themeColorSet{}},
	{"chalk", "Chalk", themeColorSet{Primary: "#E5E1DA", Secondary: "#383634"}},
	{"amber", "Amber", themeColorSet{Primary: "#F2C06A", Secondary: "#3A3025"}},
	{"phosphor", "Phosphor", themeColorSet{Primary: "#BDDF93", Secondary: "#283A31"}},
}

var carbonPresetPreviews = sync.OnceValue(func() [len(carbonPresets)]palette {
	var p [len(carbonPresets)]palette
	base := carbonTheme.colors()
	for i, preset := range carbonPresets {
		p[i] = themePaletteWithColors(carbonThemeID, base, preset.colors)
	}
	return p
})

func carbonNamedPalette(colors themeColorSet) bool {
	for _, opt := range carbonPresets {
		if colors == opt.colors {
			return true
		}
	}
	return false
}

// A named look never erases a custom pair (including a pair from an older
// preview). Applying a choice still changes only Nothing's palette.
func (a *app) chooseCarbonPalette(colors themeColorSet) {
	current := a.settings.ThemeColors[carbonThemeID]
	if colors == current {
		return
	}
	if !carbonNamedPalette(current) {
		a.settings.CarbonCustomColors = &current
	}
	a.themeColorPicker.open = false
	a.setThemeColorSet(carbonThemeID, colors)
}

func (a *app) carbonPalettePresets(c *ui.Context) {
	p, current := a.pal, a.settings.ThemeColors[carbonThemeID]
	rtl := c.Direction() == ui.RightToLeft
	title := l10n.T("Nothing palettes")
	w, _ := c.Size()
	available := w
	if a.route.page == pageSettings {
		available -= a.sidebarSize() + 2*pagePad + 28
		if !a.carbonSettingsStack(c) {
			available -= 170
		}
	}
	columns := 4
	if available < 470 {
		columns = 2
	}
	if available < 204 {
		columns = 1
	}
	samples := carbonPresetPreviews()
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c.Key("caption"), title).FontSize(13).FontWeight(700).
			TextColor(p.text).Role(ui.RoleHeading).Level(3)
		ui.Column(c.Key("samples")).Gap(7).FillWidth().Role(ui.RoleRadioGroup).Label(title).
			FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
			for row := 0; row < len(carbonPresets); row += columns {
				ui.Row(c.Key(row)).FillWidth().Gap(7).AlignItems(ui.Stretch).Children(func() {
					for i := row; i < row+columns; i++ {
						opt, sample := carbonPresets[i], samples[i]
						name := l10n.T(opt.name)
						selected := opt.colors == current
						card := ui.ButtonBase(c.Key(opt.key)).Column().Grow(1).Basis(0).MinWidth(0).Padding(7).
							Gap(5).Radius(10).Background(p.sidebar).Border(1, p.hairline).
							FocusRing(true).Role(ui.RoleRadio).Label(name).Checked(selected).PositionInSet(i+1, len(carbonPresets))
						if selected {
							card.Border(1, p.text)
						} else if card.Hovered() || card.FocusVisible() {
							card.Background(p.hover.Over(p.sidebar)).Border(1, p.muted)
						}
						card.Children(func() {
							ui.Box(c.Key("mock-player")).FillWidth().Height(55).PassThrough().AccessHidden(true).
								Draw(func(painter *ui.Painter, r ui.Rect) { drawCarbonPaletteFrame(painter, r, sample, rtl) })
							ui.Row(c.Key("card-caption")).FillWidth().Gap(4).MinHeight(19).AlignItems(ui.Center).
								PassThrough().AccessHidden(true).Children(func() {
								ui.Text(c.Key("name"), name).Grow(1).MinWidth(0).FontSize(11).FontWeight(650).
									TextColor(p.text).MaxLines(2)
								carbonPaletteSelectionDot(c.Key("selected"), sample.accent, p.muted, selected)
							})
						})
						if card.Clicked() && !selected {
							a.chooseCarbonPalette(opt.colors)
						}
					}
				})
			}
		})
		custom := a.settings.CarbonCustomColors
		selected := !carbonNamedPalette(current)
		if selected {
			custom = &current
		}
		if custom != nil && !carbonNamedPalette(*custom) {
			a.carbonCustomPalette(c.Key("custom"), *custom, selected)
		}
	})
}

func carbonPaletteSelectionDot(c *ui.Context, accent, outline ui.Color, checked bool) {
	mark := ui.Box(c).Size(14, 14).Radius(7).Shrink(0).Center().PassThrough().AccessHidden(true)
	if checked {
		mark.Background(accent).Children(func() {
			identityIconAt(c, iconCheck, 10).TextColor(paletteReadableOn(accent)).PassThrough()
		})
	} else {
		mark.Border(1, outline)
	}
}

func (a *app) carbonCustomPalette(c *ui.Context, colors themeColorSet, selected bool) {
	p := a.pal
	sample := p
	if !selected {
		sample = themePaletteWithColors(carbonThemeID, carbonTheme.colors(), colors)
	}
	name := l10n.T("Saved custom colors")
	b := ui.ButtonBase(c).FillWidth().MinHeight(35).Padding(3, 8).Gap(8).Radius(8).
		Background(p.sidebar).Border(1, p.hairline).AlignItems(ui.Center).FocusRing(true).
		Label(name).Role(ui.RoleToggleButton).Checked(selected)
	if selected {
		b.Border(1, p.text)
	} else {
		b.Tooltip(l10n.T("Switch back to your saved colors."))
		if b.Hovered() || b.FocusVisible() {
			b.Background(p.hover.Over(p.sidebar))
		}
	}
	b.Children(func() {
		ui.Row(c.Key("swatch-pair")).Shrink(0).Gap(3).PassThrough().AccessHidden(true).Children(func() {
			for i, swatch := range [...]ui.Color{sample.accent, sample.identity.raised} {
				ui.Box(c.Key(i)).Size(12, 12).Radius(4).Background(swatch).Border(1, p.muted).PassThrough()
			}
		})
		ui.Text(c.Key("saved"), name).FontSize(11).FontWeight(650).TextColor(p.text).
			Grow(1).MinWidth(0).MaxLines(2).PassThrough().AccessHidden(true)
		carbonPaletteSelectionDot(c.Key("selected"), sample.accent, p.muted, selected)
	})
	if b.Clicked() && !selected {
		a.chooseCarbonPalette(colors)
	}
}

// A recognizable, deliberately small player: the real background, rail,
// selected tab, player bed and accent, not an arbitrary tint swatch.
func drawCarbonPaletteFrame(ink *ui.Painter, r ui.Rect, p palette, rtl bool) {
	if r.W < 8 || r.H < 8 {
		return
	}
	ink.Fill(r, p.hairline, 6)
	in := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
	ink.Fill(in, p.bg, 5)
	fill := func(x, y, w, h, radius float32, col ui.Color) {
		if rtl {
			x = 100 - x - w
		}
		dest := ui.Rect{X: in.X + in.W*x/100, Y: in.Y + in.H*y/56, W: in.W * w / 100, H: in.H * h / 56}
		ink.Fill(dest, col, min(radius, min(dest.W, dest.H)/2))
	}
	m := p.identity
	fill(4, 5, 23, 31, 4, p.sidebar)
	fill(8, 10, 15, 5, 2, m.selected)
	fill(9, 20, 10, 2, 1, p.muted)
	fill(9, 26, 13, 2, 1, p.muted)
	fill(31, 5, 65, 31, 4, m.raised)
	// The Nothing graphic is physically dotted rather than a tiny line of text.
	quiet := m.raised.Mix(p.text, .24)
	for y := range 3 {
		for x := range 8 {
			if x+y < 2 || x-y > 5 {
				continue
			}
			col := quiet
			if (x+y)%5 == 0 {
				col = p.accent
			}
			fill(37+float32(x)*3.2, 13+float32(y)*5, 1.65, 1.9, 1, col)
		}
	}
	fill(65, 13, 22, 3, 1, p.text)
	fill(65, 21, 17, 2, 1, p.muted)
	fill(4, 40, 92, 12, 3, m.nowPlaying)
	fill(8, 43, 7, 6, 2, m.raised)
	fill(19, 44, 13, 2, 1, p.muted)
	fill(45, 43, 6, 6, 3, p.accent)
	fill(55, 45, 34, 2, 1, m.raised.Mix(p.text, .27))
	fill(55, 45, 16, 2, 1, p.accent)
}
