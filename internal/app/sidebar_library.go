package app

import (
	"cmp"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type libraryView string

const (
	libraryText   libraryView = "text"
	libraryList   libraryView = "list"
	libraryCovers libraryView = "covers"
	libraryGrid   libraryView = "grid"
)

var libraryViews = []struct {
	mode  libraryView
	title string
	icon  *ui.SVG
}{
	{libraryText, "Compact list", iconLyrics},
	{libraryList, "Default list", iconQueue},
	{libraryCovers, "Compact grid", iconCoverMode},
	{libraryGrid, "Default grid", iconBrowse},
}

func (a *app) libraryView() libraryView {
	for _, view := range libraryViews {
		if string(view.mode) == a.settings.SidebarLibraryView {
			return view.mode
		}
	}
	if a.settings.MyPlaylistGrid {
		return libraryGrid
	}
	return libraryList
}

func (v libraryView) grid() bool { return v == libraryGrid || v == libraryCovers }

func (a *app) libraryViewButton(c *ui.Context) {
	b := iconButton(c, iconBrowse, 15, a.pal.muted, l10n.T("Library layout"))
	b.Menu(func(m *ui.Menu) {
		current := a.libraryView()
		for _, view := range libraryViews {
			if m.Item(l10n.T(view.title)).Icon(a.menuIcon(view.icon)).Radio(current == view.mode).Chosen() {
				a.settings.SidebarLibraryView = string(view.mode)
				a.changed()
			}
		}
	})
}

func playlistSidebarNote(pl *spotify.Playlist) string {
	switch {
	case strings.HasPrefix(pl.ID, "spotify:album:"):
		kind := l10n.T("Album")
		if len(pl.Artists) > 0 && pl.Artists[0].Name != "" {
			return kind + " · " + pl.Artists[0].Name
		}
		return kind
	case strings.HasPrefix(pl.ID, "spotify:show:"):
		return l10n.T("Podcasts")
	}
	kind := l10n.T("Playlist")
	if pl.Creator.Nickname != "" {
		return kind + " · " + pl.Creator.Nickname
	}
	return kind
}

func (a *app) sidebarLibraryItem(c *ui.Context, key, name, note string, selected bool, art func(c *ui.Context), artBounds ...*ui.Element) ui.Element {
	mode := a.libraryView()
	collapsed := (a.settings.SidebarCollapsed && !a.materialShell())
	grid := mode.grid()
	b := ui.ButtonBase(c.Key(key)).Radius(9).FocusRing(false).Label(name)
	switch {
	case collapsed:
		b.Height(34).Center().FocusRing(true).Tooltip(name)
	case grid:
		b.Column().Padding(5).Gap(5).AlignItems(ui.Stretch)
	case mode == libraryText:
		b.Height(30).PaddingX(8).Gap(5).AlignItems(ui.Center)
	default:
		b.Height(54).PaddingX(6).Gap(9).AlignItems(ui.Center)
	}
	if a.pal.identity != nil && a.pal.identity.instrument {
		b.Radius(4).Border(1, a.pal.hairline).FocusRing(true)
	}
	if mode == libraryCovers {
		b.Tooltip(name)
	}
	p := a.pal
	noteColor := p.muted
	if a.materialTheme() && p.identity != nil {
		m := p.identity
		ink := p.text
		fill := a.materialTone(materialContainerLow)
		if selected {
			fill, ink, noteColor = m.selected, m.onSelected, m.onSelected
			b.Current(ui.CurrentPage)
		} else if b.Hovered() || b.FocusVisible() {
			fill = a.materialTone(materialContainerHigh)
		}
		b.Radius(14).Background(fill).TextColor(ink).FocusRing(true)
		if c.Preferences().HighContrast {
			b.Border(1, ink)
		}
		if !grid && !collapsed && mode != libraryText {
			b.PaddingX(8)
		}
	} else if a.carbonActive() {
		ink := p.text
		fill := p.identity.raised
		if selected {
			fill, ink, noteColor = p.identity.selected, p.identity.onSelected, p.identity.onSelected
			b.Current(ui.CurrentPage)
		} else if b.Hovered() || b.FocusVisible() {
			fill = fill.Mix(ink, .09)
		}
		a.carbonSheet(c, b, fill, 13).TextColor(ink).FocusRing(true)
	} else if selected {
		a.glassHighlight(b, a.pal.press)
	} else if b.Hovered() {
		a.glassHighlight(b, a.pal.hover)
	}
	captureArt := func(box ui.Element) {
		if len(artBounds) != 0 && artBounds[0] != nil {
			*artBounds[0] = box
		}
		box.Children(func() { art(c) })
	}
	b.Children(func() {
		if collapsed {
			captureArt(ui.Box(c).Size(24, 24).Shrink(0))
			return
		}
		if mode == libraryText {
			ui.Text(c, name).FontSize(13).SingleLine().MinWidth(0).Shrink(1)
			ui.Text(c, "· "+note).FontSize(11).TextColor(noteColor).SingleLine().MinWidth(0).Shrink(1)
			return
		}
		if grid {
			captureArt(ui.Box(c).AspectRatio(1))
			if mode == libraryCovers {
				return
			}
		} else {
			captureArt(ui.Box(c).Size(40, 40).Shrink(0))
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, name).FontSize(13).FontWeight(600).SingleLine()
			ui.Text(c, note).FontSize(11).TextColor(noteColor).SingleLine()
		})
	})
	return b
}

