package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const shelfPageSize = 6

func (a *app) likedBrowserToggle(c *ui.Context) {
	b := &a.likedBrowser
	ink := a.pal.muted
	if b.open {
		ink = a.pal.accent
	}
	if iconButton(c, iconBrowse, 18, ink, l10n.T("Browse artists and albums")).Expanded(b.open).Clicked() {
		*b = likedShelfBrowser{open: !b.open}
		a.chosen.Clear()
	}
}
func (a *app) likedBrowserPanel(c *ui.Context, pl *spotify.Playlist) {
	b := &a.likedBrowser
	if !b.open {
		return
	}
	b.prepare(pl)
	w, _ := c.Size()
	ui.Column(c.Key("liked-browser")).FillWidth().Padding(10).Margin(0, 0, 9, 0).Gap(6).Radius(10).Border(1, a.pal.hairline).Children(func() {
		line := ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center)
		if w-a.sidebarSize() < 410 {
			line.Column().AlignItems(ui.Stretch)
		}
		line.Children(func() {
			a.likedPicker(c, true)
			a.likedPicker(c, false)
			if b.artist != "" || b.album != "" {
				if motionButton(c.Key("reset"), l10n.T("Clear filters")).Height(31).Clicked() {
					b.chooseArtist("")
					b.album = ""
					a.chosen.Clear()
				}
			}
		})
	})
}
func (a *app) likedPicker(c *ui.Context, artist bool) {
	b := &a.likedBrowser
	key, title := b.album, "All albums"
	s := &b.albums
	open, q, page := &b.pickAlbum, &b.queryAlbum, &b.pageAlbum
	if artist {
		key, title = b.artist, "All artists"
		s = &b.artists
		open, q, page = &b.pickArtist, &b.queryArtist, &b.pageArtist
	}
	all := l10n.T(title)
	label := all
	if v, ok := s.names[key]; ok {
		label = v
	}
	trigger := ui.ButtonBase(c.Key(title)).Height(32).Grow(1).Shrink(1).MinWidth(0).PaddingX(9).Gap(5).AlignItems(ui.Center).Radius(7).Border(1, a.pal.hairline).Background(a.pal.hover).Label(label).Expanded(*open)
	trigger.Children(func() {
		ic := iconUser
		if !artist {
			ic = iconDiscMode
		}
		identityIcon(c, ic).Size(14, 14).Shrink(0).TextColor(a.pal.muted)
		metadataText(c, label).FontSize(13).SingleLine().MinWidth(0).Grow(1).TextAlign(ui.Start)
	})
	if trigger.Clicked() {
		*open = !*open
		*page = 0
		*q = ""
		if artist {
			b.pickAlbum = false
		} else {
			b.pickArtist = false
		}
	}
	ui.PopoverBase(c.Key("options-"+title), trigger, open, func(panel ui.Element) {
		width, height := c.Size()
		panel.AttachTo(trigger, ui.AnchorBottomStart, ui.AnchorTopStart).Width(min(255, max(120, width-16))).Padding(6).Gap(3).Radius(10).Background(a.pal.bg).Border(1, a.pal.hairline).Role(ui.RolePopup).Label(all)
		term := l10n.T("Find an album")
		if artist {
			term = l10n.T("Find an artist")
		}
		old := *q
		field := ui.SearchField(c.Key("find"), q).Label(term).Placeholder(term).Height(30).FillWidth().AutoFocus()
		if field.Changed() || old != *q {
			*page = 0
		}
		choices := s.searchFor(*q)
		pages := max(1, (len(choices)+shelfPageSize-1)/shelfPageSize)
		*page = min(*page, pages-1)
		lo := *page * shelfPageSize
		hi := min(len(choices), lo+shelfPageSize)
		pick := func(id string) {
			if artist {
				b.chooseArtist(id)
			} else {
				b.album = id
			}
			*open = false
			a.chosen.Clear()
			trigger.Focus(ui.FocusOptions{PreventScroll: true})
		}
		ui.Scroll(c.Key("page")).FillWidth().Height(min(float32(hi-lo+1)*29, max(45, height-200))).Role(ui.RoleListBox).FocusGroup(ui.Vertical).Children(func() {
			row := func(id, name string) {
				opt := ui.ButtonBase(c.Key(id)).FillWidth().Height(29).PaddingX(7).Radius(5).AlignItems(ui.Center).Role(ui.RoleOption).Label(name).AccessSelected(id == key)
				if id == key {
					opt.Background(a.pal.press)
				} else if opt.Hovered() || opt.FocusVisible() {
					opt.Background(a.pal.hover)
				}
				opt.Children(func() {
					metadataText(c, name).FontSize(12).SingleLine().Grow(1).MinWidth(0).TextAlign(ui.Start)
					if id == key {
						identityIcon(c, iconCheck).Size(12, 12).Shrink(0).TextColor(a.pal.accent)
					}
				})
				if opt.Clicked() {
					pick(id)
				}
			}
			row("", all)
			for _, v := range choices[lo:hi] {
				row(v.id, v.label)
			}
		})
		if len(choices) == 0 {
			ui.Text(c, l10n.T("No matching artists or albums")).FontSize(12).TextColor(a.pal.muted)
		}
		if pages > 1 {
			ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
				if motionButton(c.Key("prev"), l10n.T("Previous")).Disabled(*page == 0).Height(25).Clicked() {
					*page--
				}
				ui.Text(c, fmt.Sprintf("%d / %d", *page+1, pages)).Grow(1).TextAlign(ui.Center).FontSize(11)
				if motionButton(c.Key("next"), l10n.T("Next")).Disabled(*page >= pages-1).Height(25).Clicked() {
					*page++
				}
			})
		}
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			*open = false
			trigger.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
}
