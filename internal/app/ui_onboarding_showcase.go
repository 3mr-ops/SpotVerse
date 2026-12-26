package app

import (
	"github.com/egoist/mygo/ui"
	"time"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

// Every showcase is deliberately independent of the listening session.
// Choices are held only in onboardingTour and render native synthetic
// examples; no provider call, window activation, artwork fetch, audio,
// settings edits, or album-specific selection happens in these previews.
func (a *app) onboardingShowcase(c *ui.Context, width float32) {
	p, s := a.pal, &a.tour
	ui.Text(c, l10n.T("Interactive preview — your settings will not change.")).FontSize(12).TextColor(p.muted)
	switch s.step {
	case tourThemes:
		ui.Row(c.Key("tour-route")).FillWidth().AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
			tourPath(c, p, "Settings › Appearance › App theme")
			a.tourSettingsLink(c, settingsAppearance, l10n.T("Open Appearance settings"))
		})
		a.tourThemes(c, width)
	case tourVisualizers:
		ui.Row(c.Key("tour-route")).FillWidth().AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
			tourPath(c, p, "Now Playing › Visualizer")
			if tr := a.pl.Current(); tr != nil && !tr.Episode {
				if motionButton(c.Key("tour-open-playing"), l10n.T("Open Now Playing")).FocusRing(true).Clicked() {
					a.finishOnboardingTour()
					a.nowPlaying, a.npPane = true, a.defaultNowPlayingPane()
					a.lyricAt = -2
				}
			}
		})
		a.tourVisualizers(c, width)
	case tourLyrics:
		ui.Row(c.Key("tour-route")).FillWidth().AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
			tourPath(c, p, "Settings › Lyrics")
			a.tourSettingsLink(c, settingsLyrics, l10n.T("Open Lyrics settings"))
		})
		a.tourLyricsPreview(c, width)
	case tourOverlays:
		a.tourOverlays(c, width)
		a.tourSettingsLink(c, settingsLyrics, l10n.T("Open Lyrics settings"))
	}
}

func tourPath(c *ui.Context, p palette, label string) {
	ui.Text(c, l10n.T(label)).FontWeight(700).FontSize(12).TextColor(p.accent).Grow(1).MinWidth(0)
}

// An explicit action exits the tour and navigates to the real settings
// section. No preview selection is applied, even on this action.
func (a *app) tourSettingsLink(c *ui.Context, section settingsSection, label string) {
	if motionButton(c.Key("tour-settings-link"), label).FocusRing(true).Clicked() {
		a.finishOnboardingTour()
		a.settingsSection = section
		a.settingsTabMoved = true
		a.settingsQuery = ""
		a.nowPlaying = false
		a.goTo(route{page: pageSettings})
	}
}

func tourTile(c *ui.Context, p palette, label string, selected bool, width, height float32) ui.Element {
	tile := ui.ButtonBase(c).Column().Width(width).MinWidth(0).MinHeight(height).Shrink(0).Padding(6).Gap(5).
		Radius(10).Background(p.sidebar).Border(1, p.hairline).
		Role(ui.RoleRadio).Label(label).Checked(selected).AccessSelected(selected).FocusRing(true)
	if selected {
		tile.Border(2, p.accent).Background(p.accent.Alpha(.12))
	} else if tile.Hovered() || tile.FocusVisible() {
		tile.Background(p.press)
	}
	if c.Preferences().HighContrast {
		tile.Border(2, p.text)
	}
	return tile
}

