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
		b.Height(32).PaddingX(12).Radius(16)
	} else if a.settings.SidebarCollapsed {
		b.Height(37).Radius(18)
	} else {
		b.Height(37).PaddingX(12).Radius(19)
	}
	if selected {
		b.Current(ui.CurrentPage)
	}
	// A pressed destination squares slightly without shifting anything around it.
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

// The lead and grid share the same collection list. One explicit Library
// open may lead it without changing the order of the other shortcuts,
// the existing cover tier, size grip, or Home section positions.
func (a *app) materialHomeStart(c *ui.Context) {
	items, leadID := a.materialHomeShortcutItems()
	if len(items) == 0 {
		return
	}
	p := a.pal
	if p.identity == nil {
		a.shortcutGridWithLead(c, items, a.shortcutColumns(c), leadID)
		return
	}
	w, _ := c.Size()
	stack := a.materialCompanion.width > 0
	available := w - a.sidebarSize() - a.materialCompanion.width - 2*pagePad
	pane := ui.Column(c.Key("material-home-start")).FillWidth().Padding(15, 17, 4, 17).Gap(12).Margin(0, 0, 14, 0)
	a.materialContainer(c, pane, a.materialTone(materialContainerLow), 29).Children(func() {
		ui.Text(c, l10n.T("Your shortcuts")).FontSize(24).FontWeight(750).TextColor(p.text).
			MinWidth(0).Role(ui.RoleHeading).Level(2)
		if (!stack && available < 770) || len(items) < 4 {
			a.shortcutGridWithLead(c, items, a.shortcutColumns(c), leadID)
			return
		}
		const columns, gap = 2, 8
		rest := items[1:]
		rows := (len(rest) + columns - 1) / columns
		height := a.homeShortcutHeight()
		resuming := func(i *spotify.HomeItem) bool { return i.ID() == leadID }
		pair := ui.Row(c.Key("material-shortcut-composition")).FillWidth().Gap(11).AlignItems(ui.Stretch)
		leadW, leadH := min(343, available*.34), height*float32(rows)+gap*float32(rows-1)
		if stack {
			pair.Column()
			// The same collections, but the banner needs room for its
			// caption, not the height of the rows it used to sit beside.
			leadW, leadH = max(100, available-34), min(108, max(92, height+36))
		}
		pair.Children(func() {
			a.materialLeadShortcut(c.Key(items[0].ID()), &items[0], leadW, leadH, resuming(&items[0]), stack)
			grid := ui.Grid(c.Key("material-shortcut-grid")).MinWidth(0).Columns(columns).Gap(gap)
			if stack {
				grid.FillWidth()
			} else {
				grid.Grow(1).Basis(0)
			}
			grid.Children(func() {
				for i := range rest {
					span := 1
					if stack && i == len(rest)-1 && len(rest)%columns != 0 {
						span = columns // fill the last row with the real shortcut, not a filler
					}
					a.homeShortcutTileSpan(c.Key(rest[i].ID()), &rest[i], height, resuming(&rest[i]), span)
				}
			})
		})
		a.shortcutResizer(c, rows)
	})
}

// Use precisely the old foreground thumbnail tier, even when it also
// washes the featured card. There is no second fetch, decode, or art cache.
func (a *app) materialShortcutCover(c *ui.Context, item *spotify.HomeItem) *artwork {
	if a.art == nil || item.List != nil && item.List.Liked() {
		return nil
	}
	source := itemCover(item)
	if source == "" {
		return nil
	}
	pixels := artPixels(max(30, a.homeShortcutHeight()-12), c.PixelScale())
	if a.homeLayout.preview || a.materialCompanion.cacheOnly {
		return a.homePreviewCover(source, pixels)
	}
	return a.art.getCover(source, pixels, false)
}

func (a *app) materialShortcutThumbnail(c *ui.Context, item *spotify.HomeItem, size float32, art *artwork, intact bool) ui.Element {
	const radius = 17
	well := ui.Box(c).Size(size, size).Shrink(0).Radius(radius).Background(a.pal.hover)
	well.Children(func() {
		if item.List != nil && item.List.Liked() {
			likedArt(c, radius, size*.34)
			a.homeTint = ui.Hex("#5038A0")
			return
		}
		bmp := bitmap(art)
		in := artIn(well, bmp)
		if intact && bmp != nil && in > 0 {
			img := ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Contain)
			if in < 1 {
				img.Opacity(in)
			}
		} else {
			artImage(c, bmp, radius, in)
		}
		if art != nil && !art.failed {
			a.homeTint = art.tint
		}
	})
	return well
}

