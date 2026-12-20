package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

type themeColorPickerState struct {
	theme, role, hex string
	open             bool
}

var themeColorSwatches = [...]ui.Color{
	ui.Hex("#FF715A"), ui.Hex("#F8CE63"), ui.Hex("#49CEAA"), ui.Hex("#5798FF"),
	ui.Hex("#A68BFA"), ui.Hex("#EB75B6"), ui.Hex("#F1F1F0"), ui.Hex("#303238"),
}

func (a *app) themeColorWell(c *ui.Context, theme, role, label string, current ui.Color, apply func(ui.Color)) {
	s, p := &a.themeColorPicker, a.pal
	open := s.theme == theme && s.role == role && s.open
	value := paletteHex(current)
	b := ui.ButtonBase(c.Key("color-well")).Label(label).Role(ui.RoleColorWell).Value(value).Tooltip(label+" · "+value).
		Size(40, 28).Center().Shrink(0).Radius(7).FocusRing(true).Background(p.sidebar).Border(1, p.hairline).Expanded(open)
	if open || b.Hovered() || b.FocusVisible() {
		b.Border(1, p.accent)
	}
	b.Children(func() {
		ui.Box(c).Size(32, 19).Radius(4).Background(current).Border(1, p.text.Alpha(.28)).PassThrough().AccessHidden(true)
	})
	if b.Clicked() {
		open = !open
		if open {
			*s = themeColorPickerState{theme, role, value, true}
		} else {
			s.open = false
		}
	}
	ui.PopoverBase(c.Key("compact-colors"), b, &open, func(panel ui.Element) {
		w, _ := c.Size()
		panel.AttachTo(b, ui.AnchorBottomEnd, ui.AnchorTopEnd).Width(min(222, max(145, w-12))).
			Padding(9).Gap(5).Radius(9).Background(p.sidebar).Border(1, p.accent.Alpha(.45)).Label(label)
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			open = false
			b.Focus(ui.FocusOptions{PreventScroll: true})
			return
		}
		ui.Grid(c.Key("color-swatches")).FillWidth().Columns(8).Gap(4).Role(ui.RoleListBox).FocusGroup(ui.Horizontal).Children(func() {
			for _, color := range themeColorSwatches {
				key := paletteHex(color)
				tile := ui.ButtonBase(c.Key(key)).Height(19).MinWidth(0).Radius(4).Label(key).Tooltip(key).Role(ui.RoleOption).
					AccessSelected(value == key).Background(color).Border(1, p.text.Alpha(.30)).FocusRing(true)
				if value == key || tile.FocusVisible() {
					tile.Border(2, paletteReadableOn(color))
				}
				if tile.Clicked() {
					s.hex = key
					apply(color)
				}
			}
		})
		hexLabel := l10n.T("Enter a six-digit hex color")
		field := ui.TextInput(c.Key("hex"), &s.hex).Direction(ui.LeftToRight).Label(hexLabel).Placeholder("#RRGGBB").
			Height(30).FillWidth().FontFeatures("tnum").AutoFocus()
		col, valid := customThemeColor(s.hex)
		if field.Changed() && valid && paletteHex(col) != value {
			apply(col)
		}
		if field.Submitted() && valid {
			open = false
			b.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
	if s.theme == theme && s.role == role && !open {
		s.open = false
	}
}
