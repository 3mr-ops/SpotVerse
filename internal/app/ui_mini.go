package app

import (
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

const (
	miniNow = iota
	miniLyrics
	miniQueue
	miniOptions
)

func (a *app) liquidGlass(tint ui.Color) glass.Glass {
	strength := float32(min(1, max(0, a.settings.GlassIntensity)))
	return (glass.Glass{Style: glass.Clear, Clarity: 1 - 0.85*strength, Tint: tint.Alpha((0.04 + 0.08*strength) * strength)}).WithStrength(strength)
}

func (a *app) glassHighlight(el ui.Element, fill ui.Color) {
	if a.pal.liquidGlassSelected() && fill.A > 0 {
		// Selected navigation uses a light fill and paired dark text.
		// Keep that contrast instead of shading it like a dark card.
		if fill.A > 165 && (int(fill.R)+int(fill.G)+int(fill.B))/3 > 145 {
			el.Background(fill)
			return
		}
		el.Material(liquidSurface{bed: a.pal.identity.raised.Mix(fill, float32(fill.A)/255*.40), role: liquidTile})
		return
	}
	if a.pal.identity != nil || a.settings.GlassIntensity <= 0 || fill.A == 0 {
		el.Background(fill)
		return
	}
	el.Material((glass.Glass{Tint: fill}).WithStrength(float32(a.settings.GlassIntensity)))
}

func (a *app) syncMiniPlayer() {
	if a.win == nil || a.quitting {
		return
	}
	defer a.syncTranslationDemand()
	s := a.settings
	if !s.MiniVisible {
		if a.mini != nil {
			a.mini.Close()
		}
		return
	}
	width, height := 368, 104
	if s.MiniCompact {
		width, height = 328, 102
	}
	if a.miniExpanded {
		height += 35
		if a.miniPage != miniNow {
			height += 186
		}
	}
	if a.mini == nil {
		var position *mygo.Point
		if runtime.GOOS == "windows" {
			display := mygo.Screen.DisplayMatching(a.win.Bounds())
			p := miniTaskbarPosition(display, width, height)
			position = &p
		}
		w := mygo.NewWindow(mygo.WindowOptions{
			Title: appName + " · " + l10n.T("Mini player"), Position: position,
			Width: width, Height: height, Frameless: true, UseContentSize: true,
			AlwaysOnTop: s.MiniTop, SkipTaskbar: true,
			Content: ui.View(a.miniView),
		})
		a.mini = w
		a.watchLyricsWindow(w)
		off := mygo.Screen.OnDisplaysChanged(a.dockMini)
		w.OnClosed(func() {
			off()
			if a.mini == w {
				a.mini = nil
				a.miniPage, a.miniExpanded = miniNow, false
				if !a.quitting {
					a.settings.MiniVisible = false
					a.settings.save()
					a.redraw()
				}
			}
		})
		w.ShowInactive()
	}
	a.mini.SetAlwaysOnTop(s.MiniTop)
	a.mini.SetSkipTaskbar(true)
	a.mini.SetOpacity(0.94)
	if w, h := a.mini.Size(); w != width || h != height {
		a.mini.SetSize(width, height)
	}
	a.dockMini()
	a.mini.Invalidate()
}

// miniTaskbarPosition puts the flyout on the usable side of the taskbar.
func miniTaskbarPosition(d mygo.Display, width, height int) mygo.Point {
	b, w := d.Bounds, d.WorkArea
	const gap = 8
	x, y := w.X+w.Width-width-gap, w.Y+w.Height-height-gap
	left := w.X - b.X
	top := w.Y - b.Y
	right := b.X + b.Width - w.X - w.Width
	bottom := b.Y + b.Height - w.Y - w.Height
	if left > max(top, right, bottom) {
		x = w.X + gap
	} else if top > max(left, right, bottom) {
		y = w.Y + gap
	}
	return mygo.Point{X: max(w.X, x), Y: max(w.Y, y)}
}

func (a *app) dockMini() {
	if runtime.GOOS != "windows" || a.mini == nil || a.win == nil {
		return
	}
	width, height := a.mini.Size()
	p := miniTaskbarPosition(mygo.Screen.DisplayMatching(a.win.Bounds()), width, height)
	if b := a.mini.Bounds(); b.X != p.X || b.Y != p.Y {
		a.mini.SetPosition(p.X, p.Y)
	}
}

func (a *app) miniView(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.KeyK, func() {
		if a.win != nil {
			a.showMain()
		}
		a.focusSearch()
	})
	c.OnShortcut(0, ui.KeySpace, a.pl.TogglePlay)
	theme := *ui.DarkTheme()
	pal := paletteFor(&theme)
	chosen := selectedAppTheme(a.settings.MiniTheme)
	if chosen == nil {
		chosen = selectedAppTheme(a.settings.AppTheme)
	}
	if chosen != nil {
		pal = chosen.apply(&theme)
	}
	custom, customOK := customThemeColor(a.settings.CustomThemeColor)
	followCustom := a.settings.MiniTheme == "" && customOK && pal.identity == nil
	if followCustom {
		pal.bg = pal.bg.Mix(custom, 0.22)
		pal.sidebar = pal.sidebar.Mix(custom, 0.28)
		pal.accent = custom.Mix(pal.text, 0.24)
		pal.onAccent = pal.bg
	}
	theme.Background, theme.Surface = pal.bg, pal.sidebar
	theme.Accent, theme.AccentText = pal.accent, pal.onAccent
	theme.Font = appFont()
	theme.IconPack = effectiveIconPack(&a.settings)
	c.SetTheme(&theme)
	pl := a.pl
	tr := pl.Current()
	var cover *artwork
	tint := pal.accent
	if tr != nil {
		cover = a.art.get(spotify.Sized(tr.Album.PicURL, 96), false)
		if !followCustom && chosen == nil && cover != nil && !cover.failed {
			tint = cover.tint
		}
	}
	base, ink := pal.bg, pal.text
	progress := tint
	if !followCustom && cover != nil && !cover.failed {
		progress = cover.tint.Mix(ink, 0.30)
	}
	root := ui.Box(c).Fill().TextColor(ink).LinearGradient(ui.LinearGradient{Angle: 125, Stops: []ui.GradientStop{
		{Color: tint.Mix(base, 0.70), At: 0}, {Color: base, At: 1},
	}})
	root.Children(func() {
		panel := ui.Column(c).Fill().Padding(10, 14).Gap(5)
		if pal.liquidGlassSelected() {
			a.liquidSurface(panel, pal.sidebar, 19, liquidChrome)
		} else if pal.identity == nil && a.settings.GlassIntensity > 0 {
			material := a.liquidGlass(tint)
			material.Tint = tint.Mix(base, 0.65).Alpha(0.36)
			panel.Radius(16).Material(material)
		}
		panel.Children(func() {
			ui.Row(c).Height(52).Gap(9).AlignItems(ui.Center).Children(func() {
				if !a.settings.MiniNoCover && tr != nil {
					size := float32(52)
					if a.settings.MiniCompact {
						size = 36
					}
					ui.Box(c).Size(size, size).Shrink(0).Radius(8).Clip().Background(white.Alpha(0.10)).
						Children(func() { artImage(c, bitmap(cover), 8, 1) })
				}
				ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
					title := l10n.T("Not playing")
					if tr != nil {
						title = tr.Name
					}
					metadataText(c, title).FontSize(15).FontWeight(700).SingleLine()
					if tr != nil {
						artist := tr.ArtistNames()
						metadataText(c, artist).FontSize(12).TextColor(pal.muted).SingleLine()
					}
				})
				ui.Row(c).Direction(ui.LeftToRight).Gap(5).AlignItems(ui.Center).Children(func() {
					if iconButton(c.Key("prev"), iconPrev, 16, ink, l10n.T("Previous")).Clicked() {
						pl.Prev()
					}
					if playButton(c.Key("play"), pl.Playing(), 21, ink).Clicked() {
						pl.TogglePlay()
					}
					if iconButton(c.Key("next"), iconNext, 16, ink, l10n.T("Next")).Clicked() {
						pl.Next()
					}
				})
				if tr != nil && !tr.Episode {
					a.likeButton(c.Key("mini-like"), tr, 15, ink)
				}
				ui.Column(c.Key("mini-actions")).AlignItems(ui.Center).Gap(1).Children(func() {
					gear := iconButton(c.Key("mini-gear"), iconSettings, 14, ink, l10n.T("Settings")).Size(24, 22)
					if gear.Clicked() {
						a.miniExpanded = !a.miniExpanded
						a.miniPage = miniNow
						if a.miniExpanded {
							a.miniPage = miniOptions
						}
						a.syncMiniPlayer()
					}
					close := iconButton(c.Key("close"), iconX, 14, ink, l10n.T("Close")).Size(24, 24)
					if close.Clicked() && a.mini != nil {
						a.mini.Close()
					}
				})
			})
			ui.Row(c.Key("timeline")).Direction(ui.LeftToRight).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, clock(pl.Position())).FontSize(11).TextColor(pal.muted)
				a.scrubber(c.Key("progress"), &a.miniScrub, ink.Alpha(0.24), progress, 22, ui.Transparent).
					Direction(ui.LeftToRight).Grow(1).MinWidth(0).Disabled(tr == nil || pl.Duration() <= 0)
				ui.Text(c, clock(pl.Duration())).FontSize(11).TextColor(pal.muted)
				speaker := iconButton(c.Key("mini-volume"), volumeIcon(a.volume), 14, ink, l10n.T("Volume")).
					Size(24, 22).Tooltip(l10n.T("Scroll to change"))
				speaker.HandleInput(a.scrollVolume)
			})
			if !a.miniExpanded {
				return
			}
			ui.Row(c.Key("mini-tabs")).Gap(4).Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: -5}}).Children(func() {
				for i, label := range []string{"Now Playing", "Lyrics", "Queue", "Settings"} {
					name := l10n.T(label)
					tab := ui.ButtonBase(c.Key(i)).Height(27).Grow(1).Shrink(1).MinWidth(0).PaddingX(4).
						Radius(6).Center().Label(name)
					bg := pal.bg.Alpha(0.55)
					if i == a.miniPage {
						bg = pal.press
					} else if tab.Hovered() {
						bg = pal.hover
					}
					a.glassHighlight(tab, tab.AnimateColor("tab", bg, ui.Snappy))
					tab.Children(func() { ui.Text(c, name).FontSize(11).SingleLine().MinWidth(0).Shrink(1) })
					if tab.Clicked() && i != a.miniPage {
						a.miniPage = i
						a.syncMiniPlayer()
					}
				}
			})
			if a.miniPage != miniNow {
				ui.Column(c.Key(a.miniPage)).Grow(1).MinHeight(0).
					Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: 6}}).Children(func() {
					switch a.miniPage {
					case miniLyrics:
						a.miniLyricsView(c, pal)
					case miniQueue:
						a.miniQueueView(c, pal)
					case miniOptions:
						a.miniOptionsView(c, pal)
					}
				})
			}
		})
	})
	if pl.Playing() {
		c.After(time.Second)
	}
	a.syncWindows()
}