func tourGridWidth(w float32, maxColumns int) float32 {
	n := min(maxColumns, max(1, int((w+7)/138)))
	return max(40, (w-8-float32(n-1)*7)/float32(n))
}
func (a *app) tourThemes(c *ui.Context, w float32) {
	p, s := a.pal, &a.tour
	selected := l10n.T("Simple")
	for _, t := range appearanceThemeOptions {
		if t.id == s.previewTheme {
			selected = l10n.T(t.name)
		}
	}
	ui.Column(c.Key("tour-theme-hero")).FillWidth().Padding(10).Gap(5).Radius(14).Background(p.sidebar).Border(1, p.hairline).Children(func() {
		a.themeThumbnail(c.Key("theme-hero"), s.previewTheme, 0, 132)
		ui.Text(c, selected).FontSize(17).FontWeight(750).TextColor(p.text).TextAlign(ui.Center).FillWidth()
	})
	ui.Row(c.Key("tour-theme-cards")).FillWidth().Wrap().Gap(7).Role(ui.RoleRadioGroup).Label(l10n.T("App theme")).FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
		choice := func(t appColorTheme) {
			name := l10n.T(t.name)
			tile := tourTile(c.Key(t.id), p, name, s.previewTheme == t.id, tourGridWidth(w, 4), 78)
			tile.Children(func() {
				a.themeThumbnail(c.Key("sample"), t.id, 0, 47)
				ui.Text(c, name).FontWeight(650).FontSize(12).TextColor(p.text).TextAlign(ui.Center).FillWidth().MaxLines(2).AccessHidden(true)
			})
			if tile.Clicked() {
				s.previewTheme = t.id
				c.AnimationFrame()
			}
		}
		choice(appColorTheme{name: "Simple"})
		for _, t := range appearanceThemeOptions {
			choice(t)
		}
	})
	ui.Text(c, l10n.T("Use Compare themes in Appearance to browse all layouts and edit their colors.")).FontSize(12).TextColor(p.text)
}

func (a *app) tourVisualizers(c *ui.Context, w float32) {
	p, s := a.pal, &a.tour
	labels, icons := visualizerChoices()
	selected := labels[0]
	for i, id := range visualizerModes {
		if id == s.previewVisualizer {
			selected = labels[i]
		}
	}
	ui.Column(c.Key("tour-visualizer-hero")).FillWidth().Padding(8).Gap(4).Background(p.sidebar).Border(1, p.hairline).Radius(14).Children(func() {
		mode, rtl := s.previewVisualizer, c.Direction() == ui.RightToLeft
		ui.Box(c.Key("diagram")).FillWidth().Height(148).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) { drawTourVisualizer(p, r, mode, rtl) })
		ui.Text(c, selected).FillWidth().TextAlign(ui.Center).FontSize(17).FontWeight(750).TextColor(p.text)
	})
	ui.Row(c.Key("tour-visualizer-cards")).FillWidth().Wrap().Gap(7).Role(ui.RoleRadioGroup).Label(l10n.T("Visualizer")).FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
		for i, id := range visualizerModes {
			tile := tourTile(c.Key(id), p, labels[i], s.previewVisualizer == id, tourGridWidth(w, 4), 55)
			tile.Row().AlignItems(ui.Center).Children(func() {
				visualizerSwatch(c, id, icons[i])
				ui.Text(c, labels[i]).FontWeight(650).FontSize(11).TextColor(p.text).Grow(1).MinWidth(0).MaxLines(3).AccessHidden(true)
			})
			if tile.Clicked() {
				s.previewVisualizer = id
				c.AnimationFrame()
			}
		}
	})
	ui.Text(c, l10n.T("Visualizers are independent of app themes. Some may depend on the track, window size or audio source.")).FontSize(12).TextColor(p.text)
}

