package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func (a *app) materialPageDock(c *ui.Context, edge ui.Element) {
	edge.Background(a.pal.bg).Children(func() {
		panel := ui.Box(c.Key("material-page-dock")).Absolute().Start(7).End(7).Top(3).Bottom(5).PassThrough()
		a.materialContainer(c, panel, a.materialTone(materialContainerHigh), 26)
	})
}

// Button shapes are connected by their inner corners without making them
// one hit area. Native buttons retain individual labels, focus, and actions.
func materialDockButton(c *ui.Context, label string, fill, ink ui.Color, width, height, start, end float32) ui.Element {
	b := ui.ButtonBase(c).Size(width, height).Shrink(0).Center().Label(label).TextColor(ink).FocusRing(true)
	if b.Pressed() {
		fill = fill.Mix(ink, .19)
		if !c.Preferences().ReduceMotion {
			start, end = 8, 8
		}
	} else if b.Hovered() || b.FocusVisible() {
		fill = fill.Mix(ink, .09)
	}
	b.Background(fill).Radius(start, end, end, start)
	if c.Preferences().HighContrast {
		b.Border(1, ink)
	}
	return b
}

func (a *app) materialPageTransportCore(c *ui.Context) {
	p, pl := a.pal, a.pl
	low := a.materialTone(materialControl)
	ui.Row(c.Key("material-transport-core")).Direction(ui.LeftToRight).Gap(2).AlignItems(ui.Center).Children(func() {
		previous := materialDockButton(c.Key("prev"), l10n.T("Previous"), low, p.text, 36, 34, 17, 7)
		previous.Children(func() { identityIcon(c, iconPrev).Size(16, 16) })
		if previous.Clicked() {
			pl.Prev()
		}
		play := materialDockButton(c.Key("play"), l10n.T("Play/Pause"), p.accent, p.onAccent, 53, 38, 12, 12)
		play.Children(func() { playPause(c, play, pl.Playing(), 21) })
		if play.Clicked() {
			pl.TogglePlay()
		}
		next := materialDockButton(c.Key("next"), l10n.T("Next"), low, p.text, 36, 34, 7, 17)
		next.Children(func() { identityIcon(c, iconNext).Size(16, 16) })
		if next.Clicked() {
			pl.Next()
		}
	})
}