// The featured shortcut is an ordinary collection link. Its intact cover
// and caption sit in the same art-led surface in both arrangements.
func (a *app) materialResumeShortcut(c *ui.Context, item *spotify.HomeItem, width, height float32, banner bool) {
	const radius = 23
	p := a.pal
	name := itemName(item)
	resume := l10n.T("Jump back in")
	art := a.materialShortcutCover(c, item)
	prefs := c.Preferences()
	washed := bitmap(art) != nil && (art.pal != nil || art.tint.A != 0) && !prefs.HighContrast && !prefs.ReduceTransparency
	cover := min(92, max(58, min(height-35, width*.29)))
	justify, padTop, padBottom := ui.End, float32(14), float32(15)
	if banner {
		justify, padTop, padBottom = ui.Center, 12, 12
		cover = min(72, height-padTop-padBottom)
	}
	ink, secondary, bed := p.identity.onSelected, p.identity.onSelected, p.identity.selected
	var tones coverPalette
	if washed {
		tones = tintPalette(art.tint)
		if art.pal != nil {
			tones = *art.pal
		}
		bed, ink, secondary = ui.Hex("#111111").Mix(tones.c3, .15), white, white.Alpha(.86)
	} else if prefs.HighContrast {
		ink, secondary = p.text, p.text
	}
	b := ui.ButtonBase(c.Key("open")).Column().Width(width).MinHeight(height).Shrink(0).
		Padding(padTop, 16, padBottom, 16).AlignItems(ui.Stretch).Justify(justify).FocusRing(true).
		Label(resume + " · " + name)
	highlight := b.Hovered() || b.FocusVisible() || b.Pressed()
	if highlight && !washed && !prefs.HighContrast {
		bed = bed.Mix(ink, .07)
	}
	clicked, handled := !a.homeLayout.preview && b.Clicked(), false
	a.materialContainer(c, b, bed, radius).Children(func() {
		if washed {
			materialResumeWash(c, tones, bed, radius, width, max(.10, 1-(cover+34)/height), highlight, banner)
		}
		ui.Row(c.Key("resume-caption")).FillWidth().AlignItems(ui.Center).Gap(12).ZIndex(1).Children(func() {
			origin := a.materialShortcutThumbnail(c.Key("resume-art"), item, cover, art, true)
			if bitmap(art) != nil || item.List != nil && item.List.Liked() {
				handled = a.collectionOpenFromArtwork(c, item.List, origin, 0, clicked, art, true, false, cover*.34)
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				titleSize := float32(22)
				if width < 285 {
					titleSize = 19
				}
				metadataText(c, name).TextColor(ink).FontSize(titleSize).FontWeight(750).MaxLines(2).MinWidth(0)
				ui.Text(c, resume).TextColor(secondary).FontSize(12).FontWeight(600).MaxLines(2).MinWidth(0)
			})
		})
	})
	if clicked && !handled {
		a.openItem(item)
	}
}

// Paint with existing decoded cover colors, never with the artwork's
// pixels. The front cover is the only image and remains unsullied.
func materialResumeWash(c *ui.Context, tones coverPalette, bed ui.Color, radius, width, caption float32, highlight, banner bool) {
	light := float32(.74)
	if highlight {
		light = .82
	}
	x, y := float32(.22), float32(.82)
	if c.Direction() == ui.RightToLeft {
		x, y = 1-x, 1-y
	}
	lightAt := func(key string, center, size float32, tone ui.Color) {
		ui.Box(c.Key(key)).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(radius).
			PassThrough().AccessHidden(true).
			RadialGradient(ui.RadialGradient{Center: ui.Point{X: center, Y: .13}, Radius: width * size,
				Stops: []ui.GradientStop{
					{Color: tone.Alpha(light), At: 0},
					{Color: tone.Alpha(.34), At: .46},
					{Color: tone.Alpha(0), At: 1},
				}})
	}
	lightAt("resume-secondary", y, .64, tones.c2)
	lightAt("resume-primary", x, .67, tones.c1)
	var stops []ui.GradientStop
	if banner {
		// Keep the centered caption on a dark band without hiding either
		// of the existing cover colors along the edges of the banner.
		stops = []ui.GradientStop{
			{Color: bed.Alpha(.12), At: 0},
			{Color: bed.Alpha(.82), At: .28},
			{Color: bed.Alpha(.87), At: .72},
			{Color: bed.Alpha(.37), At: 1},
		}
	} else {
		stops = []ui.GradientStop{
			{Color: bed.Alpha(0), At: 0},
			{Color: bed.Alpha(.16), At: caption * .54},
			{Color: bed.Alpha(.89), At: caption},
			{Color: bed.Alpha(.98), At: 1},
		}
	}
	ui.Box(c.Key("resume-scrim")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(radius).
		PassThrough().AccessHidden(true).LinearGradient(ui.LinearGradient{Angle: 180, Stops: stops})
}

func (a *app) materialLeadShortcut(c *ui.Context, item *spotify.HomeItem, width, height float32, resume, banner bool) {
	p := a.pal
	playing := a.homeCollectionPlaying(item)
	name := itemName(item)
	if resume && !playing {
		a.materialResumeShortcut(c, item, width, height, banner)
		return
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
		b := ui.ButtonBase(c.Key("open")).Label(name).Grow(1).Basis(0).MinWidth(0).AlignSelf(ui.Stretch).
			AlignItems(ui.Center).Gap(12).Padding(5).Radius(16).FocusRing(true)
		if b.Hovered() || b.FocusVisible() {
			b.Background(p.hover)
		}
		cover := min(112, max(64, min(height-36, width*.30)))
		clicked, handled := b.Clicked(), false
		b.Children(func() {
			art := a.materialShortcutCover(c, item)
			origin := a.materialShortcutThumbnail(c.Key("lead-art"), item, cover, art, false)
			if bitmap(art) != nil || item.List != nil && item.List.Liked() {
				handled = a.collectionOpenFromArtwork(c, item.List, origin, 17, clicked, art, false, false, cover*.34)
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				titleSize := float32(22)
				if width < 285 {
					titleSize = 19
				}
				metadataText(c, name).TextColor(ink).FontSize(titleSize).FontWeight(750).MaxLines(2).MinWidth(0)
				detail := ""
				if playing {
					detail = l10n.T("Now Playing")
				}
				if detail != "" {
					ui.Text(c, detail).TextColor(ink).FontSize(11).FontWeight(550).MaxLines(2).MinWidth(0)
				}
			})
		})
		if clicked && !handled {
			a.openItem(item)
		}
		if !playing && !resume {
			play := materialDockButton(c.Key("play-shortcut"), l10n.T("Play"), p.accent, p.onAccent, 34, 34, 15).
				Tooltip(l10n.T("Play"))
			play.Children(func() { identityIcon(c, iconPlay).Size(16, 16) })
			if play.Clicked() {
				a.playItem(item)
			}
		}
	})
}
