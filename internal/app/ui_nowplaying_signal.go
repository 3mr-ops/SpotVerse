package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Signal gives the wide player a listening-desk layout: a full-height lyrics
// or queue panel, album poster at the trailing edge, and one transport dock.
func (a *app) signalNowPlaying(w, h float32) bool {
	if a.settings.AppTheme != "signal" || w < 890 || h < 610 ||
		a.npPane == paneStage || a.pl.ShowsVideo() && a.mvPage() != nil {
		return false
	}
	if a.npPane == paneLyrics {
		switch a.settings.LyricsVisualizer {
		case "artwork-wash", "bars":
			// These choices explicitly take over the canvas, like Stage.
			return false
		}
	}
	return true
}

var (
	signalCanvas = ui.Hex("#15101d")
	signalPanel  = ui.Hex("#1e1728")
	signalInk    = ui.Hex("#fbf5ff")
	signalDust   = ui.Hex("#c5b8d4")
	signalLine   = ui.Hex("#51445e")
	signalGold   = ui.Hex("#ffdc86")
)

func (a *app) signalPlayerBackdrop(c *ui.Context) {
	ui.Box(c.Key("signal-player-canvas")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
		LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: ui.Hex("#272033"), At: 0}, {Color: signalCanvas, At: .46}, {Color: ui.Hex("#110e17"), At: 1},
		}})
}

func (a *app) signalPlayerContent(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	inset := min(60, w*.039)
	posterWidth := min(360, w*.31)
	albumSize := min(posterWidth-48, h-345)
	ui.Row(c.Key("signal-player-grid")).Grow(1).MinHeight(0).Padding(12, inset, 14, inset).Gap(14).
		AlignItems(ui.Stretch).Children(func() {
		a.signalPlayerReadout(c, tr, h)
		a.signalPlayerPoster(c, tr, art, tint, posterWidth, albumSize)
	})
	a.signalPlayerDock(c, tint, inset)
}

func (a *app) signalPlayerReadout(c *ui.Context, tr *spotify.Track, h float32) {
	ui.Column(c.Key("signal-readout")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Padding(14, 17, 0, 17).
		Radius(14).Background(signalCanvas).Border(1, signalLine).Clip().Children(func() {
		label := l10n.T("Up next")
		if a.npPane == paneLyrics {
			label = lyricsName(tr)
		}
		ui.Row(c).Height(28).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(13, 3).Radius(1.5).Shrink(0).Background(signalGold)
			ui.Text(c, label).FontSize(12).FontWeight(750).TextColor(signalDust).SingleLine()
		})
		ui.Box(c).Height(1).FillWidth().Background(signalLine)
		ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Padding(8, 2, 0, 2).Children(func() {
			if a.npPane == paneLyrics {
				a.lyricsPane(c, tr, h)
			} else {
				a.queuePane(c)
			}
		})
	})
}

func (a *app) signalPlayerPoster(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, width, size float32) {
	bed := signalPanel.Mix(tint, .21)
	ui.Column(c.Key("signal-poster")).Width(width).MinHeight(0).Padding(12, 16, 14, 16).
		Gap(8).Radius(14).Border(1, signalLine).
		LinearGradient(ui.LinearGradient{Angle: 156, Stops: []ui.GradientStop{
			{Color: bed, At: 0}, {Color: signalPanel, At: .62}, {Color: signalCanvas, At: 1},
		}}).Children(func() {
		ui.Row(c).Height(24).Gap(7).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("Now Playing")).FontSize(12).FontWeight(750).TextColor(signalDust).SingleLine()
			ui.Spacer(c)
			ui.Box(c).Size(18, 3).Radius(1.5).Background(signalGold)
			ui.Box(c).Size(8, 3).Radius(1.5).Background(signalGold.Alpha(.36))
		})
		ui.Box(c).Height(1).FillWidth().Background(signalLine)
		ui.Column(c).Grow(1).MinHeight(0).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			a.npCover(c, tr, art, size)
		})
		ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				title := ui.ButtonBase(c.Key("track-album")).Label(tr.Name).AlignSelf(ui.Start).MaxWidthPercent(100)
				if tr.Album.ID == "" {
					title.Disabled(true)
				}
				title.Children(func() {
					ui.Text(c, tr.Name).FontSize(25).FontWeight(800).MaxLines(2).LineHeight(1.05).MinWidth(0).TextColor(signalInk)
				})
				if title.Clicked() {
					a.nowPlaying = false
					a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
				}
				if r := a.pl.Radio(); r != "" {
					a.radioChip(c, r)
				}
				a.artistLinks(c.Key("by"), tr.Artists, 14, signalDust, signalInk)
			})
			if a.pl.HasVideo() {
				a.mvButton(c)
			}
			a.likeButton(c.Key("like"), tr, 19, signalDust)
			a.nowPlayingSongMenu(c.Key("more"), tr, 19, signalDust, bed)
		})
	})
}

func (a *app) signalPlayerDock(c *ui.Context, tint ui.Color, inset float32) {
	pl := a.pl
	ui.Column(c.Key("signal-dock")).Shrink(0).Margin(0, inset, 20, inset).Padding(6, 14, 8, 14).Gap(3).
		Radius(12).Background(signalPanel).Border(1, signalLine).Children(func() {
		ui.Row(c).Direction(ui.LeftToRight).Children(func() {
			a.scrubber(c.Key("signal-scrub"), &a.npScrub, signalLine, signalGold, 14, signalGold).Grow(1)
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(7).AlignItems(ui.Center).Direction(ui.LeftToRight).Children(func() {
				status := "-" + clock(pl.Duration()-pl.Position())
				if pl.Loading() {
					status = l10n.T("Buffering…")
				}
				ui.Text(c, clock(pl.Position())).FontSize(11).FontWeight(650).FontFeatures("tnum").TextColor(signalInk)
				ui.Box(c).Size(8, 1).Background(signalLine)
				ui.Text(c, status).FontSize(11).FontFeatures("tnum").TextColor(signalDust)
			})
			a.transport(c, signalInk, signalDust, signalGold, 26)
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).Justify(ui.End).Gap(5).AlignItems(ui.Center).Children(func() {
				a.volumeSlider(c.Key("signal-volume"), signalDust, signalLine, 92)
				if a.connect != nil {
					a.nowPlayingConnectButton(c, tint)
				}
			})
		})
	})
}
