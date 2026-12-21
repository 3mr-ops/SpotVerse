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
	mediaW := min(float32(421), w*.34)
	reserve := float32(315)
	if pl.Radio() != "" {
		reserve += 22
	}
	coverSize := max(96, min(mediaW-54, h-reserve))
	if a.npPane == paneLyrics {
		ui.Column(c.Key("folio-title")).FillWidth().Padding(4, inset+13, 5, inset+13).Gap(3).Children(func() {
			ui.Text(c, l10n.T("Now Playing")).FontSize(11).TextColor(p.accent)
			carbonTitle(c, tr.Name, min(44, max(27, w*.037)), p.text).SingleLine().Role(ui.RoleHeading).Level(1)
			a.artistLinks(c.Key("performers"), tr.Artists, 12, p.muted, p.text)
			ui.Divider(c).Background(p.hairline)
		})
	}
	chassis := ui.Row(c.Key("carbon-stage")).Grow(1).MinHeight(0).Margin(9, inset, 9, inset).
		Padding(10).Gap(12).AlignItems(ui.Stretch)
	a.carbonSheet(c, chassis, p.identity.nowPlaying, 6).Children(func() {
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
		media := ui.Column(c.Key("carbon-art-well")).Width(mediaW).MinHeight(0).
			Padding(12).Gap(8).Justify(ui.Center)
		a.carbonSheet(c, media, p.sidebar, 5).Clip().Children(func() {
			ui.Box(c.Key("folio-cover-frost")).Absolute().Start(0).End(0).Top(0).Bottom(0).
				PassThrough().AccessHidden(true).Children(func() { carbonCoverFrost(c, art, p.sidebar, false) })
			ui.Box(c).AlignSelf(ui.Center).ZIndex(2).Children(func() { a.npCoverTreatment(c, tr, art, coverSize, true) })
			if radio := pl.Radio(); radio != "" {
				a.radioChip(c, radio)
			}
			ui.Row(c).ZIndex(2).Width(coverSize).MaxWidthPercent(100).AlignSelf(ui.Center).MinHeight(42).Gap(3).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					name := tr.Album.Name
					if name == "" || a.npPane != paneLyrics {
						name = tr.Name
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
