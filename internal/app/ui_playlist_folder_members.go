package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const folderMemberMin = 172
const folderMemberMax = 224
const folderMemberGap = 18
const folderMemberRows = 2

// Browser state is deliberately transient and travels only with the current
// local folder; account changes already reset the parent view.
type folderMemberBrowser struct {
	first    int
	focusURI string
	focusAdd bool
}

func (a *app) folderMemberColumns(c *ui.Context, total int) (int, float32) {
	w, _ := c.Size()
	w -= a.sidebarSize()
	w = max(1, w-2*pagePad)
	cols := max(1, min(total, 4, int((w+folderMemberGap)/(folderMemberMin+folderMemberGap))))
	return cols, min(w, float32(cols*folderMemberMax+(cols-1)*folderMemberGap))
}

func folderMemberBounds(total, columns, anchor int) (page, pages, first, last int) {
	size := max(1, columns) * folderMemberRows
	pages = max(1, (total+size-1)/size)
	page = min(max(0, anchor)/size, pages-1)
	first = page * size
	last = min(total, first+size)
	return
}

func (a *app) folderMembers(c *ui.Context, f playlistFolder, known map[string]*spotify.Playlist) {
	p, members := a.pal, &a.folders.members
	cols, width := a.folderMemberColumns(c, len(f.Playlists))
	anchor := members.first
	restoreIndex := -1
	if members.focusURI != "" {
		restoreIndex = slices.IndexFunc(f.Playlists, func(entry folderEntry) bool { return entry.URI == members.focusURI })
		if restoreIndex >= 0 {
			anchor = restoreIndex
		} else {
			members.focusURI = ""
		}
	}
	page, pages, first, last := folderMemberBounds(len(f.Playlists), cols, anchor)
	if pages > 1 {
		back, forward := navChevrons(c)
		ui.Row(c.Key("pages")).Width(width).MaxWidthPercent(100).AlignSelf(ui.Start).
			Justify(ui.End).AlignItems(ui.Center).Gap(8).Margin(0, 0, 9, 0).Children(func() {
			if iconButton(c.Key("previous"), back, 15, p.muted, l10n.T("Previous page")).
				FocusRing(true).Disabled(page == 0).Clicked() {
				members.first = (page - 1) * cols * folderMemberRows
				members.focusURI = ""
			}
			ui.Text(c.Key("where"), fmt.Sprintf("%d / %d", page+1, pages)).
				Direction(ui.LeftToRight).FontSize(12).TextColor(p.muted)
			if iconButton(c.Key("next"), forward, 15, p.muted, l10n.T("Next page")).
				FocusRing(true).Disabled(page+1 == pages).Clicked() {
				members.first = last
				members.focusURI = ""
			}
		})
	}
	nameFor := func(e folderEntry) string {
		if pl := known[e.URI]; pl != nil && pl.DisplayName() != "" {
			return pl.DisplayName()
		}
		if e.Name != "" {
			return e.Name
		}
		return l10n.T("Playlist")
	}
	memberNames := make(map[string]int, len(f.Playlists))
	for _, e := range f.Playlists {
		memberNames[strings.ToLower(nameFor(e))]++
	}
	preferred := a.folders.covers[f.ID]
	owner := a.folders.account
	ui.Grid(c.Key("tiles").Key(f.ID)).Width(width).MaxWidthPercent(100).AlignSelf(ui.Start).Columns(cols).
		Gap(folderMemberGap).AlignItems(ui.Start).Children(func() {
		for i, entry := range f.Playlists[first:last] {
			name, ref := nameFor(entry), ""
			if memberNames[strings.ToLower(name)] > 1 {
				ref = strings.TrimPrefix(entry.URI, "spotify:playlist:")
			}
			index := first + i
			a.folderMemberCard(c.Key(entry.URI), f.ID, owner, entry.URI, name, ref,
				known[entry.URI], preferred == entry.URI, len(f.Playlists) > 1,
				restoreIndex == index && members.focusURI == entry.URI, index)
		}
	})
}

