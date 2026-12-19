package app

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Midnight treats Home like a compact desk: the library and playback
// history are on the same row where both panes fit, not two stacked feeds.
func (a *app) midnightDesk(c *ui.Context) {
	items := a.gridItems()
	hasRecent := slices.ContainsFunc(a.played, func(tr spotify.Track) bool { return !tr.Episode })
	if len(items) == 0 && !hasRecent {
		return
	}
	p := a.pal
	width, _ := c.Size()
	available := max(1, width-a.sidebarSize()-2*pagePad)
	wide := available >= 840 && len(items) != 0 && hasRecent
	ui.Column(c).FillWidth().Gap(11).Margin(0, 0, 8, 0).Children(func() {
		ui.Row(c.Key("desk-heading")).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, l10n.T("Listening desk")).FontSize(30).FontWeight(760).TextColor(p.text).MaxLines(2)
			ui.Box(c).Grow(1).Height(1).Background(p.hairline)
		})
		var board ui.Element
		paneWidth := available
		if wide {
			board = ui.Row(c.Key("desk-panes-wide")).FillWidth().Gap(12).AlignItems(ui.Stretch)
			paneWidth = (available - 12) / 2
		} else {
			board = ui.Column(c.Key("desk-panes")).FillWidth().Gap(10)
		}
		board.Children(func() {
			panel := func(key string, content func()) {
				col := ui.Column(c.Key(key)).MinWidth(0).Padding(12).Gap(8).
					Radius(10).Background(p.bg.Mix(p.sidebar, .65)).Border(1, p.hairline)
				if wide {
					col.Grow(1).Basis(0)
				} else {
					col.FillWidth()
				}
				col.Children(content)
			}
			if len(items) != 0 {
				panel("desk-library", func() {
					ui.Text(c, l10n.T("Your shortcuts")).TextColor(p.accent.Mix(p.text, .22)).FontWeight(700).FontSize(14)
					cols := 1
					if paneWidth >= 350 {
						cols = 2
					}
					if !wide && paneWidth >= 760 {
						cols = 4
					}
					a.shortcutGridItems(c.Key("desk-shortcuts"), items, cols)
				})
			}
			if hasRecent {
				panel("desk-history", func() { a.homeRecentTracksIn(c.Key("desk-recent"), paneWidth-24) })
			}
		})
	})
}
