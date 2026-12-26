//go:build windows

package app

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

type taskbarStyle struct {
	surface, body, edge, accent, ink ui.Color
	button, buttonInk                ui.Color
	tinted                           bool
}

var taskbarThemes = func() []struct{ id, label string } {
	themes := []struct{ id, label string }{
		{"", "Soft Glass"},
		{"frost", "Glacier"},
		{"midnight", "Midnight"},
		{"pearl", "Pearl"},
		{"ember", "Ember"},
		{"matte-frost", "Frosted Glass"},
		{"clear", "Transparent"},
		{"paper", "Paper texture"},
	}
	for _, spec := range taskbarConcepts {
		themes = append(themes, struct{ id, label string }{spec.id, spec.label})
	}
	return themes
}()

func taskbarUsesAlpha(theme string) bool {
	return theme == "matte-frost" || theme == "clear" || theme == "paper" || theme == "theme-frosted"
}

var taskbarPalettes = [...]struct{ id, label, swatch string }{
	{"cover", "Cover art colors", "#9EA8B5"},
	{"silver", "Silver", "#DBE6F3"},
	{"ocean", "Ocean", "#63C4FA"},
	{"lavender", "Lavender", "#BAA9FA"},
	{"rose", "Rose", "#FA9FBE"},
	{"peach", "Peach", "#FFB587"},
	{"mint", "Mint", "#78DEBA"},
	{"theme-default", "Theme default", "#B8B2B4"},
}

func taskbarWidgetColors(theme, paletteID, custom string, cover ui.Color) taskbarStyle {
	accent := cover
	for _, option := range taskbarPalettes[1:] {
		if option.id == paletteID {
			accent = ui.Hex(option.swatch)
			break
		}
	}
	if paletteID == "theme-default" {
		accent = cover
	}
	if color, ok := customThemeColor(custom); ok {
		accent = color
	}
	if concept, ok := conceptTaskbarColors(theme, paletteID, custom, accent); ok {
		return concept
	}
	ink := ui.Hex("#F6F7FC")
	dark := ui.Hex("#171B27")
	style := taskbarStyle{surface: dark.Mix(accent, 0.29), body: dark.Mix(accent, 0.13), edge: dark, accent: accent, ink: ink, button: ink.Alpha(0.22), buttonInk: ink}
	switch theme {
	case "frost":
		style.surface, style.body, style.edge = ui.Hex("#35505D").Mix(accent, 0.16), ui.Hex("#233541"), ui.Hex("#172733")
		style.button, style.buttonInk = accent.Mix(ink, 0.60), ui.Hex("#172e41")
	case "midnight":
		style.surface, style.body, style.edge = dark.Mix(accent, 0.12), ui.Hex("#111119"), ui.Hex("#09090F")
		style.button, style.buttonInk = accent.Mix(ink, 0.26), ui.Hex("#17132a")
	case "pearl":
		style.surface, style.body, style.edge = ui.Hex("#FCFAF9"), ui.Hex("#EAE7E8").Mix(accent, 0.15), ui.Hex("#D7D1D8").Mix(accent, 0.21)
		style.ink, style.button, style.buttonInk = ui.Hex("#282034"), ui.Hex("#faf4fc"), ui.Hex("#3d2c49")
	case "ember":
		style.surface, style.body, style.edge = ui.Hex("#684438").Mix(accent, 0.14), ui.Hex("#342721"), ui.Hex("#221B19")
		style.button, style.buttonInk = accent.Mix(ink, 0.14), ui.Hex("#451c24")
	case "matte-frost":
		style.surface, style.body, style.edge = dark.Mix(accent, 0.22), dark.Mix(accent, 0.11), ui.Hex("#101522")
		style.button = ink.Alpha(0.23)
	case "clear":
		style.button = ink.Alpha(0.20)
	case "paper":
		style.surface, style.body, style.edge = ui.Hex("#E8D8B8"), ui.Hex("#C9B38A"), ui.Hex("#8E7654")
		style.ink, style.button, style.buttonInk = ui.Hex("#30271D"), ui.Hex("#F4E8CF").Alpha(0.72), ui.Hex("#30271D")
	}
	return style
}