func (a *app) miniLyricsView(c *ui.Context, pal palette) {
	lines, loaded := a.pl.Lyrics()
	if len(lines) == 0 {
		label := l10n.T("Lyrics unavailable")
		if !loaded && a.pl.Current() != nil {
			label = l10n.T("Loading… [2]")
		}
		ui.Text(c, label).TextColor(pal.muted).Margin(12, 0)
		return
	}
	cur := lyrics.Index(lines, a.pl.SongPosition())
	if !lines[0].Unsynced && a.pl.Playing() && cur+1 < len(lines) {
		wait := secs((lines[cur+1].At - a.pl.SongPosition()).Seconds() / max(a.pl.Rate(), 0.1))
		c.After(max(time.Millisecond, wait))
	}
	if tr := a.pl.Current(); tr != nil && tr.ID != a.miniLyricsTrack {
		a.miniLyricsTrack = tr.ID
		a.miniLyricsList = ui.ListState{}
		a.miniLyricsAt = -2
	}
	if !lines[0].Unsynced {
		follow := !a.settings.MiniLyricsUnlinked
		ui.Row(c).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			ui.Text(c, l10n.T("Follow lyrics")).FontSize(11).TextColor(pal.muted).MarginEnd(7)
			if ui.Switch(c.Key("mini-lyrics-sync"), &follow).Label(l10n.T("Follow lyrics")).Changed() {
				a.settings.MiniLyricsUnlinked = !follow
				a.miniLyricsAt = -2
				a.settings.save()
			}
		})
		if follow && cur != a.miniLyricsAt {
			a.miniLyricsAt = cur
			a.miniLyricsList.ScrollTo(max(0, cur), ui.Start)
		}
	}
	ui.List(c.Key("mini-lyrics"), &a.miniLyricsList, len(lines), func(i int) {
		line := lines[i]
		color := pal.muted
		if i == cur {
			color = pal.text
		}
		item := ui.Column(c.Key(i)).Gap(2).
			Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: 9}, Exit: &ui.Motion{Y: -10, Collapse: true}})
		item.Children(func() {
			ui.Text(c, line.Text).FontSize(15).FontWeight(650).TextColor(item.AnimateColor("lyric-highlight", color, ui.Snappy))
			if line.Translation != "" {
				ui.Text(c, line.Translation).FontSize(13).TextColor(pal.muted)
			}
		})
	}).Grow(1).MinHeight(0).Padding(6, 2).Gap(10)
}

