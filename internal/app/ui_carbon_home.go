package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const carbonGridHome = "broadcast-grid"

var carbonPresets = [...]struct {
	name   string
	colors themeColorSet
}{
	{"Black + red", themeColorSet{}},
	{"Ink + amber", themeColorSet{Primary: "#FFD184", Secondary: "#504027"}},
	{"Slate + ice", themeColorSet{Primary: "#A5DBFF", Secondary: "#2A4357"}},
	{"Plum + lilac", themeColorSet{Primary: "#E8C4FF", Secondary: "#4D3255"}},
}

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

func (a *app) carbonHomePicker(c *ui.Context) {
	ui.Row(c.Key("carbon-home-layouts")).Wrap().Gap(5).AlignItems(ui.Center).Children(func() {
		ui.Text(c, l10n.T("Home layout")).FontSize(12).TextColor(a.pal.muted).Margin(0, 7, 0, 0)
		for _, opt := range []struct{ id, name string }{{"", "Blackout"}, {carbonGridHome, "Broadcast Grid"}} {
			selected := (a.settings.CarbonHome == carbonGridHome) == (opt.id == carbonGridHome)
			if a.carbonChoice(c.Key(opt.id), l10n.T(opt.name), selected, ui.Color{}) && !selected {
				a.settings.CarbonHome = opt.id
				a.homeLayoutState().snap = true
				a.settings.save()
				c.DisableAnimations()
				a.redraw()
			}
		}
	})
}

func (a *app) carbonPalettePresets(c *ui.Context) {
	ui.Row(c.Key("carbon-color-presets")).FillWidth().Wrap().Gap(6).Children(func() {
		for i, opt := range carbonPresets {
			mark := ui.Hex(carbonAccentHex)
			if custom, ok := customThemeColor(opt.colors.Primary); ok {
				mark = custom
			}
			selected := opt.colors == a.settings.ThemeColors[carbonThemeID]
			if a.carbonChoice(c.Key(i), l10n.T(opt.name), selected, mark) && !selected {
				a.themeColorPicker.open = false
				a.setThemeColorSet(carbonThemeID, opt.colors)
			}
		}
	})
}

func carbonTitle(c *ui.Context, label string, size float32, color ui.Color) ui.Element {
	e := metadataText(c, label).FontSize(size).FontWeight(700).TextColor(color).MinWidth(0).MaxLines(2)
	return carbonHeadlineTypeface(c, e, label)
}

func (a *app) carbonHome(c *ui.Context) {
	items := a.gridItems()
	if len(items) == 0 {
		return
	}
	w, _ := c.Size()
	width := max(180, w-a.sidebarSize()-2*pagePad)
	hero := 0
	resume, ok := a.homeResumeItem()
	if ok {
		for i := range items {
			if items[i].ID() == resume.ID() {
				hero = i
				break
			}
		}
	}
	grid := a.settings.CarbonHome == carbonGridHome
	a.homeTint = ui.Color{}
	p := a.pal
	gap := float32(10)
	var remaining [shortcutsMax]int
	rest := remaining[:0]
	for i := range items {
		if i != hero {
			rest = append(rest, i)
		}
	}
	ui.Column(c.Key("carbon-shortcuts")).FillWidth().Gap(gap).Margin(10, 0, 14, 0).Children(func() {
		if grid {
			carbonTitle(c, l10n.T("Your shortcuts"), min(36, width*.09), p.text).Role(ui.RoleHeading).Level(2)
		}
		showFeature := func(featureWidth float32, compact bool) {
			if !grid {
				a.blackoutFeature(c.Key("lead"), &items[hero], featureWidth, ok && resume.ID() == items[hero].ID())
				return
			}
			a.carbonFeature(c.Key("lead"), &items[hero], featureWidth, grid, compact, ok && resume.ID() == items[hero].ID())
		}
		if grid && width >= 780 {
			fw := width * .42
			shown := min(4, len(rest))
			own := make([]int, 0, 1)
			for _, i := range rest {
				item := items[i]
				if item.List == nil {
					continue
				}
				for j := 0; j < min(16, len(a.mine)); j++ {
					if a.mine[j].ID == item.List.ID {
						own = append(own, i)
						break
					}
				}
				if len(own) > 0 {
					break
				}
			}
			ui.Row(c.Key("modules")).FillWidth().Gap(gap).AlignItems(ui.Stretch).Children(func() {
				showFeature(fw, false)
				if len(rest) > 0 {
					panel := ui.Column(c.Key("short-list")).Grow(1).Basis(0).MinWidth(0).Padding(12).Gap(4)
					a.carbonSheet(c, panel, p.identity.raised, 10).Children(func() {
						ui.Text(c, l10n.T("Your shortcuts")).FontSize(12).TextColor(p.muted)
						for _, i := range rest[:shown] {
							if len(own) > 0 && i == own[0] {
								continue
							}
							a.carbonHomeRow(c.Key(items[i].ID()), &items[i])
						}
					})
				}
				panel := ui.Column(c.Key("library-modules")).Width(min(205, width*.22)).Gap(gap)
				panel.Children(func() {
					a.carbonSheet(c, ui.Column(c.Key("library-count")).Grow(1).Padding(12).Gap(4), p.identity.selected, 10).Children(func() {
						ui.Text(c, l10n.T("Your library")).FontSize(12).TextColor(p.identity.onSelected)
						count := fmt.Sprint(len(a.mine))
						carbonDisplay(c, ui.Text(c, count).FontSize(34).TextColor(p.identity.onSelected), count, 42)
						ui.Text(c, l10n.T("Playlists")).FontSize(13).TextColor(p.identity.onSelected)
					})
					if len(own) > 0 {
						a.carbonSheet(c, ui.Column(c.Key("collection")).Grow(1).Padding(10).Gap(5), p.identity.raised, 10).Children(func() {
							ui.Text(c, l10n.T("From your library")).TextColor(p.muted).FontSize(12)
							a.carbonHomeRow(c.Key("open"), &items[own[0]])
						})
					}
				})
			})
			rest = rest[shown:]
			if len(own) > 0 {
				for j, i := range rest {
					if i == own[0] {
						rest = append(rest[:j], rest[j+1:]...)
						break
					}
				}
			}
		} else {
			showFeature(width, width < 545)
		}
		if len(rest) > 0 {
			cols := min(len(rest), max(1, int(width/145)))
			if !grid {
				cols = min(cols, 4)
			}
			if !grid && width >= 600 {
				ui.Text(c.Key("tonight"), l10n.T("More for you")).FontSize(12).TextColor(p.muted)
				ui.Grid(c.Key("blackout-cards")).FillWidth().Columns(cols).Gap(10).Children(func() {
					for _, i := range rest {
						a.blackoutCard(c.Key(items[i].ID()), &items[i])
					}
				})
				return
			}
			shelf := ui.Column(c.Key("shelf")).FillWidth().Gap(8).Padding(10)
			a.carbonSheet(c, shelf, p.identity.raised, 10).Children(func() {
				ui.Text(c, l10n.T("More for you")).FontSize(12).TextColor(p.muted)
				ui.Grid(c.Key("collections")).FillWidth().Columns(cols).Gap(8).Children(func() {
					for _, i := range rest {
						a.carbonHomeRow(c.Key(items[i].ID()), &items[i])
					}
				})
			})
		}
	})
}