func drawTaskbarSurface(p *ui.Painter, r ui.Rect, theme string, s taskbarStyle, radii ...float32) {
	radius := float32(10)
	if len(radii) > 0 {
		radius = radii[0]
	}
	if drawConceptTaskbarSurface(p, r, theme, s, radius) {
		return
	}
	if theme == "clear" {
		return
	}
	if theme == "matte-frost" || theme == "paper" {
		texture := taskbarGlass
		if theme == "paper" {
			texture = taskbarPaper
		}
		if bitmap := texture(); bitmap != nil {
			p.Clip(r, radius, func() {
				p.ImageRegion(bitmap, ui.Rect{W: 960, H: 240}, r, ui.ImageOptions{})
			})
		}
		return
	}
	p.Fill(r, s.edge, radius)
	p.Clip(r, radius, func() {
		glow := func(x, y, size float32, color ui.Color) {
			p.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: x, Y: y}, Radius: size,
				Stops: []ui.GradientStop{{Color: color, At: 0}, {Color: color.Alpha(0), At: 1}}}, 0)
		}
		switch theme {
		case "frost":
			p.FillGradient(r, ui.LinearGradient{Angle: 145, From: s.surface, To: s.edge, Oklab: true}, 0)
			var sheen ui.Path
			sheen.MoveTo(r.X, r.Y).LineTo(r.X+r.W*0.78, r.Y).LineTo(r.X+r.W*0.56, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
			p.FillPathGradient(&sheen, ui.LinearGradient{Angle: 180, From: s.accent.Alpha(0.25), To: s.accent.Alpha(0)})
		case "midnight":
			glow(0.55, 0.97, r.W*0.43, s.accent.Alpha(0.20))
			p.FillGradient(ui.Rect{X: r.X + 8, Y: r.Y + r.H - 3, W: r.W - 16, H: 1}, ui.LinearGradient{Angle: 90,
				Stops: []ui.GradientStop{{Color: s.accent.Alpha(0), At: 0}, {Color: s.accent.Alpha(0.52), At: 0.5}, {Color: s.accent.Alpha(0), At: 1}}}, 0)
		case "pearl":
			p.FillGradient(r, ui.LinearGradient{Angle: 180, From: s.surface, To: s.edge, Oklab: true}, 0)
			glow(0.24, 0, r.W*0.67, s.accent.Alpha(0.51))
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H * 0.5}, ui.LinearGradient{Angle: 180, From: white.Alpha(0.38), To: white.Alpha(0)}, 0)
		case "ember":
			p.FillGradient(r, ui.LinearGradient{Angle: 90, From: s.edge, To: s.surface, Oklab: true}, 0)
			glow(0.88, 1.3, r.W*0.40, s.accent.Alpha(0.43))
			p.Fill(ui.Rect{X: r.X + r.W - 5, Y: r.Y + r.H*0.22, W: 2, H: r.H * 0.56}, s.accent.Alpha(0.60), 1)
		default:
			p.FillGradient(r, ui.LinearGradient{Angle: 100, From: s.body, To: s.edge, Oklab: true}, 0)
			glow(0.06, 0.26, r.W*0.67, s.accent.Alpha(0.55))
			glow(0.83, 1.24, r.W*0.35, s.surface.Alpha(0.47))
		}
	})
}