func (a *app) miniQueueView(c *ui.Context, pal palette) {
	pl := a.pl
	order, at := pl.PlayOrder()
	tracks := pl.Queue()
	if len(order) == 0 {
		ui.Text(c, l10n.T("The queue is empty")).TextColor(pal.muted).Margin(12, 0)
		return
	}
	first := min(len(order)-1, max(0, at))
	spotifyQueue := a.spotifyOwnsUpNext()
	if spotifyQueue {
		drawUpNextSection(c, l10n.T("Spotify Connect queue"), pal.muted)
	}
	a.miniQueueList.Key = func(row int) any { return order[first+row] }
	ui.List(c.Key("mini-queue"), &a.miniQueueList, len(order)-first, func(row int) {
		row += first
		i := order[row]
		tr := &tracks[i]
		label := ""
		if !spotifyQueue {
			label = upNextSection(pl.QueueSourceAt, order, at, row)
		}
		upNextRow(c.Key(i), label, pal.muted, func() {
			b := ui.ButtonBase(c.Key(i)).Height(36).PaddingX(8).Radius(7).AlignItems(ui.Center).
				Disabled(row == at || !tr.Playable()).Label(tr.Name)
			if row == at {
				b.Background(pal.press)
			}
			b.Children(func() {
				ui.Text(c, tr.Name).Grow(1).MinWidth(0).SingleLine()
				ui.Text(c, clock(tr.Length())).TextColor(pal.muted).FontSize(11)
			})
			if b.Clicked() {
				pl.Jump(i)
			}
		})
	}).Grow(1).Padding(4, 0).Gap(2)
}

