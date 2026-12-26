package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) carbonPlayerActive(w, h float32) bool {
	mode := a.lyricsVisualizerMode()
	return a.carbonActive() && w >= 760 && h >= 580 && (mode == "" || mode == "album") &&
		a.npPane != paneStage && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

// The folio gives the reading pane the larger share of the window and
// keeps interactive, square artwork in a separate sleeve at inline-end.
func (a *app) carbonPlayer(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	p, pl := a.pal, a.pl
	inset := min(float32(36), w*.025)
	mediaW := min(float32(472), w*.32)
	reserve := float32(255)
	if pl.Radio() != "" {
		reserve += 22
	}
	coverSize := max(96, min(mediaW-22, h-reserve))
	if a.npPane == paneLyrics {
		ui.Column(c.Key("folio-title")).FillWidth().Padding(2, inset+13, 4, inset+13).Gap(2).Children(func() {
			ui.Text(c, l10n.T("Now Playing")).FontSize(11).TextColor(p.accent)
			carbonTitle(c, tr.Name, min(38, max(25, w*.034)), p.text).SingleLine().Role(ui.RoleHeading).Level(1)
			a.artistLinks(c.Key("performers"), tr.Artists, 12, p.muted, p.text)
			// The reader below has its own divider; a full-width title rule
			// would unnecessarily cut across the separate album sleeve.
		})
	}
	chassis := ui.Row(c.Key("carbon-stage")).Grow(1).MinHeight(0).Margin(9, inset, 9, inset).
		Padding(10).Gap(12).AlignItems(ui.Stretch)
	a.carbonSheet(c, chassis, p.identity.nowPlaying, 6).Children(func() {
		a.carbonFolioColor(c.Key("folio-color"), art, mediaW, coverSize)
		readout := ui.Column(c.Key("carbon-readout")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).
			Padding(5, 11, 0, 9).Gap(5).Clip()
		readout.Children(func() {
			title := l10n.T("Up next")
			if a.npPane == paneLyrics {
				title = lyricsName(tr)
			}
			ui.Row(c.Key("folio-tools")).MinHeight(40).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				carbonTitle(c, title, 17, p.text).Grow(1).Role(ui.RoleHeading).Level(2)
				if a.npPane == paneLyrics && a.carbonChoice(c.Key("focus"), l10n.T("Full-screen lyrics"), false, ui.Color{}) {
					a.toggleLyricsFullScreen()
				}
			})
			ui.Divider(c).Background(p.hairline)
			ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Children(func() {
				if a.npPane == paneQueue {
					a.queuePane(c)
				} else {
					a.lyricsPaneStyled(c, tr, h, !tr.Episode)
				}
			})
		})
		media := ui.Column(c.Key("carbon-art-well")).Width(mediaW).Shrink(0).MinHeight(0).AlignSelf(ui.Start).
			Padding(min(45, max(16, h*.044)), 8, 3, 8).Gap(9)
		media.Children(func() {
			ui.Box(c).AlignSelf(ui.Center).ZIndex(2).Children(func() { a.npCoverTreatment(c, tr, art, coverSize, true) })
			if radio := pl.Radio(); radio != "" {
				a.radioChip(c, radio)
			}
			ui.Row(c).ZIndex(2).Width(coverSize).MaxWidthPercent(100).AlignSelf(ui.Center).MinHeight(42).Gap(3).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					name := tr.Album.Name
					if a.npPane != paneLyrics {
						name = tr.Name
					} else if name == "" && tr.Album.ID != "" {
						name = l10n.T("Album")
					}
					if name == "" {
						return // The song title is already above the lyrics.
					}
					title := func() { carbonTitle(c, name, 18, p.text) }
					if tr.Album.ID == "" {
						title()
					} else {
						b := ui.ButtonBase(c.Key("carbon-album")).Label(name).AlignSelf(ui.Start).
							MaxWidthPercent(100).Radius(7).FocusRing(true)
						if b.Hovered() || b.FocusVisible() {
							b.Background(p.hover)
						}
						b.Children(title)
						if b.Clicked() {
							a.nowPlaying = false
							a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
						}
					}
					if a.npPane != paneLyrics {
						a.artistLinks(c.Key("by"), tr.Artists, 12, p.muted, p.text)
					}
				})
				if pl.HasVideo() {
					a.mvButton(c)
				}
				a.likeButton(c.Key("like"), tr, 17, p.muted)
				a.nowPlayingSongMenu(c.Key("more"), tr, 17, p.muted, tint)
			})
		})

	})
	pod := ui.Column(c.Key("carbon-controls")).Margin(0, inset, 12, inset).Padding(5, 12, 8, 12).Gap(1)
	a.carbonSheet(c, pod, p.identity.raised, 6).Children(func() {
		ui.Row(c).Direction(ui.LeftToRight).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			a.carbonClock(c, clock(pl.Position()), ui.End)
			ink := p.accent
			a.scrubber(c.Key("carbon-seek"), &a.npScrub, p.text.Alpha(.20), ink, 15, ink).Grow(1).FocusRing(true)
			a.carbonClock(c, clock(pl.Duration()), ui.Start)
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
			lead := ui.Row(c).Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Center).Gap(8)
			lead.Children(func() { a.carbonPlaybackLamp(c) })
			a.transport(c, p.text, p.muted, p.accent, 24)
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Center).Justify(ui.End).Gap(5).Children(func() {
				a.volumeSlider(c.Key("carbon-volume"), p.muted, p.text.Alpha(.22), min(94, w*.10))
				if a.connect != nil {
					a.nowPlayingConnectButton(c, tint)
				}
			})
		})
	})
}