var librarySortOptions = []struct{ key, title string }{
	{"", "Recents"},
	{"added", "Recently added"},
	{"name", "Alphabetical"},
	{"creator", "Creator"},
}

func (a *app) sidebarLibraryControls(c *ui.Context) {
	p := a.pal
	ui.Row(c.Key("library-actions")).Gap(6).AlignItems(ui.Center).PaddingX(4).Margin(10, 0, 2, 0).Children(func() {
		sortTitle := librarySortOptions[0].title
		for _, option := range librarySortOptions {
			if a.settings.SidebarLibrarySort == option.key {
				sortTitle = option.title
			}
		}
		var modeIcon = iconBrowse
		for _, view := range libraryViews {
			if view.mode == a.libraryView() {
				modeIcon = view.icon
			}
		}
		button := ui.ButtonBase(c.Key("library-options-trigger")).Height(29).Radius(8).PaddingX(8).
			AlignItems(ui.Center).Gap(8).Label(l10n.T("Library layout"))
		if button.Hovered() || a.libraryMenuOpen {
			a.glassHighlight(button, p.hover)
		}
		button.Children(func() {
			ui.Text(c, l10n.T(sortTitle)).FontSize(12).FontWeight(600).TextColor(p.text).SingleLine()
			identityIconAt(c, modeIcon, 16).TextColor(p.muted)
		})
		if button.Clicked() {
			a.libraryMenuOpen = !a.libraryMenuOpen
		}
		ui.Box(c).Grow(1)
		label := l10n.T("Search your library")
		search := toggleIconButton(c.Key("library-search"), iconSearch, 15, p.muted, label, a.librarySearchOpen)
		if search.Clicked() {
			a.librarySearchOpen = !a.librarySearchOpen
			a.librarySearchFocus = a.librarySearchOpen
			if !a.librarySearchOpen {
				a.libraryFilter = ""
			}
		}

		ui.PopoverBase(c.Key("library-options"), button, &a.libraryMenuOpen, func(panel ui.Element) {
			colors := popoverColors(p.dark)
			panel.AttachTo(button, ui.AnchorBottomStart, ui.AnchorTopStart).Width(218).Margin(6, 0, 0, 0).Padding(8).Gap(4).
				Radius(14).Background(colors.fill).Border(0.5, colors.edge).Transition(popoverTransition)
			a.glassHighlight(panel, colors.fill.Alpha(0.82))
			ui.Text(c, l10n.T("Sort by")).FontSize(11).FontWeight(600).TextColor(p.muted).Padding(5, 8)
			for _, option := range librarySortOptions {
				label := l10n.T(option.title)
				selected := a.settings.SidebarLibrarySort == option.key
				row := ui.ButtonBase(c.Key(option.key)).Height(32).PaddingX(8).Radius(7).AlignItems(ui.Center).Gap(8).Label(label).AccessSelected(selected)
				if row.Hovered() || selected {
					row.Background(p.hover)
				}
				row.Children(func() {
					ui.Text(c, label).FontSize(13).TextColor(p.text).Grow(1).MinWidth(0).SingleLine()
					if selected {
						identityIconAt(c, iconCheck, 14).TextColor(p.accent).Shrink(0)
					}
				})
				if row.Clicked() {
					a.settings.SidebarLibrarySort = option.key
					a.libraryMenuOpen = false
					a.changed()
				}
			}
			ui.Divider(c).Background(p.muted.Alpha(0.22)).Margin(4, 4)
			ui.Text(c, l10n.T("View as")).FontSize(11).FontWeight(600).TextColor(p.muted).Padding(5, 8)
			ui.Row(c).Gap(4).Padding(3).Radius(9).Background(p.hover).Children(func() {
				for _, view := range libraryViews {
					selected := a.libraryView() == view.mode
					label := l10n.T(view.title)
					b := toggleIconButton(c.Key(string(view.mode)), view.icon, 16, p.muted, label, selected).Grow(1).Basis(0).
						Height(32).Radius(7).AccessSelected(selected)
					if b.Clicked() {
						a.settings.SidebarLibraryView = string(view.mode)
						a.libraryMenuOpen = false
						a.changed()
					}
				}
			})
		})
	})
	if a.librarySearchOpen {
		label := l10n.T("Search your library")
		field := ui.SearchField(c.Key("library-filter"), &a.libraryFilter).
			Label(label).Placeholder(label).Height(30).Radius(8).Margin(1, 4, 4, 4).Bind(&a.librarySearchBox)
		if a.librarySearchFocus {
			field.Focus()
			a.librarySearchFocus = false
		}
	}
}

