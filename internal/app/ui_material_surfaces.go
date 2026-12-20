package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type materialSurfaceRole uint8

const (
	materialRail materialSurfaceRole = iota
	materialContainerLow
	materialContainerHigh
	materialControl
)

// These are the light/dark theme's surface levels, not additional palette
// settings. They inherit the active theme's two colors without changing the
// separate Material visualizer or introducing a blur or any idle painting.
func (a *app) materialTone(role materialSurfaceRole) ui.Color {
	p := a.pal
	if p.identity == nil {
		return p.sidebar
	}
	switch role {
	case materialRail:
		return p.bg.Mix(p.sidebar, .68)
	case materialContainerLow:
		return p.sidebar
	case materialContainerHigh:
		return p.identity.raised.Mix(p.accent, .075)
	default:
		return p.identity.raised.Mix(p.accent, .14)
	}
}

// Use tonality and gesture to separate levels. An explicit outline remains
// in high contrast, where color differences alone aren't enough.
func (a *app) materialContainer(c *ui.Context, e ui.Element, fill ui.Color, radius float32) ui.Element {
	if c.Preferences().HighContrast {
		return e.Background(a.pal.bg).Radius(radius).Border(1, a.pal.text)
	}
	return e.Background(fill).Radius(radius)
}

func (a *app) materialDestination(c *ui.Context, b ui.Element, selected, wide bool) {
	if wide {
		b.Height(38).PaddingX(8).Gap(5)
	} else if a.settings.SidebarCollapsed {
		b.Height(37).Radius(18)
	} else {
		b.Height(37).PaddingX(12).Radius(19)
	}
	if selected {
		b.Current(ui.CurrentPage)
	}
	// A pressed tab squares slightly without shifting anything around it.
	if b.Pressed() && !c.Preferences().ReduceMotion {
		b.Radius(12)
	}
	if selected && c.Preferences().HighContrast && a.pal.identity != nil {
		b.Border(1, a.pal.identity.onSelected)
	}
}

func (a *app) materialDialogPanel(c *ui.Context, panel ui.Element) {
	if !a.materialTheme() || a.pal.identity == nil {
		return
	}
	w, _ := c.Size()
	a.materialContainer(c, panel, a.materialTone(materialContainerHigh), 30).
		Direction(c.Direction()).MaxWidth(max(120, w-28)).Padding(23)
}

func (a *app) materialSettingsStack(c *ui.Context) bool {
	w, _ := c.Size()
	return a.materialTheme() && w-a.sidebarSize()-2*pagePad < 690
}

func (a *app) materialSettingsNav(c *ui.Context, e ui.Element) {
	a.materialContainer(c, e, a.materialTone(materialContainerLow), 26).
		AlignSelf(ui.Start).Padding(10)
}

func (a *app) materialSettingsTab(c *ui.Context, b ui.Element, selected bool, fill ui.Color) {
	p := a.pal
	b.Background(fill)
	if b.Pressed() && !c.Preferences().ReduceMotion {
		b.Radius(11)
	}
	if selected && c.Preferences().HighContrast {
		b.Border(1, p.identity.onSelected)
	}
}

func (a *app) materialSettingsSheet(c *ui.Context, e ui.Element) {
	a.materialContainer(c, e, a.materialTone(materialContainerHigh), 24).Clip()
}