func (a *app) carbonClock(c *ui.Context, value string, align ui.Align) ui.Element {
	text := ui.Text(c, value).Width(54).Shrink(0).TextAlign(align).FontSize(12).FontFeatures("tnum").TextColor(a.pal.text)
	return carbonDisplay(c, text, value, 16)
}

// The accent light only appears when the loaded player reports audible playback.
func (a *app) carbonPlaybackLamp(c *ui.Context) {
	pl := a.pl
	on := pl.Playing() && pl.Ready() && !pl.Loading()
	p := a.pal
	led := ui.Box(c.Key("carbon-playback-light")).Size(7, 7).Radius(4).Shrink(0).PassThrough()
	if on {
		ink := p.accent
		if c.Preferences().HighContrast {
			ink = p.text
		}
		led.Background(ink).Role(ui.RoleStatus).Label(l10n.T("Now Playing"))
	} else {
		led.Background(p.hairline).AccessHidden(true)
	}
}

// The color is a shared stage detail, not a background on the cover column.
// The circles are bounded and have reached transparent before their box ends,
// so there is no seam even when the art column changes width or mirrors.
func (a *app) carbonFolioColor(c *ui.Context, art *artwork, mediaW, coverSize float32) {
	prefs := c.Preferences()
	if art == nil || art.failed || bitmap(art) == nil || prefs.HighContrast || prefs.ReduceTransparency {
		return
	}
	top, lower := art.tint, art.tint
	if art.pal != nil {
		top, lower = art.pal.c1, art.pal.c2
	}
	if top.A == 0 {
		return
	}
	if lower.A == 0 {
		lower = top
	}
	bed, rtl := a.pal.identity.nowPlaying, c.Direction() == ui.RightToLeft
	ui.Box(c).Absolute().Top(0).Bottom(0).Start(0).End(0).PassThrough().AccessHidden(true).
		Draw(func(p *ui.Painter, r ui.Rect) {
			x := r.X + r.W - mediaW*.56
			if rtl {
				x = r.X + mediaW*.56
			}
			radius := min(mediaW*.67, max(80, r.H*.47))
			center := min(r.H*.51, coverSize*.53+37)
			wash := func(y, rad, intensity float32, ink ui.Color) {
				p.FillRadialGradient(ui.Rect{X: x - rad, Y: y - rad, W: 2 * rad, H: 2 * rad}, ui.RadialGradient{
					Center: ui.Point{X: .5, Y: .5}, Radius: rad,
					Stops: []ui.GradientStop{
						{Color: ink.Mix(bed, .17).Alpha(intensity), At: 0},
						{Color: ink.Alpha(intensity * .45), At: .46},
						{Color: ink.Alpha(intensity * .16), At: .71},
						{Color: ink.Alpha(0), At: 1},
					},
				}, 0)
			}
			p.Clip(r, 6, func() {
				wash(r.Y+center-coverSize*.18, radius, .34, top)
				wash(r.Y+center+coverSize*.31, radius*.86, .28, lower)
			})
		})
}
