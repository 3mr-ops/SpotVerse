package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

const carbonGridHome = "broadcast-grid"

func (a *app) carbonChoice(c *ui.Context, label string, selected bool, mark ui.Color) bool {
	p := a.pal
	b := ui.ButtonBase(c).Row().AlignItems(ui.Center).Gap(8).MinHeight(34).Padding(3, 10).Radius(6).
		FocusRing(true).Label(label).Selected(selected)
	if selected {
		b.Background(p.identity.raised).Border(1, p.text)
	} else if b.Hovered() {
		b.Background(p.hover)
	}
	b.Children(func() {
		if mark.A != 0 {
			ui.Box(c).Size(10, 10).Radius(5).Background(mark).Border(1, p.muted).PassThrough()
		}
		ui.Text(c, label).FontSize(13).SingleLine().MinWidth(0).TextColor(p.text)
	})
	return b.Clicked()
}

func carbonTitle(c *ui.Context, label string, size float32, color ui.Color) ui.Element {
	e := metadataText(c, label).FontSize(size).FontWeight(700).TextColor(color).MinWidth(0).MaxLines(2)
	return carbonHeadlineTypeface(c, e, label)
}

func (a *app) carbonHome(c *ui.Context) {
	items := blackoutCollections(a.gridItems())
	if len(items) == 0 && !a.broadcastHomeActive() {
		return
	}
	w, _ := c.Size()
	width := max(1, w-a.sidebarSize()-2*pagePad)
	hero := 0
	resume, hasResume := a.homeResumeItem()
	if hasResume {
		for i := range items {
			if items[i].ID() == resume.ID() {
				hero = i
				break
			}
		}
	}
	a.homeTint = ui.Color{}
	var remaining [shortcutsMax]int
	rest := remaining[:0]
	for i := range items {
		if i != hero {
			rest = append(rest, i)
		}
	}
	resuming := hasResume && len(items) != 0 && resume.ID() == items[hero].ID()
	if a.broadcastHomeActive() {
		a.broadcastHome(c.Key("broadcast"), items, hero, rest, width, resuming)
		return
	}
	ui.Column(c.Key("carbon-shortcuts")).FillWidth().Gap(10).Margin(10, 0, 14, 0).Children(func() {
		a.blackoutFeature(c.Key("lead"), &items[hero], width, resuming)
		if len(rest) == 0 {
			return
		}
		ui.Text(c.Key("tonight"), l10n.T("More for you")).FontSize(12).TextColor(a.pal.muted)
		cols := min(len(rest), min(4, max(1, int(width/145))))
		a.blackoutCards(c.Key("blackout-cards"), items, rest, cols)
	})
}
