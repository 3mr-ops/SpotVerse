package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const deepGlassMode = "deep-glass"

var iconDeepGlassMode = strokeIcon(`<rect x="2.5" y="6" width="17" height="14" rx="3"/><path d="M7 6V5a2 2 0 0 1 2-2h10a3 3 0 0 1 3 3v9a2 2 0 0 1-2 2h-.5M6 9h6"/>`)

func (a *app) deepGlassActive(w, h float32) bool {
	return a.lyricsVisualizerMode() == deepGlassMode && w >= 865 && h >= 580 &&
		a.npPane != paneStage && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

// Use the active artwork's existing blurred companion. Nothing is sampled
// behind the window or re-blurred at UI size; no second cache lives here.
func deepGlassBackdrop(c *ui.Context, art *artwork, tint ui.Color) {
	base := ui.Hex("#07111D")
	if prefs := c.Preferences(); prefs.HighContrast || prefs.ReduceTransparency {
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(base).PassThrough()
		return
	}
	ui.Box(c.Key("deep-glass-backlight")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(base).PassThrough().Children(func() {
		if art != nil && art.backdrop != nil {
			ui.Image(c, art.backdrop).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).
				Opacity(.77).PassThrough()
		}
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 142, Stops: []ui.GradientStop{
				{Color: base.Mix(tint, .36).Alpha(.55), At: 0},
				{Color: tint.Mix(ui.Hex("#AFE5FB"), .16).Alpha(.17), At: .30},
				{Color: base.Mix(tint, .23).Alpha(.27), At: .63},
				{Color: base.Alpha(.90), At: 1},
			}})
	})
}

func (a *app) deepGlassSheet(c *ui.Context, e ui.Element, tint ui.Color, radius float32, role liquidRole) ui.Element {
	bed := ui.Hex("#112843").Mix(tint, .33)
	if prefs := c.Preferences(); !prefs.HighContrast && !prefs.ReduceTransparency && (role == liquidLens || role == liquidChrome) {
		e.Shadow(0, 9, 17, -8, ui.Hex("#020713").Alpha(.66))
	}
	return a.liquidSurface(e, bed, radius, role)
}

func (a *app) deepGlassContent(c *ui.Context, tr *spotify.Track, art *artwork, tint, accent ui.Color, w, h float32) {
	inset := min(54, w*.041)
	artW := min(425, w*.36)
	artSize := min(artW-86, h-314)
	prefs := c.Preferences()
	high := prefs.HighContrast || prefs.ReduceTransparency
	ui.Row(c.Key("deep-glass-main")).Grow(1).MinHeight(0).Padding(12, inset, 18, inset).Gap(20).
		AlignItems(ui.Stretch).Children(func() {
		ui.Box(c.Key("deep-glass-art-stack")).Width(artW).MinHeight(0).Children(func() {
			if !high {
				// Glass slabs overlap only the art well: content is never
				// behind the decorative bevel or the reflected edge.
				a.deepGlassSheet(c, ui.Box(c.Key("glass-back")).Absolute().Top(12).Bottom(0).
					Start(34).End(0).PassThrough(), tint, 26, liquidPlate)
				a.deepGlassSheet(c, ui.Box(c.Key("glass-mid")).Absolute().Top(6).Bottom(8).
					Start(16).End(16).PassThrough(), tint.Mix(white, .09), 24, liquidPlate)
			}
			front := ui.Column(c.Key("glass-front")).Absolute().Top(0).Bottom(18).Start(0).End(33).
				Padding(16).Gap(10)
			a.deepGlassSheet(c, front, tint, 22, liquidLens).Children(func() {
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
		a.deepGlassSheet(c, readout, tint, 22, liquidTile).Children(func() {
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
	a.deepGlassSheet(c, pod, tint, 19, liquidChrome).Children(func() { a.playbackDeck(c, tr, art, tint, accent, true) })
}
