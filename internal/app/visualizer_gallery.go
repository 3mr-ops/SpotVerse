package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// Every visualizer shown in the selector has a tile. The same ordered options
// still own selection, and a tile never constructs a live visualizer.
func (a *app) visualizerGallery(c *ui.Context, trigger ui.Element, current string, modes, labels []string, icons []*ui.SVG) {
	pop := popoverColors(true)
	width, height := c.Size()
	width = min(328, max(160, width-16))
	columns := 2
	if width < 254 {
		columns = 1
	}
	const rowHeight float32 = 52
	const gap float32 = 5
	rows := (len(modes) + columns - 1) / columns
	contentHeight := float32(rows)*(rowHeight+gap) - gap
	scope := a.albumVisualizer.target.uri != "" && a.settings.LyricsVisualizer != artworkGlowMode
	ui.PopoverBase(c.Key("visualizer-options"), trigger, &a.visualizerOpen, func(panel ui.Element) {
		panel.AttachTo(trigger, ui.AnchorBottom, ui.AnchorTop).Width(width).Padding(8).Gap(6).
			Radius(16).Background(pop.fill).Border(0.5, pop.edge).
			Shadow(0, 10, 26, -6, ui.RGBA(0, 0, 0, 0.45)).Transition(popoverTransition).
			Role(ui.RolePopup).Label(l10n.T("Visualizer"))
		ui.Text(c, l10n.T("Visualizer")).FontSize(12).FontWeight(700).TextColor(white.Alpha(.92)).PaddingX(5).AccessHidden(true)
		allow := float32(100)
		if scope {
			a.albumVisualizerScope(c)
			allow += 44
			if a.albumVisualizer.notice != "" {
				allow += 20
			}
		}
		ui.Scroll(c.Key("visualizer-gallery-scroll")).FillWidth().Height(min(contentHeight, max(62, height-allow))).
			Role(ui.RoleListBox).FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
			ui.Column(c).FillWidth().Gap(gap).Children(func() {
				for row := 0; row < rows; row++ {
					ui.Row(c.Key(row)).FillWidth().Gap(gap).Children(func() {
						for col := 0; col < columns; col++ {
							i := row*columns + col
							if i >= len(modes) {
								ui.Box(c.Key("unused-column")).Grow(1).Basis(0)
								break
							}
							id, label := modes[i], labels[i]
							selected := current == id
							tile := ui.ButtonBase(c.Key(id)).Height(rowHeight).Grow(1).Basis(0).MinWidth(0).PaddingX(5).
								Gap(5).AlignItems(ui.Center).Radius(10).Role(ui.RoleOption).PositionInSet(i+1, len(modes)).Label(label).AccessSelected(selected)
							if scope && a.albumVisualizer.editing && !albumVisualizerModeAllowed(id) {
								tile.Disabled(true)
							}
							if selected {
								tile.AutoFocus()
							}
							fill, edge := white.Alpha(.055), white.Alpha(.07)
							if selected {
								fill, edge = white.Alpha(.15), white.Alpha(.32)
							} else if tile.Hovered() || tile.FocusVisible() {
								fill, edge = white.Alpha(.1), white.Alpha(.14)
							}
							tile.Background(fill).Border(1, edge).Children(func() {
								visualizerSwatch(c, id, icons[i])
								ui.Text(c, label).Grow(1).MinWidth(0).TextAlign(ui.Start).MaxLines(2).
									FontSize(11).FontWeight(650).TextColor(white).AccessHidden(true)
								ui.Box(c.Key("selection")).Size(13, 13).Shrink(0).Center().AccessHidden(true).Children(func() {
									if selected {
										identityIconAt(c, iconCheck, 11).TextColor(white)
									}
								})
							})
							if a.visualizerOpen && tile.Clicked() {
								a.afterNowPlayingView(c, func() {
									if scope && a.albumVisualizer.editing {
										if albumVisualizerModeAllowed(id) && a.saveAlbumVisualizer(id) {
											a.visualizerOpen = false
											trigger.Focus(ui.FocusOptions{PreventScroll: true})
											a.redraw()
										}
									} else {
										a.chooseVisualizer(id)
										trigger.Focus(ui.FocusOptions{PreventScroll: true})
									}
								})
							}
						}
					})
				}
			})
		})
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			a.visualizerOpen = false
			trigger.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
}