// The lead and the grid consume the exact same shortcut list in its
// established order, with the same cover tier and one existing size grip.
// The layout neither defines the order of Home sections nor adds one.
func (a *app) materialHomeStart(c *ui.Context) {
	items := a.gridItems()
	if len(items) == 0 {
		return
	}
	p := a.pal
	if p.identity == nil {
		a.shortcutGridItems(c, items, a.shortcutColumns(c))
		return
	}
	w, _ := c.Size()
	available := w - a.sidebarSize() - 2*pagePad
	pane := ui.Column(c.Key("material-home-start")).FillWidth().Padding(15, 17, 4, 17).Gap(12).Margin(0, 0, 14, 0)
	a.materialContainer(c, pane, a.materialTone(materialContainerLow), 29).Children(func() {
		ui.Text(c, l10n.T("Your shortcuts")).FontSize(24).FontWeight(750).TextColor(p.text).
			MinWidth(0).Role(ui.RoleHeading).Level(2)
		if available < 770 || len(items) < 4 {
			a.shortcutGridItems(c, items, a.shortcutColumns(c))
			return
		}
		const columns, gap = 2, 8
		rest := items[1:]
		rows := (len(rest) + columns - 1) / columns
		height := a.homeShortcutHeight()
		resume, hasResume := a.homeResumeItem()
		resuming := func(i *spotify.HomeItem) bool { return hasResume && i.ID() == resume.ID() }
		ui.Row(c.Key("material-shortcut-composition")).FillWidth().Gap(11).AlignItems(ui.Stretch).Children(func() {
			a.materialLeadShortcut(c.Key(items[0].ID()), &items[0], min(343, available*.34),
				height*float32(rows)+gap*float32(rows-1), resuming(&items[0]))
			ui.Grid(c.Key("material-shortcut-grid")).Grow(1).Basis(0).MinWidth(0).Columns(columns).Gap(gap).Children(func() {
				for i := range rest {
					a.homeShortcutTile(c.Key(rest[i].ID()), &rest[i], height, resuming(&rest[i]))
				}
			})
		})
		a.shortcutResizer(c, rows)
	})
}

// Use precisely the thumbnail tier the same item used in the original
// shortcut grid; mounting a larger shape does not request another image.
func (a *app) materialShortcutArt(c *ui.Context, item *spotify.HomeItem, size float32) {
	const radius = 17
	well := ui.Box(c).Size(size, size).Shrink(0).Radius(radius).Background(a.pal.hover)
	well.Children(func() {
		if item.List != nil && item.List.Liked() {
			likedArt(c, radius, size*.34)
			a.homeTint = ui.Hex("#5038A0")
			return
		}
		if a.art == nil {
			return
		}
		source := itemCover(item)
		if source == "" {
			return
		}
		art := a.art.getCover(source, artPixels(max(30, a.homeShortcutHeight()-12), c.PixelScale()), false)
		bmp := bitmap(art)
		in := artIn(well, bmp)
		artImage(c, bmp, radius, in)
		if art != nil && !art.failed {
			a.homeTint = art.tint
		}
	})
}

func (a *app) materialLeadShortcut(c *ui.Context, item *spotify.HomeItem, width, height float32, resume bool) {
	p := a.pal
	playing := a.homeCollectionPlaying(item)
	name := itemName(item)
	label := name
	if resume && !playing {
		label = l10n.T("Jump back in") + " · " + name
	}
	card := ui.Row(c.Key("material-shortcut-lead")).Width(width).MinHeight(height).Shrink(0).
		Padding(11).Gap(5).AlignItems(ui.Center)
	fill := a.materialTone(materialControl)
	if playing || resume {
		fill = p.identity.selected
	}
	a.materialContainer(c, card, fill, 23).Children(func() {
		ink := p.text
		if (playing || resume) && !c.Preferences().HighContrast {
			ink = p.identity.onSelected
		}
		b := ui.ButtonBase(c.Key("open")).Label(label).Grow(1).Basis(0).MinWidth(0).AlignSelf(ui.Stretch).
			AlignItems(ui.Center).Gap(12).Padding(5).Radius(16).FocusRing(true)
		if b.Hovered() || b.FocusVisible() {
			b.Background(p.hover)
		}
		cover := min(112, max(64, min(height-36, width*.30)))
		b.Children(func() {
			a.materialShortcutArt(c.Key("lead-art"), item, cover)
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				titleSize := float32(22)
				if width < 285 {
					titleSize = 19
				}
				metadataText(c, name).TextColor(ink).FontSize(titleSize).FontWeight(750).MaxLines(2).MinWidth(0)
				detail := ""
				if playing {
					detail = l10n.T("Now Playing")
				} else if resume {
					detail = l10n.T("Jump back in")
				}
				if detail != "" {
					ui.Text(c, detail).TextColor(ink).FontSize(11).FontWeight(550).MaxLines(2).MinWidth(0)
				}
			})
		})
		if b.Clicked() {
			a.openItem(item)
		}
		if !playing && !resume {
			play := materialDockButton(c.Key("play-shortcut"), l10n.T("Play"), p.accent, p.onAccent, 34, 34, 15, 15).
				Tooltip(l10n.T("Play"))
			play.Children(func() { identityIcon(c, iconPlay).Size(16, 16) })
			if play.Clicked() {
				a.playItem(item)
			}
		}
	})
}