func (a *app) carbonFeature(c *ui.Context, item *spotify.HomeItem, width float32, grid, compact, resume bool) {
	p := a.pal
	styleHeight := max(225, a.homeShortcutHeight()+155)
	if !grid && !compact {
		styleHeight = max(265, styleHeight)
	}
	name := itemName(item)
	caption := l10n.T("Featured collection")
	if resume {
		caption = l10n.T("Jump back in")
	}
	frame := ui.Box(c).Height(styleHeight).Radius(11).Background(p.sidebar).Clip()
	if grid && !compact {
		frame.Width(width).Shrink(0)
	} else {
		frame.FillWidth()
	}
	if c.Preferences().HighContrast {
		frame.Border(1, p.text)
	}
	frame.Children(func() {
		artW := width
		if !grid && !compact {
			artW = width * .56
		}
		// Real art, cropped in the hero only. An opaque caption means its
		// contrast never depends on album pixels or compositor effects.
		ui.Box(c.Key("cover-frame")).Absolute().End(0).Top(0).Bottom(0).Width(artW).PassThrough().Children(func() { a.itemArt(c.Key("cover"), item, 480, 0) })
		veil := ui.Color{}
		if grid || compact {
			veil = p.bg.Alpha(.32)
		} else if !c.Preferences().HighContrast && !c.Preferences().ReduceTransparency {
			// Shade only the seam, not the whole cover; the underlying asset is unchanged.
			angle := float32(90)
			if c.Direction() == ui.RightToLeft {
				angle = 270
			}
			ui.Box(c.Key("seam")).Absolute().End(artW - min(118, artW)).Top(0).Bottom(0).Width(min(118, artW)).
				PassThrough().LinearGradient(ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
				{Color: p.sidebar, At: 0}, {Color: ui.Transparent, At: 1},
			}})
		}
		if veil.A != 0 {
			ui.Box(c.Key("shade")).Absolute().Top(0).Bottom(0).Start(0).End(0).Background(veil).PassThrough()
		}
		copyW := max(130, width-26)
		if !grid && !compact {
			copyW = width * .47
		}
		panel := ui.Column(c.Key("caption")).Absolute().Start(12).Bottom(12).Width(copyW).
			Background(p.bg).Radius(7).Padding(11, 14).Gap(7)
		panel.Children(func() {
			ui.Text(c, caption).FontSize(12).TextColor(p.muted)
			heading := name
			if !grid {
				heading = l10n.T("Your shortcuts")
			}
			carbonTitle(c, heading, min(46, max(22, copyW*.11)), p.text).Role(ui.RoleHeading).Level(2)
			if !grid {
				metadataText(c, name).FontSize(17).SingleLine().MinWidth(0).TextColor(p.text)
			}
			ui.Row(c.Key("actions")).Wrap().Gap(6).Children(func() {
				if a.carbonChoice(c.Key("open"), name, false, ui.Color{}) {
					a.openItem(item)
				}
				if !a.homeCollectionPlaying(item) && a.carbonChoice(c.Key("play"), l10n.T("Play"), false, p.accent) {
					a.playItem(item)
				}
			})
		})
	})
}

func (a *app) carbonHomeRow(c *ui.Context, item *spotify.HomeItem) {
	p := a.pal
	name := itemName(item)
	b := ui.ButtonBase(c).Row().FillWidth().MinWidth(0).Height(44).Gap(7).AlignItems(ui.Center).
		Radius(5).Padding(4, 5).FocusRing(true).Label(name).Tooltip(name)
	if b.Hovered() || b.FocusVisible() {
		b.Background(p.hover)
	}
	b.Children(func() {
		tile := ui.Box(c.Key("album-box")).Size(34, 34).Shrink(0)
		tile.Children(func() { a.itemArt(c.Key("art"), item, 120, 4) })
		metadataText(c, name).Grow(1).MinWidth(0).SingleLine().FontSize(13).FontWeight(650).TextColor(p.text)
	})
	if b.Clicked() {
		a.openItem(item)
	}
}