// Larger readable illustrations of the actual visualizer layouts, drawn
// with solid gradients and geometric sample artwork. No bitmap or render
// target; nothing animates while a visitor reads the tour.
func drawTourVisualizer(p *ui.Painter, r ui.Rect, mode string, rtl bool) {
	scale := min(r.W/180, r.H/94)
	ox, oy := r.X+(r.W-180*scale)*.5, r.Y+(r.H-94*scale)*.5
	rect := func(x, y, w, h float32) ui.Rect {
		if rtl {
			x = 180 - x - w
		}
		return ui.Rect{X: ox + x*scale, Y: oy + y*scale, W: w * scale, H: h * scale}
	}
	block := func(x, y, w, h, radius float32, color ui.Color) { p.Fill(rect(x, y, w, h), color, radius*scale) }
	rim := func(x, y, w, h, radius float32, color ui.Color) {
		p.Stroke(rect(x, y, w, h), color, radius*scale, max(.6, scale*.65))
	}
	ink := ui.Hex("#A8DAFF")
	bed := ui.Hex("#14253B")
	cyan := ui.Hex("#63D8C7")
	plum := ui.Hex("#AD86E0")
	panel := ui.Hex("#263B52")
	art := func(x, y, w, h float32) {
		p.FillGradient(rect(x, y, w, h), ui.LinearGradient{Angle: 145, From: cyan, To: plum}, 4*scale)
		block(x+w*.13, y+h*.13, w*.74, h*.54, min(w, h)*.22, bed.Alpha(.66))
		block(x+w*.22, y+h*.64, w*.58, h*.085, 1, white.Alpha(.70))
	}
	disc := func(x, y, diameter float32, record bool) {
		col := ui.Hex("#B5CEE0")
		if record {
			col = ui.Hex("#111B25")
		}
		block(x, y, diameter, diameter, diameter/2, col)
		for _, v := range []float32{.12, .21, .30} {
			d := diameter * (1 - v*2)
			rim(x+diameter*v, y+diameter*v, d, d, d/2, ink.Alpha(.32))
		}
		d := diameter * .42
		art(x+(diameter-d)/2, y+(diameter-d)/2, d, d)
		hub := diameter * .13
		block(x+(diameter-hub)/2, y+(diameter-hub)/2, hub, hub, hub/2, bed)
	}
	lyrics := func(x, y, w float32, large bool) {
		h, gap := float32(4), float32(7)
		if large {
			h, gap = 5, 9
		}
		for i, f := range []float32{.89, .74, .96, .58, .79} {
			color := ink.Alpha(.40)
			if i == 2 {
				color = white
			}
			block(x, y+float32(i)*gap, w*f, h, 1.5, color)
		}
	}
	bars := func(x, y, w, h float32) {
		for i, f := range []float32{.32, .68, .48, .85, .58, .95, .75, .38, .63, .36, .71, .46} {
			bw := w / 18
			block(x+float32(i)*w/12, y+h*(1-f), bw, h*f, 1.4, cyan.Alpha(.8))
		}
	}
	p.FillGradient(rect(0, 0, 180, 94), ui.LinearGradient{Angle: 125, From: bed, To: ui.Hex("#24364D")}, 7*scale)
	rim(0, 0, 180, 94, 7, ink.Alpha(.5))
	switch mode {
	case coverCarouselMode:
		for i := range 5 {
			d := float32(29)
			if i == 2 {
				d = 51
			}
			x := float32(9 + i*35)
			if i == 2 {
				x = 64
			}
			art(x, 12+(51-d)/2, d, d)
			if i == 2 {
				rim(x-1, 11, 53, 53, 4, cyan)
			}
		}
		block(67, 68, 46, 3, 1, white)
	case jewelCaseMode:
		block(8, 12, 105, 61, 3, bed.Alpha(.8))
		rim(8, 12, 105, 61, 3, ink)
		lyrics(13, 20, 43, false)
		block(57, 12, 3, 61, 1, ink.Alpha(.4))
		disc(63, 19, 47, false)
		block(120, 12, 52, 61, 6, panel)
		lyrics(125, 20, 41, false)
	case artworkGlowMode:
		block(66, 4, 48, 76, 6, panel)
		art(70, 9, 40, 33)
		lyrics(71, 46, 37, false)
	case "artwork-wash":
		art(5, 5, 84, 78)
		block(73, 5, 102, 78, 6, panel.Alpha(.9))
		lyrics(82, 17, 85, true)
	case "bars":
		bars(14, 10, 152, 58)
		block(63, 71, 55, 3, 1, ink)
	default:
		switch mode {
		case "turntable":
			block(9, 11, 65, 58, 4, plum.Alpha(.6))
			disc(13, 14, 52, true)
			block(62, 17, 5, 36, 2, ink)
		case "vinyl":
			disc(11, 10, 61, true)
		case "disc":
			disc(11, 10, 61, false)
		case "cassette":
			block(9, 21, 65, 39, 4, plum)
			block(14, 27, 55, 24, 3, bed)
			disc(19, 31, 16, true)
			disc(49, 31, 16, true)
		case "spectrum":
			art(12, 9, 62, 62)
			bars(13, 43, 60, 25)
		case deepGlassMode:
			block(7, 7, 166, 69, 7, ink.Alpha(.12))
			rim(7, 7, 166, 69, 7, ink.Alpha(.45))
			art(15, 13, 57, 57)
			lyrics(82, 19, 82, true)
		case etchedDeckMode:
			block(18, 9, 54, 60, 0, bed)
			disc(23, 14, 45, true)
			for i := range 7 {
				block(19+float32(i)*7, 9, 1, 60, 0, ink.Alpha(.18))
			}
		case materialDeckMode:
			block(7, 7, 72, 72, 8, panel)
			art(12, 12, 62, 52)
			block(14, 68, 58, 7, 3, cyan)
		default:
			art(11, 10, 62, 62)
		}
		if mode != deepGlassMode {
			lyrics(85, 16, 84, true)
		}
	}
	block(17, 84, 146, 5, 2, ink.Alpha(.26))
	block(17, 84, 53, 5, 2, cyan)
}

