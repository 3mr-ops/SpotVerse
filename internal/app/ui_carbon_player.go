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

// A single chassis: the artwork sits in a round-edged well, not a second
// independent pane; a narrow seam separates it from the real lyrics/queue.
func (a *app) carbonPlayer(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	p, pl := a.pal, a.pl
	inset := min(float32(36), w*.025)
	mediaW := min(float32(421), w*.37)
	reserve := float32(310)
	if pl.Radio() != "" {
		reserve += 22
	}
	coverSize := max(96, min(mediaW-54, h-reserve))
	chassis := ui.Row(c.Key("carbon-stage")).Grow(1).MinHeight(0).Margin(9, inset, 9, inset).
		Padding(7).Gap(8).AlignItems(ui.Stretch)
	a.carbonSheet(c, chassis, p.sidebar, 23).Children(func() {
		media := ui.Column(c.Key("carbon-art-well")).Width(mediaW).MinHeight(0).
			Padding(12).Gap(8).Justify(ui.Center)
		a.carbonSheet(c, media, p.identity.raised, 19).Children(func() {
			ui.Box(c).AlignSelf(ui.Center).Children(func() { a.npCover(c, tr, art, coverSize) })
			if radio := pl.Radio(); radio != "" {
				a.radioChip(c, radio)
			}
			ui.Row(c).Width(coverSize).MaxWidthPercent(100).AlignSelf(ui.Center).MinHeight(42).Gap(3).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					title := func() {
						text := metadataText(c, tr.Name).FontSize(20).FontWeight(760).MaxLines(2).MinWidth(0).TextColor(p.text)
						carbonDisplay(c, text, tr.Name, 23)
					}
					if tr.Album.ID == "" {
						title()
					} else {
						b := ui.ButtonBase(c.Key("carbon-album")).Label(tr.Name).AlignSelf(ui.Start).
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
					a.artistLinks(c.Key("by"), tr.Artists, 12, p.muted, p.text)
				})
				if pl.HasVideo() {
					a.mvButton(c)
				}
				a.likeButton(c.Key("like"), tr, 17, p.muted)
				a.nowPlayingSongMenu(c.Key("more"), tr, 17, p.muted, tint)
			})
		})
		readout := ui.Column(c.Key("carbon-readout")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).
			Padding(5, 11, 0, 9).Gap(5).Clip()
		readout.Children(func() {
			title := l10n.T("Up next")
			if a.npPane == paneLyrics {
				title = lyricsName(tr)
			}
			a.carbonHeading(c, title, 16)
			ui.Divider(c).Background(p.hairline)
			ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Children(func() {
				if a.npPane == paneQueue {
					a.queuePane(c)
				} else {
					a.lyricsPane(c, tr, h)
				}
			})
		})
	})
	pod := ui.Column(c.Key("carbon-controls")).Margin(0, inset, 12, inset).Padding(5, 12, 8, 12).Gap(1)
	a.carbonSheet(c, pod, p.identity.raised, 19).Children(func() {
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

func (a *app) carbonClock(c *ui.Context, value string, align ui.Align) {
	text := ui.Text(c, value).Width(54).Shrink(0).TextAlign(align).FontSize(12).FontFeatures("tnum").TextColor(a.pal.text)
	carbonDisplay(c, text, value, 16)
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
