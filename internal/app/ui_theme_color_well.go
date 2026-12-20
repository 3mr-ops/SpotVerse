package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

type themeColorPickerState struct {
	theme, role  string
	open, custom bool
	draft        ui.Color
}

var themeColorSwatches = [...]struct {
	name  string
	color ui.Color
}{
	{"Red", ui.Hex("#FF715A")}, {"Gold", ui.Hex("#F8CE63")},
	{"Mint", ui.Hex("#49CEAA")}, {"Blue", ui.Hex("#5798FF")},
	{"Purple", ui.Hex("#A68BFA")}, {"Rose", ui.Hex("#EB75B6")},
	{"Pearl", ui.Hex("#F1F1F0")}, {"Graphite", ui.Hex("#303238")},
}

func (a *app) themeColorWell(c *ui.Context, theme, role, label string, current ui.Color, apply func(ui.Color)) {
	s, p := &a.themeColorPicker, a.pal
	open := s.theme == theme && s.role == role && s.open
	b := ui.ButtonBase(c.Key("color-well")).Label(label).Role(ui.RoleColorWell).Value(paletteHex(current)).Tooltip(label).
		Size(42, 30).Center().Shrink(0).Radius(8).FocusRing(true).Background(p.sidebar).Border(1, p.hairline).Expanded(open)
	if open || b.Hovered() || b.FocusVisible() {
		b.Border(1, p.accent)
	}
	b.Children(func() {
		ui.Box(c).Size(32, 20).Radius(5).Background(current).Border(1, p.text.Alpha(.28)).PassThrough().AccessHidden(true)
	})
	if b.Clicked() {
		open = !open
		if open {
			*s = themeColorPickerState{theme: theme, role: role, open: true}
		} else {
			s.open = false
		}
	}
	closeAndFocus := func() {
		open = false
		b.Focus(ui.FocusOptions{PreventScroll: true})
	}
	ui.PopoverBase(c.Key("compact-colors"), b, &open, func(panel ui.Element) {
		w, h := c.Size()
		width := min(266, max(132, w-16))
		at, self := ui.AnchorBottomEnd, ui.AnchorTopEnd
		if h < 620 {
			// A short window may have less than half its height on either
			// side of the color well. Stay aligned to its end without
			// splitting the available height at the well.
			at, self = ui.AnchorEnd, ui.AnchorEnd
		}
		panel.AttachTo(b, at, self).Width(width).Padding(10).Gap(8).
			Radius(14).Background(p.sidebar).Border(1, p.hairline).Role(ui.RolePopup).Label(label)
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			closeAndFocus()
			return
		}
		if s.custom {
			back, _ := navChevrons(c)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
				if iconButton(c.Key("back-to-swatches"), back, 16, p.text, l10n.T("Back")).FocusRing(true).Clicked() {
					s.custom = false
				}
				ui.Text(c, l10n.T("Custom color")).FontSize(13).FontWeight(700).TextColor(p.text).MinWidth(0)
			})
			// Use the toolkit's visual saturation/brightness field and hue
			// slider. Its optional exact field is only built in this view.
			// Draft changes never write settings on pointer movement.
			t := *c.Theme()
			t.Spacing = min(3, max(2, (h-100)/77))
			ui.Scroll(c.Key("custom-color-scroll")).FillWidth().Height(min(218, max(106, h-90))).Children(func() {
				ui.Themed(c, &t).Background(ui.Transparent).FillWidth().Children(func() {
					ui.ColorPicker(c.Key("visual-color-picker"), &s.draft).Width(width - 21)
				})
			})
			change := paletteHex(s.draft) != paletteHex(current)
			if motionButton(c.Key("apply-custom-color"), l10n.T("Apply")).AlignSelf(ui.End).Disabled(!change).Clicked() {
				// Theme tints are RGB. Retain the saved six-digit contract
				// even if an exact color was entered with alpha.
				apply(ui.Hex(paletteHex(s.draft)))
				closeAndFocus()
			}
			return
		}
		ui.Text(c, label).FontSize(13).FontWeight(700).TextColor(p.text).AccessHidden(true)
		cols := 4
		if width < 220 {
			cols = 2
		}
		swatches := themeColorSwatches
		if theme == carbonThemeID && role == "primary" {
			// The stock Carbon red is an exact selectable preset, without
			// affecting the red available to other themes or the surface tint.
			swatches[0].color = ui.Hex(carbonAccentHex)
		}
		rows := len(swatches) / cols
		height := float32(rows*46 + (rows-1)*6)
		initial := 0
		for i, swatch := range swatches {
			if current == swatch.color {
				initial = i
				break
			}
		}
		ui.Scroll(c.Key("preset-colors")).FillWidth().Height(min(height, max(48, h-105))).
			Role(ui.RoleListBox).FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				for row := range rows {
					ui.Row(c.Key(row)).FillWidth().Gap(6).Children(func() {
						for col := range cols {
							i := row*cols + col
							swatch := swatches[i]
							name, selected := l10n.T(swatch.name), current == swatch.color
							tile := ui.ButtonBase(c.Key(swatch.name)).Column().Grow(1).Basis(0).MinWidth(0).Height(46).
								Padding(3).Gap(2).AlignItems(ui.Center).Radius(8).Label(name).
								Role(ui.RoleOption).PositionInSet(i+1, len(swatches)).AccessSelected(selected).FocusRing(true)
							if i == initial {
								tile.AutoFocus()
							}
							if selected {
								tile.Background(p.press).Border(1, p.accent)
							} else if tile.Hovered() || tile.FocusVisible() {
								tile.Background(p.hover)
							}
							tile.Children(func() {
								ui.Box(c).FillWidth().Height(25).Radius(5).Background(swatch.color).Border(1, p.text.Alpha(.26)).
									Center().PassThrough().AccessHidden(true).Children(func() {
									if selected {
										ui.Icon(c, iconCheck).Size(14, 14).TextColor(paletteReadableOn(swatch.color))
									}
								})
								ui.Text(c, name).FontSize(10).FontWeight(600).TextColor(p.text).
									MinWidth(0).SingleLine().AccessHidden(true)
							})
							if !selected && tile.Clicked() {
								apply(swatch.color)
							}
						}
					})
				}
			})
		})
		if motionButton(c.Key("custom-color"), l10n.T("Custom color")).AlignSelf(ui.Start).Clicked() {
			s.custom, s.draft = true, current
		}
	})
	if s.theme == theme && s.role == role && !open {
		s.open, s.custom = false, false
	}
}