func (a *app) sidebarPlaylists(lists []spotify.Playlist) []spotify.Playlist {
	rows := slices.Clone(lists)
	filter := a.sidebarLibraryFilter()
	if filter != "" {
		rows = slices.DeleteFunc(rows, func(pl spotify.Playlist) bool {
			return !strings.Contains(searchText(pl.DisplayName()+" "+playlistSidebarNote(&pl)), filter)
		})
	}
	recents := a.libraryRecents()
	slices.SortStableFunc(rows, func(x, y spotify.Playlist) int {
		return a.compareLibraryRows(recents, x.ID, y.ID, x.DisplayName(), y.DisplayName(), playlistCreator(x), playlistCreator(y))
	})
	return rows
}

func (a *app) sidebarArtists() []spotify.ArtistCard {
	rows := slices.Clone(a.followed)
	if filter := a.sidebarLibraryFilter(); filter != "" {
		rows = slices.DeleteFunc(rows, func(artist spotify.ArtistCard) bool { return !strings.Contains(searchText(artist.Name), filter) })
	}
	recents := a.libraryRecents()
	slices.SortStableFunc(rows, func(x, y spotify.ArtistCard) int {
		return a.compareLibraryRows(recents, x.ID, y.ID, x.Name, y.Name, x.Name, y.Name)
	})
	return rows
}

func (a *app) sidebarLibraryFilter() string {
	if a.settings.SidebarCollapsed && !a.materialShell() {
		return ""
	}
	return searchText(a.libraryFilter)
}

func (a *app) libraryRecents() map[string]int {
	if a.settings.SidebarLibrarySort != "" {
		return nil
	}
	ranks := make(map[string]int, len(a.playedFrom))
	for i, item := range a.playedFrom {
		ranks[item.ID()] = len(a.playedFrom) - i
	}
	return ranks
}

func playlistCreator(pl spotify.Playlist) string {
	if len(pl.Artists) > 0 {
		return pl.Artists[0].Name
	}
	return pl.Creator.Nickname
}

func (a *app) compareLibraryRows(recents map[string]int, leftID, rightID, leftTitle, rightTitle, leftCreator, rightCreator string) int {
	switch a.settings.SidebarLibrarySort {
	case "added":
		return cmp.Compare(a.libraryAdded[rightID], a.libraryAdded[leftID])
	case "creator":
		if order := strings.Compare(searchText(leftCreator), searchText(rightCreator)); order != 0 {
			return order
		}
		fallthrough
	case "name":
		return strings.Compare(searchText(leftTitle), searchText(rightTitle))
	default:
		return cmp.Compare(recents[rightID], recents[leftID])
	}
}
