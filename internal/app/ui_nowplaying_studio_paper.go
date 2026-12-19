package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

var (
	studioPaperInk    = ui.Hex("#30251e")
	studioPaperMuted  = ui.Hex("#675548")
	studioPaperRule   = ui.Hex("#8f755d")
	studioPaperCanvas = ui.Hex("#231a16")
	studioPaperGold   = ui.Hex("#f0ba7e")
)

func (a *app) studioPaperPlayerActive(w, h float32) bool {
	if a.settings.AppTheme != "studio-paper" || w < 890 || h < 630 ||
		a.npPane == paneStage || a.pl.ShowsVideo() && a.mvPage() != nil {
		return false
	}
	if a.npPane == paneLyrics {
		switch a.settings.LyricsVisualizer {
		case "artwork-wash", "bars":
			return false // the explicitly chosen full canvas still wins
		}
	}
	return true
}

// Studio Paper is a listening spread: the music is the front page, its
// cover is centered in a print mat, and lyrics/queue sit in a slim margin.
func studioPaperPlayerBackground(c *ui.Context) {
	base := studioPaperCanvas
	if c.Preferences().HighContrast {
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(base).PassThrough()
		return
	}
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
		Gradient(ui.Hex("#382a22"), ui.Hex("#16100f"), 180)
}

func (a *app) studioPaperPlayer(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	inset := min(46, w*.037)
	side := min(w*.615, 850)
	reserved := float32(350)
	if len(tr.Artists) > 0 {
		reserved += 16
	}
	if a.npPane != paneQueue && a.lyricsTranslationNotice() != "" {
		reserved += 20
	}
	square := min(side-114, h-reserved)
	ui.Row(c.Key("studio-paper-spread")).Grow(1).MinHeight(0).Padding(12, inset, 14, inset).Gap(12).
		AlignItems(ui.Stretch).Children(func() {
		a.studioPaperFrontPage(c, tr, art, side, square)
		a.studioPaperMargin(c, tr, h)
	})
	deck := ui.Column(c.Key("studio-paper-dock")).Shrink(0).Margin(0, inset, 14, inset).Padding(7, 0, 0, 0).
		Radius(5).Background(ui.Hex("#2e231c")).Border(1, studioPaperRule)
	if c.Preferences().HighContrast {
		deck.Border(1.5, white)
	}
	deck.Children(func() { a.playbackDeck(c, tr, art, tint, studioPaperGold, true) })
}

func (a *app) studioPaperFrontPage(c *ui.Context, tr *spotify.Track, art *artwork, side, square float32) {
	high := c.Preferences().HighContrast
	page := ui.Column(c.Key("studio-paper-front")).Width(side).MinHeight(0).Padding(15, 20, 12, 20).
		Gap(8).Radius(4).TextColor(studioPaperInk).Border(1, ui.Hex("#cfb89e"))
	if high {
		page.Background(ui.Hex("#fff6e8")).Border(1.5, studioPaperInk)
	} else {
		page.Gradient(ui.Hex("#fff3e1"), ui.Hex("#e8d0b4"), 157)
	}
	page.Children(func() {
		ui.Row(c).Height(20).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("Now Playing")).FontSize(11).FontWeight(750).TextColor(studioPaperMuted).SingleLine()
			ui.Box(c).Grow(1).Height(1).Background(studioPaperRule.Alpha(.60))
			ui.Icon(c, iconCoverMode).Size(15, 15).TextColor(studioPaperMuted)
		})
		titleRow := ui.Row(c).AlignItems(ui.Center).Gap(8)
		titleRow.Children(func() {
			title := func() {
				t := ui.Text(c, tr.Name).FontSize(37).FontWeight(700).SingleLine().MinWidth(0).TextColor(studioPaperInk)
				if c.Direction() != ui.RightToLeft {
					t.Font("Georgia, Times New Roman, " + appFont())
				}
			}
			if tr.Album.ID == "" {
				ui.Box(c).MinWidth(0).Grow(1).Children(title)
			} else {
				b := ui.ButtonBase(c.Key("studio-album-page")).Label(tr.Name).MinWidth(0).
					Grow(1).Justify(ui.Start).Radius(3)
				if b.Hovered() || b.FocusVisible() {
					b.Background(studioPaperInk.Alpha(.09))
				}
				b.Children(title)
				if b.Clicked() {
					a.nowPlaying = false
					a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
				}
			}
		})
		if len(tr.Artists) > 0 {
			a.artistLinks(c.Key("studio-act"), tr.Artists, 14, studioPaperMuted, studioPaperInk)
		}
		ui.Column(c).Grow(1).MinHeight(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			// Give the original an optically clean mat without cloning or
			// reprocessing pixels. Cover gestures remain the shared ones.
			ui.Box(c).Size(square+24, square+24).Radius(3).Center().
				Background(ui.Hex("#fff8ee")).Border(1, studioPaperRule.Alpha(.59)).Children(func() {
				a.npCover(c, tr, art, square)
			})
		})
		if tr.Album.Name != "" && tr.Album.Name != tr.Name {
			ui.Row(c).Height(19).Gap(9).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Height(1).Width(18).Background(studioPaperRule)
				ui.Text(c, tr.Album.Name).FontSize(12).FontWeight(650).SingleLine().MinWidth(0).TextColor(studioPaperMuted)
			})
		}
	})
}

func (a *app) studioPaperMargin(c *ui.Context, tr *spotify.Track, h float32) {
	bed, line := ui.Hex("#2b1f1b"), studioPaperRule
	if c.Preferences().HighContrast {
		bed, line = studioPaperCanvas, white
	}
	ui.Column(c.Key("studio-paper-margin")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).
		Padding(12, 13, 0, 13).Radius(5).Background(bed).Border(1, line).Clip().Children(func() {
		label := l10n.T("Up next")
		if a.npPane == paneLyrics {
			label = lyricsName(tr)
		}
		ui.Row(c).Gap(7).Height(30).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Width(3).Height(12).Background(studioPaperGold)
			ui.Text(c, label).FontSize(12).FontWeight(750).TextColor(white.Alpha(.87))
		})
		ui.Box(c).FillWidth().Height(1).Background(line.Alpha(.63))
		ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Padding(9, 0, 0, 0).Children(func() {
			if a.npPane == paneLyrics {
				a.lyricsPane(c, tr, h)
			} else {
				a.queuePane(c)
			}
		})
	})
}