func (a *app) folderMemberCard(c *ui.Context, id int, owner, uri, name, ref string, pl *spotify.Playlist, selected, multiple, restore bool, index int) {
	p, members := a.pal, &a.folders.members
	label := name
	if ref != "" {
		label += " · " + ref
	}
	coverText := l10n.T("Folder cover")
	ui.Column(c).MinWidth(0).FillWidth().Gap(7).Children(func() {
		open := ui.ButtonBase(c.Key("open")).FillWidth().AspectRatio(1).Radius(10).Clip().
			Center().FocusRing(true).Label(l10n.T("Open playlist") + ": " + label).Tooltip(name)
		if selected {
			open.Description(coverText)
		}
		if restore {
			open.Focus(ui.FocusOptions{})
			members.first, members.focusURI = index, ""
		}
		art := a.folderMemberArtwork(c, open, id, owner, uri, pl)
		clicked := open.Clicked() && a.folderMemberAvailable(owner, id, uri)
		handled := false
		if art != nil && pl != nil && clicked {
			// This may be a larger authorized folder-member rendition that
			// the ordinary cover cache has never requested.
			handled = a.collectionOpenFromArtwork(c, pl, open, 10, true, &artwork{bmp: art}, true, false)
		} else if a.collectionMotion != nil {
			handled = a.collectionOpenFromArtwork(c, pl, open, 10, false, nil, true, false)
		}
		open.Children(func() {
			if art != nil {
				ui.Image(c.Key("image"), art).Fill().Fit(ui.Contain).PassThrough().AccessHidden(true)
			} else {
				ui.Box(c.Key("unavailable")).Fill().Center().Background(p.sidebar).
					PassThrough().AccessHidden(true).Children(func() {
					identityIcon(c.Key("mark"), iconCoverMode).Size(28, 28).TextColor(p.muted)
				})
			}
		})
		if clicked {
			members.focusURI = uri
			if !handled {
				a.open(route{page: pagePlaylist, playlist: uri})
			}
		}
		ui.Row(c.Key("caption")).FillWidth().Gap(5).AlignItems(ui.Start).Children(func() {
			ui.Column(c.Key("description")).Grow(1).MinWidth(0).Gap(2).Children(func() {
				metadataText(c.Key("title"), name).FontSize(15).FontWeight(650).LineHeight(1.16).
					MaxLines(2).TextColor(p.text).Tooltip(name).AccessHidden(true)
				if ref != "" {
					ui.Text(c.Key("identity"), ref).Direction(ui.LeftToRight).FontSize(10).
						TextColor(p.muted).SingleLine().MinWidth(0).Tooltip(ref).AccessHidden(true)
				}
				if selected {
					ui.Row(c.Key("selected")).AlignItems(ui.Center).Gap(5).AccessHidden(true).Children(func() {
						identityIcon(c.Key("folder"), folderIcon).Size(13, 13).TextColor(p.text).Shrink(0)
						ui.Text(c.Key("status"), coverText).FontSize(11).TextColor(p.text).SingleLine().MinWidth(0)
					})
				}
			})
			more := iconButton(c.Key("more"), iconMore, 16, p.muted, l10n.T("More")+": "+label).
				FocusRing(true).Shrink(0).Tooltip(l10n.T("More"))
			more.Menu(func(m *ui.Menu) {
				menu := a.nativeMenu(m)
				if selected || multiple {
					action := l10n.T("Set as folder cover")
					if selected {
						action = l10n.T("Use automatic folder cover")
					}
					if menu.item(action, iconCoverMode) && a.folderMemberAvailable(owner, id, uri) &&
						(a.folders.covers[id] == uri) == selected {
						a.setPlaylistFolderCover(id, uri)
					}
					menu.separator()
				}
				if menu.item(l10n.T("Remove from folder"), iconTrash) && a.folderMemberAvailable(owner, id, uri) {
					a.removeFolderMember(id, uri)
				}
			})
		})
	})
}

// Old menu callbacks must never act on the same numeric folder ID after an
// account or route change.
func (a *app) folderMemberAvailable(owner string, id int, uri string) bool {
	v := &a.folders
	return owner != "" && v.account == owner && a.playlistFolderAccount() == owner &&
		a.route.page == pagePlaylistFolders && v.current == id && folderHasMember(v.store.folder(id), uri)
}

func (a *app) removeFolderMember(id int, uri string) {
	v := &a.folders
	index := -1
	if a.editPlaylistFolder(id, func(next *playlistFolder) error {
		index = slices.IndexFunc(next.Playlists, func(item folderEntry) bool { return item.URI == uri })
		if index < 0 {
			return errFolderData
		}
		next.Playlists = slices.Delete(next.Playlists, index, index+1)
		return nil
	}) {
		f := v.store.folder(id)
		if len(f.Playlists) == 0 {
			v.members = folderMemberBrowser{focusAdd: true}
		} else {
			v.members.focusURI = f.Playlists[min(index, len(f.Playlists)-1)].URI
		}
	}
}