func (a *app) tourLyricsPreview(c *ui.Context, w float32) {
	p, s := a.pal, &a.tour
	labels := []string{l10n.T("Classic lyrics"), l10n.T("Focused lyrics")}
	if ui.Segmented(c.Key("tour-lyrics-style"), &s.previewLyrics, labels...).Label(l10n.T("Lyrics style")).Changed() {
		c.AnimationFrame()
	}
	ui.Column(c.Key("tour-lyric-demo")).FillWidth().Padding(14).Gap(7).Radius(14).Background(ui.Hex("#182B41")).Children(func() {
		size := float32(18)
		if s.previewLyrics == 1 {
			size = 26
		}
		ui.Text(c, l10n.T("The horizon turns blue")).FillWidth().TextAlign(ui.Center).FontSize(size * .85).FontWeight(650).TextColor(white.Alpha(.48))
		row := ui.RichText(c.Key("demo-sung")).FillWidth().TextAlign(ui.Center).FontSize(size).FontWeight(750)
		row.Children(func() {
			ui.Text(c, l10n.T("A quiet ")).TextColor(white.Alpha(.74))
			ui.Text(c, l10n.T("morning")).TextColor(ui.Hex("#B9F5ED")).FontWeight(850)
			ui.Text(c, l10n.T(" begins")).TextColor(white.Alpha(.44))
		})
		if start := s.previewLyricAt; !start.IsZero() && !c.Preferences().ReduceMotion {
			focused := s.previewLyrics == 1
			timing := [3]lyrics.Word{
				{Start: 0, End: 950 * time.Millisecond},
				{Start: 950 * time.Millisecond, End: 1900 * time.Millisecond},
				{Start: 1900 * time.Millisecond, End: 2850 * time.Millisecond},
			}
			row.AnimatedInlineSpans(func(p *ui.Painter, frame []ui.InlineSpanFrame) {
				pos := p.Now().Sub(start)
				for i := range frame {
					if i >= len(timing) {
						break
					}
					opacity := carouselWordOpacity(pos, timing[i], focused, false)
					glow := carouselWordGlow(pos, timing[i])
					frame[i].Color = white.Alpha(opacity)
					frame[i].Scale = 1
					if focused {
						frame[i].Scale = 1 + .075*glow
						frame[i].Shadow = ui.NewTextShadow(0, 0, 7, white.Alpha(glow*.5))
					}
				}
				if pos < 3200*time.Millisecond {
					p.AnimationFrameRate(60)
				}
			})
		}
		ui.Text(c, l10n.T("The light is on its way")).FillWidth().TextAlign(ui.Center).FontSize(size * .85).FontWeight(650).TextColor(white.Alpha(.38))
	})
	if !c.Preferences().ReduceMotion {
		if motionButton(c.Key("tour-lyric-motion"), l10n.T("Play lyric demo")).FocusRing(true).Clicked() {
			s.previewLyricAt = c.Now()
			c.AnimationFrame()
		}
	}
	for _, row := range [][2]string{{"Preferred lyrics provider", "Spotify · NetEase · LRCLIB"}, {"Lyrics background", "Automatic · Dark · Cover art colors"}, {"Lyrics translation", "Choose a language or turn translation off"}} {
		ui.Row(c.Key(row[0])).FillWidth().Padding(9).Gap(8).Wrap().Radius(9).Background(p.sidebar).Children(func() {
			ui.Text(c, l10n.T(row[0])).FontSize(13).FontWeight(700).TextColor(p.text)
			ui.Text(c, l10n.T(row[1])).FontSize(12).TextColor(p.text).Grow(1).MinWidth(0)
		})
	}
	ui.Text(c, l10n.T("When word timings are available, the current word is brighter; otherwise the current line is highlighted.")).FontSize(12).TextColor(p.text)
}

