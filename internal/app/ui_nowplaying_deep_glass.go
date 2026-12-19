package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const deepGlassMode = "deep-glass"

var iconDeepGlassMode = strokeIcon(`<rect x="2.5" y="6" width="17" height="14" rx="3"/><path d="M7 6V5a2 2 0 0 1 2-2h10a3 3 0 0 1 3 3v9a2 2 0 0 1-2 2h-.5M6 9h6"/>`)

func (a *app) deepGlassActive(w, h float32) bool {
	return a.settings.LyricsVisualizer == deepGlassMode && w >= 865 && h >= 580 &&
		a.npPane != paneStage && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

// Use the active artwork's existing blurred companion. Nothing is sampled
// behind the window or re-blurred at UI size; no second cache lives here.
func deepGlassBackdrop(c *ui.Context, art *artwork, tint ui.Color) {
	base := ui.Hex("#0b1019")
	if c.Preferences().HighContrast {
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(base).PassThrough()
		return
	}
	ui.Box(c.Key("deep-glass-backlight")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(base).PassThrough().Children(func() {
		if art != nil && art.backdrop != nil {
			ui.Image(c, art.backdrop).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).
				Opacity(.49).PassThrough()
		}
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: base.Alpha(.70), At: 0}, {Color: tint.Mix(base, .70).Alpha(.16), At: .37},
				{Color: base.Alpha(.42), At: .66}, {Color: base.Alpha(.96), At: 1},
			}})
	})
}

func deepGlassSheet(c *ui.Context, e ui.Element, tint ui.Color, radius float32, clear bool) ui.Element {
	base := ui.Hex("#101722")
	edge := white.Alpha(.24)
	if c.Preferences().HighContrast {
		return e.Radius(radius).Background(base).Border(1.5, white.Alpha(.82))
	}
	ink := tint.Mix(base, .80)
	stop := float32(.86)
	if clear {
		stop = .63
	}
	return e.Radius(radius).Border(1, edge).
		LinearGradient(ui.LinearGradient{Angle: 156, Stops: []ui.GradientStop{
			{Color: ink.Mix(white, .18).Alpha(.78), At: 0}, {Color: ink.Alpha(stop), At: .24},
			{Color: base.Alpha(max(stop, .86)), At: .83}, {Color: ink.Alpha(.96), At: 1},
		}}).
		Shadow(0, 10, 25, -10, base.Alpha(.76))
}

func (a *app) deepGlassContent(c *ui.Context, tr *spotify.Track, art *artwork, tint, accent ui.Color, w, h float32) {
	inset := min(54, w*.041)
	artW := min(425, w*.36)
	artSize := min(artW-86, h-314)
	high := c.Preferences().HighContrast
	ui.Row(c.Key("deep-glass-main")).Grow(1).MinHeight(0).Padding(12, inset, 18, inset).Gap(20).
		AlignItems(ui.Stretch).Children(func() {
		ui.Box(c.Key("deep-glass-art-stack")).Width(artW).MinHeight(0).Children(func() {
			if !high {
				// Glass slabs overlap only the art well: content is never
				// behind the decorative bevel or the reflected edge.
				deepGlassSheet(c, ui.Box(c.Key("glass-back")).Absolute().Top(12).Bottom(0).
					Start(34).End(0).PassThrough(), tint, 26, true)
				deepGlassSheet(c, ui.Box(c.Key("glass-mid")).Absolute().Top(6).Bottom(8).
					Start(16).End(16).PassThrough(), tint, 24, true)
			}
			front := ui.Column(c.Key("glass-front")).Absolute().Top(0).Bottom(18).Start(0).End(33).
				Padding(16).Gap(10)
			deepGlassSheet(c, front, tint, 22, true).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, iconDeepGlassMode).Size(15, 15).TextColor(accent)
					ui.Text(c, l10n.T("Deep Glass")).FontSize(12).FontWeight(700).TextColor(white.Alpha(.87)).SingleLine()
				})
				if !high {
					ui.Box(c).FillWidth().Height(1).
						Gradient(white.Alpha(.69), white.Alpha(.03), 90)
				}
				ui.Column(c).Grow(1).MinHeight(0).Center().Children(func() {
					a.npCover(c, tr, art, artSize)
				})
			})
		})
		readout := ui.Column(c.Key("deep-glass-readout")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).
			Padding(14, 17, 0, 17).Clip()
		deepGlassSheet(c, readout, tint, 22, false).Children(func() {
			label := l10n.T("Up next")
			if a.npPane == paneLyrics {
				label = lyricsName(tr)
			}
			ui.Row(c).Height(28).Gap(9).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(3, 12).Radius(1.5).Shrink(0).Background(accent)
				ui.Text(c, label).FontSize(12).FontWeight(740).TextColor(white.Alpha(.87))
			})
			ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Padding(3, 0, 0, 0).Children(func() {
				if a.npPane == paneLyrics {
					a.lyricsPane(c, tr, h)
				} else {
					a.queuePane(c)
				}
			})
		})
	})
	pod := ui.Column(c.Key("deep-glass-dock")).Shrink(0).Margin(0, inset, 17, inset).Padding(10, 0, 0, 0)
	deepGlassSheet(c, pod, tint, 17, false).Children(func() { a.playbackDeck(c, tr, art, tint, accent, true) })
}
