package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Carbon draws this single user-ordered Home block. A saved reorder or hide
// applies before this code, and every item comes from the same shortcut list.
func (a *app) carbonHome(c *ui.Context) {
	items := a.gridItems()
	if len(items) == 0 {
		return
	}
	w, _ := c.Size()
	available := w - a.sidebarSize() - 2*pagePad
	cols := 2
	switch {
	case available >= 800:
		cols = 4
	case available >= 530:
		cols = 3
	case available < 280:
		cols = 1
	}
	height := a.homeShortcutHeight()
	resume, hasResume := a.homeResumeItem()
	a.homeTint = ui.Color{}
	ui.Column(c.Key("carbon-shortcuts")).FillWidth().Gap(8).Margin(0, 0, 14, 0).Children(func() {
		a.carbonHeading(c, l10n.T("Your shortcuts"), 26)
		ui.Grid(c.Key("carbon-grid")).FillWidth().Columns(cols).Gap(5).Children(func() {
			for i := range items {
				item := &items[i]
				a.carbonShortcut(c.Key(item.ID()), item, height, i == 0, hasResume && item.ID() == resume.ID())
			}
		})
		a.shortcutResizer(c, (len(items)+cols-1)/cols)
	})
}

func (a *app) carbonShortcut(c *ui.Context, item *spotify.HomeItem, height float32, first, resume bool) {
	p := a.pal
	name := itemName(item)
	playing := a.homeCollectionPlaying(item)
	label := name
	if resume && !playing {
		label = l10n.T("Jump back in") + " · " + name
	}
	width := max(30, height-12)
	fill, ink := p.identity.raised, p.text
	if first {
		fill, ink = p.identity.selected, p.identity.onSelected
	}
	// Use the caller's item key; a second Key here would replace the
	// identity shared with the existing ordered shortcut list.
	tile := ui.Box(c).Height(height + 38).MinWidth(0)
	a.carbonSheet(c, tile, fill, 17).Children(func() {
		b := ui.ButtonBase(c.Key("open")).Column().Fill().Padding(8, 10).Gap(4).FocusRing(true).
			AlignItems(ui.Start).Radius(16).Label(label).Tooltip(label)
		if b.Pressed() {
			b.Background(ink.Alpha(.12))
		} else if b.Hovered() || b.FocusVisible() {
			b.Background(ink.Alpha(.06))
		}
		b.Children(func() {
			ui.Box(c).Size(width, width).Radius(width / 2).Shrink(0).Children(func() {
				tint := a.itemArt(c, item, 120, width/2)
				if first || b.Hovered() {
					a.homeTint = tint
				}
			})
			metadataText(c, name).FillWidth().FontSize(14.5).FontWeight(700).SingleLine().MinWidth(0).TextColor(ink)
			if resume && !playing {
				ui.Text(c, l10n.T("Jump back in")).FontSize(10).FontWeight(600).TextColor(ink.Alpha(.86)).SingleLine()
			}
		})
		if b.Clicked() {
			a.openItem(item)
		}
		// The separate Play stays accessible when the pointer leaves the
		// tile; no nested button, so keyboard actions cannot open instead.
		if !playing && !resume && height >= 44 {
			play := ui.ButtonBase(c.Key("play")).Absolute().End(8).Top(8).Size(32, 32).Center().
				Radius(16).Background(ink.Alpha(.12)).TextColor(ink).Label(l10n.T("Play")).Tooltip(l10n.T("Play")).FocusRing(true)
			if c.Preferences().HighContrast {
				play.Border(1, ink)
			}
			play.Children(func() { identityIcon(c, iconPlay).Size(13, 13) })
			if play.Clicked() {
				a.playItem(item)
			}
		}
	})
}