func (a *app) tourOverlays(c *ui.Context, w float32) {
	p, s := a.pal, &a.tour
	ui.Text(c, l10n.T("Settings › Lyrics › Desktop lyrics")).FontWeight(700).FontSize(12).TextColor(p.accent)
	labels := make([]string, len(deskStyles))
	for i, st := range deskStyles {
		labels[i] = l10n.T(st.label)
	}
	if ui.Segmented(c.Key("tour-desk-style"), &s.previewDesk, labels...).Label(l10n.T("Desktop lyrics")).Changed() {
		c.AnimationFrame()
	}
	ui.Column(c.Key("tour-desk-demo")).FillWidth().Padding(12).Radius(12).Gap(5).Background(ui.Hex("#15243A")).Children(func() {
		switch s.previewDesk {
		case 0:
			ui.RichText(c.Key("desk-line")).FillWidth().TextAlign(ui.Center).FontSize(22).FontWeight(750).Children(func() {
				ui.Text(c, l10n.T("A quiet ")).TextColor(white.Alpha(.43))
				ui.Text(c, l10n.T("morning")).TextColor(ui.Hex("#9DD7F5")).FontSize(25)
				ui.Text(c, l10n.T(" begins")).TextColor(white.Alpha(.38))
			})
			ui.Text(c, l10n.T("The light is on its way")).FillWidth().TextAlign(ui.Center).FontSize(13).TextColor(white.Alpha(.55))
		case 1:
			ui.Text(c, l10n.T("The horizon turns blue")).FillWidth().TextAlign(ui.Center).FontSize(15).TextColor(white.Alpha(.20))
			ui.Text(c, l10n.T("A quiet morning begins")).FillWidth().TextAlign(ui.Center).FontSize(23).FontWeight(750).TextColor(white.Alpha(.94))
		case 2:
			ui.Text(c, l10n.T("A quiet morning begins")).FillWidth().TextAlign(ui.Center).FontSize(21).FontWeight(750).TextColor(ui.Hex("#9DD7F5"))
			ui.Text(c, l10n.T("The light is on its way")).FillWidth().TextAlign(ui.Center).FontSize(21).FontWeight(750).TextColor(white.Alpha(.48))
		}
		ui.Text(c, l10n.T(deskStyles[s.previewDesk].note)).FontSize(11).TextColor(white.Alpha(.82)).FillWidth().TextAlign(ui.Center)
	})
	ui.Text(c, l10n.T("Windows: Settings › Taskbar player › Taskbar lyrics")).FontWeight(700).FontSize(12).TextColor(p.accent)
	task := []string{"Word highlight", "Word focus", "Signal reveal"}
	labels = labels[:0]
	for _, v := range task {
		labels = append(labels, l10n.T(v))
	}
	if ui.Segmented(c.Key("tour-taskbar-style"), &s.previewTaskbar, labels...).Label(l10n.T("Lyrics presentation")).Changed() {
		c.AnimationFrame()
	}
	ui.Row(c.Key("tour-taskbar-demo")).FillWidth().Padding(7).Gap(10).AlignItems(ui.Center).Radius(8).Background(ui.Hex("#151920")).Children(func() {
		// Independently placed lyric strip and separate player.
		ui.Row(c.Key("strip")).Grow(1).MinWidth(0).Padding(7).Radius(5).Background(ui.Hex("#30445D")).Children(func() {
			ui.RichText(c.Key("strip-line")).MinWidth(0).Grow(1).TextAlign(ui.Center).FontSize(12).SingleLine().Children(func() {
				ui.Text(c, l10n.T("A quiet ")).TextColor(white.Alpha(.55))
				word := ui.Text(c, l10n.T("morning")).TextColor(white).FontWeight(750)
				if s.previewTaskbar == 1 {
					word.FontSize(15)
				} else if s.previewTaskbar == 2 {
					word.Underline()
				}
				ui.Text(c, l10n.T(" begins")).TextColor(white.Alpha(.45))
			})
		})
		ui.Row(c.Key("player")).Gap(7).Shrink(0).Padding(6).Radius(5).Background(ui.Hex("#26394D")).Children(func() {
			for _, ic := range []*ui.SVG{iconPrev, iconPause, iconNext} {
				identityIconAt(c, ic, 14).TextColor(white)
			}
		})
	})
	ui.Text(c, l10n.T("Position taskbar lyrics separately from the player, and choose a background, font and presentation. Available on Windows.")).FontSize(12).TextColor(p.text)
}
