package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func (a *app) themeColorEditor(c *ui.Context) {
	id := a.settings.AppTheme
	edit, saved := a.settings.ThemeColors[id]
	base := paletteFor(c.Theme())
	if t := selectedAppTheme(id); t != nil {
		base = t.colors()
	}
	pickPrimary, pickSecondary := base.accent, base.sidebar
	legacy, legacyOK := customThemeColor(a.settings.CustomThemeColor)
	inherited := !saved && base.identity == nil && legacyOK
	if inherited {
		pickPrimary = legacy
	}
	if col, ok := customThemeColor(edit.Primary); ok {
		pickPrimary = col
	}
	if col, ok := customThemeColor(edit.Secondary); ok {
		pickSecondary = col
	}
	p := a.themePalette(id, c.Theme().Dark)
	if inherited {
		p = a.pal
	}
	sketch, _ := themeSketchFor(id)
	rtl := c.Direction() == ui.RightToLeft
	ui.Column(c.Key("theme-colors-editor")).FillWidth().Padding(10, 14).Gap(8).Children(func() {
		nothing := id == carbonThemeID && a.carbonActive()
		reset := func(c *ui.Context) {
			if motionButton(c.Key("reset-theme-colors"), l10n.T("Restore theme colors")).
				Disabled(!inherited && edit == (themeColorSet{})).AlignSelf(ui.Start).Clicked() {
				a.themeColorPicker.open = false
				if nothing {
					a.chooseCarbonPalette(themeColorSet{})
				} else {
					a.setThemeColorSet(id, themeColorSet{})
				}
			}
		}
		if nothing {
			a.carbonPalettePresets(c.Key("nothing-palettes"))
			ui.Divider(c.Key("nothing-palette-rule")).Background(a.pal.hairline)
			ui.Row(c.Key("custom-colors-header")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c.Key("custom-colors-title"), l10n.T("Custom colors")).FontSize(13).FontWeight(700).
					TextColor(a.pal.text).Role(ui.RoleHeading).Level(3).Shrink(1).MinWidth(0).MaxLines(2)
				reset(c)
			})
		} else {
			ui.Box(c.Key("live-color-sample")).FillWidth().Height(61).Draw(func(ink *ui.Painter, r ui.Rect) { drawThemeSketch(ink, r, p, sketch, rtl) })
		}
		add := func(key, label, desc string, ch *ui.Color, choose func()) {
			ui.Row(c.Key(key)).FillWidth().MinHeight(34).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, l10n.T(label)).FontSize(13).FontWeight(650).TextColor(a.pal.text)
					ui.Text(c, l10n.T(desc)).FontSize(11).TextColor(a.pal.muted).MaxLines(2)
				})
				a.themeColorWell(c, id, key, l10n.T(label), *ch, func(next ui.Color) { *ch = next; choose() })
			})
		}

		add("primary", "Primary color", "Accent, controls, and active states.", &pickPrimary, func() { edit.Primary = paletteHex(pickPrimary); a.setThemeColorSet(id, edit) })
		add("secondary", "Secondary color", "Tint sidebars, panels, and player surfaces.", &pickSecondary, func() {
			if inherited && edit.Primary == "" {
				edit.Primary = paletteHex(pickPrimary)
			}
			edit.Secondary = paletteHex(pickSecondary)
			a.setThemeColorSet(id, edit)
		})
		if !nothing {
			reset(c)
		}
	})
}