func (a *app) taskbarSettingsPage(c *ui.Context, p palette) {
	s := &a.settings
	cover := p.accent
	if a.art != nil && a.taskbarTab != 2 {
		cover = a.trackAccent(a.pl.Current(), cover)
	}
	w, _ := c.Size()
	maxPreview := min(float32(460), max(float32(220), w-a.sidebarSize()-268))
	width := min(maxPreview, float32(taskbarPreferredWidth(s.TaskbarWidth)))
	ui.Row(c).AlignItems(ui.Center).Gap(12).Margin(3, 0, 5, 0).Children(func() {
		identityIconAt(c, iconTaskbarPlayer, 24).TextColor(p.accent).Shrink(0)
		ui.Text(c, l10n.T("Taskbar player")).FontSize(26).FontWeight(750).LetterSpacing(-0.5).Grow(1)
		if a.taskbarTab != 2 {
			a.taskbarWidgetButton(c)
		}
	})
	if a.taskbarTab != 2 {
		ui.Column(c.Key("taskbar-preview-stage")).Padding(15, 12, 19, 12).Gap(12).MinWidth(0).Radius(19).
			LinearGradient(ui.LinearGradient{Angle: 145, From: p.bg.Mix(p.text, 0.08), To: p.bg, Oklab: true}).
			Children(func() {
				ui.Text(c, l10n.T("Taskbar preview")).FontSize(12).FontWeight(650).TextColor(p.text).AlignSelf(ui.Center)
				a.drawTaskbar(c.Key("taskbar-preview"), width, 40, true)
			})
	}
	segmented(c.Key("taskbar-tabs"), &a.taskbarTab, l10n.T("Appearance"), l10n.T("Placement and behavior"), l10n.T("Taskbar lyrics"))
	cards := make([]settingsCard, 0, 4)
	defer func() {
		if a.taskbarTab == 1 {
			cards = orderSettingsCards(cards, "Monitor", "Visibility", "Taskbar position", "Volume")
		}
		settingsCards(c, a.settingsContentWidth(c), cards)
	}()
	card := func(label string, children func()) {
		cards = append(cards, settingsCard{key: label, fullWidth: label == "Widget theme" || label == "Taskbar lyrics", draw: func(_ bool) {
			glyph := iconTaskbarPlayer
			if label == "Visibility" || label == "Taskbar position" {
				glyph = iconSidebar
			}
			if label == "Volume" {
				glyph = iconVolume
			}
			ui.Column(c.Key(label)).Padding(12, 14).Gap(9).Radius(12).Background(p.text.Alpha(0.065)).Border(1, p.hairline).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					identityIconAt(c, glyph, 16).TextColor(p.accent)
					ui.Text(c, l10n.T(label)).FontSize(14).FontWeight(700).TextColor(p.text)
				})
				children()
			})
		}})
	}
	if a.taskbarTab == 2 {
		card("Taskbar lyrics", func() { a.taskbarLyricsOptions(c.Key("taskbar-lyrics"), p) })
		return
	}
	if a.taskbarTab == 0 {
		card("Widget theme", func() {
			group := 0
			if _, ok := taskbarConcept(s.TaskbarTheme); ok {
				group = 1
			}
			if a.taskbarThemeGroup > 0 {
				group = a.taskbarThemeGroup - 1
			}
			if segmented(c.Key("taskbar-theme-group"), &group, l10n.T("Classic"), l10n.T("Theme appearances")) {
				a.taskbarThemeGroup = group + 1
			}
			ui.Row(c).Gap(10).Wrap().Children(func() {
				for _, theme := range taskbarThemes {
					_, concept := taskbarConcept(theme.id)
					if concept != (group == 1) {
						continue
					}
					label := l10n.T(theme.label)
					selected := s.TaskbarTheme == theme.id
					b := ui.ButtonBase(c.Key(theme.id)).Column().Width(120).Padding(6).Gap(7).Radius(12).Label(label)
					style := taskbarWidgetColors(theme.id, s.TaskbarPalette, s.TaskbarColor, cover)
					if selected {
						b.Background(p.accent.Alpha(0.12)).Border(1, p.accent.Alpha(0.65))
					} else if b.Hovered() {
						b.Background(p.hover)
					}
					b.Children(func() {
						ui.Box(c).Height(46).FillWidth().Radius(8).Clip().
							LinearGradient(ui.LinearGradient{Angle: 140, From: ui.Hex("#606570"), To: ui.Hex("#30343C")}).
							PaddingX(6).Center().Children(func() {
							ui.Row(c).Direction(ui.LeftToRight).FillWidth().Height(27).PaddingX(4).Gap(4).AlignItems(ui.Center).
								Draw(func(p *ui.Painter, r ui.Rect) {
									drawTaskbarSurface(p, r, theme.id, style, min(float32(10), taskbarAppearanceRadius(theme.id, nil)))
								}).DrawOver(func(p *ui.Painter, r ui.Rect) {
								drawConceptTaskbarOverlay(p, r, theme.id, min(float32(10), taskbarAppearanceRadius(theme.id, nil)))
							}).
								Children(func() {
									ui.Box(c).Size(17, 17).Radius(min(float32(4), taskbarArtRadius(theme.id))).Shrink(0).
										LinearGradient(ui.LinearGradient{Angle: 140, From: style.accent.Mix(ui.Hex("#A7ADB7"), 0.35), To: ui.Hex("#303640")})
									ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
										ui.Box(c).FillWidth().Height(3).Radius(2).Background(style.ink.Alpha(0.84))
										ui.Box(c).Width(14).Height(2).Radius(1).Background(style.ink.Alpha(0.44))
									})
									ui.Box(c).Size(16, 16).Radius(min(float32(8), taskbarButtonRadius(theme.id))).Shrink(0).Background(style.button).Center().Children(func() {
										identityIconAt(c, iconPlay, 7).TextColor(style.buttonInk)
									})
								})
						})
						ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
							ui.Text(c, label).FontSize(11.5).FontWeight(650).TextColor(p.text).Grow(1).MinWidth(0).SingleLine()
							if selected {
								identityIconAt(c, iconCheck, 11).TextColor(p.accent).Shrink(0)
							}
						})
					})
					if b.Clicked() {
						s.TaskbarTheme = theme.id
						if _, ok := taskbarConcept(theme.id); ok && s.TaskbarPalette == "" && s.TaskbarColor == "" {
							s.TaskbarPalette = "theme-default"
						}
						a.changed()
					}
				}
			})
		})
		card("Color palette", func() {
			labels := make([]string, len(taskbarPalettes))
			chosen := l10n.T(taskbarPalettes[0].label)
			for i, option := range taskbarPalettes {
				labels[i] = l10n.T(option.label)
				if option.id == s.TaskbarPalette {
					chosen = labels[i]
				}
			}
			if s.TaskbarColor != "" {
				chosen = l10n.T("Custom theme color")
			}
			if ui.Select(c.Key("taskbar-palette"), &chosen, labels).Label(l10n.T("Color palette")).FillWidth().Changed() {
				for i, label := range labels {
					if chosen == label {
						s.TaskbarPalette, s.TaskbarColor = taskbarPalettes[i].id, ""
						a.changed()
						break
					}
				}
			}
			color, valid := customThemeColor(s.TaskbarColor)
			if !valid {
				color = taskbarWidgetColors(s.TaskbarTheme, s.TaskbarPalette, "", cover).accent
			}
			label := l10n.T("Custom theme color")
			button := ui.ButtonBase(c.Key("taskbar-custom-color")).FillWidth().Padding(8, 10).Gap(8).Radius(9).
				AlignItems(ui.Center).Border(1, p.hairline).Label(label)
			if button.Hovered() || a.taskbarColorOpen {
				button.Background(p.hover)
			}
			button.Children(func() {
				ui.Box(c).Size(26, 14).Radius(4).Background(color)
				ui.Text(c, label).FontSize(12).TextColor(p.text).Grow(1)
				identityIconAt(c, iconDown, 12).TextColor(p.muted)
			})
			if button.Clicked() {
				a.taskbarColorOpen = !a.taskbarColorOpen
			}
			if a.taskbarColorOpen && ui.ColorPicker(c.Key("taskbar-color"), &color).Label(label).Changed() {
				s.TaskbarColor = fmt.Sprintf("#%02X%02X%02X", color.R, color.G, color.B)
				a.changed()
			}
		})
		card("Widget layout", func() {
			i := 0
			modes := []string{"", "minimal", "timeline"}
			for k, mode := range modes {
				if s.TaskbarMode == mode {
					i = k
				}
			}
			if segmented(c.Key("taskbar-mode"), &i, l10n.T("Artwork"), l10n.T("Minimal"), l10n.T("Timeline")) {
				s.TaskbarMode = modes[i]
				a.changed()
			}
		})
		return
	}
	card("Monitor", func() {
		ui.Row(c).Gap(8).Wrap().Children(func() {
			choose := func(id, title string) {
				if s.TaskbarDisplay == id {
					title += " ✓"
				}
				if motionButton(c.Key("monitor-"+id), title).Clicked() {
					s.TaskbarDisplay = id
					a.changed()
					a.syncTaskbarWidget()
				}
			}
			choose("", l10n.T("Primary monitor"))
			for _, display := range secondaryTaskbarDisplays() {
				choose(display.id, fmt.Sprintf("%s %s", l10n.T("Monitor"), display.id[len(display.id)-min(len(display.id), 8):]))
			}
		})
		ui.Text(c, l10n.T("Turn on Show my taskbar on all displays in Windows to use a secondary monitor.")).TextColor(p.muted)
	})
	card("Taskbar position", func() {
		a.taskbarPlacementSettings(c, p)
		radius := float64(taskbarAppearanceRadius(s.TaskbarTheme, s.TaskbarRadius))
		label := l10n.T("Corner radius")
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, label)
			if ui.Slider(c.Key("taskbar-radius"), &radius, 0, 24).Step(1).Label(label).Grow(1).Changed() {
				s.TaskbarRadius = &radius
				a.changed()
			}
			ui.Textf(c, "%.0f", radius).Width(28)
		})
	})
	card("Visibility", func() {
		pauses := []int{0, 1, 5, 10, 15, 30}
		index := float64(max(0, slices.Index(pauses, s.TaskbarPauseMinutes)))
		label := l10n.T("Hide after pausing")
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, label).Grow(1)
			text := l10n.T("Never")
			if s.TaskbarPauseMinutes > 0 {
				text = fmt.Sprintf(l10n.T("%d min"), s.TaskbarPauseMinutes)
			}
			ui.Text(c, text).FontSize(12).TextColor(p.muted)
		})
		if ui.Slider(c.Key("taskbar-pause-delay"), &index, 0, float64(len(pauses)-1)).Step(1).Label(label).FillWidth().Changed() {
			s.TaskbarPauseMinutes = pauses[int(index)]
			a.changed()
		}
		ui.Row(c).Justify(ui.SpaceBetween).Children(func() {
			for _, text := range []string{"Never", "1", "5", "10", "15", "30"} {
				ui.Text(c, l10n.T(text)).FontSize(10).TextColor(p.muted)
			}
		})
		for _, option := range []struct {
			key, label string
			value      *bool
		}{
			{"fullscreen", "Show over fullscreen apps", &s.TaskbarShowFullscreen},
			{"idle", "Hide when nothing is playing", &s.TaskbarHideIdle},
		} {
			ui.Row(c.Key(option.key)).Gap(12).AlignItems(ui.Center).Children(func() {
				label := l10n.T(option.label)
				ui.Text(c, label).FontSize(13).Grow(1)
				if ui.Switch(c, option.value).Label(label).Changed() {
					a.changed()
				}
			})
		}
	})
	card("Volume", func() {
		volume := a.volume
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			identityIconAt(c, volumeIcon(volume), 16).TextColor(p.muted)
			slider := ui.Slider(c.Key("taskbar-volume-level"), &volume, 0, 1).Step(0.01).Label(l10n.T("Volume")).Grow(1)
			if a.volumeSliderInput(slider).Changed() {
				a.setVolume(volume)
			}
			ui.Textf(c, "%d%%", int(volume*100+0.5)).FontSize(12).FontFeatures("tnum").Width(38)
		})
	})
}