func (a *app) albumVisualizerScope(c *ui.Context) {
	s := &a.albumVisualizer
	if s.path == "" {
		ui.Text(c, l10n.T("Album choices unavailable.")).FontSize(11).TextColor(white.Alpha(.7)).Padding(3, 5)
		return
	}
	action, context := "Use for this album", "Global visualizer"
	if s.editing {
		action, context = "Use global", "This album"
	}
	ui.Row(c.Key("visualizer-scope")).AlignItems(ui.Center).Gap(5).Padding(3, 4).
		Background(white.Alpha(.05)).Radius(7).Children(func() {
		ui.Text(c, l10n.T(context)).MinWidth(0).Grow(1).MaxLines(2).FontSize(11).TextColor(white.Alpha(.75))
		b := ui.ButtonBase(c.Key("switch-scope")).Label(l10n.T(action)).Padding(7, 8).Radius(6).Shrink(1).MinWidth(0)
		shade := float32(.09)
		if b.Hovered() || b.FocusVisible() {
			shade = .2
		}
		b.Background(white.Alpha(shade)).Children(func() {
			ui.Text(c, l10n.T(action)).FontSize(11).MaxLines(2).TextColor(white)
		})
		if a.visualizerOpen && b.Clicked() {
			if !s.editing {
				s.editing = true
				s.notice = ""
			} else {
				a.afterNowPlayingView(c, func() {
					if s.modes[s.target.uri] == "" || a.saveAlbumVisualizer("") {
						s.editing = false
						a.redraw()
					}
				})
			}
		}
	})
	if s.notice != "" {
		ui.Text(c, l10n.T(s.notice)).FontSize(11).MaxLines(2).TextColor(ui.Hex("#ffc26b")).Padding(1, 5)
	}
}

func (a *app) chooseVisualizer(mode string) {
	a.settings.LyricsVisualizer = mode
	if a.nowPlaying && mode == coverCarouselMode {
		a.npPane = paneCarousel
	} else if a.npPane == paneCarousel {
		a.npPane, a.lyricAt = paneLyrics, -2
	}
	// Selecting the default visualizer explicitly from the open Material
	// cover sheet should show the lyrics, not leave the cover-only pane.
	if a.nowPlaying && a.npPane == paneMaterialCover && a.materialTheme() && (mode == "album" || mode == "" || mode == jewelCaseMode || mode == coverCarouselMode) {
		a.npPane, a.lyricAt = paneLyrics, -2
	}
	if mode == artworkGlowMode {
		a.npPane = paneLyrics
		a.settings.LyricsStage = false
		a.lyricsFull = false
		a.verticalPlayer.pending = true
	}
	a.visualizerOpen = false
	a.changed()
}

var iconMaterialDeck = strokeIcon(`<rect x="3" y="3" width="18" height="18" rx="4"/><path d="M7 14h10m-9 3h1m2 0h2m2 0h1"/><rect x="8" y="6" width="8" height="5" rx="1"/>`)

func visualizerSwatch(c *ui.Context, mode string, icon *ui.SVG) {
	ink, background := ui.Hex("#9AA9EB"), ui.Hex("#25304E")
	switch mode {
	case "cassette":
		ink, background = ui.Hex("#EDAD93"), ui.Hex("#51302F")
	case "turntable", "vinyl":
		ink, background = ui.Hex("#F1C985"), ui.Hex("#4B3A2D")
	case coverCarouselMode:
		ink, background = ui.Hex("#A7E9DE"), ui.Hex("#203F4A")
	case jewelCaseMode, "disc":
		ink, background = ui.Hex("#C0C2F6"), ui.Hex("#44335E")
	case "spectrum", "bars":
		ink, background = ui.Hex("#92DFC2"), ui.Hex("#1F4542")
	case "artwork-wash":
		ink, background = ui.Hex("#CDA8F1"), ui.Hex("#49335F")
	case artworkGlowMode:
		ink, background = ui.Hex("#F3AED2"), ui.Hex("#542F4B")
	case materialDeckMode:
		ink, background = ui.Hex("#CCE0FF"), ui.Hex("#354D79")
	}
	ui.Box(c.Key("swatch")).Size(40, 34).Shrink(0).Radius(6).
		LinearGradient(ui.LinearGradient{Angle: 145, Stops: []ui.GradientStop{
			{Color: background.Mix(ink, .3), At: 0}, {Color: background, At: 0.72}, {Color: background.Mix(ui.RGB(0, 0, 0), .28), At: 1},
		}}).Border(1, ink.Alpha(.22)).Center().AccessHidden(true).
		Draw(func(p *ui.Painter, r ui.Rect) {
			x, y := r.X+r.W*.5, r.Y+r.H*.5
			switch mode {
			case "turntable", "vinyl", "disc":
				p.Fill(ui.Rect{X: x - 13, Y: y - 13, W: 26, H: 26}, ink.Alpha(.17), 13)
				p.Fill(ui.Rect{X: x - 10, Y: y - 10, W: 20, H: 20}, background, 10)
			case "spectrum", "bars":
				for i, bar := range [...]float32{5, 10, 8, 15, 12, 6, 9, 5} {
					p.Fill(ui.Rect{X: r.X + 4 + 4*float32(i), Y: r.Y + r.H - 3 - bar, W: 2.4, H: bar}, ink.Alpha(.28), 1)
				}
			case artworkGlowMode:
				p.Fill(ui.Rect{X: x - 7, Y: y - 12, W: 14, H: 24}, ink.Alpha(.26), 4)
			case "artwork-wash":
				p.Fill(ui.Rect{X: x - 12, Y: y - 10, W: 24, H: 20}, ink.Alpha(.22), 6)
			default:
				p.Fill(ui.Rect{X: x - 12, Y: y - 10, W: 24, H: 20}, ink.Alpha(.20), 4)
			}
		}).Children(func() {
		if icon != nil {
			identityIconAt(c.Key("mark"), icon, 18).TextColor(ink)
		}
	})
}
