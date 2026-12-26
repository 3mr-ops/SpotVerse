package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

const materialDockToggleWidth = 36

// This is an upper bound only. The footer still reserves equal safe wings
// for metadata and every visible utility before allocating the actual rail.
func materialMainDockTransportLimit(windowWidth float32) float32 {
	wide := min(1, max(0, (windowWidth-1060)/540))
	return 390 + 330*wide
}

func materialMainDockTransportGaps(centerWidth float32) (outer, core float32) {
	room := min(1, max(0, (centerWidth-300)/420))
	return 5 + 13*room, 5 + 7*room
}

func (a *app) materialPageDock(c *ui.Context, edge ui.Element) {
	edge.Background(a.pal.bg).Children(func() {
		panel := ui.Box(c.Key("material-page-dock")).Absolute().Start(7).End(7).Top(3).Bottom(5).PassThrough()
		a.materialContainer(c, panel, a.materialTone(materialContainerHigh), 26)
	})
}

func materialDockButton(c *ui.Context, label string, fill, ink ui.Color, width, height, radius float32) ui.Element {
	b := ui.ButtonBase(c).Size(width, height).Shrink(0).Center().Label(label).TextColor(ink).FocusRing(true)
	if b.Pressed() {
		fill = fill.Mix(ink, .19)
		if !c.Preferences().ReduceMotion {
			radius = min(radius, 8)
		}
	} else if b.Hovered() || b.FocusVisible() {
		fill = fill.Mix(ink, .09)
	}
	b.Background(fill).Radius(radius)
	if c.Preferences().HighContrast {
		b.Border(1, ink)
	}
	return b
}

func (a *app) materialDockToggle(c *ui.Context, icon *ui.SVG, label string, active bool) ui.Element {
	p := a.pal
	fill, ink := a.materialTone(materialControl), p.text
	if active {
		fill, ink = p.identity.selected, p.identity.onSelected
	}
	b := materialDockButton(c, label, fill, ink, materialDockToggleWidth, 32, 9).AccessSelected(active)
	b.Children(func() { identityIconAt(c, icon, 13) })
	return b
}

// Five independent targets sit around a dedicated center play control.
// The transport retains its physical ordering when the shell mirrors.
func (a *app) materialPageTransportCore(c *ui.Context, gap float32) {
	p, pl := a.pal, a.pl
	low := a.materialTone(materialContainerHigh)
	ui.Row(c.Key("material-transport-core")).Direction(ui.LeftToRight).Gap(gap).AlignItems(ui.Center).Children(func() {
		previous := materialDockButton(c.Key("prev"), l10n.T("Previous"), low, p.text, 33, 33, 16)
		previous.Children(func() { identityIcon(c, iconPrev).Size(16, 16) })
		if previous.Clicked() {
			pl.Prev()
		}
		play := materialDockButton(c.Key("play"), l10n.T("Play/Pause"), p.accent, p.onAccent, 41, 41, 20.5)
		play.Children(func() { playPause(c, play, pl.Playing(), 21) })
		if play.Clicked() {
			pl.TogglePlay()
		}
		next := materialDockButton(c.Key("next"), l10n.T("Next"), low, p.text, 33, 33, 16)
		next.Children(func() { identityIcon(c, iconNext).Size(16, 16) })
		if next.Clicked() {
			pl.Next()
		}
	})
}