// Only the app shell changed to matte frost. The independent Mini picker
// keeps its original Liquid Glass name and saved palette ID.
func miniThemeLabel(option appColorTheme) string {
	if option.id == liquidGlassThemeID {
		return l10n.T("Liquid Glass")
	}
	return l10n.T(option.name)
}

func (a *app) miniOptionsView(c *ui.Context, pal palette) {
	s := &a.settings
	ui.Scroll(c.Key("mini-options")).Grow(1).Padding(4, 0).Gap(8).Children(func() {
		standard := l10n.T("Follow app theme")
		names, chosen := []string{standard}, standard
		for _, option := range selectableAppThemes {
			name := miniThemeLabel(option)
			names = append(names, name)
			if s.MiniTheme == option.id {
				chosen = name
			}
		}
		if ui.Select(c.Key("mini-theme"), &chosen, names).Label(l10n.T("App theme")).FillWidth().Changed() {
			s.MiniTheme = ""
			for _, option := range selectableAppThemes {
				if chosen == miniThemeLabel(option) {
					s.MiniTheme = option.id
				}
			}
			a.changed()
		}
		if runtime.GOOS == "windows" {
			ui.Row(c.Key("mini-taskbar-setting")).AlignItems(ui.Center).Children(func() {
				ui.Text(c, l10n.T("Show on taskbar")).Grow(1).TextColor(pal.text)
				a.taskbarWidgetButton(c)
			})
			if s.MiniTaskbar {
				a.taskbarPlacementSettings(c, pal)
			}
		}
		for _, option := range []struct {
			label string
			value *bool
		}{{"Always on top", &s.MiniTop}, {"Compact size", &s.MiniCompact}, {"Hide album artwork", &s.MiniNoCover}} {
			label := l10n.T(option.label)
			ui.Row(c.Key(option.label)).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).Grow(1).TextColor(pal.text)
				if ui.Switch(c, option.value).Label(label).Changed() {
					a.changed()
				}
			})
		}
	})
}

func (a *app) taskbarWidgetButton(c *ui.Context) {
	if runtime.GOOS != "windows" {
		return
	}
	if ui.Switch(c.Key("native-taskbar-widget"), &a.settings.MiniTaskbar).Label(l10n.T("Taskbar player")).Changed() {
		a.changed()
	}
}

func (s settings) taskbarPositionValue() float64 {
	if s.TaskbarFullPosition != nil {
		return *s.TaskbarFullPosition
	}
	return s.TaskbarPosition
}

func (a *app) taskbarPlacementSettings(c *ui.Context, pal palette) {
	s := &a.settings
	position := s.taskbarPositionValue()
	for _, control := range []struct {
		label                  string
		value                  *float64
		minimum, maximum, step float64
	}{
		{"Taskbar position", &position, 0, 100, 0},
		{"Taskbar player width", &s.TaskbarWidth, 220, 480, 1},
	} {
		label := l10n.T(control.label)
		ui.Row(c.Key(control.label)).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, label).FontSize(12).TextColor(pal.muted)
			ui.Row(c).Direction(ui.LeftToRight).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				slider := ui.Slider(c, control.value, control.minimum, control.maximum).Grow(1).MinWidth(0).Label(label)
				if control.step > 0 {
					slider.Step(control.step)
				}
				if slider.Changed() {
					if control.value == &position {
						s.TaskbarFullPosition = &position
					}
					a.changed()
				}
				if control.value == &position {
					center := l10n.T("Center taskbar player")
					if motionButton(c.Key("center-position"), l10n.T("Center")).Label(center).Tooltip(center).
						Shrink(0).MinHeight(26).FontSize(11).AccessSelected(position == 50).Clicked() {
						position = 50
						s.TaskbarFullPosition = &position
						a.changed()
					}
				}
			})
		})
	}
}
